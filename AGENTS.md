# AGENTS.md

Guidance for coding agents working in this repository.

The Inference Gateway is a Go service that proxies a single OpenAI-compatible API to many upstream LLM providers. Most per-provider code is generated from `openapi.yaml` - the runtime is a thin `net/http` server (`http.ServeMux`) with a configurable middleware chain.

## Commands

Everyday tasks go through `Taskfile.yml`:

- `task run` — run the gateway (`cmd/gateway/main.go`)
- `task build` — produce `bin/inference-gateway`
- `task test` — `go test -race -v ./...`
- `task generate` — regenerate everything from `openapi.yaml` + `internal/mcp/mcp-schema.yaml`
- `task format` — `prettier --write .` then `go fmt ./...`
- `task lint` — `golangci-lint run` + `markdownlint`
- `hack/` — a full local stack (k3d, keycloak auth, ollama): run its tasks from `hack/` - `deploy-infrastructure`, `deploy-inference-gateway`, `port-forward-keycloak` + `fetch-access-token`, `deploy-ollama`, `clean` - see `hack/README.md`. The `@claude` CI runner has docker, k3d, ctlptl, kubectl and helm, so verify changes to `hack/` or `examples/*/kubernetes/` on this stack there instead of reporting that no cluster is available. Call it as `task -d hack <task>...` (a `cd hack &&` prefix is outside the CI tool allow-list), keep to the tasks the change needs (the job times out after 25 minutes - Keycloak alone is `create-cluster deploy-cert-manager deploy-postgres deploy-keycloak`). Background commands are not allowed there, so instead of `port-forward-keycloak` + `fetch-access-token` send the same token request from a throwaway pod (`kubectl -n idp run token-probe --rm -i --restart=Never --image=curlimages/curl -- curl -k --resolve keycloak.inference-gateway.local:8543:<keycloak-service ClusterIP> ...`)
- `task openapi:lint` — Spectral lint of `openapi.yaml`
- `task benchmark` — benchmarks under `./tests/...`
- `task benchmark:e2e` — `BenchmarkE2E` (`tests/e2e_bench_test.go`, `e2e` build tag): the built gateway serving `/v1/models`, `/v1/chat/completions` and `/v1/messages` against an in-process tokenless upstream, so the timings cover only the gateway's own code. Not part of `benchmark:check`
- `task benchmark:check` — benchmarks + `benchstat` gate against `tests/benchmarks/baseline.txt` (tolerances and `TIME_FILTER`, the benchmarks left out of the sec/op gate, are vars on the task)
- `task benchmark:baseline` — refresh the baseline - run it on a GitHub-hosted runner (numbers are machine-specific) and commit the file in the same PR as an intentional perf change or a new benchmark. The task overwrites the whole `tests/benchmarks/baseline.txt` with one run, so re-add the other runners' blocks by hand before committing. GitHub-hosted runners come with different CPUs (AMD EPYC 7763, 9V74, 9V45). `benchmark:check` always compares allocs/op across CPUs (`benchstat -ignore cpu,/gomaxprocs`), but compares sec/op only against a block whose `cpu:` line matches the runner and prints a notice otherwise. `tests/benchmarks/baseline.txt` therefore keeps blocks per runner CPU, several runs each so benchstat's median does not hinge on one runner instance's speed: replace the blocks of the CPU you measured on and keep the others. The raw `go test` output that CI's `Benchmark` step prints is such a block, so recent CI runs on `main` can be pooled per CPU instead

Single test: `go test -v -run TestName ./path/to/pkg`. The pinned toolchain (Go 1.27.4, golangci-lint, mockgen) is declared in `.flox/env/manifest.toml` - `flox activate` brings it in. Spectral is not pinned there - `task openapi:lint` pulls it through `npx`.

## Code generation

`openapi.yaml` is the source of truth. `task generate` emits `providers/transformers/*.go`, `providers/registry/registry_data.go`, `providers/types/common_types.go`, `providers/client/config.go`, `providers/constants/constants.go`, `config/config.go`, `internal/mcp/generated_types.go`, `Configurations.md`, the `.env.example` templates `Taskfile.yml` writes into the `examples/*/docker-compose/` dirs it lists (not every domain gets one), and the mocks. Anything with a `// Code generated ... DO NOT EDIT.` header will be clobbered — edit the spec or the hand-written siblings (`providers/client/client.go`, `providers/registry/registry.go`, `config/load.go`, `providers/constants/static.go`) instead. CI only re-runs `go generate` (mocks) before its dirty-tree check - the full `task generate` drift check lives in the pre-commit hook (triggered when `openapi.yaml` or `internal/gen/` is staged), so run it yourself and commit the output. The spec files themselves — `openapi.yaml` and `internal/mcp/mcp-schema.{json,yaml}` — are vendored from the [inference-gateway/schemas](https://github.com/inference-gateway/schemas) repo (`task oas-sync` fetches both and regenerates - `task oas-download` / `task mcp:schema:download` fetch one each - all driven by `SCHEMAS_REF`, which defaults to the schemas repo's `main` when unset) - land spec changes there too, or the next sync reverts them. Scheduled workflows automate both syncs - a bot PR refreshes `models.json` weekly, a `schemas-sync` branch PR carries new schema releases - so expect those changes as PRs rather than hand-running the tasks.

`providers/modelsdev/models.json` (per model: pricing, context window, modalities, status, release date) is synced from models.dev via `task modelsdev:sync`. Hand-maintained entries go in `models.overrides.json`, merged field by field over the synced rows. Listing metadata is resolved inside `Transform()` (`providers/transformers/model.go`): provider-published values win, then models.dev fills the gaps.

Adding a provider: edit `openapi.yaml` (`Provider` enum + `x-provider-configs`, and the `Config` schema's `x-config` section) then `task generate` - `tests/provider_drift_test.go` fails if wiring is incomplete. Provider IDs must be lowercase Go-identifier-safe. Transformers listed in `.openapi-ignore` are exempt from regeneration — hand-edit and list a transformer there when a provider's models endpoint isn't OpenAI-compatible.

## Architecture

`cmd/gateway/main.go` is the service's only entry point - `cmd/generate/main.go` is the codegen CLI. Routes are registered in `cmd/gateway/main.go` (handlers live in `api/`, one file per capability: `chat.go`, `messages.go`, `responses.go`, `decisions.go`, `models.go`, `images.go`, `speech.go`, `transcriptions.go`, `sfx.go`, `music.go`, `videos.go`, `proxy.go`, `health.go`, `metrics.go` and `mcp_jsonrpc.go`, with the shared plumbing in `upstream.go`, `jsonproxy.go`, `sse.go`, `multipart.go`, `respond.go` and `context_window.go`, while `routes.go` keeps the `RouterImpl` type): `/health`, `/v1/models`, `/v1/chat/completions`, `/v1/responses`, `/v1/decisions`, `/v1/messages`, `/v1/images/generations`, `/v1/images/edits`, `/v1/audio/speech`, `/v1/audio/transcriptions`, `/v1/audio/sfx`, `/v1/audio/music`, `/v1/videos` (POST - new video), `/v1/videos/{video_id}`, `/v1/videos/{video_id}/content`, `/v1/metrics` (POST ingestion - the Prometheus `/metrics` lives on a separate telemetry port), `/proxy/{provider}/{path...}`, the always-registered MCP surface `POST /mcp` (GET/DELETE answer 405, the handler 403s unless `MCP_ENABLED=true MCP_EXPOSE=true`) plus `GET /.well-known/oauth-protected-resource/mcp`, and, when `A2A_ENABLED`, the A2A server surface from `api/a2a.go`: `GET /.well-known/agent-card.json`, `POST /a2a`, `GET /a2a/agents` and `GET /.well-known/oauth-protected-resource/a2a`. Middleware chain: `tracing` (opt-in) → `logger` → `telemetry` (opt-in) → `OIDC auth` (opt-in) → `guardrails` (always registered, active when `GUARDRAILS_ENABLED` - placed before MCP so it wraps MCP's writer) → `MCP` (opt-in). For tool calls the MCP middleware hands off to the in-process agent loop in `internal/mcp/agent.go`, which calls `provider.ChatCompletions` / `provider.StreamChatCompletions` directly for up to `MaxAgentIterations` rounds - no HTTP request re-enters the gateway. `X-MCP-Bypass` is only honoured as an inbound client header in `api/middlewares/mcp.go` (any non-empty value skips the middleware) - nothing sets it.

`internal/a2a/` is the A2A relay: `registry.go` keeps the only agent state (alias → ADK client, last fetched card, reachability) and builds the merged gateway card - `relay.go` picks the one agent a JSON-RPC call names (`params.tenant`, `message.metadata.agent`, or the `<alias>:` task id prefix) and forwards it through the ADK client, stripping the `<alias>:` prefix from the task id before the agent sees it and re-prefixing it on messages coming back to the client. The no-orchestration rule (#182): the gateway never injects agents as tools into chat completions, never routes by intent, never polls an agent on a client's behalf, and stores no tasks, messages or events - `GetTask` is a straight relay and streams are piped through. `A2A_AGENTS` shares the `MCP_SERVERS` alias grammar through `internal/platform/endpoints`. Agent discovery is the operator's job - the gateway never talks to Kubernetes.

A "provider" is one upstream LLM API. `providers/core/` holds the `IProvider` interface - `providers/registry/` builds providers on demand - `providers/routing/model_mapping.go` maps a `provider/model` prefix (or `?provider=` query param) to a provider. Optional model pools (`ROUTING_ENABLED` + `ROUTING_CONFIG_PATH`, a YAML of logical aliases → round-robin deployments in `providers/routing/pool.go`) are resolved first, but only for `/v1/chat/completions` and only when `?provider=` is absent. The chat request stays in the OpenAI shape up to the upstream call: `providers/core/reasoning.go` rewrites `reasoning_effort: none` into the provider's own off switch for the providers whose chat endpoint ignores the field (`thinkingSwitchProviders`) - add a provider there rather than a non-standard request field to `openapi.yaml`.

Providers whose native API is not OpenAI-shaped get a translation package under `internal/<capability>/` (`images`, `speech`, `sfx`, `music`, `videos`, `decisions`), and the matching handler in `api/` only wraps it in a thin adapter. `internal/decisions/systemone` rewrites a `/v1/decisions` request into the System One schema that Ollama, Ollama Cloud and llama.cpp serve at `/systemone`, and their answers back into the Decision shape. These capability endpoints 404 unless their gate is on: `DECISIONS_ENABLED`, `AUDIO_ENABLED`, `TRANSCRIPTIONS_ENABLED`, `VIDEOS_ENABLED`. Three reserved local models run without a provider: `local/qwen3-tts` on `/v1/audio/speech` is synthesized in-process by llama.cpp's `llama-tts` (`internal/tts`), `local/whisper-tiny` on `/v1/audio/transcriptions` is transcribed by whisper.cpp's `whisper-cli` (`internal/stt`) - both keep their pinned binary and models in the shared `~/.infer` cache through `internal/platform/assets` - and `local/musetalk` on `/v1/videos` submits in-process lip-sync jobs (`internal/lipsync`).

Config is env-only: `config/load.go` fills the generated `config.Config` via `go-envconfig`, then adds `<ID>_API_URL` / `<ID>_API_KEY` for every provider in the registry. `Configurations.md` is the generated reference of every variable.

## Conventions

- **Conventional Commits** drive semantic-release, and nothing in CI checks them - a non-conforming subject simply never triggers a release.
- **Import order** is enforced by the `gci` formatter (see `.golangci.yml`): standard library, `github.com/stretchr/testify` + `go.uber.org/mock`, `tests/mocks`, third-party (`default`), `github.com/inference-gateway/*`, then this module. Fix locally with `golangci-lint fmt`. Every non-standard-library import must be named after its last path element (`zap "go.uber.org/zap"`), enforced by `importas` - pin an alias in `.golangci.yml` only when two packages would collide. Fix with `golangci-lint run --fix`.
- **Releases are automated** — never create tags/releases, publish packages, edit `CHANGELOG.md`, or bump versions manually.
- **No magic numbers/strings** — name meaningful literals as consts (see `internal/guardrails`) and reference them everywhere, including tests.
- **Tests** live next to the package or in `tests/` - mocks are committed under `tests/mocks/` (`mockgen` via `//go:generate`) - after changing a mocked interface, `go generate ./providers/... ./api/... ./internal/...` refreshes just the mocks.
- **Pre-commit** (`task pre-commit:install`, hooks in `.githooks/`) is the source of truth for "PR-ready": staged `gofmt` (auto-restaged), `go vet ./...`, markdownlint, a mocks regen + dirty check, and the full `task generate` drift check when `openapi.yaml`/`internal/gen/` is staged. It does not run `golangci-lint` - `task lint` before pushing is on you (or `--no-verify` to skip everything).

## Code Readability

- Write self-explanatory code: clear names and small, single-purpose functions carry the intent.
  If a block needs a comment to be understood, extract it into a well-named function or variable.
- No inline comments inside function bodies.
- Doc comments on functions and types are at most 5 lines: what it does and why, not how.
- No comments above modules, packages, or files.
- Tool directives are not comments and stay where the tool needs them (lint suppressions, build
  tags, compiler pragmas, code generation markers).
- No semicolons in documentation prose (Markdown files, doc comments): split the sentence or use
  a dash instead.

## Security

Never commit provider API keys, tokens, or local `.env` files - start from the generated `.env.example` templates under `examples/`. Review auth, telemetry, and routing changes carefully — they affect gateway-wide behavior.
