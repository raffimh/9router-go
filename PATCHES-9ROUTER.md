# 9Router fork patches, ported to 9router-go

This branch (`patched`) carries the behavior of the Node fork `raffimh/9router`
patches **P1–P13** on top of `luqman-v1/9router-go`. The Node patches edit
minified Next.js chunks, so they cannot be applied here; what is ported is the
behavior, in Go source, with tests.

Base: stable tag `v1.9.22` (`63f0f90c`, 28 Dec 2026). Rebase this branch on
each upstream release rather than merging release tags into a long-lived diff.
(`main` was at `1.9.23-exp.2` when this was checked; the stable line is used
here because production follows the release tag.)

## Status map

| Node patch | Behavior | Status in 9router-go |
|---|---|---|
| P1 | reasoning-only stream guard + antigravity envelope unwrap | **Ported here** for the OpenAI SSE passthrough (the antigravity envelope unwrap and combo empty-content retry were already native). Upstream #1919 now serves `reasoning_details`-only turns; the guard deliberately matches `reasoning_content`/`reasoning`/`thinking` and leaves `reasoning_details` alone, so the two do not overlap. See below. |
| P2 | finalize usage when the client disconnects mid-stream | **Native.** `internal/handlers/chat/cancel_partial_usage_test.go` pins the contract (canceled turn recorded as an error, not billed). |
| P3 | `view_image` output: Responses → OpenAI tool output keeps images | **Native.** `internal/handlers/chat/request_test.go` ("Image inside tool_result … tool message + follow-up user message with image_url"). |
| P4 | `view_image` inlineData: OpenAI → Gemini tool result keeps images | **Native**, same translator path as P3 (`legacy_media.go`, `image_prefetch_*`). |
| P5 | responses usage in `response.completed` | **Native** / superseded upstream in Node v0.5.86; Go reads provider usage directly. |
| P6 | Dracula theme: CSS variables | **Ported here.** `.dark.dracula` token block in `web/src/index.css`. |
| P7 | Dracula theme: theme-store chunk + 3-state toggle | **Ported here.** TopBar/ThemeToggle cycle dark → light → Dracula and persist it under `9router-theme`. |
| P8 | retired (Qoder quota-112) | n/a — retired upstream. |
| P9 | River `deepseek-v4.1-flash` must keep native vision + 1M window | **Native.** `internal/providers/caps_pattern.go` (`*deepseek-v4.*` → `Vision: true`, 1M/128k) and `caps_tables.go` (`deepseek-v4.1-flash` → 1M/384k). No negative row to remove. |
| P12 | `inferhub-image` media provider (adapter + catalog entry + `defaultBody`) | **Ported here.** See below. |
| P13 | usage estimate must not count inline base64 images as text | **Not needed.** Go does not estimate prompt tokens from `JSON.stringify(body).length`; usage comes from the provider response (verified: a `/v1/chat/completions` turn logged `prompt=35` exactly). |

## P1 in this branch

`internal/handlers/chat/reasoning_guard.go` watches the OpenAI SSE passthrough
(`forward_response.go`). It tracks whether a turn produced content, a tool call,
or reasoning; when the terminal chunk arrives with reasoning but no content and
no tool call, it replaces that chunk with the Node fork's retryable
`stream_disconnected` error frame followed by `[DONE]`, and suppresses the
trailing usage chunk. Turns with content or tool calls pass through byte for
byte.

Scope: the OpenAI passthrough only. Responses-API clients go through the
`StreamChatToResponses` bridge and Claude clients through the translator; those
paths have their own terminal handling and are not rewritten by this guard.

## P6/P7 in this branch

- `web/src/index.css`: `.dark.dracula` re-points the twelve design tokens to the
  Dracula palette (`#282a36` background, `#44475a` current line, `#f8f8f2`
  foreground, `#8be9fd` links). The element keeps the `dark` class so Tailwind's
  dark variants and every dark-scoped rule stay active; only the tokens change.
- `web/src/components/TopBar.svelte` and `web/src/lib/ui/ThemeToggle.svelte`:
  the theme state is `dark | light | dracula`, cycling in that order, persisted
  in `localStorage["9router-theme"]` (and the legacy `theme` key TopBar
  already wrote).

## P12 in this branch

Five files make `inferhub-image` addressable end to end:

| File | Change |
|---|---|
| `internal/providers/providers.go` | new `ProviderConfig.DefaultBody map[string]any` |
| `internal/providers/providers_known.go` | `inferhub-image` entry: `ImageURL`, bearer auth, `DefaultBody{complexity:"medium"}` |
| `internal/providers/registry_models.go` | four models: `cx/gpt-image-2-codex`, `gpt-image-2-codex`, `cbcn/hunyuan-image-alpha`, `alitp/qwen-image-3.0-pro` |
| `internal/providers/provider_registry.go` | dashboard metadata: name `Inferhub`, icon `image`, `serviceKinds: ["image"]` |
| `internal/handlers/media/media_forward_conn.go` + `internal/handlerutil/response.go` | merge `DefaultBody` into the forwarded body for keys the client did not set (client value, including `null`, wins) |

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

## Dashboard UI parity (not a Node patch)

Two places where the Go dashboard disagreed with the Node dashboard, both fixed
without touching routing:

- **Combo editor capability chips.** `CreateComboModal.svelte` called
  `getModelCaps(id)`, an id-substring heuristic that does not know custom
  providers (so `deepseek-v4.1-flash` on a compatible node showed no vision or
  reasoning icon). Upstream `v1.9.22` now fetches `/api/models/caps` into its
  `thinkingCaps` state (`capsForModel`), so this patch reuses that official
  fetch instead of making a second request; the chips read
  `capsForModel(model) || getModelCaps(model)`, which is the same server map
  the provider page and the combo cards already use.
- **Text-to-image response card.** `MediaProviderDetail.svelte` printed the raw
  `b64_json` response. It now renders the generated image (or a `data:`/`https:`
  URL) with a Download link, supports binary image/video responses, and masks
  large `b64_json`/data-URI values in the pretty-printed JSON — the Node
  dashboard's `GenericExampleCard` behavior.
- **Usage attribution.** Recent Requests used to print only the upstream model,
  so two connections publishing the same model id looked identical. Each row now
  names the provider/connection that served it, using the same node map as the
  topology. The topology remains windowed: a provider appears once it has
  requests in the selected period, so an idle connection is absent from Today
  but returns under 7d/30d.
- **Manual model tests are metered.** The dashboard Test button now records the
  real completion it sends, matching the Node dashboard, whose Test travels
  through the normal `/v1` lane. `WithMeteredProbeContext` keeps the probe
  routing gates (no breakers, affinity or availability) while allowing the
  usage row; `ProbeModelForHealth` still uses the unmetered context so the
  unattended health scheduler cannot create traffic nobody sent (#280).
  `internal/integration/model_test_probe_usage_test.go` pins both the upstream
  call and the recorded usage row.

Verified locally against a copy of the production DB: the `gpt` combo editor
showed vision + reasoning for `logits/deepseek/deepseek-v4.1-flash`,
`river/deepseek-ai/DeepSeek-V4.1-Flash-1017`, and `surplus/deepseek-v4.1-flash-1017`;
the image page rendered the returned image above JSON containing
`"b64_json": "<208 chars base64>"`.

## Verified

- Rebase check (1 Jan 2027): the ten patch commits replayed onto stable
  `v1.9.22` (`63f0f90c`, 473 upstream commits after `v1.9.19`). No patch had
  been closed by an upstream equivalent, so all ten commits were kept. Two
  conflicts were resolved by merging with official code:
  - `forward_response.go` (P1): upstream's terminal tracking
    (`hasTerminal`/`hasDone`/`claudeShaped`/`relayed` + `closePassthroughStream`)
    now shares the passthrough callback with the reasoning guard. The guard
    sets `hasDone` when it writes its replacement terminal so the truncation
    closer does not append a second terminal.
  - `CreateComboModal.svelte` (capability chips): upstream added the official
    server capability fetch (`thinkingCaps`/`capsForModel`); the duplicate
    fetcher from this patch was removed and the chip line now prefers
    `capsForModel(model)`, keeping the id heuristic only as fallback.
  `ProviderConfig` still carries both upstream's `QuotaHeaders` and P12's
  `DefaultBody`. Upstream's `reasoning_details` carrier fix (#1919) is
  compatible: this branch's P1 guard does not treat that field as reasoning.
- Unit tests: `go test ./internal/providers/ ./internal/handlerutil/ ./internal/handlers/chat/ ./internal/handlers/media/`
  passes on Linux. On Windows, the pre-existing file-mode tests fail
  (`catalog_sync_atomic_test.go`, `settings_atomicwrite_test.go`) because NTFS
  reports 0666 for a 0640 file, and `TestRedactStoredSecretsSkipsWalkWhenOnlyTheMaskedKeyCarriesALiteral`
  fails its allocation ratchet; that test also fails on clean `origin/main`.
  All are unrelated to this branch.
- P1 is pinned by `reasoning_guard_test.go` (guard classification) and
  `reasoning_guard_e2e_test.go` (the passthrough stream turns a reasoning-only
  terminal into the error frame plus `[DONE]`, and leaves a served turn alone).
- Runtime: a `linux/amd64` build was run against a copy of the production
  9Router 0.5.128 database. `GET /v1/models/image` listed exactly the four
  `inferhub-image/*` ids, a real `POST /v1/images/generations` answered 200
  with `b64_json`, and the existing combo still answered a chat request.

## Known gaps

- P1's guard covers the OpenAI SSE passthrough only. A reasoning-only turn on
  the Responses bridge or the Claude translator is not rewritten (their
  terminal handling already differs).
- Everything else in P1–P13 is either native (P2, P3, P4, P5, P9), retired (P8),
  unnecessary (P13), or ported here (P1, P6, P7, P12).
