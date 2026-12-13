# Local Engines

Three reserved models run inside the gateway without any provider:

| Model                | Endpoint                        | Engine                      | Enabled by               |
| -------------------- | ------------------------------- | --------------------------- | ------------------------ |
| `local/qwen3-tts`    | `POST /v1/audio/speech`         | llama.cpp's `llama-tts`     | `AUDIO_ENABLED`          |
| `local/whisper-tiny` | `POST /v1/audio/transcriptions` | whisper.cpp's `whisper-cli` | `TRANSCRIPTIONS_ENABLED` |
| `local/musetalk`     | `POST /v1/videos`               | `musetalk` lip-sync         | `VIDEOS_ENABLED`         |

They keep their binaries and models in the shared `~/.infer` cache and answer
`503` with `Retry-After` while something is missing. `GET /v1/models?provider=local`
lists the enabled ones.

## Flavours

- [docker-compose](docker-compose/README.md) - the published image with speech
  and transcription on, a volume for `~/.infer`, and a walkthrough that speaks a
  sentence and transcribes it back

## Lip-sync with `local/musetalk`

Unlike the speech and transcription engines, the lip-sync engine downloads
nothing - it must be installed before the gateway can render:

- the `musetalk` executable at `~/.infer/bin/tools/musetalk`
- the `mlx-community/MuseTalk-1.5-fp16` weights in
  `~/.infer/models/huggingface/mlx-community/MuseTalk-1.5-fp16/`
  (`unet.safetensors` must be there), which `infer models download mlx-community/MuseTalk-1.5-fp16`
  fetches

`~` is the home directory of the user running the gateway. Until both exist,
`POST /v1/videos` answers `503` with `Retry-After: 30` and a message naming what
is missing. The published image does not ship `musetalk`, so run the gateway
where it is installed:

```bash
VIDEOS_ENABLED=true inference-gateway
```

Submit a portrait and a voice clip - the `speech.wav` from the
[compose walkthrough](docker-compose/README.md) works:

```bash
curl -s http://localhost:8080/v1/videos \
  -F model=local/musetalk -F input_reference=@portrait.png -F audio=@speech.wav | jq .
```

The answer is a job whose `id` starts with `local:`. Renders run one at a time,
so poll until `status` is `completed` (or `failed`, with an `error.message`),
then download:

```bash
curl -s http://localhost:8080/v1/videos/local:<id> | jq .status
curl http://localhost:8080/v1/videos/local:<id>/content -o talking.mp4
```

Local jobs live in memory - a gateway restart forgets them, and the oldest
finished renders are dropped once more than 16 are kept.
