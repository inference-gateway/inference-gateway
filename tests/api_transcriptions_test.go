package tests

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	api "github.com/inference-gateway/inference-gateway/api"
	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	stt "github.com/inference-gateway/inference-gateway/internal/stt"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

const (
	transcriptionsPath = "/v1/audio/transcriptions"
	undecodableAudio   = "not audio"
)

// fakeWhisperCLI answers like whisper-cli: per-word segments under -ml, one
// segment otherwise, and no JSON for audio reading undecodableAudio.
const fakeWhisperCLI = `#!/bin/sh
out=""; audio=""; perword=""; prev=""
for a in "$@"; do
  [ "$prev" = "-of" ] && out="$a"
  [ "$prev" = "-f" ] && audio="$a"
  [ "$a" = "-ml" ] && perword=1
  prev="$a"
done
if [ "$(cat "$audio")" = "` + undecodableAudio + `" ]; then
  echo "error: failed to read audio file '$audio'" >&2
  exit 0
fi
echo "main: processing '$audio' (24000 samples, 1.5 sec)" >&2
if [ -n "$perword" ]; then
  echo '{"result":{"language":"en"},"transcription":[{"offsets":{"from":0,"to":500},"text":" Hello"},{"offsets":{"from":500,"to":1400},"text":" world."}]}' > "$out.json"
else
  echo '{"result":{"language":"en"},"transcription":[{"offsets":{"from":0,"to":1400},"text":" Hello world."}]}' > "$out.json"
fi
`

// newTranscriptionsRouter serves the transcription route with a local engine
// over home, which downloads nothing.
func newTranscriptionsRouter(t *testing.T, home string, enabled bool) *http.ServeMux {
	t.Helper()
	log, err := logger.NewLogger("test")
	require.NoError(t, err)
	cfg := config.Config{
		TranscriptionsEnabled: enabled,
		Server:                &config.ServerConfig{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second},
	}
	router := api.NewRouter(cfg, log, nil, nil, nil, nil, nil, nil, nil, stt.NewEngine(log, home, false))
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+transcriptionsPath, router.TranscriptionsHandler)
	return mux
}

// installFakeWhisperCLI puts fakeWhisperCLI first on PATH and the model in home's cache.
func installFakeWhisperCLI(t *testing.T, home string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake whisper-cli is a sh script")
	}
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, stt.BinaryName), []byte(fakeWhisperCLI), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	models := filepath.Join(home, stt.CacheModelsDir)
	require.NoError(t, os.MkdirAll(models, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(models, stt.ModelFile), []byte("model"), 0o644))
}

// transcriptionForm is a multipart transcription request uploading audio as
// fileName, with each field once and timestamp_granularities[] as given.
func transcriptionForm(t *testing.T, fileName, audio string, fields map[string]string, granularities ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", fileName)
	require.NoError(t, err)
	_, err = part.Write([]byte(audio))
	require.NoError(t, err)
	for name, value := range fields {
		require.NoError(t, form.WriteField(name, value))
	}
	for _, granularity := range granularities {
		require.NoError(t, form.WriteField("timestamp_granularities[]", granularity))
	}
	require.NoError(t, form.Close())
	req := httptest.NewRequest(http.MethodPost, transcriptionsPath, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func serve(mux *http.ServeMux, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestTranscriptionsHandler_Formats(t *testing.T) {
	home := t.TempDir()
	installFakeWhisperCLI(t, home)
	mux := newTranscriptionsRouter(t, home, true)

	t.Run("json answers with the text", func(t *testing.T) {
		w := serve(mux, transcriptionForm(t, "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID}))

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.JSONEq(t, `{"text":"Hello world."}`, w.Body.String())
	})

	t.Run("text answers with plain text", func(t *testing.T) {
		w := serve(mux, transcriptionForm(t, "speech.mp3", "ID3", map[string]string{"model": stt.ReservedModelID, "response_format": "text"}))

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Equal(t, "text/plain; charset=utf-8", w.Header().Get("Content-Type"))
		assert.Equal(t, "Hello world.", w.Body.String())
	})

	t.Run("srt answers with subtitles", func(t *testing.T) {
		w := serve(mux, transcriptionForm(t, "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "response_format": "srt"}))

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Equal(t, "1\n00:00:00,000 --> 00:00:01,400\nHello world.\n\n", w.Body.String())
	})

	t.Run("verbose_json times the segments and the words", func(t *testing.T) {
		w := serve(mux, transcriptionForm(t, "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "response_format": "verbose_json"}, "word", "segment"))

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var verbose types.CreateTranscriptionResponseVerboseJSON
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &verbose))
		assert.Equal(t, "en", verbose.Language)
		assert.Equal(t, float32(1.5), verbose.Duration)
		require.NotNil(t, verbose.Words)
		assert.Equal(t, []types.TranscriptionWord{{Word: "Hello", Start: 0, End: 0.5}, {Word: "world.", Start: 0.5, End: 1.4}}, *verbose.Words)
		require.NotNil(t, verbose.Segments)
		assert.Len(t, *verbose.Segments, 1)
	})

	t.Run("verbose_json lists only the words when only words are asked for", func(t *testing.T) {
		w := serve(mux, transcriptionForm(t, "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "response_format": "verbose_json"}, "word"))

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.NotContains(t, w.Body.String(), `"segments"`)
		assert.Contains(t, w.Body.String(), `"words"`)
	})
}

func TestTranscriptionsHandler_Refusals(t *testing.T) {
	home := t.TempDir()
	installFakeWhisperCLI(t, home)
	mux := newTranscriptionsRouter(t, home, true)

	cases := []struct {
		name          string
		fileName      string
		audio         string
		fields        map[string]string
		granularities []string
		status        int
		message       string
	}{
		{"a provider model", "speech.wav", "RIFF", map[string]string{"model": "openai/whisper-1"}, nil, http.StatusBadRequest, "not supported by this provider"},
		{"an unknown local model", "speech.wav", "RIFF", map[string]string{"model": "local/whisper-large"}, nil, http.StatusBadRequest, "Unknown local transcription model"},
		{"no model", "speech.wav", "RIFF", map[string]string{}, nil, http.StatusBadRequest, "'model' field is required"},
		{"a format whisper cannot read", "speech.m4a", "ftyp", map[string]string{"model": stt.ReservedModelID}, nil, http.StatusBadRequest, "reads flac, mp3, ogg, wav"},
		{"a language that is not ISO-639-1", "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "language": "english"}, nil, http.StatusBadRequest, "ISO-639-1"},
		{"diarized_json", "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "response_format": "diarized_json"}, nil, http.StatusBadRequest, "supports response_format"},
		{"a temperature above 1", "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "temperature": "1.5"}, nil, http.StatusBadRequest, "between 0 and 1"},
		{"timestamps without verbose_json", "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID}, []string{"word"}, http.StatusBadRequest, "requires response_format verbose_json"},
		{"streaming", "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID, "stream": "true"}, nil, http.StatusBadRequest, "Streaming is not supported"},
		{"audio whisper cannot decode", "speech.wav", undecodableAudio, map[string]string{"model": stt.ReservedModelID}, nil, http.StatusBadRequest, "could not be decoded"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := serve(mux, transcriptionForm(t, tc.fileName, tc.audio, tc.fields, tc.granularities...))

			require.Equal(t, tc.status, w.Code, w.Body.String())
			assert.Contains(t, w.Body.String(), tc.message)
		})
	}
}

func TestTranscriptionsHandler_NotReadyIs503WithRetryAfter(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	mux := newTranscriptionsRouter(t, t.TempDir(), true)

	w := serve(mux, transcriptionForm(t, "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID}))

	require.Equal(t, http.StatusServiceUnavailable, w.Code, w.Body.String())
	assert.NotEmpty(t, w.Header().Get("Retry-After"))
	assert.Contains(t, w.Body.String(), stt.ModelFile)
}

func TestTranscriptionsHandler_DisabledIs404(t *testing.T) {
	mux := newTranscriptionsRouter(t, t.TempDir(), false)

	w := serve(mux, transcriptionForm(t, "speech.wav", "RIFF", map[string]string{"model": stt.ReservedModelID}))

	require.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "TRANSCRIPTIONS_ENABLED")
}
