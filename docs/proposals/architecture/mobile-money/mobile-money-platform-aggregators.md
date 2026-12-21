# Mobile Money — Platform Aggregators (FeexPay, PaymeTrust)

> **Status: design under review (2026-12-13).** Proposes a hybrid collection model: agencies keep the option to bring their own provider credentials, and can instead collect through MAAGI's own accounts with two licensed aggregators, FeexPay and PaymeTrust. Live use of the platform mode waits on the business and legal answers in §6. See the [index](README.md).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.2 | 2026-12-13 | Product owner answers: renter pays aggregator fees and MAAGI can add a platform fee; payouts daily, weekly or on request, to wallet, bank or both, with a minimum; amounts above a ceiling are split; PaymeTrust primary, FeexPay sandbox first; no aggregator Own mode, so option B is the fallback to option A (§4). |
| 0.1 | 2026-12-13 | Initial design: decision change, two collection modes, what each aggregator offers (from their public documentation), money-flow options, mapping onto the existing code, questions for the product owner, increments. |

## 1. Summary and the decision change

Today every agency brings its own operator credentials (BYO). MAAGI stores them and acts on the agency's behalf; the money lands in the agency's own operator account. The [integration architecture §5.7](mobile-money-integration-wave-orange.md) states this as a rule: "The platform is *not* a merchant of record and does *not* hold platform-wide operator credentials." §10 of the same document repeats it when comparing MAAGI to PaidMada, a platform-as-merchant aggregator.

BYO has a real cost for agencies. Each one must sign a contract with each operator (Orange, Wave, MTN, Moov), obtain API access and enter keys. Most agencies will not do this, so most renters cannot pay by mobile money.

**New direction (product owner, 2026-12-13): a hybrid model.**

- **BYO stays.** An agency that has its own provider contracts keeps using them, unchanged.
- **Platform collection is added.** MAAGI holds merchant accounts with two aggregators, [FeexPay](https://feexpay.me) and [PaymeTrust](https://paymetrust.net). An agency can choose to collect renter payments through MAAGI's aggregator account instead of its own. One MAAGI integration then covers many operators in several countries, and the agency needs no operator contract.

**What this reverses.** In §5.7, the sentence "does not hold platform-wide operator credentials" no longer holds: MAAGI will hold platform-wide aggregator credentials. Whether MAAGI also becomes a merchant of record (money passes through a MAAGI-owned balance) depends on the money-flow option in §4. With the aggregators' public APIs as they stand, platform collection means the money first lands in MAAGI's aggregator balance (option B in §4). That makes the business and regulatory questions in §6 a precondition for going live, not a detail.

**What does not change.** The `Payment` aggregate, settle-then-post, webhook tenant resolution by our payment reference, the correlator as the only invoice settler, receipts, payment links and the reconciliation sweeper all stay as they are. The aggregators plug into the same seam as Wave, Orange and PI-SPI.

## 2. Two collection modes and how an agency chooses

| Mode | Who holds the contract and keys | Where the money lands | Agency effort |
|------|--------------------------------|------------------------|---------------|
| **Own** (BYO, today) | The agency, with each operator or aggregator | The agency's own operator or aggregator account | Contract and keys per provider |
| **Platform** (new) | MAAGI, with FeexPay or PaymeTrust | MAAGI's aggregator balance, then paid out to the agency (§4) | Accept terms, give a payout destination, pass onboarding checks |

Rules:

- **The choice is per provider and per agency.** An agency in Côte d'Ivoire can use its own Wave account and the platform for everything else. A given provider has one mode at a time for a given agency.
- **The offer depends on the country.** `SupportedGateways(country)` already decides which gateways an agency may configure, from `tenant.organizations.country`. Platform mode adds a second filter: the aggregator must cover that country (§3), and MAAGI must have a live platform account there.
- **Where.** Configuration → Integrations, the existing payment-gateway screen (`/api/v1/settings/payment-gateways`, `payment_gateways:read|manage`). Each provider card gets a choice: "Use my own account" (today's credential form) or "Collect through MAAGI" (terms, fees, payout destination, onboarding status). Platform credentials are never shown to the agency.
- **Renters see no difference** beyond the operator list. The checkout shows the operators the agency can accept; which mode carries the payment is invisible to the renter.
- **Aggregators are platform-only (decided).** Agencies cannot enter their own FeexPay or PaymeTrust keys; these providers appear only as "Collect through MAAGI". Own mode stays for the providers agencies connect directly today.

## 3. What each aggregator offers

Sources: FeexPay developer documentation at [docs.feexpay.me](https://docs.feexpay.me) (a client-side app; facts below were read from its published English and French content) and the [feexpay.me](https://feexpay.me) home page; PaymeTrust API documentation on [Postman](https://documenter.getpostman.com/view/16390052/Tzedg4ca), linked from [paymetrust.net](https://paymetrust.net). Read on 2026-12-13. Anything not found there is marked **unknown**.

| | FeexPay | PaymeTrust |
|---|---------|------------|
| **Licence** | States it is a BCEAO-approved payment institution, approval EP.CI.006/2025 (feexpay.me). Also presents itself as a BCEAO-recommended PI-SPI aggregator (docs, PI-SPI section). | BCEAO-approved payment institution in Côte d'Ivoire, EP.CI.009/2025 ([BCEAO list of approved payment institutions](https://www.bceao.int/sites/default/files/inline-files/3%20-%20Liste%20C%C3%B4te%20d_Ivoire_2026.pdf); [press](https://cio-mag.com/paymetrust-obtient-son-agrement-en-qualite-detablissement-de-paiement-en-cote-divoire-et-confirme-son-ambition-panafricaine/)). |
| **Countries and operators (collection)** | Benin: MTN, Moov, Celtiis, Coris, B-MO. Togo: Togocom, Moov. Côte d'Ivoire: Orange, Wave, MTN, Moov, Djamo. Senegal: Orange, Free, Wave. Congo: MTN. Burkina Faso: Orange, Wave, Moov (Moby Cash). Cards (Visa, Mastercard). PI-SPI. | Côte d'Ivoire: Orange, Moov, MTN, Wave. Burkina Faso: Orange, Moov, Wave. Mali: Orange, Moov. Senegal: Orange, Free, Wave. Togo: Moov, Togocel. Benin: Moov, MTN. Niger: Airtel, Moov, Zamani. Also Guinea (GNF), Cameroon (XAF), DR Congo (CDF); several Central African countries marked "soon". Cards are mentioned on the site, not in the API reference. |
| **Environments** | Live `https://api.feexpay.me`, sandbox `https://sandbox-api.feexpay.me`. Live keys start `fp_`, sandbox keys `test_key_`. Sandbox: one shop per account; outcome set by the test number's last two digits (`00` success, `01` failed, `05` pending…); Burkina Faso channels not simulated. | Sandbox `https://api.sandbox.paymetrust.net/v1/`, production `https://api.paymetrust.net/v1/`. Sandbox behaviour and test numbers: **unknown**. |
| **Authentication** | `Authorization: Bearer <private key>` on every call, plus the shop public ID in the `shop` body field. | `POST /v1/oauth/login` with `api_key` and `api_password` returns a bearer JWT valid 24 hours (`expires_in: 86400`). Error code `2011 NOT_ALLOWED` ("This Ip is not whitelisted") implies IP allow-listing. |
| **Initiation** | One endpoint per operator: `POST /api/transactions/public/requesttopay/{channel}` (for example `mtn`, `moov`, `celtiis_bj`, `mtn_ci`, `moov_ci`, `orange_ci`, `wave_ci`, `orange_sn`, `wave_sn`, `free_sn`, `togocom_tg`, `moov_tg`, `orange_bf`, `wave_bf`, `pi_spi`). Body: `amount`, `phoneNumber`, `shop`, `description` (40 chars), `callback_info` (string or JSON, echoed in the webhook), and `return_url`/`cancel_url` for Wave and Orange (which return a `payment_url`). Push channels (MTN, Moov, Celtiis, Togo, Senegal) prompt the payer's phone; in the sandbox, MTN, Moov BJ, Wave CI and Orange CI return the final status in the response, the others `PENDING` first. A hosted multi-channel page exists: `POST /api/transactions/public/requesttopay/init`. Cards: `POST /api/public/card`. | One endpoint: `POST /v1/payment` with `payment_method` (for example `OM_CI`, `WAVE_CI`, `MTN_BJ`), `merchant_transaction_id` (our reference), `amount`, `currency`, `notify_url`, `success_url`, `failed_url`, payer name, phone, email, `channel` (example `PUSH`), `direct_pay`, `otp_code`. Returns `payment_token`, `payment_url`, `notify_token`, `transaction_id`, and status `2001 INITIATED`. |
| **Amount limits** | Sandbox: integer from 10 to 1,000,000. Live limits: **unknown**. | Web payment: 100 to 2,500,000. Per operator deposits: 300 to 2,000,000 XOF. |
| **Status API** | `GET /api/transactions/public/single/status/{reference}` (FeexPay's reference). | `GET /v1/payment/{payment_token}`; final codes `100 SUCCESS`, `2010 FAILED`; `2003 EXPIRED` and others. |
| **Callback** | Configured once per account in the FeexPay dashboard (Webhook menu), not per request. JSON `POST` with `reference`, `amount`, `status`, `callback_info`, `env` (`sandbox` in sandbox), payer fields. Events `transaction.successful`, `transaction.failed`, `payout.successful`, `payout.failed`. Retries on `429`, `5xx` or unreachable; other `4xx` are final. Docs recommend re-reading the status through the API before trusting a webhook. | `notify_url` per request. JSON `POST` on a final status with `notify_token`, `merchant_transaction_id`, `transaction_id`, payer. No status in the body: the merchant must read the status back from the API. |
| **Callback authentication** | Optional, recommended, on by default for new webhooks: HMAC-SHA256 (lowercase hex) over `timestamp + "." + delivery_id + "." + raw_body`, keyed by a per-URL secret starting `fxp_whsec_`. Headers `x-feexpay-timestamp`, `x-feexpay-delivery-id` (stable across retries, use for dedupe), `x-feexpay-event`, `x-feexpay-signature` (`v1=<hex>`, two values during a 24-hour rotation window). Reject if the timestamp is more than 5 minutes off. | The `notify_token` in the notification must match the one returned at initiation. No signature. |
| **Payouts** | `POST /api/payouts/public/{channel}` to mobile-money wallets (Benin, Togo, Côte d'Ivoire, Senegal, Burkina Faso, Congo; Orange CI not yet), status `GET /api/payouts/status/public/{reference}`. Must be activated by support, from static, allow-listed server IPs. Payout debits amount plus fees from the shop's balance **per channel**. Bulk payouts by Excel list in the dashboard. Withdrawal of the wallet to a bank account from the dashboard; a bank-withdrawal API: **unknown**. | `POST /v1/transfer` to a wallet (`payment_method` such as `OM_CI`), response includes `fee_amount`; status `GET /v1/transfer/{transaction_id}`. Deposit limits 500 to 1,500,000 XOF per transfer. `GET /v1/balances` returns `available_balance`. Bulk payout offered on the site ("Mass Payout"). Bank payout: **unknown**. |
| **Balance** | `GET /api/balance/public/getByShop/{shop}`: balance per channel; a separate `CARD` balance. | `GET /v1/balances`: one available balance. |
| **Split payment or sub-merchants** | **Not found.** An account can have up to 5 "shops" (separate collection points with separate balances); that is not a sub-merchant model and does not scale to one shop per agency. | **Not found.** |
| **Fees** | Dashboard docs: "By default, transaction fees are paid by the customer (not the merchant)"; other arrangements through support. Sandbox docs: a successful payin credits the balance with the net amount after fees; a 300 payout costs 306 in Senegal, 309 in Togo at default sandbox rates. Live rates: published per country on `feexpay.me/pricing`, not readable without a browser: **unknown**. | `fee_amount` appears on transfers. Collection fees: **unknown**. |
| **Refunds** | API refund for payins: **not found**. A failed payout is refunded to the balance automatically. | **Not found.** |

What this means for MAAGI:

- **Archetypes already exist.** FeexPay is redirect + webhook for Wave and Orange, push + webhook for MTN and Moov, like the provider-flows document's two archetypes. PaymeTrust is a hosted page with a notification that must be read back, like the PI-SPI read-back mode.
- **Neither publishes split payment or sub-merchants.** Money collected on MAAGI's account sits in MAAGI's balance. See §4.
- **FeexPay's webhook URL is account-wide.** One URL in the dashboard receives every event for the account, so the platform's FeexPay account points at `POST /api/v1/payments/webhooks/feexpay`, and every agency's payments arrive there.
- **Payouts need static egress IPs.** Both aggregators allow-list server IPs. The production API's outbound IP must be fixed and declared; blue/green deploys must share it.
- **Amount ceilings matter for rent.** PaymeTrust caps a deposit at 2,000,000 XOF; FeexPay's live ceiling is unknown. Monthly rents and multi-month advances in Abidjan can exceed this. The renter page splits amounts above the channel's limit into several payments (decided, §4).
- **FeexPay offers PI-SPI as an aggregator.** Through the platform's FeexPay account, an agency could accept PI-SPI without its own API Business access from a bank or EME. This would complement, not replace, the [PI-SPI proposal](mobile-money-pispi-instant-payments.md).

## 4. Money flow options

### Option A — the aggregator settles directly to the agency

The aggregator splits each payment or holds a sub-merchant account per agency, so the agency's share never sits in a MAAGI balance. MAAGI is a technical integrator, close to today's §5.7 position; at most, a platform fee is split off.

- **Ledger.** Unchanged: the payment completes, the ledger posts the agency's receipt, as today. A provider-fee leg and, if any, a platform-fee leg are recorded from the aggregator's figures.
- **Requires** a split or sub-merchant feature. **Neither aggregator documents one.** The only way to know is to ask them (§6).

### Option B — MAAGI collects, then pays out the agencies

The renter pays into MAAGI's aggregator balance. MAAGI owes the agency the amount less fees, and pays it out on a schedule.

What has to be built:

1. **A per-agency payable.** A platform-level ledger (not a tenant ledger) with, per agency: collected gross, aggregator fee, platform fee, net payable, paid out, balance. Each completed platform-mode payment adds a payable line; each payout reduces it.
2. **Two fee legs.** The aggregator's fee (from the status or webhook, when present; otherwise from the rate card) and MAAGI's own fee, if any. Both shown to the agency per payment.
3. **A payout job.** A River job (on the single River client, like the reconciliation sweeper) that groups each agency's net payable and sends it through the aggregator's payout API to the agency's declared wallet, or by bank withdrawal. It must check the aggregator balance per channel first (FeexPay keeps balances per channel), handle partial failures and retries, and be idempotent.
4. **Reconciliation against aggregator statements.** A daily match of MAAGI's payments and payouts against the aggregator's transaction history and balance, with an exceptions list for finance.
5. **Refunds and disputes.** A refund to the renter must come out of the agency's payable (or out of MAAGI's float if already paid out). Neither aggregator documents a payin refund API, so refunds may be manual payouts to the renter's wallet.
6. **Agency view.** A statement of collections, fees and payouts per period in the agency's finance area.

Risks of B: MAAGI holds third-party money between collection and payout (regulatory, §6); payout errors are MAAGI's liability; the float needs treasury rules; payout channels have their own fees and ceilings (PaymeTrust 1,500,000 XOF per transfer).

### Recommendation

- **Use option A wherever an aggregator offers it.** Ask both aggregators, in writing, for split or sub-merchant support before building option B.
- **If neither offers it**, MAAGI uses option B (decided; aggregator Own mode is rejected):
  - **B, with the legal and contractual answers in hand** (the aggregator contract allows collecting on behalf of agencies, and MAAGI's position under BCEAO rules is cleared). Build the payable ledger and payout job before any live agency.
- **Sandbox work does not wait.** The adapter, webhook parser and resolver changes are the same for A and B, so increment 2 (§7) can start on FeexPay's sandbox now.

### Decisions (product owner, 2026-12-13)

- **Fees.** The renter pays the aggregator's fee, added at checkout (FeexPay's default), so the rent settles in full. MAAGI can add its own **platform fee**: set by a platform admin per country (fixed, percentage, or both, with an optional per-plan override), shown as a separate line. It is charged to the renter at checkout by default; the setting also allows charging it to the agency (deducted from payouts).
- **Payouts.** The agency chooses the cadence: daily, weekly (on a chosen day) or on request. Destinations: a mobile-money wallet, a bank account, or both, picked from the agency's payment accounts (`financial.party_accounts`, with their change history); with both, the agency sets the default and can choose per on-request payout. A minimum payout amount has a platform default that the agency can raise. Bank payouts use the aggregator's bank withdrawal where its API offers it; otherwise MAAGI finance makes the transfer and records it.
- **Amounts above a channel's ceiling are split.** The checkout splits the amount into several payments, each within the operator's ceiling (2,000,000 XOF per deposit at PaymeTrust; ceilings stored per provider and operator). The parts share a `payment_group_id`; the renter confirms each in turn and sees the total fees for all parts first. Each completed part is allocated as soon as it settles, like any partial payment; parts not completed leave the balance outstanding. Payouts above a transfer ceiling (1,500,000 XOF at PaymeTrust) are split the same way.
- **Aggregators.** PaymeTrust will be the primary (contracts being finalised). Development starts on FeexPay's sandbox, which we already have. Whether FeexPay becomes a fallback or an agency choice is decided once the contracts are signed.
- **No aggregator Own mode.** Agencies do not connect their own FeexPay or PaymeTrust accounts; the aggregators are offered only through MAAGI's platform accounts. If no aggregator offers split payments (option A), MAAGI uses option B, once the legal and contractual answers are in hand.

## 5. Technical design on the existing code

### 5.1 What exists (verified on `origin/main`, 2026-12-13)

| Piece | Where |
|-------|-------|
| `PaymentGateway` interface: `ProcessPayment`, `RefundPayment`, `GetPaymentStatus`, `ValidateWebhook(payload, signature)` | `internal/modules/financial/application/services/payment_service.go:118` |
| `PaymentResult.ProcessingFee` | `payment_service.go:172` |
| `GatewayResolver` port: `For(ctx, tenantID, provider, environment)` | `internal/modules/financial/application/services/webhook.go:22` |
| `AdapterFactory`, `credentialGatewayResolver.For`, `DefaultAdapterFactories`, `BuildFromCredential` | `internal/modules/financial/infrastructure/gateways/resolver.go:77`, `:99`, `:121`, `:132` |
| Provider enum and `IsValidPaymentProvider` | `internal/modules/financial/domain/payment_provider_credential.go:22-31`, `:36` |
| `financial.payment_provider_credentials`: `tenant_id NOT NULL`, unique `(tenant_id, provider, environment)`, `FORCE ROW LEVEL SECURITY`, policy `tenant_id = app.current_tenant()` | baseline `20261103201816_baseline_schema.sql:4703`, `:4723`, `:14280`, `:26427` |
| Provider CHECK, now including `pispi` | `20261115095129_payment_provider_credentials_pispi_settings.sql:25-27` |
| `initiationGatewayFor`: resolver, live then sandbox | `payment_service.go:498` |
| `webhookGatewayFor`: resolver, live then sandbox | `payment_service_webhook.go:211` |
| Webhook route `POST /api/v1/payments/webhooks/:provider` (public) | `internal/modules/financial/presentation/routes/financial_routes.go:240-242` |
| Handler reads `Wave-Signature`, `Stripe-Signature`, `X-Signature` | `internal/modules/financial/presentation/handlers/payment_handler.go:643`, `:660` |
| Tenant lookup by our reference: `financial.lookup_payment_tenant_by_reference` matches `payments.payment_number` (SECURITY DEFINER) | baseline `:950`; caller `infrastructure/repositories/payment_webhook_tenant_resolver.go:41` |
| Webhook parsers (generic, Wave, Orange, PI-SPI); `BatchWebhookParser`; read-back mode | `services/webhook.go:55`, `:61`, `:131`, `:153`, `:191`; `payment_service_webhook.go:118` |
| Reconciliation sweeper | `internal/modules/financial/infrastructure/reconciliation/sweeper.go:50`, `:72` |
| `SupportedGateways(country)` | `internal/modules/financial/application/services/payment_provider_credential_service.go:56` |
| `financial.payments.processing_fee numeric(15,2)` | baseline `:4745` |

### 5.2 Platform credential scope

**Recommended: a separate table `financial.platform_payment_credentials`.**

- Columns mirror the tenant table minus `tenant_id`: `provider`, `environment`, `merchant_id` (FeexPay shop ID), `base_url`, `encrypted_api_key`, `encrypted_secret`, `encrypted_webhook_secret`, `settings`, `encrypted_extra_secrets`, `enabled`, `countries` (where this account may be offered), audit columns. Unique `(provider, environment)`.
- Same encryption: `FieldEncryptor` over the Vault-backed key provider, masked on read.
- **No RLS** (the rows belong to no tenant), and no grant to `app_readonly`. Read only by the resolver and by platform-admin endpoints (`platform_admin`), never by tenant code paths. Add it to the RLS and SECURITY DEFINER inventories as a deliberate exception.
- Managed from the control-plane admin UI (Platform tab), not from agency settings.

**Rejected: a sentinel tenant** (a fake `tenant.organizations` row holding platform keys in `payment_provider_credentials`). It would need RLS bypass or `SET app.current_tenant` to the sentinel inside agency requests, which is exactly the cross-tenant leak RLS is there to stop. It would also put a fake agency into every tenant listing, quota and report, and blur who owns which keys.

### 5.3 The agency's choice and the resolver rule

New tenant table `financial.payment_collection_settings` (RLS as usual): `tenant_id`, `provider`, `mode` (`own` | `platform`), `platform_status` (`pending` | `active` | `suspended`), payout destination (if option B), accepted-terms version and date, audit columns. Unique `(tenant_id, provider)`. No row means `own`, so every existing agency keeps today's behaviour.

Resolver rule, inside `credentialGatewayResolver.For`:

1. Read the agency's setting for `provider`.
2. `own`, or no row: today's path, `GetEnabled(tenant, provider, env)` then `BuildFromCredential`.
3. `platform` and `platform_status = active`: load the enabled platform credential for `(provider, env)`, check its `countries` covers the agency's country, and build the adapter through the same `AdapterFactory`. Otherwise return `ErrProviderNotConfigured`.

The `For` signature does not change, so `initiationGatewayFor` and `webhookGatewayFor` keep working.

**Record the scope on the payment.** Add `collection_mode` (`own` | `platform`) to `financial.payments`, set at initiation. Webhook validation and the sweeper use the payment's recorded mode, not the agency's current setting, so an agency that switches modes while payments are in flight does not break them. `webhookGatewayFor` and `ReconcileStuckPayment` get the mode from the payment and pass it to the resolver (a small extension: `ForScope(ctx, tenantID, provider, env, mode)`).

`SupportedGateways(country)` adds `feexpay` and `paymetrust` for the countries each covers (§3); the settings API also returns whether a platform account is available for each.

### 5.4 Provider enum, adapters, parsers and mocks

- **Enum and CHECK.** Add `PaymentProviderFeexPay = "feexpay"` and `PaymentProviderPaymeTrust = "paymetrust"` to the enum and `IsValidPaymentProvider`, and a Goose migration widening `payment_provider_credentials_provider_check`. The new platform table carries the same CHECK.
- **The operator is a request field.** An aggregator covers many operators, so the adapter needs the payer's operator (FeexPay channel, PaymeTrust `payment_method`). The renter picks the operator at checkout; it travels in `PaymentRequest` metadata. A per-country channel table in the adapter maps (country, operator) to the aggregator's code, and rejects pairs the aggregator does not cover.
- **FeexPay adapter.** `ProcessPayment` posts to `requesttopay/{channel}` with `shop`, amount, phone, description and `callback_info = {"ref": <payment_number>}`; returns `payment_url` for Wave and Orange, or pending for push channels. `GetPaymentStatus` reads `single/status/{reference}` (FeexPay's reference, stored as the external ID). `RefundPayment` returns "not supported" until a refund path is confirmed.
- **FeexPay webhook parser.** Reads `reference`, `status`, `amount` and our `payment_number` from `callback_info`. Uses read-back mode (the status applied is the one read from the API, as FeexPay recommends).
- **PaymeTrust adapter.** Logs in and caches the bearer token until shortly before expiry. `ProcessPayment` posts `/v1/payment` with `merchant_transaction_id = payment_number` and `notify_url` = our webhook URL; stores `payment_token` (external ID) and `notify_token` on the payment. `GetPaymentStatus` reads `/v1/payment/{payment_token}`.
- **PaymeTrust webhook parser.** Reads `merchant_transaction_id` (our reference) and `notify_token`; always read-back, since the body has no status.
- **Mocks.** `mock_feexpay` and `mock_paymetrust` behaviours under `MOMO_MOCK_PROVIDERS`, faithful to the shapes above (FeexPay signed webhooks with the three headers; PaymeTrust notify-then-read-back), so dev and CI never call the aggregators.

### 5.5 Webhook validation with the platform secret

The flow stays: parse the payload, resolve the tenant by our payment reference, pick the gateway, validate, then apply.

- **Tenant resolution is unchanged.** Our `payment_number` comes back in FeexPay's `callback_info` and PaymeTrust's `merchant_transaction_id`; `lookup_payment_tenant_by_reference` finds the tenant and the payment. Unknown references are acknowledged and skipped, as today.
- **The secret comes from the payment's mode.** For a `platform` payment the gateway is built from the platform credential, so the platform webhook secret validates it. For an `own` payment, the agency's own secret does. Both kinds can arrive on the same URL.
- **FeexPay signature input.** `ValidateWebhook` takes one `signature` string. The handler reads `x-feexpay-timestamp`, `x-feexpay-delivery-id` and `x-feexpay-signature` and joins them into one string (`t=<ts>,id=<delivery>,v1=…`), the way `Wave-Signature` already carries `t=..,v1=..`. The adapter checks the 5-minute window, computes the HMAC over the raw body, and accepts any `v1` value (rotation). No interface change.
- **PaymeTrust check.** `ValidateWebhook` compares the posted `notify_token` with the one stored at initiation, in constant time. Since the token is per payment, this runs after tenant resolution, then read-back confirms the status.
- **Dedupe.** Settlement is already idempotent on payment status. The FeexPay delivery ID is logged with the event for support.

### 5.6 Reconciliation and fees

- **Sweeper.** Reused as is. It lists stuck payments across tenants and calls `ReconcileStuckPayment`, which reads the status through the gateway built for the payment's recorded mode.
- **Fees.** Set `PaymentResult.ProcessingFee` from the aggregator when it reports one (PaymeTrust `fee_amount` on transfers; FeexPay fields to confirm in the sandbox) and persist it in `financial.payments.processing_fee`. The renter pays it on top (decided), so the rent settles in full and the fee is recorded on the payment, not as an agency expense. MAAGI's platform fee, when charged to the renter, is also added at checkout and recorded on the payment; when charged to the agency, it is a line on the agency payable (option B), not in the tenant ledger.

## 6. Questions for the product owner

Business:

1. ~~Who bears the fees?~~ Decided: the renter; MAAGI can add its own platform fee (§4 Decisions).
2. ~~Payout cadence and destination?~~ Decided: daily, weekly or on request; wallet, bank or both; with a minimum.
3. ~~Amount ceilings?~~ Decided: split into several payments.
4. ~~Which aggregator first?~~ Decided: PaymeTrust primary (contracts being finalised); development starts on FeexPay's sandbox. FeexPay's role is decided after the contracts.
5. ~~Aggregator Own mode?~~ Decided: no.

Contractual (to ask FeexPay and PaymeTrust):

6. Do you offer **split payments or sub-merchant accounts** for platforms, so funds settle directly to each agency?
7. Does MAAGI's merchant contract **allow collecting on behalf of other businesses** (the agencies)? Under what conditions?
8. Live **amount limits, fee schedule, payin refunds, chargebacks and dispute process**, settlement delay to the balance, and bank withdrawal by API.
9. Fixed **IP allow-listing** requirements and how they fit blue/green production.

Legal and compliance (counsel):

10. Does collecting renters' money into MAAGI's balance and paying it out to agencies require MAAGI itself to hold a BCEAO licence (payment institution or EME) or a formal agent or partner status with the aggregator, under UEMOA payment-services rules? Does the answer differ by country?
11. **Agency KYC and onboarding:** what must MAAGI collect from each agency before activating platform mode (registration, director ID, bank or wallet proof), and who performs AML checks, MAAGI or the aggregator?
12. **Holding funds:** may MAAGI hold the float between collection and payout, for how long, and must it be segregated?
13. **Refunds and disputes:** who refunds a renter after a mistaken or duplicate payment, from which funds, and who handles a renter's complaint to the operator?
14. **Invoicing and tax:** how MAAGI invoices its platform fee to agencies, and any tax on it.

## 7. Increments

1. **Design and decision log.** This document; README decisions-log entry and open items. Send questions 6–9 to both aggregators.
2. **FeexPay in sandbox, on platform credentials.** `financial.platform_payment_credentials` with platform-admin CRUD; `feexpay` in the enum and CHECK; the adapter, webhook parser (HMAC with headers, read-back) and mock; `collection_mode` on payments; the resolver rule with `financial.payment_collection_settings` set by a platform admin for a test agency. Funds follow the option chosen in §4: in sandbox, a platform-mode payment completes and settles to the agency's ledger exactly like an own-mode payment, and the payable line of option B is recorded only if B is chosen. Sandbox only; no live keys.
3. **Agency choice UI.** In Configuration → Integrations: own or platform per provider, terms acceptance, payout destination, onboarding status; the renter checkout offers the operator list for platform providers.
4. **Settlement and payout (needed unless an aggregator offers option A).** Agency payable ledger, fee legs (aggregator and platform fee), River payout job (daily, weekly, on request; wallet or bank; minimum; split above transfer ceilings), split checkout for amounts above a deposit ceiling, daily reconciliation against aggregator history and balances, refunds, agency statement. Live use only after §6 questions 7 and 10–13 are answered.
5. **PaymeTrust (primary, first live provider).** Ask for sandbox access now. Adapter (OAuth token cache, `notify_token` check, read-back), parser, mock, channel table; then the same sandbox-to-live path.

## 8. Sources

- FeexPay developer documentation: https://docs.feexpay.me (sections: API payin per channel, transaction status, webhook and HMAC signatures, payouts, sandbox, shops). Base URLs `https://api.feexpay.me`, `https://sandbox-api.feexpay.me`.
- FeexPay home page (countries, operators, licence): https://feexpay.me
- PaymeTrust API documentation: https://documenter.getpostman.com/view/16390052/Tzedg4ca
- PaymeTrust site: https://paymetrust.net
- BCEAO list of approved payment institutions, Côte d'Ivoire: https://www.bceao.int/sites/default/files/inline-files/3%20-%20Liste%20C%C3%B4te%20d_Ivoire_2026.pdf
- PaymeTrust licence announcement: https://cio-mag.com/paymetrust-obtient-son-agrement-en-qualite-detablissement-de-paiement-en-cote-divoire-et-confirme-son-ambition-panafricaine/
