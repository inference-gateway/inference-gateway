package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	stt "github.com/inference-gateway/inference-gateway/internal/stt"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

const (
	transcriptionFileField        = "file"
	transcriptionModelField       = "model"
	transcriptionLanguageField    = "language"
	transcriptionPromptField      = "prompt"
	transcriptionFormatField      = "response_format"
	transcriptionTemperatureField = "temperature"
	transcriptionStreamField      = "stream"
	contentTypePlainText          = "text/plain; charset=utf-8"
	maxTemperature                = 1
)

// granularityFields are the names a client sends timestamp_granularities
// under - the OpenAI SDKs add the [] of a form array.
var granularityFields = []string{"timestamp_granularities[]", "timestamp_granularities"}

// isoLanguage matches an ISO 639-1 language code.
var isoLanguage = regexp.MustCompile(`^[a-z]{2}$`)

// transcriptionRequest is a validated transcription: the engine job, the
// format of the answer and whether verbose_json lists the segments.
type transcriptionRequest struct {
	job      stt.Request
	format   types.CreateTranscriptionRequestResponseFormat
	segments bool
}

// TranscriptionsHandler serves the OpenAI-compatible POST /v1/audio/transcriptions
// (opt-in via TRANSCRIPTIONS_ENABLED) with the built-in whisper.cpp engine.
// No provider transcribes yet, so any other model gets a 400.
func (router *RouterImpl) TranscriptionsHandler(w http.ResponseWriter, r *http.Request) {
	if !router.transcriptionsEnabled(w) {
		return
	}
	form, ok := router.parseBoundedMultipart(w, r)
	if !ok {
		return
	}
	defer func() { _ = form.RemoveAll() }()

	if status, refusal := router.transcriptionModelRefusal(formValue(form, transcriptionModelField)); refusal != "" {
		router.logger.Error("transcription model refused", nil, "reason", refusal)
		middlewares.WriteJSON(w, status, ErrorResponse{Error: refusal})
		return
	}
	req, invalid := parseTranscription(form)
	if invalid != "" {
		router.logger.Error("invalid transcription request", nil, "reason", invalid)
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: invalid})
		return
	}

	middlewares.ResetWriteDeadline(w, stt.Timeout+router.cfg.Server.WriteTimeout)
	transcript, err := router.stt.Transcribe(r.Context(), req.job)
	if err != nil {
		router.writeTranscriptionFailure(w, err)
		return
	}
	writeTranscript(w, req, transcript)
}

// transcriptionModelRefusal is the status and message refusing model, or an
// empty message when the local engine serves it.
func (router *RouterImpl) transcriptionModelRefusal(model string) (int, string) {
	switch {
	case model == "":
		return http.StatusBadRequest, "The 'model' field is required."
	case model == stt.ReservedModelID:
		if reason := router.modelDenied(model); reason != "" {
			return http.StatusForbidden, reason
		}
		return 0, ""
	case strings.HasPrefix(model, stt.ModelPrefix):
		return http.StatusBadRequest, fmt.Sprintf("Unknown local transcription model %q. %q is the only local transcription model.", model, stt.ReservedModelID)
	default:
		return http.StatusBadRequest, fmt.Sprintf("Transcription is not supported by this provider yet. Use %q.", stt.ReservedModelID)
	}
}

// parseTranscription validates the form into a transcription, or returns why
// it is invalid.
func parseTranscription(form *multipart.Form) (transcriptionRequest, string) {
	if formValue(form, transcriptionStreamField) == "true" {
		return transcriptionRequest{}, "Streaming is not supported by the local transcription engine."
	}
	audio, format, invalid := uploadedAudio(form)
	if invalid != "" {
		return transcriptionRequest{}, invalid
	}
	req := transcriptionRequest{
		job: stt.Request{
			Audio:    audio,
			Format:   format,
			Language: formValue(form, transcriptionLanguageField),
			Prompt:   formValue(form, transcriptionPromptField),
		},
		format: types.CreateTranscriptionRequestResponseFormatJSON,
	}
	if req.job.Language != "" && !isoLanguage.MatchString(req.job.Language) {
		return transcriptionRequest{}, `The 'language' field must be an ISO-639-1 code such as "en".`
	}
	if raw := formValue(form, transcriptionFormatField); raw != "" {
		req.format = types.CreateTranscriptionRequestResponseFormat(raw)
		if !req.format.Valid() {
			return transcriptionRequest{}, "The local transcription engine supports response_format json, text, srt, verbose_json and vtt."
		}
	}
	if raw := formValue(form, transcriptionTemperatureField); raw != "" {
		temperature, err := strconv.ParseFloat(raw, 32)
		if err != nil || temperature < 0 || temperature > maxTemperature {
			return transcriptionRequest{}, "The 'temperature' field must be a number between 0 and 1."
		}
		req.job.Temperature = float32(temperature)
	}

	var granularities []types.CreateTranscriptionRequestTimestampGranularities
	for _, field := range granularityFields {
		for _, raw := range form.Value[field] {
			granularity := types.CreateTranscriptionRequestTimestampGranularities(raw)
			if !granularity.Valid() {
				return transcriptionRequest{}, "timestamp_granularities takes word and segment."
			}
			granularities = append(granularities, granularity)
		}
	}
	req.job.Words = slices.Contains(granularities, types.TranscriptionTimestampWord)
	req.segments = len(granularities) == 0 || slices.Contains(granularities, types.TranscriptionTimestampSegment)
	if len(granularities) > 0 && req.format != types.CreateTranscriptionRequestResponseFormatVerboseJSON {
		return transcriptionRequest{}, "timestamp_granularities requires response_format verbose_json."
	}
	return req, ""
}

// uploadedAudio reads the file part and names its format by its extension,
// which must be one whisper-cli decodes.
func uploadedAudio(form *multipart.Form) ([]byte, string, string) {
	files := form.File[transcriptionFileField]
	if len(files) == 0 {
		return nil, "", "The 'file' field is required."
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(files[0].Filename)), ".")
	if !slices.Contains(stt.SupportedFormats, format) {
		return nil, "", fmt.Sprintf("The local transcription engine reads %s files - name the upload with one of those extensions.", strings.Join(stt.SupportedFormats, ", "))
	}
	file, err := files[0].Open()
	if err != nil {
		return nil, "", "Failed to read the uploaded file."
	}
	defer file.Close()
	audio, err := io.ReadAll(file)
	if err != nil {
		return nil, "", "Failed to read the uploaded file."
	}
	return audio, format, ""
}

func formValue(form *multipart.Form, field string) string {
	if values := form.Value[field]; len(values) > 0 {
		return strings.TrimSpace(values[0])
	}
	return ""
}

// writeTranscriptionFailure answers a failed transcription: 503 while the
// engine downloads, 400 for audio it cannot decode, 504 on timeout, else 500.
func (router *RouterImpl) writeTranscriptionFailure(w http.ResponseWriter, err error) {
	var notReady *stt.NotReadyError
	switch {
	case errors.As(err, &notReady):
		router.logger.Warn("local transcription assets not ready", "detail", notReady.Error())
		w.Header().Set("Retry-After", strconv.Itoa(stt.RetryAfterSeconds))
		middlewares.WriteJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: notReady.Error()})
	case errors.Is(err, stt.ErrUnreadableAudio):
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case errors.Is(err, context.DeadlineExceeded):
		router.logger.Error("local transcription timed out", err)
		middlewares.WriteJSON(w, http.StatusGatewayTimeout, ErrorResponse{Error: "Local transcription timed out"})
	default:
		router.logger.Error("local transcription failed", err)
		middlewares.WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to transcribe the audio locally"})
	}
}

// writeTranscript answers with the transcript in the requested format.
func writeTranscript(w http.ResponseWriter, req transcriptionRequest, t stt.Transcript) {
	switch req.format {
	case types.CreateTranscriptionRequestResponseFormatText:
		writeData(w, http.StatusOK, contentTypePlainText, []byte(t.Text))
	case types.CreateTranscriptionRequestResponseFormatSrt:
		writeData(w, http.StatusOK, contentTypePlainText, []byte(t.SRT()))
	case types.CreateTranscriptionRequestResponseFormatVtt:
		writeData(w, http.StatusOK, contentTypePlainText, []byte(t.VTT()))
	case types.CreateTranscriptionRequestResponseFormatVerboseJSON:
		middlewares.WriteJSON(w, http.StatusOK, verboseTranscription(t, req))
	default:
		middlewares.WriteJSON(w, http.StatusOK, types.CreateTranscriptionResponseJSON{Text: t.Text})
	}
}

// verboseTranscription is the verbose_json answer, with the segments and the
// words the request asked to be timed.
func verboseTranscription(t stt.Transcript, req transcriptionRequest) types.CreateTranscriptionResponseVerboseJSON {
	verbose := types.CreateTranscriptionResponseVerboseJSON{Language: t.Language, Duration: float32(t.Duration), Text: t.Text}
	if req.segments {
		segments := make([]types.TranscriptionSegment, 0, len(t.Segments))
		for _, s := range t.Segments {
			segments = append(segments, types.TranscriptionSegment{
				ID: s.ID, Start: float32(s.Start), End: float32(s.End), Text: s.Text,
				Tokens: []int{}, Temperature: req.job.Temperature,
			})
		}
		verbose.Segments = &segments
	}
	if req.job.Words {
		words := make([]types.TranscriptionWord, 0, len(t.Words))
		for _, word := range t.Words {
			words = append(words, types.TranscriptionWord{Word: word.Word, Start: float32(word.Start), End: float32(word.End)})
		}
		verbose.Words = &words
	}
	return verbose
}
