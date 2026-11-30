package config

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func TestStartupLogLineIsValidJSONWithZapKeys(t *testing.T) {
	const quotedProvider = `bad"provider`
	const msg = "provider is not configured"

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{ReplaceAttr: matchZapKeys}))
	logger.Info(msg, startupProviderKey, quotedProvider)

	var line map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &line), buf.String())
	assert.Equal(t, "info", line[slog.LevelKey])
	assert.Equal(t, msg, line[slog.MessageKey])
	assert.Equal(t, quotedProvider, line[startupProviderKey])
	assert.NotEmpty(t, line[startupTimestampKey])
	assert.NotContains(t, line, slog.TimeKey)
}
