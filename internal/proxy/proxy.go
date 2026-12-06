package proxy

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// Response bodies up to maxLoggedBodySize are debug-logged, and pretty-printed
// when they are JSON of at most maxPrettyPrintedBodySize. Request previews are
// cut at maxRequestPreviewSize.
const (
	maxLoggedBodySize        = 4096
	maxPrettyPrintedBodySize = 2048
	maxRequestPreviewSize    = 1024
)

const (
	contentTypeJSON         = "application/json"
	contentTypeEventStream  = "text/event-stream"
	transferEncodingChunked = "chunked"
	contentEncodingGzip     = "gzip"
)

const (
	truncatedPreviewSuffix = "... (truncated)"
	bodyTooLargeNote       = "... (response too large for logging)"
	gzipUndecodableFormat  = "... (gzip body could not be decompressed: %v)"
)

// DevRequestModifier implements request modification for development
type DevRequestModifier struct {
	logger logger.Logger
	cfg    *config.Config
}

// DevResponseModifier implements response modification for development
type DevResponseModifier struct {
	logger logger.Logger
}

// NewDevRequestModifier creates a new DevRequestModifier
func NewDevRequestModifier(l logger.Logger, cfg *config.Config) *DevRequestModifier {
	return &DevRequestModifier{
		logger: l,
		cfg:    cfg,
	}
}

// NewDevResponseModifier creates a new DevResponseModifier
func NewDevResponseModifier(l logger.Logger) *DevResponseModifier {
	return &DevResponseModifier{
		logger: l,
	}
}

func (m *DevRequestModifier) Modify(req *http.Request) error {
	if req == nil || req.Body == nil {
		return nil
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		m.logger.Error("failed to read request body", err)
		return err
	}

	bodyBuffer := bytes.NewBuffer(body)

	bodyPreview := m.createSmartBodyPreview(body)

	m.logger.Debug("proxy request",
		"method", req.Method,
		"url", req.URL.String(),
		"content_length", len(body),
		"body_preview", bodyPreview,
	)

	req.Body = io.NopCloser(bodyBuffer)
	req.ContentLength = int64(bodyBuffer.Len())

	return nil
}

// truncateWords truncates text to the specified number of words
func (m *DevRequestModifier) truncateWords(text string, maxWords int) string {
	if maxWords <= 0 {
		return ""
	}

	words := strings.Fields(text)
	if len(words) <= maxWords {
		return text
	}

	return strings.Join(words[:maxWords], " ") + "..."
}

// truncatePreview caps a request preview at maxRequestPreviewSize bytes.
func truncatePreview(preview string) string {
	if len(preview) <= maxRequestPreviewSize {
		return preview
	}
	return preview[:maxRequestPreviewSize] + truncatedPreviewSuffix
}

// createSmartBodyPreview creates an intelligent preview of the request body
func (m *DevRequestModifier) createSmartBodyPreview(body []byte) string {
	var chatReq types.CreateChatCompletionRequest
	if err := json.Unmarshal(body, &chatReq); err != nil {
		return truncatePreview(string(body))
	}

	return m.truncateChatCompletionRequest(chatReq)
}

// truncateChatCompletionRequest applies smart truncation to chat completion requests
func (m *DevRequestModifier) truncateChatCompletionRequest(req types.CreateChatCompletionRequest) string {
	maxWords := m.cfg.DebugContentTruncateWords
	maxMessages := m.cfg.DebugMaxMessages

	displayReq := req

	if len(displayReq.Messages) > maxMessages {
		displayReq.Messages = displayReq.Messages[:maxMessages]
	}

	for i := range displayReq.Messages {
		if content, err := displayReq.Messages[i].Content.AsMessageContent0(); err == nil && content != "" {
			truncated := m.truncateWords(content, maxWords)
			if err := displayReq.Messages[i].Content.FromMessageContent0(truncated); err != nil {
				m.logger.Debug("failed to set truncated content", "error", err)
			}
		}
	}

	truncatedBytes, err := json.Marshal(displayReq)
	if err != nil {
		return truncatePreview(fmt.Sprintf("%+v", req))
	}

	preview := string(truncatedBytes)
	if len(displayReq.Messages) < len(req.Messages) {
		preview = strings.TrimSuffix(preview, "}") +
			fmt.Sprintf(",\"_truncated\":\"showing %d of %d messages\"}", len(displayReq.Messages), len(req.Messages))
	}

	return preview
}

func (m *DevResponseModifier) Modify(resp *http.Response) error {
	if resp == nil || resp.Body == nil {
		return nil
	}

	contentType := resp.Header.Get("Content-Type")
	transferEncoding := resp.Header.Get("Transfer-Encoding")

	isStreaming := contentType == contentTypeEventStream ||
		(transferEncoding == transferEncodingChunked && contentType != contentTypeJSON) ||
		(resp.ContentLength == -1 && contentType != contentTypeJSON)

	if isStreaming {
		m.logger.Debug("proxy streaming response",
			"status", resp.Status,
			"content_type", contentType,
			"transfer_encoding", transferEncoding,
			"streaming", true,
		)
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		m.logger.Error("failed to read response body", err)
		return err
	}

	m.logger.Debug("proxy response",
		"status", resp.Status,
		"content_length", len(body),
		"content_type", contentType,
		"body", loggableBody(resp.Header, body),
	)

	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))

	return nil
}

// loggableBody renders a response body for the debug log: a placeholder when it
// is too large, a note when its gzip encoding cannot be decoded, otherwise the
// decoded text, pretty-printed when it is small JSON.
func loggableBody(header http.Header, body []byte) string {
	if len(body) > maxLoggedBodySize {
		return bodyTooLargeNote
	}
	if header.Get("Content-Encoding") == contentEncodingGzip {
		decoded, err := gunzip(body)
		if err != nil {
			return fmt.Sprintf(gzipUndecodableFormat, err)
		}
		body = decoded
	}
	return prettyPrintJSON(body)
}

func gunzip(body []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

// prettyPrintJSON indents JSON of at most maxPrettyPrintedBodySize and returns
// anything else unchanged.
func prettyPrintJSON(body []byte) string {
	var indented bytes.Buffer
	if len(body) > maxPrettyPrintedBodySize || json.Indent(&indented, body, "", "  ") != nil {
		return string(body)
	}
	return indented.String()
}
