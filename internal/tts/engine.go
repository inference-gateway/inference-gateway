package tts

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	assets "github.com/inference-gateway/inference-gateway/internal/platform/assets"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// Modalities describes what the engine consumes and produces, listed on GET /v1/models.
var Modalities = types.ModelModalities{
	Input:  []types.Modality{types.ModalityText},
	Output: []types.Modality{types.ModalityAudio},
}

const (
	// ReservedModelID is the gateway model id routed to the built-in local
	// engine instead of a provider.
	ReservedModelID = "local/qwen3-tts"

	// ModelPrefix reserves the local/ namespace for built-in engines.
	ModelPrefix = "local/"

	// BinaryName is llama.cpp's one-shot text-to-speech tool.
	BinaryName = "llama-tts"

	// CacheModelsDir is where the GGUF weights live under the home directory,
	// shared with the CLI (fixed, not configurable).
	CacheModelsDir = ".infer/models/tts"
	referenceName  = "reference.wav"
	outputName     = "speech.wav"

	// ttsLanguage is the default utterance language hint passed to
	// llama-tts (--tts-lang) when the request names no language.
	ttsLanguage = "en"

	// RetryAfterSeconds is advised on the 503 returned while speech assets
	// are not ready yet.
	RetryAfterSeconds = 10

	// defaultTimeout is the belt-and-braces fallback for Timeout.
	defaultTimeout = 300 * time.Second

	stderrTailBytes = 500

	// binaryRelease is the inference-gateway/binaries release llama-tts is
	// pinned to. Upgrade it in a PR together with binarySHA256.
	binaryRelease = "v0.6.0"

	binaryRepoBase = assets.ReleaseBase + binaryRelease
	modelRepoBase  = "https://huggingface.co/ggml-org/Qwen3-TTS-12Hz-1.7B-Base-GGUF/resolve/main"

	// autoDownloadSetting allows fetching the speech assets.
	autoDownloadSetting = "AUDIO_LOCAL_AUTO_DOWNLOAD"
	assetKind           = "speech"
)

// SupportedLanguages are the ISO 639-1 codes llama-tts's --tts-lang accepts
// for Qwen3-TTS. Upstream has no auto-detection, so the request must name one
// of these (see llama.cpp tools/tts/README.md).
var SupportedLanguages = []string{"zh", "en", "de", "it", "pt", "es", "ja", "ko", "fr", "ru"}

// BackboneGGUF / MmprojGGUF are the Qwen3-TTS weights (backbone + vision
// Tower) that llama-tts runs via -m / -mm.
// ponytail: exact filenames follow llama.cpp repo convention. The CLI's
// internal/audio/ttsmodel.go selects the same files so the shared cache
// lines up - keep the two in lockstep.
const (
	BackboneGGUF = "Qwen3-TTS-12Hz-1.7B-Base-Q4_K_M.gguf"
	MmprojGGUF   = "mmproj-Qwen3-TTS-12Hz-1.7B-Base-Q8_0.gguf"
)

// modelSHA256 pins each GGUF's sha256 (the HF LFS oid), so model downloads
// are verified and tamper-evident without a runtime HF API call.
var modelSHA256 = map[string]string{
	BackboneGGUF: "8d18c94acb2addd042f97da63c98be144eafa76d0d9495177eab65130cf85129",
	MmprojGGUF:   "6fd65188839bcd6ecc91b277ad471e22a0edfada4699a0fe82f1165c18cfcce2",
}

// binarySHA256 pins each binaryRelease llama-tts asset's sha256, so the
// executable the gateway runs is the one it was built against, not whatever
// the release host serves.
var binarySHA256 = map[string]string{
	"llama-tts-darwin-arm64":      "aa12f75661c30bfe3e41379df939433ce010ab45684a10213eea35424a71f929",
	"llama-tts-linux-amd64":       "172bb0ecebef5280eb3c2f5e17074e029a95977d0d3ebe512f085de3a2d34800",
	"llama-tts-linux-arm64":       "56942a51f19e60e44a0d243880d811cf2a07e0c5898a311d6121eaa2b0ea9681",
	"llama-tts-windows-amd64.exe": "b688089f6b275c8b43758aaffb1c365765d7513c64d32574101fed9b2fe0c52f",
}

// NotReadyError means the local speech assets are not usable yet (still
// downloading, the last download failed, or auto-download is disabled and
// something is missing). The speech endpoint maps it to 503 + Retry-After.
type NotReadyError struct{ Detail string }

func (e *NotReadyError) Error() string { return e.Detail }

// Request is one local speech synthesis job: the text to speak, an optional
// decoded wav/mp3 voice sample for zero-shot cloning (empty uses the stock
// voice) and an optional ISO 639-1 --tts-lang hint (empty means en).
type Request struct {
	Input          string
	ReferenceAudio []byte
	Language       string
}

// Config wires the AUDIO_LOCAL_* settings plus Home, the root of the shared
// ~/.infer cache. AutoDownload allows fetching and refreshing assets, otherwise
// the engine only reads the cache or PATH. MaxConcurrency bounds parallel
// syntheses (the rest queue) and Timeout bounds one synthesis, queue included.
type Config struct {
	AutoDownload   bool
	MaxConcurrency int
	Timeout        time.Duration
	Home           string
}

// Engine runs one-shot llama-tts processes as a stopgap until llama.cpp serves
// speech itself (ggml-org/llama.cpp#21956). Its binary and weights live in the
// cache shared with the CLI. Construct with NewEngine, the zero value is not usable.
type Engine struct {
	cfg    Config
	assets *assets.Cache
	sem    chan struct{}
}

// NewEngine builds the local speech engine.
func NewEngine(logger logger.Logger, cfg Config) *Engine {
	cfg.MaxConcurrency = max(cfg.MaxConcurrency, 1)
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	return &Engine{
		cfg:    cfg,
		assets: assets.NewCache(logger, cfg.Home, cfg.AutoDownload, speechAssets()),
		sem:    make(chan struct{}, cfg.MaxConcurrency),
	}
}

// speechAssets pins llama-tts and the Qwen3-TTS weights in the shared cache.
func speechAssets() assets.Spec {
	models := make([]assets.Model, 0, len(modelSHA256))
	for _, gguf := range []string{BackboneGGUF, MmprojGGUF} {
		models = append(models, assets.Model{File: gguf, URL: modelRepoBase + "/" + gguf, SHA256: modelSHA256[gguf]})
	}
	return assets.Spec{
		Kind:                assetKind,
		Binary:              assets.Binary{Name: BinaryName, Release: binaryRelease, BaseURL: binaryRepoBase, SHA256: binarySHA256},
		ModelsDir:           CacheModelsDir,
		Models:              models,
		AutoDownloadSetting: autoDownloadSetting,
	}
}

// Warmup ensures the binary and GGUF weights exist, downloading the missing
// ones when AutoDownload allows it. The gateway invokes it in a background
// goroutine at startup (never blocking boot or chat routes) and requests may
// re-trigger it to self-heal a failed attempt. A call while one already runs returns.
func (e *Engine) Warmup(ctx context.Context) {
	e.assets.Warmup(ctx)
}

// Synthesize runs a one-shot llama-tts process and returns the WAV bytes.
// It returns *NotReadyError while assets are not usable and retries Warmup in
// the background instead of blocking on a download. Requests beyond
// MaxConcurrency queue, and Timeout covers queue wait and exec.
func (e *Engine) Synthesize(ctx context.Context, req Request) ([]byte, error) {
	if ok, detail := e.assets.Readiness(); !ok {
		e.assets.Retry(ctx)
		return nil, &NotReadyError{Detail: detail}
	}

	ctx, cancel := context.WithTimeout(ctx, e.cfg.Timeout)
	defer cancel()

	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return nil, fmt.Errorf("timed out waiting for a free synthesis slot: %w", ctx.Err())
	}

	bin, ok := e.assets.BinaryPath()
	if !ok {
		return nil, &NotReadyError{Detail: BinaryName + " binary is unavailable"}
	}

	dir, err := os.MkdirTemp("", "inference-gateway-tts-")
	if err != nil {
		return nil, fmt.Errorf("creating synthesis temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	out := filepath.Join(dir, outputName)
	args := []string{
		"-m", e.assets.ModelPath(BackboneGGUF),
		"-mm", e.assets.ModelPath(MmprojGGUF),
		"-p", req.Input,
		"--tts-lang", cmp.Or(req.Language, ttsLanguage),
	}
	if len(req.ReferenceAudio) > 0 {
		ref := filepath.Join(dir, referenceName)
		if err := os.WriteFile(ref, req.ReferenceAudio, 0o600); err != nil {
			return nil, fmt.Errorf("storing reference audio: %w", err)
		}
		args = append(args, "--tts-speaker-file", ref)
	}
	args = append(args, "--output", out)

	output, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	if err != nil {
		if killedByTimeout := ctx.Err(); killedByTimeout != nil {
			return nil, fmt.Errorf("llama-tts timed out: %w", killedByTimeout)
		}
		return nil, fmt.Errorf("llama-tts failed: %w: %s", err, stderrTail(output))
	}
	wav, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("llama-tts produced no wav: %w", err)
	}
	return wav, nil
}

// stderrTail returns the last stderrTailBytes of process output.
func stderrTail(b []byte) string {
	if len(b) > stderrTailBytes {
		b = b[len(b)-stderrTailBytes:]
	}
	return strings.TrimSpace(string(b))
}
