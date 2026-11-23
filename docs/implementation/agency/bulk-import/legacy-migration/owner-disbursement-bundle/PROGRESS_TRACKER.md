# Owner Disbursement & Expense Bundle — Progress Tracker

**Plan**: [`PLAN.md`](./PLAN.md)
**Status**: ✅ All code phases complete; deployed-API smoke pending operator
**Last updated**: 2026-05-15

---

## Status legend
- ⬜ Not started
- 🟡 In progress
- ✅ Complete
- ❌ Blocked / failed

---

## Phase 1 — Backend property export adds `legacy_*_id`
**Status**: ✅ Complete (pending integration test in Phase 6)
**Started**: 2026-05-15
**Completed**: 2026-05-15

### Deliverables
- [x] `property_handler.go` export adds `legacy_property_id` (from `property.import_metadata`) and `legacy_owner_id` (from `owner.metadata`) columns
- [x] Columns appended at the END of the existing 18 — no positional consumer breakage
- [x] `encoding/json` import added for parsing `property.ImportMetadata` JSONB

### Verification
- [x] `make test-unit` passes
- [x] `make test-integration` passes
- [ ] Dedicated integration test asserting populated columns — **deferred to Phase 6** (existing handler test infrastructure is heavy; Phase 6 wraps an end-to-end smoke test that covers this)
- [ ] Manual: dev DB export shows populated columns for legacy-imported tenants — pending deploy

### Notes
- `Owner.Metadata` field already exists (line 127 of owner.go), tied to the `owners.metadata JSONB` column. The legacy_combo importer populates it with `legacy_owner_id`.
- `Property.ImportMetadata` field exists (line 52 of property.go) — `datatypes.JSON`, requires `json.Unmarshal` to read. Same pattern used elsewhere in the codebase.
- Both tests suites green; no regressions introduced.

---

## Phase 2 — Disbursement processor accepts `owner_code` (soft transition)
**Status**: ✅ Complete
**Depends on**: 1
**Started**: 2026-05-15
**Completed**: 2026-05-15

### Deliverables
- [x] Validator: requires `owner_code` OR `owner_email`. Both can be present (code wins). Email format only validated when email is the SOLE identifier.
- [x] Template fields: `owner_code` added (preferred), `owner_email` marked deprecated. Both `Required: false` since they're conditionally required.
- [x] `ProcessRecord`: prefers `owner_code` over `owner_email`. Logs deprecation only when email is the sole identifier.
- [x] `seenOwners` opening-balance dedup keyed by resolved owner UUID (not by email) so dedup works regardless of which identifier was used per row.
- [x] `FindByCode` repo method NOT added — `GetByOwnerCode` already exists on `OwnerRepository` interface (line 19 of `repository.go`); the existing `resolveOwnerForDisbursement` resolver in bootstrap already tries email then code.
- [x] 6 unit tests added: code-only valid, email-only valid (soft transition), both-valid, neither-rejected, bad-email-only-when-sole-id, code-preferred-over-email.

### Verification
- [x] `make test-unit` passes
- [x] `make test-integration` passes
- [x] Existing email-based uploads still succeed (verified by `TestOwnerDisbursement_BackwardCompatible` and `TestValidate_OwnerEmailOnly_StillPasses`)

### Notes
- The existing resolver function (`resolveOwnerForDisbursement` in `cmd/api/bootstrap/modules/import.go:403`) already handled UUID/email/code fallback. So no resolver function signature change was needed — the processor now just passes the right identifier explicitly instead of relying on the resolver to guess.
- All 27 tests in the processor test file pass.

---

## Phase 3 — Expense processor accepts code-based identifiers
**Status**: ✅ Complete
**Depends on**: 1
**Started**: 2026-05-15
**Completed**: 2026-05-15

### Deliverables
- [x] bearer_type=owner: bearer_identifier accepts owner_code (preferred) or email — already supported by `lookupOwner` (email-first → code fallback in `NewExpenseImportProcessorWithServices`).
- [x] bearer_type=property: property_reference accepts property_code — already supported (UUID-first → code fallback via `FindPropertyByCode`).
- [x] Deprecation log pattern matches Phase 2: `fmt.Printf("DEPRECATION: expense bearer identified by owner email …")` fires only when `strings.Contains(bearerIdentifier, "@")` AND `bearer_type=owner`.
- [x] Template field `bearer_identifier` description updated to flag owner_code as preferred.
- [x] 2 new unit tests added: `TestExpenseImport_OwnerEmailBearer_LogsDeprecation`, `TestExpenseImport_OwnerCodeBearer_NoDeprecation` (existing `TestExpenseImport_OwnerCodeAsBearerIdentifier` already covered the resolution path).
- [x] `captureStdout` test helper added to assert on `fmt.Printf` output.

### Verification
- [x] `make test-unit` passes
- [x] Processor package tests green: `go test ./internal/modules/import/infrastructure/processors/ -count=1`

### Notes
- **No resolver function changes needed.** The `lookupOwner` closure in `NewExpenseImportProcessorWithServices` (lines 71–86) already tries email first, then `GetOwnerByCode` — so an owner_code input has always worked. Phase 3 is purely about (a) signaling the soft transition via template docs and (b) emitting the deprecation log so customers can find-and-fix in their pipelines before we eventually drop email support.
- Renter bearer (`bearer_type=renter`) is unchanged — bearer_identifier is stored in metadata for manual linkage.
- Agency / passthrough bearers don't use bearer_identifier, so no deprecation path applies to them.

---

## Phase 4 — Python `transform.py` adds `--owner-bundle`
**Status**: ✅ Complete
**Depends on**: 1
**Started**: 2026-05-15
**Completed**: 2026-05-15

### Deliverables
- [x] `--owner-bundle` CLI flag (mutually exclusive with `--bundle`; restricted to owner_disbursements/expenses).
- [x] `load_owner_bundle()` ingesting the Phase 1 property-export CSV.
- [x] `resolve_owner_legacy()` and `resolve_property_legacy()` resolvers.
- [x] `run_transform_with_owner_bundle()` end-to-end pipeline producing `{type}.csv` + `unresolved-{type}.csv` + `rejected-{type}.csv` + `{type}-report.json`.
- [x] Soft-transition writer: on owner hit, writes `owner_code` and drops `owner_email`; on miss, falls back to the legacy value (often an email) and surfaces the row to `unresolved-{type}.csv` for operator visibility.
- [x] Validator updated for owner_disbursements: `owner_code` OR `owner_email` is now sufficient (mirrors backend Phase 2).
- [x] `HEADERS["owner_disbursements"]` extended with `owner_code` (front-position).
- [x] 16 new tests added in `test_transform.py` covering: bundle loading, owner/property resolution, full pipeline for both types, agency-bearer no-resolve path, and CLI smoke.
- [x] Butler-shape simulated fixture (`test_fixtures/owner_bundle.csv`) with 4 properties / 3 owners.

### Verification
- [x] `python3 test_transform.py` — 99 tests pass (was 82; 16 new + 1 renamed/expanded).
- [x] CLI smoke: `--type owner_disbursements` and `--type expenses` both produce expected outputs against the fixture bundle.
- [ ] Smoke against the actual Butler `Paiement_Proprietaire` file — deferred to Phase 6 (needs the real bundle from a deployed dev environment).

### Notes
- The owner-bundle pipeline is intentionally lighter than the lease-bundle pipeline: only 2 strategies (legacy_owner_id direct, legacy_property_id direct) — no triangulation, since the property export already carries both keys per row, and there's no equivalent of "multiple leases per renter+property".
- When property_ref column is unmapped or empty, the pipeline still attempts owner resolution and writes whatever the upstream `_transform_payment_fields` produced for `property_id`. This keeps the validator's mandatory-field check honest.
- The `_owner_bundle_resolver_input` helper inspects `bearer_type` heuristically (raw column value) rather than re-running value-map logic — by the time we'd need the mapped value, `_transform_payment_fields` has already stored it in `base_fields["bearer_type"]`, which is what the actual decision branch uses. Heuristic suffices for the `expenses` path.

---

## Phase 5 — GAS port (Migration_Tool_Transform.gs)
**Status**: ✅ Complete
**Depends on**: 4
**Started**: 2026-05-15
**Completed**: 2026-05-15

### Deliverables
- [x] `_PropertiesBundle` sheet wired as the default bundle source for the new with-bundle dialogs (operator can rename via the dialog).
- [x] `mttOwnerBundleFromRows`, `mttResolveOwnerLegacy`, `mttResolvePropertyLegacy`, `mttOwnerBundleResolverInput` ported.
- [x] `mttRunTransformWithOwnerBundle` end-to-end pipeline ported (resolved/unresolved/rejected output sheets, report sheet).
- [x] New entry points: `mttRunOwnerDisbursementsWithBundle`, `mttRunExpensesWithBundle`.
- [x] New dialogs: `mttShowOwnerDisbursementsWithBundleDialog`, `mttShowExpensesWithBundleDialog` (use the shared `mttShowBundleDialog_` helper).
- [x] Menu reorganized: each import type now has BOTH "(with Bundle)" and "(no bundle)" entries, separated by horizontal rules.
- [x] `MTT_HEADERS["owner_disbursements"]` extended with `owner_code` (mirrors Phase 4).
- [x] `mttValidateOwnerDisbursementRow` updated for soft transition (owner_code OR owner_email).

### Verification
- [x] Node syntax check passes (`node --check` on a `.js` rename of the file).
- [x] Node smoke harness reproduces Phase 4 counts byte-for-byte:
      - Bundle: 4 properties, 2 owners with legacy_owner_id ✓
      - Disbursements: 10 resolved / 2 unresolved / 0 rejected ✓
      - Expenses: 2 resolved (owner-bearer → owner_code OWN-001; agency-bearer → no bearer_identifier, property PROP-003) ✓

### Notes
- The lease bundle (`mttBundleFromRows`) and owner bundle (`mttOwnerBundleFromRows`) are kept as separate functions because their lookup shapes differ — fewer indexes, different keys, and the resolver logic is much simpler for owners (no triangulation, no date-windowed disambiguation).
- The "(no bundle)" menu items remain for backward compatibility — if a customer pre-resolves their owner_code/property_code in the legacy CSV (via Migration_Tool.gs ARRAYFORMULA cells), they can skip the bundle pipeline entirely.
- Smoke harness was a temporary Node script (loaded the .gs file via `vm.runInContext`, stubbed `SpreadsheetApp`); not committed to the repo.

---

## Phase 6 — Final verification + docs
**Status**: 🟡 Code-side complete; deployed-API smoke pending operator
**Depends on**: 2, 3, 4, 5
**Started**: 2026-05-15
**Completed**: 2026-05-15 (code), pending (live smoke)

### Deliverables
- [x] All in-scope tests green (see Verification below).
- [x] `scripts/legacy-migrate/README.md` updated: documents `--bundle` (lease pipeline, was previously undocumented), `--owner-bundle` (new Phase 4 pipeline), the soft-transition policy, and an end-to-end example.
- [x] `Migration_Tool_Transform.gs` header docs updated in Phase 5 to reference the `_PropertiesBundle` sheet.
- [ ] **Manual end-to-end smoke against dev API** — pending. Operator needs to:
      1. Deploy this branch to dev.
      2. Export the property bundle: `curl /api/v1/properties/export.csv > properties_bundle.csv`. Verify it has the new `legacy_property_id` and `legacy_owner_id` columns at the end.
      3. Run the Python transform with `--owner-bundle` against a real Butler `Paiement_Proprietaire` file.
      4. POST the resulting `owner-disbursements.csv` to the import endpoint and verify successful creation + `DEPRECATION:` log absence.

### Verification
- [x] `python3 test_transform.py` — **99/99 pass**.
- [x] `go test ./internal/modules/import/...` — all packages green (domain/validators, infrastructure/processors, interfaces/http/handlers, test/integration).
- [x] `go build ./internal/modules/import/... ./internal/modules/property/... ./cmd/api/...` — clean.
- [x] Node smoke for GAS port — counts match Python phase 4 byte-for-byte.

### Notes
- `go build ./...` (whole-tree) reports errors in `internal/profiling/`, `internal/stdlib/`, and `scripts/test_financial_api.go` — these are **pre-existing on main** (not touched by this branch). `git diff main..HEAD --stat` confirms no overlap with the failing files.
- Two pre-existing `property_file_handler_test.go` failures (`TestDeletePropertyFile_FileNotFound_WhenPassingDomainImageID`, `TestDeletePropertyFile_SuccessDoesNotRemoveDomainImageRecord`) reference Bug #268 and are unrelated to this work — the file is not in the branch's diff.
- The "Test API behaviour with real-tenant users, not sysadmin" memory applies when running the live smoke (step 4 above): use `admin@maagi-demo.com` or a king@kcra.com-equivalent so the import processor sees a tenant-scoped context.

---

## Decision log

| Date | Decision | Rationale |
|---|---|---|
| 2026-05-15 | Use `owner_code`, NOT `owner_email`, as the disbursement join key | Email is missing for many legacy owners (Butler customer cannot use it), churns over time, is PII. owner_code is stable, always present, no PII. |
| 2026-05-15 | Soft transition for processor changes (Phases 2, 3) | Avoid breaking existing customers who already use email-based imports. Both fields accepted; code preferred when both present; deprecation log when only email is used. |
| 2026-05-15 | Skip `owner_email` from the property export | Per user feedback — adding it would imply email is the canonical identifier, encouraging more PII churn. |
| 2026-05-15 | Skip `legacy_unit_id` for now | Butler's disbursement file is owner-level (`idpro` only). Add when first customer needs unit-level disbursements. |
