package assets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	require "github.com/stretchr/testify/require"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

const (
	testBinary    = "fake-tool"
	testModel     = "model.bin"
	testModelsDir = ".infer/models/fake"
	testSetting   = "FAKE_AUTO_DOWNLOAD"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// testSpec pins the binary to binarySum and the model to modelSum, both
// served from baseURL.
func testSpec(baseURL, binarySum, modelSum string) Spec {
	return Spec{
		Kind: "fake",
		Binary: Binary{
			Name:    testBinary,
			Release: "v0.0.0",
			BaseURL: baseURL,
			SHA256:  map[string]string{AssetName(testBinary): binarySum},
		},
		ModelsDir:           testModelsDir,
		Models:              []Model{{File: testModel, URL: baseURL + "/" + testModel, SHA256: modelSum}},
		AutoDownloadSetting: testSetting,
	}
}

func testCache(t *testing.T, autoDownload bool, spec Spec) *Cache {
	t.Helper()
	log, err := logger.NewLogger("test")
	require.NoError(t, err)
	return NewCache(log, t.TempDir(), autoDownload, spec)
}

// installFakeBinary puts a sh script named testBinary first on PATH, which
// BinaryPath prefers over the cache.
func installFakeBinary(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake binary is a sh script")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, testBinary), []byte("#!/bin/sh\nexit 0\n"), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestReadinessNamesWhatIsMissingAndHowToFixIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	c := testCache(t, false, testSpec("http://127.0.0.1:1", sha256Hex("bin"), sha256Hex("model")))

	ok, detail := c.Readiness()
	require.False(t, ok)
	require.Contains(t, detail, testBinary+" binary")
	require.Contains(t, detail, testModel)
	require.Contains(t, detail, testSetting+"=true", "the hint must name the setting that allows downloads")

	spec := testSpec("http://127.0.0.1:1", sha256Hex("bin"), sha256Hex("model"))
	spec.AutoDownloadSetting = ""
	_, detail = testCache(t, true, spec).Readiness()
	require.NotContains(t, detail, "=true", "a cache that always downloads has no setting to name")
}

func TestWarmupTamperedModelDownloadFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("tampered payload"))
	}))
	defer server.Close()
	installFakeBinary(t)

	c := testCache(t, true, testSpec(server.URL, sha256Hex("bin"), sha256Hex("the real model")))
	c.Warmup(context.Background())

	ok, detail := c.Readiness()
	require.False(t, ok, "tampered download must not make the cache ready")
	require.Contains(t, detail, "sha256 mismatch")
	entries, err := filepath.Glob(filepath.Join(c.modelsDir(), "*"))
	require.NoError(t, err)
	require.Empty(t, entries, "no model or temp file may survive a failed verification")
}

// TestWarmupDownloadsAssetsOnce runs two warmups. Every asset is downloaded
// once - the pinned binary is never re-checked against the release host.
func TestWarmupDownloadsAssetsOnce(t *testing.T) {
	const binaryBody = "#!/bin/sh\necho hi\n"
	const modelBody = "model"

	var mu sync.Mutex
	hits := map[string]int{}
	asset := func(name, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			hits[name]++
			mu.Unlock()
			_, _ = w.Write([]byte(body))
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/"+AssetName(testBinary), asset(testBinary, binaryBody))
	mux.Handle("/"+testModel, asset(testModel, modelBody))
	server := httptest.NewServer(mux)
	defer server.Close()
	t.Setenv("PATH", t.TempDir())

	c := testCache(t, true, testSpec(server.URL, sha256Hex(binaryBody), sha256Hex(modelBody)))
	c.Warmup(context.Background())

	ok, detail := c.Readiness()
	require.True(t, ok, detail)
	require.Equal(t, binaryBody, readFile(t, c.binPath()), "binary must be sha256-verified and renamed into place")
	info, err := os.Stat(c.binPath())
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), info.Mode().Perm())
	require.Equal(t, modelBody, readFile(t, c.ModelPath(testModel)))
	for _, dir := range []string{filepath.Dir(c.binPath()), c.modelsDir()} {
		leftovers, err := filepath.Glob(filepath.Join(dir, ".*"))
		require.NoError(t, err)
		require.Empty(t, leftovers, "no .part temp files may survive the atomic rename")
	}

	c.Warmup(context.Background())
	mu.Lock()
	defer mu.Unlock()
	for name, n := range hits {
		require.Equal(t, 1, n, "asset %s downloaded %d times; cache was not reused", name, n)
	}
	require.Len(t, hits, 2, fmt.Sprintf("unexpected fetches: %v", hits))
}

// releaseServer serves served as the binary asset and counts how often it was
// fetched. Its URL is the release base.
func releaseServer(t *testing.T, served string) (string, *atomic.Int64) {
	t.Helper()
	var assetHits atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("/"+AssetName(testBinary), func(w http.ResponseWriter, r *http.Request) {
		assetHits.Add(1)
		_, _ = w.Write([]byte(served))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server.URL, &assetHits
}

func TestEnsureBinaryEnforcesPinnedDigest(t *testing.T) {
	const pinned = "#!/bin/sh\necho pinned\n"
	const unpinned = "#!/bin/sh\necho other\n"

	t.Run("replaces a cached binary that does not match the pin", func(t *testing.T) {
		base, _ := releaseServer(t, pinned)
		t.Setenv("PATH", t.TempDir())
		c := testCache(t, true, testSpec(base, sha256Hex(pinned), ""))
		writeBinary(t, c.binPath(), unpinned)

		require.NoError(t, c.ensureBinary(context.Background()))
		require.Equal(t, pinned, readFile(t, c.binPath()), "a sha256 mismatch must be replaced")
	})

	t.Run("keeps a matching binary without touching the network", func(t *testing.T) {
		base, assetHits := releaseServer(t, unpinned)
		t.Setenv("PATH", t.TempDir())
		c := testCache(t, true, testSpec(base, sha256Hex(pinned), ""))
		writeBinary(t, c.binPath(), pinned)

		require.NoError(t, c.ensureBinary(context.Background()))
		require.Zero(t, assetHits.Load(), "a binary matching the pin must not be re-downloaded")
		require.Equal(t, pinned, readFile(t, c.binPath()))
	})

	t.Run("rejects a download that differs from the pin and caches nothing", func(t *testing.T) {
		base, _ := releaseServer(t, unpinned)
		t.Setenv("PATH", t.TempDir())
		c := testCache(t, true, testSpec(base, sha256Hex(pinned), ""))

		err := c.ensureBinary(context.Background())
		require.ErrorContains(t, err, "sha256 mismatch")
		entries, globErr := filepath.Glob(filepath.Join(filepath.Dir(c.binPath()), "*"))
		require.NoError(t, globErr)
		require.Empty(t, entries, "neither the binary nor a temp file may survive a failed verification")
	})

	t.Run("fails on a platform without a pinned build", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		spec := testSpec("http://127.0.0.1:1", "", "")
		spec.Binary.SHA256 = map[string]string{}
		c := testCache(t, true, spec)

		require.ErrorContains(t, c.ensureBinary(context.Background()), "no pinned")
	})

	t.Run("leaves a PATH binary alone", func(t *testing.T) {
		installFakeBinary(t)
		c := testCache(t, true, testSpec("http://127.0.0.1:1", sha256Hex(pinned), ""))

		require.NoError(t, c.ensureBinary(context.Background()))
		require.NoFileExists(t, c.binPath())
	})
}

func writeBinary(t *testing.T, path, body string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o755))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(body)
}
