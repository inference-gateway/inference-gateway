package stt

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	require "github.com/stretchr/testify/require"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

const unreadableAudio = "not audio"

// fakeWhisper is a sh stand-in for whisper-cli. It logs a 2 second sample
// count and writes the JSON whisper would: per-word segments under -ml, else a
// segment carrying its own arguments and a non-speech marker. Audio reading
// unreadableAudio fails the way whisper-cli does, exiting 0 without a JSON file.
const fakeWhisper = `#!/bin/sh
out=""; audio=""; perword=""; prev=""
for a in "$@"; do
  [ "$prev" = "-of" ] && out="$a"
  [ "$prev" = "-f" ] && audio="$a"
  [ "$a" = "-ml" ] && perword=1
  prev="$a"
done
if [ "$(cat "$audio")" = "` + unreadableAudio + `" ]; then
  echo "error: failed to read audio file '$audio'" >&2
  exit 0
fi
echo "main: processing '$audio' (32000 samples, 2.0 sec), 4 threads" >&2
if [ -n "$perword" ]; then
  cat > "$out.json" <<EOF
{"result":{"language":"en"},"transcription":[
{"offsets":{"from":0,"to":50},"text":""},
{"offsets":{"from":50,"to":400},"text":" Hello"},
{"offsets":{"from":400,"to":900},"text":" world."}]}
EOF
else
  cat > "$out.json" <<EOF
{"result":{"language":"en"},"transcription":[
{"offsets":{"from":0,"to":900},"text":" Hello world. args: $*"},
{"offsets":{"from":900,"to":10000},"text":" [BLANK_AUDIO]"}]}
EOF
fi
`

func testEngine(t *testing.T, autoDownload bool) *Engine {
	t.Helper()
	log, err := logger.NewLogger("test")
	require.NoError(t, err)
	return NewEngine(log, t.TempDir(), autoDownload)
}

// installFakeWhisper puts fakeWhisper first on PATH and the model in e's cache.
func installFakeWhisper(t *testing.T, e *Engine) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake whisper-cli is a sh script")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, BinaryName), []byte(fakeWhisper), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	model := e.assets.ModelPath(ModelFile)
	require.NoError(t, os.MkdirAll(filepath.Dir(model), 0o755))
	require.NoError(t, os.WriteFile(model, []byte("model"), 0o644))
}

func TestTranscribe(t *testing.T) {
	t.Run("returns the speech without markers, timed by the decoded samples", func(t *testing.T) {
		e := testEngine(t, false)
		installFakeWhisper(t, e)

		transcript, err := e.Transcribe(context.Background(), Request{Audio: []byte("wav"), Format: "wav"})
		require.NoError(t, err)
		require.Equal(t, "en", transcript.Language)
		require.Equal(t, 2.0, transcript.Duration, "the padded segment end must not stand in for the duration")
		require.Len(t, transcript.Segments, 1, "a non-speech segment is dropped")
		require.Equal(t, 0.9, transcript.Segments[0].End)
		require.Contains(t, transcript.Text, "Hello world.")
		require.Contains(t, transcript.Text, "-l auto", "no language detects it")
		require.NotContains(t, transcript.Text, "-ml", "segments are not split per word")
		require.NotContains(t, transcript.Text, "--prompt")
		require.Empty(t, transcript.Words)
	})

	t.Run("passes the language, prompt and temperature through", func(t *testing.T) {
		e := testEngine(t, false)
		installFakeWhisper(t, e)

		transcript, err := e.Transcribe(context.Background(), Request{Audio: []byte("wav"), Format: "wav", Language: "de", Prompt: "Inference Gateway", Temperature: 0.2})
		require.NoError(t, err)
		require.Contains(t, transcript.Text, "-l de")
		require.Contains(t, transcript.Text, "--prompt Inference Gateway")
		require.Contains(t, transcript.Text, "-tp 0.2")
	})

	t.Run("times each word when asked", func(t *testing.T) {
		e := testEngine(t, false)
		installFakeWhisper(t, e)

		transcript, err := e.Transcribe(context.Background(), Request{Audio: []byte("wav"), Format: "wav", Words: true})
		require.NoError(t, err)
		require.Equal(t, []Word{{Word: "Hello", Start: 0.05, End: 0.4}, {Word: "world.", Start: 0.4, End: 0.9}}, transcript.Words)
		require.Len(t, transcript.Segments, 1, "segments still come from a run without -ml")
	})

	t.Run("reports audio whisper cannot decode", func(t *testing.T) {
		e := testEngine(t, false)
		installFakeWhisper(t, e)

		_, err := e.Transcribe(context.Background(), Request{Audio: []byte(unreadableAudio), Format: "wav"})
		require.ErrorIs(t, err, ErrUnreadableAudio)
	})

	t.Run("fails fast with NotReadyError while the model is missing", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		e := testEngine(t, false)

		_, err := e.Transcribe(context.Background(), Request{Audio: []byte("wav"), Format: "wav"})
		var notReady *NotReadyError
		require.ErrorAs(t, err, &notReady)
		require.Contains(t, err.Error(), ModelFile)
	})
}

func TestBinaryPinCoversReleasedPlatforms(t *testing.T) {
	for _, asset := range []string{"whisper-cli-darwin-arm64", "whisper-cli-linux-amd64", "whisper-cli-linux-arm64", "whisper-cli-windows-amd64.exe"} {
		require.Len(t, binarySHA256[asset], sha256.Size*2, "missing or malformed pin for %s", asset)
	}
	require.Len(t, modelSHA256, sha256.Size*2)
	require.Contains(t, binaryRepoBase, "/releases/download/"+binaryRelease, "the binary must come from the pinned release, not latest")
}

func TestCleanText(t *testing.T) {
	require.Equal(t, "", CleanText(" [BLANK_AUDIO] "))
	require.Equal(t, "hello world", CleanText("(music) hello  world\n"))
	require.Equal(t, "Create a file named test.txt", CleanText("  Create a file  named test.txt  "))
	require.Equal(t, "hi there", CleanText("hi (typing) there [noise]"))
}

func TestSubtitles(t *testing.T) {
	transcript := Transcript{Segments: []Segment{
		{Start: 0, End: 2.5, Text: "Hello world."},
		{Start: 3661.0004, End: 3662.25, Text: "An hour later."},
	}}

	require.Equal(t, "1\n00:00:00,000 --> 00:00:02,500\nHello world.\n\n2\n01:01:01,000 --> 01:01:02,250\nAn hour later.\n\n", transcript.SRT())
	require.Equal(t, "WEBVTT\n\n00:00:00.000 --> 00:00:02.500\nHello world.\n\n01:01:01.000 --> 01:01:02.250\nAn hour later.\n\n", transcript.VTT())
}
