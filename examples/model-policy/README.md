# Model Policy

Model access policy: `ALLOWED_MODELS` keeps clients to a list of models,
`DISALLOWED_MODELS` blocks a list of models. Entries match the full
`provider/model` id or the bare model name, a denied request answers `403`,
`GET /v1/models` is filtered the same way and the raw `/proxy` passthrough is
switched off while either list is set. See [Configurations.md](../../Configurations.md).

## Flavours

- [docker-compose](docker-compose/README.md) - an allow list, a deny list and
  a routing pool alias under the allow list
