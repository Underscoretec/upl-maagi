# Mobile-Money Pivot — Execution Plan & Decision Brief

> **Status (reviewed 2026-11-15): decided and executed for phases 0–1** (#960–#987); the GORM exit continued alongside. Phases 2–3 wait on operator sandbox access. The "reference scheme" item in §5 was settled in the [async plumbing design](mobile-money-phase0-design.md) §4. Orange is not a matter of adapting the existing adapter: the [provider flows](mobile-money-provider-flows.md) describe a different API (WebPay/OAuth). See the [index](README.md).

> Decision-enabling companion to the architecture design in
> **[`mobile-money-integration-wave-orange.md`](./mobile-money-integration-wave-orange.md)** (BYO per-tenant
> credentials, unified provider abstraction, settle-then-post, mock-first — read that for the *what/why*).
> This doc is the *pivot decision*: should we move engineering focus from the GORM-exit burn-down to
> building mobile money now, and if so, in what phased, resourced sequence. It carries enough technical
> detail + effort sizing to make a go/no-go and pick a starting scope.

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-23 | Initial pivot decision brief: GORM-exit ROI status, why-now, phased execution plan with T-shirt sizing, prerequisites, risks, and a recommendation. |
| 0.2 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |

---

## 1. The decision

**Should we pivot the primary engineering focus from finishing the GORM exit to building mobile-money
payments (Wave + Orange Money first)?** And if yes, **what is the first shippable increment?**

Recommendation up front: **Yes, pivot now.** Start with **Phase 0 (async plumbing) + Phase 1 (mock
provider, end-to-end)** — which delivers a demonstrable, testable mobile-money flow with *zero*
operator dependency — then onboard Orange Money and Wave as operator access lands. Keep the GORM exit
as a protected background burn-down.

## 2. Why now (ROI of continuing GORM-exit vs. pivoting)

**GORM exit is ~60% done and its value is already banked:**
- The application/domain layer is 100% driver-free; the **ratchet guardrail** (`gorm_infra_exit_test.go`)
  fails CI on any new `gorm.io/gorm` importer, so **new feature code cannot regress the exit**.
- ~12 modules fully migrated; every actively-developed write path is pgx.
- The remaining ~80 files are legacy infra in modules we're not actively changing (owner, tax, shared
  core) plus two cross-tenant clusters — a burn-down, **not a blocker**.

**Mobile money is the highest-value unblocked work:**
- Mobile money is the **dominant consumer payment rail** in the target XOF market — rent, deposits, and
  fees are paid this way, not by card. It is a **funded, committed** near-term feature.
- It is **not blocked by the GORM exit**: it lives in the financial module, which is already almost
  entirely pgx. The only financial write still GORM-adjacent (`renter_account`) is import-gated and
  unrelated to gateway settlement.
- The design is already written and its central architecture decision is made (extend the `Payment`
  aggregate; do not revive `PaymentWorkflow`).

**Diminishing returns signal:** the recent GORM-exit increments have been small (1–3 files) at a high
per-PR CI cost, and the remaining work is the hardest-for-least-count (cross-tenant RLS clusters, the
91-tag owner domain file, shared-core dominoes). This is the natural point to redirect effort.

## 3. What exists today (the head start)

From the codebase audit (see the design doc §3 for detail), we are **not starting from zero**:

| Piece | Status |
|---|---|
| `PaymentGateway` interface (`ProcessPayment`/`GetPaymentStatus`/`RefundPayment`/`ValidateWebhook`) | ✅ exists — the async contract is already the right shape |
| Gateway registry (`RegisterPaymentGateway`) | ✅ exists (string-keyed; Stripe wired as reference) |
| `Payment` aggregate status machine + `ProviderDetails`/`ExternalReference` jsonb | ✅ exists — models pending→settled/refunded |
| Webhook route `POST /api/v1/payments/webhooks/:provider` → `ProcessWebhook` | ⚠️ exists but **Stripe-shaped + uses a placeholder tenant** (correctness bug) |
| `OrangeMoneyGateway` (HTTP, HMAC signing, MSISDN validation, USSD, real `ValidateWebhook`) | ⚠️ **fully written but unwired**, single-config (not per-tenant) |
| Wave / MTN adapters | ❌ none (enums only) |
| Per-tenant credential store | ❌ none (only a platform-wide `STRIPE_API_KEY` env) |
| Secure secret storage (`FieldEncryptor` + Vault `KeyProvider`) | ✅ exists (used for documents) — ready to hold tenant API keys |
| Mobile-money mock backend | ❌ none |
| Ledger idempotency anchor (`uq_ledger_entries_tenant_source_idempotent`) | ✅ exists — safe webhook posting |

## 4. Phased execution plan

Each phase is independently shippable behind a per-tenant capability flag. T-shirt sizes are rough
engineering estimates (S ≈ days, M ≈ 1–2 wks, L ≈ 2–4 wks) — to be firmed up at phase kickoff.

### Phase 0 — Async plumbing & seam hardening (no provider) — **M**
Foundational, provider-agnostic; de-risks everything after.
- **Webhook hardening (correctness-critical):** fix the placeholder tenant — resolve the real tenant
  from a tenant-scoped payment reference embedded at initiation; add per-provider callback parsing
  (stop assuming the Stripe envelope); enforce `ValidateWebhook` before any state change.
- **Settle-then-post via the outbox:** replace the fire-and-forget `autoPostPaymentLedgerEntries`
  goroutine with a durable path — on a verified callback, flip `Payment` status + emit a domain event
  in the same tx; a handler posts to the direct ledger idempotently on `(tenant_id, source_type,
  source_id)`. Pending payments post nothing.
- **Per-tenant credential store:** new RLS-fenced `financial.payment_provider_credentials`
  (`tenant_id, provider, merchant_id, encrypted_api_key, encrypted_secret, base_url, environment,
  enabled, rotated_at`), secrets encrypted via `FieldEncryptor`/Vault. A `GatewayResolver.For(ctx,
  tenant, provider)` that loads decrypted per-tenant config and constructs a provider adapter —
  replacing the global registry.
- **Reconciliation sweeper skeleton:** poll `GetPaymentStatus` for stuck-pending payments; timeout → expired.

### Phase 1 — Mock provider backend + end-to-end validation — **S–M**  ← *first shippable milestone*
- A `mock_momo` provider implementing `PaymentGateway` that simulates the full async lifecycle and
  **emits real signed webhook callbacks** back into the production settle-then-post → outbox → ledger
  path (unlike Stripe's in-process mock).
- Configurable outcomes (approve / decline / timeout / delayed) per test MSISDN.
- Validates the entire chain — credential store, per-tenant resolution, webhook hardening,
  reconciliation, ledger posting — **before any operator contract exists**, and unblocks frontend/e2e.

### Phase 2 — Orange Money — **M**
- Adapt the existing `OrangeMoneyGateway` to per-tenant config + `GatewayResolver`; implement its
  callback parser; sandbox e2e against a real tenant's keys.

### Phase 3 — Wave — **M**
- New `WaveGateway` on the shared adapter base per Wave's API + webhook spec.

### Phase 4 — MTN / Moov, refunds, disputes — **M–L**
- Enums already exist; add remaining rails + refund/dispute flows.

**Frontend + tenant self-service** (credential management UI: enter/rotate/disable keys, sandbox vs
live, "test connection") runs alongside Phases 0–1 — sized **M** total.

## 5. Technical decisions (settled vs. open)

**Settled:**
- Extend the `Payment` aggregate; do **not** revive `PaymentWorkflow` (dormant seam already removed).
- BYO per-tenant credentials (platform is not merchant-of-record); secrets via `FieldEncryptor`/Vault.
- Settle-then-post to the direct ledger, idempotent on `(tenant, source_type, source_id)`, via the outbox.
- Unified `PaymentGateway` interface + per-provider adapters; optional MSISDN-prefix routing.

**Open (decide at Phase kickoff):**
- Reference scheme for webhook→tenant resolution (what token we embed at initiation).
- Whether provider fees post as a distinct ledger leg (`ProcessingFee` exists) and who bears them.
- Credential rotation UX + behavior for in-flight payments on rotate/disable.
- Wave/Orange exact callback envelopes + sandbox availability (drives adapter contracts).

## 6. Prerequisites & dependencies

- **None from the GORM exit** block Phases 0–1. (Financial is pgx; the mock path touches no legacy GORM.)
- **Operator access** (contracts, sandbox credentials, webhook allow-listing) is required for Phases
  2–3 — but Phase 1 (mock) explicitly removes this from the critical path so build can start immediately.
- **Vault** must hold the per-tenant credential encryption key (the `FieldEncryptor` KeyProvider is
  already Vault-backed).
- Webhook endpoints must be publicly reachable + tenant-resolvable (infra/ingress consideration).

## 7. Risks & mitigations

| Risk | Mitigation |
|---|---|
| Post-on-pending (money recognized before settlement) | Settle-then-post rule (Phase 0); ledger idempotency guard |
| Lost/duplicated webhooks | Outbox durability + reconciliation sweeper + `(tenant,source_type,source_id)` uniqueness + event-id dedupe |
| Placeholder-tenant webhook bug (exists today) | Fixed in Phase 0 before any real provider |
| Leaking tenant API keys | Encrypt-at-rest (Vault), mask-on-read, never log; RLS isolation; covered by tests |
| Building against unavailable operator sandboxes | Mock-first (Phase 1) validates everything without operator access |
| `CreateTransactionCtx` drops `Metadata` (known) | Audit if settlement routes provider refs through the sync tx twin |

## 8. Effort & sequencing summary

- **To first demonstrable milestone (Phases 0+1):** ~**M + S–M** — a working, testable mobile-money
  flow end-to-end on the mock, with per-tenant credentials + durable ledger posting. This is the
  recommended initial commitment; it produces a demoable result and de-risks the rest.
- **To first live operator (Phase 2, Orange Money):** + **M**, gated on operator sandbox access.
- **Wave (Phase 3):** + **M**. **MTN/Moov + refunds (Phase 4):** + **M–L**.
- GORM exit continues as **background** (opportunistic: finish a module's exit when a feature touches it).

## 9. Recommendation & what you're deciding

**Recommend: approve the pivot; commit to Phases 0+1 now** (async plumbing + mock backend + e2e),
scope Phase 2 (Orange Money) to start once operator sandbox access is in hand, and demote the GORM
exit to background.

**Decisions requested:**
1. **Go/no-go on the pivot** (redirect focus to mobile money now).
2. **Initial scope** — Phases 0+1 (recommended) vs. straight to a live provider (needs operator access first).
3. **Provider order** — Orange Money first (adapter mostly written) then Wave, or vice-versa.
4. **GORM-exit disposition** — background burn-down (recommended) vs. finish the cheap leaves first (~a day) vs. pause entirely.
