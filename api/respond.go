package api

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

// writeData writes body as the response with the given status. Content-Type
// is set only when the response does not already carry one.
func writeData(w http.ResponseWriter, status int, contentType string, body []byte) {
	if contentType != "" && len(w.Header()["Content-Type"]) == 0 {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// writeDataFromReader relays reader as the response body with the given status,
// length and content type.
func writeDataFromReader(w http.ResponseWriter, status int, contentLength int64, contentType string, reader io.Reader) {
	if contentType != "" && len(w.Header()["Content-Type"]) == 0 {
		w.Header().Set("Content-Type", contentType)
	}
	if contentLength >= 0 && w.Header().Get("Content-Length") == "" {
		w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	}
	w.WriteHeader(status)
	_, _ = io.Copy(w, reader)
}

const (
	capabilityDisabledLogFormat     = "%s api not enabled"
	capabilityDisabledMessageFormat = "The %s API is not enabled. Set %s=true to enable it."
)

// capabilityEnabled reports whether an opt-in API is switched on, logging and
// writing the 404 that names its env var when it is not.
func (router *RouterImpl) capabilityEnabled(w http.ResponseWriter, enabled bool, apiName, envVar string) bool {
	if enabled {
		return true
	}
	router.logger.Error(fmt.Sprintf(capabilityDisabledLogFormat, strings.ToLower(apiName)), nil)
	middlewares.WriteJSON(w, http.StatusNotFound, ErrorResponse{Error: fmt.Sprintf(capabilityDisabledMessageFormat, apiName, envVar)})
	return false
}

// audioEnabled gates the Audio API on AUDIO_ENABLED.
func (router *RouterImpl) audioEnabled(w http.ResponseWriter) bool {
	return router.capabilityEnabled(w, router.cfg.AudioEnabled, "Audio", "AUDIO_ENABLED")
}

// transcriptionsEnabled gates transcription on TRANSCRIPTIONS_ENABLED and the
// local engine main builds for it.
func (router *RouterImpl) transcriptionsEnabled(w http.ResponseWriter) bool {
	return router.capabilityEnabled(w, router.cfg.TranscriptionsEnabled && router.stt != nil, "Transcriptions", "TRANSCRIPTIONS_ENABLED")
}

// videosEnabled gates the Videos API on VIDEOS_ENABLED.
func (router *RouterImpl) videosEnabled(w http.ResponseWriter) bool {
	return router.capabilityEnabled(w, router.cfg.VideosEnabled, "Videos", "VIDEOS_ENABLED")
}

// imagesEnabled gates the Images API on IMAGES_ENABLED.
func (router *RouterImpl) imagesEnabled(w http.ResponseWriter) bool {
	return router.capabilityEnabled(w, router.cfg.ImagesEnabled, "Images", "IMAGES_ENABLED")
}
