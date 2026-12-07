package config_test

import (
	"testing"
	"time"

	assert "github.com/stretchr/testify/assert"

	envconfig "github.com/sethvargo/go-envconfig"

	config "github.com/inference-gateway/inference-gateway/config"
	client "github.com/inference-gateway/inference-gateway/providers/client"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	registry "github.com/inference-gateway/inference-gateway/providers/registry"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

func defaultProviders(overrides map[types.Provider]func(*registry.ProviderConfig)) map[types.Provider]*registry.ProviderConfig {
	providers := make(map[types.Provider]*registry.ProviderConfig, len(registry.Registry))
	for id, defaults := range registry.Registry {
		cp := *defaults
		if override, ok := overrides[id]; ok {
			override(&cp)
		}
		providers[id] = &cp
	}
	return providers
}

func defaultConfig(mutate func(*config.Config)) config.Config {
	cfg := config.Config{
		Environment:               constants.EnvironmentProduction,
		AllowedModels:             "",
		AudioEnabled:              false,
		AudioLocalAutoDownload:    true,
		AudioLocalMaxConcurrency:  2,
		AudioLocalTimeout:         300,
		DebugContentTruncateWords: 10,
		DebugMaxMessages:          100,
		Telemetry: &config.TelemetryConfig{
			Enabled:             false,
			MetricsHost:         "127.0.0.1",
			MetricsPort:         "9464",
			TracingOtlpEndpoint: "http://localhost:4318",
		},
		MCP: &config.MCPConfig{
			Enabled:                false,
			Expose:                 false,
			Servers:                "",
			ToolMode:               "selector",
			ClientTimeout:          5 * time.Second,
			DialTimeout:            3 * time.Second,
			TlsHandshakeTimeout:    3 * time.Second,
			ResponseHeaderTimeout:  3 * time.Second,
			ExpectContinueTimeout:  1 * time.Second,
			RequestTimeout:         5 * time.Second,
			MaxRetries:             3,
			RetryInterval:          5 * time.Second,
			InitialBackoff:         1 * time.Second,
			EnableReconnect:        true,
			ReconnectInterval:      30 * time.Second,
			PollingEnabled:         true,
			PollingInterval:        30 * time.Second,
			PollingTimeout:         5 * time.Second,
			DisableHealthcheckLogs: true,
		},
		A2A: &config.A2AConfig{
			Enabled:             false,
			Agents:              "",
			ResourceUrl:         "",
			ClientTimeout:       30 * time.Second,
			StreamIdleTimeout:   5 * time.Minute,
			CardRefreshInterval: 5 * time.Minute,
		},
		Guardrails: &config.GuardrailsConfig{
			Enabled:         false,
			PolicyDir:       "",
			FailMode:        "closed",
			ExternalUrl:     "",
			ExternalTimeout: 5 * time.Second,
		},
		Auth: &config.AuthConfig{
			Enabled:      false,
			OidcIssuer:   "",
			OidcClientId: "",
			OidcAudience: "",
		},
		Server: &config.ServerConfig{
			Host:               "127.0.0.1",
			Port:               "8080",
			ReadTimeout:        30 * time.Second,
			WriteTimeout:       30 * time.Second,
			IdleTimeout:        120 * time.Second,
			MaxRequestBodySize: 10485760,
		},
		Routing: &config.RoutingConfig{
			Enabled:    false,
			ConfigPath: "",
		},
		Client: &client.ClientConfig{
			ClientMaxIdleConns:          20,
			ClientMaxIdleConnsPerHost:   20,
			ClientIdleConnTimeout:       30 * time.Second,
			ClientTlsMinVersion:         "TLS12",
			ClientDisableCompression:    true,
			ClientResponseHeaderTimeout: 10 * time.Second,
			ClientExpectContinueTimeout: 1 * time.Second,
		},
		Providers: defaultProviders(nil),
	}
	if mutate != nil {
		mutate(&cfg)
	}
	return cfg
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name          string
		env           map[string]string
		expectedCfg   config.Config
		expectedError string
	}{
		{
			name:        "Success_Defaults",
			env:         map[string]string{},
			expectedCfg: defaultConfig(nil),
		},
		{
			name: "Success_AllEnvVariablesSet",
			env: map[string]string{
				"TELEMETRY_ENABLED":              "true",
				"TELEMETRY_METRICS_PUSH_ENABLED": "true",
				"ENVIRONMENT":                    constants.EnvironmentDevelopment,
				"SERVER_HOST":                    "localhost",
				"SERVER_PORT":                    "9090",
				"SERVER_READ_TIMEOUT":            "60s",
				"SERVER_WRITE_TIMEOUT":           "60s",
				"SERVER_IDLE_TIMEOUT":            "180s",
				"OLLAMA_API_URL":                 "http://custom-ollama:8080",
				"GROQ_API_KEY":                   "groq123",
				"OPENAI_API_KEY":                 "openai123",
			},
			expectedCfg: defaultConfig(func(cfg *config.Config) {
				cfg.Environment = constants.EnvironmentDevelopment
				cfg.Telemetry.Enabled = true
				cfg.Telemetry.MetricsPushEnabled = true
				cfg.Telemetry.MetricsHost = "localhost"
				cfg.Server.Host = "localhost"
				cfg.Server.Port = "9090"
				cfg.Server.ReadTimeout = 60 * time.Second
				cfg.Server.WriteTimeout = 60 * time.Second
				cfg.Server.IdleTimeout = 180 * time.Second
				cfg.Providers = defaultProviders(map[types.Provider]func(*registry.ProviderConfig){
					constants.OllamaID: func(p *registry.ProviderConfig) { p.URL = "http://custom-ollama:8080" },
					constants.GroqID:   func(p *registry.ProviderConfig) { p.Token = "groq123" },
					constants.OpenaiID: func(p *registry.ProviderConfig) { p.Token = "openai123" },
				})
			}),
		},
		{
			name: "PartialEnvVariables",
			env: map[string]string{
				"TELEMETRY_ENABLED": "true",
				"ENVIRONMENT":       constants.EnvironmentDevelopment,
				"OLLAMA_API_URL":    "http://custom-ollama:8080",
			},
			expectedCfg: defaultConfig(func(cfg *config.Config) {
				cfg.Environment = constants.EnvironmentDevelopment
				cfg.Telemetry.Enabled = true
				cfg.Providers = defaultProviders(map[types.Provider]func(*registry.ProviderConfig){
					constants.OllamaID: func(p *registry.ProviderConfig) { p.URL = "http://custom-ollama:8080" },
				})
			}),
		},
		{
			name: "Error_InvalidServerReadTimeout",
			env: map[string]string{
				"SERVER_READ_TIMEOUT": "invalid",
			},
			expectedError: "Server: ReadTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidServerWriteTimeout",
			env: map[string]string{
				"SERVER_WRITE_TIMEOUT": "invalid",
			},
			expectedError: "Server: WriteTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidServerIdleTimeout",
			env: map[string]string{
				"SERVER_IDLE_TIMEOUT": "invalid",
			},
			expectedError: "Server: IdleTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidClientIdleConnTimeout",
			env: map[string]string{
				"CLIENT_IDLE_CONN_TIMEOUT": "invalid",
			},
			expectedError: "Client: ClientIdleConnTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidClientResponseHeaderTimeout",
			env: map[string]string{
				"CLIENT_RESPONSE_HEADER_TIMEOUT": "invalid",
			},
			expectedError: "Client: ClientResponseHeaderTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidClientExpectContinueTimeout",
			env: map[string]string{
				"CLIENT_EXPECT_CONTINUE_TIMEOUT": "invalid",
			},
			expectedError: "Client: ClientExpectContinueTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidMCPClientTimeout",
			env: map[string]string{
				"MCP_CLIENT_TIMEOUT": "invalid",
			},
			expectedError: "MCP: ClientTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidMCPDialTimeout",
			env: map[string]string{
				"MCP_DIAL_TIMEOUT": "invalid",
			},
			expectedError: "MCP: DialTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidMCPTlsHandshakeTimeout",
			env: map[string]string{
				"MCP_TLS_HANDSHAKE_TIMEOUT": "invalid",
			},
			expectedError: "MCP: TlsHandshakeTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidMCPResponseHeaderTimeout",
			env: map[string]string{
				"MCP_RESPONSE_HEADER_TIMEOUT": "invalid",
			},
			expectedError: "MCP: ResponseHeaderTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidMCPExpectContinueTimeout",
			env: map[string]string{
				"MCP_EXPECT_CONTINUE_TIMEOUT": "invalid",
			},
			expectedError: "MCP: ExpectContinueTimeout: time: invalid duration \"invalid\"",
		},
		{
			name: "Error_InvalidMCPRequestTimeout",
			env: map[string]string{
				"MCP_REQUEST_TIMEOUT": "invalid",
			},
			expectedError: "MCP: RequestTimeout: time: invalid duration \"invalid\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			lookuper := envconfig.MapLookuper(tt.env)

			result, err := cfg.Load(lookuper)

			if tt.expectedError != "" {
				assert.EqualError(t, err, tt.expectedError)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedCfg, result)
		})
	}
}

func TestLoadImagesEnabledDeprecatedAlias(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		expected bool
	}{
		{
			name:     "deprecated alias honoured when current name unset",
			env:      map[string]string{config.EnvImagesEnabledDeprecated: "true"},
			expected: true,
		},
		{
			name: "current name wins over deprecated alias",
			env: map[string]string{
				config.EnvImagesEnabled:           "false",
				config.EnvImagesEnabledDeprecated: "true",
			},
			expected: false,
		},
		{
			name:     "current name still works on its own",
			env:      map[string]string{config.EnvImagesEnabled: "true"},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			result, err := cfg.Load(envconfig.MapLookuper(tt.env))

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result.ImagesEnabled)
		})
	}
}

const (
	envServerHost           = "SERVER_HOST"
	envTelemetryMetricsHost = "TELEMETRY_METRICS_HOST"
	envTelemetryMetricsPort = "TELEMETRY_METRICS_PORT"
)

func TestTelemetryMetricsAddr(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		expected string
	}{
		{
			name:     "defaults to the loopback server host",
			env:      map[string]string{},
			expected: "127.0.0.1:9464",
		},
		{
			name:     "follows a non-loopback server host",
			env:      map[string]string{envServerHost: "0.0.0.0"},
			expected: "0.0.0.0:9464",
		},
		{
			name:     "empty metrics host falls back to the server host",
			env:      map[string]string{envServerHost: "localhost", envTelemetryMetricsHost: ""},
			expected: "localhost:9464",
		},
		{
			name: "explicit metrics host and port win over the server host",
			env: map[string]string{
				envServerHost:           "0.0.0.0",
				envTelemetryMetricsHost: "10.0.0.5",
				envTelemetryMetricsPort: "9100",
			},
			expected: "10.0.0.5:9100",
		},
		{
			name:     "brackets an ipv6 host",
			env:      map[string]string{envServerHost: "::1"},
			expected: "[::1]:9464",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			result, err := cfg.Load(envconfig.MapLookuper(tt.env))

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result.Telemetry.MetricsAddr())
		})
	}
}

func TestLoadDoesNotMutateRegistryDefaults(t *testing.T) {
	originalURL := registry.Registry[constants.OllamaID].URL
	originalToken := registry.Registry[constants.GroqID].Token

	cfg := &config.Config{}
	_, err := cfg.Load(envconfig.MapLookuper(map[string]string{
		"OLLAMA_API_URL": "http://mutated:1234",
		"GROQ_API_KEY":   "leaked-token",
	}))

	assert.NoError(t, err)
	assert.Equal(t, originalURL, registry.Registry[constants.OllamaID].URL)
	assert.Equal(t, originalToken, registry.Registry[constants.GroqID].Token)
}

const endpointPassword = "s3cret"

func TestLoadRejectsCredentialsInResourceURLs(t *testing.T) {
	for _, env := range []string{config.EnvA2AResourceURL, config.EnvMCPResourceURL} {
		t.Run(env, func(t *testing.T) {
			cfg := &config.Config{}
			_, err := cfg.Load(envconfig.MapLookuper(map[string]string{
				env: "https://user:" + endpointPassword + "@gateway.example.com/a2a",
			}))

			assert.EqualError(t, err, env+" must not carry credentials: it is published without authentication")
			assert.NotContains(t, err.Error(), endpointPassword)
		})
	}
}

func TestStringRedactsEndpointCredentials(t *testing.T) {
	cfg := config.Config{
		MCP: &config.MCPConfig{Servers: "time=http://user:" + endpointPassword + "@mcp-time:8081/mcp"},
		A2A: &config.A2AConfig{Agents: "mock=http://user:" + endpointPassword + "@mock-agent:8080,http://mock-agent-b:8080"},
	}

	rendered := cfg.String()

	assert.NotContains(t, rendered, endpointPassword)
	assert.Contains(t, rendered, "Servers:time=http://user:xxxxx@mcp-time:8081/mcp")
	assert.Contains(t, rendered, "Agents:mock=http://user:xxxxx@mock-agent:8080,http://mock-agent-b:8080")
}
