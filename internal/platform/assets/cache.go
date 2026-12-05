package assets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

const (
	// ToolsDir is the CLI's tools install dir under the home directory, where
	// gateway downloads land too.
	ToolsDir = ".infer/bin/tools"

	// ReleaseBase is where pinned inference-gateway/binaries releases are
	// downloaded from. Append the release tag.
	ReleaseBase = "https://github.com/inference-gateway/binaries/releases/download/"

	downloadBufSize = 256 << 10
	bytesPerMB      = 1 << 20
	executableMode  = 0o755
	modelFileMode   = 0o644
	dirMode         = 0o755
)

// Binary is a tool executable from one inference-gateway/binaries release,
// pinned by the sha256 of each platform's asset (<Name>-<GOOS>-<GOARCH>, with
// .exe on Windows). BaseURL is the release's download URL.
type Binary struct {
	Name    string
	Release string
	BaseURL string
	SHA256  map[string]string
}

// Model is a model file fetched from URL and pinned by its sha256.
type Model struct {
	File   string
	URL    string
	SHA256 string
}

// Spec is what one local engine keeps in the shared ~/.infer cache: its Binary
// under ToolsDir and its Models under ModelsDir. Kind names the assets in
// messages ("speech"), and AutoDownloadSetting names the setting that allows
// downloading them (empty when downloads are always allowed).
type Spec struct {
	Kind                string
	Binary              Binary
	ModelsDir           string
	Models              []Model
	AutoDownloadSetting string
}

// Cache keeps one engine's pinned binary and models in the cache shared with
// the CLI, written by atomic rename so the two never corrupt it. progress is
// the running download's status and lastFailure why the last ensure failed.
// Construct with NewCache, the zero value is not usable.
type Cache struct {
	spec         Spec
	home         string
	autoDownload bool
	logger       logger.Logger
	http         *http.Client

	mu          sync.Mutex
	downloading bool
	progress    string
	lastFailure string
}

// NewCache builds the cache for spec rooted at home. Without autoDownload it
// only reads what the cache or PATH already holds.
func NewCache(logger logger.Logger, home string, autoDownload bool, spec Spec) *Cache {
	return &Cache{
		spec:         spec,
		home:         home,
		autoDownload: autoDownload,
		logger:       logger,
		http:         &http.Client{},
	}
}

// Warmup ensures the binary and models exist, downloading the missing ones
// when downloads are allowed. Engines run it in a background goroutine at
// startup (never blocking boot or chat routes) and requests may re-trigger it
// to self-heal a failed attempt. A call while one already runs returns.
func (c *Cache) Warmup(ctx context.Context) {
	if !c.autoDownload {
		c.logger.Debug(fmt.Sprintf("audio: local %s auto-download disabled; serving only from the cache or PATH", c.spec.Kind))
		return
	}

	c.mu.Lock()
	if c.downloading {
		c.mu.Unlock()
		return
	}
	c.downloading = true
	c.progress = fmt.Sprintf("checking %s assets", c.spec.Kind)
	c.mu.Unlock()

	err := c.ensure(ctx)

	c.mu.Lock()
	c.downloading = false
	if err != nil {
		c.lastFailure = err.Error()
	} else {
		c.lastFailure = ""
		c.progress = ""
	}
	c.mu.Unlock()

	if err != nil {
		c.logger.Error(fmt.Sprintf("audio: %s assets are not ready; requests will return 503 with details", c.spec.Kind), err)
		return
	}
	c.logger.Info(fmt.Sprintf("audio: local %s engine ready", c.spec.Kind),
		"binary", filepath.Base(c.binPath()),
		"models", strings.Join(c.modelFiles(), ","))
}

// Retry re-runs Warmup in the background when downloads are allowed, so a
// request that found the assets missing heals the cache without waiting on it.
func (c *Cache) Retry(ctx context.Context) {
	if c.autoDownload {
		go c.Warmup(context.WithoutCancel(ctx))
	}
}

// Readiness reports whether every asset is usable. When not, detail carries
// download progress or an actionable message for the 503 body.
func (c *Cache) Readiness() (ok bool, detail string) {
	var missing []string
	if _, ok := c.BinaryPath(); !ok {
		missing = append(missing, c.spec.Binary.Name+" binary")
	}
	for _, model := range c.spec.Models {
		if _, err := os.Stat(c.ModelPath(model.File)); err != nil {
			missing = append(missing, model.File)
		}
	}
	if len(missing) == 0 {
		return true, ""
	}

	hint := fmt.Sprintf("; pre-download them into %s and %s", filepath.Join(c.home, ToolsDir), c.modelsDir())
	if c.spec.AutoDownloadSetting != "" {
		hint += fmt.Sprintf(", or set %s=true", c.spec.AutoDownloadSetting)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.downloading:
		return false, fmt.Sprintf("%s assets are still downloading (%s); retry shortly", c.spec.Kind, c.progress)
	case c.lastFailure != "":
		return false, fmt.Sprintf("%s assets unavailable: the last download failed (%s); calling again retriggers it in the background%s",
			c.spec.Kind, c.lastFailure, hint)
	default:
		return false, fmt.Sprintf("%s assets are not ready: %s.%s", c.spec.Kind, strings.Join(missing, ", "), hint)
	}
}

// BinaryPath returns the binary to exec: PATH wins, then the shared cache.
func (c *Cache) BinaryPath() (string, bool) {
	if p, err := exec.LookPath(c.spec.Binary.Name); err == nil {
		return p, true
	}
	if p := c.binPath(); isFile(p) {
		return p, true
	}
	return "", false
}

// ModelPath is where the model file lives in the shared cache.
func (c *Cache) ModelPath(file string) string {
	return filepath.Join(c.modelsDir(), file)
}

// ensure verifies every asset and downloads the ones that are missing. Pinned
// models never change under a filename, so an existing one is done, whoever
// wrote it. Callers must ensure only one runs at a time (Warmup dedups).
func (c *Cache) ensure(ctx context.Context) error {
	if err := c.ensureBinary(ctx); err != nil {
		return fmt.Errorf("obtaining %s binary: %w", c.spec.Binary.Name, err)
	}
	for _, model := range c.spec.Models {
		dest := c.ModelPath(model.File)
		if _, err := os.Stat(dest); err == nil {
			continue
		}
		if err := c.download(ctx, model.URL, dest, model.SHA256, modelFileMode); err != nil {
			return fmt.Errorf("downloading %s: %w", model.File, err)
		}
	}
	return nil
}

// ensureBinary downloads the pinned binary when the cache is missing it or
// holds one whose sha256 differs from the pin. A matching cache never touches
// the network. A PATH binary is the operator's and is left alone.
func (c *Cache) ensureBinary(ctx context.Context) error {
	name := c.spec.Binary.Name
	if p, err := exec.LookPath(name); err == nil {
		c.logger.Debug(fmt.Sprintf("audio: using %s from PATH; upgrades are the operator's", name), "binary", p)
		return nil
	}

	asset := AssetName(name)
	want, ok := c.spec.Binary.SHA256[asset]
	if !ok {
		return fmt.Errorf("no pinned %s %s build for this platform (%s)", name, c.spec.Binary.Release, asset)
	}

	dest := c.binPath()
	if isFile(dest) {
		got, err := fileSHA256(dest)
		if err == nil && got == want {
			return nil
		}
		c.logger.Info(fmt.Sprintf("audio: cached %s does not match the pinned release; downloading it", name),
			"binary", dest, "release", c.spec.Binary.Release)
	}
	return c.download(ctx, strings.TrimSuffix(c.spec.Binary.BaseURL, "/")+"/"+asset, dest, want, executableMode)
}

// download fetches rawURL into dest atomically (temp file in the same
// directory, then rename), verifying the sha256 when wantSHA is non-empty.
func (c *Cache) download(ctx context.Context, rawURL, dest, wantSHA string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dest), dirMode); err != nil {
		return err
	}
	name := filepath.Base(dest)
	c.setStatus("starting download of " + name)
	tmp, err := os.CreateTemp(filepath.Dir(dest), "."+name+".part")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s responded %s", rawURL, resp.Status)
	}

	hash := sha256.New()
	var got int64
	buf := make([]byte, downloadBufSize)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				return fmt.Errorf("writing %s: %w", tmp.Name(), werr)
			}
			_, _ = hash.Write(buf[:n])
			got += int64(n)
			c.setStatus(downloadProgress(name, got, resp.ContentLength))
		}
		if rerr != nil {
			if rerr == io.EOF {
				break
			}
			return rerr
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if wantSHA != "" {
		if gotSum := hex.EncodeToString(hash.Sum(nil)); gotSum != wantSHA {
			return fmt.Errorf("sha256 mismatch for %s: want %s got %s", name, wantSHA, gotSum)
		}
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), dest); err != nil {
		return fmt.Errorf("moving %s into place: %w", name, err)
	}
	c.logger.Info(fmt.Sprintf("audio: downloaded %s asset", c.spec.Kind), "file", dest, "bytes", got)
	return nil
}

func (c *Cache) binPath() string {
	return filepath.Join(c.home, ToolsDir, c.binaryFileName())
}

func (c *Cache) modelsDir() string {
	return filepath.Join(c.home, c.spec.ModelsDir)
}

func (c *Cache) modelFiles() []string {
	files := make([]string, 0, len(c.spec.Models))
	for _, model := range c.spec.Models {
		files = append(files, model.File)
	}
	return files
}

func (c *Cache) binaryFileName() string {
	if runtime.GOOS == "windows" {
		return c.spec.Binary.Name + ".exe"
	}
	return c.spec.Binary.Name
}

func (c *Cache) setStatus(s string) {
	c.mu.Lock()
	c.progress = s
	c.mu.Unlock()
}

// AssetName is this platform's asset name for the binary called name on
// inference-gateway/binaries releases.
func AssetName(name string) string {
	asset := fmt.Sprintf("%s-%s-%s", name, runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	return asset
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func downloadProgress(name string, got, total int64) string {
	if total <= 0 {
		return fmt.Sprintf("downloading %s (%s done)", name, humanBytes(got))
	}
	return fmt.Sprintf("downloading %s (%d%%)", name, got*100/total)
}

func humanBytes(n int64) string {
	return strconv.FormatFloat(float64(n)/bytesPerMB, 'f', 1, 64) + " MB"
}
