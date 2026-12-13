# Local Engines Example (Docker Compose)

Runs the published image with the built-in speech and transcription engines
and no provider at all. `local/qwen3-tts` speaks a sentence, `local/whisper-tiny`
writes it back down.

## How it works

- `AUDIO_ENABLED=true` serves `/v1/audio/speech`, and with
  `AUDIO_LOCAL_AUTO_DOWNLOAD=true` the gateway fetches llama.cpp's `llama-tts`
  and the Qwen3-TTS GGUF models in the background at startup.
- `TRANSCRIPTIONS_ENABLED=true` serves `/v1/audio/transcriptions` and fetches
  whisper.cpp's `whisper-cli` and the `ggml-tiny.bin` model the same way.
- Both binaries are pinned by release and sha256 for linux-amd64 and
  linux-arm64, so the image runs on either architecture.
- The image runs as uid `65532` with `HOME=/home/nonroot`. The downloads land in
  `~/.infer`, so the named volume `infer-cache` is mounted at `/home/nonroot` -
  it keeps the cache writable and survives `docker compose down`.
- Until the assets are on disk, the endpoints answer `503` with a `Retry-After`
  header (`10` seconds).

`VIDEOS_ENABLED` stays off here: the image does not ship the `musetalk` engine
behind `local/musetalk` - see the [domain README](../README.md#lip-sync-with-localmusetalk).

## Quick Start

```bash
docker compose up -d
```

No `.env` is needed - nothing here calls a provider.

### 1. Wait for the downloads

The first speech request polls through the download phase, then writes
`speech.wav`:

```bash
until [ "$(curl -s -o speech.wav -w '%{http_code}' http://localhost:8080/v1/audio/speech \
  -H 'Content-Type: application/json' \
  -d '{"model":"local/qwen3-tts","input":"Ahoy! Welcome aboard the Inference Gateway."}')" = 200 ]; do
  cat speech.wav; echo
  sleep 10
done
```

While the assets download, each round prints the `503` body naming what is
still missing. `docker compose logs -f inference-gateway` shows the download
progress.

### 2. Transcribe it back

```bash
until [ "$(curl -s -o transcript.json -w '%{http_code}' http://localhost:8080/v1/audio/transcriptions \
  -F file=@speech.wav -F model=local/whisper-tiny)" = 200 ]; do
  sleep 10
done
jq . transcript.json
```

The upload's extension names its format - `flac`, `mp3`, `ogg` or `wav`. See
the [REST endpoints](../../rest-endpoints/README.md#transcriptions---post-v1audiotranscriptions)
examples for `response_format` and `timestamp_granularities`.

### 3. List the engines

```bash
curl -s 'http://localhost:8080/v1/models?provider=local&include=modalities' | jq .
```

Only the engines whose API is enabled are listed, each with
`"served_by": "local"` and `"owned_by": "inference-gateway"`. Filter by modality
to find the speech-to-text one:

```bash
curl -s 'http://localhost:8080/v1/models?input_modalities=audio&output_modalities=text' | jq '.data[].id'
```

## Clean up

```bash
docker compose down      # keeps the downloaded assets in the infer-cache volume
docker compose down -v   # removes them too
```
