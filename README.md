<div align="center">

<img src="https://avatars.githubusercontent.com/u/195813097?s=200&v=4" width="96" alt="Inference Gateway Logo" />

# Inference Gateway

<p><strong>An open-source, cloud-native, high-performance gateway unifying multiple LLM providers behind one OpenAI-compatible API</strong></p>

<a href="https://github.com/inference-gateway/inference-gateway/actions/workflows/ci.yml?query=branch%3Amain">
<img src="https://github.com/inference-gateway/inference-gateway/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI Status"/></a>
<a href="https://github.com/inference-gateway/inference-gateway/releases">
<img src="https://img.shields.io/github/v/release/inference-gateway/inference-gateway?color=7C3AED&style=flat-square" alt="Version"/></a>
<a href="https://github.com/inference-gateway/inference-gateway/blob/main/LICENSE">
<img src="https://img.shields.io/github/license/inference-gateway/inference-gateway?color=blue&style=flat-square" alt="License"/></a>
<a href="https://github.com/inference-gateway/inference-gateway/blob/main/go.mod">
<img alt="Go Version"
src="https://img.shields.io/github/go-mod/go-version/inference-gateway/inference-gateway?color=00ADD8&style=flat-square&logo=go"/></a>
<a href="https://docs.inference-gateway.com">
<img src="https://img.shields.io/badge/docs-inference--gateway.com-7C3AED?style=flat-square" alt="Docs"/></a>

[📖 Documentation](https://docs.inference-gateway.com) ·
[🚀 Getting Started](https://docs.inference-gateway.com/getting-started) ·
[💬 Discussions](https://github.com/orgs/inference-gateway/discussions) ·
[🐛 Issues](https://github.com/inference-gateway/inference-gateway/issues)

<br/>

<img src="./assets/terminal-quickstart.svg" width="950"
alt="Quick start: run the gateway with Docker, then install the CLI and chat" />

</div>

The Inference Gateway is a proxy server designed to facilitate access to various
language model APIs. It allows users to interact with different language models
through a unified interface, simplifying the configuration and the process of
sending requests and receiving responses from multiple LLMs, enabling an easy
use of Mixture of Experts.

- [Key Features](#key-features)
- [Overview](#overview)
- [API Endpoints](#api-endpoints)
- [Installation](#installation)
- [Middleware Control and Bypass Mechanisms](#middleware-control-and-bypass-mechanisms)
- [Model Context Protocol (MCP) Integration](#model-context-protocol-mcp-integration)
- [Agent-to-Agent (A2A) Server](#agent-to-agent-a2a-server)
- [Metrics and Observability](#metrics-and-observability)
- [Supported API's](#supported-apis)
- [Configuration](#configuration)
- [Examples](#examples)
- [SDKs](#sdks)
- [CLI Tool](#cli-tool)
- [Contributing](#contributing)
- [License](#license)

## Key Features

| Feature                          | Description                                                                                                                                                                                                                                |
| -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 🔀 **Unified API**               | One OpenAI-compatible endpoint for OpenAI, Anthropic, Groq, Cohere, Ollama, Ollama Cloud, llama.cpp, Cloudflare, DeepSeek, ElevenLabs, Google, Mistral, MiniMax, Moonshot, Nvidia, Z.ai, WebWright, Mirelo, GreenPT, MartLLM, and NexRoute |
| 🔧 **Tool-use Support**          | Function calling capabilities across supported providers with a unified API                                                                                                                                                                |
| 🌐 **MCP Support**               | Full Model Context Protocol integration - tools from MCP servers are discovered and exposed to LLMs automatically, and the gateway itself can serve them as an MCP server on `POST /mcp`                                                   |
| 🤝 **A2A Server**                | The gateway as an Agent-to-Agent server: one card and one `POST /a2a` endpoint relaying every call to the registered agent that owns it, through the same auth, guardrails and telemetry                                                   |
| 🚦 **Guardrails**                | OPA/Rego policies, secret and PII detection, and an optional external guardrail service - applied to requests, responses, MCP tool calls and relayed A2A calls                                                                             |
| 🌊 **Streaming**                 | Real-time token streaming from all supported providers                                                                                                                                                                                     |
| 🖼️ **Vision / Multimodal**       | Process images alongside text with vision-capable models                                                                                                                                                                                   |
| ⚙️ **Environment Configuration** | Configure API keys and URLs entirely through environment variables                                                                                                                                                                         |
| 🐳 **Docker & Compose**          | First-class container support for easy setup and deployment                                                                                                                                                                                |
| ☸️ **Kubernetes Ready**          | Deploy with the [Inference Gateway Operator](https://github.com/inference-gateway/operator) and scale horizontally with [HPA](https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/)                                  |
| 📊 **OpenTelemetry**             | Prometheus metrics following the GenAI semantic conventions, plus an OTLP push endpoint                                                                                                                                                    |
| 🛡️ **Enterprise Ready**          | OIDC authentication, authorization, configurable timeouts, and TLS support                                                                                                                                                                 |
| 🌿 **Lightweight**               | Essential libraries and runtime only - a ~10MB compressed download with minimal resource footprint                                                                                                                                         |
| 🔒 **Privacy First**             | Self-hosted, zero data collection, Apache 2.0 licensed                                                                                                                                                                                     |
| ⌨️ **CLI Tool**                  | An [agentic command-line interface](https://github.com/inference-gateway/cli) for managing and interacting with the gateway                                                                                                                |

Well documented, extensively tested, and actively maintained.

## Overview

You can horizontally scale the Inference Gateway to handle multiple requests
from clients. The Inference Gateway will forward the requests to the respective
provider and return the response to the client.

**Note**: MCP middleware components can be easily toggled on/off via
environment variables (`MCP_ENABLED`) or bypassed per-request using headers
(`X-MCP-Bypass`), giving you full control over which capabilities are active.

**Note**: Vision/multimodal handling is disabled by default. With
`VISION_ENABLED=true` the gateway strips image content only from requests
targeting models its models.dev table lists as text-only input -
models the table does not cover pass images through untouched. With it
disabled, image content is forwarded to the provider untouched.

The following diagram illustrates the flow:

<div align="center">

<img src="./assets/architecture.svg" width="950"
alt="Requests flow from clients through OIDC auth, guardrails, MCP middleware and
the provider router to 18 LLM providers, with tokens streaming back. MCP tool
calls and the POST /mcp server endpoint reach MCP servers through guardrails,
A2A calls on POST /a2a are relayed through auth and guardrails to multiple
registered A2A servers, while OpenTelemetry collects metrics, traces and OTLP pushes from clients" />

</div>

Client is sending:

```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -d '{
    "model": "openai/gpt-5.6",
    "messages": [
      {
        "role": "system",
        "content": "You are a pirate."
      },
      {
        "role": "user",
        "content": "Hello, world! How are you doing today?"
      }
    ]
  }'
```

\*\* Internally the request is proxied to OpenAI, the Inference Gateway inferring the provider by the model name.

You can also send the request explicitly using `?provider=openai` or any other supported provider in the URL.

Finally client receives:

```json
{
  "choices": [
    {
      "finish_reason": "stop",
      "index": 0,
      "message": {
        "content": "Ahoy, matey! 🏴‍☠️ The seas be wild, the sun be bright, and this here pirate be ready to conquer the day! What be yer business, landlubber? 🦜",
        "role": "assistant"
      }
    }
  ],
  "created": 1741821109,
  "id": "chatcmpl-dc24995a-7a6e-4d95-9ab3-279ed82080bb",
  "model": "N/A",
  "object": "chat.completion",
  "usage": {
    "completion_tokens": 0,
    "prompt_tokens": 0,
    "total_tokens": 0
  }
}
```

For streaming the tokens simply add to the request body `stream: true`.

## API Endpoints

| Endpoint                                        | Description                                                                                                                                                                                                                                                                                                                                                                                                          |
| ----------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /health`                                   | Liveness probe, no authentication required                                                                                                                                                                                                                                                                                                                                                                           |
| `GET /v1/models`                                | List models from every configured provider, filterable with `?input_modalities=` and `?output_modalities=` (comma-separated), plus the built-in `local/*` engines whose API is enabled                                                                                                                                                                                                                               |
| `POST /mcp`                                     | The gateway as an MCP server: one JSON-RPC 2.0 endpoint aggregating every configured MCP server, so a client configures a single entry. Opt-in via `MCP_ENABLED=true` **and** `MCP_EXPOSE=true`, otherwise the endpoint returns 403                                                                                                                                                                                  |
| `GET /.well-known/oauth-protected-resource/mcp` | OAuth 2.0 Protected Resource Metadata ([RFC 9728](https://datatracker.ietf.org/doc/html/rfc9728)) for `POST /mcp`, so an MCP client discovers the authorization server on its own. No authentication required - served while `AUTH_ENABLED=true`, `MCP_ENABLED=true` and `MCP_EXPOSE=true`, otherwise 404                                                                                                            |
| `GET /.well-known/agent-card.json`              | The gateway's own A2A agent card: the skills of every agent in `A2A_AGENTS`, ids prefixed `<alias>_`, and one interface per agent naming the alias as its tenant. No authentication required. Opt-in via `A2A_ENABLED=true`, otherwise 404                                                                                                                                                                           |
| `POST /a2a`                                     | The gateway as an A2A server: one JSON-RPC 2.0 endpoint relaying each of the eleven A2A methods to the registered agent the request names, through auth, guardrails and telemetry. Opt-in via `A2A_ENABLED=true`, otherwise 404                                                                                                                                                                                      |
| `GET /a2a/agents`                               | The A2A registry: alias, url, card, reachable and lastSeen of every configured agent. Diagnostic only. Opt-in via `A2A_ENABLED=true`, otherwise 404                                                                                                                                                                                                                                                                  |
| `GET /.well-known/oauth-protected-resource/a2a` | OAuth 2.0 Protected Resource Metadata for `POST /a2a`, the same document as the `/mcp` one with the resource swapped. No authentication required - served while `AUTH_ENABLED=true` and `A2A_ENABLED=true`, otherwise 404                                                                                                                                                                                            |
| `POST /v1/chat/completions`                     | OpenAI-compatible chat completions, streaming and tools included - works with every provider                                                                                                                                                                                                                                                                                                                         |
| `POST /v1/messages`                             | [Anthropic Messages API](https://docs.anthropic.com/en/api/messages) compatibility - the body is relayed byte-for-byte, so `cache_control` and the Anthropic SSE event envelope pass through untouched (Anthropic provider only)                                                                                                                                                                                     |
| `POST /v1/responses`                            | [OpenAI Responses API](https://platform.openai.com/docs/api-reference/responses) compatibility, relayed byte-for-byte (OpenAI provider only)                                                                                                                                                                                                                                                                         |
| `POST /v1/decisions`                            | [OpenAI Decisions API](https://developers.openai.com/api/docs/guides/decisions) compatibility, one request and response shape for every provider: relayed byte-for-byte to OpenAI (`gpt-6-luna`) and translated for Ollama, Ollama Cloud and llama.cpp decision models, i.e. models whose `modalities.output` lists `decisions`. Opt-in via `DECISIONS_ENABLED=true`                                                 |
| `POST /v1/images/generations`                   | [OpenAI Images API](https://platform.openai.com/docs/api-reference/images/create) - generate images. Opt-in via `IMAGES_ENABLED=true` (OpenAI provider only)                                                                                                                                                                                                                                                         |
| `POST /v1/images/edits`                         | Edit an image with an optional mask, `multipart/form-data`. Opt-in via `IMAGES_ENABLED=true`                                                                                                                                                                                                                                                                                                                         |
| `POST /v1/audio/speech`                         | [OpenAI Audio Speech API](https://platform.openai.com/docs/api-reference/audio/createSpeech) - generate speech audio from text. Opt-in via `AUDIO_ENABLED=true` (OpenAI and ElevenLabs providers, or the built-in `local/qwen3-tts` engine - llama.cpp speech is a work in progress and not supported yet)                                                                                                           |
| `POST /v1/audio/transcriptions`                 | [OpenAI Audio Transcriptions API](https://platform.openai.com/docs/api-reference/audio/createTranscription) - transcribe audio into text (`json`, `text`, `srt`, `vtt` or `verbose_json` with word timestamps). Opt-in via `TRANSCRIPTIONS_ENABLED=true` (the built-in `local/whisper-tiny` engine only)                                                                                                             |
| `POST /v1/audio/sfx`                            | Generate a sound effect from a text prompt, or score a video (an https URL or a base64 data URI) with the sound it shows, raw audio out. Gateway extension with no OpenAI counterpart. Opt-in via `AUDIO_ENABLED=true` (ElevenLabs and Mirelo providers)                                                                                                                                                             |
| `POST /v1/audio/music`                          | Compose a music clip from a text prompt, JSON in and raw audio out. Gateway extension with no OpenAI counterpart. Opt-in via `AUDIO_ENABLED=true` (ElevenLabs provider only)                                                                                                                                                                                                                                         |
| `POST /v1/videos`                               | [OpenAI Videos API](https://platform.openai.com/docs/api-reference/videos/create) - create a video generation job, `multipart/form-data`. Opt-in via `VIDEOS_ENABLED=true` (ElevenLabs and Mirelo providers, or the built-in `local/musetalk` lip-sync engine)                                                                                                                                                       |
| `GET /v1/videos/:id`                            | Poll a video generation job. The id returned by `POST /v1/videos` carries the provider (`elevenlabs:gen_abc123`) and must be sent back verbatim                                                                                                                                                                                                                                                                      |
| `GET /v1/videos/:id/content`                    | Download the rendered video once the job is `completed`, 404 before that                                                                                                                                                                                                                                                                                                                                             |
| `POST /v1/metrics`                              | OTLP metrics push. Needs `TELEMETRY_ENABLED` + `TELEMETRY_METRICS_PUSH_ENABLED`                                                                                                                                                                                                                                                                                                                                      |
| `ANY /proxy/:provider/*path`                    | Passthrough to a provider's native API with the API key injected. Answers 403 whenever `ALLOWED_MODELS` or `DISALLOWED_MODELS` is set, because native payloads carry the model in provider-specific places the gateway cannot police. Only `Content-Type`, `Accept`, `Accept-Encoding`, `Content-Length` and `User-Agent` are forwarded from the client - `Cookie`, `X-Forwarded-*` and any other header are dropped |

All `/v1` endpoints resolve the provider from the `provider/model` prefix, or
from an explicit `?provider=` query parameter.

`/v1/models` hides models that models.dev marks as deprecated
(`providers/modelsdev/models.json`, synced via `task modelsdev:sync`) for
every provider. `GET /v1/models?include=deprecated` lists them again, and
`ALLOWED_MODELS` entries are always listed. Requests naming a deprecated model
are still forwarded.

`GET /v1/models?input_modalities=audio&output_modalities=text` keeps only the
models whose models.dev modalities contain every listed value (an unknown value
answers 400), so a client learns what a gateway serves without probing gated
routes. Models the community tables do not know are listed unfiltered and
match no filter. The built-in engines appear as `served_by: local` models
while their gate is on: `local/whisper-tiny` (`TRANSCRIPTIONS_ENABLED`),
`local/qwen3-tts` (`AUDIO_ENABLED`) and `local/musetalk` (`VIDEOS_ENABLED`) -
`?provider=local` lists just those.

With `ROUTING_ENABLED=true` and a `ROUTING_CONFIG_PATH` pool file,
`/v1/chat/completions` first resolves logical model aliases against the
round-robin deployment pools - only when `?provider=` is absent - and reports
the pick in the `X-Selected-Provider` and `X-Selected-Model` response headers.

`"reasoning_effort": "none"` on `/v1/chat/completions` is the one switch for
turning a model's reasoning off. Providers that read the field receive it as
is, and for Anthropic, Moonshot and MiniMax the gateway sends their own
`"thinking": {"type": "disabled"}` instead. Whether a model can stop reasoning
is up to its provider, which answers its own error when it cannot. Fields
outside the request schema, such as llama.cpp's `chat_template_kwargs`, are
not forwarded - send engine-specific fields through `/proxy/:provider/*path`.

`GET /v1/videos/:id` and `GET /v1/videos/:id/content` are the exception: they
route by the `provider:` prefix of the video id (`elevenlabs:gen_abc123`)
rather than by a model, with `?provider=` still taking precedence.

Anthropic Messages API:

```bash
curl -X POST http://localhost:8080/v1/messages \
  -d '{
    "model": "anthropic/claude-sonnet-5-5",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Hello, world!"}]
  }'
```

Image generation (requires `IMAGES_ENABLED=true`):

```bash
curl -X POST http://localhost:8080/v1/images/generations \
  -d '{
    "model": "openai/gpt-image-2.6-flare",
    "prompt": "A pirate ship sailing into a neon sunset",
    "n": 1,
    "size": "1024x1024"
  }'
```

Text to speech (requires `AUDIO_ENABLED=true`):

```bash
curl -X POST http://localhost:8080/v1/audio/speech \
  -d '{
    "model": "openai/tts-1-1106",
    "input": "Ahoy! Welcome aboard the Inference Gateway.",
    "voice": "alloy"
  }' -o speech.mp3
```

Local text to speech without any provider - the reserved `local/qwen3-tts`
model is synthesized by the gateway itself via llama.cpp's `llama-tts`
(one-shot, WAV output, supports `reference_audio` voice cloning). With
`AUDIO_LOCAL_AUTO_DOWNLOAD=true` (default) the binary and GGUF models are
fetched in the background at startup into the shared `~/.infer` cache
(`~/.infer/models/tts`, `~/.infer/bin/tools`) - the binary is pinned to one
release and sha256 in the gateway source and is replaced only when the cached
copy does not match that pin - requests answer `503` with `Retry-After` until
assets are ready:

```bash
curl -X POST http://localhost:8080/v1/audio/speech \
  -d '{
    "model": "local/qwen3-tts",
    "input": "Ahoy! Welcome aboard the Inference Gateway."
  }' -o speech.wav
```

Local transcription without any provider - the reserved `local/whisper-tiny`
model is transcribed by the gateway itself via whisper.cpp's `whisper-cli`. With
`TRANSCRIPTIONS_ENABLED=true` the binary and the GGML model are fetched in the
background at startup into the shared `~/.infer` cache (`~/.infer/bin/tools`,
`~/.infer/models/whisper`), both pinned to a sha256 in the gateway source -
requests answer `503` with `Retry-After` until they are ready. It reads flac,
mp3, ogg and wav:

```bash
curl -X POST http://localhost:8080/v1/audio/transcriptions \
  -F file=@speech.wav \
  -F model=local/whisper-tiny
```

> **Containers**: the published image runs as the distroless `nonroot` user
> (uid/gid `65532`) with `HOME=/home/nonroot`. The local TTS, transcription
> and lip-sync caches (`~/.infer`) need that `HOME` to be writable when
> `AUDIO_ENABLED`, `TRANSCRIPTIONS_ENABLED` or `VIDEOS_ENABLED` is on. With
> `readOnlyRootFilesystem`, mount a volume such as an `emptyDir` at
> `/home/nonroot` (or point `HOME` at a writable path owned by uid `65532`).

## Installation

> **Recommended**: For production deployments, running the Inference Gateway as
> a container is recommended. This provides better isolation, easier updates,
> and simplified configuration management. See the
> [deployment examples](examples/README.md) for Docker Compose and Kubernetes.
>
> **Kubernetes**: Deploy with the
> [Inference Gateway Operator](https://github.com/inference-gateway/operator),
> which reconciles a `Gateway` custom resource.

The Inference Gateway can also be installed as a standalone binary using the
provided install script or by downloading pre-built binaries from GitHub
releases.

### Using Install Script

The easiest way to install the Inference Gateway is using the automated install script:

**Install latest version:**

```bash
curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | bash
```

**Install specific version:**

```bash
curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | VERSION=v0.71.3 bash
```

**Install to custom directory:**

```bash
# Install to custom location
curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | INSTALL_DIR=~/.local/bin bash

# Install to current directory
curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | INSTALL_DIR=. bash
```

**What the script does:**

- Automatically detects your operating system (Linux/macOS) and architecture (x86_64/arm64/armv7)
- Downloads the appropriate binary and `checksums.txt` from GitHub releases
- Verifies the `checksums.txt` Sigstore signature with `cosign` when it is installed (and warns when it is not)
- With `cosign` installed, refuses releases older than v0.26.1 - they ship no `checksums.txt.sigstore.json` to verify
- Refuses to install when the archive's sha256 does not match `checksums.txt`
- Extracts and installs to `/usr/local/bin` (or custom directory)
- Verifies the installation

**Verifying a release manually:**

If you prefer not to pipe a script to bash, download the archive, `checksums.txt` and
`checksums.txt.sigstore.json` from the
[release page](https://github.com/inference-gateway/inference-gateway/releases)
and verify them yourself:

```bash
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/inference-gateway/inference-gateway/\.github/workflows/release\.yml@' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt

sha256sum -c --ignore-missing checksums.txt  # macOS: shasum -a 256 -c --ignore-missing checksums.txt
```

> **Windows users**: The install script is a bash script and does not run on Windows
> natively. Download the Windows binary (`.zip`) directly from the
> [releases page](https://github.com/inference-gateway/inference-gateway/releases) instead.

**Supported platforms:**

- Linux: x86_64, arm64, armv7
- macOS (Darwin): x86_64 (Intel), arm64 (Apple Silicon)
- Windows: x86_64, arm64

### Manual Download

Download pre-built binaries directly from the [releases page](https://github.com/inference-gateway/inference-gateway/releases):

1. Download the appropriate archive for your platform
2. Extract the binary:

   ```bash
   tar -xzf inference-gateway_<OS>_<ARCH>.tar.gz
   ```

3. Move to a directory in your PATH:

   ```bash
   sudo mv inference-gateway /usr/local/bin/
   chmod +x /usr/local/bin/inference-gateway
   ```

### Verify Installation

```bash
inference-gateway --version
```

### Running the Gateway

Once installed, start the gateway with your configuration:

```bash
# Set required environment variables
export OPENAI_API_KEY="your-api-key"

# Start the gateway
inference-gateway
```

For detailed configuration options, see the [Configuration](#configuration) section below.

## Middleware Control and Bypass Mechanisms

The Inference Gateway uses middleware to process requests and add capabilities
like MCP (Model Context Protocol). Clients can control which middlewares are
active using bypass headers:

### Bypass Headers

- **`X-MCP-Bypass`**: Skip MCP middleware processing

### Client Control Examples

```bash
# Skip MCP middleware for direct provider access
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "X-MCP-Bypass: true" \
  -d '{
    "model": "groq/openai/gpt-oss-120b",
    "messages": [{"role": "user", "content": "Simple chat without tools"}]
  }'
```

### When to Use Bypass Headers

**For Performance:**

- Skip middleware processing when you don't need tool capabilities
- Reduce latency for simple chat interactions

**For Selective Features:**

- Use only standard tool calls (skip MCP): Add `X-MCP-Bypass: true`
- Direct provider access

**For Development:**

- Test middleware behavior in isolation
- Debug tool integration issues
- Ensure backward compatibility with existing applications

### How It Works Internally

`X-MCP-Bypass` is purely a client-facing opt-out: the MCP middleware
(`api/middlewares/mcp.go`) skips processing whenever the inbound request carries
the header with any non-empty value. No gateway code sets it.

**MCP Processing:**

- When tools are detected in a response, the MCP agent makes up to 10 follow-up
  requests (`MaxAgentIterations` in `internal/mcp/agent.go`)
- Those follow-ups are in-process calls on the provider
  (`provider.ChatCompletions` / `provider.StreamChatCompletions`), not HTTP
  requests back through the gateway, so the middleware chain is never re-entered

> **Note**: This bypass header only affects middleware processing. The core
> chat completions functionality remains available regardless of header values.

## Model Context Protocol (MCP) Integration

Enable MCP to automatically provide tools to LLMs without requiring clients to
manage them:

```bash
# Enable MCP and connect to tool servers (alias=url, or a bare url to derive the
# alias from the host). Tools are named mcp_<alias>_<tool name>.
export MCP_ENABLED=true
export MCP_SERVERS="filesystem=http://filesystem-server:3001/mcp,search=http://search-server:3002/mcp"

# LLMs will automatically discover and use available tools
curl -X POST http://localhost:8080/v1/chat/completions \
  -d '{
    "model": "openai/gpt-5.6",
    "messages": [{"role": "user", "content": "List files in the current directory"}]
  }'
```

The gateway injects tools into requests and handles tool execution, making
external capabilities seamlessly available to any LLM. `MCP_TOOL_MODE` decides
what is injected:

- `selector` (default) injects only two meta-tools, `mcp_tools_get` and
  `mcp_tools_execute`. The model lists the available tools with
  `mcp_tools_get`, which returns their `mcp_<alias>_<tool name>` names and
  schemas, then runs one through `mcp_tools_execute`. Prompts stay small no
  matter how many servers are configured.
- `direct` injects every discovered tool schema into every request under its
  `mcp_<alias>_<tool name>` name, so the model calls it without a discovery
  round-trip.

The servers in `MCP_SERVERS` must speak MCP `2026-07-28`, the stateless
revision: the gateway sends no `initialize` and keeps no session, only
`tools/list` and `tools/call` requests carrying their protocol version. A
server that requires a legacy handshake or a session is marked unavailable.
The official SDKs serve it: TypeScript v2 (`createMcpHandler`), Go v1.7+
(a stateless Streamable HTTP handler) and Python v2 - the
[MCP example](examples/mcp/docker-compose/) has a server on each of the first
two.

`MCP_EXPOSE=true` (which also requires `MCP_ENABLED=true`) turns the gateway
itself into an MCP server at `POST /mcp`, a JSON-RPC 2.0 endpoint speaking MCP
`2026-07-28` only: `server/discover`, `tools/list` and `tools/call`, with no
`initialize` handshake and no session. Both default to `false`, and the
endpoint returns 403 until both are enabled. An agent client points one MCP entry at the gateway
and discovers every backend server, with no client config churn when servers
come and go. The client must support MCP `2026-07-28` - a legacy client gets a
`400` naming the supported version.

Every request carries its protocol version in `params._meta`, mirrored in the
`MCP-Protocol-Version` and `Mcp-Method` headers (plus `Mcp-Name` for
`tools/call`):

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -H "MCP-Protocol-Version: 2026-07-28" \
  -H "Mcp-Method: tools/list" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"curl","version":"1.0"},"io.modelcontextprotocol/clientCapabilities":{}}}}'
```

`tools/list` returns the tools of the healthy servers and skips unavailable
ones - a `tools/call` routed to an unavailable server comes back as a JSON-RPC
error. Authentication applies like it does to every endpoint other than
`/health`.

With `AUTH_ENABLED=true` a client needs no pre-issued token to get started: the
`401` from `/mcp` points at the OAuth 2.0 Protected Resource Metadata
([RFC 9728](https://datatracker.ietf.org/doc/html/rfc9728)) document MCP
`2026-07-28` requires, and the document names the issuer to authenticate with.

```bash
curl -i -X POST http://localhost:8080/mcp
# HTTP/1.1 401 Unauthorized
# WWW-Authenticate: Bearer realm="inference-gateway", resource_metadata="http://localhost:8080/.well-known/oauth-protected-resource/mcp"

curl http://localhost:8080/.well-known/oauth-protected-resource/mcp
# {"resource":"http://localhost:8080/mcp","authorization_servers":["http://keycloak:8080/realms/inference-gateway-realm"],"bearer_methods_supported":["header"]}
```

The document is served without a token, like `/health`, since a client fetches
it precisely because it has none yet. `resource` is the request's scheme
(honouring `X-Forwarded-Proto`) and `Host` with `/mcp` appended - behind an
ingress that rewrites either, set `MCP_RESOURCE_URL` to the canonical public
URL. When the IdP stamps that resource into the token's `aud` (RFC 8707), list
the same value in `AUTH_OIDC_AUDIENCE`.

A `tools/call` runs through the same tool guardrails as the chat-completions
agent loop - `tool_args` before the upstream call and `tool_output` after it -
and is counted under `inference_gateway.tool_calls` with
`gen_ai.tool.type=mcp` and traced with an `execute_tool <name>` span. A policy
block (at any phase, including `pre_call`) answers `403` with a JSON-RPC error
envelope using code `-32001`, so a client can tell a policy refusal from an
upstream failure (`-32603`).

> **Learn more**:
> [Model Context Protocol Documentation](https://modelcontextprotocol.io/) |
> [MCP Integration Example](examples/mcp/docker-compose/)

## Agent-to-Agent (A2A) Server

`A2A_ENABLED=true` turns the gateway into an [A2A](https://a2a-protocol.org/)
server that delegates. It fetches the card of every agent in `A2A_AGENTS` at
startup and every `A2A_CARD_REFRESH_INTERVAL`, publishes one merged card, and
relays each `POST /a2a` call to the one agent the request names. An A2A client
configures the gateway as its only agent and gets auth, guardrails and
telemetry on every delegated call, which talking to an agent directly does not
give it. An agent that is down is logged, marked unreachable in
`GET /a2a/agents` and retried - it never prevents startup.

```bash
# alias=url, or a bare url to derive the alias from the host
export A2A_ENABLED=true
export A2A_AGENTS="research=http://research-agent:8080,http://writer-agent:8080"

curl http://localhost:8080/.well-known/agent-card.json
curl http://localhost:8080/a2a/agents
```

The gateway keeps no task table, so every call must say which agent it is for.
`SendMessage` and `SendStreamingMessage` name it with `params.tenant` (the
alias, which the card also advertises as the tenant of that agent's interface)
or `message.metadata.agent`:

```bash
curl -X POST http://localhost:8080/a2a \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"SendMessage","params":{"tenant":"research","message":{"messageId":"m-1","role":"ROLE_USER","parts":[{"text":"Summarise the A2A spec"}]}}}'
# {"jsonrpc":"2.0","id":1,"result":{"task":{"id":"research:7f3c...","status":{"state":"TASK_STATE_WORKING"}}}}
```

Every task id leaves the gateway as `<alias>:<task id>` and is accepted back in
that form by every task-scoped method (`GetTask`, `CancelTask`,
`SubscribeToTask`, `ListTasks` and the push notification config methods), the
same way `GET /v1/videos/:id` carries its provider. `GetTask` is a straight
relay: a client polls the gateway exactly as it would poll the agent, the
gateway never polls on its behalf. `SubscribeToTask` and `SendStreamingMessage`
pipe the agent's SSE stream through event by event until the agent closes it or
nothing arrives for `A2A_STREAM_IDLE_TIMEOUT`. `ListTasks` without a tenant
fans out to every agent and merges the pages. Push notification configs are
relayed unchanged, so the agent calls the client's webhook directly.

```bash
curl -X POST http://localhost:8080/a2a \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"GetTask","params":{"id":"research:7f3c..."}}'
```

A request that names no agent, or an unknown one, answers `-32602` listing the
configured aliases - a method outside the A2A enum answers `-32601` - an agent
that fails or cannot be reached answers `-32603` carrying the agent's error
text - a guardrails block answers `403` with the same `-32001` envelope `/mcp`
uses, with `pre_call` seeing the message parts and `post_call` the relayed
result. Authentication covers every A2A route except the card and the RFC 9728
document, which `401` challenges on `/a2a` point at the way they do on `/mcp`
(`A2A_RESOURCE_URL` sets the canonical URL behind an ingress). The caller's
bearer token is never forwarded - per-agent credentials go into the agent URL as
basic auth. With `TELEMETRY_ENABLED=true` every relayed call is counted in
`a2a_requests_total`, labelled `alias`, `method` and `status`, and timed in
`a2a_request_duration_seconds`, labelled `alias` and `method`.

The gateway stays a stateless proxy: no tasks, messages or events are stored,
no agent is injected as a tool into `/v1/chat/completions`, and no request is
routed by intent. Operators discover agents and hand them to the gateway
through `A2A_AGENTS` - the gateway never talks to Kubernetes itself.

> **Learn more**:
> [A2A Protocol](https://a2a-protocol.org/) |
> [Docker Compose example](examples/a2a/docker-compose/) |
> [Kubernetes example](examples/a2a/kubernetes/) |
> [Agent Development Kit](https://github.com/inference-gateway/adk)

## Metrics and Observability

The Inference Gateway provides comprehensive OpenTelemetry metrics for
monitoring performance, usage, and function/tool call activity. Metrics are
automatically exported to Prometheus format and available on port 9464 by
default.

### Enabling Metrics

```bash
# Enable telemetry and set metrics port (default: 9464)
export TELEMETRY_ENABLED=true
export TELEMETRY_METRICS_PORT=9464

# Access metrics endpoint
curl http://localhost:9464/metrics
```

The `/metrics` endpoint has no authentication. It binds to `SERVER_HOST` by
default, so a loopback-bound gateway keeps its metrics on loopback - set
`TELEMETRY_METRICS_HOST` (e.g. `0.0.0.0`) to expose it to a scraper on another
host, only on a network you trust.

### Enabling Tracing

Alongside `TELEMETRY_ENABLED=true` above, the gateway exports OpenTelemetry traces
over OTLP HTTP (the exporter appends `/v1/traces` to a path-less endpoint):

```bash
export TELEMETRY_TRACING_ENABLED=true
export TELEMETRY_TRACING_OTLP_ENDPOINT=http://localhost:4318
```

Every request except `/health` and `/v1/metrics` opens an `inference-gateway` server
span, annotated with `gen_ai.provider.name` and `gen_ai.request.model` - MCP tool calls
run inside an `execute_tool <name>` span, and the W3C trace context is propagated to
MCP servers and A2A agents so their spans nest under the gateway's. See the
[monitoring example](examples/monitoring/docker-compose/README.md#-tracing) for a
ready-made Jaeger stack.

### Available Metrics

Metrics follow the [OpenTelemetry GenAI semantic conventions](https://opentelemetry.io/docs/specs/semconv/gen-ai/).
Every `gen_ai_*` and `inference_gateway_*` series carries a `source` label: `gateway` for
gateway-observed traffic, or a client-supplied value (e.g. `claude-code-subscription`) for pushed
metrics. The `a2a_*` series carry only their own labels, listed below.

| Metric                                                | Type      | Description                                                              |
| ----------------------------------------------------- | --------- | ------------------------------------------------------------------------ |
| `gen_ai_client_token_usage`                           | Histogram | Token usage - `gen_ai_token_type` is `input` or `output`                 |
| `inference_gateway_cost_usd_total`                    | Counter   | Estimated cost in USD - `gen_ai_token_type` is `input` or `output`       |
| `gen_ai_server_request_duration_seconds`              | Histogram | End-to-end request duration in seconds - `error_type` set only on errors |
| `gen_ai_execute_tool_duration_seconds`                | Histogram | Tool execution duration in seconds (fed via the push endpoint)           |
| `gen_ai_client_operation_duration_seconds`            | Histogram | Client-side operation duration (push-only)                               |
| `gen_ai_client_operation_time_to_first_chunk_seconds` | Histogram | Time to first chunk (push-only)                                          |
| `gen_ai_server_time_to_first_token_seconds`           | Histogram | Time to first token (push-only)                                          |
| `inference_gateway_tool_calls_total`                  | Counter   | Total function/tool calls                                                |
| `inference_gateway_guardrails_total`                  | Counter   | Number of guardrail evaluations                                          |
| `a2a_requests_total`                                  | Counter   | A2A calls relayed to agents - `alias`, `method`, `status` (`ok` or code) |
| `a2a_request_duration_seconds`                        | Histogram | Relayed A2A call duration (streaming: time to open) - `alias`, `method`  |

**Common labels** (`gen_ai_*` and `inference_gateway_*` series): `gen_ai_provider_name`, `gen_ai_request_model`, `source`, `team` -
tool metrics add `gen_ai_tool_type` and `gen_ai_tool_name` - token usage adds `gen_ai_token_type` -
`error_type` (HTTP status string) is present only on errors. `gen_ai_operation_name` is set on the
token usage and request duration metrics, but not on `inference_gateway_tool_calls_total` or
`inference_gateway_guardrails_total`. The series the telemetry middleware records -
`gen_ai_server_request_duration_seconds`, `gen_ai_client_token_usage`, `inference_gateway_cost_usd_total`,
and `inference_gateway_tool_calls_total` for tool calls in chat completion responses - take `team` from
the caller's verified bearer token: `TELEMETRY_TEAM_FROM_CLAIM` names the claim to read, so one gateway
serves many teams and each request is labelled with its own. Guardrail evaluations and MCP tool
executions always record `team="unknown"` (see below). With `TELEMETRY_TEAM_FROM_CLAIM=team` and an identity provider
that puts `"team": "platform"` into Alice's token and `"team": "data"` into Bob's, their requests land
under `team="platform"` and `team="data"`. It requires `AUTH_ENABLED` - when it is unset, auth is off,
or the token lacks the claim or carries a non-string one such as a `groups` array, the request records
`team="unknown"`. Pushed series take the client-supplied `team` attribute.

`inference_gateway_cost_usd_total` prices each `/v1/chat/completions` response's token usage at the
model's per-token rates from the bundled models.dev table (`providers/modelsdev/models.json`). Cached
prompt tokens are priced at the cache-read rate when one is published. Models without a USD per-token
price - unknown or local models, and subscription-gated models - record no cost, and the estimate
can drift from the provider's invoice when list prices change between table syncs.

`inference_gateway_guardrails_total` carries `guardrail_phase`, `guardrail_action`, `guardrail_path`,
`source` and `team`, plus `gen_ai_request_model` when the model is known - it has no
`gen_ai_provider_name` label. Its `team` is always `unknown`, for both the request/response and the tool
guardrails, whatever `TELEMETRY_TEAM_FROM_CLAIM` and the token say.

Tool calls executed by the MCP agent loop and by `POST /mcp` are counted with empty
`gen_ai_provider_name` and `gen_ai_request_model` and with `team="unknown"`, so provider, model or team
breakdowns of `inference_gateway_tool_calls_total` do not include them.

```promql
# Input tokens used by OpenAI models in the last hour
sum(increase(gen_ai_client_token_usage_sum{gen_ai_provider_name="openai", gen_ai_token_type="input"}[1h])) by (gen_ai_request_model)

# Estimated spend per model in the last 24 hours (USD)
sum(increase(inference_gateway_cost_usd_total[24h])) by (gen_ai_request_model)

# Estimated spend per team in the last 24 hours (USD) - needs TELEMETRY_TEAM_FROM_CLAIM
sum(increase(inference_gateway_cost_usd_total[24h])) by (team)

# 95th percentile request latency by provider (seconds)
histogram_quantile(0.95, sum(rate(gen_ai_server_request_duration_seconds_bucket{gen_ai_provider_name=~"openai|anthropic"}[5m])) by (gen_ai_provider_name, le))

# Error rate percentage by provider
100 * sum(rate(gen_ai_server_request_duration_seconds_count{error_type!=""}[5m])) by (gen_ai_provider_name) / sum(rate(gen_ai_server_request_duration_seconds_count[5m])) by (gen_ai_provider_name)

# Most frequently used tools
topk(10, sum(increase(inference_gateway_tool_calls_total[1h])) by (gen_ai_tool_name))
```

### Pushing Metrics (OTLP)

Clients such as the infer CLI can push their own metrics (e.g. token usage from subscription-based sessions)
to the gateway. Enable the opt-in endpoint with `TELEMETRY_METRICS_PUSH_ENABLED=true` (alongside
`TELEMETRY_ENABLED=true`, both are required or the endpoint returns 403) and POST OTLP JSON to
`POST /v1/metrics` - pushed series are exposed on the same Prometheus endpoint with the
client-supplied `source` and `team` labels.
See [examples/monitoring](examples/monitoring/docker-compose/README.md) for a full example.

### Monitoring Setup

#### Docker Compose Example

Complete monitoring stack with Grafana dashboards:

```bash
cd examples/monitoring/docker-compose/
cp .env.example .env  # Configure your API keys
docker compose up -d

# Access Grafana at http://localhost:3000 (admin/admin)
```

#### Kubernetes Example

Enterprise-ready monitoring with Prometheus Operator:

```bash
cd examples/monitoring/kubernetes/
task deploy-infrastructure
task deploy-inference-gateway

# Access via port-forward or ingress
kubectl -n monitoring port-forward svc/grafana-service 3000:3000
```

### Grafana Dashboard

The included Grafana dashboard provides:

- **Real-time Metrics**: 5-second refresh rate for immediate feedback
- **Tool Call Analytics**: Success rates, duration analysis, and failure
  tracking
- **Provider Comparison**: Performance metrics across all supported providers
- **Usage Insights**: Token consumption patterns
- **Error Monitoring**: Failed requests and tool call error classification

> **Learn more**:
> [Docker Compose Monitoring](examples/monitoring/docker-compose/) |
> [Kubernetes Monitoring](examples/monitoring/kubernetes/) |
> [OpenTelemetry Documentation](https://opentelemetry.io/)

## Supported API's

- [OpenAI](https://platform.openai.com/)
- [Ollama](https://ollama.com/)
- [Ollama Cloud](https://ollama.com/cloud) (Preview)
- [llama.cpp](https://github.com/ggml-org/llama.cpp)
- [Groq](https://console.groq.com/)
- [Cloudflare](https://www.cloudflare.com/)
- [Cohere](https://docs.cohere.com/docs/the-cohere-platform)
- [Anthropic](https://docs.anthropic.com/en/api/getting-started)
- [DeepSeek](https://api-docs.deepseek.com/)
- [ElevenLabs](https://elevenlabs.io/docs/api-reference/introduction)
- [Google](https://aistudio.google.com/)
- [Mistral](https://mistral.ai/)
- [MiniMax](https://platform.minimax.io/docs)
- [Moonshot](https://platform.moonshot.ai/)
- [Nvidia](https://build.nvidia.com/)
- [Z.ai](https://docs.z.ai/)
- [WebWright](https://webwright.ai/docs)
- [Mirelo](https://mirelo.ai/api-docs)
- [GreenPT](https://docs.greenpt.ai/)
- [MartLLM](https://martllm.com/docs/quickstart)
- [NexRoute](https://nexroute.run/docs)

## Configuration

The Inference Gateway can be configured using environment variables. The
following [environment variables](./Configurations.md) are supported.

### Vision/Multimodal Support

To enable vision handling for requests carrying images alongside text:

```bash
VISION_ENABLED=true
```

**Note**: Vision handling is disabled by default. When `VISION_ENABLED=true`,
the gateway looks the target model up in its models.dev table
(`providers/modelsdev/models.json`, synced via `task modelsdev:sync`): image
content parts are stripped from the request (leaving text only) only when the
table says the model accepts text-only input. Everything else - vision models
in the table and any model the table does not cover - is passed through
unchanged, so an unrecognized model is never silently stripped. When disabled,
the gateway does not inspect image content at all and the provider decides how
to handle it.

The table is not an allow-list of providers: it covers whichever models
models.dev publishes. Ollama models, for example, have no entries at all, so
LLaVA and Llama 3.2 Vision work through the permissive default rather than
through recognition.

## Examples

Examples live grouped by domain - the scenario first, the deployment tool
inside. Each domain folder has one README and one subfolder per tool - the
[index](examples/README.md) links every flavour.

- [Basic](examples/basic/README.md) - the smallest setup, a single provider
  ([docker-compose](examples/basic/docker-compose/README.md),
  [kubernetes](examples/basic/kubernetes/README.md))
- [Auth](examples/auth/README.md) - OIDC with
  [Keycloak](examples/auth/keycloak/docker-compose/README.md),
  [Entra ID](examples/auth/entra/docker-compose/README.md),
  [Google Cloud](examples/auth/gcp/docker-compose/README.md) and
  [Amazon Cognito](examples/auth/cognito/docker-compose/README.md), each with a
  docker-compose and a kubernetes flavour
- [Guardrails](examples/guardrails/README.md) - OPA/Rego request guardrails
  ([docker-compose](examples/guardrails/docker-compose/README.md),
  [kubernetes](examples/guardrails/kubernetes/README.md))
- [MCP](examples/mcp/README.md) - Model Context Protocol tool servers
  ([docker-compose](examples/mcp/docker-compose/README.md),
  [kubernetes](examples/mcp/kubernetes/README.md))
- [A2A](examples/a2a/README.md) - Agent-to-Agent relaying to mock agents
  ([docker-compose](examples/a2a/docker-compose/README.md),
  [kubernetes](examples/a2a/kubernetes/README.md))
- [Hybrid](examples/hybrid/README.md) - cloud and local providers together
  ([docker-compose](examples/hybrid/docker-compose/README.md),
  [kubernetes](examples/hybrid/kubernetes/README.md))
- [Routing](examples/routing/README.md) - round-robin model pools
  ([docker-compose](examples/routing/docker-compose/README.md))
- [Model policy](examples/model-policy/README.md) - `ALLOWED_MODELS` /
  `DISALLOWED_MODELS` model access lists
  ([docker-compose](examples/model-policy/docker-compose/README.md))
- [Monitoring](examples/monitoring/README.md) - Prometheus and Grafana
  ([docker-compose](examples/monitoring/docker-compose/README.md),
  [kubernetes](examples/monitoring/kubernetes/README.md))
- [TLS](examples/tls/README.md) - TLS termination
  ([kubernetes](examples/tls/kubernetes/README.md)) and mutual TLS
  ([docker-compose](examples/tls/mtls/docker-compose/README.md),
  [kubernetes](examples/tls/mtls/kubernetes/README.md))
- [Tools](examples/tools/README.md) - function calling with mock tools
  ([docker-compose](examples/tools/agent/docker-compose/README.md)) and MCP
  client-declared tools
  ([docker-compose](examples/tools/mcp-client/docker-compose/README.md))
- [Agent](examples/agent/README.md) - a logs-analyzer agent built on the SDK
  ([kubernetes](examples/agent/kubernetes/README.md))
- [Local engines](examples/local-engines/README.md) - the provider-less
  `local/qwen3-tts`, `local/whisper-tiny` and `local/musetalk` models
  ([docker-compose](examples/local-engines/docker-compose/README.md))
- [REST endpoints](examples/rest-endpoints/README.md) - curl examples for the
  standard endpoints

## SDKs

More SDKs could be generated using the OpenAPI specification. The following
SDKs are currently available:

- [Typescript](https://github.com/inference-gateway/typescript-sdk)
- [Rust](https://github.com/inference-gateway/rust-sdk)
- [Go](https://github.com/inference-gateway/go-sdk)
- [Python](https://github.com/inference-gateway/python-sdk)

## CLI Tool

The Inference Gateway CLI provides a powerful command-line interface for
managing and interacting with the Inference Gateway. It offers tools for
configuration, monitoring, and management of inference services.

### CLI Key Features

- **Status Monitoring**: Check gateway health and resource usage
- **Interactive Chat**: Chat with models using an interactive interface
- **Configuration Management**: Manage gateway settings via YAML config
- **Project Initialization**: Set up local project configurations
- **Tool Execution**: LLMs can execute whitelisted commands and tools

### CLI Installation

#### Using Go Install

```bash
go install -tags purego github.com/inference-gateway/cli/cmd/infer@latest
```

#### Using CLI Install Script

```bash
curl -fsSL https://raw.githubusercontent.com/inference-gateway/cli/main/install.sh | bash
```

#### Manual CLI Download

Download the latest release from the
[releases page](https://github.com/inference-gateway/cli/releases).

### Quick Start

1. **Initialize project configuration:**

   ```bash
   infer init
   ```

2. **Check gateway status:**

   ```bash
   infer status
   ```

3. **Start an interactive chat:**

   ```bash
   infer chat
   ```

For more details, see the [CLI documentation](https://github.com/inference-gateway/cli).

## License

This project is licensed under the Apache 2.0 License.

## Contributing

Found a bug, missing provider, or have a feature in mind?  
You're more than welcome to submit pull requests or open issues for any fixes, improvements, or new ideas!

Please read the [CONTRIBUTING.md](./CONTRIBUTING.md) for more details.

## Motivation

My motivation is to build AI Agents without being tied to a single vendor. By
avoiding vendor lock-in and supporting self-hosted LLMs from a single interface,
organizations gain both portability and data privacy. You can choose to consume
LLMs from a cloud provider or run them entirely offline with Ollama.
