# Mobile-Money Phase 0 — Technical Design (Async Plumbing & Seam Hardening)

> **Status (reviewed 2026-11-15): implemented** in #960 (credential store), #961 (gateway resolver), #962 (webhook hardening) and #963 (settle-then-post and reconciliation sweeper). The sweeper now runs as the River job `financial_payment_reconciliation` on the process's single River client. §2 describes the code before this work. One drift: the resolver also takes the environment (`For(ctx, tenant, provider, environment)`). See the [index](README.md).

> Detailed technical design for **Phase 0** of the mobile-money pivot. Companion to:
> - **[`mobile-money-integration-wave-orange.md`](./mobile-money-integration-wave-orange.md)** — the *what/why* (BYO per-tenant credentials, unified provider abstraction, settle-then-post, mock-first).
> - **[`mobile-money-pivot-execution-plan.md`](./mobile-money-pivot-execution-plan.md)** — the *pivot decision* + phased sequence.
>
> This doc is the *how* for Phase 0 only: the four provider-agnostic pieces that de-risk everything after, grounded in an audit of the code as it exists today. No provider is onboarded in Phase 0.

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-23 | Initial Phase 0 technical design: current-state audit, per-tenant credential store + GatewayResolver, webhook hardening (tenant resolution + per-provider parsing + validate-before-mutate), settle-then-post via outbox, reconciliation sweeper skeleton, PR breakdown, testing strategy, open decisions. |
| 0.2 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |

---

## 1. Scope

**In scope (Phase 0):**
1. **Per-tenant credential store + `GatewayResolver`** — replace the global string-keyed gateway registry with per-tenant, encrypted, RLS-fenced credentials.
2. **Webhook hardening** — fix the placeholder-tenant correctness bug, resolve the real tenant from a tenant-scoped reference, parse per-provider callback envelopes, and enforce signature validation before any state change.
3. **Settle-then-post via the outbox** — replace the fire-and-forget ledger goroutine with a durable, idempotent path; pending payments post nothing.
4. **Reconciliation sweeper skeleton** — poll provider status for stuck-pending payments; expire on timeout.

**Non-goals (later phases):** any real provider adapter wiring (Orange = Phase 2, Wave = Phase 3), the mock backend (Phase 1), the credential-management frontend, refunds/disputes (Phase 4), fee-leg accounting.

## 2. Current-state audit (what exists today)

| Seam | Location | State |
|---|---|---|
| Active gateway interface | `application/services/payment_service.go:49` `PaymentGateway` (`ProcessPayment`/`RefundPayment`/`GetPaymentStatus`/`ValidateWebhook([]byte,string) error`) | ✅ correct async shape; **this** is the contract to standardize on |
| Legacy gateway interface | `shared/domain/interfaces.go:124` `PaymentGateway` (`CheckPaymentStatus`, `ValidateWebhook(string,string) bool`) | ⚠️ Stripe-era; Orange does **not** implement it — treat as deprecated |
| Gateway registry | `payment_service.go:157` `RegisterPaymentGateway(provider, gateway)` → `map[string]PaymentGateway` | ⚠️ **global, string-keyed, one config per provider** — no per-tenant creds |
| Orange adapter | `infrastructure/gateways/orange_money_gateway.go` | ⚠️ **fully written, unwired**; single-config via `NewOrangeMoneyGateway(OrangeMoneyConfig, …)`; real HMAC `ValidateWebhook` + MSISDN validation + USSD |
| Webhook route | `presentation/routes/financial_routes.go` → `payment_handler.go:612` `HandleWebhook` | ⚠️ **`tenantID := sharedDomain.NewID()` / `userID := sharedDomain.NewID()` (lines 634–635) — random placeholder tenant** (correctness bug) |
| Webhook parsing | `payment_service.go:401` `ProcessWebhook` | ⚠️ **Stripe-shaped** (`ev["type"]`, `data.object.id`, Stripe event names); locates payment via `GetByExternalReference(providerID)` (not tenant-scoped) |
| Ledger post | `payment_service.go:496` `go s.autoPostPaymentLedgerEntries(...)` | ⚠️ **fire-and-forget goroutine** with `context.Background()` — lost on crash/restart; idempotent only via `ledgerRepo.ExistsBySource("payment", id, tenant)` |
| Payment aggregate | `domain/payment.go` | ✅ `PaymentReference` (unique, col `payment_number`, :19), `ExternalReference` (:20), `ProviderDetails` (:37), full status machine (:104), `GetByExternalReference` |
| Outbox | injected: `payment_service.go:29` `outboxStore *outbox.OutboxStore` | ✅ already a dependency — the durable path is available |
| Domain event | `domain/events.go:67` `PaymentCompletedEvent` (carries externalRef) | ✅ reusable settlement signal |
| Field encryption | `shared/infrastructure/encryption/field_encryptor.go` | ✅ AES-256-GCM, Vault-backed `KeyProvider`, `EncryptToBytes`/`DecryptFromBytes` for BYTEA |
| Ledger idempotency | migration `20260809031929_add_idempotent_source_unique_indexes.sql` | ✅ `(tenant_id, source_type, source_id)` uniqueness |
| Provider constants | `domain/payment.go:94` `orange_money` / `wave` / `mtn_momo` | ✅ enums exist |

**The two correctness defects Phase 0 must close:** (a) the webhook runs under a random tenant, so RLS context and ledger attribution are wrong; (b) settlement posts money via a goroutine that a crash silently drops.

## 3. Design

### 3A. Per-tenant credential store + `GatewayResolver`

**New table** `financial.payment_provider_credentials` (RLS-fenced; secrets encrypted at rest as BYTEA via `FieldEncryptor`):

```sql
CREATE TABLE IF NOT EXISTS financial.payment_provider_credentials (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID        NOT NULL,
    provider           TEXT        NOT NULL      -- 'orange_money' | 'wave' | 'mtn_momo' | 'mock_momo'
                       CHECK (provider IN ('orange_money','wave','mtn_momo','mock_momo')),
    environment        TEXT        NOT NULL DEFAULT 'sandbox'
                       CHECK (environment IN ('sandbox','live')),
    merchant_id        TEXT        NOT NULL DEFAULT '',
    base_url           TEXT        NOT NULL DEFAULT '',
    encrypted_api_key  BYTEA,                     -- FieldEncryptor JSON blob (nullable = unset)
    encrypted_secret   BYTEA,                     -- signing/secret key
    encrypted_webhook_secret BYTEA,               -- webhook HMAC secret
    enabled            BOOLEAN     NOT NULL DEFAULT FALSE,
    rotated_at         TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by         UUID        NOT NULL,
    updated_by         UUID        NOT NULL,
    UNIQUE (tenant_id, provider, environment)
);
-- RLS per the project convention (app.current_tenant() + FORCE) — see
-- rls-table-inventory.md "Policy Convention".
ALTER TABLE financial.payment_provider_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_provider_credentials FORCE  ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payment_provider_credentials
    FOR ALL USING (tenant_id = app.current_tenant());
```

Notes:
- **No new schema** → no `CREATE SCHEMA` → the migration is trivially `migration_role`-runnable (satisfies the parity guardrail from PR #957). It DDLs only inside the already-owned `financial` schema.
- Secrets are **never** stored or logged in plaintext; columns are BYTEA holding the `FieldEncryptor` JSON envelope (same pattern as owner/rental encryption services).
- `(tenant_id, provider, environment)` unique so a tenant can hold sandbox + live side by side.

**Domain** (`financial/domain`): a `PaymentProviderCredential` entity (plaintext fields in memory) + `PaymentProviderCredentialRepository` interface (`GetEnabled(ctx, tenant, provider, env)`, `Upsert`, `Disable`, `List`).

**Infra** (`financial/infrastructure/repositories`): a pgx repository (matching the module's existing pgx/sqlc split) that encrypts on write / decrypts on read via an injected `*encryption.FieldEncryptor`. Reads run under the tenant RLS context.

**`GatewayResolver`** — lives in `financial/infrastructure/gateways` (which already imports `services`, avoiding an import cycle; the resolver returns the `services.PaymentGateway` interface):

```go
// GatewayResolver builds a per-tenant, per-provider PaymentGateway from stored
// credentials. Replaces the global RegisterPaymentGateway registry for momo.
type GatewayResolver interface {
    For(ctx context.Context, tenant sharedDomain.ID, provider string) (services.PaymentGateway, error)
}
```

- `For` loads the enabled credential row (RLS-scoped), decrypts, builds the provider config (e.g. `OrangeMoneyConfig`), and constructs the adapter (`NewOrangeMoneyGateway(cfg, logger, httpClient)`).
- Returns a typed `ErrProviderNotConfigured` when no enabled row exists → callers surface a clean 4xx.
- Adapters are cheap to construct per call; if profiling later shows cost, add a short-TTL cache keyed by `(tenant, provider, env, rotated_at)` — **out of scope for Phase 0**.
- The global registry stays for Stripe (reference) during the transition; momo goes through the resolver. No big-bang removal.

### 3B. Webhook hardening

Three fixes, all in the webhook path:

1. **Real tenant resolution (kills the placeholder).** Today `HandleWebhook` (`payment_handler.go:634`) fabricates a tenant. Instead:
   - At **initiation**, send our own `PaymentReference` (already unique, we control it) to the provider as the merchant/order reference.
   - On **callback**, extract that reference from the provider payload, look the payment up by it via a SECURITY DEFINER lookup (the webhook arrives with **no tenant context** — it's an unauthenticated provider callback), and adopt `payment.TenantID` as the authoritative tenant. Set the RLS tenant context from it before any write.
   - Rationale for using `PaymentReference` over the provider's id: we control it, it's tenant-resolvable, it exists at initiation (the provider id may not round-trip identically across providers), and it needs **no new column**. See §4.
   - `userID` for webhook-driven changes becomes a well-known **system actor** constant, not a random ID.

2. **Per-provider callback parsing.** `ProcessWebhook` currently hard-codes the Stripe envelope. Introduce a small per-provider `WebhookParser` (returns a normalized `{reference, providerTxnID, status, rawEvent}`), selected by `provider`. Orange's parser maps its `OrangeMoneyWebhook` shape + status vocabulary (the adapter already has `mapOrangeMoneyStatus`). Stripe keeps its existing parsing.

3. **Validate before mutate.** Keep `ValidateWebhook(payload, signature) error` as the **first** step (it already is at `:413`), but source the gateway from the **`GatewayResolver`** (per-tenant webhook secret) rather than the global registry — resolve the tenant first (step 1), then the tenant's gateway, then validate. No state change occurs before a valid signature.

### 3C. Settle-then-post via the outbox

Replace the fire-and-forget goroutine (`payment_service.go:496`) with a durable, idempotent path:

- On a **verified** terminal callback, in a **single transaction**: flip `Payment.Status` (+ persist `ProviderDetails`) **and** enqueue a `PaymentCompletedEvent` to the **outbox** (`outboxStore`, already injected). No ledger work inline.
- A dedicated **event handler** (subscribing to `PaymentCompletedEvent`) performs the existing double-entry posting logic — moved out of `autoPostPaymentLedgerEntries` — keyed idempotently on `(tenant_id, source_type='payment', source_id=payment.ID)` (the existing unique index + `ExistsBySource` guard). Redelivery is safe.
- **Pending / non-terminal callbacks post nothing** — only `completed` enqueues the settlement event. This is the "settle-then-post" rule that prevents recognizing money before the provider confirms.
- **Metadata caveat** (known issue, `feedback_sync_transaction_twins_drop_request_metadata`): verify the settlement write routes provider refs through the path that persists `Metadata`; do not reintroduce the sync-twin drop.

This reuses `PaymentCompletedEvent` and the outbox rather than inventing a new mechanism, and it removes `context.Background()` goroutine posting entirely.

### 3D. Reconciliation sweeper skeleton

- A periodic job (same scheduler mechanism the module already uses) selects payments stuck in `pending`/`processing` beyond a threshold, calls `GatewayResolver.For(...).GetPaymentStatus(externalID)`, and:
  - terminal success → drive the same settle-then-post path (idempotent, so no double-post if a late webhook also arrives);
  - terminal failure → `failed`;
  - past timeout with no resolution → `expired`.
- Phase 0 ships the **skeleton + wiring + config knobs** (interval, stuck-threshold, timeout); provider-specific tuning lands with each provider. It exists so lost/never-delivered webhooks can't strand a payment.

## 4. Decision: webhook → tenant resolution reference

**Recommendation: embed the existing `PaymentReference` as the provider-side merchant/order reference at initiation, and resolve tenant from the payment looked up by it on callback.**

- **Why:** it already exists, is unique, is tenant-resolvable (`payment → tenant_id`), needs no new column, and is under our control (provider ids may differ in format/availability across Orange/Wave/MTN).
- **Lookup mechanism:** a narrow SECURITY DEFINER function `financial.lookup_payment_tenant_by_reference(ref)` (webhooks carry no auth/tenant context, and the row is behind RLS) following the `feedback_prefer_security_definer_for_cross_rls_reads` convention with `SET search_path = pg_catalog, financial`. Returns `tenant_id` only; the handler then sets RLS context and re-reads under tenant scope.
- **Alternatives considered:** (a) provider transaction id via `GetByExternalReference` — rejected: not set until after provider responds, not guaranteed round-trippable, currently queried without tenant scope; (b) a dedicated opaque `webhook_token` column — more moving parts than reusing `PaymentReference`; revisit only if a provider forbids echoing a merchant reference.

## 5. Open decisions to confirm

Only the first affects Phase 0 build; the rest are flagged for later phases but listed for visibility:

1. **(Phase 0)** Approve `PaymentReference`-as-merchant-reference + SECURITY DEFINER tenant lookup (§4). ← *needs your nod*
2. (Phase 2+) Whether provider processing fees post as a distinct ledger leg (`ProcessingFee` exists on `PaymentResult`) and who bears them.
3. (Frontend) Credential rotation UX + behavior for in-flight payments on rotate/disable (schema already carries `rotated_at`/`enabled`).
4. (Phase 2/3) Exact Wave/Orange callback envelopes + sandbox availability (drives each parser).

## 6. Increment / PR breakdown

Each is independently shippable and reviewable; sequence respects dependencies. Sizes are rough.

| PR | Scope | Depends on | Size |
|----|-------|-----------|------|
| **P0-1** | Credential store: migration + domain entity + repo (encrypted) + `GatewayResolver` (Orange construction) + unit/integration tests. Not yet wired into the webhook. | — | M |
| **P0-2** | Webhook hardening: tenant-resolution via `PaymentReference` + SECURITY DEFINER lookup; per-provider `WebhookParser`; resolve gateway via `GatewayResolver`; validate-before-mutate; system-actor userID. Fixes `HandleWebhook` placeholder. | P0-1 | M |
| **P0-3** | Settle-then-post: move ledger posting into a `PaymentCompletedEvent` handler; same-tx status-flip + outbox enqueue; delete the `go autoPost` path; idempotency + metadata-preservation tests. | P0-2 | M |
| **P0-4** | Reconciliation sweeper skeleton + config + tests. | P0-1 (resolver) | S |

(Phase 1's mock provider then rides on top of P0-1..P0-4 to exercise the whole chain end-to-end with no operator.)

## 7. Testing strategy

- **Unit:** resolver builds the right adapter from decrypted creds; `ErrProviderNotConfigured` when disabled/missing; per-provider parser mapping; settle-then-post enqueues on `completed` and **not** on pending; idempotency guard.
- **Integration** (real Postgres, `SetupTestDatabase`): RLS isolation on `payment_provider_credentials` (tenant A can't read tenant B); encrypted-at-rest (raw column is ciphertext); SECURITY DEFINER tenant lookup returns correct tenant and nothing leaks cross-tenant; webhook end-to-end resolves the real tenant and posts exactly once.
- **Parity guardrail:** the new migration adds no schema and no `public` DDL — it only DDLs inside the already-owned `financial` schema — so `TestMigrationsAfterPhaseOneAreMigrationRoleRunnable` (PR #957) stays green. **Dev runs migrations as `migration_role`** (via `make dev-bootstrap-roles` + `DB_MIGRATION_USER`/`DB_MIGRATION_PASSWORD` in `.env.local`), matching staging/prod — so the migration is exercised under the real role locally too. The static guardrail remains the authoritative parity gate at PR time (it needs no database).
- **Security:** assert secrets never appear in logs; masked on read APIs (later PR wires the read endpoint).

## 8. Risks & mitigations

| Risk | Mitigation |
|---|---|
| Post-on-pending (recognize money early) | Settle-then-post rule (§3C); only `completed` enqueues; ledger idempotency guard |
| Lost/duplicate webhooks | Outbox durability + reconciliation sweeper (§3D) + `(tenant,source_type,source_id)` uniqueness |
| Wrong-tenant settlement (today's bug) | Tenant resolved from `PaymentReference`; RLS context set before writes; SECURITY DEFINER lookup returns tenant only |
| Leaking tenant API keys | AES-256-GCM at rest (Vault key), RLS isolation, mask-on-read, never logged; covered by tests |
| `CreateTransactionCtx` drops `Metadata` (known) | Route settlement through the metadata-preserving path; test asserts it |
| Import cycle (resolver ↔ services) | Resolver lives in `infrastructure/gateways` (already imports `services`), returns the `services.PaymentGateway` interface |
