package routing

import (
	"testing"

	assert "github.com/stretchr/testify/assert"

	modelsdev "github.com/inference-gateway/inference-gateway/providers/modelsdev"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

func TestFilterModels(t *testing.T) {
	t.Cleanup(modelsdev.Stub(map[string]modelsdev.Entry{"minimax/MiniMax-M2": {Status: modelsdev.StatusDeprecated}}))
	models := []types.Model{
		{ID: "openai/gpt-nonexistent"},
		{ID: "groq/llama-3.3-70b"},
		{ID: "ollama/phi3"},
		{ID: "minimax/MiniMax-M2"},
	}

	tests := []struct {
		name           string
		allowed        string
		disallowed     string
		showDeprecated bool
		expected       []string
	}{
		{
			name:     "no filters hides deprecated models",
			expected: []string{"openai/gpt-nonexistent", "groq/llama-3.3-70b", "ollama/phi3"},
		},
		{
			name:           "show deprecated returns everything",
			showDeprecated: true,
			expected:       []string{"openai/gpt-nonexistent", "groq/llama-3.3-70b", "ollama/phi3", "minimax/MiniMax-M2"},
		},
		{
			name:     "allow list keeps a deprecated model",
			allowed:  "MiniMax-M2",
			expected: []string{"minimax/MiniMax-M2"},
		},
		{
			name:           "disallow list still applies to shown deprecated models",
			disallowed:     "MiniMax-M2",
			showDeprecated: true,
			expected:       []string{"openai/gpt-nonexistent", "groq/llama-3.3-70b", "ollama/phi3"},
		},
		{
			name:     "allow list by full id",
			allowed:  "openai/gpt-nonexistent",
			expected: []string{"openai/gpt-nonexistent"},
		},
		{
			name:     "allow list by bare model name case-insensitive",
			allowed:  "GPT-NONEXISTENT, phi3",
			expected: []string{"openai/gpt-nonexistent", "ollama/phi3"},
		},
		{
			name:       "disallow list removes matches",
			disallowed: "phi3",
			expected:   []string{"openai/gpt-nonexistent", "groq/llama-3.3-70b"},
		},
		{
			name:       "allow list wins over disallow list",
			allowed:    "phi3",
			disallowed: "phi3",
			expected:   []string{"ollama/phi3"},
		},
		{
			name:           "whitespace-only allow list passes everything",
			allowed:        " , ",
			showDeprecated: true,
			expected:       []string{"openai/gpt-nonexistent", "groq/llama-3.3-70b", "ollama/phi3", "minimax/MiniMax-M2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := FilterModels(models, tt.allowed, tt.disallowed, tt.showDeprecated)
			ids := make([]string, 0, len(filtered))
			for _, m := range filtered {
				ids = append(ids, m.ID)
			}
			assert.Equal(t, tt.expected, ids)
		})
	}
}

func TestModelMatches(t *testing.T) {
	set := ParseModelSet("gpt-4o, anthropic/claude-3")

	assert.True(t, set["gpt-4o"])
	assert.True(t, ModelMatches(set, "openai/GPT-4o"))
	assert.True(t, ModelMatches(set, "gpt-4o"))
	assert.True(t, ModelMatches(set, "Anthropic/Claude-3"))
	assert.False(t, ModelMatches(set, "openai/gpt-3.5"))
	assert.False(t, ModelMatches(set, ""))
}

func TestModelDenied(t *testing.T) {
	tests := []struct {
		name       string
		allowed    string
		disallowed string
		model      string
		expected   string
	}{
		{name: "no policy", model: "openai/gpt-4o", expected: ""},
		{name: "allowed match", allowed: "openai/gpt-4o-mini", model: "openai/gpt-4o-mini", expected: ""},
		{name: "allowed miss", allowed: "openai/gpt-4o-mini", model: "openai/gpt-4o", expected: ModelNotAllowedReason},
		{name: "allowed wins over disallowed", allowed: "openai/gpt-4o", disallowed: "openai/gpt-4o", model: "openai/gpt-4o", expected: ""},
		{name: "disallowed match", disallowed: "gpt-4o", model: "openai/GPT-4o", expected: ModelDisallowedReason},
		{name: "disallowed miss", disallowed: "gpt-4o", model: "openai/gpt-4o-mini", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, ModelDenied(tt.allowed, tt.disallowed, tt.model))
		})
	}
}
