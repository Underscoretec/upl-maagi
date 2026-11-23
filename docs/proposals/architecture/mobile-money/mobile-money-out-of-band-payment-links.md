# Mobile Money — Out-of-Band Payment Links (SMS / WhatsApp / Email)

> **Status (2026-11-15): increments 3a, 3b and 3c implemented — the agency sends a link from the lease (WhatsApp, SMS, email, or a link to copy) and sees whether it was opened or paid; the renter pays without signing in.** SMS and WhatsApp run on mock providers until real ones are chosen. §0.1–§0.3 describe what was built; §0 records the decisions. See the [index](README.md).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-25 | Initial proposal. |
| 0.2 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |
| 0.3 | 2026-11-15 | Confirmed as a requirement. Email added as a channel; the link can target the lease statement balance (flexible payment) as well as one invoice; the landing page offers PI-SPI request to pay (§0). |
| 0.4 | 2026-11-15 | Channel decisions: WhatsApp is the priority channel for the target market; SMS goes through one platform-wide provider, configurable and replaceable (none chosen yet); email works today over SMTP (§0). |
| 0.5 | 2026-11-15 | Increment 3a implemented (§0.1): lease-balance links, public page, email delivery, saved payment details. |
| 0.6 | 2026-11-15 | Increment 3b implemented (§0.2): SMS and WhatsApp delivery behind one configurable platform provider each, mock providers that deliver to the mail catcher; the old SMS adapters that only pretended to send now fail loudly. |
| 0.7 | 2026-11-15 | Increment 3c implemented (§0.3): Payment link card on the lease, opened / sent-to tracking, list and withdraw; a link whose delivery fails is withdrawn. |
| 0.8 | 2026-11-15 | Increment 3d implemented (§0.4): pay ahead from the portal and from a link; personal-link footer wording; receipts for lease-level payments, saved at issuance for online payments and downloadable from the link page. |
| 0.9 | 2026-11-15 | Increment 3e implemented (§0.5): a payment link goes out with each new rent notice (agency setting, on by default), valid until the end of the notice's grace period; agency settings for the channel tried first and the validity of links sent by hand. |
| 1.0 | 2026-11-15 | Increment 3f implemented (§0.6): the receipt of a payment made through a link goes to the renter on the link's channel, by email with the PDF attached; email attachments are now actually sent. |

## 0. Direction confirmed on 2026-11-15

These points override the sections below where they differ.

- **Requirement.** Renters who never sign in to the portal pay from a secure link. This is planned work, not an option.
- **Channels: SMS, WhatsApp and email.** Email joins the two original channels. The link and its rules are the same whatever the channel.
  - **WhatsApp is the priority channel** for the target market. Nothing exists for it yet: the provider (WhatsApp Business Platform directly or through a provider) and template approval are open.
  - **SMS uses one platform-wide provider**, configurable and replaceable. None is chosen yet; the existing SMS service (Twilio, AWS SNS, Orange, MTN adapters, platform configuration) is the seam.
  - **Email works today** over SMTP (used for magic links and invitations), so it is the first channel to ship.
  - Delivery sits behind one channel interface so a provider can be added or swapped without touching the links. The communication card under Configuration → Integrations shows fixed statuses rather than the real configuration and needs to read it.
- **What the link pays.** Either one invoice (as first drafted) or the **lease statement balance**, using the flexible payment shipped in #989–#992: the landing page shows the balance and its breakdown, and the renter can change the amount when the agency allows it. The amount is always derived and checked on the server.
- **Payment rails on the landing page.** The agency's enabled gateways, as in the portal. For Wave and Orange the page redirects to the provider's checkout. For PI-SPI the renter enters their alias and approves the request in their own banking app, and the page polls until the outcome is known. A PI-SPI request needs no link at all for renters who already gave their alias, but the link remains the way to collect it the first time.
- **Remembering the payer.** The renter's PI-SPI alias (and mobile-money number) is stored on the renter's record on the server once confirmed, so the next link can pre-fill it. Browser storage, used in the portal today, does not help someone who opens a link on a different phone.

### 0.1 Increment 3a as built (2026-11-15)

- **Data.** `financial.payment_links` (only the SHA-256 of the token is stored; `active` / `used` / `revoked`; 72 h) and `financial.renter_payment_preferences` (last provider, phone, PI-SPI alias), both RLS FORCE. The public endpoints resolve a token's tenant through the SECURITY DEFINER `financial.lookup_payment_link_by_hash`, then read under RLS. Issuing a link revokes the lease's previous one.
- **Agency API.** `POST /api/v1/payment-links {lease_id, channel}` (`financial:create`): `channel` is `email` or `none` (link returned, not sent). The response shows the recipient masked.
- **Public API**, rate-limited per IP: `GET /api/v1/public/payment-links/:token` (agency, first name, property, balance with its invoices, enabled gateways, partial / overpay policy, saved details masked), `POST …/payments` (the same core as the portal: server-side amount, policy, enabled gateways only; `use_saved` reuses the saved phone or alias without revealing it), `GET …/payments/:id` (the link's own payment only). Redirect providers return to the link's page.
- **Page.** `/pay/:token`, public, FR/EN switch: invalid, expired, replaced, already paid, nothing to pay, the form, waiting (PI-SPI: approve in your banking app) and outcomes, with polling.
- **Email.** `payment_link` template in the renter's language (from their user account, French by default).
- **Remembered details.** The portal and links both record how the renter last paid; the next payment offers the saved number or alias, masked.
- **Tested.** Domain, service, public handler (masking, expiry, enabled gateways, payment ownership), integration (token lookup without tenant, revocation, RLS, preferences), and a live spec on dev (a declined Mock Mobile Money payment through a link, retry, saved number masked, replaced link, unknown token). The email was checked in MailHog.
- **Not yet.** No agency screen to send a link (3c); no SMS or WhatsApp delivery (3b); the link expiry is fixed at 72 hours.

### 0.2 Increment 3b as built (2026-11-15)

- **SMS.** One platform-wide provider from the environment (`SMS_PROVIDER`, `SMS_FROM`, `SMS_API_KEY`, `SMS_API_SECRET`, `SMS_BASE_URL`, `SMS_DEFAULT_DIAL_CODE`). The existing adapters (Twilio, AWS SNS, Orange, MTN) never sent anything: they logged and reported success, and bootstrap hard-coded "twilio" with test credentials, so OTP and other SMS were silently dropped. They now return "not implemented"; an unset provider returns "not configured". The new `mock` provider delivers to the mail catcher.
- **WhatsApp.** A new service in the notifications module (`WHATSAPP_PROVIDER`, `WHATSAPP_FROM`), with the same `mock` provider. Messages carry a template name and parameters for the real provider, which needs approved templates outside a 24-hour conversation.
- **Mock delivery.** Each message becomes a plain-text email to `<digits>@sms.local` or `<digits>@whatsapp.local` in MailHog (dev: http://localhost:8025), so links can be read and clicked, and live specs can read them through MailHog's API.
- **Links.** `channel` accepts `sms` and `whatsapp`. The message is short (one SMS): agency, link, expiry, in the renter's language. Numbers stored without a calling code get the agency's country code (CI → +225).
- **Choosing real providers.** Free test access to try before signing: WhatsApp Cloud API test number (up to 5 registered phones), Orange SMS API starter bundle, Africa's Talking sandbox simulator. Country coverage for Côte d'Ivoire to be checked.
- **Production.** Prod `.env` does not set `SMS_PROVIDER` yet, so SMS sending now reports "not configured" instead of a fake success. Nothing was being delivered before either.

### 0.3 Increment 3c as built (2026-11-15)

- **Lease screen.** A "Payment link" card at the top of the lease's Payments tab (active leases): send by WhatsApp (default), SMS, email, or create a link to copy (shown once). It shows the latest link's state (active, paid, expired, replaced or withdrawn), the channel and masked recipient, when it was opened, and lets the agency withdraw it. Sending again replaces the current link.
- **Tracking.** `payment_links.opened_at` (first open of the public page) and `sent_to` (masked recipient only).
- **API.** `GET /api/v1/payment-links?lease_id=` (`financial:read`) and `PATCH /api/v1/payment-links/:id {action: "revoke"}` (`financial:update`).
- **Delivery failures.** The link is saved, then sent; if delivery fails it is withdrawn at once and the agency sees why (`payment_link_delivery_failed`, `payment_link_no_recipient`, localized).
- **Not yet.** Automatic links when a rent notice goes out; a per-agency expiry setting; links from the renter list.

### 0.4 Increment 3d as built (2026-11-15)

- **Pay ahead.** When nothing is due and the agency accepts overpayment, the portal and the link page let the renter pay an amount of their choice; it is kept as renter credit (codes `LEASE_NOTHING_DUE`, `ADVANCE_AMOUNT_REQUIRED`).
- **Footer.** "Personal payment link from {agency}. No account or password needed. Don't share this link."
- **Receipts.** Every completed payment already gets a numbered receipt. Payments with no invoice (toward the account, in advance, through a link) now render with the same lease receipt template, from the payment itself, and the receipt carries the renter. Online payments (portal, link) get the PDF rendered and saved as a lease document at issuance; agency-recorded and imported payments on first download, so a bulk import renders nothing. The PDF is in the renter's language, else the agency's primary language.
- **Receipt on the link page.** Once paid, the page shows the receipt number and a PDF download: `GET /api/v1/public/payment-links/:token/payments/:payment_id/receipt`, for the link's own payment only and for 30 days after payment (`PaymentLinkReceiptWindow`). The portal receipt endpoints now also serve payments with no invoice.
- **Not yet.** Sending the receipt on the link's channel.

### 0.5 Increment 3e as built (2026-11-15)

- **Link with each rent notice.** When a rent notice is issued for a new period invoice, the renter receives a payment link with it (`invoice.created` → statement issued → link). The message announces the notice: number, amount due, due date (email subject and body, SMS / WhatsApp text). Imported invoices (`AutoGeneratePDF=false`), notices with nothing due and notices past their grace period get no link. Each notice sends at most one link (`payment_links.statement_id`, unique per tenant), so a replayed event sends nothing more. Best-effort: a failure is logged and the agency can send a link by hand.
- **Validity.** A notice link expires at the end of the grace period: the day after due date + grace days, 00:00 UTC. The grace days come from the lease's effective payment profile. At most 31 days after issuance and at least 24 hours. Example: notice on the 25th, due on the 1st, 5 grace days → valid through the 6th. Links sent by hand last 72 hours by default.
- **Channel.** The agency's preferred channel is tried first (WhatsApp by default), then the others the renter can be reached on; a link whose delivery fails is withdrawn before the next channel is tried.
- **Agency settings** (Configuration → Integrations → Payment links), registry knobs written through `PATCH /api/v1/settings/config` with a change reason: `payments.links.auto_send_with_notice` (default on), `payments.links.channel` (`whatsapp` | `sms` | `email`), `payments.links.manual_validity_hours` (24 to 336, default 72).
- **Lease card.** A link sent with a rent notice is tagged "With rent notice". Manual send and resend stay available; a new link replaces the current one.
- **Decided.** Only the agency can turn the automatic links off; there is no per-renter opt-out.
- **Not yet.** Live check of an automatic send on a real generated period: covered by unit and integration tests; the dev run only exercised the skip paths.

### 0.6 Increment 3f as built (2026-11-15)

- **Receipt to the renter.** When a payment made through a link completes and its receipt is first issued, the renter receives it on the link's channel (for a link created to copy, the agency's preferred channel), then the other channels the renter can be reached on. Email: the `payment_receipt_{en,fr}` template with the saved receipt PDF attached. SMS / WhatsApp: amount and receipt number; the PDF stays on the link page (30 days) and in the portal. Portal payments are not sent (the portal shows them). Best-effort and once: a replayed `payment.completed` never sends it again.
- **Email attachments.** The SMTP email service ignored `EmailRequest.Attachments`; messages with attachments are now sent as `multipart/mixed` (base64 parts). `SendLocalizedTemplatedEmailWithAttachments` is available through the `LocalizedAttachmentEmailSender` interface.
- **Lookup.** `GET` of a link by payment (`FindByPayment`, latest link for the payment).

## Problem

Today a renter can only pay an invoice from **inside the authenticated portal**
(`POST /api/v1/renters/me/payments`, persona-gated). This assumes the renter has
logged in. In practice many francophone renters will never install or log into
the app — they expect to receive a link by **SMS or WhatsApp**, tap it, pay on
the provider's hosted checkout (Wave / Orange Money), and be done. There is no
public, unauthenticated payment path today.

The good news: the existing mobile-money design is **redirect + webhook** and
settles **server-side**, so it is already the right architecture for an
out-of-band flow. What is missing is a way to (1) create a payment session for
an invoice *without* a renter session, (2) hand the renter a safe link, and (3)
render a minimal public landing page that kicks off the same gateway initiation.

## Goals

- A renter with **no app account / no login** can pay a specific invoice via a
  link delivered over SMS or WhatsApp.
- Settlement remains **webhook-driven and server-side** — the payment completes
  (invoice → paid, ledger, receipt) whether or not the renter ever opens the
  portal.
- **No new trust in the client**: the amount is always server-derived from the
  invoice; the link is single-use and expiring; no JWT / session is minted for
  the renter.
- Reuse the existing hardened pieces: `GatewayResolver`, the per-tenant signed
  webhook validator, the `payment.completed` fan-out (ledger + invoice
  application + receipt).

## Non-goals

- Replacing the authenticated portal flow (this is additive).
- A general-purpose "payment page builder". One link = one invoice.
- Storing card/PAN data (mobile-money only; no card rails here).

## Proposed design

### 1. Payment link (tokenized, single-use, expiring)

A new table, `financial.payment_links`:

| column        | notes                                                            |
| ------------- | --------------------------------------------------------------- |
| id            | uuid pk                                                          |
| tenant_id     | uuid, RLS `app.current_tenant()` + FORCE                        |
| invoice_id    | uuid, the target invoice (FK financial.invoices)                |
| token_hash    | text — **hash** of the opaque token (never store the raw token) |
| status        | `active` \| `used` \| `expired` \| `revoked`                    |
| expires_at    | timestamptz (default e.g. now()+72h, tenant-configurable)       |
| used_at       | timestamptz null                                                |
| created_by    | uuid, created_at / updated_at                                   |

The raw token is a high-entropy random string returned **once** at creation and
embedded in the link; only its hash is persisted (same posture as a password
reset link). Look-ups are by `token_hash`.

Link shape (public, no auth): `https://<app>/pay/<token>`.

### 2. Creating a link

Two entry points, same service (`PaymentLinkService.CreateForInvoice`):

- **Agency-initiated**: `POST /api/v1/invoices/:id/payment-link` (agency auth,
  `financial:create`) → returns `{ url, expires_at }`.
- **Automatic on invoice issue** (opt-in per tenant): when an invoice is issued
  (`invoice.created` / issue), generate a link and hand it to the delivery step
  below. Gated by a feature flag so it stays off until a tenant wants it.

Creation is idempotent per active invoice (reuse the live link if one exists and
is unexpired) to avoid minting many links for the same invoice.

### 3. Delivery (SMS / WhatsApp)

Reuse the existing **notification / messaging module**. Add a `payment_link`
notification template (FR + EN) rendered with the invoice period, amount, and
the link. Channels:

- **SMS** via the tenant's SMS provider (already used for other notifications).
- **WhatsApp** via a WhatsApp Business template message (new channel adapter;
  WhatsApp requires pre-approved templates — the message is a template with the
  link as a button/parameter).

Delivery is triggered by the create step (agency clicks "Send payment link", or
the automatic-on-issue flow), and is retried through the existing outbox so a
transient SMS/WhatsApp failure doesn't lose the link.

### 4. Public landing page + initiation

A new **public** route group (no JWT; added to the middleware allowlist,
rate-limited, and CSRF-exempt because it's GET + a POST that carries the token):

- `GET /pay/:token` → validate token (hash match, `active`, not expired) →
  render a minimal landing page showing invoice summary (property, period,
  **server-derived amount**) and the enabled providers (Wave / Orange Money) for
  the invoice's tenant (via the same `EnabledProviders` used by the portal).
- `POST /api/v1/public/payment-links/:token/initiate` (body: chosen provider,
  optional phone) → server re-validates the token, derives the amount from the
  invoice's outstanding balance, and calls the **same** gateway initiation the
  portal uses (via `GatewayResolver`) → returns `{ redirect_url }`.
- The renter is redirected to the provider's hosted checkout. On completion the
  provider calls the existing signed webhook → `payment.completed` fan-out
  settles the invoice, posts the ledger, and issues the receipt — exactly as the
  portal path does.
- `GET /pay/:token/return` → public result page (paid / pending / failed),
  reading payment status by the token's associated payment (no auth).

Mark the link `used` when a payment against it reaches `completed` (idempotent;
a link can be re-opened while still `active` if the renter abandoned checkout).

### 5. Security posture

- **Token**: high-entropy, hashed at rest, single active link per invoice,
  expiring, revocable; opening the link reveals only that one invoice's summary.
- **Amount**: always derived server-side from the invoice; the client never
  supplies it (same rule as `InitiateMyPayment`).
- **Rate limiting** on `/pay/*` and the public initiate endpoint (per-IP +
  per-token) to blunt enumeration/abuse; tokens are long enough that
  enumeration is infeasible, but rate-limit anyway.
- **Webhook**: unchanged — per-tenant signature validation already hardened.
- **PII**: the landing page shows minimal invoice context, no renter PII beyond
  what's needed to recognize the bill.
- **Tenant isolation**: the token resolves to exactly one tenant's invoice; all
  reads/writes run under that tenant's RLS context via a narrow
  `SECURITY DEFINER` lookup (`financial.lookup_payment_link_by_hash`) so the
  public request — which has no tenant GUC — can resolve the tenant before
  entering a tenant-scoped tx. (Follows the existing SD convention:
  `search_path = pg_catalog, financial`, and add it to the SD inventory.)

## Alternatives considered

- **Send the raw `wave_launch_url` directly** (no MAAGI landing page). Simpler,
  but: no invoice context for the renter, no provider choice, no branding, and
  the link would have to be created by initiating a gateway session up front
  (wasteful if the renter never pays / the session expires). A MAAGI landing
  page defers gateway initiation to the moment the renter chooses a provider.
- **Mint a scoped magic-link session** (real JWT for the renter). Heavier, opens
  the whole portal, and is more than the task needs — a per-invoice token is
  tighter and safer.

## Rollout

1. Table + `PaymentLinkService` + SD lookup (behind a feature flag, default off).
2. Public routes + landing/return pages (dev-first; smoke on the populated dev DB).
3. SMS delivery (reuse existing provider), then WhatsApp template channel.
4. Agency "Send payment link" button; then opt-in automatic-on-issue per tenant.
5. Enable per tenant via GHA variable, per-tenant opt-out.

## Open questions

- WhatsApp Business template approval + provider (Twilio / Meta Cloud API / the
  tenant's existing aggregator?).
- Default link TTL and whether it should track the invoice due date.
- Should an expired link auto-reissue on open, or require the agency to resend?
