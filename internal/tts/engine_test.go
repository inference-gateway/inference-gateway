package tts

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	require "github.com/stretchr/testify/require"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

func testEngine(t *testing.T, cfg Config) *Engine {
	t.Helper()
	log, err := logger.NewLogger("test")
	require.NoError(t, err)
	return NewEngine(log, cfg)
}

// seedGGUFs drops placeholder weight files into the shared cache so readiness
// passes without network.
func seedGGUFs(t *testing.T, home string) {
	t.Helper()
	dir := filepath.Join(home, CacheModelsDir)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, BackboneGGUF), []byte("backbone"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, MmprojGGUF), []byte("mmproj"), 0o644))
}

// installFakeBinary puts a sh script named llama-tts first on PATH
// (resolveBinary prefers PATH over the cache) - body decides what it "synthesizes".
func installFakeBinary(t *testing.T, body string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake llama-tts binary is a sh script")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, BinaryName), []byte("#!/bin/sh\n"+body), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestSynthesize(t *testing.T) {
	t.Run("passes input through the CLI args and returns the wav", func(t *testing.T) {
		home := t.TempDir()
		seedGGUFs(t, home)
		installFakeBinary(t, `out=""; prev=""
for a in "$@"; do
  [ "$prev" = "--output" ] && out="$a"
  prev="$a"
done
printf '%s' "$*" > "$out"
`)
		e := testEngine(t, Config{AutoDownload: false, Home: home})

		wav, err := e.Synthesize(context.Background(), Request{Input: "Hello world"})
		require.NoError(t, err)
		wavStr := string(wav)
		require.Contains(t, wavStr, "-p Hello world", "input must reach -p")
		require.Contains(t, wavStr, "--tts-lang en")
		require.NotContains(t, wavStr, "--tts-speaker-file", "no reference audio, no speaker flag")

		wav, err = e.Synthesize(context.Background(), Request{Input: "Hallo Welt", Language: "de"})
		require.NoError(t, err)
		require.Contains(t, string(wav), "--tts-lang de", "the requested language must override the default")
	})

	t.Run("hands decoded reference audio to --tts-speaker-file", func(t *testing.T) {
		home := t.TempDir()
		seedGGUFs(t, home)
		installFakeBinary(t, `out=""; ref=""; prev=""
for a in "$@"; do
  [ "$prev" = "--output" ] && out="$a"
  [ "$prev" = "--tts-speaker-file" ] && ref="$a"
  prev="$a"
done
if [ -n "$ref" ]; then cp "$ref" "$out"; fi
`)
		e := testEngine(t, Config{AutoDownload: false, Home: home})

		ref := []byte("RIFF-fake-cloned-voice")
		wav, err := e.Synthesize(context.Background(), Request{Input: "Hello", ReferenceAudio: ref})
		require.NoError(t, err)
		require.Equal(t, ref, wav, "the speaker file must carry the decoded reference bytes")
	})

	t.Run("missing assets fail fast with NotReadyError", func(t *testing.T) {
		e := testEngine(t, Config{AutoDownload: false, Home: t.TempDir()})

		_, err := e.Synthesize(context.Background(), Request{Input: "Hello"})
		var notReady *NotReadyError
		require.ErrorAs(t, err, &notReady)
		require.Contains(t, err.Error(), "AUDIO_LOCAL_AUTO_DOWNLOAD", "error must be actionable")
	})
}

func TestSynthesizeQueuesBeyondConcurrencyLimit(t *testing.T) {
	installFakeBinary(t, `out=""; prev=""
for a in "$@"; do
  [ "$prev" = "--output" ] && out="$a"
  prev="$a"
done
sleep 0.3
printf 'done' > "$out"
`)
	e := testEngine(t, Config{AutoDownload: false, MaxConcurrency: 1, Home: t.TempDir()})
	seedGGUFs(t, e.cfg.Home)

	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = e.Synthesize(context.Background(), Request{Input: "Hello"})
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "request %d: requests beyond the limit must queue, not fail", i)
	}
}

func TestBinaryPinCoversReleasedPlatforms(t *testing.T) {
	for _, asset := range []string{"llama-tts-darwin-arm64", "llama-tts-linux-amd64", "llama-tts-linux-arm64", "llama-tts-windows-amd64.exe"} {
		require.Len(t, binarySHA256[asset], sha256.Size*2, "missing or malformed pin for %s", asset)
	}
	require.Contains(t, binaryRepoBase, "/releases/download/"+binaryRelease, "the binary must come from the pinned release, not latest")
}
