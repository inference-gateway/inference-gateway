package proxy

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

const (
	compactJSON  = `{"id":"chatcmpl-1"}`
	indentedJSON = "{\n  \"id\": \"chatcmpl-1\"\n}"
	plainText    = "upstream says hello"
)

func gzipBytes(t *testing.T, data string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	_, err := writer.Write([]byte(data))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return buf.Bytes()
}

func gzipHeader() http.Header {
	header := http.Header{}
	header.Set("Content-Type", contentTypeJSON)
	header.Set("Content-Encoding", contentEncodingGzip)
	return header
}

// TestLoggableBody asserts how each kind of upstream response body is rendered
// in the proxy debug log line.
func TestLoggableBody(t *testing.T) {
	gzippedJSON := gzipBytes(t, compactJSON)

	tests := []struct {
		name   string
		header http.Header
		body   []byte
		want   string
	}{
		{"plain json is pretty-printed", http.Header{}, []byte(compactJSON), indentedJSON},
		{"gzip json is decompressed and pretty-printed", gzipHeader(), gzippedJSON, indentedJSON},
		{"plain text is logged unchanged", http.Header{}, []byte(plainText), plainText},
		{"broken gzip header is reported", gzipHeader(), []byte(plainText), fmt.Sprintf(gzipUndecodableFormat, gzip.ErrHeader)},
		{"truncated gzip stream is reported", gzipHeader(), gzippedJSON[:len(gzippedJSON)/2], fmt.Sprintf(gzipUndecodableFormat, io.ErrUnexpectedEOF)},
		{"oversized body gets a placeholder", http.Header{}, make([]byte, maxLoggedBodySize+1), bodyTooLargeNote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, loggableBody(tt.header, tt.body))
		})
	}
}

// TestDevResponseModifier_KeepsProxiedBytes asserts logging never alters what
// the client receives: a gzip body is handed on still compressed.
func TestDevResponseModifier_KeepsProxiedBytes(t *testing.T) {
	gzippedJSON := gzipBytes(t, compactJSON)
	resp := &http.Response{
		Header:        gzipHeader(),
		Body:          io.NopCloser(bytes.NewReader(gzippedJSON)),
		ContentLength: int64(len(gzippedJSON)),
	}

	require.NoError(t, NewDevResponseModifier(logger.NewNoopLogger()).Modify(resp))

	got, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, gzippedJSON, got)
	assert.Equal(t, int64(len(gzippedJSON)), resp.ContentLength)
}
