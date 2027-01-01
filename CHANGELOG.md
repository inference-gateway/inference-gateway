# Changelog

All notable changes to this project will be documented in this file.

## [0.73.0](https://github.com/inference-gateway/inference-gateway/compare/v0.72.1...v0.73.0) (2027-01-01)

### ✨ Features

* **chat:** switch reasoning off with reasoning_effort none ([#1051](https://github.com/inference-gateway/inference-gateway/issues/1051)) ([5284636](https://github.com/inference-gateway/inference-gateway/commit/52846369e7602541cd84ec6aedac7bdfc7c783a4)), closes [#1042](https://github.com/inference-gateway/inference-gateway/issues/1042), references [inference-gateway/schemas#402](https://github.com/inference-gateway/schemas/issues/402)
* **provider:** add MartLLM provider from schemas v1.20.0 ([#1039](https://github.com/inference-gateway/inference-gateway/issues/1039)) ([3718812](https://github.com/inference-gateway/inference-gateway/commit/371881219cf2c58a81d136606532622c6e616f9d))
* **provider:** add Nexroute with schemas v1.21.0 ([#1046](https://github.com/inference-gateway/inference-gateway/issues/1046)) ([0529439](https://github.com/inference-gateway/inference-gateway/commit/0529439a9b055536446ba537faf37aef4f7606a3))

### 🐛 Bug Fixes

* **guardrails:** check a chat prompt once, not again on /proxy ([#1044](https://github.com/inference-gateway/inference-gateway/issues/1044)) ([0ad869c](https://github.com/inference-gateway/inference-gateway/commit/0ad869c55275fe8e8ac80f36ea8663c12a49c5c1)), closes [#1043](https://github.com/inference-gateway/inference-gateway/issues/1043)

### 🔧 Miscellaneous

* **deps:** bump golang.org/x/text ([#1047](https://github.com/inference-gateway/inference-gateway/issues/1047)) ([d922dc1](https://github.com/inference-gateway/inference-gateway/commit/d922dc19039ad297ef22fb230d8c75b6cc7ebdfb))
* **deps:** bump golang.org/x/text ([#1048](https://github.com/inference-gateway/inference-gateway/issues/1048)) ([5952c7b](https://github.com/inference-gateway/inference-gateway/commit/5952c7beb55e69a8eb80898cd5943eb310d894a8))
* **deps:** bump golang.org/x/text ([#1049](https://github.com/inference-gateway/inference-gateway/issues/1049)) ([ce1b840](https://github.com/inference-gateway/inference-gateway/commit/ce1b8408992a344bce707cb65b7ac59b22eaa798))

## [0.72.1](https://github.com/inference-gateway/inference-gateway/compare/v0.72.0...v0.72.1) (2026-12-30)

### 🐛 Bug Fixes

* **mcp:** keep the extra content of streamed tool calls ([#1041](https://github.com/inference-gateway/inference-gateway/issues/1041)) ([0dadb19](https://github.com/inference-gateway/inference-gateway/commit/0dadb19201f41c4e5c09ef9cc5f1fd78fed7d83b))
* **mcp:** return the usage of streamed chats ([#1040](https://github.com/inference-gateway/inference-gateway/issues/1040)) ([0aa74ee](https://github.com/inference-gateway/inference-gateway/commit/0aa74ee9ae1651ddfa04f4b2138d036ab403ea9a))
* **mcp:** send structured tool results to the model once ([#1037](https://github.com/inference-gateway/inference-gateway/issues/1037)) ([0f338ea](https://github.com/inference-gateway/inference-gateway/commit/0f338eaad6d2042e07a3f4271a2a2d6cfa5e894d)), closes [#1036](https://github.com/inference-gateway/inference-gateway/issues/1036)

### 🔧 Miscellaneous

* **deps:** bump the github-actions group with 2 updates ([#1035](https://github.com/inference-gateway/inference-gateway/issues/1035)) ([960da8c](https://github.com/inference-gateway/inference-gateway/commit/960da8c0605cc99742a2241b2cc497813ab64104))
* **modelsdev:** sync the models.dev metadata table ([#1038](https://github.com/inference-gateway/inference-gateway/issues/1038)) ([2c14086](https://github.com/inference-gateway/inference-gateway/commit/2c140869b63d324157c64d0e2752ed30807cecc3))

## [0.72.0](https://github.com/inference-gateway/inference-gateway/compare/v0.71.4...v0.72.0) (2026-12-27)

### ✨ Features

* sync generated types with schemas v1.19.0 ([#1030](https://github.com/inference-gateway/inference-gateway/issues/1030)) ([12fbb85](https://github.com/inference-gateway/inference-gateway/commit/12fbb8599098c61b9a8a8d4494c42c27e4d43b6e))

### 📚 Documentation

* add GreenPT example to rest-endpoints ([#1032](https://github.com/inference-gateway/inference-gateway/issues/1032)) ([d2c5f70](https://github.com/inference-gateway/inference-gateway/commit/d2c5f70b16d4a77bbe441a8b1f5af2cb8fc121be))
* add GreenPT provider from schemas v1.19.0 ([#1031](https://github.com/inference-gateway/inference-gateway/issues/1031)) ([b8426b3](https://github.com/inference-gateway/inference-gateway/commit/b8426b3808d137820a82bb1cdc6a1b3245cbec18))

### ✅ Miscellaneous

* cover GreenPT model discovery and chat routing ([#1033](https://github.com/inference-gateway/inference-gateway/issues/1033)) ([c028d4b](https://github.com/inference-gateway/inference-gateway/commit/c028d4be7dda2757269a76de63da07bf570cd85c))

## [0.71.4](https://github.com/inference-gateway/inference-gateway/compare/v0.71.3...v0.71.4) (2026-12-26)

### 👷 CI

* set up orchestrators from repos.yaml ([#1027](https://github.com/inference-gateway/inference-gateway/issues/1027)) ([c179855](https://github.com/inference-gateway/inference-gateway/commit/c179855c9a49a85fd053f74882c1b4b6b6b19020))

### 📚 Documentation

* **examples:** add a model access policy example ([#1021](https://github.com/inference-gateway/inference-gateway/issues/1021)) ([42f79e2](https://github.com/inference-gateway/inference-gateway/commit/42f79e298d84f9025772d31945cca6dafb0cad95))
* **examples:** add local engines example and model listing filters ([#1020](https://github.com/inference-gateway/inference-gateway/issues/1020)) ([2f5b562](https://github.com/inference-gateway/inference-gateway/commit/2f5b562eba96f38948f639e91c30b93a2ad17d6a))
* **examples:** fix monitoring time server path and metrics endpoint ([#1015](https://github.com/inference-gateway/inference-gateway/issues/1015)) ([e54f415](https://github.com/inference-gateway/inference-gateway/commit/e54f41518152c0161b539d28a558fc3b40615d13))
* **examples:** fix stale mcp compose prompts and mtls operator claim ([#1018](https://github.com/inference-gateway/inference-gateway/issues/1018)) ([ff8c72f](https://github.com/inference-gateway/inference-gateway/commit/ff8c72f64c21d24cc8a96fe13ba2c666f0baad80))
* **readme:** pin a cosign-verifiable release in the install example ([#1016](https://github.com/inference-gateway/inference-gateway/issues/1016)) ([6f91fba](https://github.com/inference-gateway/inference-gateway/commit/6f91fba754d58bbe28a4eb065463e7af4be78f46))
* **readme:** scope the team label to telemetry middleware series ([#1017](https://github.com/inference-gateway/inference-gateway/issues/1017)) ([d809c75](https://github.com/inference-gateway/inference-gateway/commit/d809c757e1d1b49a4fac20cb27b683d88e918362)), closes [#1008](https://github.com/inference-gateway/inference-gateway/issues/1008)
* replace deprecated model ids in README and examples ([#1019](https://github.com/inference-gateway/inference-gateway/issues/1019)) ([cbc9baa](https://github.com/inference-gateway/inference-gateway/commit/cbc9baa5c7369a8f2cc51fa00bd9a13d42b409b3))

### 🔧 Miscellaneous

* **deps:** bump github.com/open-policy-agent/opa ([#1024](https://github.com/inference-gateway/inference-gateway/issues/1024)) ([2c3265b](https://github.com/inference-gateway/inference-gateway/commit/2c3265b1153d9f5c825c4cc78812baa29df8ff8c))
* **deps:** bump hono in /examples/mcp/docker-compose/pizza-server ([#1028](https://github.com/inference-gateway/inference-gateway/issues/1028)) ([a9729e2](https://github.com/inference-gateway/inference-gateway/commit/a9729e25e4b3d24408444551ef5304636629e658))
* **deps:** bump peter-evans/create-pull-request ([#1025](https://github.com/inference-gateway/inference-gateway/issues/1025)) ([f33c8ea](https://github.com/inference-gateway/inference-gateway/commit/f33c8ea755e823a2382429dfb8800f8ca790c41d))
* **deps:** bump the gomod group with 7 updates ([#1022](https://github.com/inference-gateway/inference-gateway/issues/1022)) ([1447dd8](https://github.com/inference-gateway/inference-gateway/commit/1447dd8d1dee29284a8a09fda24d85258c9f6574))
* **modelsdev:** sync the models.dev metadata table ([#1023](https://github.com/inference-gateway/inference-gateway/issues/1023)) ([41b2a8f](https://github.com/inference-gateway/inference-gateway/commit/41b2a8fb9ccb9c46dafc210f306422ec22079d20))
* **modelsdev:** sync the models.dev metadata table ([#1026](https://github.com/inference-gateway/inference-gateway/issues/1026)) ([8698b72](https://github.com/inference-gateway/inference-gateway/commit/8698b7240e8537fd884b3ee6a05a6c291664570a))

## [0.71.3](https://github.com/inference-gateway/inference-gateway/compare/v0.71.2...v0.71.3) (2026-12-07)

### 🐛 Bug Fixes

* **api:** enforce body size limit on raw proxy and mcp middleware ([#1005](https://github.com/inference-gateway/inference-gateway/issues/1005)) ([3dc6445](https://github.com/inference-gateway/inference-gateway/commit/3dc64453278208ab53dbe19620c86228d7603498)), closes [#1003](https://github.com/inference-gateway/inference-gateway/issues/1003)
* **api:** enforce the model policy on the raw proxy and the MCP streaming path ([#1006](https://github.com/inference-gateway/inference-gateway/issues/1006)) ([1ff1425](https://github.com/inference-gateway/inference-gateway/commit/1ff1425915387859d6c5cb5b7b8e4add946dcbe2))
* **telemetry:** bind metrics server to TELEMETRY_METRICS_HOST ([#1000](https://github.com/inference-gateway/inference-gateway/issues/1000)) ([883f587](https://github.com/inference-gateway/inference-gateway/commit/883f5872ec0497baf0ae7eb3152f87ef723639f3)), closes [#999](https://github.com/inference-gateway/inference-gateway/issues/999)

### 👷 CI

* **release:** bump semantic-release to 26.0.1 on node 26 ([#1002](https://github.com/inference-gateway/inference-gateway/issues/1002)) ([597f509](https://github.com/inference-gateway/inference-gateway/commit/597f509f170819167981992a216ec571bebcf43d))

### 🔧 Miscellaneous

* **deps:** bump the gomod group with 8 updates ([#1001](https://github.com/inference-gateway/inference-gateway/issues/1001)) ([e3710cc](https://github.com/inference-gateway/inference-gateway/commit/e3710ccbf7a415643dc1ddae46e1e8f646064d55))
* **modelsdev:** sync the models.dev metadata table ([#1007](https://github.com/inference-gateway/inference-gateway/issues/1007)) ([d6f68fd](https://github.com/inference-gateway/inference-gateway/commit/d6f68fd43d9b964c9fae576ef598fd138daa575b))

## [0.71.2](https://github.com/inference-gateway/inference-gateway/compare/v0.71.1...v0.71.2) (2026-12-06)

### ♻️ Improvements

* **api:** share the provider resolution preamble ([#995](https://github.com/inference-gateway/inference-gateway/issues/995)) ([f45e6df](https://github.com/inference-gateway/inference-gateway/commit/f45e6dfd5c8465eab89fde105005f095079a3216)), closes [#990](https://github.com/inference-gateway/inference-gateway/issues/990)
* bump oapi-codegen to v2.9.0 ([#997](https://github.com/inference-gateway/inference-gateway/issues/997)) ([a75761f](https://github.com/inference-gateway/inference-gateway/commit/a75761f8cd5ed82fbc313374d122ac517c9314fd)), references [#993](https://github.com/inference-gateway/inference-gateway/issues/993)
* clean up oapi-codegen configuration comments ([2b363c4](https://github.com/inference-gateway/inference-gateway/commit/2b363c414ec7bed525f3d0d03fb5dd634c1bf138))
* **proxy:** flatten dev response logging and name literals ([#996](https://github.com/inference-gateway/inference-gateway/issues/996)) ([916ff8d](https://github.com/inference-gateway/inference-gateway/commit/916ff8dbda940b20e0acf86cc443913972ba7edb)), closes [#991](https://github.com/inference-gateway/inference-gateway/issues/991)
* **tts:** drop stale CLI lockstep ponytail marker ([#994](https://github.com/inference-gateway/inference-gateway/issues/994)) ([6434a1a](https://github.com/inference-gateway/inference-gateway/commit/6434a1ad62b0d3894400054a5fd096b5a94c7df8)), closes [#989](https://github.com/inference-gateway/inference-gateway/issues/989)
* **videos:** give the gateway video id a value type ([#998](https://github.com/inference-gateway/inference-gateway/issues/998)) ([ec5156a](https://github.com/inference-gateway/inference-gateway/commit/ec5156a6d513c5f0404835ca3be112941b11ff35)), closes [#992](https://github.com/inference-gateway/inference-gateway/issues/992)

## [0.71.1](https://github.com/inference-gateway/inference-gateway/compare/v0.71.0...v0.71.1) (2026-12-05)

### 🔧 Miscellaneous

* **deps:** bump actions/setup-node ([#988](https://github.com/inference-gateway/inference-gateway/issues/988)) ([481d64d](https://github.com/inference-gateway/inference-gateway/commit/481d64d24080caaa455d8add10c2acb99730ecce))
* **deps:** bump flox dependencies to latest ([#987](https://github.com/inference-gateway/inference-gateway/issues/987)) ([6b03dbb](https://github.com/inference-gateway/inference-gateway/commit/6b03dbbbfe98b95690ecd088cd996a15fb2e0aa4))

## [0.71.0](https://github.com/inference-gateway/inference-gateway/compare/v0.70.0...v0.71.0) (2026-12-05)

### ✨ Features

* **models:** filter get /v1/models by modality and list the built-in engines as local models ([#986](https://github.com/inference-gateway/inference-gateway/issues/986)) ([6059d41](https://github.com/inference-gateway/inference-gateway/commit/6059d41a497c6e32a6e51dfc9becdc9e2422733f)), references [schemas#361](https://github.com/schemas/issues/361)

## [0.70.0](https://github.com/inference-gateway/inference-gateway/compare/v0.69.1...v0.70.0) (2026-12-05)

### ✨ Features

* **audio:** transcribe speech locally with whisper.cpp on /v1/audio/transcriptions ([#984](https://github.com/inference-gateway/inference-gateway/issues/984)) ([5d1ae53](https://github.com/inference-gateway/inference-gateway/commit/5d1ae53b9019a4955f659660ee1104fa3fb3974f))
* sync generated types with schemas v1.15.1 ([#983](https://github.com/inference-gateway/inference-gateway/issues/983)) ([d741541](https://github.com/inference-gateway/inference-gateway/commit/d7415419145b9f87ee32f5fa7cac12f78515ff09))

### 🐛 Bug Fixes

* **mcp:** preserve DONE markers embedded in stream content ([#981](https://github.com/inference-gateway/inference-gateway/issues/981)) ([8abdcdd](https://github.com/inference-gateway/inference-gateway/commit/8abdcdd3010000c4f105217cedda4fb3625a1ff8))

## [0.69.1](https://github.com/inference-gateway/inference-gateway/compare/v0.69.0...v0.69.1) (2026-11-30)

### ♻️ Improvements

* **api:** share one capability-gate 404 helper ([#978](https://github.com/inference-gateway/inference-gateway/issues/978)) ([75bb6bc](https://github.com/inference-gateway/inference-gateway/commit/75bb6bc250ce6b92e5c57d2804bc1217d7d21b1c))
* **api:** share one filter-and-render tail in ListModelsHandler ([#977](https://github.com/inference-gateway/inference-gateway/issues/977)) ([b7e8c8f](https://github.com/inference-gateway/inference-gateway/commit/b7e8c8fb079b4b5d833dea6f76989d5f4d55b83f)), closes [#958](https://github.com/inference-gateway/inference-gateway/issues/958)
* **api:** split ChatCompletionsHandler into steps ([#980](https://github.com/inference-gateway/inference-gateway/issues/980)) ([c4dda62](https://github.com/inference-gateway/inference-gateway/commit/c4dda62a0dfe3796cec542cce5bf4f1e111fa80e))
* **config:** emit startup log lines through log/slog ([#979](https://github.com/inference-gateway/inference-gateway/issues/979)) ([00bf6a2](https://github.com/inference-gateway/inference-gateway/commit/00bf6a26f80ec7ff3db6c61a00f02f6b41b813b5))
* **examples:** migrate keycloak CRs to v2beta1 ([#975](https://github.com/inference-gateway/inference-gateway/issues/975)) ([dd382c6](https://github.com/inference-gateway/inference-gateway/commit/dd382c65dbe4c81f38d06b4fc0fddfb900a1e35d))

### 🐛 Bug Fixes

* **docker:** run the shipped images as the distroless nonroot user ([#967](https://github.com/inference-gateway/inference-gateway/issues/967)) ([4e1a237](https://github.com/inference-gateway/inference-gateway/commit/4e1a237a5a1694b2df49fc9a1fbb53079a8306fd))
* **install:** verify release checksum and cosign signature ([#968](https://github.com/inference-gateway/inference-gateway/issues/968)) ([edc6594](https://github.com/inference-gateway/inference-gateway/commit/edc65949ecac5cc2d1e2bc889257bdf2c77273d2))
* **proxy:** forward only an allow-list of request headers upstream ([#971](https://github.com/inference-gateway/inference-gateway/issues/971)) ([9c2fe77](https://github.com/inference-gateway/inference-gateway/commit/9c2fe77be17f32a568fd8fc29f7785b581a46697))
* **tts:** pin the llama-tts release and sha256 in source ([#976](https://github.com/inference-gateway/inference-gateway/issues/976)) ([edca196](https://github.com/inference-gateway/inference-gateway/commit/edca19661b77ef709a916113972e8f26429e41ff))

### 👷 CI

* set up orchestrators from repos.yaml ([#972](https://github.com/inference-gateway/inference-gateway/issues/972)) ([92abfa0](https://github.com/inference-gateway/inference-gateway/commit/92abfa037e5ddee674dce9aed10a81f03a9e87cb))
* set up orchestrators from repos.yaml ([#974](https://github.com/inference-gateway/inference-gateway/issues/974)) ([3bdc08c](https://github.com/inference-gateway/inference-gateway/commit/3bdc08cd10aee2e031a61b143d5d93e565c6fcfa))

### 🔧 Miscellaneous

* **deps:** bump sigstore/cosign-installer ([#966](https://github.com/inference-gateway/inference-gateway/issues/966)) ([7f756e1](https://github.com/inference-gateway/inference-gateway/commit/7f756e1c7dff4829bbd8c04438b46b1de91b0f18))
* **deps:** bump the gomod group with 3 updates ([#965](https://github.com/inference-gateway/inference-gateway/issues/965)) ([709f5fd](https://github.com/inference-gateway/inference-gateway/commit/709f5fdc2ec9b4599592cc9488ad6f354ff7bafe))
* **examples:** bump keycloak to 26.8.2 ([#969](https://github.com/inference-gateway/inference-gateway/issues/969)) ([bc11cd2](https://github.com/inference-gateway/inference-gateway/commit/bc11cd2df6f230f74c7924af35a20ee70fc9fa9c))
* **modelsdev:** sync the models.dev metadata table ([#973](https://github.com/inference-gateway/inference-gateway/issues/973)) ([d9ac115](https://github.com/inference-gateway/inference-gateway/commit/d9ac115c9778fde1675e72a828221435d063bdb4))

## [0.69.0](https://github.com/inference-gateway/inference-gateway/compare/v0.68.1...v0.69.0) (2026-11-29)

### ⚠ BREAKING CHANGES

* **examples:** between the two releases.

### ✨ Features

* **telemetry:** estimate request cost from models.dev pricing ([#951](https://github.com/inference-gateway/inference-gateway/issues/951)) ([6d371de](https://github.com/inference-gateway/inference-gateway/commit/6d371de58d754f06faab1f5bde508a86dfd23d4a))
* **telemetry:** label gateway-recorded metrics with a team from a token claim ([#953](https://github.com/inference-gateway/inference-gateway/issues/953)) ([3197cff](https://github.com/inference-gateway/inference-gateway/commit/3197cffff874356dedcf8c762d97a28492005fa8)), closes [#952](https://github.com/inference-gateway/inference-gateway/issues/952)

### 🔧 Miscellaneous

* **examples:** pin the kubernetes examples to operator v0.38.0 ([#955](https://github.com/inference-gateway/inference-gateway/issues/955)) ([0698f82](https://github.com/inference-gateway/inference-gateway/commit/0698f82e0e077f9c8c6443a1900cd62dcc63b68b)), closes [#954](https://github.com/inference-gateway/inference-gateway/issues/954), references [#953](https://github.com/inference-gateway/inference-gateway/issues/953)

## [0.68.1](https://github.com/inference-gateway/inference-gateway/compare/v0.68.0...v0.68.1) (2026-11-23)

### ♻️ Improvements

* apply code readability guidelines ([#944](https://github.com/inference-gateway/inference-gateway/issues/944)) ([bca0f0a](https://github.com/inference-gateway/inference-gateway/commit/bca0f0a62eba5537127d5ba07b2ac14085bd1e51)), references [#942](https://github.com/inference-gateway/inference-gateway/issues/942)
* **examples:** share and trim MCP servers, trim rest-endpoints ([#945](https://github.com/inference-gateway/inference-gateway/issues/945)) ([f243767](https://github.com/inference-gateway/inference-gateway/commit/f24376745f652d309b16c476f0528e0ee45ab16f))

### 📚 Documentation

* **agents:** add code readability guidelines ([#941](https://github.com/inference-gateway/inference-gateway/issues/941)) ([c2ee2cb](https://github.com/inference-gateway/inference-gateway/commit/c2ee2cbba5ec49f006ccb29d1b4d4b5db9e4ea52))
* **agents:** sync guidance with commands, routes and toolchain ([#946](https://github.com/inference-gateway/inference-gateway/issues/946)) ([c12797a](https://github.com/inference-gateway/inference-gateway/commit/c12797af3f174490261bae5d2c8077dd245492f6))

### 🔧 Miscellaneous

* **deps:** bump github.com/inference-gateway/tokenless ([#947](https://github.com/inference-gateway/inference-gateway/issues/947)) ([31ae557](https://github.com/inference-gateway/inference-gateway/commit/31ae557223696aa14c48bc83de140723e11f8e4b))
* **deps:** bump the github-actions group with 2 updates ([#948](https://github.com/inference-gateway/inference-gateway/issues/948)) ([3db1027](https://github.com/inference-gateway/inference-gateway/commit/3db1027696fb61162c4d21d21e5fd5ec33ca85e7))
* **modelsdev:** sync the models.dev metadata table ([#949](https://github.com/inference-gateway/inference-gateway/issues/949)) ([e382edd](https://github.com/inference-gateway/inference-gateway/commit/e382edd380608a5a7693e12e829281c95e02ebf7))

## [0.68.0](https://github.com/inference-gateway/inference-gateway/compare/v0.67.2...v0.68.0) (2026-11-17)

### ✨ Features

* sync types with schemas v1.14.1 (nullable stream fields) ([#940](https://github.com/inference-gateway/inference-gateway/issues/940)) ([fe956e3](https://github.com/inference-gateway/inference-gateway/commit/fe956e3c2603cdbf8b23345205bfcf8c09b3cdac))

## [0.67.2](https://github.com/inference-gateway/inference-gateway/compare/v0.67.1...v0.67.2) (2026-11-17)

### ♻️ Improvements

* **api:** dedupe video job retrieval ([#921](https://github.com/inference-gateway/inference-gateway/issues/921)) ([958117a](https://github.com/inference-gateway/inference-gateway/commit/958117af84d8f787989d747b07a8d6b30c14acc1))
* **api:** extract the vision filter from ChatCompletionsHandler ([#924](https://github.com/inference-gateway/inference-gateway/issues/924)) ([e198370](https://github.com/inference-gateway/inference-gateway/commit/e198370379e1b8dd3c97b8568f0c743f7d139c52))
* **providers:** move test message helpers into providers/types/typestest ([#923](https://github.com/inference-gateway/inference-gateway/issues/923)) ([9818214](https://github.com/inference-gateway/inference-gateway/commit/981821473f4c6dcfd5cf2fbc2c3821e4e166c2b9))

### 🐛 Bug Fixes

* **examples:** define the external-guardrail service in the guardrails compose example ([#935](https://github.com/inference-gateway/inference-gateway/issues/935)) ([d7afe65](https://github.com/inference-gateway/inference-gateway/commit/d7afe656a23ea39998d373634f52ca4c0e1b4b3d))

### 👷 CI

* path-filter docs-only PRs into a markdownlint-only job ([#928](https://github.com/inference-gateway/inference-gateway/issues/928)) ([5d4b30d](https://github.com/inference-gateway/inference-gateway/commit/5d4b30df75b1bbeefb82e325e6235e28e04ac8e8)), references [#927](https://github.com/inference-gateway/inference-gateway/issues/927)
* set up orchestrators from repos.yaml ([#929](https://github.com/inference-gateway/inference-gateway/issues/929)) ([6a8695c](https://github.com/inference-gateway/inference-gateway/commit/6a8695c74cd5b8be32bc1859ddb0e334d4dea949))

### 📚 Documentation

* **examples:** add A2A auth, guardrails, telemetry and streaming walkthroughs ([#939](https://github.com/inference-gateway/inference-gateway/issues/939)) ([9551ab0](https://github.com/inference-gateway/inference-gateway/commit/9551ab0596f328bbd3b6037a59714f84e2db2d36))
* **examples:** correct guardrails fail-mode, MCP tool names and mTLS image notes ([#936](https://github.com/inference-gateway/inference-gateway/issues/936)) ([1cc40c0](https://github.com/inference-gateway/inference-gateway/commit/1cc40c0f4768fd0c15543287ddfdaf07e63b5a64)), closes [#931](https://github.com/inference-gateway/inference-gateway/issues/931)
* fix README drift - drop Grafana cost analysis, correct provider count and Decisions 400 error ([#927](https://github.com/inference-gateway/inference-gateway/issues/927)) ([f0b058b](https://github.com/inference-gateway/inference-gateway/commit/f0b058b461ca40dae3a28bb4bf4f501614c36d3d))
* **observability:** add an OpenTelemetry tracing example to the monitoring domain ([#938](https://github.com/inference-gateway/inference-gateway/issues/938)) ([d145448](https://github.com/inference-gateway/inference-gateway/commit/d145448f21df62f7e1ea22c8bfa0c54ad5472617))
* replace deprecated or unknown model ids in README and example snippets ([#937](https://github.com/inference-gateway/inference-gateway/issues/937)) ([0145e56](https://github.com/inference-gateway/inference-gateway/commit/0145e562e8819c8eda9602edb94276cbc86e2dc3))

### 🔧 Miscellaneous

* **deps:** align CI markdownlint-cli pin with Flox (0.49.1 -> 0.50.0) ([#922](https://github.com/inference-gateway/inference-gateway/issues/922)) ([b503931](https://github.com/inference-gateway/inference-gateway/commit/b50393199aa5d47c90b7b9b6ff2a3bba09f7f7e5))

### ✅ Miscellaneous

* **api:** use typestest message helpers in vision filter test ([#925](https://github.com/inference-gateway/inference-gateway/issues/925)) ([cc534b9](https://github.com/inference-gateway/inference-gateway/commit/cc534b98a3c1e1958d7eb36c1095244ddf569f32))

## [0.67.1](https://github.com/inference-gateway/inference-gateway/compare/v0.67.0...v0.67.1) (2026-11-16)

### ♻️ Improvements

* **api:** extract shared bounded upstream body read and error relay helpers ([#914](https://github.com/inference-gateway/inference-gateway/issues/914)) ([63ed5bb](https://github.com/inference-gateway/inference-gateway/commit/63ed5bbe8d9bc14f7d40b3b5cedadd0bbc94b894))
* **api:** reuse readBodyOrRespond in speech, proxy and responses handlers ([#913](https://github.com/inference-gateway/inference-gateway/issues/913)) ([1074452](https://github.com/inference-gateway/inference-gateway/commit/1074452a0464d4c58d5ccbfb2f7b58ebc7075676))
* **internal:** move systemone under internal/decisions ([#906](https://github.com/inference-gateway/inference-gateway/issues/906)) ([7bcbbbe](https://github.com/inference-gateway/inference-gateway/commit/7bcbbbe30bf3b8d672e694e238d7e9a0d03187a3))
* **internal:** replace firstNonEmpty helpers with cmp.Or ([#901](https://github.com/inference-gateway/inference-gateway/issues/901)) ([7599536](https://github.com/inference-gateway/inference-gateway/commit/7599536136665bed8ba356e94cac5c6e0559bf9b))
* **internal:** unify OpenAI size parsing into one videos.Size value object ([#902](https://github.com/inference-gateway/inference-gateway/issues/902)) ([434c70b](https://github.com/inference-gateway/inference-gateway/commit/434c70b1c37f6887fbc9fffd551e08b3e366e822))
* **multipart:** replace the four formValue helpers with url.Values.Get ([#904](https://github.com/inference-gateway/inference-gateway/issues/904)) ([3273cd0](https://github.com/inference-gateway/inference-gateway/commit/3273cd04e4da9ceb93a4b4b7606e5365a6b10fac))
* **multipart:** use stdlib multipart.FileContentDisposition ([#900](https://github.com/inference-gateway/inference-gateway/issues/900)) ([2762954](https://github.com/inference-gateway/inference-gateway/commit/276295439245d6da9443c54c5f08ba2f9f7b46c7))

### 🐛 Bug Fixes

* **examples:** repair relative paths left one level short by the example regrouping ([#894](https://github.com/inference-gateway/inference-gateway/issues/894)) ([310887b](https://github.com/inference-gateway/inference-gateway/commit/310887bc4aa549b97cf7d475e136c3126945ec87))

### 👷 CI

* align Dependabot schedule and grouping ([#908](https://github.com/inference-gateway/inference-gateway/issues/908)) ([f870560](https://github.com/inference-gateway/inference-gateway/commit/f8705606c148e91c864cfbe7e4d6c42a23a8bb49))

### 📚 Documentation

* **examples:** add Decisions API, provider passthrough and routing pool examples ([#892](https://github.com/inference-gateway/inference-gateway/issues/892)) ([d5b6c0d](https://github.com/inference-gateway/inference-gateway/commit/d5b6c0d52d93a2fe47f8c4b911e0265d5f0c111d))
* **examples:** correct MCP compose README to match gateway behaviour ([#890](https://github.com/inference-gateway/inference-gateway/issues/890)) ([3b34c50](https://github.com/inference-gateway/inference-gateway/commit/3b34c500a55d2da4a029242c0bf62411004388f3))
* **examples:** guardrails redaction and external service examples ([#893](https://github.com/inference-gateway/inference-gateway/issues/893)) ([4feb157](https://github.com/inference-gateway/inference-gateway/commit/4feb157e230952e0b44cf0eb2c3b8eb429e42025))
* **readme:** refresh videos endpoints, provider count, modality values and k8s example notes ([#891](https://github.com/inference-gateway/inference-gateway/issues/891)) ([e987f7f](https://github.com/inference-gateway/inference-gateway/commit/e987f7fdcfb68530d7f77883059d8a7290da685d))

### 🔧 Miscellaneous

* **ci:** bump goreleaser to v2.20.2 in release workflow ([#903](https://github.com/inference-gateway/inference-gateway/issues/903)) ([f106257](https://github.com/inference-gateway/inference-gateway/commit/f1062578a19d50617ad4ab57fddb695626f564c1))
* **deps:** bump flox dependencies to latest ([#907](https://github.com/inference-gateway/inference-gateway/issues/907)) ([fbf7d7e](https://github.com/inference-gateway/inference-gateway/commit/fbf7d7e7774ec6a12ad0407076eed6a90374d82b))
* **deps:** bump github.com/open-policy-agent/opa ([#909](https://github.com/inference-gateway/inference-gateway/issues/909)) ([a90df83](https://github.com/inference-gateway/inference-gateway/commit/a90df8314a9947dfd85f080f030c8e7525bb8186))
* **modelsdev:** sync the models.dev metadata table ([#916](https://github.com/inference-gateway/inference-gateway/issues/916)) ([868d2cc](https://github.com/inference-gateway/inference-gateway/commit/868d2ccd41767d1c768f9666dff84d7803c29e8d))

## [0.67.0](https://github.com/inference-gateway/inference-gateway/compare/v0.66.0...v0.67.0) (2026-11-15)

### ✨ Features

* **audio:** take the sfx video as a url or data uri in the json body ([#878](https://github.com/inference-gateway/inference-gateway/issues/878)) ([abe85ed](https://github.com/inference-gateway/inference-gateway/commit/abe85edcd5c926311ebc73d31dba9a6a49b2d8e4))
* sync generated types with schemas v1.14.0 ([#877](https://github.com/inference-gateway/inference-gateway/issues/877)) ([d75ccf6](https://github.com/inference-gateway/inference-gateway/commit/d75ccf6b34baa87a93cd4f20f0117f12a28934c3))

### ♻️ Improvements

* **examples:** group examples by domain instead of deployment tool ([#883](https://github.com/inference-gateway/inference-gateway/issues/883)) ([beb80f6](https://github.com/inference-gateway/inference-gateway/commit/beb80f64a01d8611f8bd45ffaad79220db659917))
* **internal:** merge the generator packages into internal/gen ([#882](https://github.com/inference-gateway/inference-gateway/issues/882)) ([4c134e4](https://github.com/inference-gateway/inference-gateway/commit/4c134e400c930fc2226050a956cc55e0ae31dc98))
* **internal:** split elevenlabs by capability ([#880](https://github.com/inference-gateway/inference-gateway/issues/880)) ([9fcdb9a](https://github.com/inference-gateway/inference-gateway/commit/9fcdb9a2750f4cadf6796c75cc35cffa78fbd989))

### 🐛 Bug Fixes

* **benchmarks:** pool the baseline from recent CI runs and drop ProviderTransformations from the sec/op gate ([#875](https://github.com/inference-gateway/inference-gateway/issues/875)) ([d19a0e0](https://github.com/inference-gateway/inference-gateway/commit/d19a0e0746a69e3e74b063a63ee72a06d8773afc)), closes [#874](https://github.com/inference-gateway/inference-gateway/issues/874), references [#809](https://github.com/inference-gateway/inference-gateway/issues/809)
* **streaming:** accept SSE data fields without a space ([#884](https://github.com/inference-gateway/inference-gateway/issues/884)) ([92fa307](https://github.com/inference-gateway/inference-gateway/commit/92fa30755c481edeb1cd9a10b5a179361c65faaa))

## [0.66.0](https://github.com/inference-gateway/inference-gateway/compare/v0.65.0...v0.66.0) (2026-11-14)

### ✨ Features

* **audio:** score a video on the sfx endpoint ([#864](https://github.com/inference-gateway/inference-gateway/issues/864)) ([0918529](https://github.com/inference-gateway/inference-gateway/commit/0918529e36f93178d8dbc9f9662d1a3765598b4b))
* **audio:** score a video with elevenlabs on the sfx endpoint ([#871](https://github.com/inference-gateway/inference-gateway/issues/871)) ([14f06ff](https://github.com/inference-gateway/inference-gateway/commit/14f06ff3b64d0f1bf70e86f8522243d2f3f4f6ec))
* **elevenlabs:** serve image edits through an elevenlabs image generation ([#856](https://github.com/inference-gateway/inference-gateway/issues/856)) ([ad8312c](https://github.com/inference-gateway/inference-gateway/commit/ad8312cbd4d831082633c7a83d3a0c3b4ff10da2)), closes [#855](https://github.com/inference-gateway/inference-gateway/issues/855)
* **providers:** add mirelo for sound-effect generation ([#845](https://github.com/inference-gateway/inference-gateway/issues/845)) ([749626d](https://github.com/inference-gateway/inference-gateway/commit/749626da2ed600cd7388b2649affe13aed02053f))
* **videos:** dub a video with mirelo's generated sound ([#870](https://github.com/inference-gateway/inference-gateway/issues/870)) ([07007b7](https://github.com/inference-gateway/inference-gateway/commit/07007b7f8a29f9049d4b5a6efbdc4a1a77520746)), closes [#868](https://github.com/inference-gateway/inference-gateway/issues/868)
* **videos:** lip-sync locally with local/musetalk ([#860](https://github.com/inference-gateway/inference-gateway/issues/860)) ([1442a30](https://github.com/inference-gateway/inference-gateway/commit/1442a3013ec3ac9ca5fc03059887354e539641be))

### ♻️ Improvements

* **api:** split routes.go into capability files with pure moves ([#873](https://github.com/inference-gateway/inference-gateway/issues/873)) ([f0841b4](https://github.com/inference-gateway/inference-gateway/commit/f0841b4d65a86afd002eebdf518a0c0db3e830f9)), references [#869](https://github.com/inference-gateway/inference-gateway/issues/869)

### 🐛 Bug Fixes

* **elevenlabs:** send a driving wav as audio/wav ([#859](https://github.com/inference-gateway/inference-gateway/issues/859)) ([f699c77](https://github.com/inference-gateway/inference-gateway/commit/f699c777369ab86960e7f3b46879c6e04fdb139b)), closes [#858](https://github.com/inference-gateway/inference-gateway/issues/858)
* **sfx:** use the exported video field constants in Dub ([#872](https://github.com/inference-gateway/inference-gateway/issues/872)) ([7f7b6a7](https://github.com/inference-gateway/inference-gateway/commit/7f7b6a7eadeaede81a79d0b94bf9f2182da99b7c))

### 🔧 Miscellaneous

* **deps:** bump peter-evans/create-pull-request ([#861](https://github.com/inference-gateway/inference-gateway/issues/861)) ([a347131](https://github.com/inference-gateway/inference-gateway/commit/a3471310131ed95f2be6f94ff4f4bf855c29a448))
* **deps:** bump the gomod group with 6 updates ([#862](https://github.com/inference-gateway/inference-gateway/issues/862)) ([8823fbc](https://github.com/inference-gateway/inference-gateway/commit/8823fbc91d58aaab9a5b1ba9d7d902c940b613ff))

### ✅ Miscellaneous

* **videos:** fail when a video provider has no translator or job mapper ([#854](https://github.com/inference-gateway/inference-gateway/issues/854)) ([6eb3757](https://github.com/inference-gateway/inference-gateway/commit/6eb3757491d46a6072d2d2596cddb0f1b9b0b869))

## [0.65.0](https://github.com/inference-gateway/inference-gateway/compare/v0.64.0...v0.65.0) (2026-11-13)

### ✨ Features

* **elevenlabs:** speak in a voice sample by cloning it once per sample ([#852](https://github.com/inference-gateway/inference-gateway/issues/852)) ([1e80db9](https://github.com/inference-gateway/inference-gateway/commit/1e80db9e8497501debe5f6e3656c7f652b386c46))

## [0.64.0](https://github.com/inference-gateway/inference-gateway/compare/v0.63.5...v0.64.0) (2026-11-13)

### ✨ Features

* **elevenlabs:** serve wav for speech ([#851](https://github.com/inference-gateway/inference-gateway/issues/851)) ([2e470a2](https://github.com/inference-gateway/inference-gateway/commit/2e470a2e5e91fc9984ee5de492f9caddda0e6075))

### 🔧 Miscellaneous

* **deps:** bump @hono/node-server ([#849](https://github.com/inference-gateway/inference-gateway/issues/849)) ([f376111](https://github.com/inference-gateway/inference-gateway/commit/f376111c27056c50eb2a4e547d2669bd29edf49a))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#850](https://github.com/inference-gateway/inference-gateway/issues/850)) ([5c41f05](https://github.com/inference-gateway/inference-gateway/commit/5c41f056a22abf514330e1b96f1ec96bd598883c))

## [0.63.5](https://github.com/inference-gateway/inference-gateway/compare/v0.63.4...v0.63.5) (2026-11-12)

### 🐛 Bug Fixes

* **audio:** keep the response open while a local synthesis runs ([#846](https://github.com/inference-gateway/inference-gateway/issues/846)) ([9534899](https://github.com/inference-gateway/inference-gateway/commit/953489913862d08ecf957467b9d77d35991586d4))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.308 -> 2.1.318 ([#843](https://github.com/inference-gateway/inference-gateway/issues/843)) ([1c94770](https://github.com/inference-gateway/inference-gateway/commit/1c947701a4b66f5906913fbd63f589430abf19c0))
* **release:** 🔖 0.63.5 [skip ci] ([e41f22a](https://github.com/inference-gateway/inference-gateway/commit/e41f22affa502f5225de75886d31b072e18b06d0))

## [0.63.4](https://github.com/inference-gateway/inference-gateway/compare/v0.63.3...v0.63.4) (2026-11-10)

### 🔧 Miscellaneous

* **modelsdev:** sync the models.dev metadata table ([#842](https://github.com/inference-gateway/inference-gateway/issues/842)) ([e525ca4](https://github.com/inference-gateway/inference-gateway/commit/e525ca4b94946b13acf0328cee7c5a11d81e3cda))

## [0.63.3](https://github.com/inference-gateway/inference-gateway/compare/v0.63.2...v0.63.3) (2026-11-09)

### 🔧 Miscellaneous

* **modelsdev:** sync the models.dev metadata table ([#841](https://github.com/inference-gateway/inference-gateway/issues/841)) ([091ebcf](https://github.com/inference-gateway/inference-gateway/commit/091ebcf4c3e1c0045b61b5784222e44f6732fda8))

## [0.63.2](https://github.com/inference-gateway/inference-gateway/compare/v0.63.1...v0.63.2) (2026-11-09)

### ♻️ Improvements

* bump go toolchain to 1.27.3 ([#838](https://github.com/inference-gateway/inference-gateway/issues/838)) ([7c8da27](https://github.com/inference-gateway/inference-gateway/commit/7c8da27823ca5f6b33a3ba82023aaaddeafac414))

### 🔧 Miscellaneous

* **deps:** bump sigstore/cosign-installer ([#836](https://github.com/inference-gateway/inference-gateway/issues/836)) ([7c5d36e](https://github.com/inference-gateway/inference-gateway/commit/7c5d36e4321ab74508549c544b4bcc5768b3c0eb))
* **deps:** bump the github-actions group with 2 updates ([#840](https://github.com/inference-gateway/inference-gateway/issues/840)) ([1421c30](https://github.com/inference-gateway/inference-gateway/commit/1421c30a201ccf1df9470bf176fae8c58d7cdd6f))
* **deps:** bump the gomod group with 2 updates ([#839](https://github.com/inference-gateway/inference-gateway/issues/839)) ([0a10b97](https://github.com/inference-gateway/inference-gateway/commit/0a10b97799aa35e3cabe7d2faaa6ac0da3f3515d))
* **deps:** bump the gomod group with 3 updates ([#837](https://github.com/inference-gateway/inference-gateway/issues/837)) ([0feac1f](https://github.com/inference-gateway/inference-gateway/commit/0feac1f45e4df08b303fedaf0ef65e923cae3971))

## [0.63.1](https://github.com/inference-gateway/inference-gateway/compare/v0.63.0...v0.63.1) (2026-11-05)

### 🐛 Bug Fixes

* **systemone:** reject duplicate question names and choice values ([#835](https://github.com/inference-gateway/inference-gateway/issues/835)) ([8bc6228](https://github.com/inference-gateway/inference-gateway/commit/8bc6228842e486bce1e5ba17efd2957995843845))

### 📚 Documentation

* list /v1/decisions in the architecture diagram ([#834](https://github.com/inference-gateway/inference-gateway/issues/834)) ([c7b40a4](https://github.com/inference-gateway/inference-gateway/commit/c7b40a4cf77dffe74cac103cf3b932e1c4f987e4))

## [0.63.0](https://github.com/inference-gateway/inference-gateway/compare/v0.62.0...v0.63.0) (2026-11-03)

### ✨ Features

* **api:** gate /v1/decisions on the decisions modality and DECISIONS_ENABLED (schemas v1.9.0) ([#831](https://github.com/inference-gateway/inference-gateway/issues/831)) ([f963c2e](https://github.com/inference-gateway/inference-gateway/commit/f963c2ead09c99c2f1f24f6b881cc10316091ac2))
* **api:** serve /v1/decisions from Ollama and llama.cpp decision models ([#832](https://github.com/inference-gateway/inference-gateway/issues/832)) ([8a6cc0e](https://github.com/inference-gateway/inference-gateway/commit/8a6cc0e71c69447eb4897a1c02e852cc515a2111))
* sync generated types with schemas v1.10.0 ([#833](https://github.com/inference-gateway/inference-gateway/issues/833)) ([06a4a8b](https://github.com/inference-gateway/inference-gateway/commit/06a4a8b9c3448f249eb682d0279819176c8b61b6))

## [0.62.0](https://github.com/inference-gateway/inference-gateway/compare/v0.61.1...v0.62.0) (2026-11-03)

### ✨ Features

* **api:** relay POST /v1/decisions to the OpenAI Decisions API ([#827](https://github.com/inference-gateway/inference-gateway/issues/827)) ([80ea529](https://github.com/inference-gateway/inference-gateway/commit/80ea529f8ceb6731d021c94b00cbaa3059d3099a)), closes [#816](https://github.com/inference-gateway/inference-gateway/issues/816)
* sync generated types with schemas v1.7.0 ([#828](https://github.com/inference-gateway/inference-gateway/issues/828)) ([a254cd5](https://github.com/inference-gateway/inference-gateway/commit/a254cd5b2d60ff5edeb294e82915caa906217b72))

### 🔧 Miscellaneous

* **modelsdev:** sync the models.dev metadata table ([#824](https://github.com/inference-gateway/inference-gateway/issues/824)) ([8fccbca](https://github.com/inference-gateway/inference-gateway/commit/8fccbca3de199f2383f8402c783b1a60cf9019ad))

## [0.61.1](https://github.com/inference-gateway/inference-gateway/compare/v0.61.0...v0.61.1) (2026-11-01)

### 🐛 Bug Fixes

* **providers:** reach the gateway's own /proxy route in process ([#823](https://github.com/inference-gateway/inference-gateway/issues/823)) ([dc4b0e9](https://github.com/inference-gateway/inference-gateway/commit/dc4b0e9fe73e22c47fd533678cd9f572b7d4f50f)), closes [#822](https://github.com/inference-gateway/inference-gateway/issues/822)

## [0.61.0](https://github.com/inference-gateway/inference-gateway/compare/v0.60.1...v0.61.0) (2026-11-01)

### ✨ Features

* mutual tls for the gateway server and its provider clients ([#818](https://github.com/inference-gateway/inference-gateway/issues/818)) ([87348b5](https://github.com/inference-gateway/inference-gateway/commit/87348b504ee7e3cfaa8ed9ae641f71b28bb904c8)), closes [#817](https://github.com/inference-gateway/inference-gateway/issues/817)
* sync generated types with schemas v1.6.0 ([#819](https://github.com/inference-gateway/inference-gateway/issues/819)) ([b82090f](https://github.com/inference-gateway/inference-gateway/commit/b82090ff30cd212caa807133ec4fec1d69de1e5d))

### 🐛 Bug Fixes

* **examples:** bump @hono/node-server to 2.1.5 in pizza-server ([#821](https://github.com/inference-gateway/inference-gateway/issues/821)) ([6d4b07e](https://github.com/inference-gateway/inference-gateway/commit/6d4b07e7d57c842c1898ea5b3bef7d7102e54580))

### 👷 CI

* **release:** label issues and PRs shipped in an rc with rc ([#813](https://github.com/inference-gateway/inference-gateway/issues/813)) ([ec8ad64](https://github.com/inference-gateway/inference-gateway/commit/ec8ad648709d916ad38371a6ee7fc8d88f04e0a6))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.296 -> 2.1.308 ([#812](https://github.com/inference-gateway/inference-gateway/issues/812)) ([6f87d25](https://github.com/inference-gateway/inference-gateway/commit/6f87d25419d414e235a04188cefbf8dec1b38783))
* **deps:** bump docker/login-action ([#815](https://github.com/inference-gateway/inference-gateway/issues/815)) ([ad7e562](https://github.com/inference-gateway/inference-gateway/commit/ad7e56249c3416d429a8a065c5c541862a0fdde7))
* **deps:** bump the gomod group with 3 updates ([#814](https://github.com/inference-gateway/inference-gateway/issues/814)) ([2365301](https://github.com/inference-gateway/inference-gateway/commit/23653012870a3e3363fae2ca6d470f8b82056273))

## [0.60.1](https://github.com/inference-gateway/inference-gateway/compare/v0.60.0...v0.60.1) (2026-10-26)

### 🐛 Bug Fixes

* **providers:** consolidate models.dev metadata and fix /v1/models listings ([#809](https://github.com/inference-gateway/inference-gateway/issues/809)) ([ae8ecec](https://github.com/inference-gateway/inference-gateway/commit/ae8ececde293406fd242f1e92cc209ff31142503))
* **providers:** decode Cohere's native models listing ([#807](https://github.com/inference-gateway/inference-gateway/issues/807)) ([1233c09](https://github.com/inference-gateway/inference-gateway/commit/1233c0961ee49309135a5fa3a92b4a2c1535e387))

### 📚 Documentation

* **examples:** use current provider flagships in rest endpoint examples ([#802](https://github.com/inference-gateway/inference-gateway/issues/802)) ([3be3a9e](https://github.com/inference-gateway/inference-gateway/commit/3be3a9e4d62883d1f382e6435326d0341000fd64))

### 🔧 Miscellaneous

* **deps:** bump body-parser ([#806](https://github.com/inference-gateway/inference-gateway/issues/806)) ([a47056b](https://github.com/inference-gateway/inference-gateway/commit/a47056b2a28c6142d3eb845bd1d00eefcace098d))
* **deps:** bump github.com/go-jose/go-jose/v4 ([#803](https://github.com/inference-gateway/inference-gateway/issues/803)) ([c93039e](https://github.com/inference-gateway/inference-gateway/commit/c93039e030f5359ac02ea232f57b99d08f6dce75))
* **deps:** bump github.com/open-policy-agent/opa ([#805](https://github.com/inference-gateway/inference-gateway/issues/805)) ([6b932c9](https://github.com/inference-gateway/inference-gateway/commit/6b932c9b7a5fa9194c16fe067585a24b172382b5))
* **modelsdev:** sync the models.dev metadata table ([#811](https://github.com/inference-gateway/inference-gateway/issues/811)) ([f2f1d52](https://github.com/inference-gateway/inference-gateway/commit/f2f1d52024f08bb59189b4311cdfc98a4c9ee62f))

## [0.60.0](https://github.com/inference-gateway/inference-gateway/compare/v0.59.1...v0.60.0) (2026-10-21)

### ✨ Features

* add webwright provider from schemas v1.5.0 ([#799](https://github.com/inference-gateway/inference-gateway/issues/799)) ([8b17d46](https://github.com/inference-gateway/inference-gateway/commit/8b17d468fc3f6bb92236e19f71bdbded9cd2e8a0))

### 📚 Documentation

* add z.ai to rest endpoint examples ([#801](https://github.com/inference-gateway/inference-gateway/issues/801)) ([8e76ece](https://github.com/inference-gateway/inference-gateway/commit/8e76ece4a8c46f5277168acf3a8c3fd8b497c7ec))

### 🔧 Miscellaneous

* **deps:** bump @modelcontextprotocol/express ([#797](https://github.com/inference-gateway/inference-gateway/issues/797)) ([969a8aa](https://github.com/inference-gateway/inference-gateway/commit/969a8aa266a000fdc321e1f272bbeb5014c16fea))
* **deps:** bump @modelcontextprotocol/server ([#798](https://github.com/inference-gateway/inference-gateway/issues/798)) ([839e254](https://github.com/inference-gateway/inference-gateway/commit/839e254fe2e5c41dd23b760eacf5224ae18ba284))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#800](https://github.com/inference-gateway/inference-gateway/issues/800)) ([b7bbd64](https://github.com/inference-gateway/inference-gateway/commit/b7bbd64a5484e80ce314122c6beb6a549676ecc9))

## [0.59.1](https://github.com/inference-gateway/inference-gateway/compare/v0.59.0...v0.59.1) (2026-10-20)

### ♻️ Improvements

* remove WebWright from the list of providers (sync schema v1.4.1) ([#795](https://github.com/inference-gateway/inference-gateway/issues/795)) ([2a7fae9](https://github.com/inference-gateway/inference-gateway/commit/2a7fae9111cdd17f0af75af46cbd24704d70970b))

### 🐛 Bug Fixes

* **codegen:** remove stale transformer files for dropped providers ([#796](https://github.com/inference-gateway/inference-gateway/issues/796)) ([f37b002](https://github.com/inference-gateway/inference-gateway/commit/f37b002bded888a66c389896fe68aacee30a9f22))

## [0.59.0](https://github.com/inference-gateway/inference-gateway/compare/v0.58.7...v0.59.0) (2026-10-20)

### ✨ Features

* **models:** hide deprecated models unless include=deprecated ([#794](https://github.com/inference-gateway/inference-gateway/issues/794)) ([e0c69c4](https://github.com/inference-gateway/inference-gateway/commit/e0c69c42f83ee34b0de683615c18f9f7a632a558)), closes [#793](https://github.com/inference-gateway/inference-gateway/issues/793), references [#557](https://github.com/inference-gateway/inference-gateway/issues/557)
* sync generated types with schemas v1.3.0 ([#789](https://github.com/inference-gateway/inference-gateway/issues/789)) ([71f0ecb](https://github.com/inference-gateway/inference-gateway/commit/71f0ecbf91c9a304a280959a7f3ca2e1a647ae46))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.289 -> 2.1.296 ([#790](https://github.com/inference-gateway/inference-gateway/issues/790)) ([4b36837](https://github.com/inference-gateway/inference-gateway/commit/4b368371b7142170e9aff74892ae19b4e6b8caec))
* **deps:** bump infer CLI v0.226.0 -> v0.231.1 ([#791](https://github.com/inference-gateway/inference-gateway/issues/791)) ([5a9b780](https://github.com/inference-gateway/inference-gateway/commit/5a9b780136ab704598ec3b25bc4b79aa55c5168a))

## [0.58.7](https://github.com/inference-gateway/inference-gateway/compare/v0.58.6...v0.58.7) (2026-10-19)

### 👷 CI

* drop per-repo stale.yml, now swept by the org orchestrator ([#785](https://github.com/inference-gateway/inference-gateway/issues/785)) ([fb5ef2b](https://github.com/inference-gateway/inference-gateway/commit/fb5ef2b9be4d2f5a3d2f61696fde8b5c8ee4839a))

### 🔧 Miscellaneous

* **deps:** bump the github-actions group with 2 updates ([#787](https://github.com/inference-gateway/inference-gateway/issues/787)) ([9601e7e](https://github.com/inference-gateway/inference-gateway/commit/9601e7e0cf0883cc7951321f95f060b3a26da0c3))
* **deps:** bump the gomod group with 3 updates ([#786](https://github.com/inference-gateway/inference-gateway/issues/786)) ([2e9154f](https://github.com/inference-gateway/inference-gateway/commit/2e9154fcc4664ced5ed065d139011bb8488c0ca5))
* **pricing,context-window,modalities:** sync community pricing, context-window, and modalities tables from models.dev ([#788](https://github.com/inference-gateway/inference-gateway/issues/788)) ([125b488](https://github.com/inference-gateway/inference-gateway/commit/125b488512ac2599358c87f6078c2fdf1c407782))

## [0.58.6](https://github.com/inference-gateway/inference-gateway/compare/v0.58.5...v0.58.6) (2026-10-12)

### 🔧 Miscellaneous

* **deps:** bump the github-actions group with 3 updates ([#782](https://github.com/inference-gateway/inference-gateway/issues/782)) ([30eeabf](https://github.com/inference-gateway/inference-gateway/commit/30eeabf0fe3cdc7d416a280c6381bf91a9c12ee8))
* **deps:** bump the gomod group with 9 updates ([#781](https://github.com/inference-gateway/inference-gateway/issues/781)) ([e87087c](https://github.com/inference-gateway/inference-gateway/commit/e87087cd0c20a03a1488bad2c6c0d20e6371418a))
* **pricing,context-window,modalities:** sync community pricing, context-window, and modalities tables from models.dev ([#784](https://github.com/inference-gateway/inference-gateway/issues/784)) ([98f4037](https://github.com/inference-gateway/inference-gateway/commit/98f4037791b23a925b281c383303708fbabb06d5))
* sync generated types with schemas v1.2.2 ([#783](https://github.com/inference-gateway/inference-gateway/issues/783)) ([14ec752](https://github.com/inference-gateway/inference-gateway/commit/14ec752257327087bb546e5ea3fb7646c6f07efa))

## [0.58.5](https://github.com/inference-gateway/inference-gateway/compare/v0.58.4...v0.58.5) (2026-10-09)

### 📚 Documentation

* align rest endpoints guide with handlers ([#777](https://github.com/inference-gateway/inference-gateway/issues/777)) ([875e51b](https://github.com/inference-gateway/inference-gateway/commit/875e51ba7043681c87809fe8eaa0bdb582ce50b7))
* **config:** drop unused CLIENT_TIMEOUT, fix two descriptions ([#779](https://github.com/inference-gateway/inference-gateway/issues/779)) ([33b9eea](https://github.com/inference-gateway/inference-gateway/commit/33b9eead2bae61347c4ef3764df6a177733699c7))
* correct binary size and metrics label claims ([#778](https://github.com/inference-gateway/inference-gateway/issues/778)) ([026b793](https://github.com/inference-gateway/inference-gateway/commit/026b793611afe03855025e17fe9122a482ec23a5))
* **readme:** use the org profile quick-start terminal as the hero image ([#780](https://github.com/inference-gateway/inference-gateway/issues/780)) ([7cc1736](https://github.com/inference-gateway/inference-gateway/commit/7cc1736baa267002a993ed6417aadd01d41e085f))

## [0.58.4](https://github.com/inference-gateway/inference-gateway/compare/v0.58.3...v0.58.4) (2026-10-08)

### ♻️ Improvements

* **api:** replace gin server with net/http ServeMux ([#773](https://github.com/inference-gateway/inference-gateway/issues/773)) ([28cbc2d](https://github.com/inference-gateway/inference-gateway/commit/28cbc2db9a8f981d1727f7075d92123d54945a04))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.285 -> 2.1.289 ([#770](https://github.com/inference-gateway/inference-gateway/issues/770)) ([b55d9e4](https://github.com/inference-gateway/inference-gateway/commit/b55d9e4ab4cf9e2a3d04aae0685341daaaaa9a95))
* **deps:** bump infer CLI v0.221.1 -> v0.226.0 ([#771](https://github.com/inference-gateway/inference-gateway/issues/771)) ([3df008f](https://github.com/inference-gateway/inference-gateway/commit/3df008f5642f500965a3bdcf2aafc024ca0b325b))

## [0.58.3](https://github.com/inference-gateway/inference-gateway/compare/v0.58.2...v0.58.3) (2026-10-06)

### 🐛 Bug Fixes

* **a2a:** propagate trace context to agents ([#769](https://github.com/inference-gateway/inference-gateway/issues/769)) ([e4b4a01](https://github.com/inference-gateway/inference-gateway/commit/e4b4a0102753eb2bd092dc424c3e86b76be189c0))

## [0.58.2](https://github.com/inference-gateway/inference-gateway/compare/v0.58.1...v0.58.2) (2026-10-05)

### 📚 Documentation

* **readme:** add the /a2a lane to the architecture diagram ([#766](https://github.com/inference-gateway/inference-gateway/issues/766)) ([00d56c5](https://github.com/inference-gateway/inference-gateway/commit/00d56c5f6ed221918b963be6481f02682f962b34))

### 🔧 Miscellaneous

* **deps:** bump go.opentelemetry.io/proto/otlp ([#765](https://github.com/inference-gateway/inference-gateway/issues/765)) ([414a1d4](https://github.com/inference-gateway/inference-gateway/commit/414a1d46ecdc6419ed30fe9c667b258062612f80))
* **pricing,context-window,modalities:** sync community pricing, context-window, and modalities tables from models.dev ([#767](https://github.com/inference-gateway/inference-gateway/issues/767)) ([ffaf8ae](https://github.com/inference-gateway/inference-gateway/commit/ffaf8ae0a6ec8b0cc7ebfb05fa84b32e98ef450b))

## [0.58.1](https://github.com/inference-gateway/inference-gateway/compare/v0.58.0...v0.58.1) (2026-10-04)

### ♻️ Improvements

* bump go toolchain to 1.26.8 ([#764](https://github.com/inference-gateway/inference-gateway/issues/764)) ([7692ea3](https://github.com/inference-gateway/inference-gateway/commit/7692ea346cf2ddda9112615b8ed11e9bf0e91a65))

### 📚 Documentation

* **agents:** add code readability guidelines ([#761](https://github.com/inference-gateway/inference-gateway/issues/761)) ([0cd6c16](https://github.com/inference-gateway/inference-gateway/commit/0cd6c164d3f2e78778b291b53d908e10f4ac5c7b))
* correct auto-download and MCP timeout descriptions ([#760](https://github.com/inference-gateway/inference-gateway/issues/760)) ([fb130be](https://github.com/inference-gateway/inference-gateway/commit/fb130be527d6778bbd9b058d63824d2f00ef2204))
* fix cli go install path to cmd/infer ([#759](https://github.com/inference-gateway/inference-gateway/issues/759)) ([9f52c67](https://github.com/inference-gateway/inference-gateway/commit/9f52c67137beaad509313725442fd5bd6e104816))

### 🔧 Miscellaneous

* sync generated types with schemas v1.2.0 ([#762](https://github.com/inference-gateway/inference-gateway/issues/762)) ([5cac846](https://github.com/inference-gateway/inference-gateway/commit/5cac846013dd8541e91c6b20b64531ca9123c77d))

## [0.58.0](https://github.com/inference-gateway/inference-gateway/compare/v0.57.2...v0.58.0) (2026-10-04)

### ✨ Features

* **a2a:** make the gateway talk A2A ([#756](https://github.com/inference-gateway/inference-gateway/issues/756)) ([8f43406](https://github.com/inference-gateway/inference-gateway/commit/8f434067ac2eb0e52e6c76fca4f8c9d330228fcc))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.283 -> 2.1.285 ([#753](https://github.com/inference-gateway/inference-gateway/issues/753)) ([63a19ac](https://github.com/inference-gateway/inference-gateway/commit/63a19ac947bffeaf945b75819b11d57fea601a08))
* **deps:** bump github.com/open-policy-agent/opa ([#754](https://github.com/inference-gateway/inference-gateway/issues/754)) ([46d82dc](https://github.com/inference-gateway/inference-gateway/commit/46d82dc893a4d76b9a8f87a13a5a626b1bd1e672))

## [0.57.2](https://github.com/inference-gateway/inference-gateway/compare/v0.57.1...v0.57.2) (2026-10-01)

### 🐛 Bug Fixes

* forward the provider's Retry-After header on error responses ([#752](https://github.com/inference-gateway/inference-gateway/issues/752)) ([892bc83](https://github.com/inference-gateway/inference-gateway/commit/892bc83250facefd8842586243c64d06e9212047))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.218.0 -> v0.221.1 ([#751](https://github.com/inference-gateway/inference-gateway/issues/751)) ([d339337](https://github.com/inference-gateway/inference-gateway/commit/d33933744b4873d05144a14f6ff6c08e95d99524))

## [0.57.1](https://github.com/inference-gateway/inference-gateway/compare/v0.57.0...v0.57.1) (2026-10-01)

### ♻️ Improvements

* change zai default API endpoint sync generated types with schemas v0.34.4 ([#750](https://github.com/inference-gateway/inference-gateway/issues/750)) ([1feb06c](https://github.com/inference-gateway/inference-gateway/commit/1feb06c9a2cfadf1b978c6e68ad3595cfd5f206c))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.280 -> 2.1.283 ([#748](https://github.com/inference-gateway/inference-gateway/issues/748)) ([7b279de](https://github.com/inference-gateway/inference-gateway/commit/7b279de0f5e94328ba2c49ef87eb687eec0abf4e))
* **deps:** bump infer CLI v0.208.0 -> v0.218.0 ([#749](https://github.com/inference-gateway/inference-gateway/issues/749)) ([f2c0cbb](https://github.com/inference-gateway/inference-gateway/commit/f2c0cbb7831046ad022d8e497de218428f651832))

## [0.57.0](https://github.com/inference-gateway/inference-gateway/compare/v0.56.1...v0.57.0) (2026-09-28)

### ✨ Features

* **examples:** opt-in real provider for mcp-client-tools ([#731](https://github.com/inference-gateway/inference-gateway/issues/731)) ([4b0ed0c](https://github.com/inference-gateway/inference-gateway/commit/4b0ed0c71da41641facaf24937ec483bb0cb10b3))

### 🐛 Bug Fixes

* emit SERVER_HOST=0.0.0.0 in generated .env.example ([#739](https://github.com/inference-gateway/inference-gateway/issues/739)) ([9f5468c](https://github.com/inference-gateway/inference-gateway/commit/9f5468cc5e7665a9d0001fca6c94811101f70e7a))
* **tts:** upgrade a stale llama-tts binary on warmup ([#746](https://github.com/inference-gateway/inference-gateway/issues/746)) ([a682b61](https://github.com/inference-gateway/inference-gateway/commit/a682b61a4da4aca5969452df6505999fcbca7936))

### 📚 Documentation

* **agents:** add code readability guidelines ([#743](https://github.com/inference-gateway/inference-gateway/issues/743)) ([2ebb20d](https://github.com/inference-gateway/inference-gateway/commit/2ebb20dbde8aa3c49697d1ca19cecc5b0528876a))
* **agents:** add code readability guidelines ([#744](https://github.com/inference-gateway/inference-gateway/issues/744)) ([97fe89f](https://github.com/inference-gateway/inference-gateway/commit/97fe89fbe7c5abf5b9d77b092c1f9db4ed1c6538))
* document guardrails metric, team label, push prereqs ([#742](https://github.com/inference-gateway/inference-gateway/issues/742)) ([56d0dc5](https://github.com/inference-gateway/inference-gateway/commit/56d0dc580c0e2c5fa94491aa9f8cbc3e51941458))
* fix mcp endpoint gating and tool mode in readme ([#741](https://github.com/inference-gateway/inference-gateway/issues/741)) ([2fc3aac](https://github.com/inference-gateway/inference-gateway/commit/2fc3aac69492688d1d7a6ba41afa4c9c9be22d8d))
* fix stale readme curl, ports, provider list ([#740](https://github.com/inference-gateway/inference-gateway/issues/740)) ([87d9db7](https://github.com/inference-gateway/inference-gateway/commit/87d9db77abd98b5812a734acfed4051624c3e02d))
* fix table column alignment in README ([#732](https://github.com/inference-gateway/inference-gateway/issues/732)) ([01045a8](https://github.com/inference-gateway/inference-gateway/commit/01045a861e1bba3228c72d235348c4c2d11df9a4))
* update binary size in README ([9d3d4d6](https://github.com/inference-gateway/inference-gateway/commit/9d3d4d6e7433de5fbfd080b646e24bf9e682aa98))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.278 -> 2.1.280 ([#733](https://github.com/inference-gateway/inference-gateway/issues/733)) ([54c25b1](https://github.com/inference-gateway/inference-gateway/commit/54c25b17d2236bd52450c3c9a8bb2fd1b7afc2ad))
* **deps:** bump infer CLI v0.205.3 -> v0.208.0 ([#734](https://github.com/inference-gateway/inference-gateway/issues/734)) ([b0fd4d9](https://github.com/inference-gateway/inference-gateway/commit/b0fd4d989dc3636b8ec4cc426e5fb48e7d1342af))
* **pricing,context-window,modalities:** update commit message format for syncing community tables ([c2ad8ea](https://github.com/inference-gateway/inference-gateway/commit/c2ad8ead9a3063bd8723daaed92710ff0d3a7499))
* **pricing:** sync community pricing, context-window, and modalities tables from models.dev ([#747](https://github.com/inference-gateway/inference-gateway/issues/747)) ([9d39920](https://github.com/inference-gateway/inference-gateway/commit/9d3992013bde797f0d1d3631c56ef103c4d5295f))

## [0.56.1](https://github.com/inference-gateway/inference-gateway/compare/v0.56.0...v0.56.1) (2026-09-25)

### ♻️ Improvements

* sync schemas v0.34.2 and drop /v1/mcp/tools ([#730](https://github.com/inference-gateway/inference-gateway/issues/730)) ([1886451](https://github.com/inference-gateway/inference-gateway/commit/1886451af988f6483f394279d64c34bb3153e617))

## [0.56.0](https://github.com/inference-gateway/inference-gateway/compare/v0.55.4...v0.56.0) (2026-09-25)

### ✨ Features

* **mcp:** apply tool guardrails and telemetry to POST /mcp tool calls ([#715](https://github.com/inference-gateway/inference-gateway/issues/715)) ([2d1e2c9](https://github.com/inference-gateway/inference-gateway/commit/2d1e2c9fee3a801e620db653f4dc9b43e675da26))
* **mcp:** expose the gateway as an mcp server on POST /mcp ([#709](https://github.com/inference-gateway/inference-gateway/issues/709)) ([5cdd536](https://github.com/inference-gateway/inference-gateway/commit/5cdd5365d84e09d5b86657f361f8b83de2bb9306)), references [inference-gateway/schemas#234](https://github.com/inference-gateway/schemas/issues/234) [inference-gateway/operator#235](https://github.com/inference-gateway/operator/issues/235)
* **mcp:** serve rfc 9728 metadata for /mcp ([#722](https://github.com/inference-gateway/inference-gateway/issues/722)) ([b28f391](https://github.com/inference-gateway/inference-gateway/commit/b28f391a0821f2af96fc5f5c0a093e6303bd3725))
* sync generated types with schemas v0.32.0 ([#706](https://github.com/inference-gateway/inference-gateway/issues/706)) ([d6a4561](https://github.com/inference-gateway/inference-gateway/commit/d6a45618914d5f99774861880e4dc95e95bfe239))
* sync generated types with schemas v0.33.1 ([#713](https://github.com/inference-gateway/inference-gateway/issues/713)) ([8ae4370](https://github.com/inference-gateway/inference-gateway/commit/8ae43708ddabec64dcbda7302a109891db2436ea))
* sync generated types with schemas v0.34.0 ([#723](https://github.com/inference-gateway/inference-gateway/issues/723)) ([56fd19a](https://github.com/inference-gateway/inference-gateway/commit/56fd19ac520df5624b4f6bbaf49fd0ffed5a6fac))

### ♻️ Improvements

* **mcp:** namespace tools as mcp_<alias>_<tool> ([#708](https://github.com/inference-gateway/inference-gateway/issues/708)) ([df27319](https://github.com/inference-gateway/inference-gateway/commit/df27319e3421a181ce91d2a87c03f77eab55ddd0))
* move otel and logger under internal/platform ([#718](https://github.com/inference-gateway/inference-gateway/issues/718)) ([6f6f657](https://github.com/inference-gateway/inference-gateway/commit/6f6f65745b43571d89b460c0a66b3a3f1477a665))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#721](https://github.com/inference-gateway/inference-gateway/issues/721)) ([51a32b1](https://github.com/inference-gateway/inference-gateway/commit/51a32b12017adf5db77e4e324e266b18e78dc728))

### 📚 Documentation

* correct codegen drift check and document model pools in agents.md ([#707](https://github.com/inference-gateway/inference-gateway/issues/707)) ([fec621c](https://github.com/inference-gateway/inference-gateway/commit/fec621c625afb72dd9f3b34a5f14f2f5ab7fc4c4))
* **readme:** add guardrails and the mcp server to key features ([#725](https://github.com/inference-gateway/inference-gateway/issues/725)) ([eb2d7a9](https://github.com/inference-gateway/inference-gateway/commit/eb2d7a9e81e06614e182d18e7bc9fef8917122c5))
* **readme:** update architecture diagram with guardrails, telemetry and /mcp ([#724](https://github.com/inference-gateway/inference-gateway/issues/724)) ([fbe0e0a](https://github.com/inference-gateway/inference-gateway/commit/fbe0e0afda7bcf24416ac597bc16a077d16fe4e4)), closes [#720](https://github.com/inference-gateway/inference-gateway/issues/720)

### 🔧 Miscellaneous

* **examples:** bump k8s examples to operator v0.25.0 ([#716](https://github.com/inference-gateway/inference-gateway/issues/716)) ([fd16527](https://github.com/inference-gateway/inference-gateway/commit/fd16527bbbbd604d81021c5a2f5c60b8c92311f4)), closes [#719](https://github.com/inference-gateway/inference-gateway/issues/719)
* **taskfile:** sync the mcp schema in oas-sync ([#711](https://github.com/inference-gateway/inference-gateway/issues/711)) ([0ec10f9](https://github.com/inference-gateway/inference-gateway/commit/0ec10f95c0c6ea7704edbacaccdfa7474df36875))

## [0.55.4](https://github.com/inference-gateway/inference-gateway/compare/v0.55.3...v0.55.4) (2026-09-24)

### 🐛 Bug Fixes

* **mcp:** merge client-declared tools and return their calls to the client ([#704](https://github.com/inference-gateway/inference-gateway/issues/704)) ([3f8fbf4](https://github.com/inference-gateway/inference-gateway/commit/3f8fbf4cb36bdc420e29146c1bb4a1dffdb268e5))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#699](https://github.com/inference-gateway/inference-gateway/issues/699)) ([2857f0b](https://github.com/inference-gateway/inference-gateway/commit/2857f0ba4e11ea88f62c707d39d28136d8f0ad17))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.192.0 -> v0.205.3 ([#697](https://github.com/inference-gateway/inference-gateway/issues/697)) ([19fd968](https://github.com/inference-gateway/inference-gateway/commit/19fd968339195c2b4d4703956f80dde012e5c442))

## [0.55.3](https://github.com/inference-gateway/inference-gateway/compare/v0.55.2...v0.55.3) (2026-09-23)

### 🐛 Bug Fixes

* **mcp:** keep agent tool-call chunks off the client stream ([#696](https://github.com/inference-gateway/inference-gateway/issues/696)) ([6cc79c2](https://github.com/inference-gateway/inference-gateway/commit/6cc79c2852a2398e0b5b417847bfb84e4a31c426)), references [#695](https://github.com/inference-gateway/inference-gateway/issues/695)

## [0.55.2](https://github.com/inference-gateway/inference-gateway/compare/v0.55.1...v0.55.2) (2026-09-23)

### ♻️ Improvements

* remove the /v1/images/variations endpoint ([#694](https://github.com/inference-gateway/inference-gateway/issues/694)) ([1b95ddf](https://github.com/inference-gateway/inference-gateway/commit/1b95ddf5b37a5223671399bb6a9d8a8106a73f3c))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.266 -> 2.1.278 ([#693](https://github.com/inference-gateway/inference-gateway/issues/693)) ([5178c13](https://github.com/inference-gateway/inference-gateway/commit/5178c138b362c5b50866f791a6b20f9d8e07d014))

## [0.55.1](https://github.com/inference-gateway/inference-gateway/compare/v0.55.0...v0.55.1) (2026-09-23)

### 🐛 Bug Fixes

* **images:** label octet-stream multipart file parts from their content ([#690](https://github.com/inference-gateway/inference-gateway/issues/690)) ([5e711ba](https://github.com/inference-gateway/inference-gateway/commit/5e711ba50147df0e00931d9ffcfe053db7083dc1))

## [0.55.0](https://github.com/inference-gateway/inference-gateway/compare/v0.54.1...v0.55.0) (2026-09-22)

### ✨ Features

* sync generated types with schemas v0.31.0 ([#688](https://github.com/inference-gateway/inference-gateway/issues/688)) ([02db1cc](https://github.com/inference-gateway/inference-gateway/commit/02db1cce06d73737fa202ca3253850c189da9404))
* **videos:** map reference_images to elevenlabs images ([#689](https://github.com/inference-gateway/inference-gateway/issues/689)) ([ed7918c](https://github.com/inference-gateway/inference-gateway/commit/ed7918c5bda5255ffa5faae0f1388d28ee927ae5))

### ♻️ Improvements

* **music,sfx:** remove wav file format from the options (schemas v0.30.3) ([a2a897a](https://github.com/inference-gateway/inference-gateway/commit/a2a897a69eb839c9828f84a06ba421b2873bcb98))

## [0.54.1](https://github.com/inference-gateway/inference-gateway/compare/v0.54.0...v0.54.1) (2026-09-22)

### 🐛 Bug Fixes

* **communitygen:** keep subscription=true for priced ollama cloud models ([#683](https://github.com/inference-gateway/inference-gateway/issues/683)) ([8db2009](https://github.com/inference-gateway/inference-gateway/commit/8db20099cbbe815b471e8ca29c7c1cc9a7ada9c9)), references [#670](https://github.com/inference-gateway/inference-gateway/issues/670) [inference-gateway/cli#1260](https://github.com/inference-gateway/cli/issues/1260)

## [0.54.0](https://github.com/inference-gateway/inference-gateway/compare/v0.53.0...v0.54.0) (2026-09-22)

### ✨ Features

* add elevenlabs provider with speech, sfx and videos endpoints ([#677](https://github.com/inference-gateway/inference-gateway/issues/677)) ([f9a8809](https://github.com/inference-gateway/inference-gateway/commit/f9a8809c973a7784d79cfc21f78633052cb015c5))
* add POST /v1/audio/music and sync types with schemas v0.30.2 ([#681](https://github.com/inference-gateway/inference-gateway/issues/681)) ([2ce4d85](https://github.com/inference-gateway/inference-gateway/commit/2ce4d85d446367f520fd9818298af434f53abbbc))

### 🐛 Bug Fixes

* protect hand-customized elevenlabs transformer from task generate ([#682](https://github.com/inference-gateway/inference-gateway/issues/682)) ([f6d18a5](https://github.com/inference-gateway/inference-gateway/commit/f6d18a5d974fd814aa16f73d575560334d9bbf6b)), references [#681](https://github.com/inference-gateway/inference-gateway/issues/681)

### 📚 Documentation

* document vendored specs, community table syncs and .openapi-ignore in agents.md ([#668](https://github.com/inference-gateway/inference-gateway/issues/668)) ([9da1663](https://github.com/inference-gateway/inference-gateway/commit/9da166320a85eb3149b5c2df782dd8365476c144))

### 🔧 Miscellaneous

* **deps:** bump docker/setup-buildx-action in the github-actions group ([#669](https://github.com/inference-gateway/inference-gateway/issues/669)) ([ec5f5b3](https://github.com/inference-gateway/inference-gateway/commit/ec5f5b34ea89e29387c09e533b732ebd619c5e63))
* **lint:** enforce Go import grouping and ordering with gci ([#667](https://github.com/inference-gateway/inference-gateway/issues/667)) ([f2b528e](https://github.com/inference-gateway/inference-gateway/commit/f2b528ea70f7a4901602abd5b08074f035d40f38))
* sync community pricing, context-window, and modalities tables from models.dev ([#670](https://github.com/inference-gateway/inference-gateway/issues/670)) ([838662f](https://github.com/inference-gateway/inference-gateway/commit/838662f7889a286bff194001f486423e1be419e6))

## [0.53.0](https://github.com/inference-gateway/inference-gateway/compare/v0.52.0...v0.53.0) (2026-09-16)

### ✨ Features

* sync generated types with schemas v0.28.0 ([#660](https://github.com/inference-gateway/inference-gateway/issues/660)) ([9ca95b7](https://github.com/inference-gateway/inference-gateway/commit/9ca95b75ab0e0b85c9f441b6fcf5a749d8e80a79))

### 🐛 Bug Fixes

* **telemetry:** include the target host in outbound client span names ([#665](https://github.com/inference-gateway/inference-gateway/issues/665)) ([5c4eb4b](https://github.com/inference-gateway/inference-gateway/commit/5c4eb4be789865bc3154f895969bfecebe136b79)), references [inference-gateway/infer-action#321](https://github.com/inference-gateway/infer-action/issues/321)

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.260 -> 2.1.266 ([#663](https://github.com/inference-gateway/inference-gateway/issues/663)) ([6b61b8d](https://github.com/inference-gateway/inference-gateway/commit/6b61b8dc7a32e47bf685e713d1115dc40cee10a2))
* **deps:** bump infer CLI v0.189.2 -> v0.192.0 ([#664](https://github.com/inference-gateway/inference-gateway/issues/664)) ([c81ee08](https://github.com/inference-gateway/inference-gateway/commit/c81ee0889cc9e0c66e599b1e1f8b707fde73c4bb))
* **deps:** bump the gomod group with 3 updates ([#661](https://github.com/inference-gateway/inference-gateway/issues/661)) ([d024c4c](https://github.com/inference-gateway/inference-gateway/commit/d024c4cfc3a8f358c49dd8d4d96d8a2387481d76))
* sync community pricing, context-window, and modalities tables from models.dev ([#662](https://github.com/inference-gateway/inference-gateway/issues/662)) ([46f7fe0](https://github.com/inference-gateway/inference-gateway/commit/46f7fe0a3e86e7088a15693c00f71b7bd26f6b80))

## [0.52.0](https://github.com/inference-gateway/inference-gateway/compare/v0.51.3...v0.52.0) (2026-09-11)

### ✨ Features

* **auth:** configurable audience, RFC 6750 challenges, and Entra, Google and Cognito support ([#646](https://github.com/inference-gateway/inference-gateway/issues/646)) ([828bd83](https://github.com/inference-gateway/inference-gateway/commit/828bd8357a30953a8564775590a8c6a25af6a180)), closes [#640](https://github.com/inference-gateway/inference-gateway/issues/640), references [#645](https://github.com/inference-gateway/inference-gateway/issues/645)

### ♻️ Improvements

* **auth:** drop unused AUTH_OIDC_CLIENT_SECRET setting ([#645](https://github.com/inference-gateway/inference-gateway/issues/645)) ([e6fa8bf](https://github.com/inference-gateway/inference-gateway/commit/e6fa8bf81dec3dcb21d4cea96dbe5b83eeed87a2)), closes [#640](https://github.com/inference-gateway/inference-gateway/issues/640)

### 🐛 Bug Fixes

* **guardrails:** pass decoded input to OPA so policies see input fields ([#647](https://github.com/inference-gateway/inference-gateway/issues/647)) ([21fd8c5](https://github.com/inference-gateway/inference-gateway/commit/21fd8c5185f854ab028c2388589cbb51234a48f9)), closes [#640](https://github.com/inference-gateway/inference-gateway/issues/640), references [#645](https://github.com/inference-gateway/inference-gateway/issues/645)

### 📚 Documentation

* correct mcp bypass header loop-prevention claims ([#658](https://github.com/inference-gateway/inference-gateway/issues/658)) ([d5afd3e](https://github.com/inference-gateway/inference-gateway/commit/d5afd3eec24f8c707407180fd6625499b4286d1c))
* correct vision default-allow behavior in docs ([#656](https://github.com/inference-gateway/inference-gateway/issues/656)) ([6949f0d](https://github.com/inference-gateway/inference-gateway/commit/6949f0de4354cab9f0a7fbfeea53b35301bd05e9))
* **examples:** use spec.auth.oidc.audiences in kubernetes auth examples ([#652](https://github.com/inference-gateway/inference-gateway/issues/652)) ([46571be](https://github.com/inference-gateway/inference-gateway/commit/46571be750ddedb70403afd0efd372f88326b662)), references [inference-gateway/operator#217](https://github.com/inference-gateway/operator/issues/217)
* sync agents.md routes and middleware chain ([#659](https://github.com/inference-gateway/inference-gateway/issues/659)) ([00882c0](https://github.com/inference-gateway/inference-gateway/commit/00882c048c42303ae9549a8f12680b64ab6baa05))

### 🔧 Miscellaneous

* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([#650](https://github.com/inference-gateway/inference-gateway/issues/650)) ([482414d](https://github.com/inference-gateway/inference-gateway/commit/482414da67e3a2e4d6ac56075e280270aa01fd75))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#651](https://github.com/inference-gateway/inference-gateway/issues/651)) ([60e5e1a](https://github.com/inference-gateway/inference-gateway/commit/60e5e1a45be2b7164883b71158f5517a89a8f33f))
* sync community pricing, context-window, and modalities tables from models.dev ([#649](https://github.com/inference-gateway/inference-gateway/issues/649)) ([3bd8f5d](https://github.com/inference-gateway/inference-gateway/commit/3bd8f5d6f783d87aeb4e031d650ef699d095ae26))

## [0.51.3](https://github.com/inference-gateway/inference-gateway/compare/v0.51.2...v0.51.3) (2026-09-06)

### ♻️ Improvements

* **api:** extract shared upstream round-trip into forwardUpstream ([#631](https://github.com/inference-gateway/inference-gateway/issues/631)) ([90b1de1](https://github.com/inference-gateway/inference-gateway/commit/90b1de10518e2cbaf37238ae26a5326af2961f6a))
* centralize provider resolution in routing ([#633](https://github.com/inference-gateway/inference-gateway/issues/633)) ([51003b2](https://github.com/inference-gateway/inference-gateway/commit/51003b21905454fe932fe4d3e697e6654753d073))
* drop single-implementation api.Router interface ([#643](https://github.com/inference-gateway/inference-gateway/issues/643)) ([4e6f615](https://github.com/inference-gateway/inference-gateway/commit/4e6f615d736e63e09c8d41f9e4183d096b71b90d))
* drop single-implementation mcp.Agent interface ([#644](https://github.com/inference-gateway/inference-gateway/issues/644)) ([1cec600](https://github.com/inference-gateway/inference-gateway/commit/1cec600529196136976777fa6d582e60fd9e9ffe))
* drop single-implementation middleware interfaces ([#641](https://github.com/inference-gateway/inference-gateway/issues/641)) ([064c5e0](https://github.com/inference-gateway/inference-gateway/commit/064c5e0e6422d9b38f3b8e1e9e96af1b732461d2))
* drop uncalled Client and MCPClientInterface methods ([#642](https://github.com/inference-gateway/inference-gateway/issues/642)) ([b0c327e](https://github.com/inference-gateway/inference-gateway/commit/b0c327e74fb12a395f20c479ddd8afce8b62e4f2))
* pass provider and model per agent call ([#634](https://github.com/inference-gateway/inference-gateway/issues/634)) ([e91798e](https://github.com/inference-gateway/inference-gateway/commit/e91798e5de6fdec539ffa9915ad4229dc4723065))
* share provider request constructor ([#632](https://github.com/inference-gateway/inference-gateway/issues/632)) ([1c8a98c](https://github.com/inference-gateway/inference-gateway/commit/1c8a98c69efeaa49498672922e3a24401ec3aeb0))
* share SSE framing constants and error frame ([#635](https://github.com/inference-gateway/inference-gateway/issues/635)) ([9b5d714](https://github.com/inference-gateway/inference-gateway/commit/9b5d714d738e1e4f5aa3def7c9f362fd42005c35))

## [0.51.2](https://github.com/inference-gateway/inference-gateway/compare/v0.51.1...v0.51.2) (2026-09-06)

### ♻️ Improvements

* **api:** centralize route, content-type and MCP tool-prefix constants ([#622](https://github.com/inference-gateway/inference-gateway/issues/622)) ([742e161](https://github.com/inference-gateway/inference-gateway/commit/742e16103688ed7c4b2b293234b501a245a350d4))
* **api:** share pass-through tail and fix doc comments ([#621](https://github.com/inference-gateway/inference-gateway/issues/621)) ([7c60006](https://github.com/inference-gateway/inference-gateway/commit/7c60006318fcde9340521b9555ac3348cc81fd7a))
* **middlewares:** return usage struct, dedupe capture writer ([#624](https://github.com/inference-gateway/inference-gateway/issues/624)) ([73772d9](https://github.com/inference-gateway/inference-gateway/commit/73772d95ea841a8a82ce500a861dd7876da49ff1)), closes [#619](https://github.com/inference-gateway/inference-gateway/issues/619)

### 🐛 Bug Fixes

* **ci:** create local tag before goreleaser build ([#625](https://github.com/inference-gateway/inference-gateway/issues/625)) ([02c4586](https://github.com/inference-gateway/inference-gateway/commit/02c4586e352ee257c75eedd18d0f1c388ea18939)), references [goreleaser/goreleaser#6850](https://github.com/goreleaser/goreleaser/issues/6850)

### 🔧 Miscellaneous

* **ci:** bump pinned tool versions to current releases ([#623](https://github.com/inference-gateway/inference-gateway/issues/623)) ([9f4816b](https://github.com/inference-gateway/inference-gateway/commit/9f4816b8055e1acf750aa3093f1abcff61319bc4))
* **deps:** bump claude-code 2.1.245 -> 2.1.260 ([#620](https://github.com/inference-gateway/inference-gateway/issues/620)) ([790acaa](https://github.com/inference-gateway/inference-gateway/commit/790acaa4c003f68609eb68f9efc6b7de355dc680))
* **deps:** bump github.com/coreos/go-oidc/v3 in the gomod group ([#614](https://github.com/inference-gateway/inference-gateway/issues/614)) ([05b2839](https://github.com/inference-gateway/inference-gateway/commit/05b283976a16fef9375b5c5e4aa3f624e1144782))

## [0.51.1](https://github.com/inference-gateway/inference-gateway/compare/v0.51.0...v0.51.1) (2026-09-04)

### ♻️ Improvements

* rename ENABLE_VISION -> VISION_ENABLED - schemas v0.27.4 ([#613](https://github.com/inference-gateway/inference-gateway/issues/613)) ([634a077](https://github.com/inference-gateway/inference-gateway/commit/634a077607e6fd73b25f3ceb194184fe773edfb6))

## [0.51.0](https://github.com/inference-gateway/inference-gateway/compare/v0.50.2...v0.51.0) (2026-09-04)

### ✨ Features

* **ci:** add benchmark baseline and benchstat regression gate ([#610](https://github.com/inference-gateway/inference-gateway/issues/610)) ([a2195e0](https://github.com/inference-gateway/inference-gateway/commit/a2195e0ac65521c1e9f8883ae6ef86e176990b8a))

### ♻️ Improvements

* **api:** extract model-rewrite, SSE relay and upstream-error helpers ([#608](https://github.com/inference-gateway/inference-gateway/issues/608)) ([5b32684](https://github.com/inference-gateway/inference-gateway/commit/5b3268493d98a70b12f2fa34309775da3f7d1c17))
* **api:** sentinel registry errors and shared buildProvider helper ([#607](https://github.com/inference-gateway/inference-gateway/issues/607)) ([4215818](https://github.com/inference-gateway/inference-gateway/commit/421581855d4323eb5f3e1383638e4b6157b338e1))
* **constants:** name development environment literal and gateway durations ([#606](https://github.com/inference-gateway/inference-gateway/issues/606)) ([6ccb2f9](https://github.com/inference-gateway/inference-gateway/commit/6ccb2f95f857ed182df98779afdd74fdbd8b6df4))

### 📚 Documentation

* correct ENABLE_VISION behavior description ([#596](https://github.com/inference-gateway/inference-gateway/issues/596)) ([1bbc78f](https://github.com/inference-gateway/inference-gateway/commit/1bbc78fc235afe48b2aba8e300592407e32a8f7e))
* mark llamacpp speech support as work in progress ([#599](https://github.com/inference-gateway/inference-gateway/issues/599)) ([259a42c](https://github.com/inference-gateway/inference-gateway/commit/259a42c31af5cdd628ab9f3d4ee242a7516fd2ea))
* note MCP_EXPOSE requirement for /v1/mcp/tools ([#600](https://github.com/inference-gateway/inference-gateway/issues/600)) ([56e1b82](https://github.com/inference-gateway/inference-gateway/commit/56e1b821ca45ccf288d7a64256f791974e387e1d))

### 🔧 Miscellaneous

* bump golangci-lint, goreleaser and infer cli pins ([#605](https://github.com/inference-gateway/inference-gateway/issues/605)) ([8ac6d2b](https://github.com/inference-gateway/inference-gateway/commit/8ac6d2ba2d19213831ddbc13521b2966ba8a6cc4))
* **deps:** bump the gomod group with 3 updates ([#592](https://github.com/inference-gateway/inference-gateway/issues/592)) ([735292d](https://github.com/inference-gateway/inference-gateway/commit/735292d7d55d784958047e6513626b0f7e902a2a))
* **hack:** use gateway api and bump cluster to k3s v1.36 ([#598](https://github.com/inference-gateway/inference-gateway/issues/598)) ([bdadcff](https://github.com/inference-gateway/inference-gateway/commit/bdadcfff3d961068df507333b591757f82e873af))
* **scripts:** remove duplicate pre-commit script ([#611](https://github.com/inference-gateway/inference-gateway/issues/611)) ([d4a9f48](https://github.com/inference-gateway/inference-gateway/commit/d4a9f48b7fb3c2f394c9f654b282a0c4e8057d7e))

## [0.50.2](https://github.com/inference-gateway/inference-gateway/compare/v0.50.1...v0.50.2) (2026-09-03)

### ♻️ Improvements

* rename ENABLE_IMAGES to IMAGES_ENABLED (schemas v0.27.2) ([#589](https://github.com/inference-gateway/inference-gateway/issues/589)) ([565cdf7](https://github.com/inference-gateway/inference-gateway/commit/565cdf774a942a9163af0c2843d45950fadb5e95))

### 🔧 Miscellaneous

* **build:** bump go toolchain to 1.26.7 and pin explicitly ([#591](https://github.com/inference-gateway/inference-gateway/issues/591)) ([bfb7634](https://github.com/inference-gateway/inference-gateway/commit/bfb76340eea33a18746508b2b4e2f74e12d6b71d))
* **deps:** bump claude-code 2.1.238 -> 2.1.245 ([#587](https://github.com/inference-gateway/inference-gateway/issues/587)) ([f27de6e](https://github.com/inference-gateway/inference-gateway/commit/f27de6e1e7c6221583b99ea1622319ccc40a1081))
* **deps:** bump fast-uri in /examples/docker-compose/mcp/pizza-server ([#585](https://github.com/inference-gateway/inference-gateway/issues/585)) ([dd4623d](https://github.com/inference-gateway/inference-gateway/commit/dd4623d8b31161539675f7fce18aa4e794c16c89))
* **deps:** bump qs in /examples/docker-compose/mcp/pizza-server ([#586](https://github.com/inference-gateway/inference-gateway/issues/586)) ([2e48299](https://github.com/inference-gateway/inference-gateway/commit/2e482994c3055655cf17a34947a88792490d44ee))

## [0.50.1](https://github.com/inference-gateway/inference-gateway/compare/v0.50.0...v0.50.1) (2026-09-03)

### 🐛 Bug Fixes

* **communitygen:** report subscription pricing for all ollama cloud models ([#584](https://github.com/inference-gateway/inference-gateway/issues/584)) ([a6bdaa6](https://github.com/inference-gateway/inference-gateway/commit/a6bdaa6313868711f3beb60c1f2e20502dc343e6))

## [0.50.0](https://github.com/inference-gateway/inference-gateway/compare/v0.49.1...v0.50.0) (2026-09-01)

### ✨ Features

* **audio:** serve /v1/audio/speech locally via one-shot llama-tts ([#575](https://github.com/inference-gateway/inference-gateway/issues/575)) ([fa83d98](https://github.com/inference-gateway/inference-gateway/commit/fa83d98952ccbc3db2f12f76b63d5ba5423bcd72)), references [inference-gateway/schemas#191](https://github.com/inference-gateway/schemas/issues/191)
* **tts:** per-request language for /v1/audio/speech ([#582](https://github.com/inference-gateway/inference-gateway/issues/582)) ([6d0a006](https://github.com/inference-gateway/inference-gateway/commit/6d0a006db41ece28cb2ff1a5724860ffe9c5c8a4))

### 📚 Documentation

* correct metrics push env var in README and stale chart versions in hack/README ([#580](https://github.com/inference-gateway/inference-gateway/issues/580)) ([9bc4299](https://github.com/inference-gateway/inference-gateway/commit/9bc4299b8c388789f38c009b91693361bcfac6c3))
* fix dead CONTRIBUTING links and complete README provider and example lists ([#579](https://github.com/inference-gateway/inference-gateway/issues/579)) ([296a5e1](https://github.com/inference-gateway/inference-gateway/commit/296a5e1ebc6ce7659c46a98604d3ad4fb525dce7))
* restore AUDIO_ENABLED in the README endpoints table ([#581](https://github.com/inference-gateway/inference-gateway/issues/581)) ([b512eb2](https://github.com/inference-gateway/inference-gateway/commit/b512eb2144325c472438603565bc6eee13979d3b)), references [#580](https://github.com/inference-gateway/inference-gateway/issues/580) [pre-#575](https://github.com/pre-/issues/575) [#575](https://github.com/inference-gateway/inference-gateway/issues/575)

### 🔧 Miscellaneous

* remove em dashes from user's docs ([9ae783c](https://github.com/inference-gateway/inference-gateway/commit/9ae783ced0a9378f57b8fbbbc05fc5f3aebc6cc5))

## [0.49.1](https://github.com/inference-gateway/inference-gateway/compare/v0.49.0...v0.49.1) (2026-08-31)

### 🐛 Bug Fixes

* **models:** resolve community modalities for speech, image, video and dated model ids ([#571](https://github.com/inference-gateway/inference-gateway/issues/571)) ([fecea39](https://github.com/inference-gateway/inference-gateway/commit/fecea393ca6ce9437a11ef9cc8577605e8872528)), references [#570](https://github.com/inference-gateway/inference-gateway/issues/570)

### 🔧 Miscellaneous

* sync community pricing, context-window, and modalities tables from models.dev ([#573](https://github.com/inference-gateway/inference-gateway/issues/573)) ([6a2b80c](https://github.com/inference-gateway/inference-gateway/commit/6a2b80cd2bbddb1dcb063d366a930d1f1412603d))

## [0.49.0](https://github.com/inference-gateway/inference-gateway/compare/v0.48.2...v0.49.0) (2026-08-31)

### ✨ Features

* add an opt-in text-to-speech endpoint with zero-shot voice cloning ([#569](https://github.com/inference-gateway/inference-gateway/issues/569)) ([2c195da](https://github.com/inference-gateway/inference-gateway/commit/2c195da9d45aae05b057efa90259a09a9bb990e6))

### 📚 Documentation

* restyle README with hero terminal and cleaner diagram ([#561](https://github.com/inference-gateway/inference-gateway/issues/561)) ([abc6723](https://github.com/inference-gateway/inference-gateway/commit/abc67230bac5bb1970adb7fdd74bdf611182b34e))
* simplify AGENTS.md ([#567](https://github.com/inference-gateway/inference-gateway/issues/567)) ([2781830](https://github.com/inference-gateway/inference-gateway/commit/2781830d64e4288948adf619c486c3a91ae610c4))

### 🔧 Miscellaneous

* **deps:** bump docker/setup-buildx-action in the github-actions group ([#563](https://github.com/inference-gateway/inference-gateway/issues/563)) ([2957493](https://github.com/inference-gateway/inference-gateway/commit/295749367b57bec002a67ce0a4d1294d790b011b))
* **deps:** bump the gomod group with 3 updates ([#562](https://github.com/inference-gateway/inference-gateway/issues/562)) ([0118dac](https://github.com/inference-gateway/inference-gateway/commit/0118daceed00236af6eed2b07c397830d0e451df))
* **deps:** bump the gomod group with 7 updates ([#566](https://github.com/inference-gateway/inference-gateway/issues/566)) ([b4343a3](https://github.com/inference-gateway/inference-gateway/commit/b4343a39b0995b8c2187798d53819f13ea296989))
* **deps:** update flox environment dependencies ([e798fbf](https://github.com/inference-gateway/inference-gateway/commit/e798fbf0cb09ea38303436ccd4899b95bb6fa080))
* sync community pricing, context-window, and modalities tables from models.dev ([#560](https://github.com/inference-gateway/inference-gateway/issues/560)) ([2c37818](https://github.com/inference-gateway/inference-gateway/commit/2c3781812c58453f9bf6d97d3552c1100438484d))
* sync community pricing, context-window, and modalities tables from models.dev ([#564](https://github.com/inference-gateway/inference-gateway/issues/564)) ([34858de](https://github.com/inference-gateway/inference-gateway/commit/34858de299bad7ee005fe0ed238a3aa5fdec5006))

## [0.48.2](https://github.com/inference-gateway/inference-gateway/compare/v0.48.1...v0.48.2) (2026-08-16)

### 🐛 Bug Fixes

* correct MiniMax M3 community pricing ([#557](https://github.com/inference-gateway/inference-gateway/issues/557)) ([75e7d78](https://github.com/inference-gateway/inference-gateway/commit/75e7d786c14759aef19b59cc2e7fdca7727d4613))

### 🔧 Miscellaneous

* **deps:** bump the gomod group with 2 updates ([#556](https://github.com/inference-gateway/inference-gateway/issues/556)) ([f5146f0](https://github.com/inference-gateway/inference-gateway/commit/f5146f078e35027ea93f754582cb25bbeaf4fa5a))

## [0.48.1](https://github.com/inference-gateway/inference-gateway/compare/v0.48.0...v0.48.1) (2026-08-13)

### 🐛 Bug Fixes

* **telemetry:** append /v1/traces to path-less OTLP trace endpoints ([#555](https://github.com/inference-gateway/inference-gateway/issues/555)) ([1c1f1e3](https://github.com/inference-gateway/inference-gateway/commit/1c1f1e3c6faa9e5485050caa3ccc75cb9bfa83b1)), references [#551](https://github.com/inference-gateway/inference-gateway/issues/551)

## [0.48.0](https://github.com/inference-gateway/inference-gateway/compare/v0.47.1...v0.48.0) (2026-08-13)

### ✨ Features

* **telemetry:** name outbound spans with method and path ([#554](https://github.com/inference-gateway/inference-gateway/issues/554)) ([0c89a51](https://github.com/inference-gateway/inference-gateway/commit/0c89a51934cac8dbe8acc49cd0164bc07afea357))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.155.0 -> v0.164.0 ([#550](https://github.com/inference-gateway/inference-gateway/issues/550)) ([906ded1](https://github.com/inference-gateway/inference-gateway/commit/906ded1e4e42867d072dd51a79169f2a6640bd2f))
* **deps:** bump the gomod group with 10 updates ([#551](https://github.com/inference-gateway/inference-gateway/issues/551)) ([210dfe9](https://github.com/inference-gateway/inference-gateway/commit/210dfe9b3b378577038aa384b267abfe7d4782e1))
* sync community pricing, context-window, and modalities tables from models.dev ([#552](https://github.com/inference-gateway/inference-gateway/issues/552)) ([568f013](https://github.com/inference-gateway/inference-gateway/commit/568f0139ad59af4664296408af6a1f3fed36c558))

## [0.47.1](https://github.com/inference-gateway/inference-gateway/compare/v0.47.0...v0.47.1) (2026-08-05)

### ♻️ Improvements

* gate image stripping on per-model modalities ([#549](https://github.com/inference-gateway/inference-gateway/issues/549)) ([3199ad2](https://github.com/inference-gateway/inference-gateway/commit/3199ad26900672d1fce4c707bff1c969b5a61327))

## [0.47.0](https://github.com/inference-gateway/inference-gateway/compare/v0.46.0...v0.47.0) (2026-08-05)

### ✨ Features

* restructure model modalities into nested input/output and resolve models.dev base_model inheritance ([#548](https://github.com/inference-gateway/inference-gateway/issues/548)) ([8f6a064](https://github.com/inference-gateway/inference-gateway/commit/8f6a06453b4983d662305779cc05c224a1583a98))

## [0.46.0](https://github.com/inference-gateway/inference-gateway/compare/v0.45.0...v0.46.0) (2026-08-04)

### ✨ Features

* add community maintained modalities info to list models endpoint - schema v0.21.1 ([#540](https://github.com/inference-gateway/inference-gateway/issues/540)) ([9f7a822](https://github.com/inference-gateway/inference-gateway/commit/9f7a8224db66b0b4ec5466d9efc8d95b500c7012))

### ♻️ Improvements

* split static go out of codegen templates ([#547](https://github.com/inference-gateway/inference-gateway/issues/547)) ([6677da6](https://github.com/inference-gateway/inference-gateway/commit/6677da6afd0a606899f833c2351635edeef386f5)), closes [#546](https://github.com/inference-gateway/inference-gateway/issues/546)

## [0.45.0](https://github.com/inference-gateway/inference-gateway/compare/v0.44.0...v0.45.0) (2026-08-04)

### ✨ Features

* **providers:** wrap provider HTTP transport with otelhttp for client spans ([#545](https://github.com/inference-gateway/inference-gateway/issues/545)) ([59b0a41](https://github.com/inference-gateway/inference-gateway/commit/59b0a41cc071b2f8dd450543407c057015523ffd))

### 🔧 Miscellaneous

* **deps:** bump fast-uri in /examples/docker-compose/mcp/pizza-server ([#542](https://github.com/inference-gateway/inference-gateway/issues/542)) ([ff92b44](https://github.com/inference-gateway/inference-gateway/commit/ff92b4457d3ba24ba7c4419839bba9580a7c6b1c))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#543](https://github.com/inference-gateway/inference-gateway/issues/543)) ([415f7a9](https://github.com/inference-gateway/inference-gateway/commit/415f7a9832c8546ad261a44e08482ae14b95c90a))
* **deps:** bump ip-address ([#541](https://github.com/inference-gateway/inference-gateway/issues/541)) ([db17638](https://github.com/inference-gateway/inference-gateway/commit/db176385651968267d035da89fc78b2b3245c999))
* sync community pricing and context-window tables from models.dev ([#539](https://github.com/inference-gateway/inference-gateway/issues/539)) ([802b135](https://github.com/inference-gateway/inference-gateway/commit/802b135008e247a8917dc57e10cdb7ebf32bef83))

## [0.44.0](https://github.com/inference-gateway/inference-gateway/compare/v0.43.0...v0.44.0) (2026-08-01)

### ✨ Features

* implement images edits and variations endpoints ([#536](https://github.com/inference-gateway/inference-gateway/issues/536)) ([eed5fc5](https://github.com/inference-gateway/inference-gateway/commit/eed5fc569766523f3c3e9216aa4245d0d9ad8537)), closes [#535](https://github.com/inference-gateway/inference-gateway/issues/535)
* sync generated types with schemas v0.19.1 ([#538](https://github.com/inference-gateway/inference-gateway/issues/538)) ([1680603](https://github.com/inference-gateway/inference-gateway/commit/16806030b1a7ae84ac98b9d79da6413961ffbaa9))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#537](https://github.com/inference-gateway/inference-gateway/issues/537)) ([45f648b](https://github.com/inference-gateway/inference-gateway/commit/45f648b0c76c3cbfb48ac5f2ea56c1798ba59a30))

### 🔧 Miscellaneous

* **deps:** bump github.com/open-policy-agent/opa in the gomod group ([#533](https://github.com/inference-gateway/inference-gateway/issues/533)) ([8e5ab39](https://github.com/inference-gateway/inference-gateway/commit/8e5ab39f4700dc9875a4cdb9cf9ff46e1c1fb537))
* **deps:** bump the github-actions group with 2 updates ([#534](https://github.com/inference-gateway/inference-gateway/issues/534)) ([53faa68](https://github.com/inference-gateway/inference-gateway/commit/53faa680155d45bb103446d01be8960702ee064e))

## [0.43.0](https://github.com/inference-gateway/inference-gateway/compare/v0.42.1...v0.43.0) (2026-07-31)

### ✨ Features

* **mcp:** add selector tool mode with two meta-tools ([#522](https://github.com/inference-gateway/inference-gateway/issues/522)) ([897a34f](https://github.com/inference-gateway/inference-gateway/commit/897a34f452e6aaa4b3d3e39195d2864134093d6c)), closes [#519](https://github.com/inference-gateway/inference-gateway/issues/519)
* sync generated types with schemas v0.18.1 ([#531](https://github.com/inference-gateway/inference-gateway/issues/531)) ([57a33ad](https://github.com/inference-gateway/inference-gateway/commit/57a33ad712afa0de0ac83941a1696ee58f50989c))
* sync schemas v0.17.0 - images endpoints ([#527](https://github.com/inference-gateway/inference-gateway/issues/527)) ([371dfb6](https://github.com/inference-gateway/inference-gateway/commit/371dfb6f20a0b331bb09b28d97464e37db915108))

### ♻️ Improvements

* **openapi:** remove dead GetSchemas reflection machinery ([#526](https://github.com/inference-gateway/inference-gateway/issues/526)) ([572e318](https://github.com/inference-gateway/inference-gateway/commit/572e3180dd83b3b931543642c5a6508c8f411276))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#524](https://github.com/inference-gateway/inference-gateway/issues/524)) ([cfee98a](https://github.com/inference-gateway/inference-gateway/commit/cfee98a422b4ebfafc63e00b37cae1b9f209ddee))
* **claude:** centralize claude.yml via reusable workflow ([#530](https://github.com/inference-gateway/inference-gateway/issues/530)) ([2a9f643](https://github.com/inference-gateway/inference-gateway/commit/2a9f643bf260d2393fa66e861f52d8dbbc5e0153))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.153.1 -> v0.155.0 ([#529](https://github.com/inference-gateway/inference-gateway/issues/529)) ([d3cd0b6](https://github.com/inference-gateway/inference-gateway/commit/d3cd0b6f62a8ad26196622e291fba1f28689c054))
* sync generated types with schemas v0.18.1 ([#532](https://github.com/inference-gateway/inference-gateway/issues/532)) ([9b72416](https://github.com/inference-gateway/inference-gateway/commit/9b72416400a3cfd09577e87424086ef40257b0d6))

## [0.42.1](https://github.com/inference-gateway/inference-gateway/compare/v0.42.0...v0.42.1) (2026-07-28)

### 🔧 Miscellaneous

* **pricing:** sync community pricing and context-window tables from models.dev ([#521](https://github.com/inference-gateway/inference-gateway/issues/521)) ([fcda023](https://github.com/inference-gateway/inference-gateway/commit/fcda0233f4f35c1b6bc62d19387f4d7dddbc32fc))

## [0.42.0](https://github.com/inference-gateway/inference-gateway/compare/v0.41.0...v0.42.0) (2026-07-28)

### ✨ Features

* add effort level for anthropic's endpoint ([#520](https://github.com/inference-gateway/inference-gateway/issues/520)) ([2b1bbb8](https://github.com/inference-gateway/inference-gateway/commit/2b1bbb80e4ca3ba8e4fd9ad2277ee45656620b0d))

## [0.41.0](https://github.com/inference-gateway/inference-gateway/compare/v0.40.0...v0.41.0) (2026-07-28)

### ✨ Features

* **api:** implement POST /v1/responses (OpenAI-compatible Responses API) ([#510](https://github.com/inference-gateway/inference-gateway/issues/510)) ([8ed602c](https://github.com/inference-gateway/inference-gateway/commit/8ed602c1fa6e09f75bcb205dff951b91877b7b67))
* **guardrails:** add guardrails middleware with OPA evaluator and detectors wiring ([#514](https://github.com/inference-gateway/inference-gateway/issues/514)) ([703b597](https://github.com/inference-gateway/inference-gateway/commit/703b59709a54f2bc68ea24dcfa65f1dd3dd1ddf0))

### ♻️ Improvements

* rename _ENABLE env vars to _ENABLED (schemas v0.15.3) ([#516](https://github.com/inference-gateway/inference-gateway/issues/516)) ([790ebc8](https://github.com/inference-gateway/inference-gateway/commit/790ebc8a6031a29cef589c1957de9080ade3204f)), closes [#515](https://github.com/inference-gateway/inference-gateway/issues/515)

### 🐛 Bug Fixes

* **examples:** bump @hono/node-server to 2.x for GHSA-frvp-7c67-39w9 ([#509](https://github.com/inference-gateway/inference-gateway/issues/509)) ([51fb2a7](https://github.com/inference-gateway/inference-gateway/commit/51fb2a75a194fee3acfe7e2ccbe4d7b399c83d3a))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#512](https://github.com/inference-gateway/inference-gateway/issues/512)) ([e5697da](https://github.com/inference-gateway/inference-gateway/commit/e5697da19e3320b8fff381c6add6a8c4936a258b))
* **infer:** centralize infer.yml via reusable workflow ([#511](https://github.com/inference-gateway/inference-gateway/issues/511)) ([b8988f6](https://github.com/inference-gateway/inference-gateway/commit/b8988f67238d8103b8a03483220c0aea8e030f32))

### 🔧 Miscellaneous

* **deps:** bump github.com/open-policy-agent/opa from 1.3.0 to 1.4.0 ([#517](https://github.com/inference-gateway/inference-gateway/issues/517)) ([94bac15](https://github.com/inference-gateway/inference-gateway/commit/94bac1548ae3a738eaa7b1387f35b1799a62fa75))

## [0.40.0](https://github.com/inference-gateway/inference-gateway/compare/v0.39.1...v0.40.0) (2026-07-27)

### ✨ Features

* add max body size to config ([#508](https://github.com/inference-gateway/inference-gateway/issues/508)) ([1105767](https://github.com/inference-gateway/inference-gateway/commit/1105767ca75b8fafd0c507b64f7686fdd49f3538))
* sync generated types with schemas v0.13.0 ([#507](https://github.com/inference-gateway/inference-gateway/issues/507)) ([c8eb1a0](https://github.com/inference-gateway/inference-gateway/commit/c8eb1a020e731722d8e8d79ed619609432db9a48))

## [0.39.1](https://github.com/inference-gateway/inference-gateway/compare/v0.39.0...v0.39.1) (2026-07-27)

### ♻️ Improvements

* **codegen:** generate MCP types via oapi-codegen ([#495](https://github.com/inference-gateway/inference-gateway/issues/495)) ([efd1077](https://github.com/inference-gateway/inference-gateway/commit/efd10774188a6492111b559d405dce5627fc0b3b)), closes [#492](https://github.com/inference-gateway/inference-gateway/issues/492)

### 🐛 Bug Fixes

* cap chat completions request body at 10 MiB ([#506](https://github.com/inference-gateway/inference-gateway/issues/506)) ([7d1d2b6](https://github.com/inference-gateway/inference-gateway/commit/7d1d2b63a1aaa30500fb7da34ff2e2dc092737f1))
* **ci:** update maintainer app ID to client ID in workflows and documentation ([81d1f5a](https://github.com/inference-gateway/inference-gateway/commit/81d1f5a48c86ab010b03abe14fcf4d51e6d78df9))
* **ci:** update model name from opus-8 to opus-4-8 ([2dde13d](https://github.com/inference-gateway/inference-gateway/commit/2dde13df65dd60efaa5ad745016c70e2555ddd3d))
* strip caller Authorization before proxying upstream ([#503](https://github.com/inference-gateway/inference-gateway/issues/503)) ([5fb4dea](https://github.com/inference-gateway/inference-gateway/commit/5fb4deabd29ab1a4dacfa6d1eaad127c438b0ba1))
* sync community pricing and context-window tables from models.dev ([#500](https://github.com/inference-gateway/inference-gateway/issues/500)) ([6669dba](https://github.com/inference-gateway/inference-gateway/commit/6669dba8ad5253a27d4fd42e8305f8266346666e))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#493](https://github.com/inference-gateway/inference-gateway/issues/493)) ([b2c8b3a](https://github.com/inference-gateway/inference-gateway/commit/b2c8b3ae96f756ba5fddf0f3e98ea64f12d65fb2))
* **claude:** centralize claude.yml via reusable workflow ([#494](https://github.com/inference-gateway/inference-gateway/issues/494)) ([6b553bc](https://github.com/inference-gateway/inference-gateway/commit/6b553bc4d7748a19875f53c6c71879ec72e367c9))
* **sync-tables:** use maintainer app and chore commit type ([#501](https://github.com/inference-gateway/inference-gateway/issues/501)) ([fe2c97f](https://github.com/inference-gateway/inference-gateway/commit/fe2c97fcc3b40560d79b70d58c9269aedd636979))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.147.1 -> v0.153.1 ([#502](https://github.com/inference-gateway/inference-gateway/issues/502)) ([01787b6](https://github.com/inference-gateway/inference-gateway/commit/01787b6ccb4fb75fdbb9fe84dcca0b1344d0f082))
* **deps:** bump the github-actions group with 2 updates ([#499](https://github.com/inference-gateway/inference-gateway/issues/499)) ([f5e85c1](https://github.com/inference-gateway/inference-gateway/commit/f5e85c113eb9726be43b0ec7d80695731f727ffe))
* **deps:** bump the gomod group with 4 updates ([#498](https://github.com/inference-gateway/inference-gateway/issues/498)) ([dfaf859](https://github.com/inference-gateway/inference-gateway/commit/dfaf859fb6b541eb08df1a046174febe47b9e002))
* **devcontainer:** remove inference-gateway/tools generator install ([#497](https://github.com/inference-gateway/inference-gateway/issues/497)) ([de6a2f6](https://github.com/inference-gateway/inference-gateway/commit/de6a2f60bcdd7a4187c4ecbdd24bb983bc0e4cba))

## [0.39.0](https://github.com/inference-gateway/inference-gateway/compare/v0.38.0...v0.39.0) (2026-07-22)

### ✨ Features

* add round-robin model routing over upstream pools ([#490](https://github.com/inference-gateway/inference-gateway/issues/490)) ([4060c2a](https://github.com/inference-gateway/inference-gateway/commit/4060c2a43782735157b8e4029f100210d4fb4b32)), references [#397](https://github.com/inference-gateway/inference-gateway/issues/397)
* **schema:** bump OpenAPI schema to v0.13.0 and regenerate types ([#491](https://github.com/inference-gateway/inference-gateway/issues/491)) ([654f8b5](https://github.com/inference-gateway/inference-gateway/commit/654f8b506f770a8a74f8000e891faa1078036035))

## [0.38.0](https://github.com/inference-gateway/inference-gateway/compare/v0.37.0...v0.38.0) (2026-07-22)

### ✨ Features

* add opentelemetry tracing spans across gateway call paths ([#483](https://github.com/inference-gateway/inference-gateway/issues/483)) ([98a343d](https://github.com/inference-gateway/inference-gateway/commit/98a343d190917a038a90328defb246ab08f005ab))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#485](https://github.com/inference-gateway/inference-gateway/issues/485)) ([c98771d](https://github.com/inference-gateway/inference-gateway/commit/c98771d96fd0979c04c5e561cb41d38d5270dd38))

### 📚 Documentation

* remove stale helm chart references ([#489](https://github.com/inference-gateway/inference-gateway/issues/489)) ([e306fce](https://github.com/inference-gateway/inference-gateway/commit/e306fce2993ae6c417c371ba6237faa2f4d0d25b))

### 🔧 Miscellaneous

* **deps:** bump fast-uri in /examples/docker-compose/mcp/pizza-server ([#487](https://github.com/inference-gateway/inference-gateway/issues/487)) ([b4d0f19](https://github.com/inference-gateway/inference-gateway/commit/b4d0f19f8d73d2a32b97df56671ec84771890f9a))
* **deps:** bump google.golang.org/grpc from 1.79.3 to 1.82.1 ([#486](https://github.com/inference-gateway/inference-gateway/issues/486)) ([0dcbe19](https://github.com/inference-gateway/inference-gateway/commit/0dcbe198f854dc63e10930938efe2c09834bd400))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#488](https://github.com/inference-gateway/inference-gateway/issues/488)) ([e0f39c7](https://github.com/inference-gateway/inference-gateway/commit/e0f39c7f9266b131267ab349804cdcbdbbd143b8))

## [0.37.0](https://github.com/inference-gateway/inference-gateway/compare/v0.36.1...v0.37.0) (2026-07-21)

### ✨ Features

* implement POST /v1/messages Anthropic Messages API (schemas v0.11.1) ([#482](https://github.com/inference-gateway/inference-gateway/issues/482)) ([4fa28a6](https://github.com/inference-gateway/inference-gateway/commit/4fa28a66c6f4f5f3f78c91c3d067cc201b5a702f))

## [0.36.1](https://github.com/inference-gateway/inference-gateway/compare/v0.36.0...v0.36.1) (2026-07-21)

### 👷 CI

* add deterministic schemas type sync ([#479](https://github.com/inference-gateway/inference-gateway/issues/479)) ([366ae79](https://github.com/inference-gateway/inference-gateway/commit/366ae7943a82dc5f40ea8a0d3c3a3e50c5de299b))
* install mockgen for schemas-sync codegen ([#481](https://github.com/inference-gateway/inference-gateway/issues/481)) ([8fe83ef](https://github.com/inference-gateway/inference-gateway/commit/8fe83ef8456d301942645bda789cd66e7e40f3d3))

### 🔧 Miscellaneous

* **deps:** bump body-parser ([#480](https://github.com/inference-gateway/inference-gateway/issues/480)) ([a87540f](https://github.com/inference-gateway/inference-gateway/commit/a87540f20c920d56afbfbcc83706ea766ff59ebf))

## [0.36.0](https://github.com/inference-gateway/inference-gateway/compare/v0.35.2...v0.36.0) (2026-07-21)

### ✨ Features

* **pricing:** report subscription flag for gated models ([#477](https://github.com/inference-gateway/inference-gateway/issues/477)) ([fcd8b4e](https://github.com/inference-gateway/inference-gateway/commit/fcd8b4ee8826875520970907a84624dc10e4f21f))

## [0.35.2](https://github.com/inference-gateway/inference-gateway/compare/v0.35.1...v0.35.2) (2026-07-20)

### 🐛 Bug Fixes

* **providers:** stream usage for ollama_cloud and dotted community-id matching ([#474](https://github.com/inference-gateway/inference-gateway/issues/474)) ([a43abea](https://github.com/inference-gateway/inference-gateway/commit/a43abea20b918599c660ead94779cb7245cee686)), references [#207](https://github.com/inference-gateway/inference-gateway/issues/207)

## [0.35.1](https://github.com/inference-gateway/inference-gateway/compare/v0.35.0...v0.35.1) (2026-07-20)

### 🐛 Bug Fixes

* align pricing and context-window types with upstream openapi schema ([#473](https://github.com/inference-gateway/inference-gateway/issues/473)) ([7e427bf](https://github.com/inference-gateway/inference-gateway/commit/7e427bf41a2326025086190f19127914bac30ee4))

## [0.35.0](https://github.com/inference-gateway/inference-gateway/compare/v0.34.0...v0.35.0) (2026-07-20)

### ✨ Features

* add community context-window fallback synced from models.dev ([#472](https://github.com/inference-gateway/inference-gateway/issues/472)) ([02ec108](https://github.com/inference-gateway/inference-gateway/commit/02ec1088d5d32de750a28cad15712778639d8f57))
* add community model pricing fallback synced from models.dev ([#470](https://github.com/inference-gateway/inference-gateway/issues/470)) ([1caa729](https://github.com/inference-gateway/inference-gateway/commit/1caa729588bd94ba707dc6890a8fa35fb1b30dbf))
* add include query param to /v1/models for metadata ([#465](https://github.com/inference-gateway/inference-gateway/issues/465)) ([fa461ff](https://github.com/inference-gateway/inference-gateway/commit/fa461ff2ddefe10b25d4e8d2ad28fe141e076fcd)), references [#463](https://github.com/inference-gateway/inference-gateway/issues/463) [#464](https://github.com/inference-gateway/inference-gateway/issues/464)
* expose normalized model pricing for include=pricing ([#467](https://github.com/inference-gateway/inference-gateway/issues/467)) ([c8f6545](https://github.com/inference-gateway/inference-gateway/commit/c8f6545f3b9c25fa051a72f4b8c6ac7a0cb79849))
* resolve model context windows for include=context_window ([#466](https://github.com/inference-gateway/inference-gateway/issues/466)) ([107ee5d](https://github.com/inference-gateway/inference-gateway/commit/107ee5d7fb0b599e629cc1c7627ff854b41e6d92))

## [0.34.0](https://github.com/inference-gateway/inference-gateway/compare/v0.33.1...v0.34.0) (2026-07-20)

### ✨ Features

* **providers:** add prompt_tokens_details and completion_tokens_details to CompletionUsage ([#461](https://github.com/inference-gateway/inference-gateway/issues/461)) ([fa9d7d0](https://github.com/inference-gateway/inference-gateway/commit/fa9d7d0cda3416ecffb6ba7c7683ed02fcf3aad7))

## [0.33.1](https://github.com/inference-gateway/inference-gateway/compare/v0.33.0...v0.33.1) (2026-07-19)

### 🐛 Bug Fixes

* **providers:** regenerate with corrected Z.AI base URL from schemas ([#460](https://github.com/inference-gateway/inference-gateway/issues/460)) ([3d3e65e](https://github.com/inference-gateway/inference-gateway/commit/3d3e65e4ba90e5dad6990a0d5f4cc7aa5f1c0dc7))

## [0.33.0](https://github.com/inference-gateway/inference-gateway/compare/v0.32.0...v0.33.0) (2026-07-19)

### ✨ Features

* **dev:** add .githooks directory with pre-commit hook ([#453](https://github.com/inference-gateway/inference-gateway/issues/453)) ([98035ea](https://github.com/inference-gateway/inference-gateway/commit/98035ea9f655dfa093e076dd39d5eac09c9f35ef))

### 🐛 Bug Fixes

* sync llamacpp bearer auth from schemas ([#459](https://github.com/inference-gateway/inference-gateway/issues/459)) ([6bae8f4](https://github.com/inference-gateway/inference-gateway/commit/6bae8f48be42021fa8ecc0892863a57026c8795f))

### 📚 Documentation

* **examples:** enable llamacpp in k8s hybrid example ([#456](https://github.com/inference-gateway/inference-gateway/issues/456)) ([b032e62](https://github.com/inference-gateway/inference-gateway/commit/b032e629bf1a5e3adcf19c3d910761cd35eab368)), closes [#455](https://github.com/inference-gateway/inference-gateway/issues/455), references [#161](https://github.com/inference-gateway/inference-gateway/issues/161)
* **readme:** add Windows to supported platforms ([#451](https://github.com/inference-gateway/inference-gateway/issues/451)) ([80defba](https://github.com/inference-gateway/inference-gateway/commit/80defbaa6bd5c850e902905e81251878be05c12b))

## [0.32.0](https://github.com/inference-gateway/inference-gateway/compare/v0.31.0...v0.32.0) (2026-07-18)

### ✨ Features

* **providers:** add llamacpp provider ([#448](https://github.com/inference-gateway/inference-gateway/issues/448)) ([402702d](https://github.com/inference-gateway/inference-gateway/commit/402702dde9aaf5b011ac98bfa674515488bcc874))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.138.0 -> v0.141.0 ([#442](https://github.com/inference-gateway/inference-gateway/issues/442)) ([00fa80e](https://github.com/inference-gateway/inference-gateway/commit/00fa80ed7dbc4031a1b5dcd0e541ab70ba4a9d58))
* **deps:** bump infer CLI v0.141.0 -> v0.147.1 ([#445](https://github.com/inference-gateway/inference-gateway/issues/445)) ([db661bd](https://github.com/inference-gateway/inference-gateway/commit/db661bdda5b089ca91714c0190bb7d26ca24d21b))
* **deps:** bump the github-actions group with 2 updates ([#447](https://github.com/inference-gateway/inference-gateway/issues/447)) ([c18ece0](https://github.com/inference-gateway/inference-gateway/commit/c18ece0b3b608e4c5702b498ca7971b7230410b2))
* **deps:** bump the gomod group with 2 updates ([#446](https://github.com/inference-gateway/inference-gateway/issues/446)) ([311af22](https://github.com/inference-gateway/inference-gateway/commit/311af22ca75608d300080ff4df981582826d213b))
* **deps:** bump the gomod group with 3 updates ([#443](https://github.com/inference-gateway/inference-gateway/issues/443)) ([0a1fcc0](https://github.com/inference-gateway/inference-gateway/commit/0a1fcc0ac9490570b089edec0fb924425ec9b74c))
* **release:** update GitHub App credentials to use RELEASER_APP_ID and RELEASER_APP_PRIVATE_KEY ([7047f99](https://github.com/inference-gateway/inference-gateway/commit/7047f9976f127a9fca4e2f5db79b3ba1bae53d8b))

## [0.31.0](https://github.com/inference-gateway/inference-gateway/compare/v0.30.0...v0.31.0) (2026-07-09)

### ✨ Features

* **release:** add Windows release assets to goreleaser build matrix ([#440](https://github.com/inference-gateway/inference-gateway/issues/440)) ([12aa00a](https://github.com/inference-gateway/inference-gateway/commit/12aa00aafd5af1f65505c4e7bc84cf8ebc2a7e05))

### ♻️ Improvements

* **codegen:** Consolidate OpenAPI Go type generation on oapi-codegen ([#437](https://github.com/inference-gateway/inference-gateway/issues/437)) ([7367bb0](https://github.com/inference-gateway/inference-gateway/commit/7367bb06aba6aa75145c02055f07d563d83f1168)), closes [#434](https://github.com/inference-gateway/inference-gateway/issues/434)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#441](https://github.com/inference-gateway/inference-gateway/issues/441)) ([4c22b1f](https://github.com/inference-gateway/inference-gateway/commit/4c22b1f3303821d4f544c47ada553ee878409016))
* **infer:** centralize infer.yml via reusable workflow ([#436](https://github.com/inference-gateway/inference-gateway/issues/436)) ([0523c51](https://github.com/inference-gateway/inference-gateway/commit/0523c512463d8bc9c6ca9be280271290f5473d06))

### 🔧 Miscellaneous

* **deps:** bump claude-code-action v1.0.165 -> v1.0.169 ([#439](https://github.com/inference-gateway/inference-gateway/issues/439)) ([7be8112](https://github.com/inference-gateway/inference-gateway/commit/7be8112bcb442dd21a57012601d07a146b59a297))
* **deps:** bump infer CLI v0.137.0 -> v0.138.0, infer-action v0.29.0 -> v0.30.1 ([#435](https://github.com/inference-gateway/inference-gateway/issues/435)) ([d50843c](https://github.com/inference-gateway/inference-gateway/commit/d50843cbffc2824798cdf2feb0f80a83f792f86a))
* **deps:** update inference workflow to version 0.18.2 -> 0.19.0 ([1cd6e27](https://github.com/inference-gateway/inference-gateway/commit/1cd6e271b67364d939c2924d78c295a6927b2668))

## [0.30.0](https://github.com/inference-gateway/inference-gateway/compare/v0.29.0...v0.30.0) (2026-07-08)

### ✨ Features

* **providers:** add Z-AI (Zhipu AI) provider for direct access to GLM 5.2 ([#433](https://github.com/inference-gateway/inference-gateway/issues/433)) ([70fa3a8](https://github.com/inference-gateway/inference-gateway/commit/70fa3a88146fe41e28b45f6cb246601ca09ef4b2))

## [0.29.0](https://github.com/inference-gateway/inference-gateway/compare/v0.28.1...v0.29.0) (2026-07-08)

### ✨ Features

* **mcp:** sync MCP schema to schemas v0.4.0 and generate SubscriptionsListenResult types ([#431](https://github.com/inference-gateway/inference-gateway/issues/431)) ([1e948ae](https://github.com/inference-gateway/inference-gateway/commit/1e948ae5a2b66de35afbc46f1d21fbff27211fb4))

### ♻️ Improvements

* **api,mcp:** delete dead code and collapse duplicated logic ([#429](https://github.com/inference-gateway/inference-gateway/issues/429)) ([6a0ca91](https://github.com/inference-gateway/inference-gateway/commit/6a0ca91701700de04d4f1a7268b2cd8e7918f26f))
* **providers:** derive routing, telemetry and transformers from the registry ([#428](https://github.com/inference-gateway/inference-gateway/issues/428)) ([f7809c3](https://github.com/inference-gateway/inference-gateway/commit/f7809c348d77b9d66596fbd6bdfd5a5e033d6239))

### 🐛 Bug Fixes

* **api:** close model-list bodies, repair timeout math and auth context propagation ([#426](https://github.com/inference-gateway/inference-gateway/issues/426)) ([9208048](https://github.com/inference-gateway/inference-gateway/commit/9208048185811d9d7e0a94811b3f2b7b3afa980a))
* **mcp:** guard shared client state, single-flight reconnects, ctx-aware stream sends ([#425](https://github.com/inference-gateway/inference-gateway/issues/425)) ([74aa135](https://github.com/inference-gateway/inference-gateway/commit/74aa135fe191d629edbbf3226465445d3ac4ea02))
* **streaming:** keep SSE responses alive past server and client timeouts ([#427](https://github.com/inference-gateway/inference-gateway/issues/427)) ([8dcee1e](https://github.com/inference-gateway/inference-gateway/commit/8dcee1e9d8b1193afd04a104aba44c03431b7466))

### 🔧 Miscellaneous

* **codegen:** make generator formatting failures fatal and use text/template ([#430](https://github.com/inference-gateway/inference-gateway/issues/430)) ([fa36210](https://github.com/inference-gateway/inference-gateway/commit/fa36210343fa6b528f66444bc3a8be5f78e30b6e))
* **deps:** bump claude-code 2.1.197 -> 2.1.201 ([#419](https://github.com/inference-gateway/inference-gateway/issues/419)) ([8aa601f](https://github.com/inference-gateway/inference-gateway/commit/8aa601f176d23b6fe8a67edab24532666d6e1206))
* **deps:** bump infer CLI v0.132.1 -> v0.133.0, infer-action v0.24.0 -> v0.26.0 ([#420](https://github.com/inference-gateway/inference-gateway/issues/420)) ([e742579](https://github.com/inference-gateway/inference-gateway/commit/e74257926e1c727a0621fdf9c1357fa5b8307140))
* **deps:** bump infer CLI v0.133.0 -> v0.133.1, infer-action v0.26.0 -> v0.27.1 ([#421](https://github.com/inference-gateway/inference-gateway/issues/421)) ([ee40298](https://github.com/inference-gateway/inference-gateway/commit/ee40298e689d8c0d63b2fcf96f55e029381e6184))
* **deps:** bump infer CLI v0.133.1 -> v0.137.0, infer-action v0.27.1 -> v0.29.0 ([#423](https://github.com/inference-gateway/inference-gateway/issues/423)) ([d8b9ecd](https://github.com/inference-gateway/inference-gateway/commit/d8b9ecd7fe8840a6ed3c6f4b7f57d1cdab718f4d))
* update flox environment dependencies ([add540d](https://github.com/inference-gateway/inference-gateway/commit/add540daa427f0c9a7b6781097ae4a3ec1dfec39))

## [0.28.1](https://github.com/inference-gateway/inference-gateway/compare/v0.28.0...v0.28.1) (2026-07-06)

### 🐛 Bug Fixes

* **ci:** release notes are not being generated ([ac19a48](https://github.com/inference-gateway/inference-gateway/commit/ac19a481cc056b6db9a2f6bf892960aa9986c62b))

### 🔧 Miscellaneous

* **deps:** bump claude-code-action v1.0.164 -> v1.0.165 ([#417](https://github.com/inference-gateway/inference-gateway/issues/417)) ([2f3d46d](https://github.com/inference-gateway/inference-gateway/commit/2f3d46d3e16f9787be5bb3de5342acb47eb2cd3d))

## [0.28.0](https://github.com/inference-gateway/inference-gateway/compare/v0.27.0...v0.28.0) (2026-07-05)

### ✨ Features

* add nvidia provider (NIM / hosted API catalog) ([#415](https://github.com/inference-gateway/inference-gateway/issues/415)) ([62956d6](https://github.com/inference-gateway/inference-gateway/commit/62956d614ee171b0780d783ff30ce604a9a9799b))
* add team/department attribution for gateway and pushed metrics ([#414](https://github.com/inference-gateway/inference-gateway/issues/414)) ([5cabb4d](https://github.com/inference-gateway/inference-gateway/commit/5cabb4d9c30bbf408cf6b5dab589886268f6c544)), closes [#412](https://github.com/inference-gateway/inference-gateway/issues/412)

### 👷 CI

* **deps:** update inference workflow to version v0.15.0 ([f4cbc8c](https://github.com/inference-gateway/inference-gateway/commit/f4cbc8ce3a7e73a57b65a71b529a43e5cb252662))
* **deps:** upgrade infer.yml to version 0.15.1 and enable debug ([075893c](https://github.com/inference-gateway/inference-gateway/commit/075893c6442310856b1d4c801269c435d2a3a42c))

### 🔧 Miscellaneous

* **deps:** bump google.golang.org/grpc from 1.79.2 to 1.79.3 ([#413](https://github.com/inference-gateway/inference-gateway/issues/413)) ([db5977d](https://github.com/inference-gateway/inference-gateway/commit/db5977d8c569a44224b498e5e57a7814c55cf456))
* **deps:** update infer CLI version to v0.132.1 in manifest files ([b66ea96](https://github.com/inference-gateway/inference-gateway/commit/b66ea96b00231f8feb1066fbee7784d413332510))

## [0.27.0](https://github.com/inference-gateway/inference-gateway/compare/v0.26.1...v0.27.0) (2026-07-04)

### ✨ Features

* add opt-in OTLP metrics push endpoint and migrate metrics to GenAI semconv ([#409](https://github.com/inference-gateway/inference-gateway/issues/409)) ([455a745](https://github.com/inference-gateway/inference-gateway/commit/455a7452a0f4767cae229e1ef4eb0678971c337b)), closes [#404](https://github.com/inference-gateway/inference-gateway/issues/404)

### 🔧 Miscellaneous

* add .claude symlink to .agents ([44560fc](https://github.com/inference-gateway/inference-gateway/commit/44560fc3751241d20fa5a4d78642f0db6e44fecf))
* add some useful go skills ([6c95c1a](https://github.com/inference-gateway/inference-gateway/commit/6c95c1a5e3af70eae36333b0cc64a7af626fb35a))
* **deps:** bump all dependecies to latest ([#410](https://github.com/inference-gateway/inference-gateway/issues/410)) ([af36243](https://github.com/inference-gateway/inference-gateway/commit/af3624362aa702f8400610f86b3872f6ada40a99))
* **deps:** bump github.com/oapi-codegen/runtime in the gomod group ([#402](https://github.com/inference-gateway/inference-gateway/issues/402)) ([862e9f7](https://github.com/inference-gateway/inference-gateway/commit/862e9f7e572814d9878e9d976350da70e0aad394))
* **deps:** bump infer CLI v0.122.2 -> v0.125.0, infer-action v0.19.0 -> v0.19.1 ([#405](https://github.com/inference-gateway/inference-gateway/issues/405)) ([60cf4eb](https://github.com/inference-gateway/inference-gateway/commit/60cf4ebd53b5065b845fed4982a753e88ee54173))
* **deps:** bump infer CLI v0.125.0 -> v0.130.1, infer-action v0.19.1 -> v0.23.1 ([#407](https://github.com/inference-gateway/inference-gateway/issues/407)) ([0cd31cf](https://github.com/inference-gateway/inference-gateway/commit/0cd31cf1d635e060c177a4641f6a1708120277fe))
* **deps:** bump the github-actions group with 2 updates ([#411](https://github.com/inference-gateway/inference-gateway/issues/411)) ([2f2e3a5](https://github.com/inference-gateway/inference-gateway/commit/2f2e3a50e4ef40f422501a1363398294f5ed12e3))
* **deps:** bump the github-actions group with 3 updates ([#403](https://github.com/inference-gateway/inference-gateway/issues/403)) ([6103a34](https://github.com/inference-gateway/inference-gateway/commit/6103a340297a314e3f5f2ee34007898576d1f277))
* **deps:** bump the github-actions group with 6 updates ([#408](https://github.com/inference-gateway/inference-gateway/issues/408)) ([5e9bb44](https://github.com/inference-gateway/inference-gateway/commit/5e9bb447586dd961bb24351bd757a28e0633835c))

## [0.26.1](https://github.com/inference-gateway/inference-gateway/compare/v0.26.0...v0.26.1) (2026-06-23)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#398](https://github.com/inference-gateway/inference-gateway/issues/398)) ([34e7226](https://github.com/inference-gateway/inference-gateway/commit/34e7226a7d79fe21a226c029b3735e178c9c1e1b))
* **deps:** upgrade actions/checkout from v6.0.3 to v7.0.0 across workflows ([0a4bf3d](https://github.com/inference-gateway/inference-gateway/commit/0a4bf3d923e99da615dde1bfbc1118a57992583a))
* **infer:** centralize infer.yml + sync .infer config ([#392](https://github.com/inference-gateway/inference-gateway/issues/392)) ([5f9a886](https://github.com/inference-gateway/inference-gateway/commit/5f9a8865b0253a9fe69d68428d4e1d0cff970f24))
* **release:** attach assets before publish for immutable releases ([#399](https://github.com/inference-gateway/inference-gateway/issues/399)) ([420cdd6](https://github.com/inference-gateway/inference-gateway/commit/420cdd696512de7fc2633032d8dc54c896c0986b)), closes [#394](https://github.com/inference-gateway/inference-gateway/issues/394) [#400](https://github.com/inference-gateway/inference-gateway/issues/400)
* **release:** update Git author and committer names to use app slug ([b33edf8](https://github.com/inference-gateway/inference-gateway/commit/b33edf805b4776dcdaf9d66930a90b59f90bc0a8))

### 🔧 Miscellaneous

* add .infer/ to .gitignore ([c787eda](https://github.com/inference-gateway/inference-gateway/commit/c787edaaeae7643bae7a29e614657f8fc349a8bd))
* **deps:** bump claude-code-action v1.0.150 -> v1.0.152 ([#391](https://github.com/inference-gateway/inference-gateway/issues/391)) ([9bae62a](https://github.com/inference-gateway/inference-gateway/commit/9bae62a01fea6556925355bc12f6a9c6f759b919))
* **deps:** bump github.com/coreos/go-oidc/v3 in the gomod group ([#393](https://github.com/inference-gateway/inference-gateway/issues/393)) ([1b2065f](https://github.com/inference-gateway/inference-gateway/commit/1b2065fa47c97d3e64fdda89c8c7c8ceb081b019))
* **deps:** bump infer CLI v0.121.1 -> v0.122.2, infer-action v0.15.1 -> v0.15.4 ([#395](https://github.com/inference-gateway/inference-gateway/issues/395)) ([4d5f3c7](https://github.com/inference-gateway/inference-gateway/commit/4d5f3c73d4b78ef95c05db7e02ec0df7ccee280f))
* **deps:** update schema version and dependencies ([b9cdfa7](https://github.com/inference-gateway/inference-gateway/commit/b9cdfa7c0c3fa0780abe62aaff3b7cd8a0158893))
* remove infer agent configuration files ([67b4bc1](https://github.com/inference-gateway/inference-gateway/commit/67b4bc131edc2c4dd04bb7a7eba78bbb36fb97a2))

## [0.26.1-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.26.0...v0.26.1-rc.1) (2026-06-23)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#398](https://github.com/inference-gateway/inference-gateway/issues/398)) ([34e7226](https://github.com/inference-gateway/inference-gateway/commit/34e7226a7d79fe21a226c029b3735e178c9c1e1b))
* **deps:** upgrade actions/checkout from v6.0.3 to v7.0.0 across workflows ([0a4bf3d](https://github.com/inference-gateway/inference-gateway/commit/0a4bf3d923e99da615dde1bfbc1118a57992583a))
* **infer:** centralize infer.yml + sync .infer config ([#392](https://github.com/inference-gateway/inference-gateway/issues/392)) ([5f9a886](https://github.com/inference-gateway/inference-gateway/commit/5f9a8865b0253a9fe69d68428d4e1d0cff970f24))
* **release:** attach assets before publish for immutable releases ([dcf89ef](https://github.com/inference-gateway/inference-gateway/commit/dcf89ef90015c32069b85e5606d6b3912d5a83f5)), closes [#394](https://github.com/inference-gateway/inference-gateway/issues/394)
* **release:** update Git author and committer names to use app slug ([b33edf8](https://github.com/inference-gateway/inference-gateway/commit/b33edf805b4776dcdaf9d66930a90b59f90bc0a8))

### 🔧 Miscellaneous

* add .infer/ to .gitignore ([c787eda](https://github.com/inference-gateway/inference-gateway/commit/c787edaaeae7643bae7a29e614657f8fc349a8bd))
* bump to latest semantic-release ([77a79bd](https://github.com/inference-gateway/inference-gateway/commit/77a79bd33ab0efb009913207eb2800c3ff0edb47))
* **deps:** bump claude-code-action v1.0.150 -> v1.0.152 ([#391](https://github.com/inference-gateway/inference-gateway/issues/391)) ([9bae62a](https://github.com/inference-gateway/inference-gateway/commit/9bae62a01fea6556925355bc12f6a9c6f759b919))
* **deps:** bump github.com/coreos/go-oidc/v3 in the gomod group ([#393](https://github.com/inference-gateway/inference-gateway/issues/393)) ([1b2065f](https://github.com/inference-gateway/inference-gateway/commit/1b2065fa47c97d3e64fdda89c8c7c8ceb081b019))
* **deps:** bump infer CLI v0.121.1 -> v0.122.2, infer-action v0.15.1 -> v0.15.4 ([#395](https://github.com/inference-gateway/inference-gateway/issues/395)) ([4d5f3c7](https://github.com/inference-gateway/inference-gateway/commit/4d5f3c73d4b78ef95c05db7e02ec0df7ccee280f))
* **deps:** update schema version and dependencies ([b9cdfa7](https://github.com/inference-gateway/inference-gateway/commit/b9cdfa7c0c3fa0780abe62aaff3b7cd8a0158893))
* remove infer agent configuration files ([67b4bc1](https://github.com/inference-gateway/inference-gateway/commit/67b4bc131edc2c4dd04bb7a7eba78bbb36fb97a2))

## [0.26.0](https://github.com/inference-gateway/inference-gateway/compare/v0.25.2...v0.26.0) (2026-06-18)

### ✨ Features

* add MCP tools selector via include/exclude lists ([#380](https://github.com/inference-gateway/inference-gateway/issues/380)) ([1f4aa7f](https://github.com/inference-gateway/inference-gateway/commit/1f4aa7f06f9ecaffe89a5b90cb90d8f59b46a2de))
* re-vendor openapi schema and regenerate chat types ([#390](https://github.com/inference-gateway/inference-gateway/issues/390)) ([9c49404](https://github.com/inference-gateway/inference-gateway/commit/9c49404bbbbc45305bc7fd27e80ac413bc5bfa5c)), closes [inference-gateway/schemas#71](https://github.com/inference-gateway/schemas/issues/71)

### ♻️ Improvements

* **charts:** deprecate Helm chart in favor of operator ([#372](https://github.com/inference-gateway/inference-gateway/issues/372)) ([2174c34](https://github.com/inference-gateway/inference-gateway/commit/2174c340e5632a78938b3748fa975b6d8e25fa33))
* **charts:** remove Helm chart in favor of operator ([#310](https://github.com/inference-gateway/inference-gateway/issues/310)) ([4bf19f5](https://github.com/inference-gateway/inference-gateway/commit/4bf19f5933f0a5654c6927b98e26638c83a76a12)), closes [#307](https://github.com/inference-gateway/inference-gateway/issues/307) [#307](https://github.com/inference-gateway/inference-gateway/issues/307)
* extract MCP logic into internal/mcp subdomain ([#378](https://github.com/inference-gateway/inference-gateway/issues/378)) ([cbfcca4](https://github.com/inference-gateway/inference-gateway/commit/cbfcca46e68066c5af26dd91c308194ac2bd9f32))

### 🐛 Bug Fixes

* **deps:** bump golang.org/x/net and x/crypto to patched versions ([#376](https://github.com/inference-gateway/inference-gateway/issues/376)) ([aebc089](https://github.com/inference-gateway/inference-gateway/commit/aebc0892a30f2721ac27001dd258b11e2646f5cc))
* **examples:** disable ingress TLS in basic k8s deployment ([#367](https://github.com/inference-gateway/inference-gateway/issues/367)) ([d3fb608](https://github.com/inference-gateway/inference-gateway/commit/d3fb6089d72e9734f3c3617319bace38040601a5)), closes [#362](https://github.com/inference-gateway/inference-gateway/issues/362)
* **examples:** make MODEL configurable and drop duplicate fixture ([#375](https://github.com/inference-gateway/inference-gateway/issues/375)) ([8cedd1f](https://github.com/inference-gateway/inference-gateway/commit/8cedd1f71b9779aab3afe8505150158121fb74d7))
* **examples:** pass GROQ_API_KEY through to the gateway container in MCP docker-compose ([#371](https://github.com/inference-gateway/inference-gateway/issues/371)) ([85c98c4](https://github.com/inference-gateway/inference-gateway/commit/85c98c4a0b6421d8d8a9b1d2cd39caad47af26d3))

### 📚 Documentation

* **examples:** migrate Kubernetes examples from the Helm chart to the operator ([#369](https://github.com/inference-gateway/inference-gateway/issues/369)) ([adc2c41](https://github.com/inference-gateway/inference-gateway/commit/adc2c41a6a0534e33469029750fa7cf7fece1dcf))
* **readme:** format removal timeline for clarity ([f45d95e](https://github.com/inference-gateway/inference-gateway/commit/f45d95e132c0535eff7857e69b8292fc81020451))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.161 -> 2.1.170 ([#381](https://github.com/inference-gateway/inference-gateway/issues/381)) ([152f278](https://github.com/inference-gateway/inference-gateway/commit/152f278a1303e9e6f68796c686163f5d2abf17be))
* **deps:** bump claude-code 2.1.170 -> 2.1.177, claude-code-action v1.0.142 -> v1.0.150 ([#384](https://github.com/inference-gateway/inference-gateway/issues/384)) ([88929ea](https://github.com/inference-gateway/inference-gateway/commit/88929ea5f16ef9a3f5dbf8762c4c7b6d3c128b3d))
* **deps:** bump esbuild and tsx ([#377](https://github.com/inference-gateway/inference-gateway/issues/377)) ([5ef90c9](https://github.com/inference-gateway/inference-gateway/commit/5ef90c94e1c0f5cc2c4a48579b5028af8245980c))
* **deps:** bump github.com/quic-go/quic-go ([#386](https://github.com/inference-gateway/inference-gateway/issues/386)) ([0ef19a6](https://github.com/inference-gateway/inference-gateway/commit/0ef19a6b5e1ac69b184034c2bc57624c9b52ecf1))
* **deps:** bump github.com/quic-go/quic-go ([#387](https://github.com/inference-gateway/inference-gateway/issues/387)) ([b168eca](https://github.com/inference-gateway/inference-gateway/commit/b168eca1220f2d6aa80cf51d4667be100c5aaf5e))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#385](https://github.com/inference-gateway/inference-gateway/issues/385)) ([33c8e6a](https://github.com/inference-gateway/inference-gateway/commit/33c8e6a67920bb977fc5f098ec6a02b8f70caa8e))
* **deps:** bump infer CLI v0.121.0 -> v0.121.1, infer-action v0.12.1 -> v0.13.1 ([#382](https://github.com/inference-gateway/inference-gateway/issues/382)) ([466d984](https://github.com/inference-gateway/inference-gateway/commit/466d984de1bee87f21559945fdae9b33434280db))
* **deps:** bump infer-action v0.13.1 -> v0.15.1 ([#388](https://github.com/inference-gateway/inference-gateway/issues/388)) ([b34b24f](https://github.com/inference-gateway/inference-gateway/commit/b34b24f95555fc7df918dfe6721abd4b31f8ef29))
* **deps:** bump inference-gateway/.github/.github/workflows/infer.yml ([#379](https://github.com/inference-gateway/inference-gateway/issues/379)) ([86ab75c](https://github.com/inference-gateway/inference-gateway/commit/86ab75c5017a94802ce3d90a6f59fa732dff016a))
* **examples:** clean up k8s mcp module paths and model ids ([#373](https://github.com/inference-gateway/inference-gateway/issues/373)) ([8c59904](https://github.com/inference-gateway/inference-gateway/commit/8c599044743aa1a4a8ebc765950cf1f965b72f5a))

## [0.25.2](https://github.com/inference-gateway/inference-gateway/compare/v0.25.1...v0.25.2) (2026-06-11)

### 🐛 Bug Fixes

* **examples:** correct broken links, env vars, and setup docs ([#360](https://github.com/inference-gateway/inference-gateway/issues/360)) ([b7a38ce](https://github.com/inference-gateway/inference-gateway/commit/b7a38ce16bf0d0693a2fb71eee832d79455e1585))

### 📚 Documentation

* **examples:** add docker-compose authentication example ([#366](https://github.com/inference-gateway/inference-gateway/issues/366)) ([d8f8e21](https://github.com/inference-gateway/inference-gateway/commit/d8f8e21bc60e8b1db50b668a0d0c188045b9dc0b))

### 🔧 Miscellaneous

* **deps:** bump claude-code-action v1.0.135 -> v1.0.142 ([#359](https://github.com/inference-gateway/inference-gateway/issues/359)) ([0056e75](https://github.com/inference-gateway/inference-gateway/commit/0056e753a80631daefe0b799db9cbc3838eabd97))

## [0.25.1](https://github.com/inference-gateway/inference-gateway/compare/v0.25.0...v0.25.1) (2026-06-11)

### 🐛 Bug Fixes

* route minimax through its own transformer + label it in telemetry ([#358](https://github.com/inference-gateway/inference-gateway/issues/358)) ([a52057f](https://github.com/inference-gateway/inference-gateway/commit/a52057f674e082f0694321d216a5b6e4173a2908))

## [0.25.0](https://github.com/inference-gateway/inference-gateway/compare/v0.24.6...v0.25.0) (2026-06-11)

### ✨ Features

* add MiniMax provider support ([#357](https://github.com/inference-gateway/inference-gateway/issues/357)) ([6ad0347](https://github.com/inference-gateway/inference-gateway/commit/6ad03471ed2950c8c9591ab606951b0c3115b929))
* enable vision support for moonshot provider ([#349](https://github.com/inference-gateway/inference-gateway/issues/349)) ([a0f6d7d](https://github.com/inference-gateway/inference-gateway/commit/a0f6d7d01436f3a7a0c7cd7b9bad3403df15c833))

### ♻️ Improvements

* **claude:** use default system prompt and move mcps to a runtime config ([948e641](https://github.com/inference-gateway/inference-gateway/commit/948e6415ab0c62a6584bd3e2fa25bf63c424d16a))
* **docs:** Rename Production-ready to Enterprise-ready ([47d39fa](https://github.com/inference-gateway/inference-gateway/commit/47d39fa8242900a111ed4e6e8178b0cd562e40a6))
* potential fix for code scanning alert ([#346](https://github.com/inference-gateway/inference-gateway/issues/346)) ([be20af9](https://github.com/inference-gateway/inference-gateway/commit/be20af9297982b91c807a5f210e16274ab5b1419))

### 🐛 Bug Fixes

* **ci:** Ignore Markdown files created by agents ([9d41bde](https://github.com/inference-gateway/inference-gateway/commit/9d41bde551d7fc10487a914e85bb4eca6905edff))
* **ci:** only trigger infer when actually needed ([9ea276c](https://github.com/inference-gateway/inference-gateway/commit/9ea276c1477d85301874c25bb3a04d860df945f2))

### 👷 CI

* centralize claude.yml via reusable workflow ([#320](https://github.com/inference-gateway/inference-gateway/issues/320)) ([ac0ea82](https://github.com/inference-gateway/inference-gateway/commit/ac0ea82e3e07ffcd82ededd3104fdc284b762a1b))
* centralize claude.yml via reusable workflow ([#321](https://github.com/inference-gateway/inference-gateway/issues/321)) ([7234a3b](https://github.com/inference-gateway/inference-gateway/commit/7234a3b5fbcdbd00e45b071dc90e6aeebdc2bbf3))
* centralize claude.yml via reusable workflow ([#322](https://github.com/inference-gateway/inference-gateway/issues/322)) ([2e2f493](https://github.com/inference-gateway/inference-gateway/commit/2e2f493d4695d7663c806bce8b9c8bafe66157ef))
* centralize claude.yml via reusable workflow ([#351](https://github.com/inference-gateway/inference-gateway/issues/351)) ([3155b82](https://github.com/inference-gateway/inference-gateway/commit/3155b82c6a06f84c82da8d5eba0fdb4d6dc742a2))
* centralize infer.yml + bump infer CLI and sync .infer config ([#325](https://github.com/inference-gateway/inference-gateway/issues/325)) ([7bbe1ff](https://github.com/inference-gateway/inference-gateway/commit/7bbe1ffb140651cea40eadc539437a591ac6a4ee))
* centralize infer.yml + sync .infer config ([#324](https://github.com/inference-gateway/inference-gateway/issues/324)) ([0a5be89](https://github.com/inference-gateway/inference-gateway/commit/0a5be893c2cc305f6c2f2cfdbfafc7013e6b3c7b))
* centralize infer.yml via reusable workflow ([#323](https://github.com/inference-gateway/inference-gateway/issues/323)) ([9b60c07](https://github.com/inference-gateway/inference-gateway/commit/9b60c07ee2403812456a25e8926de0b8a2621ed0))
* **claude:** Add maintainer skill ([ceda3a9](https://github.com/inference-gateway/inference-gateway/commit/ceda3a9cad0d16d1d5e16db7739e43d08cccff94))
* **claude:** download all maintainer skill assets ([7e7aa17](https://github.com/inference-gateway/inference-gateway/commit/7e7aa17667a11f7eb901da4020ddbc33eca3b44f))
* **claude:** standardize workflow + task-based branch prefix ([6c95470](https://github.com/inference-gateway/inference-gateway/commit/6c95470d871894738134cfb253fbd93d929a1fef))
* **deps:** Bump anthropics/claude-code-action in the github-actions group ([#309](https://github.com/inference-gateway/inference-gateway/issues/309)) ([9d3f2a2](https://github.com/inference-gateway/inference-gateway/commit/9d3f2a22d37b80850437476727ca6c66fa7d3866))
* **deps:** Bump claude-code-action  v1.0.132 -> v1.0.133 ([a8e9205](https://github.com/inference-gateway/inference-gateway/commit/a8e9205c4479ac7a06c31fab4d46c932e7570d7a))
* **deps:** Update Claude Code Action to version 1.0.131 ([a36f2db](https://github.com/inference-gateway/inference-gateway/commit/a36f2dba618fa73168218b502c4d01dc79d8fed0))
* **deps:** Update claude-code-action to version 1.0.130 ([1c9b867](https://github.com/inference-gateway/inference-gateway/commit/1c9b8674f6cd80cef3b29287a227a52e135a3600))
* **infer:** centralize infer.yml + bump infer CLI and sync .infer config ([#326](https://github.com/inference-gateway/inference-gateway/issues/326)) ([0770150](https://github.com/inference-gateway/inference-gateway/commit/07701506465894dee6300bbc7529232e2833ab3e))
* **infer:** centralize infer.yml + bump infer CLI and sync .infer config ([#327](https://github.com/inference-gateway/inference-gateway/issues/327)) ([320ec6b](https://github.com/inference-gateway/inference-gateway/commit/320ec6bf9fb183bc5639d77c3cdacb7734945e01))
* potential fix for code scanning alert no. 4 ([#348](https://github.com/inference-gateway/inference-gateway/issues/348)) ([0c91c91](https://github.com/inference-gateway/inference-gateway/commit/0c91c91aa2c3f4a02cc38f2a725f5cd54f3fbd14))

### 📚 Documentation

* Re-generate CLAUDE.md and AGENTS.md ([00e2ddd](https://github.com/inference-gateway/inference-gateway/commit/00e2ddda68676f9245014df806f85b05f6e89e0f))
* **readme:** add Moonshot to supported providers list ([#355](https://github.com/inference-gateway/inference-gateway/issues/355)) ([e03a875](https://github.com/inference-gateway/inference-gateway/commit/e03a87549b08cd4a91d90680e75a92bc97401a4d))
* **readme:** remove stale 'both middlewares' wording from bypass examples ([#354](https://github.com/inference-gateway/inference-gateway/issues/354)) ([dcc0bf6](https://github.com/inference-gateway/inference-gateway/commit/dcc0bf68496e445cedab484393406866f646b15f))

### 🔧 Miscellaneous

* **ci:** use max effort in claude code CI ([#316](https://github.com/inference-gateway/inference-gateway/issues/316)) ([bf1b788](https://github.com/inference-gateway/inference-gateway/commit/bf1b788b35c58765340013a4af19cbb0a119ad07))
* Delete AGENTS.md ([d2fa085](https://github.com/inference-gateway/inference-gateway/commit/d2fa0853d436322f5bb17faeea78983d534e3216))
* **dependabot:** Update golang and ubuntu version ignore rules in dependabot configuration ([2f78519](https://github.com/inference-gateway/inference-gateway/commit/2f7851984f077d31fb76d5dabe1fc9704e32eff9))
* **dependabot:** Update golang version in Dockerfiles to 1.26.2 ([700d0f4](https://github.com/inference-gateway/inference-gateway/commit/700d0f42a8af8069fcefbb8528fc207ce094616d))
* **deps:** Add codex and bump infer CLI ([18549dc](https://github.com/inference-gateway/inference-gateway/commit/18549dcdf0625ee333e00f293229160796fbd92c))
* **deps:** bump claude-code 2.1.148 -> 2.1.158 ([#329](https://github.com/inference-gateway/inference-gateway/issues/329)) ([1e9b0c0](https://github.com/inference-gateway/inference-gateway/commit/1e9b0c0eb5ee423dab0fdb98c3f51ed310df145f))
* **deps:** bump claude-code 2.1.158 -> 2.1.161 ([#344](https://github.com/inference-gateway/inference-gateway/issues/344)) ([e463684](https://github.com/inference-gateway/inference-gateway/commit/e463684008b4eb768875dc3e03d19084c5c240b4))
* **deps:** bump codex 0.133.0 -> 0.135.0 ([#337](https://github.com/inference-gateway/inference-gateway/issues/337)) ([4ad5700](https://github.com/inference-gateway/inference-gateway/commit/4ad5700473449fca3c1a05ec0f9cc489c166842d))
* **deps:** Bump github.com/oapi-codegen/runtime in the gomod group ([#308](https://github.com/inference-gateway/inference-gateway/issues/308)) ([6e78c67](https://github.com/inference-gateway/inference-gateway/commit/6e78c67fccabb80798668f84f25b46c885a1b8db))
* **deps:** bump github.com/quic-go/quic-go ([#331](https://github.com/inference-gateway/inference-gateway/issues/331)) ([68d356d](https://github.com/inference-gateway/inference-gateway/commit/68d356d99fdb693624c1497ec16d8bafc308679a))
* **deps:** bump github.com/quic-go/quic-go ([#332](https://github.com/inference-gateway/inference-gateway/issues/332)) ([b778050](https://github.com/inference-gateway/inference-gateway/commit/b778050c32330268811299c1dbf13713646fa8ca))
* **deps:** bump github.com/quic-go/quic-go ([#339](https://github.com/inference-gateway/inference-gateway/issues/339)) ([e12cd14](https://github.com/inference-gateway/inference-gateway/commit/e12cd1401d4939322837081796999152c07285dc))
* **deps:** bump github.com/quic-go/quic-go ([#343](https://github.com/inference-gateway/inference-gateway/issues/343)) ([48b10f0](https://github.com/inference-gateway/inference-gateway/commit/48b10f0d62984ad26fdaf9c6e58da6cb55e96110))
* **deps:** bump github.com/quic-go/quic-go from 0.59.0 to 0.59.1 ([#333](https://github.com/inference-gateway/inference-gateway/issues/333)) ([d5aa8ef](https://github.com/inference-gateway/inference-gateway/commit/d5aa8ef762d08f43d12d9d619b538c8a52bf3cec))
* **deps:** bump golang.org/x/text in the gomod group ([#347](https://github.com/inference-gateway/inference-gateway/issues/347)) ([f73c54c](https://github.com/inference-gateway/inference-gateway/commit/f73c54c72d5245740cccd45a93527877a4a54381))
* **deps:** bump hono in /examples/docker-compose/mcp/pizza-server ([#335](https://github.com/inference-gateway/inference-gateway/issues/335)) ([d4a24bc](https://github.com/inference-gateway/inference-gateway/commit/d4a24bceac340e9b72aa285462e3d7fb22fe44b5))
* **deps:** bump infer CLI v0.117.0 -> v0.117.1, infer-action v0.9.1 -> v0.11.1 ([#328](https://github.com/inference-gateway/inference-gateway/issues/328)) ([9efbfac](https://github.com/inference-gateway/inference-gateway/commit/9efbfac669f77e29747d7fe4c22c6090f702e269))
* **deps:** bump infer CLI v0.117.1 -> v0.119.0, infer-action v0.11.3 -> v0.11.4 ([#340](https://github.com/inference-gateway/inference-gateway/issues/340)) ([d79db20](https://github.com/inference-gateway/inference-gateway/commit/d79db20ece03502bbbc1fc4d537d663073028f67))
* **deps:** bump infer CLI v0.119.0 -> v0.120.0, infer-action v0.11.4 -> v0.11.6 ([#341](https://github.com/inference-gateway/inference-gateway/issues/341)) ([a46bada](https://github.com/inference-gateway/inference-gateway/commit/a46bada79df99323ce0fbf59e35fe31410f01e88))
* **deps:** bump infer CLI v0.120.0 -> v0.120.1, infer-action v0.11.6 -> v0.11.7 ([#342](https://github.com/inference-gateway/inference-gateway/issues/342)) ([a31a34c](https://github.com/inference-gateway/inference-gateway/commit/a31a34c6ef352491e8097f2348a879395b354b3f))
* **deps:** bump infer CLI v0.120.1 -> v0.121.0 ([#345](https://github.com/inference-gateway/inference-gateway/issues/345)) ([fd6b81a](https://github.com/inference-gateway/inference-gateway/commit/fd6b81a2efeeb5a43b443312af1e2e465d7553ee))
* **deps:** bump infer-action v0.11.1 -> v0.11.2 ([#334](https://github.com/inference-gateway/inference-gateway/issues/334)) ([459ab0e](https://github.com/inference-gateway/inference-gateway/commit/459ab0e5b2cdb9fb94552deb0154d726f7423351))
* **deps:** bump infer-action v0.11.7 -> v0.12.1 ([#350](https://github.com/inference-gateway/inference-gateway/issues/350)) ([70c8c70](https://github.com/inference-gateway/inference-gateway/commit/70c8c702ee43d56039761965afa71e31eb2d64ec))
* **deps:** bump inference-gateway/infer-action ([#319](https://github.com/inference-gateway/inference-gateway/issues/319)) ([e366120](https://github.com/inference-gateway/inference-gateway/commit/e36612089e97b4b35a38f6ff3e59a0c3ac0b3d31))
* **deps:** Bump prettier to version 3.8.3 ([e16fa37](https://github.com/inference-gateway/inference-gateway/commit/e16fa376537ef6dc2db98ddea5c2ed51cc767038))
* **deps:** bump the github-actions group with 3 updates ([#338](https://github.com/inference-gateway/inference-gateway/issues/338)) ([978e91b](https://github.com/inference-gateway/inference-gateway/commit/978e91b15b10b394c3ab48baa34b6bcfca0a509e))
* **deps:** Bump the github-actions group with 4 updates ([#313](https://github.com/inference-gateway/inference-gateway/issues/313)) ([8b97c32](https://github.com/inference-gateway/inference-gateway/commit/8b97c32ef9f7592f954db11abf15ec476d3d1918))
* **deps:** bump the gomod group with 5 updates ([#318](https://github.com/inference-gateway/inference-gateway/issues/318)) ([7f3291b](https://github.com/inference-gateway/inference-gateway/commit/7f3291b28ebb0d9c79e2781376176e501e97054c))
* **deps:** Update claude-code version to 2.1.141 and infer.flake to v0.109.11 ([b9f8959](https://github.com/inference-gateway/inference-gateway/commit/b9f8959d3355192074f6f83c72e5a0854620314b))
* **docs:** Re-generate CLAUDE.md and AGENTS.md ([f8223c6](https://github.com/inference-gateway/inference-gateway/commit/f8223c6dee28a41de8d2cfb191bcf73bb797a917))
* **examples-deps:** Bump qs in /examples/docker-compose/mcp/pizza-server ([#314](https://github.com/inference-gateway/inference-gateway/issues/314)) ([36ad5cf](https://github.com/inference-gateway/inference-gateway/commit/36ad5cf48ee5684d3f00b5b517a2e1c9e55c8db6))
* **flox:** add missing manifest.lock file ([08bd56d](https://github.com/inference-gateway/inference-gateway/commit/08bd56ddea0812db26bfe1c91d956e2a7af623af))
* **flox:** Bump dev dependecies to latest ([bdf8576](https://github.com/inference-gateway/inference-gateway/commit/bdf85765a451d8a254fc3e294fc4bfe047fdfb79))
* **flox:** Bump schema version ([7a37057](https://github.com/inference-gateway/inference-gateway/commit/7a3705769fb63aa4c59a7b3e5290b85451b22e91))
* **license:** Update license to Apache 2.0 ([edb963f](https://github.com/inference-gateway/inference-gateway/commit/edb963f6d07dac470bf7836c1629e9ce2dd3ff1a))
* Regenerate infer cli configurations ([8e7f691](https://github.com/inference-gateway/inference-gateway/commit/8e7f691508ccf1059dc052f577ece3efd27f0353))
* Remove CLAUDE.md file ([1468122](https://github.com/inference-gateway/inference-gateway/commit/1468122bc4e57b0d4d4c4e6ec412bbd57f5b3e4f))
* Replace em dashes with normal dashes ([c68967b](https://github.com/inference-gateway/inference-gateway/commit/c68967b0688cc6336217bd567212c609dad14532))
* Update allowedTools in claude.yml workflow ([33ccf22](https://github.com/inference-gateway/inference-gateway/commit/33ccf228ad9a2da036269ddeeceb099fccf92d63))

## [0.24.6](https://github.com/inference-gateway/inference-gateway/compare/v0.24.5...v0.24.6) (2026-05-21)

### 🐛 Bug Fixes

* **mcp:** Keep gateway running when all MCP servers are unreachable at startup ([#306](https://github.com/inference-gateway/inference-gateway/issues/306)) ([a10910b](https://github.com/inference-gateway/inference-gateway/commit/a10910bc92218e5cb54c7f305bbd794be1e1fe98)), closes [#304](https://github.com/inference-gateway/inference-gateway/issues/304)

### 🔧 Miscellaneous

* **deps:** Bump infer CLI to latest ([80d615c](https://github.com/inference-gateway/inference-gateway/commit/80d615cbc5ddf12308cdbafccb53969ab778fa61))

## [0.24.5](https://github.com/inference-gateway/inference-gateway/compare/v0.24.4...v0.24.5) (2026-05-20)

### 👷 CI

* **dependabot:** Add dependabot to help with dependecies upgrades ([6dbebf6](https://github.com/inference-gateway/inference-gateway/commit/6dbebf6d81ea7e03812a0da63e64274241b2d046))
* **deps:** Bump anthropics/claude-code-action ([#300](https://github.com/inference-gateway/inference-gateway/issues/300)) ([b5cd833](https://github.com/inference-gateway/inference-gateway/commit/b5cd833183aafea9040d4ed3467b8ab41e7b3558))
* **deps:** Bump anthropics/claude-code-action in the github-actions group ([#301](https://github.com/inference-gateway/inference-gateway/issues/301)) ([df4276c](https://github.com/inference-gateway/inference-gateway/commit/df4276c91e1740b32a1338b9fe8f80ff261e1cb8))
* **deps:** Update golangci-lint and task installation methods to use actions ([5c5b457](https://github.com/inference-gateway/inference-gateway/commit/5c5b4571d4c7d43f588aaebf0013a94920c30e18))

### 🔧 Miscellaneous

* **dev-deps:** Add infer to flox manifest ([4451b2c](https://github.com/inference-gateway/inference-gateway/commit/4451b2c19aa1c4ac05b86dc492df605722281eb1))
* **workflows:** Update Docker Buildx action version and remove unused dependency ([1e071e9](https://github.com/inference-gateway/inference-gateway/commit/1e071e9c7104ba79c2d2dc506ba4b134273c1041))

## [0.24.4](https://github.com/inference-gateway/inference-gateway/compare/v0.24.3...v0.24.4) (2026-05-13)

### 🔧 Miscellaneous

* **deps:** Bump SDK to v1.16.3 and refresh generated types ([#299](https://github.com/inference-gateway/inference-gateway/issues/299)) ([baa564b](https://github.com/inference-gateway/inference-gateway/commit/baa564bc5675d5d0b0cf37d1e71e76c4c6779a7b)), closes [#298](https://github.com/inference-gateway/inference-gateway/issues/298)

## [0.24.3](https://github.com/inference-gateway/inference-gateway/compare/v0.24.2...v0.24.3) (2026-05-13)

### 🐛 Bug Fixes

* **dependabot:** Replace assignees with CODEOWNERS ([f360f03](https://github.com/inference-gateway/inference-gateway/commit/f360f03c427cce3def5f39fee63e758158bc3bf0))

### 🔧 Miscellaneous

* **dependabot:** Simplify config to root gomod, docker, and github-actions ([644e958](https://github.com/inference-gateway/inference-gateway/commit/644e9582cff674a3c68fbb613e23e5abed4f425a))
* **deps:** Bump @types/node ([#287](https://github.com/inference-gateway/inference-gateway/issues/287)) ([7d7c63a](https://github.com/inference-gateway/inference-gateway/commit/7d7c63ab5fb6b933cf23d317ae9d92717e1a9a5a))
* **deps:** Bump actions/create-github-app-token ([#297](https://github.com/inference-gateway/inference-gateway/issues/297)) ([6a744de](https://github.com/inference-gateway/inference-gateway/commit/6a744de5c156ee30aacade7964c531c055ae43cc))
* **deps:** Bump fast-uri in /examples/docker-compose/mcp/pizza-server ([#288](https://github.com/inference-gateway/inference-gateway/issues/288)) ([939e56b](https://github.com/inference-gateway/inference-gateway/commit/939e56bd232d87405e1cbb13874afd6a7c2eb2df))
* **deps:** Bump github.com/coreos/go-oidc/v3 from 3.16.0 to 3.18.0 ([#295](https://github.com/inference-gateway/inference-gateway/issues/295)) ([3dee041](https://github.com/inference-gateway/inference-gateway/commit/3dee041c8da26f8b1498bad4b8788f16e17745a1))
* **deps:** Bump github.com/gin-gonic/gin from 1.11.0 to 1.12.0 ([#293](https://github.com/inference-gateway/inference-gateway/issues/293)) ([efd3852](https://github.com/inference-gateway/inference-gateway/commit/efd385258cc6a46907587ac6288e591c8f6d7757))
* **deps:** Bump github.com/metoro-io/mcp-golang from 0.16.0 to 0.16.1 ([#292](https://github.com/inference-gateway/inference-gateway/issues/292)) ([798674e](https://github.com/inference-gateway/inference-gateway/commit/798674ebfcea5b748047c8f4c5bd9c87c8916c0e))
* **deps:** Bump github.com/oapi-codegen/runtime from 1.1.2 to 1.4.0 ([#296](https://github.com/inference-gateway/inference-gateway/issues/296)) ([0cffdf0](https://github.com/inference-gateway/inference-gateway/commit/0cffdf0a2b4baa67fda9aa4f0e6b74b18f33e25d))
* **deps:** Bump go.opentelemetry.io/otel/exporters/prometheus ([#289](https://github.com/inference-gateway/inference-gateway/issues/289)) ([9879658](https://github.com/inference-gateway/inference-gateway/commit/98796582c41dc5e0c26a05854d9b48f62fe48a78))
* **deps:** Bump go.uber.org/zap in the uber group ([#291](https://github.com/inference-gateway/inference-gateway/issues/291)) ([550e25a](https://github.com/inference-gateway/inference-gateway/commit/550e25a17b157152156eae9f778e5e0f69d85f1b))
* **deps:** Bump golang.org/x/text from 0.34.0 to 0.37.0 ([#294](https://github.com/inference-gateway/inference-gateway/issues/294)) ([836a710](https://github.com/inference-gateway/inference-gateway/commit/836a710decbdfbcee9c55c32c4e8f10c4b6e3f88))
* **deps:** Bump the github-actions group with 2 updates ([#290](https://github.com/inference-gateway/inference-gateway/issues/290)) ([eb4fcc6](https://github.com/inference-gateway/inference-gateway/commit/eb4fcc647611aca88c6c4b5e8b464d6d3662f3cf))

## [0.24.2](https://github.com/inference-gateway/inference-gateway/compare/v0.24.1...v0.24.2) (2026-05-07)

### 🐛 Bug Fixes

* Remove prefix from assignees ([ceefd79](https://github.com/inference-gateway/inference-gateway/commit/ceefd795da588f85d3351e9385dd92e8a2b0264a))

### 👷 CI

* Enable display report for Claude Code action ([458dc0e](https://github.com/inference-gateway/inference-gateway/commit/458dc0e694391649dce70fe8d559a112f912f173))
* Remove obsolete /review checks from claude workflow ([#286](https://github.com/inference-gateway/inference-gateway/issues/286)) ([31f5fd0](https://github.com/inference-gateway/inference-gateway/commit/31f5fd05174ac4c1204d4bfafe9cf583f8387f27))

### 📚 Documentation

* Add Go version badge to README ([#285](https://github.com/inference-gateway/inference-gateway/issues/285)) ([1cb4a51](https://github.com/inference-gateway/inference-gateway/commit/1cb4a513f6d573bc45b74146ae726907a8c641e1))
* Improve CLAUDE.md with accurate references and pre-commit details ([#284](https://github.com/inference-gateway/inference-gateway/issues/284)) ([3bf52d5](https://github.com/inference-gateway/inference-gateway/commit/3bf52d599597ef1c784e2aa09a8a205ada5e38cf))
* Update AGENTS.md with detailed project overview and development guidance ([#283](https://github.com/inference-gateway/inference-gateway/issues/283)) ([93509a3](https://github.com/inference-gateway/inference-gateway/commit/93509a33fe8a162bd618e7d11ac82250e2242a44))

### 🔧 Miscellaneous

* **deps:** Bump @types/node ([#280](https://github.com/inference-gateway/inference-gateway/issues/280)) ([b26ba46](https://github.com/inference-gateway/inference-gateway/commit/b26ba46e5836e88aa14fb8062d506be5ce853873))
* **deps:** Bump dependencies and update infer config ([#282](https://github.com/inference-gateway/inference-gateway/issues/282)) ([55ade0e](https://github.com/inference-gateway/inference-gateway/commit/55ade0e7f847c7758218905883bb98b1905a214a))
* **deps:** Bump github.com/inference-gateway/sdk ([#281](https://github.com/inference-gateway/inference-gateway/issues/281)) ([cb9e23d](https://github.com/inference-gateway/inference-gateway/commit/cb9e23d4799610962579aa8c4b7f1af57bfcc0d2))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#279](https://github.com/inference-gateway/inference-gateway/issues/279)) ([be42ff5](https://github.com/inference-gateway/inference-gateway/commit/be42ff597498a29704d89c992309b88f8eb2a4de))
* Remove outdated issue templates for bug reports, feature requests, and refactor requests ([2b094f2](https://github.com/inference-gateway/inference-gateway/commit/2b094f2688e398a112ee0a635cdc8e64927c2f42))

## [0.24.1](https://github.com/inference-gateway/inference-gateway/compare/v0.24.0...v0.24.1) (2026-05-07)

### 👷 CI

* **deps:** Bump golangci-lint to latest ([6924c38](https://github.com/inference-gateway/inference-gateway/commit/6924c3865e90178446142eb0ac622a93421e1950))
* Update Claude Code action version and refine system prompt instructions ([3e2fae3](https://github.com/inference-gateway/inference-gateway/commit/3e2fae3dfbc50ac8b789d76ba812f339cbc8ee49))
* Update golangci-lint installation script to use the latest version and correct installation path ([d6982fa](https://github.com/inference-gateway/inference-gateway/commit/d6982fa08b8f2d236ef079d15531424d0050538f))

### 🔧 Miscellaneous

* **deps:** Bump ip-address and express-rate-limit ([#278](https://github.com/inference-gateway/inference-gateway/issues/278)) ([036ee3d](https://github.com/inference-gateway/inference-gateway/commit/036ee3d65516f990531e7b103125b0833efacb75))
* **deps:** Bump the examples-go group across 1 directory with 3 updates ([#276](https://github.com/inference-gateway/inference-gateway/issues/276)) ([85649f0](https://github.com/inference-gateway/inference-gateway/commit/85649f0a6c3a0dd478238edf0fa70cac943fdbb5))
* **deps:** Bump the examples-npm group ([#277](https://github.com/inference-gateway/inference-gateway/issues/277)) ([2c7e91d](https://github.com/inference-gateway/inference-gateway/commit/2c7e91d5addfbd34a6493e4e7048e282aa5c6148))

## [0.24.0](https://github.com/inference-gateway/inference-gateway/compare/v0.23.6...v0.24.0) (2026-04-28)

### ✨ Features

* Add Google's extra content for thought_signature passing ([#275](https://github.com/inference-gateway/inference-gateway/issues/275)) ([b31659b](https://github.com/inference-gateway/inference-gateway/commit/b31659b3d83b587077baa26f11d17d6040d4c080))

### 🐛 Bug Fixes

* **ci:** Infer workflow should be skipped when the actor was a bot ([327a86c](https://github.com/inference-gateway/inference-gateway/commit/327a86c72e463f38e7a1fe04052973abf3b37e31))

### 🔧 Miscellaneous

* **deps:** Bump all dev dependecies to latest ([#272](https://github.com/inference-gateway/inference-gateway/issues/272)) ([4280290](https://github.com/inference-gateway/inference-gateway/commit/42802908f6765d032692f9fe3790cf6c3653fbd4))
* **deps:** Bump go.opentelemetry.io/otel/sdk from 1.40.0 to 1.43.0 ([#270](https://github.com/inference-gateway/inference-gateway/issues/270)) ([9b83399](https://github.com/inference-gateway/inference-gateway/commit/9b833999d8ac13af68f4d5cde8ede27364ce1030))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#271](https://github.com/inference-gateway/inference-gateway/issues/271)) ([3910ae1](https://github.com/inference-gateway/inference-gateway/commit/3910ae1f664b5e3e38c14cd0951356b88a6109a1))
* Replace deepseek-chat with deepseek-v4-pro ([#273](https://github.com/inference-gateway/inference-gateway/issues/273)) ([cefa812](https://github.com/inference-gateway/inference-gateway/commit/cefa8127fbc8d5a787cf88dc48dbc6f65882553a))

## [0.23.6](https://github.com/inference-gateway/inference-gateway/compare/v0.23.5...v0.23.6) (2026-04-08)

### 🔧 Miscellaneous

* Bump dev dependencies and tool versions ([#266](https://github.com/inference-gateway/inference-gateway/issues/266)) ([d851119](https://github.com/inference-gateway/inference-gateway/commit/d85111908b4063b1d1ac5651f6a8d1c00ae9f426))
* **deps:** Bump @hono/node-server ([#267](https://github.com/inference-gateway/inference-gateway/issues/267)) ([ec87055](https://github.com/inference-gateway/inference-gateway/commit/ec870559658eb7adbfd66f2fd2e3fe1ffc8ad953))
* **deps:** Bump github.com/buger/jsonparser ([#262](https://github.com/inference-gateway/inference-gateway/issues/262)) ([a44fc7b](https://github.com/inference-gateway/inference-gateway/commit/a44fc7bd8084108332660f93625cfbe06933175b))
* **deps:** Bump github.com/buger/jsonparser ([#263](https://github.com/inference-gateway/inference-gateway/issues/263)) ([44dbcc3](https://github.com/inference-gateway/inference-gateway/commit/44dbcc3150d4b4bd77955feb0c49b5c354a4b03f))
* **deps:** Bump github.com/buger/jsonparser ([#264](https://github.com/inference-gateway/inference-gateway/issues/264)) ([452da2c](https://github.com/inference-gateway/inference-gateway/commit/452da2c9d14b616de4b39f08b5db22d6edc1627a))
* **deps:** Bump github.com/buger/jsonparser ([#265](https://github.com/inference-gateway/inference-gateway/issues/265)) ([a62131a](https://github.com/inference-gateway/inference-gateway/commit/a62131a646bb932b372f782d1991415f7dc36912))
* **deps:** Bump github.com/go-jose/go-jose/v4 from 4.1.3 to 4.1.4 ([#261](https://github.com/inference-gateway/inference-gateway/issues/261)) ([cd24fe2](https://github.com/inference-gateway/inference-gateway/commit/cd24fe2e2f05c6685ac2c05984351681d2445fd9))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#268](https://github.com/inference-gateway/inference-gateway/issues/268)) ([361f095](https://github.com/inference-gateway/inference-gateway/commit/361f095a176d10ad3c647d2ffe12e0d07136f45f))
* Resolve CVE in MCP examples ([#269](https://github.com/inference-gateway/inference-gateway/issues/269)) ([ef27ea9](https://github.com/inference-gateway/inference-gateway/commit/ef27ea98ff95035b7fcecb5d0a96eb72ae041fde))

## [0.23.5](https://github.com/inference-gateway/inference-gateway/compare/v0.23.4...v0.23.5) (2026-04-01)

### 🔧 Miscellaneous

* Add stale issues workflow to auto-close inactive issues ([0989d22](https://github.com/inference-gateway/inference-gateway/commit/0989d225d61f7ba414f1619f5c13058ed5033503))
* Bump CI and dev containers dependencies ([#255](https://github.com/inference-gateway/inference-gateway/issues/255)) ([aca7a05](https://github.com/inference-gateway/inference-gateway/commit/aca7a0574889e6aeea77e2bf84fe744332b5c016))
* Change assignees from 'maintainers' to 'core' ([#260](https://github.com/inference-gateway/inference-gateway/issues/260)) ([bdc1cf2](https://github.com/inference-gateway/inference-gateway/commit/bdc1cf2a4cb1c0bfbefa50e2996f982d9a5d7b65))
* **deps:** Bump claude code to 2.1.70 ([c2d8fa4](https://github.com/inference-gateway/inference-gateway/commit/c2d8fa4c1f45792eeb03c6560cf37e45629a20d4))
* **deps:** Bump express-rate-limit ([#253](https://github.com/inference-gateway/inference-gateway/issues/253)) ([d778280](https://github.com/inference-gateway/inference-gateway/commit/d7782809193126566ae05f0312b43ab64645fdd7))
* **deps:** Bump github.com/buger/jsonparser ([#258](https://github.com/inference-gateway/inference-gateway/issues/258)) ([17d0db4](https://github.com/inference-gateway/inference-gateway/commit/17d0db424f4fbe40618c4a507077ea20fec17e54))
* **deps:** Bump github.com/buger/jsonparser from 1.1.1 to 1.1.2 ([#259](https://github.com/inference-gateway/inference-gateway/issues/259)) ([936a7a8](https://github.com/inference-gateway/inference-gateway/commit/936a7a87c2c0530c378b7791353c6710c9aee7b9))
* **deps:** Bump hono ([#254](https://github.com/inference-gateway/inference-gateway/issues/254)) ([70d193f](https://github.com/inference-gateway/inference-gateway/commit/70d193f2d24f450ed4db411ef78539693197ad3a))
* **deps:** Bump the examples-go group across 1 directory with 3 updates ([#256](https://github.com/inference-gateway/inference-gateway/issues/256)) ([5535384](https://github.com/inference-gateway/inference-gateway/commit/55353844fcdd56c46fbc97136604602796af1da8))
* **deps:** Bump the examples-npm group ([#257](https://github.com/inference-gateway/inference-gateway/issues/257)) ([e9d662f](https://github.com/inference-gateway/inference-gateway/commit/e9d662f41fa13a24a8fa77633344ce59cdcfdfd3))
* Remove include scope from dependabot ([326771b](https://github.com/inference-gateway/inference-gateway/commit/326771bca52ca5ed902424c3dad91a08eab87599))

## [0.23.4](https://github.com/inference-gateway/inference-gateway/compare/v0.23.3...v0.23.4) (2026-03-05)

### 🐛 Bug Fixes

* Do not run infer agent if the comment was made by dependabot ([2ea9aa9](https://github.com/inference-gateway/inference-gateway/commit/2ea9aa9f92bb75cf1e8fad8f2721389c8021e092))

## [0.23.3](https://github.com/inference-gateway/inference-gateway/compare/v0.23.2...v0.23.3) (2026-03-05)

### ♻️ Improvements

* Remove deprecated web UI ([#233](https://github.com/inference-gateway/inference-gateway/issues/233)) ([1738332](https://github.com/inference-gateway/inference-gateway/commit/1738332230bc5092206f352f087442ae245e34db))

### 🔧 Miscellaneous

* **deps)(deps:** Bump go.opentelemetry.io/otel/sdk ([#242](https://github.com/inference-gateway/inference-gateway/issues/242)) ([5660f71](https://github.com/inference-gateway/inference-gateway/commit/5660f71fc6b455fa4e0339eae24a599dbd18f267))
* **deps:** Bump @hono/node-server ([#245](https://github.com/inference-gateway/inference-gateway/issues/245)) ([379e1b9](https://github.com/inference-gateway/inference-gateway/commit/379e1b99ce992ebeca8c335c07b7fbe377d080d2))
* **deps:** Bump @modelcontextprotocol/sdk ([#235](https://github.com/inference-gateway/inference-gateway/issues/235)) ([987087e](https://github.com/inference-gateway/inference-gateway/commit/987087e931f6a60c92aaa6ae9c733e075e83539c))
* **deps:** Bump ajv in /examples/docker-compose/mcp/pizza-server ([#240](https://github.com/inference-gateway/inference-gateway/issues/240)) ([9a24b04](https://github.com/inference-gateway/inference-gateway/commit/9a24b046ea8b660d9e583148399dc4213386f3ee))
* **deps:** bump dev tool and CI action versions ([#247](https://github.com/inference-gateway/inference-gateway/issues/247)) ([0deb374](https://github.com/inference-gateway/inference-gateway/commit/0deb37410fd0a0468d7e503baeb3aa400e08503b))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#234](https://github.com/inference-gateway/inference-gateway/issues/234)) ([ad5bd93](https://github.com/inference-gateway/inference-gateway/commit/ad5bd934cbb679a49147709e0fc5278a3bcf6c30))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#239](https://github.com/inference-gateway/inference-gateway/issues/239)) ([289f2d1](https://github.com/inference-gateway/inference-gateway/commit/289f2d14ee862663282087383939d1237e4ca667))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#241](https://github.com/inference-gateway/inference-gateway/issues/241)) ([bdfb283](https://github.com/inference-gateway/inference-gateway/commit/bdfb283c830860e2d06a052b77f01c9148dfd74b))
* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#244](https://github.com/inference-gateway/inference-gateway/issues/244)) ([cbad88f](https://github.com/inference-gateway/inference-gateway/commit/cbad88f234b75aa29d42d02319f4b76b2eb33f60))
* **deps:** Bump qs in /examples/docker-compose/mcp/pizza-server ([#238](https://github.com/inference-gateway/inference-gateway/issues/238)) ([df33864](https://github.com/inference-gateway/inference-gateway/commit/df33864f28393a009290bf491cdcdab57bdd27b9))
* **deps:** Bump the examples-go group across 7 directories with 5 updates ([#250](https://github.com/inference-gateway/inference-gateway/issues/250)) ([11f16ec](https://github.com/inference-gateway/inference-gateway/commit/11f16ecf9d3691ff396cefec89011c641d19d96d))
* **deps:** Bump the examples-npm group ([#249](https://github.com/inference-gateway/inference-gateway/issues/249)) ([42ae2f5](https://github.com/inference-gateway/inference-gateway/commit/42ae2f55734f6b523a6ba611ae114e7bc87976b2))
* **deps:** Reduce dependabot noise for examples dependencies ([#248](https://github.com/inference-gateway/inference-gateway/issues/248)) ([0611eaa](https://github.com/inference-gateway/inference-gateway/commit/0611eaa42e77fcad3a72b65441a0734589e404ad))

## [0.23.2](https://github.com/inference-gateway/inference-gateway/compare/v0.23.1...v0.23.2) (2026-01-23)

### 🐛 Bug Fixes

* **examples:** Add missing ghcr.io prefix to oci images ([02a84b8](https://github.com/inference-gateway/inference-gateway/commit/02a84b89680744534aa37c705f941bbd84b56869))

## [0.23.1](https://github.com/inference-gateway/inference-gateway/compare/v0.23.0...v0.23.1) (2026-01-23)

### ♻️ Improvements

* Replace interface{} with any and add multimodal type support ([#232](https://github.com/inference-gateway/inference-gateway/issues/232)) ([bfae43d](https://github.com/inference-gateway/inference-gateway/commit/bfae43d3903ae0f1f542aab6fb563fecb0f976e6))

## [0.23.0](https://github.com/inference-gateway/inference-gateway/compare/v0.22.10...v0.23.0) (2026-01-22)

### ✨ Features

* **providers:** Add Moonshot AI provider ([#225](https://github.com/inference-gateway/inference-gateway/issues/225)) ([43e5816](https://github.com/inference-gateway/inference-gateway/commit/43e5816051ba15e79f54d16b610a08275dde267f))

### 🔧 Miscellaneous

* **deps:** Bump hono in /examples/docker-compose/mcp/pizza-server ([#228](https://github.com/inference-gateway/inference-gateway/issues/228)) ([16200aa](https://github.com/inference-gateway/inference-gateway/commit/16200aa19504d2a086ff81e5fd53b73748acac99))

## [0.22.10](https://github.com/inference-gateway/inference-gateway/compare/v0.22.9...v0.22.10) (2026-01-07)

### 🐛 Bug Fixes

* **deps:** Update qs to 6.14.1 to resolve security vulnerability ([6f67514](https://github.com/inference-gateway/inference-gateway/commit/6f675146d87f03734e70f5696f17854ee8b6fad0))

### 🔧 Miscellaneous

* **deps:** Bump @modelcontextprotocol/sdk ([#226](https://github.com/inference-gateway/inference-gateway/issues/226)) ([e0802fd](https://github.com/inference-gateway/inference-gateway/commit/e0802fd70e5445a51e9ab56f9ea1bb4daedca6da))
* **deps:** Update infer CLI - update config and add shortcut files ([7dd101b](https://github.com/inference-gateway/inference-gateway/commit/7dd101b0613748df97e347c4e29d87932497adc2))
* Update dependency versions ([#227](https://github.com/inference-gateway/inference-gateway/issues/227)) ([b570fec](https://github.com/inference-gateway/inference-gateway/commit/b570feccafcdd0f71e6e3cb855ed796b1317dc13))

## [0.22.9](https://github.com/inference-gateway/inference-gateway/compare/v0.22.8...v0.22.9) (2025-12-14)

### 🐛 Bug Fixes

* **install:** Prefix the path with the INSTALL_DIR variable ([78ed26b](https://github.com/inference-gateway/inference-gateway/commit/78ed26bd5279ed629e9ca18dad7e96bdbd8d2496))

## [0.22.8](https://github.com/inference-gateway/inference-gateway/compare/v0.22.7...v0.22.8) (2025-12-12)

### ♻️ Improvements

* Gracefully handle images sent to non-vision models ([#223](https://github.com/inference-gateway/inference-gateway/issues/223)) ([06fb970](https://github.com/inference-gateway/inference-gateway/commit/06fb970c48563e74f954786adc1c6dc941d5f34f))

### 👷 CI

* Setup infer workflow ([#222](https://github.com/inference-gateway/inference-gateway/issues/222)) ([2c235be](https://github.com/inference-gateway/inference-gateway/commit/2c235be1645c0e2330860b1d008c925d3c3dc2a2))

### 🔧 Miscellaneous

* **deps:** Bump claude code to its latest for development ([9c4a7ee](https://github.com/inference-gateway/inference-gateway/commit/9c4a7eec0315ed7294147752d0bce36f4246358b))

## [0.22.7](https://github.com/inference-gateway/inference-gateway/compare/v0.22.6...v0.22.7) (2025-12-11)

### 📚 Documentation

* Add AGENTS.md for AI agent guidance ([91c2131](https://github.com/inference-gateway/inference-gateway/commit/91c2131a64b93066e1d692947c538b3a13903df6))

### 🔧 Miscellaneous

* **deps:** Bump infer CLI version to its latest ([df3f040](https://github.com/inference-gateway/inference-gateway/commit/df3f04069df85cefcaa9ec8a544c4803f15951d2))
* **deps:** Bump semantic-release to its latest version ([a3405b5](https://github.com/inference-gateway/inference-gateway/commit/a3405b50a8a9d9bb7d6c830c3da16c012051a452))

## [0.22.6](https://github.com/inference-gateway/inference-gateway/compare/v0.22.5...v0.22.6) (2025-12-11)

### 🔧 Miscellaneous

* **deps:** Bump github.com/quic-go/quic-go from 0.54.1 to 0.57.0 ([#221](https://github.com/inference-gateway/inference-gateway/issues/221)) ([af3fbb5](https://github.com/inference-gateway/inference-gateway/commit/af3fbb5be02170aac6a5130f67c451dbb172894e))
* **deps:** Bump github.com/quic-go/quic-go from 0.54.1 to 0.57.0 in /examples/*/mcp/* ([#220](https://github.com/inference-gateway/inference-gateway/issues/220)) ([591a7f0](https://github.com/inference-gateway/inference-gateway/commit/591a7f0bd5771d9dec66b2cc2d2d83de9260281b))

## [0.22.5](https://github.com/inference-gateway/inference-gateway/compare/v0.22.4...v0.22.5) (2025-12-04)

### 🐛 Bug Fixes

* **docs:** Remove v prefix ([135b3b6](https://github.com/inference-gateway/inference-gateway/commit/135b3b6e274db1208dbca35f3d93bf47a0c98f09))

## [0.22.4](https://github.com/inference-gateway/inference-gateway/compare/v0.22.3...v0.22.4) (2025-12-04)

### 📚 Documentation

* Move installation right after the overview section ([a3fda4a](https://github.com/inference-gateway/inference-gateway/commit/a3fda4a0ac3675d510d71935e68d6967335dd3a6))

### 🔧 Miscellaneous

* Add markdownlint and improve docs ([#218](https://github.com/inference-gateway/inference-gateway/issues/218)) ([f351330](https://github.com/inference-gateway/inference-gateway/commit/f35133090388218bbf50405c42ec7fb2d549cf29))

## [0.22.3](https://github.com/inference-gateway/inference-gateway/compare/v0.22.2...v0.22.3) (2025-12-04)

### ♻️ Improvements

* Propagate the actual error from the provider to the client ([e3a9feb](https://github.com/inference-gateway/inference-gateway/commit/e3a9febd6c889a6325e0e4d2f02ee30a53e1c6cb))

### 🔧 Miscellaneous

* **deps:** Bump golang.org/x/crypto from 0.40.0 to 0.45.0 in the examples ([b475adf](https://github.com/inference-gateway/inference-gateway/commit/b475adf99b897c8a2c50ce247cbf99c3666d60c6))
* **deps:** Update overall dependecies ([42737ed](https://github.com/inference-gateway/inference-gateway/commit/42737ed2fc9898ad27614a189b9a33ca1ada00a4))
* **style:** Run task format ([e966e07](https://github.com/inference-gateway/inference-gateway/commit/e966e07f00cad71cf9038245278d24e89fe2d1ac))

### 🔨 Miscellaneous

* **deps:** Bump @modelcontextprotocol/sdk ([#215](https://github.com/inference-gateway/inference-gateway/issues/215)) ([839953b](https://github.com/inference-gateway/inference-gateway/commit/839953bd59f57c2997723751fea9cab91a5d0886))
* **deps:** Bump express in /examples/docker-compose/mcp/pizza-server ([#214](https://github.com/inference-gateway/inference-gateway/issues/214)) ([a81dba7](https://github.com/inference-gateway/inference-gateway/commit/a81dba71638566c95c1b3fe2b6edb58846a3bb5e))
* **deps:** Bump golang.org/x/crypto ([#216](https://github.com/inference-gateway/inference-gateway/issues/216)) ([1a89da5](https://github.com/inference-gateway/inference-gateway/commit/1a89da564754993a363d97e8e76a2ef3aa3c828f))

## [0.22.2](https://github.com/inference-gateway/inference-gateway/compare/v0.22.1...v0.22.2) (2025-11-29)

### ♻️ Improvements

* **providers:** Improve Claude 4 vision model detection ([#213](https://github.com/inference-gateway/inference-gateway/issues/213)) ([6a64730](https://github.com/inference-gateway/inference-gateway/commit/6a647300afde31e1933838d5f7a24df547552917))

## [0.22.1](https://github.com/inference-gateway/inference-gateway/compare/v0.22.0...v0.22.1) (2025-11-29)

### ♻️ Improvements

* **providers:** Improve vision model detection ([#212](https://github.com/inference-gateway/inference-gateway/issues/212)) ([cc2b619](https://github.com/inference-gateway/inference-gateway/commit/cc2b61931763ce77a99fdcd9dcf001d78b444630))

### 🔨 Miscellaneous

* **deps:** Bump golang.org/x/crypto ([#210](https://github.com/inference-gateway/inference-gateway/issues/210)) ([698b2dd](https://github.com/inference-gateway/inference-gateway/commit/698b2dd31e86f5de0accf3902f26ef3b2c7bc435))
* **deps:** Bump golang.org/x/crypto ([#211](https://github.com/inference-gateway/inference-gateway/issues/211)) ([b50fe2a](https://github.com/inference-gateway/inference-gateway/commit/b50fe2afb8d40b5b0932bde4ff943aec5bb58387))

## [0.22.0](https://github.com/inference-gateway/inference-gateway/compare/v0.21.0...v0.22.0) (2025-11-21)

### ✨ Features

* **config:** Add DISALLOWED_MODELS configuration option ([#209](https://github.com/inference-gateway/inference-gateway/issues/209)) ([189a57a](https://github.com/inference-gateway/inference-gateway/commit/189a57ade8c74a009ed02849f5c2675661d4c30a)), closes [#208](https://github.com/inference-gateway/inference-gateway/issues/208)

### 🐛 Bug Fixes

* **providers:** Add Ollama Cloud to stream_options exception list ([#207](https://github.com/inference-gateway/inference-gateway/issues/207)) ([52e8017](https://github.com/inference-gateway/inference-gateway/commit/52e8017cfa841769bbff2284cfa12f43a4c8760c)), closes [#206](https://github.com/inference-gateway/inference-gateway/issues/206)

### 🔧 Miscellaneous

* Fix response example in oas ([84f14b4](https://github.com/inference-gateway/inference-gateway/commit/84f14b48ffa94e83cb3dd2369f36eb8e3f7d8c76))

## [0.21.0](https://github.com/inference-gateway/inference-gateway/compare/v0.20.2...v0.21.0) (2025-11-20)

### ✨ Features

* **providers:** Add support for Ollama Cloud provider ([#205](https://github.com/inference-gateway/inference-gateway/issues/205)) ([bd6cf2d](https://github.com/inference-gateway/inference-gateway/commit/bd6cf2d8a4cd0105a752bd8416791ace8e4bc8db)), closes [#204](https://github.com/inference-gateway/inference-gateway/issues/204)

### 🔧 Miscellaneous

* **ci:** Update Claude Code workflow configuration ([#199](https://github.com/inference-gateway/inference-gateway/issues/199)) ([0078170](https://github.com/inference-gateway/inference-gateway/commit/0078170b729e266de26765885056ccb874e83ad8))
* **deps:** bump golang.org/x/crypto from 0.43.0 to 0.45.0 ([#203](https://github.com/inference-gateway/inference-gateway/issues/203)) ([a98c247](https://github.com/inference-gateway/inference-gateway/commit/a98c247f0d7793e58deb1e1e832307e0c36c6412))
* Exclude install.sh from language statistics ([5b12105](https://github.com/inference-gateway/inference-gateway/commit/5b121056fd02c314cabb076152ec0e30d3667961))

### 🔨 Miscellaneous

* **deps:** bump golang.org/x/crypto ([#202](https://github.com/inference-gateway/inference-gateway/issues/202)) ([67f2752](https://github.com/inference-gateway/inference-gateway/commit/67f2752d806837ee379c8fa9d404f1530b05a561))

## [0.20.2](https://github.com/inference-gateway/inference-gateway/compare/v0.20.1...v0.20.2) (2025-11-17)

### 📚 Documentation

* **readme:** Add installation guide and version/help flags ([#198](https://github.com/inference-gateway/inference-gateway/issues/198)) ([8d03fd5](https://github.com/inference-gateway/inference-gateway/commit/8d03fd5efcffdaff90529cfcfca0fe697291fa19))

## [0.20.1](https://github.com/inference-gateway/inference-gateway/compare/v0.20.0...v0.20.1) (2025-11-15)

### ♻️ Improvements

* **config:** Add missing fields to startup debug log ([#197](https://github.com/inference-gateway/inference-gateway/issues/197)) ([354cdc7](https://github.com/inference-gateway/inference-gateway/commit/354cdc71e0dd41c1a9a0d32e479064d531981f2b))

## [0.20.0](https://github.com/inference-gateway/inference-gateway/compare/v0.19.8...v0.20.0) (2025-11-15)

### ✨ Features

* **api:** Add multimodal image content support to Chat Completion API ([#177](https://github.com/inference-gateway/inference-gateway/issues/177)) ([6882aa2](https://github.com/inference-gateway/inference-gateway/commit/6882aa2113954e7205b358dc73d450446f98eb4c)), closes [#176](https://github.com/inference-gateway/inference-gateway/issues/176)

### 🔧 Miscellaneous

* Add missing annotations for multi-arch builds in GoReleaser config ([#196](https://github.com/inference-gateway/inference-gateway/issues/196)) ([945d200](https://github.com/inference-gateway/inference-gateway/commit/945d200d9fe139725566ee32a56eddbb1c459266))

## [0.19.8](https://github.com/inference-gateway/inference-gateway/compare/v0.19.7...v0.19.8) (2025-11-15)

### 🔧 Miscellaneous

* **ci:** Add Docker image description label to GoReleaser config ([#194](https://github.com/inference-gateway/inference-gateway/issues/194)) ([61733d4](https://github.com/inference-gateway/inference-gateway/commit/61733d4627da295617aac0ee7968b9ec00d69225))
* **ci:** Improve GoReleaser configuration for reproducibility and OCI compliance ([#195](https://github.com/inference-gateway/inference-gateway/issues/195)) ([5be4819](https://github.com/inference-gateway/inference-gateway/commit/5be481903661578adde58ff8da0958d3a571323d))

## [0.19.7](https://github.com/inference-gateway/inference-gateway/compare/v0.19.6...v0.19.7) (2025-11-15)

### 🔧 Miscellaneous

* **ci:** Migrate GoReleaser to dockers_v2 format ([#193](https://github.com/inference-gateway/inference-gateway/issues/193)) ([a491149](https://github.com/inference-gateway/inference-gateway/commit/a4911498bcb19f711035a5708f671a86151f4a89)), closes [#192](https://github.com/inference-gateway/inference-gateway/issues/192)

## [0.19.6](https://github.com/inference-gateway/inference-gateway/compare/v0.19.5...v0.19.6) (2025-11-15)

### 🔧 Miscellaneous

* **docs:** Update Kubernetes examples to use k3s v1.34.1 and ingress-nginx v4.14.0 ([#191](https://github.com/inference-gateway/inference-gateway/issues/191)) ([65a1d53](https://github.com/inference-gateway/inference-gateway/commit/65a1d53e51e2d5d8fa0103de27412d79e14ad944))

## [0.19.5](https://github.com/inference-gateway/inference-gateway/compare/v0.19.4...v0.19.5) (2025-11-15)

### 🔧 Miscellaneous

* **deps:** Update cosign-installer to v4.0.0 in artifacts workflow ([#190](https://github.com/inference-gateway/inference-gateway/issues/190)) ([fae964c](https://github.com/inference-gateway/inference-gateway/commit/fae964c6b5a811d3523337f416160bb61552d796))

## [0.19.4](https://github.com/inference-gateway/inference-gateway/compare/v0.19.3...v0.19.4) (2025-11-15)

### 🔧 Miscellaneous

* **deps:** Update dependencies and delete claude code review workflow ([#186](https://github.com/inference-gateway/inference-gateway/issues/186)) ([184ed0d](https://github.com/inference-gateway/inference-gateway/commit/184ed0d91370365d51a0c322106e02c09c40ac3a))
* **deps:** Update quic-go dependency to v0.54.1 across all modules ([#189](https://github.com/inference-gateway/inference-gateway/issues/189)) ([58c157c](https://github.com/inference-gateway/inference-gateway/commit/58c157c46dde74a211e8f1ec5b0cbfb15751bbf4))

## [0.19.3](https://github.com/inference-gateway/inference-gateway/compare/v0.19.2...v0.19.3) (2025-09-29)

### ♻️ Improvements

* **a2a:** Remove A2A middleware and all related components ([#183](https://github.com/inference-gateway/inference-gateway/issues/183)) ([a32c7e4](https://github.com/inference-gateway/inference-gateway/commit/a32c7e4a08eae01868b645dc93521130db79de17))

### 🐛 Bug Fixes

* **a2a:** Prevent gateway crash when A2A agents fail to initialize ([#179](https://github.com/inference-gateway/inference-gateway/issues/179)) ([c44a211](https://github.com/inference-gateway/inference-gateway/commit/c44a211908c6078cbb1cfd41e983b6ff473c46bc)), closes [#178](https://github.com/inference-gateway/inference-gateway/issues/178)

### 🔧 Miscellaneous

* **flox:** Add claude-code package with version 1.0.65 ([594573a](https://github.com/inference-gateway/inference-gateway/commit/594573a5a1befe04098d5da9eb559873e9e454a6))

## [0.19.2](https://github.com/inference-gateway/inference-gateway/compare/v0.19.1...v0.19.2) (2025-09-02)

### 🐛 Bug Fixes

* **a2a:** Improve handleStreamingTaskSubmission to process text parts ([#180](https://github.com/inference-gateway/inference-gateway/issues/180)) ([a02db25](https://github.com/inference-gateway/inference-gateway/commit/a02db2597eae918fc60911d92bd9def02f84d4f4))

### 🔧 Miscellaneous

* **cli:** Set owner to 'inference-gateway' in config.yaml ([3b1d35e](https://github.com/inference-gateway/inference-gateway/commit/3b1d35e7d0dc636b424f0c794fec02ffec6bf4c0))
* **config:** Update protected paths to include all env files ([83d1c2a](https://github.com/inference-gateway/inference-gateway/commit/83d1c2a6faee455e9a89ac5a1d1ccab374b75b41))

## [0.19.2-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.19.2-rc.1...v0.19.2-rc.2) (2025-08-29)

### 🐛 Bug Fixes

* **a2a:** Improve handleStreamingTaskSubmission to support both SSE and raw JSON formats for event parsing ([26dd6e5](https://github.com/inference-gateway/inference-gateway/commit/26dd6e5a65bcba1abb31678ca27958ffb68bd969))

## [0.19.2-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.19.1...v0.19.2-rc.1) (2025-08-29)

### 🐛 Bug Fixes

* **a2a:** Improve handleStreamingTaskSubmission to process text parts from task status updates ([2ea7276](https://github.com/inference-gateway/inference-gateway/commit/2ea72761f07cd95bf0de63f095b7bbc124ab592d))

### 🔧 Miscellaneous

* **cli:** Set owner to 'inference-gateway' in config.yaml ([3b1d35e](https://github.com/inference-gateway/inference-gateway/commit/3b1d35e7d0dc636b424f0c794fec02ffec6bf4c0))
* **config:** Update protected paths to include all env files ([83d1c2a](https://github.com/inference-gateway/inference-gateway/commit/83d1c2a6faee455e9a89ac5a1d1ccab374b75b41))

## [0.19.1](https://github.com/inference-gateway/inference-gateway/compare/v0.19.0...v0.19.1) (2025-08-23)

### 👷 CI

* Update golangci-lint installation script to version v2.4.0 in CI workflows ([5f00ebe](https://github.com/inference-gateway/inference-gateway/commit/5f00ebecfb2f04ab5fc4afd415e6a814a143408f))

### 📚 Documentation

* Add Google models to REST endpoints documentation ([658aaf9](https://github.com/inference-gateway/inference-gateway/commit/658aaf9734ce78a3dcf92644cf5c5c6433eee9cd))
* Improve README with CLI Tool section and installation instructions ([6d081a0](https://github.com/inference-gateway/inference-gateway/commit/6d081a0d66be82441962125b9e422426e4fa8aff))
* Update Google and Mistral links in metrics section ([f41c475](https://github.com/inference-gateway/inference-gateway/commit/f41c4759b47bc7afe7f0269e87e70d6f0ddf68fc))

### 🔧 Miscellaneous

* **cli:** Enable optimization and adjust parameters in config.yaml ([b5f3f59](https://github.com/inference-gateway/inference-gateway/commit/b5f3f597695ba6b5cb1931dc5c70dab709e27482))
* Update golangci-lint version and installation method in dev container ([8c4a4fd](https://github.com/inference-gateway/inference-gateway/commit/8c4a4fd635fd1a59cd084c2facfc4e442bd6a504))
* Update GoReleaser version to v2.11.2 in Dockerfile ([89ddec1](https://github.com/inference-gateway/inference-gateway/commit/89ddec167500923af977b88e96827553d4221d24))
* Update TASK_VERSION to v3.44.1 in dev container ([03eff9d](https://github.com/inference-gateway/inference-gateway/commit/03eff9d44126f41f63f24da1c2ca2f1aa3e5784f))

### 🔨 Miscellaneous

* Add Flox for development environment ([#175](https://github.com/inference-gateway/inference-gateway/issues/175)) ([2b306c3](https://github.com/inference-gateway/inference-gateway/commit/2b306c3b3c25f3cc9e62b3c71f880ab907f04032))
* Improve dev container caching and add Inference Gateway CLI ([d09691d](https://github.com/inference-gateway/inference-gateway/commit/d09691dd9a14fc7f842569d47637058290ba9b54))

## [0.19.0](https://github.com/inference-gateway/inference-gateway/compare/v0.18.0...v0.19.0) (2025-08-07)

### ✨ Features

* **providers:** Add Mistral AI as a provider ([#173](https://github.com/inference-gateway/inference-gateway/issues/173)) ([65d46dd](https://github.com/inference-gateway/inference-gateway/commit/65d46dd8971043dce320e21da7d3abe4c7062509))

## [0.18.0](https://github.com/inference-gateway/inference-gateway/compare/v0.17.2...v0.18.0) (2025-08-02)

### ✨ Features

* **debug:** Improve debug logging for better development experience ([#171](https://github.com/inference-gateway/inference-gateway/issues/171)) ([4bb1a47](https://github.com/inference-gateway/inference-gateway/commit/4bb1a47f056151c3d32e2fa632c2500a7b37d46f))

### 🔧 Miscellaneous

* Update inference-gateway image to version 0.17.2 ([a54adb4](https://github.com/inference-gateway/inference-gateway/commit/a54adb4295a352b7345df13db3ccc9b9caabe721))

## [0.17.2](https://github.com/inference-gateway/inference-gateway/compare/v0.17.1...v0.17.2) (2025-08-01)

### ♻️ Improvements

* **a2a:** Refactor service discovery to use Agent CRDs instead of A2A ([#169](https://github.com/inference-gateway/inference-gateway/issues/169)) ([d827be7](https://github.com/inference-gateway/inference-gateway/commit/d827be79afe39e10ee80a5c77276ced86b1286ed)), closes [#168](https://github.com/inference-gateway/inference-gateway/issues/168)

### 🔧 Miscellaneous

* Adjust the issues templates ([de3b255](https://github.com/inference-gateway/inference-gateway/commit/de3b25501c946b2ee595b316b453c68c8744c35d))

## [0.17.1](https://github.com/inference-gateway/inference-gateway/compare/v0.17.0...v0.17.1) (2025-07-30)

### ♻️ Improvements

* Update import paths from a2a to adk for consistency ([#167](https://github.com/inference-gateway/inference-gateway/issues/167)) ([99f57ed](https://github.com/inference-gateway/inference-gateway/commit/99f57ed6c66d627bc0bf01ce31747ea4a41030a9))

## [0.17.0](https://github.com/inference-gateway/inference-gateway/compare/v0.16.1...v0.17.0) (2025-07-29)

### ✨ Features

* **a2a:** Add Kubernetes service discovery for A2A agents ([#166](https://github.com/inference-gateway/inference-gateway/issues/166)) ([9be30ff](https://github.com/inference-gateway/inference-gateway/commit/9be30ff8c4a22fa26c4aef9bd00579e3cbb9b44a)), closes [#142](https://github.com/inference-gateway/inference-gateway/issues/142)

### 📚 Documentation

* Add a section to ensure this project remains independent and truly Open Source ([b970d8a](https://github.com/inference-gateway/inference-gateway/commit/b970d8ad47beb1a05aa40a0849bbeffb9e8e6ba4))

## [0.16.1](https://github.com/inference-gateway/inference-gateway/compare/v0.16.0...v0.16.1) (2025-07-26)

### ♻️ Improvements

* **workflow:** Remove security-events permission and scan_containers job ([ff0f482](https://github.com/inference-gateway/inference-gateway/commit/ff0f482feaf143ebfe8da036acdde9f948f3e5e2))

### 🔧 Miscellaneous

* **deps:** Add Dependabot configuration for gomod, docker, and GitHub Actions ([48d368a](https://github.com/inference-gateway/inference-gateway/commit/48d368a3292f97234cf34af72eee7f4aa2649ee0))
* **mcp:** Enhance MCP configuration with retry and health check options ([dedb7fd](https://github.com/inference-gateway/inference-gateway/commit/dedb7fd186045d08e62088dc66d585079fb801fb))

## [0.16.0](https://github.com/inference-gateway/inference-gateway/compare/v0.15.1...v0.16.0) (2025-07-26)

### ✨ Features

* **mcp:** Add health checks and retry mechanisms ([#165](https://github.com/inference-gateway/inference-gateway/issues/165)) ([f1ce6af](https://github.com/inference-gateway/inference-gateway/commit/f1ce6af42a04cb6cc450702873862db17e509b3d)), closes [#164](https://github.com/inference-gateway/inference-gateway/issues/164)

### 👷 CI

* Change permissions for Claude Code Review workflow to read-only for contents ([88a9822](https://github.com/inference-gateway/inference-gateway/commit/88a9822206343c8f91c19520f28e0f4723b54dfe))

## [0.15.1](https://github.com/inference-gateway/inference-gateway/compare/v0.15.0...v0.15.1) (2025-07-26)

### ♻️ Improvements

* Download the latest A2A schema and generate new Go types ([#163](https://github.com/inference-gateway/inference-gateway/issues/163)) ([3c88346](https://github.com/inference-gateway/inference-gateway/commit/3c88346610b625f0858babf5e30bbde533aea7a6))
* Run mcp:schema:download to fetch the latest schema changes and update the code ([#162](https://github.com/inference-gateway/inference-gateway/issues/162)) ([7082068](https://github.com/inference-gateway/inference-gateway/commit/70820683371f7a91860143a116da8d62e2856f41))

### 📚 Documentation

* Add Google to the list of supported providers ([9bc07ba](https://github.com/inference-gateway/inference-gateway/commit/9bc07ba9d0b6ffdef149c82b7682d0a18ebe1787))
* Improve TOC ([13161e2](https://github.com/inference-gateway/inference-gateway/commit/13161e277c4f8880850dc6a360d3a298c67892d7))

### 🔧 Miscellaneous

* Add .prettierrc for consistent single quote style ([8c7dd57](https://github.com/inference-gateway/inference-gateway/commit/8c7dd57eddd1cc3330df36b13a66d990d0a74a8e))
* Update OpenAPI related styling ([be2ce52](https://github.com/inference-gateway/inference-gateway/commit/be2ce52061f8c6649c5ded65d46441257e39cbdb))
* Update task commands for MCP and A2A schema downloads to use new format ([f3ebcb9](https://github.com/inference-gateway/inference-gateway/commit/f3ebcb995de0d04392ae089128a6b4db5261a527))
* Update YAML example in README for consistent single quote style ([d61b18b](https://github.com/inference-gateway/inference-gateway/commit/d61b18be95934e9fa29816547588c219e4b00d68))

### 🎨 Miscellaneous

* Add code formatting step to pre-commit checks ([17964be](https://github.com/inference-gateway/inference-gateway/commit/17964be3daab6c1f9e071353beb7586b90a27cad))

## [0.15.0](https://github.com/inference-gateway/inference-gateway/compare/v0.14.1...v0.15.0) (2025-07-26)

### ✨ Features

* **providers:** Add Google OpenAI-compatible API provider ([#161](https://github.com/inference-gateway/inference-gateway/issues/161)) ([d367fe9](https://github.com/inference-gateway/inference-gateway/commit/d367fe924091291a62013bbe5e1cd3d83a4a6082)), closes [#146](https://github.com/inference-gateway/inference-gateway/issues/146)

### ♻️ Improvements

* **auth:** Rename authentication configuration variables to use AUTH_ prefix ([b960377](https://github.com/inference-gateway/inference-gateway/commit/b9603775bed5f478db783a73638260daba07c46d))

### 🔨 Miscellaneous

* **pre-commit:** Add pre-commit hooks for code quality checks ([#160](https://github.com/inference-gateway/inference-gateway/issues/160)) ([bf011af](https://github.com/inference-gateway/inference-gateway/commit/bf011af2eeec602c1c0a7c0f05fb20ee2480215b))

## [0.14.1](https://github.com/inference-gateway/inference-gateway/compare/v0.14.0...v0.14.1) (2025-07-25)

### ♻️ Improvements

* **config:** Refactor authentication config to use AUTH_ prefix ([#159](https://github.com/inference-gateway/inference-gateway/issues/159)) ([c97bdd1](https://github.com/inference-gateway/inference-gateway/commit/c97bdd15a14f067a5d46eb501dabc22e3f816cb6))
* **docs:** Remove outdated section on function/tool call metrics from README ([9ec242c](https://github.com/inference-gateway/inference-gateway/commit/9ec242c4a26c016a1a694654729375bfec74c5bc))

### 🔧 Miscellaneous

* Update inference-gateway version to 0.14.0 in Taskfiles and README ([ea4c25e](https://github.com/inference-gateway/inference-gateway/commit/ea4c25e7a382ac0f0d1d2410dfb569ea7bafadef))

## [0.14.0](https://github.com/inference-gateway/inference-gateway/compare/v0.13.0...v0.14.0) (2025-07-25)

### ✨ Features

* **config:** Add configurable TELEMETRY_METRICS_PORT setting ([#152](https://github.com/inference-gateway/inference-gateway/issues/152)) ([daa066e](https://github.com/inference-gateway/inference-gateway/commit/daa066e08e45c5e17a61319e0fcf3724ddf79259)), closes [#151](https://github.com/inference-gateway/inference-gateway/issues/151)
* **mcp:** Add "mcp_" prefix to MCP tools for better classification ([#157](https://github.com/inference-gateway/inference-gateway/issues/157)) ([1bbab6d](https://github.com/inference-gateway/inference-gateway/commit/1bbab6d310005532cb2744eb8b61f54c281d47ff)), closes [#155](https://github.com/inference-gateway/inference-gateway/issues/155)
* **metrics:** Add more function/tool call metrics ([#148](https://github.com/inference-gateway/inference-gateway/issues/148)) ([98ea636](https://github.com/inference-gateway/inference-gateway/commit/98ea6369c96f982e60fd9c8c18cdb0b1dc946dd3))

### ♻️ Improvements

* **A2A:** Refactor tool names to use consistent a2a_ prefix ([#150](https://github.com/inference-gateway/inference-gateway/issues/150)) ([bb0738e](https://github.com/inference-gateway/inference-gateway/commit/bb0738e13c2b90d41f57445a16392b925b006b23)), closes [#147](https://github.com/inference-gateway/inference-gateway/issues/147)
* **config:** Rename ENABLE_TELEMETRY to TELEMETRY_ENABLE ([#154](https://github.com/inference-gateway/inference-gateway/issues/154)) ([92c27f8](https://github.com/inference-gateway/inference-gateway/commit/92c27f898372199df5d3651eca32dc0dea99f535)), closes [#153](https://github.com/inference-gateway/inference-gateway/issues/153)

### 📚 Documentation

* Update README to clarify middleware toggling and enhance flow diagram ([#145](https://github.com/inference-gateway/inference-gateway/issues/145)) ([9479086](https://github.com/inference-gateway/inference-gateway/commit/947908654913f55eb871f0d07365f03bf934547f))

## [0.13.0](https://github.com/inference-gateway/inference-gateway/compare/v0.12.0...v0.13.0) (2025-07-25)

### ✨ Features

* **a2a:** Implement retry mechanism for agent connections ([#140](https://github.com/inference-gateway/inference-gateway/issues/140)) ([54033e8](https://github.com/inference-gateway/inference-gateway/commit/54033e8ef4a5489bb6212b715e7f34a7e1d3931a)), closes [#139](https://github.com/inference-gateway/inference-gateway/issues/139)
* Implement A2A agent status polling with background health checks ([#136](https://github.com/inference-gateway/inference-gateway/issues/136)) ([1b49a06](https://github.com/inference-gateway/inference-gateway/commit/1b49a06bc10f54f7d91cefe1a6643643c9e5d402)), closes [#135](https://github.com/inference-gateway/inference-gateway/issues/135)

### ♻️ Improvements

* **codegen:** Refactor code generation to automate provider onboarding ([#144](https://github.com/inference-gateway/inference-gateway/issues/144)) ([3a97396](https://github.com/inference-gateway/inference-gateway/commit/3a9739672ab8da1702cbfcaadebe1082b1b39d1f))
* Replace custom A2A code with ADK client implementation ([#138](https://github.com/inference-gateway/inference-gateway/issues/138)) ([34d8cf6](https://github.com/inference-gateway/inference-gateway/commit/34d8cf633446b30bdbb2cf232b9ac10e5c6c08e3))

### 👷 CI

* Add Claude GitHub Actions workflows ([#134](https://github.com/inference-gateway/inference-gateway/issues/134)) ([a6a1f8f](https://github.com/inference-gateway/inference-gateway/commit/a6a1f8fa3a51b9c6470b49cd3e83545ebab74b37))
* Add MCP configuration for context7 in Claude workflows ([4ce0139](https://github.com/inference-gateway/inference-gateway/commit/4ce01391b957d9e20e282effff9e3f6c7fb705ed))
* **fix:** Add allowed tools configuration for Bash tasks in Claude workflow ([ccf76c8](https://github.com/inference-gateway/inference-gateway/commit/ccf76c88752fe4c9e21f0c5a26bdf42ed6fe9e70))
* **fix:** Add base branch and branch prefix configuration with custom instructions for workflow ([8d3a56e](https://github.com/inference-gateway/inference-gateway/commit/8d3a56e09ddf6ea2e97af50654d7113d79fac0c5))
* **fix:** Add installation steps for golangci-lint and task in Claude workflow ([e2a718f](https://github.com/inference-gateway/inference-gateway/commit/e2a718f23bb7eb91be099c25370b2f0aaa9d17d6))
* **fix:** Reduce amounts of claude runs and costs - update workflow trigger to respond to issue comments for code review ([189313b](https://github.com/inference-gateway/inference-gateway/commit/189313bf93dd41c24aabe9cd053258ef6cb4a62c))
* **fix:** Update Claude workflow conditions to exclude review commands from triggering ([5e3d75d](https://github.com/inference-gateway/inference-gateway/commit/5e3d75d8908ccb7184c43c52374bfc92dc6df09a))
* Update Claude workflows to require write permissions for contents, pull requests, and issues ([ba6477e](https://github.com/inference-gateway/inference-gateway/commit/ba6477e71785eb71c557911d87a9e2d60f675a54))

### 📚 Documentation

* **examples:** Update kubernetes examples to use the inference gateway operator ([#131](https://github.com/inference-gateway/inference-gateway/issues/131)) ([3ab617a](https://github.com/inference-gateway/inference-gateway/commit/3ab617abd75414fb25a9bcff438f98c637de005c))

## [0.12.0](https://github.com/inference-gateway/inference-gateway/compare/v0.11.2...v0.12.0) (2025-06-18)

### ✨ Features

* A2A - Add ListAgentsHandler and GetAgentHandler endpoint to retrieve specific agent details by ID ([#129](https://github.com/inference-gateway/inference-gateway/issues/129)) ([2250fba](https://github.com/inference-gateway/inference-gateway/commit/2250fbabb15746a21a508806f73d5941d7588091))

### 📚 Documentation

* Update README with new A2A integration examples for Docker and Kubernetes ([#128](https://github.com/inference-gateway/inference-gateway/issues/128)) ([cd7a12a](https://github.com/inference-gateway/inference-gateway/commit/cd7a12a0c8f111a53b0bdbf47094e947cdb9716e))

## [0.11.2](https://github.com/inference-gateway/inference-gateway/compare/v0.11.1...v0.11.2) (2025-06-15)

### ♻️ Improvements

* Move all MCP related logic to the Middleware ([#127](https://github.com/inference-gateway/inference-gateway/issues/127)) ([6e4375e](https://github.com/inference-gateway/inference-gateway/commit/6e4375eb0e890ce770958023b4fca0cf3e7294e2))

## [0.11.1](https://github.com/inference-gateway/inference-gateway/compare/v0.11.0...v0.11.1) (2025-06-15)

### ♻️ Improvements

* Rename internal headers to use 'Bypass' terminology ([#126](https://github.com/inference-gateway/inference-gateway/issues/126)) ([c93c75c](https://github.com/inference-gateway/inference-gateway/commit/c93c75c975565e0190f0ff0ee00763a31a582dd7))

## [0.11.0](https://github.com/inference-gateway/inference-gateway/compare/v0.10.2...v0.11.0) (2025-06-12)

### ✨ Features

* **a2a:** Implement A2A streaming mode and response handling ([#124](https://github.com/inference-gateway/inference-gateway/issues/124)) ([269c74f](https://github.com/inference-gateway/inference-gateway/commit/269c74f38ceeb8bbab89c516df2a7810a29d534d))

## [0.10.2](https://github.com/inference-gateway/inference-gateway/compare/v0.10.1...v0.10.2) (2025-06-10)

### ♻️ Improvements

* **docker:** Add healthchecker service and healthcheck script for A2A agents ([2ae49e5](https://github.com/inference-gateway/inference-gateway/commit/2ae49e5e03e3f8acb30c8dab4d33416fc9026cdb))
* Use internal shared tools repository for code generation ([#125](https://github.com/inference-gateway/inference-gateway/issues/125)) ([65dc0e5](https://github.com/inference-gateway/inference-gateway/commit/65dc0e52fe6436d829b36658b3e4643f06cbcaa3))

### 📚 Documentation

* **examples:** Update example environment files and docker-compose configuration for Google Calendar integration ([d1cdc4d](https://github.com/inference-gateway/inference-gateway/commit/d1cdc4dd82b51a9f64b3f955af55116958c1ed65))
* Improve Copilot custom instructions - remove duplicated and copy custom instructions to a CLAUDE.md should someone want to use Claude code ([8c4b66a](https://github.com/inference-gateway/inference-gateway/commit/8c4b66ae3e5feb50565ccae60246d9613c4c3065))

## [0.10.1](https://github.com/inference-gateway/inference-gateway/compare/v0.10.0...v0.10.1) (2025-06-08)

### 🔧 Miscellaneous

* Update dependencies and improve Taskfile commands ([#116](https://github.com/inference-gateway/inference-gateway/issues/116)) ([886ba61](https://github.com/inference-gateway/inference-gateway/commit/886ba6198cd63e42326d7c86a55dc02343249ecb))
* Upgrade Go version to 1.24 across all Dockerfiles and go.mod files ([e019b18](https://github.com/inference-gateway/inference-gateway/commit/e019b189e89d6a1d8ce03266ea07e6eb056b8791))

### ✅ Miscellaneous

* **fix:** Update model IDs in benchmark tests to include namespace ([c71c127](https://github.com/inference-gateway/inference-gateway/commit/c71c127d9f17a04094c6420c3945d318c9f724a6))

## [0.10.0](https://github.com/inference-gateway/inference-gateway/compare/v0.9.0...v0.10.0) (2025-06-08)

### ✨ Features

* Implement Google's A2A Client ([#110](https://github.com/inference-gateway/inference-gateway/issues/110)) ([bae9711](https://github.com/inference-gateway/inference-gateway/commit/bae9711d03a683884717d886659363158aeedd1e)), closes [#115](https://github.com/inference-gateway/inference-gateway/issues/115)

### 📚 Documentation

* Update MCP server endpoints to use streamableHttp servers ([9959238](https://github.com/inference-gateway/inference-gateway/commit/9959238401e84800e77fc3a523e375e4ec6409cc))

## [0.10.0-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.10.0-rc.1...v0.10.0-rc.2) (2025-06-08)

### 🐛 Bug Fixes

* Rename 'type' to 'kind' in sendMessageWithTextPart ([69c8255](https://github.com/inference-gateway/inference-gateway/commit/69c82555a8e36bcf65d5e3b0150f7f4f93beb916))

## [0.10.0-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.9.0...v0.10.0-rc.1) (2025-06-08)

### ✨ Features

* **a2a:** Implement A2A agents listing and client initialization ([c16cff4](https://github.com/inference-gateway/inference-gateway/commit/c16cff49ffb0c5cba12ecb4246b0e34fe6754c6b))
* **a2a:** Implement progressive discovery of agent skills and enhance tool handling ([998a871](https://github.com/inference-gateway/inference-gateway/commit/998a8719b90db151b6893c0210260f405e77532f))
* Add A2A configuration support in the code generation ([2b35dd8](https://github.com/inference-gateway/inference-gateway/commit/2b35dd8fad121acbc1a23ea5b39d1e30066580b1))
* Add A2A configuration support in the Config struct ([a1a3301](https://github.com/inference-gateway/inference-gateway/commit/a1a3301ada40cbd19dc09f82cc7a088d631eb9bb))
* Add A2A directory to Dockerfile and implement build container task in Taskfile ([687da83](https://github.com/inference-gateway/inference-gateway/commit/687da8300f94f00426b77d666390659706eab866))
* Add A2A expose option to components for agent list cards endpoint ([0ca8dcb](https://github.com/inference-gateway/inference-gateway/commit/0ca8dcb4ba8a64f901e8f9e4a84b8f932312fc1d))
* Add A2A JSON Schema Definitions ([f0c72a4](https://github.com/inference-gateway/inference-gateway/commit/f0c72a4bb6cc24fe8ead1dccde73516d1161c7f3))
* Add A2A schema download task and update generation commands ([09a4adb](https://github.com/inference-gateway/inference-gateway/commit/09a4adb3a853e4372fef5b8cf4d78faf60f2a1c5))
* Add A2A types generation from schema in the generate command ([01a7989](https://github.com/inference-gateway/inference-gateway/commit/01a79893adf80ccaa02a26b42a5ed4e099b03d5e))
* Add Agent-to-Agent (A2A) protocol support with configuration options ([3c746df](https://github.com/inference-gateway/inference-gateway/commit/3c746df44c8d873a0a24494853eb4ec59f72b10e))
* Add CalendarService interface implementation check and clean up message stream handling ([7d8265f](https://github.com/inference-gateway/inference-gateway/commit/7d8265f6854b78092378473443d6864f3e48a2d3))
* Add support for Spanish greetings in message handling ([1e2dba9](https://github.com/inference-gateway/inference-gateway/commit/1e2dba9f35d58ec8d4c2e9ec2383a1ddf079a3f3))
* Enhance A2A agent functionality and improve message handling ([0e14b3d](https://github.com/inference-gateway/inference-gateway/commit/0e14b3df8deea90fc0fce58e40d70888f843ecfd))
* Generate - add A2A_EXPOSE configuration for agent list cards endpoint ([699f2c4](https://github.com/inference-gateway/inference-gateway/commit/699f2c4ad3d84aef16ac9f4de4340f29dffa4e84))
* Implement A2A middleware and client ([c8a9b2c](https://github.com/inference-gateway/inference-gateway/commit/c8a9b2c158930b68d20bf3b6608b3698816a9f46))
* Implement GenerateA2ATypes function for A2A JSON/YAML schema processing ([58d8025](https://github.com/inference-gateway/inference-gateway/commit/58d80258587ed062e65fea035d0bae165f164d5e))
* Integrate structured logging with zap and enhance greeting generation logic ([aa9e7fe](https://github.com/inference-gateway/inference-gateway/commit/aa9e7fef03d25e1f50335172e7b8b5f03e7cc04e))
* **middleware:** Add agent skill tools to A2A middleware and enhance logging ([20f9738](https://github.com/inference-gateway/inference-gateway/commit/20f97388e5f90ecb7827d7e0d8eaa98b8062b760))
* Run generate - add Agent-to-Agent (A2A) protocol configuration options ([7ddd9c2](https://github.com/inference-gateway/inference-gateway/commit/7ddd9c28e0c2ef0eff4762266628367d5c030359))
* **schema:** Download the latest schema from a2a official repository - Add extensions property to AgentCapabilities and related definitions ([a45a5e8](https://github.com/inference-gateway/inference-gateway/commit/a45a5e825c81adbc10387e43beb24f9a5ac2de72))
* **schema:** Run generate - add extensions property to AgentCapabilities and new AgentExtension type ([c48fcd4](https://github.com/inference-gateway/inference-gateway/commit/c48fcd41a68eb9f464db78d7b15dea121c482ee3))
* Update Google Calendar agent configuration and logging enhancements ([b5108c6](https://github.com/inference-gateway/inference-gateway/commit/b5108c6f3148d547250270f97961c52045e5dab0))

### ♻️ Improvements

* Ensure defending errors checks ([89f2851](https://github.com/inference-gateway/inference-gateway/commit/89f2851ba7178aab64a2f9a0c4460f17047dff2d))
* Refactor tests to use generated mocks for providers ([abd9b40](https://github.com/inference-gateway/inference-gateway/commit/abd9b40581d52a2e8030425ba7b48a5c02bd4df4))
* Simplify logging in Google Calendar service and enhance calendar access checks ([602245f](https://github.com/inference-gateway/inference-gateway/commit/602245f680f79ff572a6dd782c915e10a7677111))
* **tests:** Create a separation of concern between mcp and a2a testing mocks ([e6513ad](https://github.com/inference-gateway/inference-gateway/commit/e6513ad85226cef86f9ba61161cbc6a18ddcc994))
* **tests:** Remove redundant comments in A2A middleware tests ([1ab8869](https://github.com/inference-gateway/inference-gateway/commit/1ab8869993cafcf97507548f130f7556c7cd6a9c))

### 🐛 Bug Fixes

* **a2a:** Add ALLOWED_MODELS variable to .env.example and mock ListAgentsHandler in routes ([c1170d3](https://github.com/inference-gateway/inference-gateway/commit/c1170d38969f8e008d95f9c9a3e6d73cbb3257ad))
* **a2a:** Update agent card URL to use the correct path for agent.json ([8b7e5f1](https://github.com/inference-gateway/inference-gateway/commit/8b7e5f18d35a29568da0cd72c8d3dd7e6a199fc8))
* **client:** Update JSON-RPC URL path in makeJSONRPCRequest method ([0a2bace](https://github.com/inference-gateway/inference-gateway/commit/0a2bace880ea557d4c0a37791472050fd723ba04))
* **docs:** Update model name in README for, groq deprecated the other one ([6dc0505](https://github.com/inference-gateway/inference-gateway/commit/6dc05053e751ad72b425499a0f02665479e59930))
* **docs:** Update README to replace Groq API key with DeepSeek API key and adjust model references ([1885793](https://github.com/inference-gateway/inference-gateway/commit/1885793762f2eb7d1ed2dab328fd74de56c3f9c5))
* **middleware:** Handle missing provider in A2A middleware and log error ([afd785b](https://github.com/inference-gateway/inference-gateway/commit/afd785b9436622980fb57c215bbb764d42279e0e))
* Remove indirect requirement for github.com/google/uuid ([2467b85](https://github.com/inference-gateway/inference-gateway/commit/2467b8542d9b61a0969207607e3c91fce3c5a350))
* Update Dockerfile and main.go for Google Calendar agent configuration and service scopes ([c960f7d](https://github.com/inference-gateway/inference-gateway/commit/c960f7d0bc0011193cd9788cfd92599342b00e77))

### 📚 Documentation

* Add A2A integration section to README with usage instructions ([b91f6cb](https://github.com/inference-gateway/inference-gateway/commit/b91f6cb06b61f2f78c002b0273947374303c6aed))
* Add README for A2A protocol integration and usage instructions ([dc7638d](https://github.com/inference-gateway/inference-gateway/commit/dc7638d2fcb5265b5f8a3a7131b143d5a40793db))
* **examples-a2a:** Add HelloWorld and Weather agents with A2A protocol support ([b2f7a64](https://github.com/inference-gateway/inference-gateway/commit/b2f7a64edd3be07c23a759cfb36b6e317c349059))
* **examples:** Add unit tests for A2A Google Calendar agent ([db5186d](https://github.com/inference-gateway/inference-gateway/commit/db5186df48793cb91c60231598ffc3babf55ef67))
* **examples:** Vendor the a2a package for now ([66b4da1](https://github.com/inference-gateway/inference-gateway/commit/66b4da1d4e462fb616432f4e297410b93831c1d3))
* **fix:** Update A2A agent endpoints in README to reflect correct ports ([113b434](https://github.com/inference-gateway/inference-gateway/commit/113b434120fbdbce42f6146ca4e35f464d9bb456))
* Update MCP server endpoints to use streamableHttp servers ([9959238](https://github.com/inference-gateway/inference-gateway/commit/9959238401e84800e77fc3a523e375e4ec6409cc))

### 🔧 Miscellaneous

* Add guideline for using lowercase log messages for consistency ([e010cc2](https://github.com/inference-gateway/inference-gateway/commit/e010cc23d1389a053eeb1c33843d11bf1c541448))
* Add TODOs ([4528828](https://github.com/inference-gateway/inference-gateway/commit/4528828ceee4dc493dbf0bb8dfd09d5bde24222e))
* Fast-forward - merge branch 'main' into feature/implement-googles-a2a-client ([f055cfd](https://github.com/inference-gateway/inference-gateway/commit/f055cfda0598f00c6b69d92c5c7400e6a9514db3))
* Mark a2a/generated_types.go as generated in .gitattributes ([7276b29](https://github.com/inference-gateway/inference-gateway/commit/7276b29938836a83e8fb25ced74e79a70089c069))
* Move agent to a dedicated project ([59a7eca](https://github.com/inference-gateway/inference-gateway/commit/59a7eca187ea3ca63cea27ee52504f88d4092462))

### ✅ Miscellaneous

* **a2a:** Add ListAgentsHandler to expose A2A agents endpoint with detailed response handling ([f7364b6](https://github.com/inference-gateway/inference-gateway/commit/f7364b6030c888b0a9cfa179df3ae1cc748eebfa))
* Add A2A configuration options to TestLoad function ([ddb854a](https://github.com/inference-gateway/inference-gateway/commit/ddb854a0b833d67e4d396ee0bd41c54899b912fa))
* Add mock implementation for A2AClientInterface using MockGen ([2dde66e](https://github.com/inference-gateway/inference-gateway/commit/2dde66e0808f7670f9bd0c7bb4afa027a33335f9))

## [0.9.0](https://github.com/inference-gateway/inference-gateway/compare/v0.8.1...v0.9.0) (2025-06-02)

### ✨ Features

* Add ALLOWED_MODELS configuration for model filtering ([#108](https://github.com/inference-gateway/inference-gateway/issues/108)) ([9d3dcfe](https://github.com/inference-gateway/inference-gateway/commit/9d3dcfe50eb7c608895e5d4cf6b9344a46d515c7))

### ♻️ Improvements

* Remove redundant debug logs in RunWithStream and update log messages in MCPMiddleware ([#112](https://github.com/inference-gateway/inference-gateway/issues/112)) ([ca9659e](https://github.com/inference-gateway/inference-gateway/commit/ca9659ea5b5f858440dccc4efd648dbb595ffe53))

### 📚 Documentation

* **typo:** Correct NoOpLogger to NoopLogger in comments ([48c4065](https://github.com/inference-gateway/inference-gateway/commit/48c4065de7358fdf60e4ce0249513fef3bc49dfe))
* Update model identifiers to include OpenAI namespace in examples ([ecf3d23](https://github.com/inference-gateway/inference-gateway/commit/ecf3d23e42b6ac97cbe3bb4b2f7b398ce1059a28))

## [0.8.1](https://github.com/inference-gateway/inference-gateway/compare/v0.8.0...v0.8.1) (2025-05-31)

### ♻️ Improvements

* Standardize Structured Logging ([#107](https://github.com/inference-gateway/inference-gateway/issues/107)) ([d0dfcc9](https://github.com/inference-gateway/inference-gateway/commit/d0dfcc9d09de947dc61f251bd29aa0806915364b))

## [0.8.0](https://github.com/inference-gateway/inference-gateway/compare/v0.7.6...v0.8.0) (2025-05-31)

### ✨ Features

* Add client configuration options for compression and timeouts ([#105](https://github.com/inference-gateway/inference-gateway/issues/105)) ([6f32205](https://github.com/inference-gateway/inference-gateway/commit/6f322053030485fba9a860f217561bcc342c171d)), closes [#106](https://github.com/inference-gateway/inference-gateway/issues/106)

## [0.8.0-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.7.6...v0.8.0-rc.1) (2025-05-30)

### ✨ Features

* Add client configuration options for compression and timeouts ([c56d681](https://github.com/inference-gateway/inference-gateway/commit/c56d681dbb643a2d6b73caf90a47666f469fdb3b))

### ♻️ Improvements

* Enhance streaming support and optimize request handling in provider ([a5fee60](https://github.com/inference-gateway/inference-gateway/commit/a5fee603783e9c61469a0c5952817985ccc3c51c))

### 🐛 Bug Fixes

* Improve logging for streaming requests and responses, enhance development environment ([7cc37ef](https://github.com/inference-gateway/inference-gateway/commit/7cc37ef1126b916c1c59748999a15366529e2155))
* Update inference-gateway service to use pre-built image instead of build context ([f1396cd](https://github.com/inference-gateway/inference-gateway/commit/f1396cd2805f0ca6dd0abd49d3fb60ecbf6be518))

## [0.7.6](https://github.com/inference-gateway/inference-gateway/compare/v0.7.5...v0.7.6) (2025-05-29)

### 🐛 Bug Fixes

* Enhance provider determination logic and update error messages ([#104](https://github.com/inference-gateway/inference-gateway/issues/104)) ([535ca09](https://github.com/inference-gateway/inference-gateway/commit/535ca09be3d8cb4e71673681f6f1119d5153a004))

### 🔧 Miscellaneous

* Fix typo ([6f7a882](https://github.com/inference-gateway/inference-gateway/commit/6f7a882c3624c6b61196d8167792f1689009864e))

## [0.7.5](https://github.com/inference-gateway/inference-gateway/compare/v0.7.4...v0.7.5) (2025-05-29)

### ♻️ Improvements

* **mcp:** Extract MCP middleware functionality to a dedicated agent ([#103](https://github.com/inference-gateway/inference-gateway/issues/103)) ([b7be164](https://github.com/inference-gateway/inference-gateway/commit/b7be16414bb55dff04604afa71e5831cabc89b6d))

## [0.7.4](https://github.com/inference-gateway/inference-gateway/compare/v0.7.3...v0.7.4) (2025-05-28)

### 📚 Documentation

* Fix formatting in README for MCP Integration section ([e4ca17e](https://github.com/inference-gateway/inference-gateway/commit/e4ca17e6223bf4c0c39b92f362e43e5bbd06bc4d))
* **kubernetes-mcp-example:** Split MCP servers into their own directories with multiple files so it's easier to understand what's going on ([#88](https://github.com/inference-gateway/inference-gateway/issues/88)) ([1b5f469](https://github.com/inference-gateway/inference-gateway/commit/1b5f469badc121895da6d9aefdf1d4d9b798ed01))

### 🔧 Miscellaneous

* Add GitHub command configuration to MCP settings ([18ea534](https://github.com/inference-gateway/inference-gateway/commit/18ea534f1d928ae5889c6c197b54b88376df7685))
* **examples:** Update .gitignore for filesystem-data directory ([2117066](https://github.com/inference-gateway/inference-gateway/commit/2117066bec5ffca2615a54d557536066a0d8ba8b))
* Update .gitattributes to include examples directory as vendored ([4fd9a07](https://github.com/inference-gateway/inference-gateway/commit/4fd9a07bd3cfc25d3cded09644cc84600e001db6))

### 🔨 Miscellaneous

* **deps:** bump golang.org/x/net ([#89](https://github.com/inference-gateway/inference-gateway/issues/89)) ([809634a](https://github.com/inference-gateway/inference-gateway/commit/809634acba74d9e3dea39ace112e3e842c9387aa))

### 🔒 Security

* Address a potential Identity Token leakage to MCP servers ([22db3c0](https://github.com/inference-gateway/inference-gateway/commit/22db3c0358fa0db24998c0a7178b0a620bbf2f6b))
* **deps:** Bump github.com/gin-gonic/gin ([#102](https://github.com/inference-gateway/inference-gateway/issues/102)) ([cb49859](https://github.com/inference-gateway/inference-gateway/commit/cb4985951b2b2eda8c5ac0d597eeb5cf60a76747))
* **deps:** Bump github.com/gin-gonic/gin ([#91](https://github.com/inference-gateway/inference-gateway/issues/91)) ([45933cf](https://github.com/inference-gateway/inference-gateway/commit/45933cfe6e3af7ce6d50ff10b6d6e860f1cd71e0))
* **deps:** Bump github.com/gin-gonic/gin ([#95](https://github.com/inference-gateway/inference-gateway/issues/95)) ([8289ffd](https://github.com/inference-gateway/inference-gateway/commit/8289ffdb5810417a1d2a84fcfa06d6f96246501a))
* **deps:** Bump github.com/gin-gonic/gin ([#98](https://github.com/inference-gateway/inference-gateway/issues/98)) ([b25e563](https://github.com/inference-gateway/inference-gateway/commit/b25e5634e5d9dedc7a5a8f8dca69b8c736f7cc63))
* **deps:** Bump golang.org/x/net ([#100](https://github.com/inference-gateway/inference-gateway/issues/100)) ([cfbebd0](https://github.com/inference-gateway/inference-gateway/commit/cfbebd0997a1a71292a9e217fd45728065ec5bdb))
* **deps:** Bump golang.org/x/net ([#92](https://github.com/inference-gateway/inference-gateway/issues/92)) ([ae0439e](https://github.com/inference-gateway/inference-gateway/commit/ae0439eac7239a6d5160748dfb315069316f6a8a))
* **deps:** Bump golang.org/x/net ([#93](https://github.com/inference-gateway/inference-gateway/issues/93)) ([fa92f31](https://github.com/inference-gateway/inference-gateway/commit/fa92f3163f343adde762ac7a5dd9ef8e551daa0c))
* **deps:** Bump golang.org/x/net ([#96](https://github.com/inference-gateway/inference-gateway/issues/96)) ([43d84d4](https://github.com/inference-gateway/inference-gateway/commit/43d84d48bbc1fba41cef8146e112a391813107d2))
* **deps:** Bump golang.org/x/net ([#99](https://github.com/inference-gateway/inference-gateway/issues/99)) ([3281ffd](https://github.com/inference-gateway/inference-gateway/commit/3281ffd716b21d9e05f6b2a95d96a42234580b9a))
* **deps:** Bump google.golang.org/protobuf ([#101](https://github.com/inference-gateway/inference-gateway/issues/101)) ([0e311df](https://github.com/inference-gateway/inference-gateway/commit/0e311dfae62629a9816f29fac6dc947c706fbe63))
* **deps:** Bump google.golang.org/protobuf ([#90](https://github.com/inference-gateway/inference-gateway/issues/90)) ([37808d6](https://github.com/inference-gateway/inference-gateway/commit/37808d6bdc39d886edb90ca12cc29d26bbb67a4f))
* **deps:** Bump google.golang.org/protobuf ([#94](https://github.com/inference-gateway/inference-gateway/issues/94)) ([521e869](https://github.com/inference-gateway/inference-gateway/commit/521e869aba73a28e5fb065b80915fe8dd035d1c6))
* **deps:** Bump google.golang.org/protobuf ([#97](https://github.com/inference-gateway/inference-gateway/issues/97)) ([d521a7c](https://github.com/inference-gateway/inference-gateway/commit/d521a7c0c16307299ab784df6d2d8dc59cab12b3))
* **docs:** Update dependencies for crypto, sys, and text packages to latest versions ([ae7b0b9](https://github.com/inference-gateway/inference-gateway/commit/ae7b0b9d2aea3337f29ce94e1a5673d6a5182318))

## [0.7.3](https://github.com/inference-gateway/inference-gateway/compare/v0.7.2...v0.7.3) (2025-05-28)

### ♻️ Improvements

* MCP Handling it should be compatible with the official MCP Typescript SDK ([#87](https://github.com/inference-gateway/inference-gateway/issues/87)) ([4e97133](https://github.com/inference-gateway/inference-gateway/commit/4e971332ce3c7a00873a001ae4202b6d6ce7a716))

### 🐛 Bug Fixes

* Allow additional properties in MCPTool input schema ([8a4739c](https://github.com/inference-gateway/inference-gateway/commit/8a4739c3c4bba91744f02f5f84ece0407b5f409b))

### 🔧 Miscellaneous

* Add node_modules to .gitignore globally for the examples ([7b2f58c](https://github.com/inference-gateway/inference-gateway/commit/7b2f58cde3f42408469d44ccd632b37e9378ff03))

## [0.7.2](https://github.com/inference-gateway/inference-gateway/compare/v0.7.1...v0.7.2) (2025-05-27)

### 🐛 Bug Fixes

* When MCP is Enabled and there are no configured servers or the configured server is unavailable return an empty slice ([#82](https://github.com/inference-gateway/inference-gateway/issues/82)) ([36c122b](https://github.com/inference-gateway/inference-gateway/commit/36c122b4d1e6a813490f08e0ccbc293a5c867c32))

### 📚 Documentation

* **examples:** Update examples to use the latest pre built OCIs ([#80](https://github.com/inference-gateway/inference-gateway/issues/80)) ([92896af](https://github.com/inference-gateway/inference-gateway/commit/92896affea5ae1ae621fed522be2b727d38bd9e0))

### 🔧 Miscellaneous

* **cleanup:** Update copilot-instructions.md ([4089a13](https://github.com/inference-gateway/inference-gateway/commit/4089a13ed1ba02d54e023c3c8c2019969c4fa146))

## [0.7.1](https://github.com/inference-gateway/inference-gateway/compare/v0.7.0...v0.7.1) (2025-05-26)

### 🐛 Bug Fixes

* MCP client initialization and better warning feedback ([#79](https://github.com/inference-gateway/inference-gateway/issues/79)) ([cf9868b](https://github.com/inference-gateway/inference-gateway/commit/cf9868bde08d3563bffbfc5189c9dd9df9d4256d))

## [0.7.0](https://github.com/inference-gateway/inference-gateway/compare/v0.6.3...v0.7.0) (2025-05-25)

### ✨ Features

* Implement Comprehensive Model Context Protocol (MCP) Integration ([#72](https://github.com/inference-gateway/inference-gateway/issues/72)) ([0cf5752](https://github.com/inference-gateway/inference-gateway/commit/0cf5752416e9fc5d0c36602af362383fae6d4289)), closes [#78](https://github.com/inference-gateway/inference-gateway/issues/78)

### 📚 Documentation

* Improve docs - mention the UI project ([#77](https://github.com/inference-gateway/inference-gateway/issues/77)) ([be5cb70](https://github.com/inference-gateway/inference-gateway/commit/be5cb702b1265e44d41185c117f364758a93ac38))
* Update the Examples ([#76](https://github.com/inference-gateway/inference-gateway/issues/76)) ([a35b7ac](https://github.com/inference-gateway/inference-gateway/commit/a35b7ac06efb45c1d10d5767e90dd46d32e1d070))

## [0.7.0-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.7.0-rc.1...v0.7.0-rc.2) (2025-05-25)

### 🐛 Bug Fixes

* **mcp:** Add timeout handling for MCP client initialization and log success message ([5c44d65](https://github.com/inference-gateway/inference-gateway/commit/5c44d6524d6982449ffd0737a21fdce28125e960))
* **mcp:** Increase timeout values and update log commands for MCP servers ([30a3b4d](https://github.com/inference-gateway/inference-gateway/commit/30a3b4df644cf1ddd408e1c339711c871032226a))

### 📚 Documentation

* Add note for skipping setup step in VSCode dev container ([4946dcb](https://github.com/inference-gateway/inference-gateway/commit/4946dcb44487999775be93fe5005ba48663777e3))
* **fix:** Update README to clarify optional API key setup and ensure MCP servers are deployed ([207bef7](https://github.com/inference-gateway/inference-gateway/commit/207bef7f3dfeb97ca07e2a3dd74d3169651fe08e))

### 🔧 Miscellaneous

* update CHART_VERSION to 0.7.0-rc.1 in Taskfile.yaml ([c527c58](https://github.com/inference-gateway/inference-gateway/commit/c527c58ed7939f72ced2359bcba7da6154886d64))

## [0.7.0-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.6.3...v0.7.0-rc.1) (2025-05-25)

### ✨ Features

* Add MCP client timeout configurations and update related components ([2ac15c5](https://github.com/inference-gateway/inference-gateway/commit/2ac15c5384dec2276e05126edc43e426efd402dd))
* Add MCP middleware tests and mock implementations ([022f654](https://github.com/inference-gateway/inference-gateway/commit/022f654e2fe284fbeb24076cf73bda8ab043df4f))
* Add MCP tools endpoint and expose configuration ([024b29c](https://github.com/inference-gateway/inference-gateway/commit/024b29c7c6bbd885395de21be7d53964292c47c8))
* Enhance MCP middleware error handling and response formatting ([1cadb80](https://github.com/inference-gateway/inference-gateway/commit/1cadb80857ea7f639d4276113a8ca78cde073cde))
* Enhance MCP streaming response handling and add examples to documentation ([0c348ad](https://github.com/inference-gateway/inference-gateway/commit/0c348ad2c7d7fbed7b7f2e7e4880a76104a898f0))
* Implement MCP client interface and middleware integration with tool execution capabilities ([333f8e7](https://github.com/inference-gateway/inference-gateway/commit/333f8e714875967ce1d72acf210e199797e199f3))
* Implement the standard HTTP MCP middleware and enhance MCP Time Server in the examples ([e3a07e6](https://github.com/inference-gateway/inference-gateway/commit/e3a07e6ee06f46191215d64aa537a7a6873ce590))
* Integrate Model Context Protocol (MCP) support with middleware and configuration options ([e6a1f04](https://github.com/inference-gateway/inference-gateway/commit/e6a1f040e3089239ea7fdad5305e106848325263))

### ♻️ Improvements

* Create a dedicated Model Context Protocol (MCP) configuration section and documentation updates ([53da3dd](https://github.com/inference-gateway/inference-gateway/commit/53da3dd89e19628ec464a7fce9bc4a45d53a8ae2))
* **mcp:** Simplify MCPClientInterface - only add the methods needed ([3f95f75](https://github.com/inference-gateway/inference-gateway/commit/3f95f757ed4ba452ab05b9c155528dce4f7409ff))
* **middleware:** Enhance MCP middleware to process tool calls only when absolutely necessary ([daa53a7](https://github.com/inference-gateway/inference-gateway/commit/daa53a78210eae92cebca2533cfc5f8bc3d9a6ac))
* **middleware:** Implement chat completions endpoint and enhance request/response handling, use pre-defined types. ([a897d54](https://github.com/inference-gateway/inference-gateway/commit/a897d54258ec81af6fe8ffa0cfb3740108644c86))
* **mocks:** Run task generate - Remove unused DiscoverCapabilities and StreamChatWithTools methods from MockMCPClientInterface ([3c55bd3](https://github.com/inference-gateway/inference-gateway/commit/3c55bd34f0a898e47be48314cf79c1af89b812e0))
* Refactor MCP Middleware and Client Implementation ([c19a8e5](https://github.com/inference-gateway/inference-gateway/commit/c19a8e5e70a042b36d84759f000ed6c3489ccd49))
* Refactor MCP middleware tests and update mock implementations ([2f0b886](https://github.com/inference-gateway/inference-gateway/commit/2f0b8861e43933121dea22980d53ba230e29ef81))
* Remove unnecessary else statement ([f3947ec](https://github.com/inference-gateway/inference-gateway/commit/f3947ec065b2c9fb786ae9c34327a7e5dc91ae4b))
* Sync latest changes from Anthropic official MCP implementation ([59e5ba4](https://github.com/inference-gateway/inference-gateway/commit/59e5ba4233b122b7217d032d52e5470782faf40f))
* Update MCP types generation and improve schema format handling ([ccfadfd](https://github.com/inference-gateway/inference-gateway/commit/ccfadfd7362314fc40e5ede14df4649e7d79e879))

### 🐛 Bug Fixes

* Add error handling for response and request body encoding/decoding in MCP middleware and tests ([8ed9901](https://github.com/inference-gateway/inference-gateway/commit/8ed9901ef14ec949964616c53fac64976ae81a40))
* Correct gitattributes entry for mcp/generated_types.go ([4479724](https://github.com/inference-gateway/inference-gateway/commit/4479724564e3be703e57ebd995714ab2d66b0982))
* **docker:** Ensure MCP directory is copied in Dockerfile for proper build ([2977b4f](https://github.com/inference-gateway/inference-gateway/commit/2977b4f2d6f8adcb09c7b13930bb25d742e7a96e))
* **middleware:** Add streaming request handling and context key for SSE events ([a664bb4](https://github.com/inference-gateway/inference-gateway/commit/a664bb4a53c59bf49acc161b5c6b2f74aea5314d))
* **test:** Update expected response structure in MCP middleware tests to reflect changes in content handling instead of in response ([37bc074](https://github.com/inference-gateway/inference-gateway/commit/37bc0747690cfd0caa61ad9efd1dde0615b79d3c))
* Update environment variables in docker-compose for MCP configuration ([ce7060d](https://github.com/inference-gateway/inference-gateway/commit/ce7060d6be6d97d2bf06b51c473d4f5bc0f5ec72))

### 📚 Documentation

* Add MCP support to README and update architecture diagram ([1892bde](https://github.com/inference-gateway/inference-gateway/commit/1892bdeb51016c47e5d07462aa7d560618e48fef))
* Add MCP_EXPOSE environment variable to README for exposing MCP endpoints ([5bada81](https://github.com/inference-gateway/inference-gateway/commit/5bada81846cb23aa0cdd1c2587a2379246a358fa))
* **examples-mcp-filesystem:** Add filesystem server to MCP with file management capabilities ([d37cfed](https://github.com/inference-gateway/inference-gateway/commit/d37cfeda61cc6fd188bf1d39237e126351c26e47))
* **examples-mcp-kubernetes:** Add MCP Time Server deployment, service, and configuration ([731575e](https://github.com/inference-gateway/inference-gateway/commit/731575e65909e644a473bf4b652487f0ce1ddcf5))
* **examples:** Add MCP Search Server and update README with search functionality ([b4be79a](https://github.com/inference-gateway/inference-gateway/commit/b4be79ad8016b250eab4464072a9d2a0f87fcbb3))
* **fix:** Rename environment variable for enabling MCP middleware ([cb4d932](https://github.com/inference-gateway/inference-gateway/commit/cb4d932d4823a183b55a7f8e05798e1b770fa5e5))
* Improve docs - mention the UI project ([#77](https://github.com/inference-gateway/inference-gateway/issues/77)) ([be5cb70](https://github.com/inference-gateway/inference-gateway/commit/be5cb702b1265e44d41185c117f364758a93ac38))
* Update README with comprehensive Table of Contents and MCP Inspector details ([55eab5e](https://github.com/inference-gateway/inference-gateway/commit/55eab5e547c9cd55a2dc50bebd1f3e546aa9659d))
* Update the Examples ([#76](https://github.com/inference-gateway/inference-gateway/issues/76)) ([a35b7ac](https://github.com/inference-gateway/inference-gateway/commit/a35b7ac06efb45c1d10d5767e90dd46d32e1d070))

### 🔧 Miscellaneous

* Add MCP client timeout configurations and update related documentation ([e275623](https://github.com/inference-gateway/inference-gateway/commit/e275623835cd168c711b51440a396b4b6f7e3061))
* Enhance MCP middleware to process tool calls and handle response body ([d22a871](https://github.com/inference-gateway/inference-gateway/commit/d22a871b6e65f11f85ceec8277c1aff0286c0b83))
* Merge branch 'main' into feature/implement-mcp-middleware ([afd1372](https://github.com/inference-gateway/inference-gateway/commit/afd13722f14f004145e7c0a61c9bf746b5a3dc78))
* Remove unused indirect dependencies from go.mod and go.sum ([65cf0a2](https://github.com/inference-gateway/inference-gateway/commit/65cf0a23471136a1cc318adca5cd3e0b85007701))
* Update go.uber.org/mock to v0.5.2 and add new indirect dependencies ([75e29e2](https://github.com/inference-gateway/inference-gateway/commit/75e29e29f083d9f665babf7d571a42b6cbbd905d))

### 🔨 Miscellaneous

* Add MCP configuration for fetch command in devcontainer ([3c08b93](https://github.com/inference-gateway/inference-gateway/commit/3c08b9376934a94c08806faf29645c7bb5a09c2e))
* Add MCP Context7 to fetch latest documentation about any library ([268e9ee](https://github.com/inference-gateway/inference-gateway/commit/268e9eed4b3db9c03b258b00be7df1afc4e867c2))
* Improve codegen - add MCP types and update client interfaces ([399a5d5](https://github.com/inference-gateway/inference-gateway/commit/399a5d554b3c6db01dff7b2cfb107ea5665c0c76))

## [0.6.3](https://github.com/inference-gateway/inference-gateway/compare/v0.6.2...v0.6.3) (2025-05-22)

### 🐛 Bug Fixes

* Enhance error handling in ChatCompletions and ListModels methods ([#75](https://github.com/inference-gateway/inference-gateway/issues/75)) ([0c57534](https://github.com/inference-gateway/inference-gateway/commit/0c5753477fefa003970fa36f585bc53ffd618a72))

## [0.6.2](https://github.com/inference-gateway/inference-gateway/compare/v0.6.1...v0.6.2) (2025-05-21)

### ♻️ Improvements

* Improve development experience and CD ([#73](https://github.com/inference-gateway/inference-gateway/issues/73)) ([74e28d9](https://github.com/inference-gateway/inference-gateway/commit/74e28d9d4592e53c10594372b402ea03e9db4ac9)), closes [#74](https://github.com/inference-gateway/inference-gateway/issues/74)

### 📚 Documentation

* **examples:** Update model reference in README and ensure port mapping in docker-compose ([dd93a75](https://github.com/inference-gateway/inference-gateway/commit/dd93a755b1317e08bfb3e739c09a63389ad4df28))

## [0.6.2-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.6.2-rc.1...v0.6.2-rc.2) (2025-05-21)

### 🐛 Bug Fixes

* Enhance Docker setup with multi-architecture support and manifest inspection ([2d8b04e](https://github.com/inference-gateway/inference-gateway/commit/2d8b04e1b33521659a87258165297b516b418696))

## [0.6.2-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.6.1...v0.6.2-rc.1) (2025-05-21)

### ♻️ Improvements

* Update Docker Buildx setup and streamline GoReleaser configuration for multi-architecture support ([3585c8a](https://github.com/inference-gateway/inference-gateway/commit/3585c8a087faa069b629a1f158b695dc362f60f4))

### 📚 Documentation

* **examples:** Update model reference in README and ensure port mapping in docker-compose ([dd93a75](https://github.com/inference-gateway/inference-gateway/commit/dd93a755b1317e08bfb3e739c09a63389ad4df28))

### 🔧 Miscellaneous

* Refactor devcontainer setup by removing unnecessary files and updating zsh configuration ([eb07cd5](https://github.com/inference-gateway/inference-gateway/commit/eb07cd541e15e6b48e62476cab700057c9c84418))
* Update Copilot instructions to emphasize linting and testing before commits ([66c3a16](https://github.com/inference-gateway/inference-gateway/commit/66c3a16936a5e5b6e57f8dd8965fc0d925cd8e9c))

## [0.6.1](https://github.com/inference-gateway/inference-gateway/compare/v0.6.0...v0.6.1) (2025-04-30)

### 🐛 Bug Fixes

* Add reasoning also to delta stream messages ([5c4a172](https://github.com/inference-gateway/inference-gateway/commit/5c4a1721df0636b6534f42dce08e0931d7fe567c))

## [0.6.0](https://github.com/inference-gateway/inference-gateway/compare/v0.5.7...v0.6.0) (2025-04-29)

### ✨ Features

* Add reasoning_format attribute to support Groq reasoning models better response format ([#71](https://github.com/inference-gateway/inference-gateway/issues/71)) ([feea4d6](https://github.com/inference-gateway/inference-gateway/commit/feea4d622b8adb0509b0e5c7991d477102d482c9))

## [0.5.7](https://github.com/inference-gateway/inference-gateway/compare/v0.5.6...v0.5.7) (2025-04-27)

### 🔨 Miscellaneous

* Streamline OpenAPI property Function Tools parameters and generate the types ([#70](https://github.com/inference-gateway/inference-gateway/issues/70)) ([1ff9a12](https://github.com/inference-gateway/inference-gateway/commit/1ff9a1284604f4a82f5c62d779deef6bbffc1663))

## [0.5.6](https://github.com/inference-gateway/inference-gateway/compare/v0.5.5...v0.5.6) (2025-04-15)

### 🔒 Security

* **fix:** Update golang.org/x/net to v0.39.0 to fix CVE-2023-45288 ([#68](https://github.com/inference-gateway/inference-gateway/issues/68)) ([ff90bed](https://github.com/inference-gateway/inference-gateway/commit/ff90bed3e6c385c1a5041e0c8c6f7c61c5bfd3e5))

## [0.5.5](https://github.com/inference-gateway/inference-gateway/compare/v0.5.4...v0.5.5) (2025-04-15)

### 📚 Documentation

* Add Tools example to docker-compose ([#63](https://github.com/inference-gateway/inference-gateway/issues/63)) ([75bb135](https://github.com/inference-gateway/inference-gateway/commit/75bb135f8c795dfdcbe810c698419374b16e6149))
* Add UI deployment example and Taskfile for Inference Gateway ([#64](https://github.com/inference-gateway/inference-gateway/issues/64)) ([1ce4d27](https://github.com/inference-gateway/inference-gateway/commit/1ce4d27a08688f4bed5afa66a45e16475129bf10))
* **examples:** Docker compose examples ([#62](https://github.com/inference-gateway/inference-gateway/issues/62)) ([164e867](https://github.com/inference-gateway/inference-gateway/commit/164e8672cf55c7ba9b5e5ea2d0b07153225de790))
* **fix:** Update Inference Gateway UI helm chart version to 0.5.0 ([98b4396](https://github.com/inference-gateway/inference-gateway/commit/98b4396994f830e8028624c603ed6b60f26ed7b9))

### 🔒 Security

* **deps:** Bump golang.org/x/crypto from 0.32.0 to 0.35.0 ([#65](https://github.com/inference-gateway/inference-gateway/issues/65)) ([92debd7](https://github.com/inference-gateway/inference-gateway/commit/92debd70799542ca25f36487ef95a9e42bf858f5))
* **deps:** bump golang.org/x/net from 0.34.0 to 0.36.0 ([#66](https://github.com/inference-gateway/inference-gateway/issues/66)) ([d5da4db](https://github.com/inference-gateway/inference-gateway/commit/d5da4db9d12a4b991e5ae30d1dee84d3de1876e6))

## [0.5.4](https://github.com/inference-gateway/inference-gateway/compare/v0.5.3...v0.5.4) (2025-04-14)

### 🐛 Bug Fixes

* Ensure ListModelsResponse fields are required and initialize allModels if nil ([#61](https://github.com/inference-gateway/inference-gateway/issues/61)) ([0a0211a](https://github.com/inference-gateway/inference-gateway/commit/0a0211afa9b1aae6856aa6922d87f9f642c7faa4))

## [0.5.3](https://github.com/inference-gateway/inference-gateway/compare/v0.5.2...v0.5.3) (2025-04-12)

### 🐛 Bug Fixes

* Update Helm chart references to version 0.5.0 in examples Taskfiles ([09c899e](https://github.com/inference-gateway/inference-gateway/commit/09c899ec3faf50cff1e52d0a26d582ae92b614ca))

### 📚 Documentation

* **fix:** Update Keycloak access URL in README and add Bitnami repo to Taskfile ([22597e4](https://github.com/inference-gateway/inference-gateway/commit/22597e4f9d6b8e18981be5c4a9299427c835a9c4))

## [0.5.2](https://github.com/inference-gateway/inference-gateway/compare/v0.5.1...v0.5.2) (2025-04-12)

### 🐛 Bug Fixes

* Try something - update Helm chart publishing to use latest version for non-rc tags ([f53540d](https://github.com/inference-gateway/inference-gateway/commit/f53540d6cc4972adf5b69b43143edfa336a9f228))

## [0.5.1](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0...v0.5.1) (2025-04-12)

### 🐛 Bug Fixes

* Add conditional versioning for Helm chart publishing ([543b95b](https://github.com/inference-gateway/inference-gateway/commit/543b95b5788b215cb23d8cf14f2e34d5c73d6e47))

## [0.5.0](https://github.com/inference-gateway/inference-gateway/compare/v0.4.1...v0.5.0) (2025-04-12)

### ✨ Features

* Add inference-gateway Helm chart and monitoring support ([#59](https://github.com/inference-gateway/inference-gateway/issues/59)) ([5178355](https://github.com/inference-gateway/inference-gateway/commit/51783554832425df14826a188d44f39fd00bcc05)), closes [#60](https://github.com/inference-gateway/inference-gateway/issues/60)

## [0.5.0-rc.24](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.23...v0.5.0-rc.24) (2025-04-11)

### 🐛 Bug Fixes

* Add labels to GitHub release configuration ([f4fe902](https://github.com/inference-gateway/inference-gateway/commit/f4fe902e0d791f80642ed5db8441b765bc2eddbe))

## [0.5.0-rc.23](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.22...v0.5.0-rc.23) (2025-04-11)

### 🐛 Bug Fixes

* Add TAG environment variable to sign container images job ([c82b6c8](https://github.com/inference-gateway/inference-gateway/commit/c82b6c85f430bd814986c132540b2f57057a9465))

## [0.5.0-rc.22](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.21...v0.5.0-rc.22) (2025-04-11)

### 🐛 Bug Fixes

* Signing container digest - pull the image and sign it ([aacccb9](https://github.com/inference-gateway/inference-gateway/commit/aacccb9d638b1b051ce032a40485eeeb0defa1fc))

## [0.5.0-rc.21](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.20...v0.5.0-rc.21) (2025-04-11)

### 🐛 Bug Fixes

* Remove unnecessary image tag patterns in container signing step ([5c06cdd](https://github.com/inference-gateway/inference-gateway/commit/5c06cdde60ea271d929ea718ebcbd5e0069467d4))

## [0.5.0-rc.20](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.19...v0.5.0-rc.20) (2025-04-11)

### 🐛 Bug Fixes

* Update image reference in vulnerability scanning to use env.VERSION ([2eb446f](https://github.com/inference-gateway/inference-gateway/commit/2eb446f68515bbb6c699d2889fe022523b208124))

### 🔧 Miscellaneous

* Update inference-gateway chart reference to version 0.5.0-rc.19 ([1ee2b69](https://github.com/inference-gateway/inference-gateway/commit/1ee2b694bed29c16c3db80eabb4016c185b07ec4))

## [0.5.0-rc.19](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.18...v0.5.0-rc.19) (2025-04-11)

### 🐛 Bug Fixes

* Update vulnerability scanning image reference to use VERSION environment variable ([7b3d70d](https://github.com/inference-gateway/inference-gateway/commit/7b3d70d413a2b45bb0872111fb7db8278aea4692))

## [0.5.0-rc.18](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.17...v0.5.0-rc.18) (2025-04-11)

### 🐛 Bug Fixes

* Update environment variable usage for container image tagging in artifacts.yml ([35764d3](https://github.com/inference-gateway/inference-gateway/commit/35764d30b05c38eded533d9332624b6c5b731a14))
* Update image reference format for vulnerability scanning in artifacts.yml ([2b2572c](https://github.com/inference-gateway/inference-gateway/commit/2b2572c8983fd497ab5d8067568f67ac7d0d53dc))

## [0.5.0-rc.17](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.16...v0.5.0-rc.17) (2025-04-11)

### 🐛 Bug Fixes

* Update environment variable for container image tagging in artifacts.yml ([1614673](https://github.com/inference-gateway/inference-gateway/commit/1614673df67694119a95ee1ab9f06683dbd671d9))

## [0.5.0-rc.16](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.15...v0.5.0-rc.16) (2025-04-11)

### ♻️ Improvements

* Update Docker image tag to use version instead of tag ([1854d7f](https://github.com/inference-gateway/inference-gateway/commit/1854d7f0c8c1710bbd3b717856d1c0f34c8b8ae2))

## [0.5.0-rc.15](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.14...v0.5.0-rc.15) (2025-04-11)

### ♻️ Improvements

* Remove redundant if check ([17eba04](https://github.com/inference-gateway/inference-gateway/commit/17eba04bf56361b00098dd78071841344d8f9f83))
* Update Helm chart image tag and add environment variable for development ([d3c5e65](https://github.com/inference-gateway/inference-gateway/commit/d3c5e65088d51fb72043040e214be32c6b501c3e))

### 🐛 Bug Fixes

* Correct image tag formatting in deployment.yaml ([98b687c](https://github.com/inference-gateway/inference-gateway/commit/98b687ce90481cb5b336e393f58aeebe235a9e5d))
* Update image tag in Docker configuration to use version instead of tag ([7950c24](https://github.com/inference-gateway/inference-gateway/commit/7950c24152c11fda665ec74e754be6a686294716))

### 🔧 Miscellaneous

* Move repositoryUrl and tagFormat to the correct position in .releaserc.yaml ([dc97d0f](https://github.com/inference-gateway/inference-gateway/commit/dc97d0f1e8fb1130f42fc033371b7d5ee29783f7))

## [0.5.0-rc.14](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.13...v0.5.0-rc.14) (2025-04-10)

### 🐛 Bug Fixes

* Restore id-token permission in GitHub Actions workflow - need it for signing the container images ([6b9507f](https://github.com/inference-gateway/inference-gateway/commit/6b9507f598c44c1b5fc017e52edfd6e50e511b04))
* Update Helm chart push destination to use repository owner instead of repository ([39e47a6](https://github.com/inference-gateway/inference-gateway/commit/39e47a69234bd603bfa34f8e024fcc9dbf4728b1))

## [0.5.0-rc.13](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.12...v0.5.0-rc.13) (2025-04-10)

### ♻️ Improvements

* Cleanup - Simplify GitHub Actions workflow by removing GitHub App token steps and using GITHUB_TOKEN ([23d7cf6](https://github.com/inference-gateway/inference-gateway/commit/23d7cf689b86113b7cd48d2e00bf4e60ff9a73f9))

### 🐛 Bug Fixes

* Update permissions to allow write access for contents in GitHub Actions workflow to allow it to upload security scans ([9ffd72c](https://github.com/inference-gateway/inference-gateway/commit/9ffd72cca49c60350705ea6196b2cc5884adbc2d))

## [0.5.0-rc.12](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.11...v0.5.0-rc.12) (2025-04-10)

### 🐛 Bug Fixes

* Try with the standard GITHUB access token ([fc3e555](https://github.com/inference-gateway/inference-gateway/commit/fc3e55578b0fcd9afecd1c6fc5eceff2b64f876f))
* Update appVersion in Chart.yaml during release preparation ([84f6ac6](https://github.com/inference-gateway/inference-gateway/commit/84f6ac6997b223cab7773dd604ab8e6b99ea56aa))

## [0.5.0-rc.11](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.10...v0.5.0-rc.11) (2025-04-10)

### 🔒 Security

* Comment out unnecessary permissions in artifacts workflow ([c34db50](https://github.com/inference-gateway/inference-gateway/commit/c34db5008e53f0572347029b99c27251a72783d2))

## [0.5.0-rc.10](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.9...v0.5.0-rc.10) (2025-04-10)

### 🔒 Security

* Remove unnecessary permissions from upload_artifacts job ([e3d0eb0](https://github.com/inference-gateway/inference-gateway/commit/e3d0eb07fec14117ec50ce3a8b1d91daa44230c0))

## [0.5.0-rc.9](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.8...v0.5.0-rc.9) (2025-04-10)

### ♻️ Improvements

* Debug if it's a local issue or configuration issue ([5e87d94](https://github.com/inference-gateway/inference-gateway/commit/5e87d945221c860b0ef45c135d38e76403c6cdd0))

## [0.5.0-rc.8](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.7...v0.5.0-rc.8) (2025-04-10)

### ♻️ Improvements

* Try something ([3fa7dfb](https://github.com/inference-gateway/inference-gateway/commit/3fa7dfbefd69d0e108b5538b387909f3d3e7048d))

## [0.5.0-rc.7](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.6...v0.5.0-rc.7) (2025-04-10)

### 🐛 Bug Fixes

* Remove redundant permissions from sign_containers job in artifacts workflow ([ecff024](https://github.com/inference-gateway/inference-gateway/commit/ecff024e5eebecb55ec95479489688d8c7530708))
* Remove unnecessary environment variables and options from GitHub Actions jobs ([a16f4a7](https://github.com/inference-gateway/inference-gateway/commit/a16f4a7f6667c29dd9f819412cd21e22f53d80b5))

## [0.5.0-rc.6](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.5...v0.5.0-rc.6) (2025-04-10)

### 🐛 Bug Fixes

* Add permissions for contents and packages in artifacts workflow ([9540ea3](https://github.com/inference-gateway/inference-gateway/commit/9540ea31ff239d34cf452fd2132703f63d860af0))

## [0.5.0-rc.5](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.4...v0.5.0-rc.5) (2025-04-10)

### 👷 CI

* **release:** Integrate GitHub App token management for artifact uploads and container scans ([30a5a0d](https://github.com/inference-gateway/inference-gateway/commit/30a5a0d38ae77034e418417d48cfd00edcd3d8de))

## [0.5.0-rc.4](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.3...v0.5.0-rc.4) (2025-04-10)

### 🐛 Bug Fixes

* Refactor Helm chart packaging and pushing steps in CI workflow ([ce21611](https://github.com/inference-gateway/inference-gateway/commit/ce216118fd4ef1d76b6507cd3b07d02d0388b34c))
* Update release upload commands to remove redundant 'v' prefix for version ([255852e](https://github.com/inference-gateway/inference-gateway/commit/255852ea12c86bf6e82ef4d624218be159fd1871))

## [0.5.0-rc.3](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.2...v0.5.0-rc.3) (2025-04-10)

### ✨ Features

* Enhance release workflow with GitHub App token management and artifact uploads ([1dcb38d](https://github.com/inference-gateway/inference-gateway/commit/1dcb38d75859f24a54c113bf1bf9481d2de319eb))

### 🐛 Bug Fixes

* Include Chart.yaml in assets for semantic-release ([9a7a16a](https://github.com/inference-gateway/inference-gateway/commit/9a7a16a04ea82e4d28a2b19f771d7d095c064d41))

## [0.5.0-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.5.0-rc.1...v0.5.0-rc.2) (2025-04-10)

### ✨ Features

* Add application version parameter to configuration ([c8d7057](https://github.com/inference-gateway/inference-gateway/commit/c8d7057b1e8883d19ddb312e23edc692818fb710))

### ♻️ Improvements

* Add String method to Config for improved string representation ([1d4dfda](https://github.com/inference-gateway/inference-gateway/commit/1d4dfdad0d360707522d25b6ecaeba6c38ee761a))
* Define application name and version constants; update String method to use constants ([60ffca5](https://github.com/inference-gateway/inference-gateway/commit/60ffca5b0399bfd306b257e54d8b689548b74a9c))
* Remove hardcoded application name from tests and update OpenTelemetry initialization to use constants ([0ade1c5](https://github.com/inference-gateway/inference-gateway/commit/0ade1c59fdcfc96309170513e9ee0f330aa78426))
* Remove VERSION constant and update String method to use APPLICATION_NAME constant ([3a225d4](https://github.com/inference-gateway/inference-gateway/commit/3a225d481f52dca961bbef9f57e183a377437d11))
* Run task generate - remove APPLICATION_NAME from configuration files and update related examples ([d061a84](https://github.com/inference-gateway/inference-gateway/commit/d061a8486d53496171afc567e63ff1acf06b32f5))

### 🐛 Bug Fixes

* Comment out temporarily Helm chart version update commands in release workflow ([79f99c0](https://github.com/inference-gateway/inference-gateway/commit/79f99c08f8e8f24a71526cf58993311a2a1e13f9))
* Correct indentation for prepareCmd in semantic-release configuration ([c2d4003](https://github.com/inference-gateway/inference-gateway/commit/c2d40036b16174be1cf08641d0953d14ca43f98f))
* Migrate the configuration of the linter to the latest ([1e838ed](https://github.com/inference-gateway/inference-gateway/commit/1e838ed3957be585df3a8b2aa05a011d59df3fd2))
* Update prepareCmd to reference meta.go instead of version.go in semantic-release configuration ([3dc5b7b](https://github.com/inference-gateway/inference-gateway/commit/3dc5b7bfd49f3d69343b029fc979ec99296ba51e))
* Update prepareCmd to set Helm chart version in Chart.yaml during release process ([82d222d](https://github.com/inference-gateway/inference-gateway/commit/82d222d157408760a449d875366a743ae40579a0))
* Update release assets to include version.go instead of config.go ([af509c6](https://github.com/inference-gateway/inference-gateway/commit/af509c66a1ecbec98e0afc82561715853396c218))

### 🔧 Miscellaneous

* Add debug logging for loaded configuration in debug and development environments ([36a22df](https://github.com/inference-gateway/inference-gateway/commit/36a22dfb328ccdd5df03c6a9be40c7293fd89339))
* update helm chart version to 0.5.0-rc.2 [skip ci] ([c34087b](https://github.com/inference-gateway/inference-gateway/commit/c34087b96e4cbbadcb7a9fd1a242ff1a46c14bed))
* Update Keycloak CA configmap creation to use server-side apply with dry-run so it could be executed and produce the same result in idempotent way ([9fa238e](https://github.com/inference-gateway/inference-gateway/commit/9fa238e918212f13d3c1c70978ba142978eed9a9))

### ✅ Miscellaneous

* Update image tag for inference-gateway deployment to 0.5.0-rc.1 ([0e7a88b](https://github.com/inference-gateway/inference-gateway/commit/0e7a88b52730244d7f23bee19cebbe762bec394d))

### 🔨 Miscellaneous

* Add semantic-release dry run to Taskfile for release process ([abf5ed8](https://github.com/inference-gateway/inference-gateway/commit/abf5ed8b7b040ddabec58cb27d3eafd371cb6569))

## [0.5.0-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.4.1...v0.5.0-rc.1) (2025-04-10)

### ✨ Features

* Add inference-gateway Helm chart with dependencies and monitoring support ([ebd9942](https://github.com/inference-gateway/inference-gateway/commit/ebd9942db53ea434067262ef6baf8a10acf9e23a))
* Add ingress-nginx dependency and update configurations in values.yaml, Chart.yaml, and Chart.lock default to false ([3a92e81](https://github.com/inference-gateway/inference-gateway/commit/3a92e81fe95607328a10dfc9929be24402355b0d))

### ♻️ Improvements

* Enable autoscaling for inference-gateway with updated max replicas ([69af532](https://github.com/inference-gateway/inference-gateway/commit/69af532f7d2c70d28e561b18b0699dc7e6ab63b9))
* Keep it simple - refactor code structure for improved readability and maintainability ([912361e](https://github.com/inference-gateway/inference-gateway/commit/912361e5fb8290c3825ae95c041da57ff6efb39a))

### 🐛 Bug Fixes

* Add missing installCRDs flag for cert-manager installation ([2211a0b](https://github.com/inference-gateway/inference-gateway/commit/2211a0b2ff07e6d27bd15fff0e78cb1ed561fdc5))
* Correct image tag formatting in deployment.yaml ([dd5b0b9](https://github.com/inference-gateway/inference-gateway/commit/dd5b0b9f059dac11eb9d6fa1041b4458b33013c5))
* Correct kube-prometheus-stack and grafana-operator configuration in values.yaml - this is how to update dependencies values ([0788cc2](https://github.com/inference-gateway/inference-gateway/commit/0788cc2c2abada7f00534a862117cd12224d320a))
* Remove default admin credentials for keycloakx installation ([b4fec38](https://github.com/inference-gateway/inference-gateway/commit/b4fec38662b6734de01e934ad6c27942b6c41251))
* Remove default fullnameOverride value in values.yaml ([11eec4f](https://github.com/inference-gateway/inference-gateway/commit/11eec4ff82b9a0b98d289b388c88b9303b5bb501))
* Remove fullnameOverride setting for inference-gateway installation ([318c89b](https://github.com/inference-gateway/inference-gateway/commit/318c89be51990f6d866e2acd7f773289e8440cdb))
* Update cert-manager installation flag from installCRDs to crds.enabled ([77d53fe](https://github.com/inference-gateway/inference-gateway/commit/77d53fe48f5175532e826f8313491f5ef5c04025))
* Update liveness and readiness probe paths to /health ([f063e3c](https://github.com/inference-gateway/inference-gateway/commit/f063e3c678af95b2c5e5844f981ff34ff2feaad6))
* Update liveness and readiness probe paths to /health and change ingress-nginx namespace to kube-system ([250153f](https://github.com/inference-gateway/inference-gateway/commit/250153fcc0ac2ef86d65e06e4116bbc9701b65c0))

### 🔧 Miscellaneous

* Add Bitnami PostgreSQL and update Keycloak configuration in Taskfile ([f39d232](https://github.com/inference-gateway/inference-gateway/commit/f39d23246c4d29aa9dc8269b94d870227ec0fbbd))
* Add import-realm task to Taskfile for Keycloak realm configuration ([f36fa18](https://github.com/inference-gateway/inference-gateway/commit/f36fa1846828e9a690205000bf00886a675d6faa))
* Add Keycloak resources and update ingress configuration in Taskfile ([abfc2e6](https://github.com/inference-gateway/inference-gateway/commit/abfc2e6054b78ff884dc1ec4c70252bf875a1737))
* Add more metadata to chart ([e838572](https://github.com/inference-gateway/inference-gateway/commit/e838572807eadc3475bfafc835a48f84eb7a24fd))
* Add new line at the end of the file ([c21fb92](https://github.com/inference-gateway/inference-gateway/commit/c21fb92073ca5f89118d1c14e5199f736638ac70))
* Add port configurations for loadbalancer in Cluster.yaml ([7845fae](https://github.com/inference-gateway/inference-gateway/commit/7845fae72a3e7db219d36680403e27fc4a4f7ea1))
* Add resource requests and limits for inference-gateway deployment ([fed2977](https://github.com/inference-gateway/inference-gateway/commit/fed2977975d0f2e668b561b6e3a8875b881565fd))
* Add self-signed certificate issuer and update ingress annotations for inference-gateway ([3bf0f8c](https://github.com/inference-gateway/inference-gateway/commit/3bf0f8c67161de14f8a9eeaf763846c7b7e85507))
* Hack refactor helm chart, fix the Configmap generation, add good defaults ([308bb0c](https://github.com/inference-gateway/inference-gateway/commit/308bb0c9894f9afd77e9fd69a14110722f52ff2c))
* Remove obsolete test.yaml file from hack directory ([4fdf981](https://github.com/inference-gateway/inference-gateway/commit/4fdf981e1a46e801a1cda42225faf877ccbd4a59))
* Remove persist-credentials option from GitHub checkout action ([45ad2f4](https://github.com/inference-gateway/inference-gateway/commit/45ad2f4738fd247cc7607c33c5ee7fd106ff460c))
* Update appPort and runArgs in devcontainer configuration ([c521601](https://github.com/inference-gateway/inference-gateway/commit/c521601e8511dcc88976a8bae48263e0ae139d75))
* Update grafana-operator version to v5.17.0 in Chart.yaml and Chart.lock ([29bcf76](https://github.com/inference-gateway/inference-gateway/commit/29bcf768732addc7e1ede610d98f29c5c1590a35))
* update helm chart version to 0.5.0-rc.1 [skip ci] ([0c834bf](https://github.com/inference-gateway/inference-gateway/commit/0c834bffe37c0e9b3ff1493c3a29d70e55cea26b))
* Update inference-gateway deployment with secrets and config map ([56ee561](https://github.com/inference-gateway/inference-gateway/commit/56ee561dd6ad9b71d81d4069c8b29336d99763ae))
* Update ingress host and TLS configuration for inference-gateway ([d6cfa25](https://github.com/inference-gateway/inference-gateway/commit/d6cfa250062f0ecf85c69b30a74db6e2f16e3ba8))
* Update Keycloak hostname and enhance helm deployment with CA trust configuration ([a7d4fa2](https://github.com/inference-gateway/inference-gateway/commit/a7d4fa2f779b75a2e5f29948ce8e28626b2340d1))
* Update Keycloak service references and remove obsolete port-forward task ([34758ee](https://github.com/inference-gateway/inference-gateway/commit/34758ee1948da1ab73cf76940f4c5f5945a04d64))
* Update resource names to use release-name-inference-gateway instead of ig ([ffc1b82](https://github.com/inference-gateway/inference-gateway/commit/ffc1b82942d05bf2ef9528f9aacaa599583db57b))
* Update resource requests and limits for inference-gateway ([35ebb55](https://github.com/inference-gateway/inference-gateway/commit/35ebb559b215314273fbe3b078045008d476faf2))

## [0.4.1](https://github.com/inference-gateway/inference-gateway/compare/v0.4.0...v0.4.1) (2025-04-06)

### 🐛 Bug Fixes

* Make the Inference-Gateway Clients Aware ([#58](https://github.com/inference-gateway/inference-gateway/issues/58)) ([4da9450](https://github.com/inference-gateway/inference-gateway/commit/4da94509e18ec823eb74a78f2d0b1e08088c6001))

## [0.4.0](https://github.com/inference-gateway/inference-gateway/compare/v0.3.1...v0.4.0) (2025-03-31)

### ✨ Features

* Add reasoning_content field to chunk message in OpenAPI specification ([#57](https://github.com/inference-gateway/inference-gateway/issues/57)) ([ff1c270](https://github.com/inference-gateway/inference-gateway/commit/ff1c270d3874a4419242283e83e407fd678182dd))

### 📚 Documentation

* Simplify Docker Compose UI example README and update setup instructions ([e871103](https://github.com/inference-gateway/inference-gateway/commit/e871103dd58aa9d9e48b987abfa1916ed4d2fe7b))
* Update API domain to api.inference-gateway.local and add Docker Compose UI example ([#55](https://github.com/inference-gateway/inference-gateway/issues/55)) ([7449a2d](https://github.com/inference-gateway/inference-gateway/commit/7449a2d8cc90ade416d8eb87b9d1a0d5f46c87c0))

## [0.3.1](https://github.com/inference-gateway/inference-gateway/compare/v0.3.0...v0.3.1) (2025-03-29)

### ♻️ Improvements

* Prefix model IDs with provider name for consistency across providers ([#56](https://github.com/inference-gateway/inference-gateway/issues/56)) ([5c2a752](https://github.com/inference-gateway/inference-gateway/commit/5c2a752ea920189de35110f45f37fcb373d95526))

## [0.3.0](https://github.com/inference-gateway/inference-gateway/compare/v0.2.22...v0.3.0) (2025-03-25)

### ✨ Features

* Add DeepSeek Provider ([#52](https://github.com/inference-gateway/inference-gateway/issues/52)) ([2dbdbeb](https://github.com/inference-gateway/inference-gateway/commit/2dbdbeb975a75ec888280ffc3968c14da1c39c9d))

### 📚 Documentation

* **openapi:** Update server definitions and paths for improved API structure ([#53](https://github.com/inference-gateway/inference-gateway/issues/53)) ([7816c02](https://github.com/inference-gateway/inference-gateway/commit/7816c0244552d89c08b62b338869f972f66209db))
* Update README to include H3 in provider class diagram ([082ede3](https://github.com/inference-gateway/inference-gateway/commit/082ede3a698bf7e7b410c3fc8136d534e7ed81ce))

## [0.2.22](https://github.com/inference-gateway/inference-gateway/compare/v0.2.21...v0.2.22) (2025-03-23)

### 📚 Documentation

* **openapi:** Improve schema ([#50](https://github.com/inference-gateway/inference-gateway/issues/50)) ([f1c6129](https://github.com/inference-gateway/inference-gateway/commit/f1c6129dec2de67765aeebffb459ba288d026a37))
* **openapi:** Remove nullable properties from schema definitions ([13530e2](https://github.com/inference-gateway/inference-gateway/commit/13530e2882c6f10f7987856994425e81b78f4de8))
* **openapi:** Remove required properties from CompletionUsage schema ([0f74205](https://github.com/inference-gateway/inference-gateway/commit/0f742057157a01a2d9066fb3d1d7329fe84a23d5))

### 🔧 Miscellaneous

* **docker-compose:** Update inference-gateway service to use pre-built image and remove commented-out configurations ([#49](https://github.com/inference-gateway/inference-gateway/issues/49)) ([e662799](https://github.com/inference-gateway/inference-gateway/commit/e662799e0cc635eb793dd54faf0f719b80011930))

## [0.2.21](https://github.com/inference-gateway/inference-gateway/compare/v0.2.20...v0.2.21) (2025-03-19)

### ⚠ BREAKING CHANGES

* **endpoints:** Those endpoints will no longer exists - transitioning to OpenAI compatible endpoints.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* docs(openapi): Resort the paths

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* docs: Update API endpoints in README for model retrieval and chat completions

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(routes): Remove ListAllModelsHandler and ListModelsHandler methods

These are deprecated in favor of a single handler v1/models

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor: Remove OpenAICompatible from the code names, keep it agnostic, just leave a docblock to inform it's compatible is enough

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* build: Update versions in Dockerfile and CI workflow for dependencies

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(routes): Enhance provider determination logic in ChatCompletionsHandler

Allow users to specify the prefix of the provider in the model name, simplifies configurations of Coding editors and extensions

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* docs(openapi): Add CreateCompletion endpoint and request/response schemas

Seems like the older version of this API, but some coding tools still using it, so adding the minimal of it for backward compatibility.

I assume it's like in Ollama API where you send tokens and you receive some tokens back - only the completion rather than the entire chat. Perhaps it's there for a reason because it's more efficient, less tokens needs to be passed over the connection wire. Curious to see how the IDE's is using it.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore(openapi): Correct path formatting for completions endpoint

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* docs(openai): Add the absolutely minimal endpoints and schemas needed

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* feat(api): Add CompletionsHandler endpoint for creating completions

TODO - I need to implement this so the IDE's like cursor and IDE's extensions like continue.dev will work.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore: Run task generate

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Remove unused CompletionsHandler and related OpenAPI definitions

This is a legacy endpoint and could be opt-out in different existing tools, so no need to implement it, probably for now.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore: Uncomment command to generate ProvidersCommonTypes in Taskfile

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore(codegen): Enhance code generation with new types and improved formatting logic

It works well, just need to make it work well with enums instead of hard-coding them, but for now will just hardcode them.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update base URLs for providers to include versioning

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Simplify descriptions in OpenAPI definitions for clarity

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Mark ResponseTokens and GenerateResponse as deprecated

Will remove them at the end on the cleanup stage, still need to refactor GenerateResponseTokens function.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update endpoint structure to use 'Models' and 'Chat' instead of 'List' and 'Generate'

Also remove dead code, functions for generating providers that I wanted to use but I never completed, I'll probably get back to it once there is a clear process.
Many providers now don't even need specific mutations since they became compatible with OpenAI.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Mark GenerateRequest as deprecated in OpenAPI definition

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update provider API URLs to include versioning and enhance endpoint structure

Re-implement chat completion endpoint for all providers, it's now fully OpenAI compatible.

Some providers like cohere and cloudflare didn't make the /v1/models end point compatible, only the /v1/chat/completions endpoint, which is kind of weird, so I had to create an extra compatibility also for the list endpoint.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore(api): Clean up too many comments, leave only the essentials, the code is self explanatory

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Simplify streaming API

Removed some unnecessary logic, since most providers have now OpenAI compatibility API that means no extra logic needs to be implemented, sending the response back to the client as-is, which results in better performance.

Still need to test Ollama, when the server is timing out the streaming is being closed unexpectedly, I didn't figure out how to increase the timeout on Ollama server, since it's running locally it takes longer to generate the tokens. I did find out in their documentation how to enable Debugging messages, and it's a bit clearer that my request was failing due to timeout on Ollama server. It's nowhere documented so I'll have to figure out.

Other providers works almost seamlessly. Need to write new tests with this OpenAI compatible API.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore(wip): Need to test the monitoring

Will probably continue tomorrow, seems like most providers provide token counts but not the total time etc, it's not in OpenAI specifications - only Groq provide it, I'll comment it out for now.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Enhance JSON tags and default values in API models

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update telemetry middleware and Kubernetes configurations for improved provider detection and Ollama service port

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update JSON tags to use default values properly

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Add debug logging for unknown provider in telemetry middleware

Avoid spamming the dashboard, with metrics of unknown provider, just throw a Debug message in case this happens.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Sort the commented out latency checks, will deal with this later

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update token usage handling in telemetry middleware and adjust types in OpenAPI and common types

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(docs): Simplify usage section in REST endpoints README by removing unused fields

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Enhance telemetry middleware to handle streaming responses and improve token extraction logic

I had to parse the stream in order to get the usage in the final message properly.

TODO - I need to figure out why Ollama OpenAI compatible API is not sending the usage on the final message.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Remove commented-out latency checks in telemetry middleware

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update example response content in ChatCompletionsHandler for clarity and conciseness

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Update README examples and OpenAPI schema to reflect changes in chat completions and tool call structure

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Remove default tags from go structs and set the values explicitly

Also add stream_options, so we can set ollama default token usage to true, it's set to false by default and not shown on the final SSE message - by setting it explicitly to true we get token usages from all providers.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Change model slices to use pointers for improved memory efficiency and compatibility

Cohere apparently haven't implemented stream_options so when we send the request with stream_options attributes in the payload we get 422 Unprocessable entity status. Kind of weird that they call it "Compatible" API because it's clearly not. Anyways that would be a quick patch for this special case.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Cloudflare like Cohere did a partial job in implementing compatibility for OpenAI - fixing it

Also checking for nil Usage since it's a pointer now and will be omitted on some cases.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Improve telemetry middleware logging and enforce usage tracking for streaming completions

For Usage metrics I just need the last 2 messages, this improve the speed of parsing the usage.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(docs): Update REST API examples to reflect changes in response structure and remove streaming option

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* refactor(api): Increase limit to 1000 of models in cloudflare listing of public finetuned LLMs

Strange I remember they had more LLMs but now they only serve 3

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* test(api): Add unit tests for provider registry and chat completions functionality

Signed-off-by: Eden Reich <eden.reich@gmail.com>

* chore(release): 🔖 0.3.0-rc.1 [skip ci]

## [0.3.0-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.2.20...v0.3.0-rc.1) (2025-03-19)

### ⚠ BREAKING CHANGES

* **docs:** Those endpoints will no longer exists - transitioning to OpenAI compatible endpoints.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

### ✨ Features

* **api:** Add CompletionsHandler endpoint for creating completions ([a950072](https://github.com/inference-gateway/inference-gateway/commit/a950072c7ae2d4ddcdbf765439b4040df14393be))

### ♻️ Improvements

* **api:** Add debug logging for unknown provider in telemetry middleware ([e71a596](https://github.com/inference-gateway/inference-gateway/commit/e71a596d70719778152df6180ddf13d4dc427461))
* **api:** Change model slices to use pointers for improved memory efficiency and compatibility ([8e36717](https://github.com/inference-gateway/inference-gateway/commit/8e36717a5bd0f273ece41dcd2c8181296a0f9e59))
* **api:** Cloudflare like Cohere did a partial job in implementing compatibility for OpenAI - fixing it ([971f12a](https://github.com/inference-gateway/inference-gateway/commit/971f12a171baee76513159277d333bcc9adcad3b))
* **api:** Enhance JSON tags and default values in API models ([2b3653e](https://github.com/inference-gateway/inference-gateway/commit/2b3653ea1cb57537a3953ef25cb340a3f5a9ce6b))
* **api:** Enhance telemetry middleware to handle streaming responses and improve token extraction logic ([1cd6500](https://github.com/inference-gateway/inference-gateway/commit/1cd650023d82123577d7a7a929ea7c45b2c69257))
* **api:** Improve telemetry middleware logging and enforce usage tracking for streaming completions ([d337dc6](https://github.com/inference-gateway/inference-gateway/commit/d337dc635caf9834274ff7528adedec244f4bfee))
* **api:** Increase limit to 1000 of models in cloudflare listing of public finetuned LLMs ([3279d1c](https://github.com/inference-gateway/inference-gateway/commit/3279d1cc11811ab7ae48e9dbf868b5b5ce9478bb))
* **api:** Mark GenerateRequest as deprecated in OpenAPI definition ([e7792ce](https://github.com/inference-gateway/inference-gateway/commit/e7792ce2233f6fe11fdb84eecc3d0805908a7ed3))
* **api:** Mark ResponseTokens and GenerateResponse as deprecated ([2b7fab0](https://github.com/inference-gateway/inference-gateway/commit/2b7fab04e6cd6a70d857a0c1f446d5b01bd0b227))
* **api:** Remove commented-out latency checks in telemetry middleware ([db1caec](https://github.com/inference-gateway/inference-gateway/commit/db1caece232ff708eaadfd5481aacae1fbee42d5))
* **api:** Remove default tags from go structs and set the values explicitly ([de9a778](https://github.com/inference-gateway/inference-gateway/commit/de9a778d47b3bd7c724fdf87d492e481c2eea9d7))
* **api:** Remove unused CompletionsHandler and related OpenAPI definitions ([0de13e2](https://github.com/inference-gateway/inference-gateway/commit/0de13e2c7550969b5a14d0992e12f58d1f22eaac))
* **api:** Simplify descriptions in OpenAPI definitions for clarity ([78e0d56](https://github.com/inference-gateway/inference-gateway/commit/78e0d56d620392fdf2f29485d73fec491e98a284))
* **api:** Simplify streaming API ([a736906](https://github.com/inference-gateway/inference-gateway/commit/a73690657fdd10151fbdb4a33ec47e854f139399))
* **api:** Sort the commented out latency checks, will deal with this later ([e8539fd](https://github.com/inference-gateway/inference-gateway/commit/e8539fdc0a41519ddf91b16059c0adaf26dbffce))
* **api:** Update base URLs for providers to include versioning ([abf4ba4](https://github.com/inference-gateway/inference-gateway/commit/abf4ba40698ee97ff257dcb9fa0672023f66d2c1))
* **api:** Update endpoint structure to use 'Models' and 'Chat' instead of 'List' and 'Generate' ([6c6927c](https://github.com/inference-gateway/inference-gateway/commit/6c6927c7f348016a0d065da476b64035e65dff87))
* **api:** Update example response content in ChatCompletionsHandler for clarity and conciseness ([70aa99b](https://github.com/inference-gateway/inference-gateway/commit/70aa99ba5c5e91a29186cec8a98afb04914f8c84))
* **api:** Update JSON tags to use default values properly ([f2a31b9](https://github.com/inference-gateway/inference-gateway/commit/f2a31b94fd7e8aea335bb152cc6f202902386ddc))
* **api:** Update provider API URLs to include versioning and enhance endpoint structure ([9c2bac1](https://github.com/inference-gateway/inference-gateway/commit/9c2bac1a9441d1af2f7ab19c106197f7df46d111))
* **api:** Update README examples and OpenAPI schema to reflect changes in chat completions and tool call structure ([3701968](https://github.com/inference-gateway/inference-gateway/commit/37019683518f602ede5463844954825d9b47af2b))
* **api:** Update telemetry middleware and Kubernetes configurations for improved provider detection and Ollama service port ([a111768](https://github.com/inference-gateway/inference-gateway/commit/a11176839c4bb19fab7379956225ef11a96d0323))
* **api:** Update token usage handling in telemetry middleware and adjust types in OpenAPI and common types ([550c61c](https://github.com/inference-gateway/inference-gateway/commit/550c61c8e7aa42732641e9610d5a7e38ec2d16ac))
* **docs:** Remove deprecated LLM endpoints from OpenAPI specification ([46eda1a](https://github.com/inference-gateway/inference-gateway/commit/46eda1a5f1853ef613e521de4ff830f3b974a469))
* **docs:** Simplify usage section in REST endpoints README by removing unused fields ([a47587b](https://github.com/inference-gateway/inference-gateway/commit/a47587bd4a0023efa9e27310f467c8259ec195be))
* **docs:** Update REST API examples to reflect changes in response structure and remove streaming option ([c287652](https://github.com/inference-gateway/inference-gateway/commit/c287652dce04c85c7b8f1d364ff31ae6968c7240))
* Enhance ListModelsOpenAICompatibleHandler to support multiple providers and improve error handling ([76eb371](https://github.com/inference-gateway/inference-gateway/commit/76eb3716b5193711724f182dee869c42652614e4))
* Remove OpenAICompatible from the code names, keep it agnostic, just leave a docblock to inform it's compatible is enough ([c09ebab](https://github.com/inference-gateway/inference-gateway/commit/c09ebab3102d8dc44547c3dbb77508474202a98a))
* Rename GenerateRequest to ChatCompletionsRequest and update related transformations across providers ([f87f77b](https://github.com/inference-gateway/inference-gateway/commit/f87f77b90e157ccf760c3fb86b0265fd514905e0))
* **routes:** Enhance provider determination logic in ChatCompletionsHandler ([86fcc37](https://github.com/inference-gateway/inference-gateway/commit/86fcc373288a45cf0625433e0bc4d450127ba104))
* **routes:** Remove ListAllModelsHandler and ListModelsHandler methods ([d46766a](https://github.com/inference-gateway/inference-gateway/commit/d46766a092e2c6f1e91f2f092691b8f056e7ee83))
* Run task generate ([7337868](https://github.com/inference-gateway/inference-gateway/commit/73378687a66679668117608d41efd03964a446fc))
* Update model response structure to use 'Data' and 'Object' fields same as in OpenAI ([5a4fdb7](https://github.com/inference-gateway/inference-gateway/commit/5a4fdb78599ec4c56aa33cc0a011228e5c32c1bc))

### 🐛 Bug Fixes

* **tests:** Update ListModels response structure to include 'Object' and 'OwnedBy' fields ([38004af](https://github.com/inference-gateway/inference-gateway/commit/38004afbb4eb3a76af41ed5ce9dc0111410c3757))

### 📚 Documentation

* **api:** Add ChatCompletionsOpenAICompatibleHandler for OpenAI-compatible text completions ([e401164](https://github.com/inference-gateway/inference-gateway/commit/e40116496762b52f730e2757a8b3b776b6457313))
* **openai:** Add the absolutely minimal endpoints and schemas needed ([2ace1d6](https://github.com/inference-gateway/inference-gateway/commit/2ace1d61a37caa092f31a2b1687f5995c477c953))
* **openapi:** Add CreateCompletion endpoint and request/response schemas ([6871bf3](https://github.com/inference-gateway/inference-gateway/commit/6871bf3e26adde400eceef014d7327649e2e85ce))
* **openapi:** Resort the paths ([f06009d](https://github.com/inference-gateway/inference-gateway/commit/f06009d7b651baf10e005e621686c509c33d1050))
* Update API endpoints in README for model retrieval and chat completions ([40157f9](https://github.com/inference-gateway/inference-gateway/commit/40157f9a663e21e13a2ba0a3e818a321172fda8d))
* Update example API request in README for chat completions ([9df10f9](https://github.com/inference-gateway/inference-gateway/commit/9df10f9320d3d5f3c562ce21e83a715d0fa46136))
* Update ListModelsOpenAICompatibleHandler documentation to clarify endpoint usage and response format ([b8fa8eb](https://github.com/inference-gateway/inference-gateway/commit/b8fa8eb21a34c512fd9a21442dad78b47697ee41))
* Update README with new endpoint URLs for model listing ([a3798a4](https://github.com/inference-gateway/inference-gateway/commit/a3798a431cecaa88214447d6804439ddb2cc1853))

### 🔧 Miscellaneous

* **api:** Clean up too many comments, leave only the essentials, the code is self explanatory ([fc6dafe](https://github.com/inference-gateway/inference-gateway/commit/fc6dafece932076e2230d17b3c86e6a9bc306919))
* **codegen:** Enhance code generation with new types and improved formatting logic ([10dc8f4](https://github.com/inference-gateway/inference-gateway/commit/10dc8f4c4940a70acc0b9aff56eeb78fb97a55f8))
* **openapi:** Correct path formatting for completions endpoint ([c15d27a](https://github.com/inference-gateway/inference-gateway/commit/c15d27a6f7c705f605e198077a8b8791953c77a8))
* Run task generate ([50b0bf6](https://github.com/inference-gateway/inference-gateway/commit/50b0bf6131759a1a967c945a35c7084b36e63cab))
* Run task generate ([37bdd36](https://github.com/inference-gateway/inference-gateway/commit/37bdd36e17695acb53508a52aed7ae2878f0f32b))
* Uncomment command to generate ProvidersCommonTypes in Taskfile ([76f608e](https://github.com/inference-gateway/inference-gateway/commit/76f608e219e2b098fc110431b2b9e7f029a67ed1))
* **wip:** Need to test the monitoring ([3b5de6d](https://github.com/inference-gateway/inference-gateway/commit/3b5de6d2eaff97efa07ba5063b9e5cfdca7f69ca))

### ✅ Miscellaneous

* Add additional tests to routes and break down tests by route ([d6504ce](https://github.com/inference-gateway/inference-gateway/commit/d6504ce292c7b6d06ba44556a38751467ac5cf2f))
* **api:** Add unit tests for provider registry and chat completions functionality ([f6764c5](https://github.com/inference-gateway/inference-gateway/commit/f6764c5fa7de874a5005e4f4a0a31075a5a58441))

### 🔨 Miscellaneous

* Update versions in Dockerfile and CI workflow for dependencies ([08269a2](https://github.com/inference-gateway/inference-gateway/commit/08269a28cbeaffd5552933c2be1f3d7336b25fa4))

### 🐛 Bug Fixes

* **endpoints:** Make the Inference Gateway more compatible with existing software that supports OpenAI  ([#45](https://github.com/inference-gateway/inference-gateway/issues/45)) ([2c0b13c](https://github.com/inference-gateway/inference-gateway/commit/2c0b13c0d14107fea5091a6a1d20a8533cda1911))

## [0.3.0-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.2.20...v0.3.0-rc.1) (2025-03-19)

### ⚠ BREAKING CHANGES

* **docs:** Those endpoints will no longer exists - transitioning to OpenAI compatible endpoints.

Signed-off-by: Eden Reich <eden.reich@gmail.com>

### ✨ Features

* **api:** Add CompletionsHandler endpoint for creating completions ([a950072](https://github.com/inference-gateway/inference-gateway/commit/a950072c7ae2d4ddcdbf765439b4040df14393be))

### ♻️ Improvements

* **api:** Add debug logging for unknown provider in telemetry middleware ([e71a596](https://github.com/inference-gateway/inference-gateway/commit/e71a596d70719778152df6180ddf13d4dc427461))
* **api:** Change model slices to use pointers for improved memory efficiency and compatibility ([8e36717](https://github.com/inference-gateway/inference-gateway/commit/8e36717a5bd0f273ece41dcd2c8181296a0f9e59))
* **api:** Cloudflare like Cohere did a partial job in implementing compatibility for OpenAI - fixing it ([971f12a](https://github.com/inference-gateway/inference-gateway/commit/971f12a171baee76513159277d333bcc9adcad3b))
* **api:** Enhance JSON tags and default values in API models ([2b3653e](https://github.com/inference-gateway/inference-gateway/commit/2b3653ea1cb57537a3953ef25cb340a3f5a9ce6b))
* **api:** Enhance telemetry middleware to handle streaming responses and improve token extraction logic ([1cd6500](https://github.com/inference-gateway/inference-gateway/commit/1cd650023d82123577d7a7a929ea7c45b2c69257))
* **api:** Improve telemetry middleware logging and enforce usage tracking for streaming completions ([d337dc6](https://github.com/inference-gateway/inference-gateway/commit/d337dc635caf9834274ff7528adedec244f4bfee))
* **api:** Increase limit to 1000 of models in cloudflare listing of public finetuned LLMs ([3279d1c](https://github.com/inference-gateway/inference-gateway/commit/3279d1cc11811ab7ae48e9dbf868b5b5ce9478bb))
* **api:** Mark GenerateRequest as deprecated in OpenAPI definition ([e7792ce](https://github.com/inference-gateway/inference-gateway/commit/e7792ce2233f6fe11fdb84eecc3d0805908a7ed3))
* **api:** Mark ResponseTokens and GenerateResponse as deprecated ([2b7fab0](https://github.com/inference-gateway/inference-gateway/commit/2b7fab04e6cd6a70d857a0c1f446d5b01bd0b227))
* **api:** Remove commented-out latency checks in telemetry middleware ([db1caec](https://github.com/inference-gateway/inference-gateway/commit/db1caece232ff708eaadfd5481aacae1fbee42d5))
* **api:** Remove default tags from go structs and set the values explicitly ([de9a778](https://github.com/inference-gateway/inference-gateway/commit/de9a778d47b3bd7c724fdf87d492e481c2eea9d7))
* **api:** Remove unused CompletionsHandler and related OpenAPI definitions ([0de13e2](https://github.com/inference-gateway/inference-gateway/commit/0de13e2c7550969b5a14d0992e12f58d1f22eaac))
* **api:** Simplify descriptions in OpenAPI definitions for clarity ([78e0d56](https://github.com/inference-gateway/inference-gateway/commit/78e0d56d620392fdf2f29485d73fec491e98a284))
* **api:** Simplify streaming API ([a736906](https://github.com/inference-gateway/inference-gateway/commit/a73690657fdd10151fbdb4a33ec47e854f139399))
* **api:** Sort the commented out latency checks, will deal with this later ([e8539fd](https://github.com/inference-gateway/inference-gateway/commit/e8539fdc0a41519ddf91b16059c0adaf26dbffce))
* **api:** Update base URLs for providers to include versioning ([abf4ba4](https://github.com/inference-gateway/inference-gateway/commit/abf4ba40698ee97ff257dcb9fa0672023f66d2c1))
* **api:** Update endpoint structure to use 'Models' and 'Chat' instead of 'List' and 'Generate' ([6c6927c](https://github.com/inference-gateway/inference-gateway/commit/6c6927c7f348016a0d065da476b64035e65dff87))
* **api:** Update example response content in ChatCompletionsHandler for clarity and conciseness ([70aa99b](https://github.com/inference-gateway/inference-gateway/commit/70aa99ba5c5e91a29186cec8a98afb04914f8c84))
* **api:** Update JSON tags to use default values properly ([f2a31b9](https://github.com/inference-gateway/inference-gateway/commit/f2a31b94fd7e8aea335bb152cc6f202902386ddc))
* **api:** Update provider API URLs to include versioning and enhance endpoint structure ([9c2bac1](https://github.com/inference-gateway/inference-gateway/commit/9c2bac1a9441d1af2f7ab19c106197f7df46d111))
* **api:** Update README examples and OpenAPI schema to reflect changes in chat completions and tool call structure ([3701968](https://github.com/inference-gateway/inference-gateway/commit/37019683518f602ede5463844954825d9b47af2b))
* **api:** Update telemetry middleware and Kubernetes configurations for improved provider detection and Ollama service port ([a111768](https://github.com/inference-gateway/inference-gateway/commit/a11176839c4bb19fab7379956225ef11a96d0323))
* **api:** Update token usage handling in telemetry middleware and adjust types in OpenAPI and common types ([550c61c](https://github.com/inference-gateway/inference-gateway/commit/550c61c8e7aa42732641e9610d5a7e38ec2d16ac))
* **docs:** Remove deprecated LLM endpoints from OpenAPI specification ([46eda1a](https://github.com/inference-gateway/inference-gateway/commit/46eda1a5f1853ef613e521de4ff830f3b974a469))
* **docs:** Simplify usage section in REST endpoints README by removing unused fields ([a47587b](https://github.com/inference-gateway/inference-gateway/commit/a47587bd4a0023efa9e27310f467c8259ec195be))
* **docs:** Update REST API examples to reflect changes in response structure and remove streaming option ([c287652](https://github.com/inference-gateway/inference-gateway/commit/c287652dce04c85c7b8f1d364ff31ae6968c7240))
* Enhance ListModelsOpenAICompatibleHandler to support multiple providers and improve error handling ([76eb371](https://github.com/inference-gateway/inference-gateway/commit/76eb3716b5193711724f182dee869c42652614e4))
* Remove OpenAICompatible from the code names, keep it agnostic, just leave a docblock to inform it's compatible is enough ([c09ebab](https://github.com/inference-gateway/inference-gateway/commit/c09ebab3102d8dc44547c3dbb77508474202a98a))
* Rename GenerateRequest to ChatCompletionsRequest and update related transformations across providers ([f87f77b](https://github.com/inference-gateway/inference-gateway/commit/f87f77b90e157ccf760c3fb86b0265fd514905e0))
* **routes:** Enhance provider determination logic in ChatCompletionsHandler ([86fcc37](https://github.com/inference-gateway/inference-gateway/commit/86fcc373288a45cf0625433e0bc4d450127ba104))
* **routes:** Remove ListAllModelsHandler and ListModelsHandler methods ([d46766a](https://github.com/inference-gateway/inference-gateway/commit/d46766a092e2c6f1e91f2f092691b8f056e7ee83))
* Run task generate ([7337868](https://github.com/inference-gateway/inference-gateway/commit/73378687a66679668117608d41efd03964a446fc))
* Update model response structure to use 'Data' and 'Object' fields same as in OpenAI ([5a4fdb7](https://github.com/inference-gateway/inference-gateway/commit/5a4fdb78599ec4c56aa33cc0a011228e5c32c1bc))

### 🐛 Bug Fixes

* **tests:** Update ListModels response structure to include 'Object' and 'OwnedBy' fields ([38004af](https://github.com/inference-gateway/inference-gateway/commit/38004afbb4eb3a76af41ed5ce9dc0111410c3757))

### 📚 Documentation

* **api:** Add ChatCompletionsOpenAICompatibleHandler for OpenAI-compatible text completions ([e401164](https://github.com/inference-gateway/inference-gateway/commit/e40116496762b52f730e2757a8b3b776b6457313))
* **openai:** Add the absolutely minimal endpoints and schemas needed ([2ace1d6](https://github.com/inference-gateway/inference-gateway/commit/2ace1d61a37caa092f31a2b1687f5995c477c953))
* **openapi:** Add CreateCompletion endpoint and request/response schemas ([6871bf3](https://github.com/inference-gateway/inference-gateway/commit/6871bf3e26adde400eceef014d7327649e2e85ce))
* **openapi:** Resort the paths ([f06009d](https://github.com/inference-gateway/inference-gateway/commit/f06009d7b651baf10e005e621686c509c33d1050))
* Update API endpoints in README for model retrieval and chat completions ([40157f9](https://github.com/inference-gateway/inference-gateway/commit/40157f9a663e21e13a2ba0a3e818a321172fda8d))
* Update example API request in README for chat completions ([9df10f9](https://github.com/inference-gateway/inference-gateway/commit/9df10f9320d3d5f3c562ce21e83a715d0fa46136))
* Update ListModelsOpenAICompatibleHandler documentation to clarify endpoint usage and response format ([b8fa8eb](https://github.com/inference-gateway/inference-gateway/commit/b8fa8eb21a34c512fd9a21442dad78b47697ee41))
* Update README with new endpoint URLs for model listing ([a3798a4](https://github.com/inference-gateway/inference-gateway/commit/a3798a431cecaa88214447d6804439ddb2cc1853))

### 🔧 Miscellaneous

* **api:** Clean up too many comments, leave only the essentials, the code is self explanatory ([fc6dafe](https://github.com/inference-gateway/inference-gateway/commit/fc6dafece932076e2230d17b3c86e6a9bc306919))
* **codegen:** Enhance code generation with new types and improved formatting logic ([10dc8f4](https://github.com/inference-gateway/inference-gateway/commit/10dc8f4c4940a70acc0b9aff56eeb78fb97a55f8))
* **openapi:** Correct path formatting for completions endpoint ([c15d27a](https://github.com/inference-gateway/inference-gateway/commit/c15d27a6f7c705f605e198077a8b8791953c77a8))
* Run task generate ([50b0bf6](https://github.com/inference-gateway/inference-gateway/commit/50b0bf6131759a1a967c945a35c7084b36e63cab))
* Run task generate ([37bdd36](https://github.com/inference-gateway/inference-gateway/commit/37bdd36e17695acb53508a52aed7ae2878f0f32b))
* Uncomment command to generate ProvidersCommonTypes in Taskfile ([76f608e](https://github.com/inference-gateway/inference-gateway/commit/76f608e219e2b098fc110431b2b9e7f029a67ed1))
* **wip:** Need to test the monitoring ([3b5de6d](https://github.com/inference-gateway/inference-gateway/commit/3b5de6d2eaff97efa07ba5063b9e5cfdca7f69ca))

### ✅ Miscellaneous

* Add additional tests to routes and break down tests by route ([d6504ce](https://github.com/inference-gateway/inference-gateway/commit/d6504ce292c7b6d06ba44556a38751467ac5cf2f))
* **api:** Add unit tests for provider registry and chat completions functionality ([f6764c5](https://github.com/inference-gateway/inference-gateway/commit/f6764c5fa7de874a5005e4f4a0a31075a5a58441))

### 🔨 Miscellaneous

* Update versions in Dockerfile and CI workflow for dependencies ([08269a2](https://github.com/inference-gateway/inference-gateway/commit/08269a28cbeaffd5552933c2be1f3d7336b25fa4))

## [0.2.20](https://github.com/inference-gateway/inference-gateway/compare/v0.2.19...v0.2.20) (2025-03-10)

### 👷 CI

* **cleanup:** Remove redundant step in workflow ([#43](https://github.com/inference-gateway/inference-gateway/issues/43)) ([95c083e](https://github.com/inference-gateway/inference-gateway/commit/95c083e3eb4f559edfaff7dce7fb3f6046e62d71))

## [0.2.20-rc.3](https://github.com/inference-gateway/inference-gateway/compare/v0.2.20-rc.2...v0.2.20-rc.3) (2025-03-10)

### 👷 CI

* **release:** update semantic-release to version 24.2.3 ([d22d27d](https://github.com/inference-gateway/inference-gateway/commit/d22d27dfa88cbc790247a661fd67fe446ec04207))

## [0.2.20-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.2.20-rc.1...v0.2.20-rc.2) (2025-03-10)

### 👷 CI

* **release:** Remove git user configuration step from release workflow ([5f032e7](https://github.com/inference-gateway/inference-gateway/commit/5f032e703f9fd4b028956bb3f8f2058c37859b13))

## [0.2.20-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.2.19...v0.2.20-rc.1) (2025-03-10)

### 👷 CI

* **release:** Add output logging for version determination error ([125c5df](https://github.com/inference-gateway/inference-gateway/commit/125c5df680f2b733e32257f22579c4cc775ae07b))
* **release:** Enable caching for Go setup in release workflow ([f99aa3b](https://github.com/inference-gateway/inference-gateway/commit/f99aa3bd0fadfe1967c3b168ab5908655710911e))
* **release:** Remove git user configuration step from workflow ([1d70b32](https://github.com/inference-gateway/inference-gateway/commit/1d70b3264980ab328f4c37f18be80393ef4d31f6))
* **release:** Revert, check whether this was breaking ([479f678](https://github.com/inference-gateway/inference-gateway/commit/479f6782e55c017c5ea4b11fe1b348ee75d77c0e))
* **release:** Use variable for bot email in release workflow ([b9ac6af](https://github.com/inference-gateway/inference-gateway/commit/b9ac6afef86a8f408e20196cf7a95e65d2855c56))

## [0.2.19](https://github.com/inference-gateway/inference-gateway/compare/v0.2.18...v0.2.19) (2025-03-10)

### 👷 CI

* **release:** Add container image scanning and signing steps to release workflow ([#41](https://github.com/inference-gateway/inference-gateway/issues/41)) ([a87895a](https://github.com/inference-gateway/inference-gateway/commit/a87895acaf29fc74c2e81859741e9ce99855f9c1))

### 🔧 Miscellaneous

* **todo:** Add step to sign container images in release workflow ([1df3cc0](https://github.com/inference-gateway/inference-gateway/commit/1df3cc0e6f138c042e69cf85199dba9deb24e83a))

## [0.2.19-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.2.18...v0.2.19-rc.1) (2025-03-10)

### 👷 CI

* **release:** Add container image scanning and signing steps to release workflow ([46071f1](https://github.com/inference-gateway/inference-gateway/commit/46071f1d7ac30f9c7b292cc2bc7e50dbed20852c))

### 🔧 Miscellaneous

* **todo:** Add step to sign container images in release workflow ([1df3cc0](https://github.com/inference-gateway/inference-gateway/commit/1df3cc0e6f138c042e69cf85199dba9deb24e83a))

## [0.2.18](https://github.com/inference-gateway/inference-gateway/compare/v0.2.17...v0.2.18) (2025-03-10)

### 🐛 Bug Fixes

* **release:** Correct version extraction regex to include 'v' prefix ([79a910f](https://github.com/inference-gateway/inference-gateway/commit/79a910f54120bd3b7f2d73756d55f8d12b19dcf6))
* **release:** Update version extraction to remove 'v' prefix and adjust image push command ([3e99f6f](https://github.com/inference-gateway/inference-gateway/commit/3e99f6f634d45618adffae2caa8ccb8be044a888))

## [0.2.17](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16...v0.2.17) (2025-03-10)

### 👷 CI

* Add step to push container images in release workflow ([e72c480](https://github.com/inference-gateway/inference-gateway/commit/e72c480e59531931aec286d0f74e8fe8f6e84b3e))

## [0.2.16](https://github.com/inference-gateway/inference-gateway/compare/v0.2.15...v0.2.16) (2025-03-10)

### 👷 CI

* Change release trigger to manual workflow dispatch ([a93ff17](https://github.com/inference-gateway/inference-gateway/commit/a93ff172f8d34b398ba55da3c127b68339a83a3b))
* Improve release workflow with semantic release auto versioning and changelog generation ([#40](https://github.com/inference-gateway/inference-gateway/issues/40)) ([cd7045c](https://github.com/inference-gateway/inference-gateway/commit/cd7045cd5c7c15990be8ff173f497653730d44ec))

### 📚 Documentation

* Add tool-use support and streaming responses to README ([af990a3](https://github.com/inference-gateway/inference-gateway/commit/af990a371142b726142beb06a08a11552a7abc58))
* Enhance diagram in README ([f98c3ff](https://github.com/inference-gateway/inference-gateway/commit/f98c3ff37b4084daa734c4b812598df60654afb8))
* **examples:** Add TLS configuration setup example for Inference Gateway ([#39](https://github.com/inference-gateway/inference-gateway/issues/39)) ([844df89](https://github.com/inference-gateway/inference-gateway/commit/844df89a5e335419e3d62e1d9240016e36c485d8))
* **fix:** Table was broken, fixed it ([a059a78](https://github.com/inference-gateway/inference-gateway/commit/a059a780f18c06eb2d1c2967e7c6d34fbe8921fd))
* Update OpenTelemetry description for clarity, keep it short and concise ([bd51700](https://github.com/inference-gateway/inference-gateway/commit/bd5170064d20869191c8e35aba5c4f4123ab1994))

## [0.2.16-rc.13](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.12...v0.2.16-rc.13) (2025-03-10)

### 🔨 Miscellaneous

* Add completions for GoReleaser and GitHub CLI in Zsh configuration ([ae70f5b](https://github.com/inference-gateway/inference-gateway/commit/ae70f5b364a38dfd80eab7f916b02d8752824709))
* Update archive formats in GoReleaser configuration ([8021a3b](https://github.com/inference-gateway/inference-gateway/commit/8021a3bd2b6f879644619616a58e8c643f109293))

## [0.2.16-rc.12](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.11...v0.2.16-rc.12) (2025-03-10)

### 👷 CI

* Update Docker login method for GitHub Container Registry ([4fc2ddf](https://github.com/inference-gateway/inference-gateway/commit/4fc2ddfd8805d5435b800d1d1f91f9ef0fd7c0d2))
* Update GoReleaser version to v2.7.0 in Dockerfile and release workflow ([7e2ab47](https://github.com/inference-gateway/inference-gateway/commit/7e2ab47cfe9155cc5ba70644b06f426cf7207c59))

## [0.2.16-rc.11](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.10...v0.2.16-rc.11) (2025-03-10)

### 👷 CI

* Remove fetching of latest tags from release workflow ([88a231b](https://github.com/inference-gateway/inference-gateway/commit/88a231b5778e7ef8b97de07b48b0575cfdeb9b1d))

## [0.2.16-rc.10](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.9...v0.2.16-rc.10) (2025-03-10)

### 👷 CI

* Move all permissions to the top and configure gpg key for verified commits by bot ([f1731d8](https://github.com/inference-gateway/inference-gateway/commit/f1731d81cbd0bcaf4db60c175d2e4da25154048c))

## [0.2.16-rc.9](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.8...v0.2.16-rc.9) (2025-03-10)

### 👷 CI

* Enhance release workflow to skip directories during upload and conditionally upload checksums ([be141fa](https://github.com/inference-gateway/inference-gateway/commit/be141fa5b4e5c9810368ec37f953d845fdf0050e))

## [0.2.16-rc.8](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.7...v0.2.16-rc.8) (2025-03-10)

### 👷 CI

* Add permissions for package management in release workflow ([398df4d](https://github.com/inference-gateway/inference-gateway/commit/398df4dca292f3fc35b81581f50d7a16d91d62fd))
* Update release workflow to skip announce and publish, and upload artifacts ([2722bdb](https://github.com/inference-gateway/inference-gateway/commit/2722bdbd5566792252a5dc9de4f06870ec3392fa))

### 🔧 Miscellaneous

* **goreleaser:** Update release mode to keep existing release created by semantic-release ([5424528](https://github.com/inference-gateway/inference-gateway/commit/5424528c2d50d1881a0e58d8ea5142034e709753))
* **release:** 🔖 0.2.16-rc.8 [skip ci] ([50845f0](https://github.com/inference-gateway/inference-gateway/commit/50845f08c39b940139e8f66cc970ed568e8357db))
* **release:** 🔖 0.2.16-rc.8 [skip ci] ([30d0102](https://github.com/inference-gateway/inference-gateway/commit/30d01026744364e4caa00709ebe516aae070c20d))

## [0.2.16-rc.8](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.7...v0.2.16-rc.8) (2025-03-10)

### 👷 CI

* Add permissions for package management in release workflow ([398df4d](https://github.com/inference-gateway/inference-gateway/commit/398df4dca292f3fc35b81581f50d7a16d91d62fd))

### 🔧 Miscellaneous

* **goreleaser:** Update release mode to keep existing release created by semantic-release ([5424528](https://github.com/inference-gateway/inference-gateway/commit/5424528c2d50d1881a0e58d8ea5142034e709753))
* **release:** 🔖 0.2.16-rc.8 [skip ci] ([30d0102](https://github.com/inference-gateway/inference-gateway/commit/30d01026744364e4caa00709ebe516aae070c20d))

## [0.2.16-rc.8](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.7...v0.2.16-rc.8) (2025-03-10)

### 👷 CI

* Add permissions for package management in release workflow ([398df4d](https://github.com/inference-gateway/inference-gateway/commit/398df4dca292f3fc35b81581f50d7a16d91d62fd))

## [0.2.16-rc.7](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.6...v0.2.16-rc.7) (2025-03-10)

### 👷 CI

* Update Docker image templates to conditionally use 'latest' tag for non-rc versions ([26dc8d7](https://github.com/inference-gateway/inference-gateway/commit/26dc8d7e122b11adaca231aa21c56b003ac896ca))

## [0.2.16-rc.6](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.5...v0.2.16-rc.6) (2025-03-10)

### 👷 CI

* Add GitHub CLI installation to the development container ([5977da6](https://github.com/inference-gateway/inference-gateway/commit/5977da692c5605bf9fa1cb6a6cedac526b781db5))
* Remove version tagging from GoReleaser command in release workflow ([86a99ae](https://github.com/inference-gateway/inference-gateway/commit/86a99ae2b8bed4db68d767e4fb84962ac303705f))
* Update release version format to include 'v' prefix ([4cc3638](https://github.com/inference-gateway/inference-gateway/commit/4cc3638b86192e46916bcf76359382763e52cecb))

## [0.2.16-rc.5](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.4...v0.2.16-rc.5) (2025-03-10)

### 👷 CI

* **fix:** Fetch the current ref which is the branch name then I should have the tags ([adf0318](https://github.com/inference-gateway/inference-gateway/commit/adf031896c74d657ad89dfdb0a2c3f4555f54cf2))

## [0.2.16-rc.4](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.3...v0.2.16-rc.4) (2025-03-10)

### 👷 CI

* Fetch latest tags and update goreleaser command to include version tagging ([2b8bbd0](https://github.com/inference-gateway/inference-gateway/commit/2b8bbd0d1138e9da21fe73c0b281b96f6ebbdc09))

## [0.2.16-rc.3](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.2...v0.2.16-rc.3) (2025-03-10)

### 👷 CI

* Remove git tag and push commands from release workflow ([8ff650e](https://github.com/inference-gateway/inference-gateway/commit/8ff650ec59abe5fa84483a33df5f26389bc6d861))

## [0.2.16-rc.2](https://github.com/inference-gateway/inference-gateway/compare/v0.2.16-rc.1...v0.2.16-rc.2) (2025-03-10)

### 👷 CI

* Add version tagging and push to release workflow ([194e6b9](https://github.com/inference-gateway/inference-gateway/commit/194e6b973dd2a6ba9dd74860656981b2107b2465))

## [0.2.16-rc.1](https://github.com/inference-gateway/inference-gateway/compare/v0.2.15...v0.2.16-rc.1) (2025-03-10)

### 👷 CI

* Change release workflow trigger from manual to push temporarily to test the new workflow ([e94856b](https://github.com/inference-gateway/inference-gateway/commit/e94856bab87eac3396cb8643ab7e846a1ac8fda0))
* Refactor release workflow and add semantic release configuration ([b82b2b1](https://github.com/inference-gateway/inference-gateway/commit/b82b2b105719347156e8c9061ceee0060632042d))

### 📚 Documentation

* Add tool-use support and streaming responses to README ([af990a3](https://github.com/inference-gateway/inference-gateway/commit/af990a371142b726142beb06a08a11552a7abc58))
* Enhance diagram in README ([f98c3ff](https://github.com/inference-gateway/inference-gateway/commit/f98c3ff37b4084daa734c4b812598df60654afb8))
* **examples:** Add TLS configuration setup example for Inference Gateway ([#39](https://github.com/inference-gateway/inference-gateway/issues/39)) ([844df89](https://github.com/inference-gateway/inference-gateway/commit/844df89a5e335419e3d62e1d9240016e36c485d8))
* **fix:** Table was broken, fixed it ([a059a78](https://github.com/inference-gateway/inference-gateway/commit/a059a780f18c06eb2d1c2967e7c6d34fbe8921fd))
* Update OpenTelemetry description for clarity, keep it short and concise ([bd51700](https://github.com/inference-gateway/inference-gateway/commit/bd5170064d20869191c8e35aba5c4f4123ab1994))
