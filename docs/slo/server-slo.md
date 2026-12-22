# Service Level Objectives (SLO)

All objectives are measured on standard Linux CI/developer hardware (x86_64, Go 1.22+) and enforced in automated tests and `scripts/push-gate.sh`.

| Metric | Objective | Verification |
| --- | --- | --- |
| API CRUD latency (`/v1/projects`, p99 loopback) | `< 25 ms` | `internal/httpapi` tests |
| Runtime status latency (`/v1/runtime/status`, p95 loopback) | `< 10 ms` | `internal/httpapi` & `internal/runtime` tests |
| Runtime discover/run upstream timeout bound | Default `30 s` (configurable), strict `ctx.Done()` cancellation | `internal/provider` tests |
| Secret leakage across responses & error strings | `0` occurrences (active scrubbing) | `internal/provider` & `internal/runtime` tests |
| Offline Entity Gate validation (14-collection `starterCms` + 7 routes + form) | `< 10 ms` | `internal/entity` tests |
| Canonical Entity v3 fingerprint interop (`starterCms`) | Exact `3:ce34d2f6db625210ab7b8acc4fdfc582e0b1d0e87eef3dd11f999340be3c8b7f` | `internal/entity/entity_test.go` |
| Deterministic ZIP export latency (`laravel-go-ssr`, `vite-svelte-spa`) | `< 100 ms` per project | `internal/export` tests |
| Export determinism | Byte-identical ZIP and SHA-256 across repeated calls | `internal/export` tests |
| Downstream exported Go SSR build & tests (`go test ./...`) | `0` errors, `< 5 s` | `internal/export/laravelgo/exporter_test.go` |
| Race detector (`go test -race -count=1 ./...`) | `0` data races, `100%` pass | `scripts/push-gate.sh` |
| Formatting & static analysis (`gofmt`, `go vet ./...`) | `0` warnings/diffs | `scripts/push-gate.sh` |
| Non-English / Cyrillic characters in repository | `0` occurrences | `scripts/push-gate.sh` |
| External runtime dependencies | `0` (Go stdlib only) | `go.mod` |
