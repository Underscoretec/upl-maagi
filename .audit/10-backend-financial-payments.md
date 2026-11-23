# Phase 1 — backend slice: financial / payments (FPAY)

## Status: complete

Commit audited: `4a1761f32` (main). Static review only — nothing was run. Paths below are relative to the repo root; `fin/` = `internal/modules/financial/`.

## 1. Scope

**Covered**
- Routes: `fin/presentation/routes/financial_routes.go` (payment gateways settings `:93-100`, `/renters/me/*` `:160-170`, `/payments/*` `:173-218`, payment links `:221-233`, webhook `:236-238`, `SetupPaymentDestinationRoutes`, `SetupPaymentBatchRoutes`, `SetupCollectionsRoutes`, `SetupArrearsRoutes` (promises), `SetupBankCatalogRoutes`); route policy `internal/shared/presentation/middleware/data_access.go` + `internal/shared/authz/persona/routes.yaml`.
- Handlers: `payment_handler.go`, `payment_link_handler.go`, `payment_renter_handler.go`, `payment_receipt_handler.go`, `payment_provider_credential_handler.go`, `invoice_settlement_handler.go`, `payment_center_handler.go`, `payment_batch_handler.go` (tenant scoping only), `payment_destination_handler.go`, `payment_promise_handler.go`, `collections_handler.go`, `bank_catalog_handler.go`.
- Services: `payment_service.go`, `payment_service_webhook.go`, `webhook.go`, `payment_link_service.go`, `payment_provider_credential_service.go`, `gateway_connection_check.go`, `invoice_payment_service.go`, `payment_correlation_service.go`, `payment_center_service.go`, `payment_destination_service.go`, `receipt_numberer.go`/`receipt_issuer.go` (idempotency only).
- Gateways: `fin/infrastructure/gateways/*` (resolver, factories, real Orange, real/mock PI-SPI, mock Wave/Orange/momo, both Stripe gateways, pending-confirmation), reconciliation sweeper + River job, `payment.completed` ledger/receipt/invoice handlers (idempotency only).
- Repos/SQL: payment, payment links, webhook tenant resolver, reconciliation reader, credential repo, batch/promise/destination/collections readers (tenant scoping), `sqlc/queries/payment.sql`, `invoice.sql` (allocation path).
- Bootstrap: `cmd/api/bootstrap/modules/financial_startup.go` (gateway/webhook/sweeper wiring), `financial.go` (`parseMockProviders`), `momo_mock_checkout.go`; `docker-compose.production-app.yml` / `docker-compose.vps.yml` env handling.
- Migrations: baseline (`financial.payments`, `receipts`, `payment_provider_credentials`, `lookup_payment_tenant_by_reference`, `list_stuck_pending_payments`), `20261115095129_payment_provider_credentials_pispi_settings.sql`, `20261115113810_payment_links.sql`.

**Skipped / shallow**: payout execution behind `/payment-batches/:id/complete` and disbursements (ledger slice); invoice issuance/numbering (billing slice); ledger posting internals (`PostRentPaymentDoubleEntry`, `ExistsBySource` uniqueness — ledger slice); `payment_links_tracking` / `payment_links_rent_notice` migrations (read only for RLS); MTN (listed provider, no adapter or parser exists); no CinetPay adapter exists in the code.

## 2. Summary

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| FPAY-01 | Critical | Webhook | Webhook signature forgeable when a gateway is enabled without a webhook secret (HMAC with empty key) | Confirmed |
| FPAY-02 | High | Config/Money | Mock and sandbox credentials settle real invoices (mock_momo always offered, no env gate; sandbox creds used for live payments) | Confirmed |
| FPAY-03 | High | Reconciliation | Sweeper expires staged cheque/bank payments after 24 h → clearance impossible | Confirmed |
| FPAY-04 | High | Money/Concurrency | Concurrent payments to the same invoice lose updates (no row lock, no version check) | Likely |
| FPAY-05 | Medium | Webhook | Webhook provider not bound to the payment's provider/method | Confirmed |
| FPAY-06 | Medium | Webhook | Real Orange signature does not cover the payment reference; parsed-field HMAC; no timestamp check | Likely |
| FPAY-07 | Medium | Webhook | No replay window / event-id idempotency; webhook can flip completed → refunded with no reversal | Confirmed |
| FPAY-08 | Medium | Money | Provider amount/currency never checked against the payment | Confirmed |
| FPAY-09 | Medium | Concurrency | Webhook + sweeper can both settle one payment (two `payment.completed` events) | Likely |
| FPAY-10 | Medium | Errors | Unauthenticated webhook is a reference/config oracle and returns raw error text; no rate limit | Confirmed |
| FPAY-11 | Medium | Reconciliation | Sweeper head-of-line blocking across all tenants (`processing` can't expire) | Likely |
| FPAY-12 | Medium | SSRF | Tenant admin sets gateway `base_url`/`token_url`; server calls it and reflects response text | Confirmed |
| FPAY-13 | Medium | Public links | Links are multi-use, push payment requests to any phone, uncapped overpay, no idempotency key | Confirmed |
| FPAY-14 | Medium | Config | Mock mode has no production guard; unauthenticated confirm endpoints with 32-bit tokens; reflected XSS in mock page | Needs verification |
| FPAY-15 | Medium | AuthZ | Enterprise agency owner/admin (`*:*`) can write the global bank catalog | Likely |
| FPAY-16 | Medium | Money | Staff refund only flips status (no gateway, ledger, allocation or invoice reversal); ignores amount; nil-deref panic | Confirmed |
| FPAY-17 | Medium | Payouts | Editing a payout destination keeps it "verified"; same permission edits and verifies | Confirmed |
| FPAY-18 | Medium | Money | Payment Center vendor payments / renter refunds: no approval, idempotency key or balance check | Confirmed |
| FPAY-19 | Low | Money | Float commission math; `formatMoney` divides minor units by 100 (XOF) | Confirmed |
| FPAY-20 | Low | Payments | Gateway status written at initiation without transition guard or settle-then-post; raw `log.Println` | Confirmed (latent) |
| FPAY-21 | Low | Logging | Payment-link tokens logged in access logs and OTel spans | Likely |
| FPAY-22 | Low | Errors/Events | Raw gateway error returned to renters; completed payment on a cancelled invoice becomes a poison event | Confirmed |
| FPAY-23 | Info | Webhook | Stripe gateways accept every webhook in mock mode / always (currently unreachable) | Confirmed (latent) |

Counts: **Critical 1 · High 3 · Medium 14 · Low 4 · Info 1** (23).

## 3. Findings

### FPAY-01 | Critical | Payments/Webhook | Webhook signature is forgeable when a gateway credential is enabled without a webhook secret (HMAC with empty key)
**Evidence:** `fin/application/services/payment_provider_credential_service.go:139-156` (new credential: `SetSecrets(in.APIKey, in.SecretKey, in.WebhookSecret)` then `Enable`; the only enable check is `requireProviderFields`), `fin/domain/payment_provider_fields.go:61-76,126-142` (required fields are declared for PI-SPI only; `webhook_secret` is never required). Verifiers have no empty-secret check:
```go
// mock_momo_gateway.go:151-165 (same in mock_orange_gateway.go:143-154, mock_wave_gateway.go:132-149)
expected := g.Sign(payload) // hmac.New(sha256.New, []byte(g.webhookSecret))
// orange_money_gateway.go:368 (real adapter)
hash := hmac.New(sha256.New, []byte(g.webhookSecret))
```
Only PI-SPI refuses an empty secret (`pispi_factory.go:72-75`).
**Impact:** an agency enables `orange_money`, `wave` (mock) or `mock_momo` without a webhook secret, which the API accepts. Any unauthenticated caller who knows a payment reference (`PAY_<unix>_<8 hex>`, shown on receipts, link pages and renter screens) computes HMAC-SHA256 with the empty key and POSTs `/api/v1/payments/webhooks/<provider>` with a success status. `persistSettledPayment` then emits `payment.completed`, so the invoice is settled, the ledger is posted (owner credit and agency commission) and a receipt is issued, with no money received. Because the path provider is not bound to the payment (FPAY-05), one weak credential exposes every pending payment of that tenant, including staged cheques.
**Confidence:** Confirmed (code path). Exploitation requires a credential saved without a webhook secret, which the API allows.
**Suggested direction:** refuse to enable a provider whose webhook secret (or other verification material) is empty, and make every `ValidateWebhook` fail closed on an empty secret.

### FPAY-02 | High | Payments/Config | Mock and sandbox credentials settle real invoices
**Evidence:** `payment_provider_credential_service.go:56-67` (`SupportedGateways` always includes `PaymentProviderMock`); `fin/infrastructure/gateways/resolver.go:121-128` + `mock_momo_factory.go:12-20` (the `mock_momo` factory always builds the mock, with no `MOMO_MOCK_PROVIDERS` gate, unlike wave/orange/pispi); `mock_momo_gateway.go:86-140` (`GetPaymentStatus` returns `completed` for any MSISDN not ending 0000/9999); the sweeper settles on that status (`payment_service.go:556-571`). Separately, `payment_service.go:498-516` and `payment_service_webhook.go:211-224` fall back to **sandbox** credentials for real payments when no live credential is enabled. `EnabledProviders` (`payment_provider_credential_service.go:186-205`) shows renters a provider whatever its environment, and the environment defaults to `sandbox` (`:97-99`).
**Impact:** an agency_owner/admin (`payment_gateways:manage`) enables `mock_momo`, or only a sandbox credential. Renters then see that gateway in `GET /renters/me/payment-gateways` and on public links. Every payment through it is completed by the 15-minute sweeper (mock) or by the provider's sandbox (test wallet). Invoices are marked paid, owner credit and commission are posted, and receipts are issued for money that never arrived. Owners' statements are falsified.
**Confidence:** Confirmed.
**Suggested direction:** gate the mock provider (catalog, save and factory) on a non-production flag. Never let sandbox credentials serve renter-facing payments in production, or label and segregate them.

### FPAY-03 | High | Payments/Reconciliation | Reconciliation sweeper expires staged cheque/bank payments after 24 h, so clearance becomes impossible
**Evidence:** `internal/infrastructure/database/migrations/20261103201816_baseline_schema.sql:915-925`
```sql
SELECT id, tenant_id, COALESCE(provider,'') FROM financial.payments
WHERE status IN ('pending','processing') AND created_at < p_before ORDER BY created_at ASC LIMIT p_limit;
```
`payment_service.go:543-597`: provider `manual` has no gateway, so the payment falls through to the age check and `UpdateStatus(Expired)` once it is older than MaxAge 24 h (`financial_startup.go:851-855`, River job every 15 min). `invoice_payment_service.go:164-185`: staged cheque/bank payments stay `pending` with provider `manual`. `:241-244`: clear refuses anything not pending. `:298-312`: reverse refuses `expired`.
**Impact:** every cheque or bank transfer recorded through `POST /payments/invoice-settlement` is silently expired a day later, while cheques take days to clear. `PATCH …/invoice-settlement/:id {action:"clear"}` then fails with `payment_not_pending_clearance`, and reverse fails as well. The invoice stays unpaid and the received money cannot be recorded through the normal flow. Core collection flow broken for every tenant.
**Confidence:** Confirmed.
**Suggested direction:** limit the sweeper to gateway-backed providers (exclude `manual` and staged clearance), and expire on provider semantics.

### FPAY-04 | High | Money/Concurrency | Concurrent payments to the same invoice lose updates
**Evidence:** `fin/infrastructure/sqlc/queries/invoice.sql:427-453` (`ListOpenInvoicesByClient[AndLease]`: plain SELECT, no `FOR UPDATE`); `:832-875` (`UpdateInvoice … WHERE id = $id AND tenant_id = $tenant`, no version or paid-amount predicate); `fin/application/services/payment_correlation_service.go` `CorrelatePayment` (read open invoices → in-memory `AllocatePayment` → `CreateBatch` → `invoices.Save`). The receipt-ref unique index (`uq_payment_allocations_receipt_invoice`) only deduplicates the *same* receipt.
**Impact:** example race: a renter's mobile-money `payment.completed` handler and a staff cash or cheque clearance (or two link payments) for the same invoice run at once. Both see the same outstanding amount and both allocate it in full; the last `UpdateInvoice` wins. Allocations total twice the invoice, `paid_amount` shows it once, no overpayment credit is created, and AR legs post twice. Money is received but the renter balance does not reflect it.
**Confidence:** Likely (needs concurrency; code path confirmed).
**Suggested direction:** lock the target invoices (`SELECT … FOR UPDATE`) inside the correlation transaction, or add an optimistic version predicate with retry.

### FPAY-05 | Medium | Payments/Webhook | Webhook provider is not bound to the payment's provider or method
**Evidence:** `fin/application/services/payment_service_webhook.go:91-107`: tenant and payment are resolved from the reference, the gateway is chosen from the URL `:provider`, and `payment.Provider` / `PaymentMethod` are never compared. `:174-176` then settles.
**Impact:** a validly signed event on any provider the tenant has configured can complete any pending payment of that tenant. That includes a staged `manual` cheque (bypassing human clearance) and a payment started on another rail. Widens FPAY-01 and FPAY-06.
**Confidence:** Confirmed.
**Suggested direction:** reject the event unless `payment.Provider == provider` and the payment is gateway-backed.

### FPAY-06 | Medium | Payments/Webhook | Real Orange Money signature does not cover the reference that selects the payment
**Evidence:** `fin/infrastructure/gateways/orange_money_gateway.go:92-101,279-290,356-371`: the signed string is `transaction_id|status|amount|currency|customer_phone|processed_at|timestamp+secret`, computed over re-marshalled struct fields rather than the raw body. It does **not** include `order_id`, and `Timestamp` is never compared to the current time. The parser (`webhook.go:152-170`) selects the payment by `order_id`/`reference` and reads `txnid`.
**Impact:** one captured signed notification (the raw body is stored in `provider_details.webhook_event`, readable by staff via `GET /payments/:id`) can be replayed with a different `order_id` to complete another pending payment of the same tenant. The verifier and parser also expect different body shapes, so the real adapter will probably reject genuine Orange traffic once mock mode is off (broken flow).
**Confidence:** Likely (Orange's real envelope can't be checked statically).
**Suggested direction:** implement Orange's documented scheme over the raw body including our reference, and enforce a timestamp window.

### FPAY-07 | Medium | Payments/Webhook | No replay protection or event-id idempotency; webhook can move completed → refunded without reversal
**Evidence:** `mock_wave_gateway.go:132-141` (`t=` is parsed but never checked); the mock momo, Orange and PI-SPI schemes sign only the body (no timestamp). `payment_service_webhook.go:143-182` stores no provider event id. `fin/domain/payment.go:443-446` allows `completed → refunded|disputed`; `webhook.go:116-117` maps `refunded`; non-completed statuses go through a plain `paymentRepo.Update` (`payment_service_webhook.go:178-181`). Out-of-order "failed after succeeded" returns `invalid_status_transition`, which becomes a 400, so the provider retries indefinitely.
**Impact:** replays are stopped only by the status machine. A signed `refunded` event marks a settled payment refunded with no ledger, allocation, receipt or invoice reversal, so the books and the invoice status diverge.
**Confidence:** Confirmed.
**Suggested direction:** store processed provider event ids under a unique constraint, enforce a timestamp tolerance, acknowledge stale or out-of-order events with 2xx and no state change, and route refunds through a reversal workflow.

### FPAY-08 | Medium | Money/Webhook | Provider-reported amount and currency are never checked
**Evidence:** `fin/application/services/webhook.go:35-51` (`WebhookParseResult` has no amount or currency); `payment_service_webhook.go:115-176`. The PI-SPI read-back applies status only.
**Impact:** a partial or different-currency payment reported as successful settles the full payment amount against invoices.
**Confidence:** Confirmed.
**Suggested direction:** parse amount and currency per provider, and settle only on an exact match with `payment.Amount`; anything else goes to manual review.

### FPAY-09 | Medium | Concurrency/Events | Webhook and sweeper can both settle the same payment
**Evidence:** `fin/infrastructure/sqlc/queries/payment.sql:305-347` (`UpdatePayment … WHERE id`, rows affected ignored); `payment_service.go:518-540` (`persistSettledPayment` loads, modifies and writes, with a new event id each call; no `FOR UPDATE`); `fin/infrastructure/events/payment_completed_ledger_handler.go:46-73` (inbox dedup by event id only).
**Impact:** concurrent delivery (provider retry, or webhook racing the sweeper) can produce two `payment.completed` events for one payment. Receipts (`uq_receipts_tenant_payment`) and allocations (receipt-ref index) are protected. The ledger post relies on `ExistsBySource` check-then-insert (`payment_service.go:826-833`), so the rent collection may post twice.
**Confidence:** Likely.
**Suggested direction:** make the flip conditional (`WHERE id=$1 AND status IN ('pending','processing')`) and enqueue the event only when a row changed.

### FPAY-10 | Medium | Error handling/Webhook | Unauthenticated webhook is a reference oracle and returns raw error text
**Evidence:** `fin/presentation/handlers/payment_handler.go:643-701` + `internal/shared/presentation/errors.go:53-64` (`response.Details = err.Error()` on every error response); `payment_service_webhook.go:91-107` (SECURITY DEFINER lookup, then credential load and AES decrypt, before the signature check); `financial_routes.go:236-238` (no rate limit). Responses differ: 404 "no payment for reference X", 400 `provider_not_configured`, 401 invalid signature, 500 with raw error (e.g. `no adapter registered…`).
**Impact:** anyone can test whether a reference exists and which providers an agency has enabled, and can drive unlimited DB lookups and decryptions. 500s echo internal error strings.
**Confidence:** Confirmed.
**Suggested direction:** return a uniform response without details before verification, rate-limit the route, and log details server-side only.

### FPAY-11 | Medium | Reconciliation | Sweeper head-of-line blocking across all tenants
**Evidence:** baseline `:915-925` (`ORDER BY created_at ASC LIMIT 100`, across tenants); `fin/domain/payment.go:438-442` (`processing → expired` not allowed); `payment_service.go:586-595` (the expiry error is returned and the payment stays `processing`); PI-SPI initiation and read-back return `processing` (`pispi_gateway.go:117,135`; `pispi_factory.go:50-61`).
**Impact:** once 100 or more old payments sit in `processing` (PI-SPI requests never answered), every sweep re-reads the same rows. No other tenant's stuck payment is ever reconciled or expired.
**Confidence:** Likely.
**Suggested direction:** allow `processing → expired`, page past failures, and share capacity fairly per tenant.

### FPAY-12 | Medium | SSRF | Tenant admin controls gateway URLs; the server calls them and reflects response text
**Evidence:** `fin/domain/payment_provider_fields.go:96-99` (URL validation accepts any `http(s)` host, including internal names, `localhost` and link-local); `saveProviderCredentialRequest.BaseURL` is free text (`payment_provider_credential_handler.go:37-51`). `PATCH /settings/payment-gateways/pispi {action:"test_connection"}` → `gateway_connection_check.go:61-92` → `pispi_gateway.go:168-187` (POST to `token_url`, GET to `base_url/…/webhooks`). `pispi_client.go:204-213` copies up to 300 bytes of a non-2xx body into `Detail`, and `pispiCheck` returns `err.Error()` (`pispi_gateway.go:205-207`) to the caller.
**Impact:** an agency_owner/admin can make the API server send requests to internal services (Vault, NATS monitoring, Redis HTTP shims, metadata endpoints, other containers on `maagi-network`). They learn port and host reachability and short response bodies, crossing the platform boundary from a tenant role.
**Confidence:** Confirmed.
**Suggested direction:** allow-list provider hosts per provider and environment, and resolve and block private or link-local addresses. Return only the stable codes, never the raw text.

### FPAY-13 | Medium | Public payment links | Links are multi-use, push payment requests to any phone, allow uncapped overpay, and have no idempotency key
**Evidence:** `fin/presentation/handlers/payment_link_handler.go:265-303` (`StartPublicLinkPayment`: each call creates a new payment with caller-supplied `phone`/`payer_alias`/`amount`; the link is marked `used` only when a GET observes completion, `:208-210,:321-323`); `payment_renter_handler.go:384-396,575-595` (overpay allowed by default, no upper bound; `renterPaymentPolicy` defaults ON, `:289-297`); rate limit 60/min per IP per process (`financial_routes.go:227`, `ip_rate_limit.go`).
**Impact:** anyone holding a link (forwarded SMS or WhatsApp message) can repeatedly trigger mobile-money or PI-SPI pay prompts to *arbitrary* phone numbers or aliases under the agency's name. Each prompt targets a stranger and invites social-engineered approvals that pay someone else's rent. Duplicate submissions create parallel payments that may all be approved, giving the renter a double charge that turns into credit. Unbounded overpayments also create refundable credit, an AML concern. The token itself is strong (256-bit, SHA-256 stored, expiry 24 h–14 days, notice links ≤31 days), tenant-bound, and the public view exposes only first name, property label, open-invoice balance and masked saved contact, so enumeration and cross-tenant payment are not feasible.
**Confidence:** Confirmed.
**Suggested direction:** allow one in-flight payment per link (reuse it while pending), restrict pushes to the renter's saved/verified contact (or require OTP to change it), cap overpayment, and require a client idempotency key.

### FPAY-14 | Medium | Config/Payments | Mock mode has no production guard; mock confirm endpoints are unauthenticated with 32-bit tokens; reflected XSS on mock page
**Evidence:** `cmd/api/bootstrap/modules/financial_startup.go:293-319` (mock adapters and checkout pages are enabled solely by `MOMO_MOCK_PROVIDERS`, with no check of `APP_ENV`/`SERVER_ENV`); production and staging compose load the host `.env` wholesale (`docker-compose.production-app.yml:80-81`, `docker-compose.vps.yml:106-107`); `.env.local.example:165` sets `wave,orange_money,pispi`. `momo_mock_checkout.go:94-143`: `GET /c/:token/confirm`, `/webpayment/:token/confirm`, `/pispi-app/:token/approve` take no auth and fire a *signed* settlement webhook into the real webhook path. Tokens are `cos-approve-<8 hex>` / `OM-…-<8 hex>` / the payment reference (32 random bits). `:309` embeds the path token in `<script>var target=%q;</script>`, and Go `%q` does not escape `</script>`.
**Impact:** if a production `.env` ever contains `MOMO_MOCK_PROVIDERS` (copied from the example), every mocked provider settles real invoices with no money (renter clicks "Pay"). Anyone who obtains a checkout URL or reference can confirm it. The mock page is also a reflected-XSS sink on the API origin.
**Confidence:** Needs verification (production `.env` contents are not in the repo; the code path is confirmed).
**Suggested direction:** refuse mock providers and mock routes when the environment is production (fail start-up), and escape the token for JS context.

### FPAY-15 | Medium | AuthZ | Enterprise agency owner/admin can write the global bank catalog
**Evidence:** `financial_routes.go:806-810` (`/admin/banks` gated by `RequirePermission("system","admin")`); `configs/roles/real-estate-enterprise.yaml:39,87` grant `"*:*"` to tenant roles; Casbin/legacy matching is equality-or-`*` (`internal/shared/authz/model.conf` matcher). `bank_catalog_handler.go:123-150` performs no platform-admin check, and `financial.bank_catalog` is global with no RLS (baseline `:3519-3533`). `DataAccessMiddleware` does not block `/admin/banks` for agency roles.
**Impact:** a tenant admin on the enterprise plan can insert entries into a catalog shown to every tenant's cheque-capture UI. This is cross-tenant data integrity, and stored-content injection if the UI renders names unsafely. The same gate protects `POST /invoices/process-overdue` (billing slice).
**Confidence:** Likely (depends on the enterprise template being seeded with `*:*`).
**Suggested direction:** gate platform-level writes with `SystemAdminOnly`, not a permission that tenant wildcards satisfy.

### FPAY-16 | Medium | Money | Staff refund only flips status; ignores amount; nil-pointer panic
**Evidence:** `fin/application/services/payment_service.go:440-461` ("For now, mark as refunded without gateway processing"; amount unused; `UpdateStatus` error ignored); `payment_handler.go:469` `refundAmount := sharedDomain.Money{Amount: *req.Amount, Currency: "XOF"}` where `Amount *int64` is optional (`dto/payment_dto.go:105-110`).
**Impact:** `PATCH /payments/:id {action:"refund"}` (financial:update) marks a completed payment refunded while the invoice stays paid, ledger legs and allocations stay posted, and no money moves. The books are inconsistent and the refund is untraceable. Omitting `amount` panics (500 via recovery). The currency is hard-coded XOF.
**Confidence:** Confirmed.
**Suggested direction:** disable the action until a reversal workflow exists (gateway refund + ledger reversal + allocation reversal + invoice re-open).

### FPAY-17 | Medium | Payouts | Editing a payout destination keeps it "verified"; the same permission edits and verifies
**Evidence:** `fin/application/services/payment_destination_service.go:171-227` (`Update` rebuilds `Details` (account/phone) without clearing verification); `:234-259` (`Verify` is idempotent, any method string); routes `PATCH /payment-destinations/:id` and `POST /:id/verify` both use `financial:update` (`SetupPaymentDestinationRoutes`). `Create` does not check that `payee_id` exists.
**Impact:** a single staff member can swap an owner's verified payout account to their own and the destination stays "verified", so payouts are redirected with no second approver.
**Confidence:** Confirmed (whether payouts require `verified` is in the ledger slice).
**Suggested direction:** reset verification on any change to account details and require a different user (or `disbursements:approve`) to verify.

### FPAY-18 | Medium | Money | Payment Center vendor payments / renter refunds lack approval, idempotency and balance checks
**Evidence:** `fin/application/services/payment_center_service.go:260-347` and `:349-430` (record a transaction and project ledger entries immediately; `renter_id`/`vendor_id` not validated; no check against renter credit or deposit; no idempotency key; ledger projection failure "non-fatal"); routes `POST /payments/vendor`, `/payments/renter-refund` require only `disbursements:prepare` (`financial_routes.go:199,202`).
**Impact:** a preparer (agency_manager, finance_manager, accountant) records outgoing money with no approval step. A double submit records it twice, and refunds can exceed what the renter is owed.
**Confidence:** Confirmed.
**Suggested direction:** route through the disbursement approval workflow, add an idempotency key, and validate against the renter's credit or deposit balance.

### FPAY-19 | Low | Money | Float commission math and `/100` formatting
**Evidence:** `payment_service.go:890` `int64(float64(payment.Amount.Amount) * ownerAccount.CommissionRate / 100)` (float, truncation); `fin/domain/payment.go:489-499` `formatMoney` divides minor units by 100 regardless of currency exponent (XOF = 0).
**Impact:** commission rounding drift; `GetFormattedAmount` shows XOF amounts 100× too small.
**Confidence:** Confirmed.
**Suggested direction:** integer (basis-point) math with explicit rounding; exponent-aware formatting.

### FPAY-20 | Low | Payments | Initiation writes gateway status without transition guard or settle-then-post
**Evidence:** `payment_service.go:356-362` (`payment.Status = gatewayResponse.Status` followed by a plain `paymentRepo.Update`); `:327` `log.Println("Gateway response:", gatewayResponse)`.
**Impact:** a gateway that returns `completed` synchronously would leave a completed payment with no `payment.completed` event (no ledger, invoice application or receipt). Current adapters return pending/processing, so this is latent. Raw gateway response goes to stdout.
**Confidence:** Confirmed (latent).
**Suggested direction:** apply status through `UpdateStatus` and `persistSettledPayment`; use the structured logger.

### FPAY-21 | Low | Logging | Payment-link tokens appear in access logs and traces
**Evidence:** `cmd/api/bootstrap/router.go:21` (`gin.Default()` → request logger with full path) and `:40` (`otelgin` span target); public link token is a path segment (`/api/v1/public/payment-links/:token`).
**Impact:** anyone with log or trace access can reuse live links (pay prompts, receipts).
**Confidence:** Likely.
**Suggested direction:** redact `/public/payment-links/*` paths in logging and tracing.

### FPAY-22 | Low | Errors/Events | Raw gateway errors reach renters; completed payment on a cancelled invoice is a poison event
**Evidence:** `payment_service.go:331-333` (`payment.FailureReason = err.Error()`) returned by `dto.ToPaymentResponse` to `GET /renters/me/payments/:id`; `fin/domain/invoice.go:453-456` (`ApplySettlement` errors on a cancelled invoice) → `ApplyCompletedPaymentToInvoice` returns error → handler retried.
**Impact:** internal provider error text is disclosed. Money received for an invoice cancelled in the meantime is never allocated or credited and the event keeps failing.
**Confidence:** Confirmed.
**Suggested direction:** map gateway errors to codes; route payments for non-payable invoices to renter credit.

### FPAY-23 | Info | Payments/Webhook | Stripe verification accepts everything (currently unreachable)
**Evidence:** `fin/infrastructure/gateways/stripe/stripe_gateway.go:206-210` (empty `STRIPE_API_KEY` → `return nil`); `fin/infrastructure/gateways/stripe_gateway.go:213-222` (always `nil`, logs the signature). `DefaultWebhookParsers` (`webhook.go:175-182`) has no `stripe` parser, so `/webhooks/stripe` returns "unsupported provider" today.
**Impact:** latent auth bypass if a stripe parser is ever registered.
**Confidence:** Confirmed (latent).
**Suggested direction:** delete the legacy gateway; fail closed without a signing secret.

## 4. AuthZ matrix

Persona enforcement: every authenticated group below runs `RequireAuth` → `TenantContextMiddleware` → `DataAccessMiddleware`, whose persona policy (`internal/shared/authz/persona/routes.yaml`) is default-deny for external personas. A renter may reach only `/renters/me*`; an owner only `/owners/me*`; a **vendor has no grants and gets no token at all**. Permission scope suffixes such as `financial:read:own` are **ignored** by the matcher (`enforcer.go:92-99`), so the persona allowlist, not the permission, is what keeps the owner out of the staff routes.

| Route group | Route-level gate | Handler/service check | Renter | Owner | Vendor | Other tenant |
|---|---|---|---|---|---|---|
| `GET/PUT/PATCH /settings/payment-gateways*` (`:93-100`) | `payment_gateways:read` / `:manage` | tenant from ctx; RLS (FORCE); secrets masked (last 4) | ✅ blocked (persona) | ✅ blocked | ✅ | ✅ RLS |
| `/renters/me/payments`, `/payment-summary`, `/payments/:id[/receipt[/download]]`, `/payment-gateways` (`:160-170`) | none (persona allowlist) | `ResolveRenterProfileID(user, tenant)`; `ownsInvoice` / metadata `renter_id`; lease via `FindOpenByClientAndLease(renterID)` or `LeaseRenterContact.RenterID==renterID`; amount server-derived (partial/overpay policy) | ✅ own only (overpay uncapped, FPAY-13) | ✅ blocked (persona) | ✅ | ✅ tenant from token + RLS |
| `/payments` CRUD, `/stats`, `/methods`, `/method-analytics` (`:173-194`) | `financial:create/read/update`, `reports:view` | `GetPayment`: tenant equality; refund FPAY-16 | ✅ | ✅ | ✅ | ✅ |
| `POST/PATCH /payments/invoice-settlement[/:paymentId]` (`:212-216`) | `financial:create` / `:update` | tenant check in clear/reverse; `client_id` / `invoice_id` from body not cross-checked (staff) | ✅ | ✅ | ✅ | ✅ RLS |
| `POST /payments/vendor`, `/renter-refund`; `GET /center-kpi` (`:199-205`) | `disbursements:prepare`; `financial:read` | none beyond amount>0 (FPAY-18) | ✅ | ✅ | ✅ | ✅ |
| `POST/GET/PATCH /payment-links` (`:221-223`) | `financial:create/read/update` | lease contact via RLS; revoke tenant-scoped | ✅ | ✅ | ✅ | ✅ |
| `/public/payment-links/:token/*` (`:226-233`) | **public**, 60/min/IP | token (256-bit) → SECDEF `lookup_payment_link_by_hash` → tenant; payment/receipt only the link's own latest payment | ⚠️ anyone with link (FPAY-13) | ⚠️ | ⚠️ | ✅ token-bound |
| `POST /payments/webhooks/:provider` (`:236-238`) | **public** | SECDEF reference→tenant, then per-tenant signature | ❌ forgeable if secret empty (FPAY-01) | ❌ | ❌ | ⚠️ oracle (FPAY-10) |
| `/payment-destinations*` | `financial:create/read/update/delete` | RLS + tenant param; edit/verify same perm (FPAY-17) | ✅ | ✅ | ✅ | ✅ |
| `/payment-batches/:id*` | `financial:read/create` | explicit `tenant_id` predicates (tables RLS not FORCE) | ✅ | ✅ | ✅ | ✅ |
| `GET /collections`, `/arrears`, `/arrears/promises*` (`:738-771`) | `collections:view` / `:manage` | RunInTenantTx | ✅ | ✅ | ✅ | ✅ |
| `GET /banks`, `/banks/search` | auth only (global reference) | — | ✅ blocked (persona) | ✅ | ✅ | n/a (global) |
| `POST /admin/banks` (`:806-810`) | `system:admin` | none | ✅ | ✅ | ✅ | ❌ enterprise `*:*` tenant admins write global data (FPAY-15) |
| Mock checkout `/c/:token*`, `/webpayment/:token*`, `/pispi-app/:token*` | **public**, only when `MOMO_MOCK_PROVIDERS` set | token only | ⚠️ (FPAY-14) | ⚠️ | ⚠️ | ⚠️ |

Same-agency staff without `financial:*` (property_agent, leasing_agent, maintenance_coordinator, agency_staff) are denied by the route gates. collections_agent and property_manager hold `financial:read` and can read every payment, including payer phone, email and provider raw data.

## 5. Cross-module leads
- Ledger: `ExistsBySource('payment', id)` is check-then-insert; verify a DB uniqueness guard on rent-collection postings (FPAY-09) and whether payouts require a *verified* destination (FPAY-17).
- Billing: `POST /invoices/process-overdue` is gated by `system:admin`, so enterprise `*:*` tenant roles pass (same as FPAY-15).
- Tenant/authz: `docker-compose.production-app.yml:79` defaults `AUTHZ_CASBIN_ENFORCE_ENABLED=false` (00-map says default on, which is the code default); `data_access.go:318-324` `isFinancialManager` checks `financial_manager`, the slug is `finance_manager`, so the restriction is dead code.
- Shared: `presentation.SendErrorResponse` puts `err.Error()` in `details` for **every** error platform-wide.
- Owner: the payment link `renter_id` is persisted as `invoices.client_id`; owner statements consume ledger rows produced by FPAY-02 / FPAY-16 states.
- Infra: `router.go:25` trusts all RFC1918 + CGNAT (100.64/10, Tailscale) proxies for `ClientIP`, so per-IP limits are spoofable from inside those ranges.
- Rental: `payment.completed` from a renter link settles via FIFO per lease; rental `PaymentCycleWorkflow` (Temporal) may also settle rent, so check for double-settlement across the two paths.

## 6. Doc vs code mismatches
1. `payment_provider_credential_handler.go:16-20,101-109` says it is mounted at `/api/v1/tenants/current/payment-gateways` and that the enabled list is behind `payments:read`. Actual: `/settings/payment-gateways` and the persona-gated `/renters/me/payment-gateways`.
2. `payment_renter_handler.go:20-32,145-149` says `POST /api/v1/payments/me` and "the request carries no amount field". Actual: `/renters/me/payments`; `InitiateMyPaymentRequest.Amount` exists and is honoured for lease-account, advance and link payments.
3. `momo_mock_checkout.go:39-40` and the comment at `financial_startup.go:309-313` say the mock routes "never exist in prod". Nothing in code enforces that (FPAY-14).
4. `payment_completed_ledger_handler.go:12-17` claims a ledger "(tenant, source_type, source_id) uniqueness guard"; the poster only runs `ExistsBySource`.
5. `payment_service_webhook.go:20-24` claims "only a terminal status flips the payment"; the code applies any parsed status, including `processing`/`pending`/`refunded`.
6. `financial_routes.go:153-158` says renters "hold no financial:*/payments:* grants"; `configs/roles/real-estate-professional.yaml:455-457` grants `payments:read:own`, `payments:make`, `payments:schedule`.
7. `resolver.go:118-120` says Phase 0 wires only Orange; four factories are registered (Orange, Wave, mock_momo, PI-SPI).
8. CLAUDE.md names Stripe/CinetPay-style providers under "PaymentService"; no CinetPay or MTN adapter exists, and MTN is offered in `SupportedGateways` but has no factory or parser.
9. DTO comments say "Amount in cents" (`dto/payment_dto.go:14,106`), but amounts are minor units and XOF has exponent 0.

## 7. Not verified statically
- Whether any deployed `.env` sets `MOMO_MOCK_PROVIDERS`, `STRIPE_API_KEY` or `ENCRYPTION_MASTER_KEY`/Vault (FPAY-14, credential encryption key source). Needs a deployment config review.
- Whether any tenant currently has a credential enabled with an empty webhook secret, or `mock_momo`/sandbox enabled (FPAY-01/02). Needs DB query on `financial.payment_provider_credentials` (`encrypted_webhook_secret` decrypts to empty, `provider='mock_momo'`, `environment='sandbox' AND enabled`).
- Real Orange, Wave and PI-SPI webhook envelopes and signature schemes against provider docs (FPAY-06).
- Concurrency outcomes (FPAY-04, FPAY-09) need an integration test with parallel settlements.
- The enterprise template's `*:*` grant in the DB catalog `config.role_template_*` (FPAY-15).
- Whether nginx/Traefik strips `X-Forwarded-For` before the API (rate-limit spoofing lead).
