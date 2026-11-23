# Test Performance — Assessment vs Current Code (2026-09-30)

Assessment of `/tmp/test-performance-optimization.md` against the repo as it stands
today. That doc is a good analysis but is **partly stale** — several of its heavy
recommendations are already implemented. This file records what's done, what's
still worth doing, and the recommended order, so we don't re-litigate it.

## Verified current state
- `make test-unit` → `go test -short $(go list ./… | grep -vxFf <exclusions>)`
  (Makefile). **`go vet` still runs** (no `-vet=off`). Unit set ≈ **299** packages
  (grew from the doc's 284), **49** excluded.
- `make test-integration` → `go test -v -tags integration -timeout 15m $(PKGS)`;
  **`PKGS` defaults to the full list but is overridable** (change-scoping supported).
- Embedded migrations: **450** `.sql` files (doc said 438 — grown, so the baseline
  win is bigger).
- `internal/shared/integration_tests/testbed.go` = shared one-container +
  migrate-into-template + per-test `CREATE DATABASE … TEMPLATE` clone.
- Integration DB patterns: **22 packages already use the shared `Testbed`**; only
  **5** still self-start a container (tenant ×2, financial ×2, one migrations
  function test).
- `.github/workflows/integration-tests.yml`: scopes integration packages to
  changed modules on PRs, runs the full set on `main`; caching via `setup-go`
  (no separate `actions/cache`), no same-box matrix parallelism.

## Already implemented (do NOT redo)
| Doc rec | Status |
|---|---|
| **R0** change-scoped runs | ✅ `PKGS` in Makefile + CI scopes to changed modules on PR |
| **R4** migrate Pattern-B → shared `Testbed` | ✅ ~90% (22 on Testbed; 5 stragglers left) |
| **R3 / R9** CI caching + no same-box parallelism | ✅ `setup-go` cache; separate job; no matrix |

## Applied 2026-09-30
- **R1u** — `test-unit` now runs `go test -vet=off`; added `make vet` (govet is also
  covered by `make lint`/golangci-lint, so no coverage lost). ~25% off the unit lane.
- **R2** — `testbed.go` starts Postgres with `fsync=off synchronous_commit=off
  full_page_writes=off` (covers the 22 Testbed-based integration packages). The 5
  self-container stragglers still need it — folded into R4-residual below.

## Still worth doing — ranked by ROI
| # | Lever | Current state | Effort | Win |
|---|---|---|---|---|
| 3 | **R5** one shared Postgres container run-wide (testcontainers `WithReuse` or compose/service PG) | 22 pkgs each start their own | medium | large locally (Podman-VM bound); ~21 fewer starts |
| 4 | **R4 residual** move the last 5 self-container `TestMain`s to `Testbed` | 5 remain | small, mechanical | 5 fewer migrate replays + starts |
| 5 | **R6** migration baseline 450→1 | not done (planned) | project | biggest compounding win; multiplies R2/R5; helps prod/dev too |
| 6 | **R11** bigger Podman VM (4→8 CPU, local only) | 4 CPU / 6 GiB | config, no code | cheapest local win |

Low value now: **R1** (gotestsum — cosmetic), **R1p** (prune test-less pkgs —
marginal), **R10** (`t.Parallel` — dwarfed by the container cost).

## Recommended order (when we pick this up)
1. **R1u + R2** — safe, reversible freebies; biggest ROI for the least risk.
   R1u pairs with the existing `make lint` (golangci-lint already runs govet, so
   no coverage is lost).
2. **R4 residual + R5** — collapse to one container + one migrate per run.
3. **R6** — the migration baseline (already on the architecture roadmap); makes
   every test-DB provision migrate ~1 file instead of 450.

## Reference map
| Concern | Location |
|---|---|
| Test targets | `Makefile` (`test-unit`, `test-integration`, `PKGS`, `pre-push`) |
| Shared harness (the model) | `internal/shared/integration_tests/testbed.go` |
| Remaining self-container TestMains | tenant `integration_tests` (provisioning, reset), financial (`integration_tests/main_test.go`, `infrastructure/repositories/payment_allocation_repository_integration_test.go`), `internal/infrastructure/database/migrations/list_role_permissions_function_test.go` |
| Unit exclusion list | `internal/architecture/testdata/unit_excluded_packages.txt` |
| CI | `.github/workflows/integration-tests.yml` |
| Source analysis | `/tmp/test-performance-optimization.md` (R6 baseline: 438→1) |
