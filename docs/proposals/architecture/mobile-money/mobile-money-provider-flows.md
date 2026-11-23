# Mobile-Money Provider Flows — Wave, Orange Money, MTN MoMo

> **Status (reviewed 2026-11-15): partially implemented.** Mock Wave and Orange adapters, their webhook parsers and the mock hosted checkout pages shipped (#970, #978, #985, #987). No real adapter exists: `wave_factory.go` refuses to build a real Wave gateway, the existing `OrangeMoneyGateway` predates the WebPay/OAuth flow in §5 and will need a rewrite, and MTN has no factory or parser. The open items in §8 are still open. See the [index](README.md).

> The design that lets us build **provider-faithful mocks now** and **swap in real API
> keys/credentials with zero rework** once operator sandbox access is granted. It maps
> each provider's real API flow onto the abstraction already shipped in Phases 0–1
> (`GatewayResolver`, per-tenant credential store, per-provider webhook parser,
> reference echo, settle-then-post, reconciliation sweeper), and specifies the mocks
> that must emulate Wave and Orange (our primary rails) precisely.
>
> Companions: [`mobile-money-integration-wave-orange.md`](./mobile-money-integration-wave-orange.md)
> (what/why), [`mobile-money-phase0-design.md`](./mobile-money-phase0-design.md) (the
> async plumbing), [`mobile-money-pivot-execution-plan.md`](./mobile-money-pivot-execution-plan.md)
> (phasing).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-24 | Initial provider-flows design: Wave / Orange / MTN real flows, the two archetypes (redirect+webhook vs push+poll), mapping onto the shipped abstraction, credential field mapping, provider-faithful mock strategy, and the "swap to real keys" checklist. |
| 0.2 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |

---

## 1. Why this doc

Phases 0–1 built a **provider-agnostic** async chain and validated it with a generic
`mock_momo` gateway. But `mock_momo` models a **push + poll** shape (MTN-like). Our
**primary** rails — **Wave** and **Orange Money** — use a different shape (**redirect +
webhook**). To (a) build a demoable, faithful UX/e2e before signing operator
agreements and (b) guarantee a clean swap to real credentials, we need:

1. Each provider's real flow documented at the field/signature level.
2. Confirmation that the shipped abstraction already covers both archetypes.
3. Provider-faithful mocks (`mock_wave`, `mock_orange`) that emit the **same** payload
   shapes and signature schemes as the real APIs — so going live changes **credentials
   only**, not code shape.

## 2. The shipped abstraction (invariants the mocks and real adapters both honor)

Every provider adapter implements `services.PaymentGateway`:

```
ProcessPayment(ctx, PaymentRequest)  → (*PaymentResult, error)   // initiate
GetPaymentStatus(ctx, externalID)    → (*PaymentStatus, error)   // poll (sweeper)
RefundPayment(ctx, paymentID, amount)→ (*RefundResult, error)
ValidateWebhook(payload, signature)  → error                     // verify callback
```

And the chain around it (unchanged per provider):

- **`GatewayResolver.For(tenant, provider, env)`** builds the adapter from the tenant's
  encrypted credentials (`financial.payment_provider_credentials`).
- **Reference echo:** initiation passes our unique `PaymentReference` (payment_number)
  to the provider; the provider returns it in the callback; the webhook resolves the
  tenant from it (SECURITY DEFINER `lookup_payment_tenant_by_reference`).
- **Per-provider `WebhookParser`** normalizes the callback to `{reference,
  providerTxnID, status}`.
- **Settle-then-post:** a verified terminal callback flips status and enqueues
  `PaymentCompletedEvent` in one tx → durable, idempotent ledger posting.
- **Reconciliation sweeper:** polls `GetPaymentStatus` for stuck-pending payments —
  the backstop for lost/never-sent callbacks (and the whole completion path for
  push+poll providers that don't callback in sandbox).

**The swap guarantee:** a real adapter and its mock implement the *same interface*, emit
the *same webhook shape*, and read the *same credential fields*. Going live =
point `base_url` at the real host + store real keys + disable the mock flag. No change
to the resolver, parser wiring, settlement, or sweeper.

## 3. Two archetypes

| Archetype | Providers | Initiate returns | Customer action | Completion signal | Sandbox completion without operator |
|---|---|---|---|---|---|
| **Redirect + webhook** | **Wave, Orange** | a URL to open (`wave_launch_url` / `payment_url`) | opens Wave app / Orange page and authorizes | server-to-server **webhook/notif** (signed) | mock emits the signed webhook |
| **Push + poll** | **MTN MoMo** | nothing to redirect (USSD/app push to payer) | approves the prompt on their phone | **poll status** (callback optional, not in sandbox) | mock resolves via `GetPaymentStatus` (sweeper) |

Both are already covered: `PaymentResult.RedirectURL` carries the launch URL for the
redirect archetype (empty for push); the webhook path handles callbacks; the sweeper
handles poll-only. The current `mock_momo` = push+poll; we add `mock_wave` and
`mock_orange` for redirect+webhook.

## 4. Wave (Checkout API) — primary

Auth: `Authorization: Bearer <api_key>` (e.g. `wave_sn_prod_…`). Base: `https://api.wave.com`.

```mermaid
sequenceDiagram
    participant MAAGI
    participant Wave
    participant Payer
    MAAGI->>Wave: POST /v1/checkout/sessions (amount, currency, client_reference=PaymentReference, success_url, error_url)
    Wave-->>MAAGI: 201 (id=cos-..., wave_launch_url, transaction_id, checkout_status=open)
    MAAGI-->>Payer: redirect to wave_launch_url
    Payer->>Wave: authorizes in the Wave app
    Wave->>MAAGI: POST webhook (Wave-Signature header t=..,v1=HMAC) checkout.session.completed
    MAAGI->>Wave: GET /v1/checkout/sessions/:id (reconciliation fallback)
```

- **Initiate** → `POST /v1/checkout/sessions` with `amount`, `currency`, **`client_reference` = our PaymentReference** (≤255 chars), `success_url`, `error_url`, optional `restrict_payer_mobile`. Response: `id` (`cos-…`), **`wave_launch_url`** (→ `PaymentResult.RedirectURL`), `transaction_id` (→ `ExternalReference`), `checkout_status`.
- **Webhook** → Wave POSTs the event with header **`Wave-Signature: t=<ts>,v1=<HMAC-SHA256(raw_body, webhook_secret)>`**. **Validate against the RAW body** (do not re-serialize — key order/spacing matters). Payload carries the session (`id`, `payment_status` succeeded/processing/cancelled, `client_reference`).
- **Status poll** → `GET /v1/checkout/sessions/:id` (or `?transaction_id=` or `/search?client_reference=`) → `payment_status`.
- **Refund** → `POST /v1/checkout/sessions/:id/refund`.
- **Parser mapping:** `reference ← client_reference`, `providerTxnID ← transaction_id`, `status ← payment_status` (succeeded→completed, cancelled→failed).
- **Credential fields:** `encrypted_api_key` = API key; `encrypted_webhook_secret` = webhook signing secret; `base_url` = host. (`merchant_id` unused or the business id.)

## 5. Orange Money (Web Payment API) — primary

Auth: OAuth2 client-credentials → `Authorization: Bearer <token>` (from the consumer key/secret); plus a per-merchant `merchant_key`. Access via the Orange Developer portal.

```mermaid
sequenceDiagram
    participant MAAGI
    participant Orange
    participant Payer
    MAAGI->>Orange: POST /oauth/v3/token (client credentials) returns access_token
    MAAGI->>Orange: POST /webpayment (merchant_key, amount, currency, order_id=PaymentReference, return_url, cancel_url, notif_url)
    Orange-->>MAAGI: 201 (pay_token, payment_url, notif_token)
    MAAGI-->>Payer: redirect to payment_url
    Payer->>Orange: authorizes payment
    Orange->>MAAGI: POST notif_url (status, txnid, order_id) verified via notif_token
    MAAGI->>Orange: GET status by pay_token (reconciliation fallback)
```

- **Initiate** → OAuth token, then `POST /webpayment` with `merchant_key`, `amount`, `currency`, **`order_id` = our PaymentReference**, `return_url`, `cancel_url`, **`notif_url`** (our webhook). Response: `pay_token`, **`payment_url`** (→ `RedirectURL`), `notif_token`.
- **Notification** → Orange POSTs `notif_url` server-to-server with `{status: SUCCESS|FAILED|…, txnid, order_id, amount}`. Correlate/verify using the `notif_token` issued at initiation (store it on the payment's provider details).
- **Status poll** → query by `pay_token`.
- **Parser mapping:** `reference ← order_id`, `providerTxnID ← txnid`, `status ← status` (SUCCESS→completed, FAILED→failed).
- **Credential fields:** `merchant_id` = `merchant_key`; `encrypted_api_key` = OAuth consumer key; `encrypted_secret` = OAuth consumer secret; `encrypted_webhook_secret` = notif verification secret (if a static one is issued); `base_url` = host. **Note:** Orange's `notif_token` is per-transaction (not a static webhook secret) — store it on the payment at initiation and have the Orange parser verify against it. This is the one place the parser needs the payment row, not just the credential (see §8 open item).

## 6. MTN MoMo (Collections API) — secondary, different shape

Auth: API user (UUID) + API key → Basic auth → OAuth token; every call also sends `Ocp-Apim-Subscription-Key` and `X-Target-Environment` (sandbox/live → maps to our `environment` column).

```mermaid
sequenceDiagram
    participant MAAGI
    participant MTN
    participant Payer
    MAAGI->>MTN: POST /collection/token (Basic auth api_user api_key) returns access_token
    MAAGI->>MTN: POST /collection/v1_0/requesttopay (X-Reference-Id=UUID, externalId=PaymentReference, payer MSISDN, amount)
    MTN-->>MAAGI: 202 Accepted
    MTN->>Payer: push prompt to phone (no redirect)
    Payer->>MTN: approves on phone
    MAAGI->>MTN: GET /collection/v1_0/requesttopay/{X-Reference-Id} returns SUCCESSFUL or FAILED
```

- **Initiate** → token, then `POST /collection/v1_0/requesttopay` with header **`X-Reference-Id`** (UUID v4 = our provider txn id) and body `{amount, currency, externalId = PaymentReference, payer{partyIdType: MSISDN, partyId}, payerMessage, payeeNote}`. Returns **202** (no redirect — the payer gets a phone prompt).
- **Status poll** → `GET /collection/v1_0/requesttopay/{X-Reference-Id}` → `{status: PENDING|SUCCESSFUL|FAILED}`. This is the **primary** completion path (callback via `X-Callback-Url` is optional and not available in sandbox).
- **Parser mapping (callback, live only):** `reference ← externalId`, `providerTxnID ← X-Reference-Id`, `status ← status`.
- **Credential fields:** `merchant_id` = API user (UUID); `encrypted_api_key` = subscription key; `encrypted_secret` = API key; `environment` = target environment; `base_url` = host.
- **Why it's different:** no redirect, no reliable webhook in sandbox — completion comes from **polling** (our reconciliation sweeper). `mock_momo` already models exactly this, which is why it validated the sweeper path but is **not** representative of Wave/Orange.

## 7. Provider-faithful mock strategy

Add two mocks alongside `mock_momo`, each emulating its real counterpart's shape so the
FE/e2e and the swap are faithful:

| Mock | Emulates | Initiate returns | Completion it drives | Signature |
|---|---|---|---|---|
| `mock_wave` | Wave Checkout | a `wave_launch_url`-style `RedirectURL` + `cos-…` external id | signed **webhook** `checkout.session.completed` carrying `client_reference` | `Wave-Signature: t=..,v1=HMAC-SHA256(raw)` |
| `mock_orange` | Orange WebPay | a `payment_url`-style `RedirectURL` + `pay_token` | signed **notif** POST carrying `order_id` + `status` | notif-token/HMAC over raw body |
| `mock_momo` (exists) | MTN Collections | none (push) | **poll** `GetPaymentStatus` → sweeper | HMAC (generic) |

Each mock: derives the outcome from the test MSISDN (approve/decline/timeout — as
`mock_momo` does today), echoes our `PaymentReference` in the exact field the real
provider uses (`client_reference` / `order_id` / `externalId`), and signs the callback
with the real provider's header/scheme. The **real** parser (`WebhookParser`) and
`ValidateWebhook` are written **against these shapes**, so when real keys arrive the
same parser/validator handle real traffic unchanged.

Frontend/e2e can then exercise the real UX per rail: redirect-to-URL for Wave/Orange,
and a phone-prompt-then-poll simulation for MTN.

## 8. Credential store fit and open items

The existing `financial.payment_provider_credentials` columns (`merchant_id`,
`base_url`, `encrypted_api_key`, `encrypted_secret`, `encrypted_webhook_secret`,
`environment`) cover Wave and MTN cleanly and Orange *mostly* (§5). Open items to
resolve **before/at Phase 2 kickoff** (some only confirmable on sandbox access):

1. **Orange per-transaction `notif_token`.** It's issued at initiation, not a static
   secret — so Orange's `ValidateWebhook` needs the value stored on the payment
   (provider details), not just the credential. Two clean options: (a) the Orange
   parser/validator reads `notif_token` from the payment row it resolves by
   `order_id`; (b) validate by re-fetching status (`GetPaymentStatus`) on notif rather
   than trusting the body. Decide at Phase 2.
2. **Credential slots.** If a provider needs more than the three encrypted slots,
   add an `encrypted_extra JSONB` (or `config JSONB`) column rather than overloading
   fields — deferred until a provider actually needs it.
3. **Exact field names / signature specifics** (Wave event names and payload keys,
   Orange notif body + verification, MTN status enum casing) — confirm against each
   operator's sandbox docs when access is granted; the parsers isolate these so only
   one small file changes per provider.
4. **Webhook reachability** — Wave/Orange need our webhook endpoint publicly
   reachable and (Orange) the `notif_url` allow-listed; MTN needs `X-Callback-Url`
   registered for live callbacks (else rely on polling).

## 9. Swap-to-real checklist (per provider)

When operator credentials land, going live is:

1. Store the tenant's real keys in `payment_provider_credentials` (`environment=live`).
2. Point `base_url` at the real host.
3. Disable the mock (per-tenant: use the real provider row; globally: the mock is a
   distinct `provider` value, so it simply isn't selected).
4. Confirm the parser field/signature mapping against the sandbox (one file per
   provider) — this is the only code that might need a tweak, and it was written
   against the mock's faithful shape.
5. Run the existing e2e against sandbox (initiate → redirect/push → callback/poll →
   ledger). The settlement, ledger, and reconciliation paths are unchanged.

No change to `GatewayResolver`, the credential store, settle-then-post, or the sweeper.

## 10. Recommendation

Build **`mock_wave` + `mock_orange`** (redirect+webhook, faithful shapes + signatures)
next — they unblock the real UX/e2e for the primary rails and make Phase 2/3 a
credentials-and-parser-confirmation exercise rather than an architecture change. The
tenant-facing **credential-management API/UI** (enter/rotate/disable keys, sandbox vs
live, "test connection") pairs naturally with these mocks. MTN stays secondary
(`mock_momo` already represents it).

**Sources (provider API references):**
- Wave Checkout API — https://docs.wave.com/checkout ; Webhooks — https://docs.wave.com/webhook
- Orange Money Web Payment API — https://developer.orange.com/apis/om-webpay
- MTN MoMo Collections API — https://momodevelopercommunity.mtn.com
