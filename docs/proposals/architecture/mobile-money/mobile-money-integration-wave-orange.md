# Mobile-Money Integration (Wave + Orange Money) — Architecture Proposal

> **Status (reviewed 2026-11-15): partially implemented.** Phase 0 (async plumbing) and phase 1 (mock providers, end to end) shipped in #960–#987. Phases 2–4 (real Orange, Wave, MTN/Moov, refunds) have not started. §3 and §3.6 describe the code before #960. The reference-scheme question in §8 was settled in the [async plumbing design](mobile-money-phase0-design.md) §4. Mocks are selected per provider by `MOMO_MOCK_PROVIDERS`, not by the sandbox flag (§5.9). See the [index](README.md) for the reading order and what is live.

> Go-forward design for integrating Wave and Orange Money payment APIs into MAAGI's financial
> module, and how asynchronous mobile-money settlement must interact with the direct
> event-driven ledger. Companion to `docs/design/financial-workflows-and-transactions.md` (the
> original, partly-unbuilt payment-workflow design this proposal supersedes/reframes) and the
> ledger design docs (`event-driven-ledger-followups.md`, the ledger-flip design).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-21 | Initial proposal. Captures the (a) product intent — Wave + Orange Money as the first real gateway integrations for the target market; (b) an accurate inventory of the existing-but-dormant scaffolding (`PaymentGateway` interface, `OrangeMoneyGateway`, the `PaymentWorkflow` aggregate, the Stripe-shaped webhook path); (c) the core design problem — asynchronous settlement vs. the synchronous direct-ledger posting; (d) the proposed async lifecycle + ledger-impact rules; (e) the decision it forces on the GORM-exit `payment_workflow` cleanup. |
| 0.2 | 2026-09-21 | Expanded per product direction: **per-tenant BYO-credentials** model (§5.7 — each tenant contracts operators directly and stores its own API keys, encrypted), a **unified provider abstraction** with MSISDN-prefix routing (§5.8), and a **mock provider backend as the first deliverable** (§5.9). Added a concrete "does it exist today" audit (§3.6): no Wave/MTN adapter, no per-tenant credential store, no mobile-money mock — but the `FieldEncryptor`+Vault `KeyProvider` and a config-parameterised `OrangeMoneyGateway` are reusable. Added prior-art note (PaidMada, §10) and folded its borrowable patterns in. |
| 0.3 | 2026-09-21 | **DECISION: extend the `Payment` aggregate (Option A); do not revive `PaymentWorkflow`** (§5.6). Mobile money rides the existing `Payment` status machine — no new `payment_workflows` table, no orchestrator aggregate. This makes the whole dormant `PaymentWorkflow` seam removable in GORM-exit cleanup (impl + factory hooks + interface + Mock + the unused `PaymentService.workflowRepo`), recorded in §6 and resolving the §8 open question. |
| 0.4 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |

---

## 1. Why this matters (product intent)

Mobile money (Wave, Orange Money, and later MTN/Moov) is the **dominant consumer payment rail** in
MAAGI's West-African target market (XOF countries — Côte d'Ivoire, Senegal, Mali, Guinea). Rent
collection, deposits, and agency fees will overwhelmingly be paid this way, not by card or bank
transfer. **Wave and Orange Money are the planned first integrations**, scheduled to start once the
GORM-exit programme lands.

**Operating model — BYO per-tenant credentials.** The platform is not a merchant-of-record
aggregator: **each tenant signs its own contract with each operator and provides its own API
credentials**, which the platform stores securely and uses on the tenant's behalf, so settlement
lands in the tenant's own operator account. The platform's job is a **unified provider abstraction**
over Wave/Orange/MTN (their flows are similar enough to share one contract) plus secure per-tenant
credential management (§5.7–5.8). To validate the end-to-end flow before any operator contract or
keys exist, the **first deliverable is a mock provider backend** that exercises the real settlement
path (§5.9).

This proposal exists so the design is not lost during GORM-exit cleanup: the payment-workflow
scaffolding looks like dead code (it is dormant — see §3) and is a candidate for deletion, but it is
the seed of a **critical, funded, near-term feature**. This document records the intent, reconciles
it with the architecture that has since matured (the direct event-driven ledger), and defines the
target design.

## 2. The core problem: asynchronous settlement meets a synchronous ledger

A card charge can complete synchronously in one request. **Mobile money cannot.** The canonical flow is:

1. The app *initiates* a collection request to the provider (amount, payer MSISDN, reference).
2. The provider prompts the payer **out-of-band** — a USSD push / an in-app approval (Wave) — which
   the payer approves seconds-to-minutes later, or never.
3. The provider notifies MAAGI of the final outcome **asynchronously**, via a **webhook callback**
   (and/or a status endpoint we poll).

So a mobile-money payment is **pending for an unbounded interval** and its terminal state
(`completed` / `failed` / `expired`) arrives on a *separate* inbound request. The financial
consequence is the crux of this proposal:

> **A pending mobile-money payment must post NOTHING to the ledger. Money is only recognised on
> confirmed settlement — the provider callback — and that posting must be durable and idempotent
> against retries and duplicate callbacks.**

Getting this wrong in either direction is a real-money defect: post on initiation and a payer who
never confirms leaves the tenant's books overstated; fail to post on a callback we did receive and
rent looks unpaid.

## 3. What already exists today (accurate inventory)

The codebase already carries **three overlapping payment mechanisms** plus a webhook path. This
matters: the integration is *not* greenfield, but the pieces are uneven — some live, some dormant,
some stubbed. All references are against `internal/modules/financial/`.

### 3.1 The gateway seam — EXISTS, mostly the right shape
- **`PaymentGateway` interface** (`application/services/payment_service.go:50`) already declares the
  full async surface:
  ```go
  ProcessPayment(ctx, PaymentRequest) (*PaymentResult, error)   // initiate
  RefundPayment(ctx, paymentID string, amount Money) (*RefundResult, error)
  GetPaymentStatus(ctx, externalID string) (*PaymentStatus, error)   // poll
  ValidateWebhook(payload []byte, signature string) error            // verify callback
  ```
- **String-keyed registry:** `paymentGateways map[string]PaymentGateway` + `RegisterPaymentGateway(provider, gw)`.
  Adding a provider = implement the 4 methods + register under a provider key.
- **`PaymentResult`** already carries `ExternalID`, `Status`, `RedirectURL`, `QRCode`, `PaymentData`,
  `EstimatedTime` — enough to represent a pending mobile-money initiation with a USSD/QR payload.

### 3.2 The provider adapters — PARTIAL / DORMANT
- **`gateways/orange_money_gateway.go`** — a **real, fully-written HTTP adapter** (POST `/api/v1/payments`,
  HMAC-SHA256 signing, West-African MSISDN validation, USSD generation, real `ValidateWebhook` HMAC
  compare) — **but never instantiated or registered anywhere.** It needs a config source
  (baseURL/apiKey/secretKey) + an `HTTPClient`. Dormant, not dead: a strong starting point.
- **`gateways/stripe/stripe_gateway.go`** — the **only wired gateway** (`financial.go:439`, provider
  key `"stripe"`), runs in mock mode when `STRIPE_API_KEY` is empty; real Checkout Session + real
  `t=…,v1=…` signature verification when keyed.
- **`gateways/stripe_gateway.go`** (a *second*, top-level Stripe adapter) — `ValidateWebhook` is a
  stub; not wired. Redundant; should be removed to avoid confusion.
- **No Wave adapter exists.** `PaymentMethodWave` and `PaymentMethodOrangeMoney` are defined in
  `domain/payment.go`, but no gateway is registered for `"wave"` or `"orange_money"` — so an
  `InitiatePayment` with those providers falls through the registry check and the payment just sits
  `pending` forever.

### 3.3 The webhook path — EXISTS but Stripe-shaped and tenant-unsafe
- Route: `POST /api/v1/payments/webhooks/:provider` (**no auth**) → `payment_handler.HandleWebhook`
  → `PaymentService.ProcessWebhook`.
- **Two correctness gaps that block any real async provider:**
  1. **Placeholder tenant/user** — the handler does `tenantID := sharedDomain.NewID()` /
     `userID := NewID()` (`payment_handler.go:634-635`) with a comment "would be determined from
     webhook data". A random tenant means the payment lookup and any RLS-scoped ledger post cannot
     resolve to the real tenant.
  2. **Stripe-only envelope parsing** — `ProcessWebhook` assumes `{type, data.object}` and maps
     Stripe event names to status. An Orange Money / Wave callback would not be parsed, even though
     `OrangeMoneyGateway.ValidateWebhook` exists.

### 3.4 The `PaymentWorkflow` aggregate — DORMANT scaffolding
- `domain/workflow.go` implements a rich payment **state machine** (Initiated → Validating →
  Processing → AwaitingAuth / Pending → Completed / Failed / Expired / Refunded) with a guarded
  transition table, per-step audit trail (`WorkflowSteps` jsonb), retry accounting, and timeouts.
- Its repository interface (`domain.PaymentWorkflowRepository`) has exactly the queries an async
  sweeper needs: `GetByPaymentID`, `GetByState`, `GetExpiredWorkflows`, `GetRetryableWorkflows`.
- **But: no orchestrator/service was ever built, `PaymentService` never calls it, the concrete GORM
  repo is unwired (prod injects a `MockPaymentWorkflowRepository`), and the `financial.payment_workflows`
  table does not exist** (no migration; `to_regclass` is NULL). It is the seed of *this* proposal.

### 3.5 The `Payment` aggregate — LIVE, has a lighter state machine of its own
- `domain/payment.go` already has a validated status machine (`pending → processing →
  completed/failed/cancelled/refunded/expired/on_hold`, `isValidStatusTransition`), plus
  `ExternalReference`, `ProviderDetails` (jsonb), and `PaymentMethodDetails` (jsonb) — enough to
  represent an async mobile-money payment and its provider payloads without a second aggregate.

### 3.6 "Does it exist today?" — the concrete audit (Wave / Orange Money / MTN)
Direct answer to the question that prompted this update:

| Capability | Status today |
|---|---|
| **Wave** adapter | ❌ none — `PaymentMethodWave` enum only |
| **Orange Money** adapter | ⚠️ `gateways/orange_money_gateway.go` — **fully written** (HTTP, HMAC signing, MSISDN validation, USSD, real `ValidateWebhook`) but **never instantiated/registered**; single-config, not per-tenant |
| **MTN** adapter | ❌ none — `PaymentMethodMTNMoney` (`"mtn_momo"`) + `PaymentMethodMoovMoney` enums only |
| Wired gateway | only Stripe (`gateways/stripe/`, mock unless `STRIPE_API_KEY`), platform-level |
| **Per-tenant credential store** | ❌ none — the only provider creds are `os.Getenv("STRIPE_API_KEY")` (platform-wide) |
| **Mobile-money mock backend** | ❌ none — only Stripe's in-process mock *mode*; no simulatable operator sandbox |
| Secure secret storage (reusable) | ✅ `internal/shared/infrastructure/encryption`: `FieldEncryptor` (`Encrypt`/`Decrypt` → `EncryptedField`) over a Vault-backed `KeyProvider`. Used for documents today; **not yet for any tenant business field** — this is the mechanism for storing tenant API keys. |
| Per-tenant gateway construction (feasible?) | ✅ `NewOrangeMoneyGateway(OrangeMoneyConfig{MerchantID,APIKey,SecretKey,BaseURL}, logger, httpClient)` is already config-parameterised — a per-tenant instance is a matter of sourcing config from decrypted tenant creds |

**Bottom line:** none of Wave/Orange/MTN is live. Orange Money is a strong head-start (dormant), the encryption + config primitives for a BYO-credentials model exist, but the per-tenant credential store, the per-tenant gateway resolution, the Wave/MTN adapters, and a mobile-money mock **do not exist and are net-new**.

## 4. How the direct ledger works today (and the impact point)

Payments reach the ledger through **durable, idempotent, outbox/inbox-backed** paths — with one
notable exception that this proposal must route around.

| Path | Trigger | Idempotency | Durable? |
|------|---------|-------------|----------|
| **Rent payment** (`payment_received_event_handler.go`) | event `rental.payment.received` | **inbox** `ProcessIdempotent` (message-id keyed) | ✅ outbox/inbox |
| **Transaction projection** (`ledger_projector.go`) | event `transaction.created` | `LedgerEntriesExistForTransaction` (sole writer) | ✅ outbox |
| **Invoice poster** (`invoice_ledger_poster.go`) | invoice/allocation | `ExistsBySource(source_type, source_id)` per leg | flag-gated (dormant) |
| **Gateway auto-post** (`payment_service.autoPostPaymentLedgerEntries`) | `ProcessWebhook` marks completed | `ExistsBySource("payment", id)` | ⚠️ **fire-and-forget goroutine on `context.Background()`, NOT outbox-backed** |

**The ledger's idempotency anchor** is a unique DB constraint on
`financial.ledger_entries(tenant_id, source_type, source_id)` (`uq_ledger_entries_tenant_source_idempotent`)
plus `ledgerRepo.ExistsBySource(...)`. This is exactly the primitive a webhook needs: replayed or
duplicated provider callbacks for the same payment collapse to a single ledger effect.

**The impact point:** today the *only* way a gateway payment reaches the ledger is the
`autoPostPaymentLedgerEntries` **goroutine** — spawned from `ProcessWebhook`, running on a
background context, not written through the outbox. For real money arriving via webhook that is not
acceptable: a process crash between "mark completed" and "post ledger" loses the posting silently.
**Mobile-money settlement must post through the durable outbox path, not a detached goroutine.**

## 5. Proposed design

### 5.1 Guiding principles
1. **Settle-then-post.** Initiation creates a `pending` payment and touches no ledger. The ledger is
   written **only** when a verified provider callback (or reconciled poll) confirms settlement.
2. **One durable, idempotent posting path.** Mobile-money completion emits a domain event to the
   **outbox in the same tx** as the payment status flip; a handler posts to the ledger idempotently
   by `(tenant_id, source_type, source_id)`. Retire the fire-and-forget goroutine for this flow.
3. **Reuse the existing seam.** Build Wave/Orange as `PaymentGateway` implementations behind the
   existing registry — do **not** invent a parallel abstraction.
4. **Provider-agnostic core, provider-specific edges.** Signature verification and callback parsing
   live in each gateway adapter; the service and ledger stay provider-neutral.

### 5.2 The async lifecycle
```
InitiatePayment(provider=wave|orange_money)
  └─ create Payment{status: pending}          ── ledger: NOTHING
  └─ gateway.ProcessPayment → provider collection request
  └─ store ExternalReference + ProviderDetails (USSD/deep-link/QR)
  └─ return pending + instructions to caller

… payer approves out-of-band …

POST /api/v1/payments/webhooks/:provider      (provider → MAAGI)
  └─ gateway.ValidateWebhook(payload, signature)   ── reject on bad sig
  └─ resolve TENANT from payload/reference (fix the placeholder)
  └─ resolve Payment by ExternalReference
  └─ WithinTenantTx:
        Payment.UpdateStatus(completed|failed)      ── validated transition + status history
        SaveEventCtx(PaymentSettledEvent)           ── outbox, SAME tx
  (commit)

PaymentSettled handler (durable, idempotent)
  └─ ExistsBySource("mobile_money_payment", paymentID, tenant)? → skip
  └─ post settlement legs to the direct ledger
```

### 5.3 Ledger impact — the rules
- **Pending → no entries.** Only a settled payment posts. This preserves the invariant that ledger
  balances reflect *recognised* money.
- **Settlement posts through the outbox**, keyed by a dedicated `source_type` (e.g.
  `mobile_money_payment`) + `source_id = payment.ID`. The unique constraint makes duplicate/replayed
  callbacks a no-op. Prefer routing mobile-money completion through the **`transaction.created` →
  LedgerProjector** path (already the durable, sole-writer projection) or the
  `rental.payment.received` path, rather than the detached goroutine.
- **Cash-basis owner/agency legs** post on collection (settlement), consistent with the existing
  rent-payment double-entry — mobile money simply becomes another confirmed collection channel.
- **Refunds reverse.** `RefundPayment` → `charge.refunded`-equivalent callback → a compensating
  ledger entry with its own `source_type`/`source_id`, never an in-place mutation.
- **Invoice reconciliation.** When the payment carries an `InvoiceID`, settlement feeds the same
  allocation/reconciliation the invoice-first flow already uses (delta→0), so a mobile-money payment
  closes an invoice exactly like any other.

### 5.4 Webhook hardening (prerequisite for ANY async provider)
1. **Tenant resolution** — derive the real tenant from the provider payload / our own reference
   (embed a tenant-scoped payment reference at initiation), replacing the placeholder `NewID()`.
2. **Per-provider parsing** — dispatch on `:provider` to a gateway-specific callback parser; stop
   assuming the Stripe envelope.
3. **Signature verification** — already contracted via `ValidateWebhook`; enforce it before any state
   change (Orange Money HMAC is written; Wave TBD from their spec).
4. **Idempotent + replay-safe** — dedupe on provider event id; the ledger `ExistsBySource` guard is
   the second line of defence.
5. **Fix `InitiatePayment` status-setting** — it currently sets `payment.Status` directly (bypassing
   `UpdateStatus` validation + status history); route through `UpdateStatus`.

### 5.5 Reconciliation (missed callbacks are inevitable)
Webhooks get lost. A **reconciliation sweeper** polls `GetPaymentStatus(externalID)` for payments
stuck `pending` past a threshold and drives them to a terminal state; a timeout marks them `expired`.
This is exactly what the dormant `PaymentWorkflowRepository` queries (`GetByState`,
`GetExpiredWorkflows`, `GetRetryableWorkflows`) were designed for — see §6 for whether to revive that
aggregate or fold the same queries onto the `Payment` model.

### 5.6 `PaymentWorkflow` aggregate — DECIDED: extend the `Payment` aggregate (Option A)

**Decision (2026-09-21): extend the live `Payment` aggregate; do not revive `PaymentWorkflow`.**

The `Payment` status machine (`pending → processing → completed/failed/cancelled/refunded/expired`)
plus `ProviderDetails`/`PaymentMethodDetails` jsonb and `ExternalReference` already model an async
mobile-money payment and its provider payloads. Mobile money rides on this:
- The async lifecycle (§5.2) drives `Payment.UpdateStatus` transitions; provider payloads live in
  `ProviderDetails`/`PaymentMethodDetails`; `ExternalReference` anchors the webhook lookup.
- The reconciliation sweeper (§5.5) queries `financial.payments` by status/age directly — no second
  table, no second state machine to keep in sync.
- **No new `financial.payment_workflows` table and no orchestrator aggregate.** If a richer
  step-by-step provider-interaction audit is ever needed, it can be added later as an append-only
  event/audit log keyed off payment events — not as a parallel aggregate.

Consequence: the dormant `PaymentWorkflow` scaffolding is **not part of the target design** and is
removed outright (see §6). *Rejected — Option B (revive `PaymentWorkflow`):* a dedicated
orchestration/audit aggregate + new table + keeping two state machines in sync, unjustified when the
`Payment` model already covers the need.

### 5.7 Per-tenant BYO-credentials — the operating model
**Each tenant signs its own contract with each operator and supplies its own API credentials; the
platform stores them securely and acts on the tenant's behalf.** The platform is *not* a merchant of
record and does *not* hold platform-wide operator credentials — settlement lands in the tenant's own
operator account. This drives the design:

- **A per-tenant credential store.** A new tenant-scoped, RLS-fenced table (e.g.
  `financial.payment_provider_credentials`: `tenant_id, provider, merchant_id, encrypted_api_key,
  encrypted_secret, base_url, environment (sandbox|live), enabled, rotated_at`). Secret columns are
  **encrypted at rest via the existing `FieldEncryptor` over the Vault-backed `KeyProvider`** (§3.6) —
  ciphertext in Postgres, keys in Vault; plaintext keys never touch the DB or logs. This is the first
  business use of `FieldEncryptor` beyond documents.
- **Per-tenant gateway resolution replaces the platform-level registry.** Today
  `paymentGateways map[string]PaymentGateway` is a single global map keyed by provider. It becomes a
  **`GatewayResolver.For(ctx, tenantID, provider) (PaymentGateway, error)`** that loads the tenant's
  decrypted config and constructs (or caches) a provider adapter bound to *that tenant's* creds. The
  `OrangeMoneyConfig`-style constructors already accept config, so this is wiring, not rewrites.
- **Tenant self-service.** Tenants manage their operator credentials in-app (enter/rotate/disable keys,
  pick sandbox vs live, run a "test connection"). Credential CRUD is a small tenant-admin surface;
  writes go through the encryptor; reads never return plaintext (mask to last-4 / "configured").
- **Capability gating.** A tenant only offers the operators it has configured — the enabled providers
  drive which payment methods appear at checkout for that tenant (ties into
  `project_payment_methods_are_a_customization_dimension`).
- **Security posture.** Encrypted at rest (Vault-managed keys), decrypted only in-memory at call time,
  never logged, masked in API responses, rotatable; RLS keeps one tenant's creds invisible to another.

### 5.8 Unified provider abstraction (Wave / Orange / MTN / Moov)
The provider flows are similar enough to share one contract — which the `PaymentGateway` interface
already is. Standardise around it:

- **One interface, per-provider adapters.** Each operator implements the 4-method `PaymentGateway`
  (initiate / status / refund / verify-webhook); a small shared base handles common concerns (signing,
  HTTP, MSISDN parsing, retry) — mirroring the reference's `BaseProvider` pattern (§10).
- **Unified request/response shapes** (`PaymentRequest`/`PaymentResult` already exist) so the service
  and ledger stay provider-neutral; provider-specific fields ride in `ProviderDetails`/`PaymentData`.
- **MSISDN-prefix routing (optional convenience).** Provider can be auto-detected from the payer's
  phone prefix (à la PaidMada's 032/034/033 mapping) per country — but constrained to the operators the
  tenant has actually configured (§5.7). Explicit provider selection stays available.
- **A provider capability matrix** (collections now; disbursements/refunds later; USSD vs push vs QR)
  so the UI and service know each adapter's supported operations.

### 5.9 Mock provider backend — the FIRST deliverable
Before any real operator contract/keys exist, ship a **mock mobile-money provider** that implements
`PaymentGateway` and simulates the full async lifecycle end-to-end:

- **Initiate** returns a pending result + a fake USSD/deep-link and a synthetic `ExternalReference`.
- **Configurable outcomes** — per request (or per test MSISDN) simulate approve / decline / timeout /
  delayed-callback, to exercise every branch.
- **Emits real webhook callbacks** back into `POST /api/v1/payments/webhooks/:provider` with a valid
  signature, so the *actual* production settle-then-post → outbox → ledger path is exercised, not
  bypassed. This is the key difference from Stripe's in-process mock mode.
- **Registered as a provider** (e.g. `"mock_momo"`) selected via a tenant's sandbox environment flag,
  so a tenant with no real operator contract can still validate the whole flow.

This lets us validate the credential store, per-tenant resolution, webhook hardening, reconciliation,
and ledger posting **now**, and swap in the real Wave/Orange/MTN adapters behind the same interface
once operator access lands — de-risking the integration and unblocking frontend/e2e work.

## 6. Impact on the GORM-exit programme (decision needed NOW)

This proposal directly answers the open GORM-exit question about
`financial/infrastructure/repositories/payment_workflow_repository.go`:

- The concrete GORM repo is **dead today** (unwired, mocked in prod, targets a non-existent table)
  and, whichever option above we pick, **will be rewritten from scratch** — as greenfield sqlc
  against a *newly designed* schema (Option B) or removed entirely (Option A). Either way, **the
  existing GORM impl carries no forward value.**
- **GORM-exit action (now decided — Option A chosen, §5.6):** remove the whole dormant seam, not just
  the impl. Delete `payment_workflow_repository.go` + its factory hooks (`CreatePaymentWorkflowRepository`,
  the `CreateAllRepositories` slot), **and** the `domain.PaymentWorkflowRepository` interface, the
  `MockPaymentWorkflowRepository`, and the unused `workflowRepo` field/param on `PaymentService` (it is
  stored but never called). This clears the financial baseline entry and removes ~all `payment_workflow`
  surface. Nothing is lost — mobile money is built on the `Payment` aggregate (§5.6), so the target
  design never uses `PaymentWorkflow`.
- **Do NOT** invest in migrating the current GORM `payment_workflow` repo to sqlc as part of GORM-exit:
  it would generate a working repo against a table that doesn't exist for an aggregate nobody
  constructs — building a dormant feature, not migrating a live one.

## 7. Phased roadmap (post-GORM-exit)

1. **Phase 0 — plumbing & seam cleanup (no provider).** Fix webhook tenant resolution + per-provider
   parsing + signature enforcement; route settlement through the outbox (retire the fire-and-forget
   goroutine); delete the redundant top-level `stripe_gateway.go`; resolve the Option A/B decision.
   Stand up the **per-tenant credential store** (§5.7, `FieldEncryptor` + Vault) and the
   **`GatewayResolver.For(ctx, tenant, provider)`** that replaces the global registry.
2. **Phase 1 — mock provider + e2e (the first validation milestone).** Ship the **mock mobile-money
   backend** (§5.9) that emits real signed callbacks; validate the entire chain — credential store →
   per-tenant resolution → initiate → pending → callback → settle-then-post → outbox → ledger →
   reconciliation — with integration + frontend/e2e tests, **before any operator contract exists.**
3. **Phase 2 — Orange Money.** Adapt the existing `OrangeMoneyGateway` to per-tenant config +
   `GatewayResolver`; implement its callback parser; sandbox e2e against a real tenant's keys.
4. **Phase 3 — Wave.** New `WaveGateway` on the shared base per Wave's API + webhook spec.
5. **Phase 4 — MTN / Moov and beyond.** Enums already exist; add disbursements/refunds/disputes.

Each provider is behind a per-tenant capability flag (driven by which creds the tenant configured),
with sandbox integration tests before any live credential is used.

## 8. Open questions
- ~~**Option A vs B** (§5.6) — extend `Payment` vs revive `PaymentWorkflow`.~~ **DECIDED 2026-09-21: Option A (extend `Payment`).**
- **Reference scheme** — what tenant-resolvable reference do we embed at initiation so the webhook can
  resolve the tenant without RLS context? (This is also how the mock and real callbacks find the tenant.)
- **Provider specifics** — Wave / Orange / MTN exact callback envelopes, signature schemes, sandbox
  availability, and whether they support disbursements (payouts) not just collections.
- **Fees** — do provider fees post as a distinct ledger leg (`ProcessingFee` exists on `PaymentResult`),
  and who bears them (tenant vs payer)?
- **Credential lifecycle** — rotation cadence, "test connection" UX, what happens to in-flight payments
  when a tenant rotates/disables keys, and validation that a tenant's keys actually work before enabling.
- **Onboarding friction** — since each tenant must contract operators directly, what is the guided
  onboarding (docs, per-country operator links) and the fallback while a tenant is un-configured?

## 9. Risk register
- **Post-on-pending** — the cardinal error; enforced by the settle-then-post rule (§5.3).
- **Lost webhook → unposted settlement** — mitigated by the outbox path + the reconciliation sweeper.
- **Duplicate/replayed callbacks** — mitigated by the ledger `(tenant, source_type, source_id)`
  uniqueness + event-id dedupe.
- **Placeholder tenant in the webhook handler** — a latent correctness bug **today**; must be fixed
  in Phase 0 before any real provider.
- **`CreateTransactionCtx` drops `Metadata`** (and 6 other fields vs its async twin) — if
  mobile-money provider references flow through the sync transaction twin, they are silently lost;
  audit that path when wiring settlement through `transaction.created`.
- **BYO-credentials key handling** — plaintext operator keys must never hit logs, DB columns, or API
  responses; enforce encrypt-on-write / mask-on-read and cover with tests.

## 10. Prior art / reference

**PaidMada** (`https://manda-ia.com/en/projects/paidmada-mobile-money`) — a Madagascar mobile-money
aggregator (Orange Money, MVola/Telma, Airtel Money). Different market, but its architecture closely
mirrors this proposal and validates the direction; borrowable patterns:

- **Unified REST API + per-operator adapters over a common `BaseProvider`** → our single
  `PaymentGateway` interface + a shared adapter base (§5.8).
- **Automatic provider detection by phone-number prefix** → optional MSISDN-prefix routing (§5.8),
  constrained here to the operators a tenant has configured (§5.7).
- **Backend-initiated intents + server-side callback validation + idempotent processing** → our
  settle-then-post lifecycle (§5.2–5.3).
- **Its explicit safeguard: separate "status shown to the customer" from "status validated in the
  database"** → precisely our pending-vs-settled distinction; the ledger reflects only DB-validated
  settlement, never the optimistic customer-facing status.
- **Test/mock mode before production operator access** → the mock provider backend as our first
  deliverable (§5.9).
- **HMAC signature verification, rate limiting, idempotency, dashboard searchability by phone/order/
  provider reference** → all fold into webhook hardening (§5.4) and operability.

Note it is a *platform-as-merchant aggregator*; MAAGI differs deliberately — **BYO per-tenant
credentials** (§5.7), so settlement lands in each tenant's own operator account, not a platform pool.
