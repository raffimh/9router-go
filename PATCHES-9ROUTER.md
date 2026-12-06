# 9Router fork patches, ported to 9router-go

This branch (`patched`) carries the behavior of the Node fork `raffimh/9router`
patches **P1–P13** on top of `luqman-v1/9router-go`. The Node patches edit
minified Next.js chunks, so they cannot be applied here; what is ported is the
behavior, in Go source, with tests.

Base: `main` @ `1.9.18-exp.11`. Rebase this branch on each upstream release
rather than merging release tags into a long-lived diff.

## Status map

| Node patch | Behavior | Status in 9router-go |
|---|---|---|
| P1 | reasoning-only stream guard + antigravity envelope unwrap | **Partly native.** Antigravity/`response.candidates` unwrapping and the combo empty-content retry exist (`internal/handlers/chat/combo_empty_content_test.go`). There is no "turn ended with reasoning but no content" rewrite at the SSE layer; a client that sets a tiny `max_tokens` can still get an empty `content` after reasoning. Not ported 1:1 — see *Known gaps*. |
| P2 | finalize usage when the client disconnects mid-stream | **Native.** `internal/handlers/chat/cancel_partial_usage_test.go` pins the contract (canceled turn recorded as an error, not billed). |
| P3 | `view_image` output: Responses → OpenAI tool output keeps images | **Native.** `internal/handlers/chat/request_test.go` ("Image inside tool_result … tool message + follow-up user message with image_url"). |
| P4 | `view_image` inlineData: OpenAI → Gemini tool result keeps images | **Native**, same translator path as P3 (`legacy_media.go`, `image_prefetch_*`). |
| P5 | responses usage in `response.completed` | **Native** / superseded upstream in Node v0.5.86; Go reads provider usage directly. |
| P6 | Dracula theme: CSS variables | **Not ported.** The dashboard is Svelte and ships light/dark tokens only (`web/src/lib/ui/ThemeToggle.svelte`). Adding a third theme touches every token; out of scope for routing compatibility. |
| P7 | Dracula theme: theme-store chunk + 3-state toggle | Same as P6. |
| P8 | retired (Qoder quota-112) | n/a — retired upstream. |
| P9 | River `deepseek-v4.1-flash` must keep native vision + 1M window | **Native.** `internal/providers/caps_pattern.go` (`*deepseek-v4.*` → `Vision: true`, 1M/128k) and `caps_tables.go` (`deepseek-v4.1-flash` → 1M/384k). No negative row to remove. |
| P12 | `inferhub-image` media provider (adapter + catalog entry + `defaultBody`) | **Ported here.** See below. |
| P13 | usage estimate must not count inline base64 images as text | **Not needed.** Go does not estimate prompt tokens from `JSON.stringify(body).length`; usage comes from the provider response (verified: a `/v1/chat/completions` turn logged `prompt=35` exactly). |

## P12 in this branch

Five files make `inferhub-image` addressable end to end:

| File | Change |
|---|---|
| `internal/providers/providers.go` | new `ProviderConfig.DefaultBody map[string]any` |
| `internal/providers/providers_known.go` | `inferhub-image` entry: `ImageURL`, bearer auth, `DefaultBody{complexity:"medium"}` |
| `internal/providers/registry_models.go` | four models: `cx/gpt-image-2-codex`, `gpt-image-2-codex`, `cbcn/hunyuan-image-alpha`, `alitp/qwen-image-3.0-pro` |
| `internal/providers/provider_registry.go` | dashboard metadata: name `Inferhub`, icon `image`, `serviceKinds: ["image"]` |
| `internal/handlers/chat/multimodal.go` + `internal/handlerutil/response.go` | merge `DefaultBody` into the forwarded body for keys the client did not set (client value, including `null`, wins) |

Resulting surface:

- `GET /v1/models/image` lists `inferhub-image/<model>` (round-trippable id).
- `POST /v1/images/generations {"model":"inferhub-image/alitp/qwen-image-3.0-pro"}` forwards to
  `https://api.inferhub.dev/v1/images/generations` with the connection's bearer key and
  `complexity: "medium"` when the client omitted it.
- Existing `providerConnections` rows with `provider = "inferhub-image"` work unchanged — the shared DB
  already has them, so no re-entry of the API key.

## Build and test

```bash
go test ./internal/providers/ ./internal/handlerutil/ ./internal/handlers/chat/
go build ./cmd/9router-go
```

The checked-in tree has no `web/dist` (it is generated), so a full binary build
uses the repository Dockerfile:

```bash
docker build -t 9router-go:patched .
```

or, with the web assets built once:

```bash
cd web && bun install && bun run build && cd ..
go build -ldflags="-s -w" -o 9router-go ./cmd/9router-go
```

Runtime check against a copy of the 9Router DB:

```bash
DATA_DIR=/path/to/copy PORT=20137 ./9router-go
curl -s -H "Authorization: Bearer $KEY" localhost:20137/v1/models/image
curl -s -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' \
  -d '{"model":"inferhub-image/alitp/qwen-image-3.0-pro","prompt":"a red cube","n":1}' \
  localhost:20137/v1/images/generations
```

## Verified

- Unit tests: `go test ./internal/providers/ ./internal/handlerutil/ ./internal/handlers/chat/ ./internal/handlers/media/`
  passes on Linux. On Windows, three pre-existing file-mode tests fail
  (`catalog_sync_atomic_test.go`, `settings_atomicwrite_test.go`) because NTFS
  reports 0666 for a 0640 file — unrelated to this branch.
- Runtime: a `linux/amd64` build was run against a copy of the production
  9Router 0.5.128 database. `GET /v1/models/image` listed exactly the four
  `inferhub-image/*` ids, a real `POST /v1/images/generations` answered 200
  with `b64_json`, and the existing combo still answered a chat request.

## Known gaps

- P1's reasoning-only rewrite is not implemented 1:1. Practical effect: a
  request whose `max_tokens` is smaller than the reasoning budget can return an
  empty `content` instead of a retryable error. Normal client budgets are far
  above that; verify with your own models before relying on very small budgets.
- Dracula theme is not carried over (dashboard dark mode instead).
- Everything else in P1–P13 is either native (P2, P3, P4, P5, P9), retired (P8)
  or unnecessary (P13).
