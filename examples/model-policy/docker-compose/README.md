# Model Access Policy Docker Compose Example

Restrict which models clients may use with `ALLOWED_MODELS` or
`DISALLOWED_MODELS`.

## Overview

- Inference Gateway service reading the policy from `.env`
- The [routing example](../../routing/docker-compose/README.md) pool file
  `routing.yaml` mounted with `ROUTING_ENABLED=true`, to show how the lists
  treat a logical alias

Both variables take a comma-separated list of models:

- An entry matches the full `provider/model` id or the model name without the
  provider prefix, case-insensitively - `gpt-4.1-nano` matches
  `openai/gpt-4.1-nano`.
- A non-empty `ALLOWED_MODELS` wins - `DISALLOWED_MODELS` is then ignored.
- The policy covers every model-addressed endpoint (`/v1/chat/completions`,
  `/v1/messages`, `/v1/responses`, the audio, image and video endpoints and
  the MCP agent loop). A denied request answers `403`.
- `GET /v1/models` keeps only the allowed models (even ones models.dev marks
  deprecated) or drops the disallowed ones.
- With routing pools, the lists match the logical alias the client sent, not
  the deployment it resolves to.
- The raw `/proxy/{provider}/...` passthrough cannot see which model a request
  addresses, so it answers `403` whenever either list is set.

## Prerequisites

- Docker
- Docker Compose
- An OpenAI API key
- A Groq API key, only for the routing pool section

## Setup Instructions

1. Create a `.env` file based on the provided example:

```bash
cp .env.example .env
```

1. Edit the `.env` file - allow one model by its full id and one by its bare
   name:

   ```bash
   OPENAI_API_KEY=your_openai_api_key_here
   GROQ_API_KEY=your_groq_api_key_here
   ALLOWED_MODELS=openai/gpt-4o-mini,gpt-4.1-nano
   ```

1. Start the Inference Gateway:

```bash
docker compose up -d
```

## Allow list

A model on the list passes, by full id or by bare name:

```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model": "openai/gpt-4.1-nano", "messages": [{"role": "user", "content": "Hi"}]}'
```

A model outside the list is rejected with `403`:

```bash
curl -i -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model": "openai/gpt-4o", "messages": [{"role": "user", "content": "Hi"}]}'
```

```json
{ "error": "Model not allowed. Please check the list of allowed models." }
```

The model listing only shows the allowed models:

```bash
curl -s http://localhost:8080/v1/models | jq -r '.data[].id'
```

```text
openai/gpt-4o-mini
openai/gpt-4.1-nano
```

The raw proxy is switched off while a list is set:

```bash
curl -i http://localhost:8080/proxy/openai/models
```

```json
{
  "error": "The raw provider proxy is disabled while ALLOWED_MODELS or DISALLOWED_MODELS is set."
}
```

## Deny list

Clear `ALLOWED_MODELS` and deny a single model instead - everything else
passes:

```bash
ALLOWED_MODELS=
DISALLOWED_MODELS=openai/gpt-4o
```

```bash
docker compose up -d
curl -i -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model": "openai/gpt-4o", "messages": [{"role": "user", "content": "Hi"}]}'
```

```json
{ "error": "Model is disallowed. Please use a different model." }
```

`openai/gpt-4o` is also gone from `GET /v1/models`, while any other model,
such as `openai/gpt-4o-mini`, still works. `DISALLOWED_MODELS` is ignored
while `ALLOWED_MODELS` is non-empty, so set only one of them.

## Routing pool aliases

Go back to the allow list from the setup step. `fast-chat` is a pool alias in
`routing.yaml` that rotates between `groq/openai/gpt-oss-120b` and
`openai/gpt-4o-mini`. The lists match the alias, so it is rejected even though
one of its deployments is allowed:

```bash
curl -i -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model": "fast-chat", "messages": [{"role": "user", "content": "Hi"}]}'
```

```json
{ "error": "Model not allowed. Please check the list of allowed models." }
```

Add the alias to the list and restart:

```bash
ALLOWED_MODELS=openai/gpt-4o-mini,gpt-4.1-nano,fast-chat
```

```bash
docker compose up -d
```

The same request now passes and rotates over both deployments - including
`groq/openai/gpt-oss-120b`, which is not on the list itself. The pick is
reported in the `X-Selected-Provider` / `X-Selected-Model` response headers.

## Additional Resources

- [Model policy example index](../README.md)
- [Main Documentation](../../../README.md)
- [Configuration Guide](../../../Configurations.md)
