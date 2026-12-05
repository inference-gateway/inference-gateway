package stt

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	assets "github.com/inference-gateway/inference-gateway/internal/platform/assets"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// Modalities describes what the engine consumes and produces, listed on GET /v1/models.
var Modalities = types.ModelModalities{
	Input:  []types.Modality{types.ModalityAudio},
	Output: []types.Modality{types.ModalityText},
}

const (
	// ReservedModelID is the gateway model id routed to the built-in local
	// transcription engine instead of a provider.
	ReservedModelID = "local/whisper-tiny"

	// ModelPrefix reserves the local/ namespace for built-in engines.
	ModelPrefix = "local/"

	// BinaryName is whisper.cpp's command-line transcriber.
	BinaryName = "whisper-cli"

	// ModelFile is the whisper.cpp GGML model the engine runs.
	ModelFile = "ggml-tiny.bin"

	// CacheModelsDir is where ModelFile lives under the home directory, shared
	// with the CLI (fixed, not configurable).
	CacheModelsDir = ".infer/models/whisper"

	// RetryAfterSeconds is advised on the 503 returned while the binary or
	// the model is not ready yet.
	RetryAfterSeconds = 10

	// Timeout bounds one transcription, queue wait included.
	Timeout = 120 * time.Second

	// binaryRelease is the inference-gateway/binaries release whisper-cli is
	// pinned to. Upgrade it in a PR together with binarySHA256.
	binaryRelease  = "v0.6.0"
	binaryRepoBase = assets.ReleaseBase + binaryRelease

	// modelSHA256 is the sha256 of ModelFile (the Hugging Face LFS oid).
	// Refresh it from the `oid sha256:` of
	// https://huggingface.co/ggerganov/whisper.cpp/raw/main/ggml-tiny.bin.
	modelSHA256 = "be07e048e1e599ad46341c8d2a135645097a538221678b7acdd1b1919c6e1b21"
	modelURL    = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/" + ModelFile

	assetKind          = "transcription"
	maxConcurrency     = 2
	autoDetectLanguage = "auto"
	sampleRate         = 16000
	msPerSecond        = 1000
	stderrTailBytes    = 500
	audioBaseName      = "audio"
	segmentsBaseName   = "segments"
	wordsBaseName      = "words"
	jsonExtension      = ".json"
	unreadableAudioLog = "failed to read audio"
)

// SupportedFormats are the audio containers whisper-cli decodes, named by
// their file extension.
var SupportedFormats = []string{"flac", "mp3", "ogg", "wav"}

// binarySHA256 pins each binaryRelease whisper-cli asset's sha256, so the
// executable the gateway runs is the one it was built against, not whatever
// the release host serves.
var binarySHA256 = map[string]string{
	"whisper-cli-darwin-arm64":      "d1704f564d32781541a4f27eebd0a3b07f3628d70d8a5b9769e57303cf90fc74",
	"whisper-cli-linux-amd64":       "abf280684fa93f530a37e456bdad0885e244970364fab1ca2377bfe7dba2ab70",
	"whisper-cli-linux-arm64":       "20165a51f4ffa4e82b3a9d16d0fab0e71f99753ebbcfd4c9411e832ccce82c32",
	"whisper-cli-windows-amd64.exe": "46d7fefd9aa9a695bf1354e01c83883e6d745691b72bff84f7d7da0a56c6c406",
}

// processedSamples finds the sample count whisper-cli logs for the decoded
// audio, which is resampled to sampleRate whatever the input format.
var processedSamples = regexp.MustCompile(`\((\d+) samples,`)

// NotReadyError means whisper-cli or the model is not usable yet (still
// downloading or the last download failed). The endpoint maps it to 503 +
// Retry-After.
type NotReadyError struct{ Detail string }

func (e *NotReadyError) Error() string { return e.Detail }

// ErrUnreadableAudio means whisper-cli could not decode the upload.
var ErrUnreadableAudio = errors.New("the audio could not be decoded - send flac, mp3, ogg or wav")

// Request is one transcription job: the audio in Format (one of
// SupportedFormats), the ISO 639-1 Language spoken (empty detects it), an
// optional Prompt to guide the style, the sampling Temperature, and Words to
// time each word as well as each segment.
type Request struct {
	Audio       []byte
	Format      string
	Language    string
	Prompt      string
	Temperature float32
	Words       bool
}

// Engine transcribes with one-shot whisper-cli processes, at most
// maxConcurrency at a time. Its binary and model live in the cache shared with
// the CLI, downloaded in the background. Construct with NewEngine.
type Engine struct {
	assets *assets.Cache
	sem    chan struct{}
}

// NewEngine builds the local transcription engine over the ~/.infer cache
// rooted at home. With autoDownload it downloads what is missing, otherwise it
// only reads the cache or PATH.
func NewEngine(logger logger.Logger, home string, autoDownload bool) *Engine {
	return &Engine{
		assets: assets.NewCache(logger, home, autoDownload, transcriptionAssets()),
		sem:    make(chan struct{}, maxConcurrency),
	}
}

// transcriptionAssets pins whisper-cli and the tiny GGML model in the shared cache.
func transcriptionAssets() assets.Spec {
	return assets.Spec{
		Kind:      assetKind,
		Binary:    assets.Binary{Name: BinaryName, Release: binaryRelease, BaseURL: binaryRepoBase, SHA256: binarySHA256},
		ModelsDir: CacheModelsDir,
		Models:    []assets.Model{{File: ModelFile, URL: modelURL, SHA256: modelSHA256}},
	}
}

// Warmup downloads whatever of whisper-cli and the model is missing. The
// gateway runs it in the background at startup.
func (e *Engine) Warmup(ctx context.Context) {
	e.assets.Warmup(ctx)
}

// Transcribe runs whisper-cli over the audio. It returns *NotReadyError while
// the assets are not usable, retrying the download in the background, and
// ErrUnreadableAudio when whisper-cli cannot decode the upload.
func (e *Engine) Transcribe(ctx context.Context, req Request) (Transcript, error) {
	if ok, detail := e.assets.Readiness(); !ok {
		e.assets.Retry(ctx)
		return Transcript{}, &NotReadyError{Detail: detail}
	}

	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return Transcript{}, fmt.Errorf("timed out waiting for a free transcription slot: %w", ctx.Err())
	}

	bin, ok := e.assets.BinaryPath()
	if !ok {
		return Transcript{}, &NotReadyError{Detail: BinaryName + " binary is unavailable"}
	}

	dir, err := os.MkdirTemp("", "inference-gateway-stt-")
	if err != nil {
		return Transcript{}, fmt.Errorf("creating transcription temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	audio := filepath.Join(dir, audioBaseName+"."+req.Format)
	if err := os.WriteFile(audio, req.Audio, 0o600); err != nil {
		return Transcript{}, fmt.Errorf("storing the audio: %w", err)
	}

	whisper := whisperRun{bin: bin, model: e.assets.ModelPath(ModelFile), audio: audio, req: req}
	segments, err := whisper.run(ctx, filepath.Join(dir, segmentsBaseName), false)
	if err != nil {
		return Transcript{}, err
	}
	transcript := segments.transcript()
	if req.Words {
		words, err := whisper.run(ctx, filepath.Join(dir, wordsBaseName), true)
		if err != nil {
			return Transcript{}, err
		}
		transcript.Words = words.words()
	}
	return transcript, nil
}

// whisperRun is one audio file and the request options whisper-cli runs with.
type whisperRun struct {
	bin, model, audio string
	req               Request
}

// whisperOutput is what one whisper-cli run reports: its JSON file and the
// number of 16 kHz samples it decoded.
type whisperOutput struct {
	Result struct {
		Language string `json:"language"`
	} `json:"result"`
	Transcription []struct {
		Offsets struct {
			From int64 `json:"from"`
			To   int64 `json:"to"`
		} `json:"offsets"`
		Text string `json:"text"`
	} `json:"transcription"`
	samples int64
}

// run transcribes into out.json. With perWord every segment holds one word.
func (w whisperRun) run(ctx context.Context, out string, perWord bool) (whisperOutput, error) {
	args := []string{
		"-m", w.model,
		"-f", w.audio,
		"-l", cmp.Or(w.req.Language, autoDetectLanguage),
		"-tp", strconv.FormatFloat(float64(w.req.Temperature), 'f', -1, 32),
		"-oj", "-of", out,
	}
	if w.req.Prompt != "" {
		args = append(args, "--prompt", w.req.Prompt)
	}
	if perWord {
		args = append(args, "-ml", "1", "-sow")
	}

	log, err := exec.CommandContext(ctx, w.bin, args...).CombinedOutput()
	if err != nil {
		if killedByTimeout := ctx.Err(); killedByTimeout != nil {
			return whisperOutput{}, fmt.Errorf("whisper-cli timed out: %w", killedByTimeout)
		}
		return whisperOutput{}, fmt.Errorf("whisper-cli failed: %w: %s", err, stderrTail(log))
	}
	raw, err := os.ReadFile(out + jsonExtension)
	if err != nil {
		if strings.Contains(string(log), unreadableAudioLog) {
			return whisperOutput{}, ErrUnreadableAudio
		}
		return whisperOutput{}, fmt.Errorf("whisper-cli wrote no transcript: %s", stderrTail(log))
	}
	var output whisperOutput
	if err := json.Unmarshal(raw, &output); err != nil {
		return whisperOutput{}, fmt.Errorf("reading the whisper-cli transcript: %w", err)
	}
	if match := processedSamples.FindSubmatch(log); match != nil {
		output.samples, _ = strconv.ParseInt(string(match[1]), 10, 64)
	}
	return output, nil
}

// transcript is the run as segments, without whisper's non-speech markers.
func (o whisperOutput) transcript() Transcript {
	t := Transcript{Language: o.Result.Language, Duration: o.duration()}
	texts := make([]string, 0, len(o.Transcription))
	for _, s := range o.Transcription {
		text := CleanText(s.Text)
		if text == "" {
			continue
		}
		texts = append(texts, text)
		t.Segments = append(t.Segments, Segment{
			ID:    len(t.Segments),
			Start: seconds(s.Offsets.From),
			End:   seconds(s.Offsets.To),
			Text:  text,
		})
	}
	t.Text = strings.Join(texts, " ")
	return t
}

// words is a per-word run as words, without empty or non-speech segments.
func (o whisperOutput) words() []Word {
	words := make([]Word, 0, len(o.Transcription))
	for _, s := range o.Transcription {
		if word := CleanText(s.Text); word != "" {
			words = append(words, Word{Word: word, Start: seconds(s.Offsets.From), End: seconds(s.Offsets.To)})
		}
	}
	return words
}

// duration is how long the decoded audio is. whisper-cli pads segment ends,
// so the sample count it logs is the measure, with the last segment's end as
// the fallback when the log has none.
func (o whisperOutput) duration() float64 {
	if o.samples > 0 {
		return float64(o.samples) / sampleRate
	}
	if n := len(o.Transcription); n > 0 {
		return seconds(o.Transcription[n-1].Offsets.To)
	}
	return 0
}

func seconds(ms int64) float64 {
	return float64(ms) / msPerSecond
}

// stderrTail returns the last stderrTailBytes of process output.
func stderrTail(b []byte) string {
	if len(b) > stderrTailBytes {
		b = b[len(b)-stderrTailBytes:]
	}
	return strings.TrimSpace(string(b))
}
