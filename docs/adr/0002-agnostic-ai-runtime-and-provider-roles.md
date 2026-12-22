# ADR 0002: Client-Agnostic AI Runtime, Provider Roles, and Fail-Closed Build Validation

- **Status:** Accepted
- **Date:** 2026-12-22

## Context

In Stage 1 (`ADR 0001`), `buildytech/server` established client-agnostic project storage, Entity v3 validation, declarative UI8Kit catalog enforcement, media storage, and pluggable multi-stack export over HTTP `/v1/*` and `/mcp`.

To allow any thin client (web, desktop, mobile, CLI, bots, or MCP agents) to run AI-assisted website creation without embedding provider HTTP logic or API keys inside clients, the AI runtime itself must live behind clean server-side interfaces.

## Decision

1. **Open/Closed Provider Interface (`internal/provider.Client`):** Every upstream LLM provider implements `Name()`, `Configured(ctx)`, `Complete(ctx, req)`, and `ListModels(ctx)`. A reusable stdlib `OpenAICompatClient` backs **xAI** (`https://api.x.ai/v1`) and **OpenRouter** (`https://openrouter.ai/api/v1`) today; future OpenAI-compatible or local providers plug into `RoleRouter.Register` with zero core changes.
2. **Role-Based Routing (`ask`, `build`, `design`, `media`):** `provider.RoleRouter` resolves each logical role to a primary provider + default model with deterministic fallback to configured secondary providers and optional per-request or environment (`BUILDY_ROLE_*`) overrides.
3. **Strict Secret Boundary (`internal/secrets.SecretProvider`):** API keys (`XAI_API_KEY`, `OPENROUTER_API_KEY`) are fetched on demand from `SecretProvider`, never stored in status structs, never returned in HTTP/MCP payloads, and actively scrubbed from any upstream error messages. Client-specific keychains remain strictly outside this repository.
4. **Fail-Closed Build Validation (`internal/runtime.Service`):** When a `build` turn yields a structured `PageSpec` and/or `EntityExtension` proposal, `runtime.Service` validates it offline against `catalog.Registry` and `entity.Gate`. Invalid proposals are rejected fail-closed with structured validation issues and are never persisted to `ProjectStore`.
5. **Dual Route Mounting (DRY):** Canonical endpoints live at `/v1/runtime/{status,discover,run}`. Compatible aliases at `/runtime/v1/{status,discover,run}` delegate directly to the exact same HTTP handlers so thin clients migrating from embedded runtimes work without duplicating handler logic. MCP exposes `runtime_status` and `runtime_run` over the same `runtime.Service`.

## Consequences

- Thin clients never handle provider HTTP protocols or raw API keys.
- Switching or adding LLM providers per role requires configuration only, not client updates.
- Every AI-generated page or Entity v3 change passes the exact same UI8Kit + Entity Gate invariants as manual edits.
