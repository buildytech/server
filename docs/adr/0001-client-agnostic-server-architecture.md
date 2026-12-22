# ADR 0001: Client-Agnostic Server Architecture, Strict Contracts, and Pluggable Exporters

- **Status:** Accepted
- **Date:** 2026-12-22

## Context

Website builder capabilities (project persistence, Entity v3 validation, UI8Kit block validation, media storage, and multi-stack export) were previously split between browser storage (`localStorage`) and desktop wrapper internals. This prevented non-browser surfaces—such as business cabinets, mobile apps, CLI tools, bots, and MCP agents—from sharing the same deterministic engine.

At the same time, two dimensions are expected to grow rapidly:
1. The number of UI8Kit blocks and design variants.
2. The number of supported export stacks (Go SSR and Vite Svelte today; React, PHP/Laravel, and others tomorrow).

## Decision

1. **Client-Agnostic Core:** `buildytech/server` owns all builder domain logic behind clean Go interfaces and exposes two equal transport surfaces over a single `BuilderService`: REST HTTP (`/v1/*`) and JSON-RPC 2.0 MCP (`/mcp`). Zero client-specific code (desktop wrappers, browser APIs, messaging platforms, or UI localization) is permitted inside this repository.
2. **Strict Entity v3 Contract:** Projects carry an optional `ext.entity` extension anchored on `urn:smarty-cab:entity:3`, byte-identical canonical fingerprint v3 (`3:<sha256>`), `SiteGraphV1`, and `MutationBinding`. Validation runs offline and fail-closed before any export.
3. **Declarative UI8Kit Catalog Registry:** Blocks and design variants are registered through a `catalog.Registry` interface (loaded from JSON or registered via API), enforcing strict UI8Kit semantic token, grid, variant, and prop contracts without hardcoding a fixed block set.
4. **Open/Closed Exporter Registry:** Every target stack implements `export.Exporter` and registers in `export.Registry`. All exporters share a deterministic ZIP writer (sorted file paths, fixed epoch timestamp `1980-01-01T00:00:00Z`, SHA-256 digest) and fail closed on Entity Gate errors.
5. **Pluggable Infrastructure Ports (DIP):** Persistence (`ProjectStore`), media (`MediaStore`), and secrets (`SecretProvider`) are injected through narrow interfaces. Default stdlib implementations cover memory, atomic local disk storage, and environment variables.
6. **English-Only Repository & Direct Main Trunk:** All source, docs, comments, and fixtures are strictly English; localization belongs to clients/BFFs. Changes land directly on `main` through `scripts/push-gate.sh`.

## Consequences

- Any client (web, desktop, mobile, Rust, CLI, or MCP agent) gets identical validation and byte-identical exports.
- Adding a new block or variant requires zero server recompilation; adding a new export stack requires only implementing `export.Exporter` and registering it.
- Client-specific adapters (e.g., OS keychain, native file dialogs, Telegram formatting, i18n bundles) remain strictly outside this repository.
