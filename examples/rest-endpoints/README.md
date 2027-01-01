# Example REST Endpoints

One curl per endpoint against a gateway on `http://localhost:8080`. Every variable
named below is documented in [Configurations.md](../../Configurations.md).

## Run the gateway

Against a real provider:

```bash
OLLAMA_CLOUD_API_KEY=<your key> go run ./cmd/gateway
```

Without any key, against the [tokenless](https://github.com/inference-gateway/tokenless) mock standing in for
OpenAI and Anthropic:

```bash
go run github.com/inference-gateway/tokenless/cmd/tokenless@latest --port 9090 &
OPENAI_API_URL=http://localhost:9090/v1 OPENAI_API_KEY=mock \
ANTHROPIC_API_URL=http://localhost:9090/v1 ANTHROPIC_API_KEY=mock \
DECISIONS_ENABLED=true IMAGES_ENABLED=true \
go run ./cmd/gateway
```

Swap `ollama_cloud/glm-5.3-flash` for `openai/gpt-5.6` in the chat examples when running against the mock.

## Models

```bash
curl http://localhost:8080/v1/models
```

- `?provider=<id>` lists one provider, e.g. `?provider=ollama_cloud`.
- `?include=context_window,pricing,modalities` adds listing metadata. Values the gateway cannot resolve are `null`.

```bash
curl 'http://localhost:8080/v1/models?provider=openai&include=context_window,pricing,modalities' | jq .
```

- `?input_modalities=` / `?output_modalities=` keep models whose modalities contain every listed value (`audio`,
  `decisions`, `image`, `text`, `video`). An unknown value answers `400`. Models with unknown modalities never match a
  filter.

```bash
curl 'http://localhost:8080/v1/models?input_modalities=audio&output_modalities=text' | jq '.data[].id'
```

- `?provider=local` lists only the built-in engines whose API is enabled (`local/qwen3-tts`, `local/whisper-tiny`,
  `local/musetalk`), with `"served_by": "local"`.

```bash
curl 'http://localhost:8080/v1/models?provider=local&include=modalities' | jq .
```

- `?include=deprecated` also lists models models.dev marks as deprecated, which are hidden by default. It adds no
  field.

```bash
curl 'http://localhost:8080/v1/models?provider=openai&include=deprecated' | jq '.data[].id'
```

## Chat completions

```bash
curl http://localhost:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "ollama_cloud/glm-5.3-flash",
  "messages": [{"role": "user", "content": "Hi"}]
}' | jq .
```

The model is `<provider>/<model>`. Add `"stream": true` (and `curl -N`) for SSE.

Switching provider only changes the prefix, e.g. [GreenPT](https://docs.greenpt.ai/) with `GREENPT_API_KEY` set on
the gateway:

```bash
curl http://localhost:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "greenpt/glm-5.3",
  "messages": [{"role": "user", "content": "Hi"}]
}' | jq .
```

[MartLLM](https://martllm.com/docs/quickstart) (`MARTLLM_API_KEY`) model ids already contain a slash. The gateway strips
only the leading `martllm/`, so `martllm/deepseek/deepseek-v4-flash` goes upstream as `deepseek/deepseek-v4-flash`:

```bash
curl http://localhost:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "martllm/deepseek/deepseek-v4-flash",
  "messages": [{"role": "user", "content": "Hi"}]
}' | jq .
```

[NexRoute](https://nexroute.run/docs) (`NEXROUTE_API_KEY`) model ids carry no slash, e.g. `gpt-oss-120b`:

```bash
curl http://localhost:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "nexroute/gpt-oss-120b",
  "messages": [{"role": "user", "content": "Hi"}]
}' | jq .
```

### Tool calls

The model answers with `tool_calls` - run the tool yourself and send its result back as a `tool` message:

```bash
curl http://localhost:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "ollama_cloud/glm-5.3-flash",
  "messages": [{"role": "user", "content": "What is the weather in Toronto?"}],
  "tools": [{"type": "function", "function": {
    "name": "get_current_weather",
    "description": "Get the current weather of a city",
    "parameters": {"type": "object", "properties": {"city": {"type": "string"}}, "required": ["city"]}
  }}]
}' | jq '.choices[0].message.tool_calls'
```

### Images in messages

```bash
curl http://localhost:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{
  "model": "openai/gpt-5.6",
  "messages": [{"role": "user", "content": [
    {"type": "text", "text": "What color is this pixel?"},
    {"type": "image_url", "image_url": {"url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8DwHwAFBQIAX8jx0gAAAABJRU5ErkJggg=="}}
  ]}]
}' | jq .
```

Image parts are forwarded untouched. With `VISION_ENABLED=true` they are stripped for models listed as text-only - see
[Vision/Multimodal Support](../../README.md#visionmultimodal-support).

## Anthropic Messages - `POST /v1/messages`

Forwarded byte for byte (only the `model` prefix is stripped), so `cache_control` and `"stream": true` work as
against Anthropic. Only `anthropic` serves it.

```bash
curl http://localhost:8080/v1/messages -H 'Content-Type: application/json' -d '{
  "model": "anthropic/claude-sonnet-5-5",
  "max_tokens": 1024,
  "messages": [{"role": "user", "content": "Hi"}]
}' | jq .
```

## OpenAI Responses - `POST /v1/responses`

Forwarded byte for byte. Only `openai` serves it.

```bash
curl http://localhost:8080/v1/responses -H 'Content-Type: application/json' -d '{
  "model": "openai/gpt-5.6",
  "input": "Hi"
}' | jq .
```

## Decisions - `POST /v1/decisions`

Needs `DECISIONS_ENABLED=true`. Served by `openai`, and translated for `ollama`, `ollama_cloud` and `llamacpp`
decision models (models whose output modalities include `decisions`). Questions are `predicate`, `choice` (with
`choices`) or `score` (with 2 to 10 `levels`).

```bash
curl http://localhost:8080/v1/decisions -H 'Content-Type: application/json' -d '{
  "model": "openai/gpt-6-luna",
  "input": "WIN AN IPHONE NOW! Click here to claim your prize.",
  "questions": [{"type": "predicate", "name": "is_spam", "instructions": "Is this spam?"}]
}' | jq .
```

## Image generation - `POST /v1/images/generations`

Needs `IMAGES_ENABLED=true`. Served by `openai`. A `"quality": "high"` image can take minutes - raise
`CLIENT_RESPONSE_HEADER_TIMEOUT`, `SERVER_READ_TIMEOUT` and `SERVER_WRITE_TIMEOUT` (e.g. `600s`) or the gateway
answers `502`/`504` first.

```bash
curl http://localhost:8080/v1/images/generations -H 'Content-Type: application/json' -d '{
  "model": "openai/gpt-image-2.6-flare",
  "prompt": "A mountain lake at sunset",
  "quality": "low"
}' | jq -r '.data[0].b64_json' | base64 -d > lake.png
```

### Image edits - `POST /v1/images/edits`

Multipart upload with `image`, `prompt` and optional `mask`, `n`, `size`, `quality`. Served by `openai` and
`elevenlabs`.

```bash
curl 'http://localhost:8080/v1/images/edits?provider=openai' \
  -F image=@lake.png -F prompt='Add a flock of birds to the sky' -F model=gpt-image-2.6-flare | jq 'del(.data[].b64_json)'
```

## Speech - `POST /v1/audio/speech`

Needs `AUDIO_ENABLED=true`. Served by `openai`, `elevenlabs` (a voice id as `voice`, `mp3`/`opus`/`pcm`/`wav`) and
the built-in `local/qwen3-tts` engine. An optional base64 `reference_audio` clones a voice, `language` picks the
spoken language.

```bash
curl http://localhost:8080/v1/audio/speech -H 'Content-Type: application/json' -d '{
  "model": "elevenlabs/eleven_v3",
  "input": "Welcome aboard the Inference Gateway.",
  "voice": "JBFqnCBsd6RMkjVDRZzb"
}' -o speech.mp3
```

## Transcriptions - `POST /v1/audio/transcriptions`

Needs `TRANSCRIPTIONS_ENABLED=true`. Served only by the built-in `local/whisper-tiny` engine, which downloads
`whisper-cli` and its model on first start and answers `503` with `Retry-After` until they are ready. Multipart upload
with `file` (`flac`, `mp3`, `ogg` or `wav`, named by its extension) and optional `language` (ISO 639-1), `prompt` and
`temperature` (0 to 1). Streaming is not supported.

```bash
curl http://localhost:8080/v1/audio/transcriptions -F file=@speech.wav -F model=local/whisper-tiny | jq .
```

`response_format` is `json` (default, `{"text": ...}`), `text`, `srt`, `vtt` or `verbose_json`:

```bash
curl http://localhost:8080/v1/audio/transcriptions -F file=@speech.wav -F model=local/whisper-tiny \
  -F response_format=srt
```

`timestamp_granularities[]` (`segment` and/or `word`) needs `verbose_json` - sent with any other format it answers `400`. Without it
`verbose_json` lists the segments only:

```bash
curl http://localhost:8080/v1/audio/transcriptions -F file=@speech.wav -F model=local/whisper-tiny \
  -F response_format=verbose_json -F 'timestamp_granularities[]=word' -F 'timestamp_granularities[]=segment' | jq .
```

## Sound effects - `POST /v1/audio/sfx`

Needs `AUDIO_ENABLED=true`. Served by `elevenlabs` and `mirelo`. Set `video` (https URL or `data:video/...` URI) to
score a clip instead of a prompt.

```bash
curl http://localhost:8080/v1/audio/sfx -H 'Content-Type: application/json' -d '{
  "model": "elevenlabs/eleven_text_to_sound_v2",
  "prompt": "distant thunder rolling over a valley",
  "duration_seconds": 5
}' -o thunder.mp3
```

## Music - `POST /v1/audio/music`

Needs `AUDIO_ENABLED=true`. Served by `elevenlabs`.

```bash
curl http://localhost:8080/v1/audio/music -H 'Content-Type: application/json' -d '{
  "model": "elevenlabs/music_v2_5",
  "prompt": "chill lo-fi beat with a mellow piano loop",
  "duration_seconds": 15,
  "instrumental": true
}' -o lofi.mp3
```

## Videos - `POST /v1/videos`

Needs `VIDEOS_ENABLED=true`. Served by `elevenlabs`, `mirelo` (dubbing a `video` part) and the built-in
`local/musetalk` lip-sync engine. Creating returns a job - poll it until `status` is `completed`, then download. The
job `id` carries the provider (`elevenlabs:gen_abc123`), so send it back verbatim.

```bash
curl http://localhost:8080/v1/videos \
  -F model=elevenlabs/creatify-aurora -F input_reference=@portrait.png -F audio=@speech.mp3 | jq .
curl http://localhost:8080/v1/videos/elevenlabs:gen_abc123 | jq .status
curl http://localhost:8080/v1/videos/elevenlabs:gen_abc123/content -o video.mp4
```

`local/musetalk` needs its engine and weights installed first - see the [local engines](../local-engines/README.md)
example.

## Provider passthrough - `/proxy/{provider}/{path...}`

Any method and path, appended to the provider's `<PROVIDER>_API_URL` with its configured key injected. Send
`Accept: text/event-stream` to stream.

Only `Content-Type`, `Accept`, `Accept-Encoding`, `Content-Length` and `User-Agent` are forwarded from the client
request, plus the provider credential, the provider's configured extra headers and the trace context. Every other
header - `Cookie`, `X-Forwarded-*`, `Forwarded`, identity headers from an auth proxy, provider-specific headers like
`OpenAI-Organization` or `anthropic-beta` - is dropped.

```bash
curl http://localhost:8080/proxy/openai/models | jq .
```
