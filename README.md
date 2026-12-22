# buildytech/server

Client-agnostic central server for the BuildY website builder.

## Purpose

`buildytech/server` is the headless core for managing website builder projects, validating strict **Entity v3** and **UI8Kit** contracts, running role-routed AI turns (xAI & OpenRouter), storing content-addressed media, and exporting deterministic multi-stack site bundles over **HTTP `/v1/*`** and **MCP `/mcp`**.

It has **zero knowledge of specific clients** (desktop wrappers, browser storage, BFFs, messaging bots, or mobile apps). Client-specific adapters and localization live strictly on the client or BFF side.

## Architecture

- **`internal/domain`** — Core domain value objects (`Project`, `PageSpec`, `BlockNode`, `EntityExtension`, `SiteGraphV1`, `MutationBinding`, `ExportResult`).
- **`internal/entity`** — Canonical Entity v3 fingerprint (`3:<sha256>`), fail-closed offline `Gate`, and deterministic route resolver.
- **`internal/catalog`** — Declarative, extensible UI8Kit block and variant `Registry` designed to scale to hundreds of blocks and design variants without code changes.
- **`internal/export`** — Open/Closed `ExporterRegistry` with deterministic ZIP packaging (sorted entries, fixed epoch, SHA-256). Built-in targets: `laravel-go-ssr` and `vite-svelte-spa`; future stacks (`react-vite`, `php-laravel`, etc.) register through the `Exporter` interface.
- **`internal/provider`** — Open/Closed `Client` interface, stdlib `OpenAICompatClient` (xAI & OpenRouter), and `RoleRouter` (`ask`, `build`, `design`, `media`) with fallback and secret scrubbing.
- **`internal/runtime`** — AI runtime `Service` orchestrating `RoleRouter`, `CatalogRegistry`, `EntityGate`, and `ProjectStore` with fail-closed Build proposal validation.
- **`internal/store`** — `ProjectStore` interface with thread-safe in-memory and atomic disk JSON implementations.
- **`internal/media`** — `MediaStore` interface with SHA-256 content-addressed in-memory and disk stores.
- **`internal/secrets`** — `SecretProvider` interface with environment variable provider (zero OS-keychain or GUI coupling).
- **`internal/service`** — `BuilderService` orchestrating project, catalog, media, and export operations (single source of truth shared by HTTP and MCP).
- **`internal/httpapi`** — REST API under `/v1/*` + `/runtime/v1/*` alias + `/healthz` with optional bearer/basic auth middleware.
- **`internal/mcp`** — JSON-RPC 2.0 `/mcp` endpoint (`initialize`, `tools/list`, `tools/call`) exposing 9 tools backed by `BuilderService` and `runtime.Service`.

## Quickstart

```bash
# Run full verification gate
bash scripts/push-gate.sh

# Build and start the server
go build -o bin/buildy-server ./cmd/buildy-server
./bin/buildy-server serve --listen 127.0.0.1:18150 --data-dir ./data
```

## Environment Variables

- `XAI_API_KEY` — API key for the `xai` provider.
- `OPENROUTER_API_KEY` — API key for the `openrouter` provider.
- `BUILDY_ROLE_ASK`, `BUILDY_ROLE_BUILD`, `BUILDY_ROLE_DESIGN`, `BUILDY_ROLE_MEDIA` — Optional role routing overrides in `provider` or `provider:model` format (e.g. `openrouter:x-ai/grok-4`).
- `BUILDY_SERVER_BEARER_TOKEN` / `BUILDY_SERVER_BASIC_AUTH_USER` + `BUILDY_SERVER_BASIC_AUTH_PASSWORD` — Optional HTTP authentication middleware.

## HTTP Surface

| Method & Path | Description |
| --- | --- |
| `GET /healthz` | Liveness probe |
| `GET /v1/capabilities` | Server version, protocol, runtime, exporters, and MCP info |
| `GET /v1/catalog/blocks` | List registered UI8Kit blocks and variants |
| `POST /v1/catalog/blocks` | Register a block definition declaratively |
| `GET /v1/projects` | List projects |
| `POST /v1/projects` | Create or upsert a project |
| `GET /v1/projects/{id}` | Fetch a project |
| `PUT /v1/projects/{id}` | Update a project |
| `DELETE /v1/projects/{id}` | Delete a project |
| `PUT /v1/projects/{id}/entity` | Update `ext.entity` with fail-closed Entity Gate validation |
| `POST /v1/projects/{id}/validate` | Run UI8Kit catalog + Entity Gate validation |
| `GET /v1/exporters` | List registered stack exporters |
| `POST /v1/projects/{id}/export?target=...` | Export deterministic ZIP (`X-Export-SHA256`) or JSON metadata |
| `POST /v1/media` | Store media blob (returns SHA-256 digest) |
| `GET /v1/media/{digest}` | Retrieve media blob by digest |
| `GET /v1/runtime/status` (alias `/runtime/v1/status`) | Provider readiness (never secrets) and active role routing table |
| `GET /v1/runtime/discover` (alias `/runtime/v1/discover`) | Discover available models from configured providers |
| `POST /v1/runtime/run` (alias `/runtime/v1/run`) | Execute role-routed AI turn with fail-closed Build validation |
| `POST /mcp` | JSON-RPC 2.0 MCP endpoint |

## Documentation

- [Architecture Decision Records](docs/adr/README.md)
- [Service Level Objectives](docs/slo/server-slo.md)
