# Mobile Money — Index

This folder holds the design history of renter payments through mobile money and instant-payment rails. Read this page first: it gives the order the documents build on each other, what each one delivered, and what is live today.

Status reviewed against the code on 2026-11-15.

## Status at a glance

| # | Document | What it covers | Status |
|---|----------|----------------|--------|
| 1 | [Integration architecture (Wave + Orange)](mobile-money-integration-wave-orange.md) | Product intent, async settlement problem, BYO per-tenant credentials, extend `Payment`, five-phase roadmap | **Partially implemented**: phases 0 and 1 shipped; phases 2–4 not started |
| 2 | [Pivot execution plan](mobile-money-pivot-execution-plan.md) | Go/no-go brief to move from GORM exit to mobile money; sizing and risks | **Decided and executed** for phases 0–1 |
| 3 | [Async plumbing design](mobile-money-phase0-design.md) | Credential store, gateway resolver, webhook hardening, settle-then-post via outbox, reconciliation sweeper | **Implemented** (#960–#963) |
| 4 | [Provider flows (Wave, Orange, MTN)](mobile-money-provider-flows.md) | Real provider flows, faithful mocks, swap-to-real-keys checklist | **Partially implemented**: mocks and hosted checkout shipped; no real adapter |
| 5 | [Settle path unification](mobile-money-settle-path-unification.md) | One invoice settler (the correlator) for every payment path | **Implemented** (#986) |
| 6 | [Renter statement flexible payment](renter-statement-flexible-payment.md) | Pay the statement balance, partial or over-payment, per lease | **Implemented** (#989–#992) |
| 7 | [Out-of-band payment links](mobile-money-out-of-band-payment-links.md) | Secure SMS / WhatsApp / email links to a public pay page, for renters who never sign in | **Implemented** (3a–3f: lease-balance links by WhatsApp, SMS, email; agency card with sent / opened / paid tracking; pay ahead; receipts on the link page and sent to the renter; a link with each rent notice; agency settings; SMS and WhatsApp on mock providers) |
| 8 | [PI-SPI instant payments (BCEAO)](mobile-money-pispi-instant-payments.md) | Request-to-pay on the UEMOA instant-payment rail through the agency's bank or EME | **Mock rail implemented; real adapter built against a fake server**, waiting for sandbox access |
| 9 | [Platform aggregators (FeexPay, PaymeTrust)](mobile-money-platform-aggregators.md) | Hybrid model: BYO stays; an agency can instead collect through MAAGI's aggregator accounts; money-flow options, platform credentials, resolver rule | **Design under review**; business answers in; live use waits on contractual and legal answers (§6) |

## How the documents build on each other

1. **Why and what** — the [integration architecture](mobile-money-integration-wave-orange.md) sets the operating model: each agency contracts its operators and stores its own keys; a mobile-money payment is asynchronous, so the ledger posts only after the provider confirms. It decides to extend the `Payment` aggregate rather than revive `PaymentWorkflow`.
2. **When** — the [pivot plan](mobile-money-pivot-execution-plan.md) pauses the GORM exit and commits to phases 0 and 1.
3. **How, without a provider** — the [async plumbing design](mobile-money-phase0-design.md) builds the provider-agnostic seam: credentials, resolver, webhook tenant resolution, settle-then-post, reconciliation.
4. **How each provider behaves** — [provider flows](mobile-money-provider-flows.md) describes the two archetypes (redirect + webhook for Wave/Orange, push + poll for MTN) and ships mocks faithful to them, so the real adapters are a swap, not a redesign.
5. **One settlement path** — [settle path unification](mobile-money-settle-path-unification.md) makes the correlator the only code that marks an invoice paid, whatever the payment channel.
6. **What the renter pays** — [flexible payment](renter-statement-flexible-payment.md) lets the renter pay the statement balance (or any amount) per lease, on top of that settlement path.
7. **Reaching renters outside the portal** — [out-of-band links](mobile-money-out-of-band-payment-links.md) reuses the resolver, webhooks and settlement path for SMS, WhatsApp and email links, so renters who never sign in can pay. Implemented (increments 3a–3f); real SMS / WhatsApp providers still to choose.
8. **One rail instead of one adapter per operator** — [PI-SPI](mobile-money-pispi-instant-payments.md) plugs the BCEAO instant-payment rail into the same seam.
9. **Collecting without the agency's own contracts** — [platform aggregators](mobile-money-platform-aggregators.md) adds a second mode next to BYO: the agency collects through MAAGI's FeexPay or PaymeTrust account. It revisits the "not an aggregator" decision of the integration architecture §5.7.

## What is live today

- **Providers.** No real Wave, Orange WebPay or MTN adapter. Wave and Orange run as mocks (`MOMO_MOCK_PROVIDERS`) with hosted checkout pages; `mock_momo` covers the push + poll archetype. Without the mock, Orange falls back to the older `OrangeMoneyGateway`, which predates the WebPay flow and has never been verified against the operator. MTN is listed but has no adapter factory. **PI-SPI** runs as a mock (`MOMO_MOCK_PROVIDERS=pispi`): request to pay, a dev-only banking-app page to approve or decline, signed batch webhooks. The real adapter and a "test connection" action exist but are unconfirmed until the sandbox opens.
- **Credentials.** Each agency stores its keys in `financial.payment_provider_credentials` (RLS-fenced, AES-GCM through the Vault-backed field encryptor, one row per provider and environment). Provider-specific values go in `settings` (non-secret JSONB) and `encrypted_extra_secrets`, declared per provider by a field catalog that the settings API returns. Managed in Configuration → Integrations (`/api/v1/settings/payment-gateways`, `payment_gateways:read|manage`). Secrets come back masked. Gateways offered depend on the agency's country (`tenant.organizations.country`; PI-SPI only in UEMOA). There is no delete and no "test connection".
- **Webhooks.** `POST /api/v1/payments/webhooks/:provider` is public. The provider's parser reads the payload; the tenant is resolved from the echoed payment reference (SECURITY DEFINER lookup); the tenant's credentials validate the signature before anything changes. Batch providers (PI-SPI) are processed event by event, unknown references acknowledged; for read-back providers the status applied is the one read from the provider, not the webhook's.
- **Settlement.** A completed payment and its `PaymentCompletedEvent` are written in one transaction (outbox). Handlers then post the ledger, allocate to invoices through the correlator (which emits `invoice.paid`), and issue the receipt.
- **Reconciliation.** River job `financial_payment_reconciliation` (queue `financial_sweeps`, on the process's single River client) re-reads payments pending for more than 15 minutes and expires them after 24 hours.
- **Renter.** The renter portal shows the enabled gateways, the statement balance per lease with its breakdown and an editable amount; the payment redirects to the provider (mock checkout on dev), returns to `/renter/payments/return`, polls the payment, and shows the receipt.

## Decisions log

| Date | Decision | Where |
|------|----------|-------|
| 2026-09-21 | Agencies bring their own operator credentials; MAAGI is not a payment aggregator. | Integration architecture §5.7 (revisited 2026-12-13) |
| 2026-09-21 | Extend the `Payment` aggregate; remove the dormant `PaymentWorkflow` seam. | Integration architecture §5.6 |
| 2026-09-21 | Settle, then post: the ledger posts only on confirmed completion. | Integration architecture §5.3 |
| 2026-09-23 | Pause GORM exit for phases 0–1. | Pivot plan §1 |
| 2026-09-23 | The provider echoes our payment reference; the webhook resolves the tenant from it. | Async plumbing design §4 |
| 2026-09-24 | Mock adapters mirror each provider archetype, selected per provider by `MOMO_MOCK_PROVIDERS`. | Provider flows §7 |
| 2026-09-25 | The correlator is the only invoice settler. | Settle path unification |
| 2026-09-25 | Flexible payment: per lease, penalties last, FIFO; on by default, agencies can opt out. | Flexible payment |
| 2026-11-15 | Renters who never sign in pay from a secure link sent by SMS, WhatsApp or email; the link can pay the lease statement balance. | Out-of-band links §0 |
| 2026-11-15 | Link channels: WhatsApp is the priority; SMS through one configurable platform-wide provider (not chosen yet); email first, since SMTP works today. | Out-of-band links §0 |
| 2026-11-15 | A payment link goes out with each rent notice, valid until the end of the notice's grace period (at most 31 days); links sent by hand last 72 hours by default (24 hours to 14 days, per agency). | Out-of-band links §0.5 |
| 2026-11-15 | Only the agency can turn off the automatic links (no per-renter opt-out); manual send and resend always stay available. | Out-of-band links §0.5 |
| 2026-11-15 | Credentials gain two generic columns: `settings` (non-secret JSONB) and `encrypted_extra_secrets`, described by a per-provider field catalog. | PI-SPI proposal §7 |
| 2026-12-13 | Hybrid collection model under design: BYO stays; an agency may instead collect through MAAGI's accounts with FeexPay and PaymeTrust. Pending the contractual and legal answers in its §6. | Platform aggregators §1 |
| 2026-12-13 | Platform mode: the renter pays the aggregator fee at checkout and MAAGI may add a platform fee; payouts daily, weekly or on request to a wallet, a bank account or both, with a minimum; amounts above a channel ceiling are split; PaymeTrust primary, FeexPay sandbox first; no aggregator Own mode, so option B is the fallback when split payments are not offered. | Platform aggregators §4 |

## Open items

Real providers:
- Orange: verify the per-transaction `notif_token`; rewrite the adapter for the WebPay/OAuth flow.
- Wave and MTN: real adapters. Confirm exact envelopes and signatures on the operators' sandboxes.
- Make the webhook endpoint reachable from the public internet, with allow-listing.

Platform aggregators (FeexPay, PaymeTrust):
- Ask both aggregators for split payment or sub-merchant support, live limits and fees, payin refunds, and whether MAAGI may collect on behalf of agencies.
- Legal: does platform collection require a BCEAO licence or agent status for MAAGI; agency KYC; holding the float; refunds and disputes.
- PaymeTrust sandbox access (PaymeTrust is the primary; contracts being finalised).
- Fixed outbound IPs for payout allow-listing, shared by blue and green.

Credentials:
- Provider-specific settings and secrets: done (two generic columns), built with PI-SPI increment 1.
- Rotation, disable while payments are in flight, "test connection", validate keys before enabling.

Money and operations:
- Provider fees: the ledger leg, and who bears them.
- Refunds and disbursements.
- Owner payout and commission timing on partial collection.
- Handling of overpayment credit.

Housekeeping:
- Remove the duplicate `infrastructure/gateways/stripe_gateway.go`.
- `PaymentGatewaysCard.vue` is no longer referenced.

## Related documents

- `docs/design/financial-workflows-and-transactions.md` — the ledger and payment model these documents extend.
- `docs/api/paths/public-payment.yaml` — public mock checkout pages.
- `docs/proposals/agency/leases/payment-async-clearance/README.md` — treats mobile money as a synchronous method; reconcile with the async model before building on it.
- `docs/proposals/agency/payments/payment-method-catalog-phase-2/README.md` — payment methods as a customization dimension.
- `docs/implementation/security/dynamic-credentials/` — RLS and SECURITY DEFINER inventories covering the credential table and webhook lookups.
