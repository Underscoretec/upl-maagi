# PI-SPI Instant Payments (BCEAO) — Integration Proposal

> **Status: increment 1 (mock rail) implemented; increment 2 adapter built against a local fake server, waiting for sandbox access to confirm it (§12.2).** Builds on the shipped mobile-money seam: credential store, gateway resolver, webhook tenant resolution, settle-then-post, reconciliation. §12.1 lists what was built and where it differs from this plan. See the [index](README.md) for how this fits the earlier documents.

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-11-15 | Initial proposal: operating model, request-to-pay flow, mapping onto the shipped seam, credential shape, webhooks, renter and agency experience, increments, open questions. |
| 0.2 | 2026-11-15 | Generic credential columns approved. §7.1 describes how they fit the existing credential code: schema and CHECK constraint, sqlc, repository encryption, domain, field catalog, service, API, resolver, settings UI, tests. |
| 0.3 | 2026-11-15 | Increment 1 implemented (§12.1). PI-SPI is gated on the agency's ISO country. The alias is remembered in the browser for now; server-side storage moves to the out-of-band links work. |
| 0.4 | 2026-11-15 | Real adapter and "test connection" built against a local fake PI-SPI server; every API assumption isolated in one file; sandbox-day checklist (§12.2). PI-SPI is a default payment method in CI. |

## 1. Summary

PI-SPI is the BCEAO's interoperable instant-payment platform for the UEMOA. A business connects to it through its own bank or electronic-money issuer (EME), which exposes the PI-SPI **API Business** to it. With one integration, an agency can send a **request to pay** to a renter, who approves it from whichever participating bank or wallet app they use.

Recommendation: add PI-SPI as one more provider (`pispi`) behind the existing gateway resolver, using the same approach that worked for Wave and Orange: mock first, then the sandbox, then production. Each agency brings its own API Business credentials from its bank or EME, which is exactly the existing per-tenant model. The rest of the pipeline is reused unchanged: webhook tenant resolution by our payment reference, settle-then-post, the correlator, receipts and the reconciliation sweeper.

PI-SPI does not replace the Wave and Orange adapters on day one. It is the rail most likely to reach every renter with one integration, and it should be prioritized ahead of MTN/Moov adapters if the agencies' banks offer the API Business.

## 2. What PI-SPI is

Confirmed from the BCEAO developer portal and announcements (sources in §14):

- **Platform.** Interoperable instant payment across the eight UEMOA countries, in XOF, available 24/7. Launched by the BCEAO in September 2025, with more than 70 participants (banks, EMEs, microfinance institutions).
- **API Business.** The BCEAO approves ("homologue") each participant's API Business: sending and receiving payments, bulk requests, and real-time tracking. The list of approved participants is published by the BCEAO and updated as participants complete approval.
- **Access model.** A business never connects to the BCEAO directly. Its participant gives it:
  - OAuth2 client credentials (`client_credentials` grant) with scopes such as `demande_paiement.write`, `demande_paiement.read`, `paiement.write`, `compte.read`, `alias.read`, `alias.write`;
  - an API key sent as `x-api-key`;
  - in production, an mTLS client certificate (the token is bound to it). The sandbox offers a URL without mTLS.
- **Aliases.** Accounts are addressed by aliases from the central alias directory, not by account numbers. A business gets a `SHID` alias (a UUID) on its account through `POST /comptes/{numero}/alias`.
- **Request to pay.** `POST /demandes-paiements` with:
  - `txId`: our unique reference;
  - `payeurAlias` and `payeAlias`: the renter and the agency;
  - `montant`: whole XOF;
  - `motif`: the reason shown to the payer;
  - `categorie`;
  - `confirmation`.

  The request is created as `INITIE`. Read it back with `GET /demandes-paiements/{txId}`. Bulk requests use `/demandes-paiements-groupes`.
- **Statuses.**
  - `INITIE`, `ENVOYE`, `CONFIRME`: pending.
  - `IRREVOCABLE`: the only final success.
  - `REJETE`, `ANNULE`: failures, with a reason in `statutRaison`.
- **Webhooks.**
  - Registered with `POST /webhooks`.
  - Payload: `{ "data": [ { "evCode", "txId", "end2endId", … } ] }`, which can carry several events.
  - Signed with HMAC-SHA256 of the raw body in `X-Signature`; the secret is shown once, at registration.
- **Idempotency.** `txId` is unique per operation and reused on retries. Reason code `DU03`, or an HTTP 409, means PI-SPI already has that `txId`.
- **Errors.** RFC 7807 problem details.

Items marked "to confirm" in §13 come from third-party guides and must be checked on the sandbox before we rely on them.

## 3. Why it matters for MAAGI

- **One integration, every participant.** Today each operator needs its own adapter: Wave, Orange, then MTN and Moov. With PI-SPI a renter can pay from any participating bank or wallet. That includes the large wallets, once they are connected as participants.
- **Fits how agencies already bank.** The agency's bank or EME issues the credentials, and the money lands in the agency's account. MAAGI stays a software provider, not a payment intermediary, which is the operating model we already chose (BYO credentials).
- **No checkout page to host.** The renter approves the request inside their own banking or wallet app. That removes a redirect, and it works for renters who never open the portal (see §11, out-of-band).
- **A regulatory direction.** The BCEAO is positioning PI-SPI as the standard instant rail for the zone. One industry source dates that to 2026-09-30, which is not confirmed officially.

## 4. Operating model

| Actor | Role |
|-------|------|
| Agency (tenant) | Opens API Business access with its bank or EME, gets a `SHID` alias on its collection account, and enters its credentials in MAAGI. |
| Agency's bank or EME (participant) | Hosts the API Business, issues credentials and the mTLS certificate, and receives the funds. |
| Renter | Gives their PI-SPI alias once, then approves each request in their own app. |
| MAAGI | Creates requests to pay with the agency's credentials, tracks their status, and settles the payment in the ledger. |

Funds never pass through MAAGI. An agency without API Business access simply does not enable the provider; the other payment methods are unchanged.

## 5. Payment flow

```mermaid
sequenceDiagram
    participant R as Renter
    participant M as MAAGI
    participant P as Agency bank or EME (PI-SPI API Business)
    participant A as Renter bank or wallet app
    R->>M: Pay statement balance with PI-SPI (alias, amount)
    M->>M: Create Payment (pending), reference PAY_x
    M->>P: POST /demandes-paiements (txId = PAY_x)
    P-->>M: 201 INITIE
    M-->>R: Approve the request in your banking app
    P->>A: Request to pay
    R->>A: Approve
    P-->>M: Webhook (txId = PAY_x)
    M->>P: GET /demandes-paiements/PAY_x
    P-->>M: IRREVOCABLE
    M->>M: Complete payment, then ledger, invoices, receipt
    M-->>R: Paid, receipt shown
```

The webhook is only a cue to read the request back. The status that counts is the one MAAGI reads with the agency's credentials, so a forged or replayed webhook cannot complete a payment. This is stricter than the existing redirect providers, where the signed webhook is authoritative.

This is the push-and-poll archetype from the [provider flows](mobile-money-provider-flows.md) (§3, as for MTN), not the redirect archetype of Wave and Orange. `mock_momo` already emulates it.

## 6. Mapping onto the shipped seam

| Shipped piece | PI-SPI use | Change needed |
|---------------|------------|---------------|
| `PaymentProvider` enum | New value `pispi`. | Add the value and its display name. |
| `GatewayResolver` + `AdapterFactory` | `pispi` factory builds the adapter from the tenant's credentials; `MOMO_MOCK_PROVIDERS=pispi` selects the mock. | New factory, new mock adapter. |
| `PaymentGateway.ProcessPayment` | `POST /demandes-paiements` with `txId` = `Payment.PaymentReference`. Returns pending; no redirect URL. | New adapter. |
| `PaymentGateway.GetPaymentStatus` | `GET /demandes-paiements/{txId}`. A 404 right after creation counts as pending. | New adapter. |
| `PaymentGateway.ValidateWebhook` | HMAC-SHA256 of the raw body against `X-Signature` (accept an optional `sha256=` prefix, constant-time compare). | New adapter. |
| Webhook parser | One payload can hold several events. | Parser returns a list; the handler processes each `txId`. See §8. |
| Webhook tenant resolution | `txId` is our payment reference, so the existing SECURITY DEFINER lookup resolves the tenant. All 1,812 references on dev match the PI-SPI charset (`A-Z a-z 0-9 _ -`, 23 characters). | None. |
| Settle-then-post, correlator, receipts | `IRREVOCABLE` completes the payment exactly as a mobile-money completion does. | None. |
| Reconciliation sweeper | Re-reads pending PI-SPI payments every 15 minutes. That covers lost webhooks and requests the payer never answers. | None. Confirm PI-SPI's own expiry (§13) against the 24-hour cut-off. |
| Renter payment flow | New "approve in your banking app" waiting state instead of a redirect. | Portal change (§9). |

Status mapping:

| PI-SPI | `Payment` status |
|--------|------------------|
| `INITIE`, `ENVOYE`, `CONFIRME`, or 404 on read | `processing` |
| `IRREVOCABLE` | `completed` |
| `REJETE` | `failed`, with `statutRaison` as the failure code |
| `ANNULE` | `cancelled` |
| No final status after the sweeper's maximum age | `expired` |

Amounts: `montant` is whole XOF. The adapter converts from `Money` using the currency's own minor-unit exponent (0 for XOF), never a hard-coded factor, and refuses any currency other than XOF.

## 7. Credentials: the shape PI-SPI forces

The credential row has a merchant id, a base URL, and three encrypted secrets: API key, secret key and webhook secret. PI-SPI needs more:

| PI-SPI item | Secret? | Stored as |
|-------------|---------|-----------|
| API base URL | no | `base_url` |
| Agency `SHID` alias (payee) | no | `merchant_id` |
| Token URL, participant code (path prefix on some deployments), OAuth2 `client_id` | no | `settings` |
| OAuth2 `client_secret` | yes | `secret_key` |
| `x-api-key` | yes | `api_key` |
| Webhook HMAC secret | yes | `webhook_secret` |
| mTLS client certificate and private key (production) | yes | `encrypted_extra_secrets` |

**Decision (approved 2026-11-15):** add two generic columns usable by every provider. Settings hold non-secret values; extra secrets hold anything beyond the three fixed ones. This also settles the open question in [provider flows](mobile-money-provider-flows.md) §8. The existing five fields stay as they are, so Wave, Orange and the mocks are unaffected.

### 7.1 How the columns fit the existing credential code

Checked against the code on 2026-11-15.

**Schema.** A new migration on `financial.payment_provider_credentials`, additive and runnable by `migration_role`:
- `settings JSONB NOT NULL DEFAULT '{}'`;
- `encrypted_extra_secrets BYTEA`, named like the existing `encrypted_*` columns. It holds a JSON object `{key: value}` encrypted as one envelope.
- The provider CHECK constraint (`payment_provider_credentials_provider_check`) only allows `orange_money`, `wave`, `mtn_momo` and `mock_momo`. It is dropped and re-added with `pispi`.

Unchanged: RLS (`tenant_isolation`, forced), the unique key `(tenant_id, provider, environment)`, the table grants (new columns inherit them), and the SECURITY DEFINER webhook lookups, which read `financial.payments`, not this table. The RLS inventory needs no change.

**sqlc.**
- `internal/infrastructure/database/sqlc/schema.sql` gets the same columns and constraint.
- In `queries/payment_provider_credential.sql`, `GetEnabled` and `List` use `SELECT *`, so they pick up the columns on regeneration.
- `UpsertProviderCredential` gains two parameters in its insert list and its `ON CONFLICT … DO UPDATE` list.

**Repository** (`payment_provider_credential_repository.go`).
- On write: marshal the extra-secrets map to JSON, then encrypt it with the same `FieldEncryptor.EncryptToBytes` call used for the three existing secrets. An empty map is stored as NULL.
- On read: `DecryptFromBytes`, then unmarshal. NULL reads as an empty map, the same way an empty column decrypts to "" today.
- Settings are plain JSONB, marshalled and unmarshalled directly.
- Everything stays inside `RunInTenantTx`.

**Domain** (`PaymentProviderCredential`).
- New fields: `Settings map[string]string` and `ExtraSecrets map[string]string`.
- New method `SetExtraSecrets`, mirroring `SetSecrets`. It sets `RotatedAt` when a value changes.
- `IsValidPaymentProvider` and the provider constants gain `pispi`, kept in step with the CHECK constraint, as the code comment there already requires.

**Provider field catalog** (new, in the domain).
- A platform-defined list per provider of the extra fields it accepts. Each entry has:
  - a key;
  - a kind: text, URL or PEM;
  - whether it is secret;
  - whether it is required to enable the provider;
  - the environments it applies to (the certificate is live only).
- The service rejects keys a provider does not declare (`invalid_provider_setting`) and refuses to enable a provider with a required field missing (`provider_setting_required`).
- Wave, Orange and the mocks declare no extra fields.

**Service** (`PaymentProviderCredentialService.Upsert`).
- An extra secret left empty keeps its stored value, the existing rule for the three secrets.
- A new `clear_extra_secrets` list removes one explicitly, for example a certificate being replaced by nothing.
- `SupportedGateways(country)` already has the per-country hook. `pispi` is offered only for the eight UEMOA countries (BJ, BF, CI, GW, ML, NE, SN, TG); the other providers keep today's behaviour.

**API** (`/api/v1/settings/payment-gateways`, existing routes and permissions; no new route).
- PUT and PATCH accept `settings` and `extra_secrets` objects.
- Responses add `settings` and `extra_secrets_masked`, each value masked with the existing `maskSecret`. A secret is never returned in clear.
- `GET /available` keeps its `providers` list and adds `fields`: the field catalog per provider, with keys and kinds but no labels. The frontend localizes labels from `paymentGateways.fields.<key>`, following the rule that the backend returns codes.

**Resolver.**
- `ProviderConfig` gains `Settings` and `ExtraSecrets`, and `GatewayResolver.For` copies them from the credential.
- Existing factories ignore them, so no adapter changes.

**Settings UI** (`PaymentGatewaySettings.vue`).
- The form keeps its fixed fields.
- Below them it renders the selected provider's extra fields from `fields`: a text input, a URL input, or a text area for PEM.
- Secret fields show the masked value and are left empty to keep it, as the existing secret inputs do.

**Tests.** There is no test for the credential repository today. Increment 1 adds:
- an integration test: encrypt and decrypt round trip including extra secrets, NULL handling, RLS isolation between tenants, and the CHECK constraint accepting `pispi`;
- unit tests: the field catalog validation, and the keep, replace and clear rules for extra secrets.

The adapter caches the OAuth2 token per tenant until shortly before `expires_in`. In production it builds one HTTP client per tenant carrying the client certificate from the extra secrets.

## 8. Webhooks

- **Registration.** One endpoint for all agencies: `POST /api/v1/payments/webhooks/pispi`. "Test connection" (§10) registers it with `POST /webhooks` using the tenant's credentials and stores the returned secret as the webhook secret. If a participant only accepts registration out of band, the agency pastes the secret instead.
- **Handling.**
  1. Parse the `data` list.
  2. For each event, resolve the tenant from `txId`.
  3. Load that tenant's gateway and verify `X-Signature` against the raw body once per tenant.
  4. Re-read the request with `GET /demandes-paiements/{txId}`, then apply the status.

  Events whose `txId` is unknown are logged and acknowledged, so the participant does not retry them forever.
- **Parser change.** The `WebhookParser` interface returns one result today. Add a list-returning variant for batch providers; single-event providers keep the current one.

## 9. Renter experience

- **Choosing PI-SPI.** The portal lists PI-SPI among the agency's enabled payment methods, as "Instant payment (PI-SPI)", with the statement balance and editable amount already shipped.
- **Alias.** The first time, the renter enters the alias their bank or wallet gave them, and can change it on any payment. Increment 1 remembers it in the browser; storing it on the renter's record on the server comes with the out-of-band links, where the renter may open the link on another phone. Validation follows the alias types PI-SPI accepts from payers (§13). An account number is refused with a clear message.
- **Waiting.** After the request is sent, the portal shows "Approve the request in your banking app", with the amount, the agency name and the reason. It polls the payment, as the current return page does. Pushing the update over SSE is a possible improvement, not a requirement.
- **Outcome.** The renter sees one of: paid, then the receipt; declined; expired, with "Send a new request". Messages are localized from codes returned by the backend.

## 10. Agency experience

- **Settings.** Configuration → Integrations gets a "PI-SPI" provider card. Fields: environment, base URL, participant code, client id, client secret, API key, payee alias, and the production certificate and key.
- **"Test connection".** Fetch a token, read the payee account with `GET /comptes/{numero}` (a permission check, not a balance display), and register the webhook. This is also the first "test connection" for any provider, an open item in the [index](README.md).
- **Payments list.** PI-SPI payments appear like any other, with the PI-SPI end-to-end id stored as the external reference for support with the bank.

## 11. Relation to the other proposals

- **Out-of-band links.** Renters who never sign in must be able to pay from a secure link (SMS, WhatsApp or email), a confirmed requirement; see [out-of-band links](mobile-money-out-of-band-payment-links.md) §0. For PI-SPI the link is how a renter gives their alias the first time; after that, a request to pay can reach them in their banking app directly.
- **Bulk requests and rent notices.** `/demandes-paiements-groupes` could send every renter's request to pay when rent notices go out. That is a natural later increment on top of the rent notice run, not part of the first delivery.
- **Payouts.** `POST /paiements-envoyes` (push payment) could later pay owners and refund overpayments. It is out of scope here: it moves agency funds and needs approval rules and balance checks.

## 12. Increments

| # | Increment | Content | Done when |
|---|-----------|---------|-----------|
| 1 (done) | Mock rail | `pispi` provider value, `settings` and `encrypted_extra_secrets` columns with the field catalog (§7.1), mock adapter (request to pay, batch signed webhook, read back), batch parser, renter alias entry and waiting state, agency settings card. | A live spec pays a statement through the mock end to end, and the portal updates without a reload. |
| 2 (built, unconfirmed) | Sandbox | Real adapter against the BCEAO sandbox (no mTLS): token cache, request to pay, read back, webhook registration and verification, "test connection". Confirm every §13 item and update this document. | One request reaches `IRREVOCABLE` on the sandbox and settles the ledger on dev. |
| 3 | Production | mTLS client per tenant, onboarding runbook for agencies (what to ask their bank for), public webhook reachability, monitoring of pending requests. | A pilot agency collects one real payment. |
| Later | Bulk and payouts | Bulk requests with rent notices; owner payouts and refunds through push payments. | Separate proposals. |

Increment 2 needs sandbox access, which the developer portal provides. The agency has received sandbox credentials (2026-11-15); they are entered in Configuration → Integrations once the sandbox adapter exists.

### 12.1 Increment 1 as built (2026-11-15)

- **Credentials.** Migration `20261115095129_payment_provider_credentials_pispi_settings.sql` adds `settings` and `encrypted_extra_secrets` and lets the provider CHECK constraint accept `pispi`. The field catalog lives in `domain/payment_provider_fields.go`. A new integration suite (`internal/shared/integration_tests/payment_credentials`) covers the encryption round trip, empty values, tenant isolation and the constraint; the repository had no test before.
- **Country.** Gateways are offered by the agency's ISO country (`tenant.organizations.country`, e.g. `CI`), not by the regulatory profile, which is regional (`west_africa`). PI-SPI is offered in the eight UEMOA countries, and to agencies whose country is not recorded yet (as every gateway is today).
- **Adapter.** `PISPIAdapterFactory` builds the mock when `MOMO_MOCK_PROVIDERS` includes `pispi`, and refuses otherwise until the sandbox adapter exists. The mock keeps request state in memory and serves a dev-only banking-app page at `/pispi-app/<txId>`.
- **Webhooks.** A batch parser interface; every PI-SPI event is processed after the signature check, by reading the request back. An event for an unknown `txId` is acknowledged. A payment already final is left as it is. The payment's external reference stays the `txId`, which the read-back and the reconciliation sweeper use. The webhook code moved to `payment_service_webhook.go` to keep `payment_service.go` under the file-size limit.
- **Renter.** `POST /renters/me/payments` takes `payer_alias` for PI-SPI (a `SHID` or a phone-number alias; account numbers are refused with `PISPI_ALIAS_INVALID`). The portal asks for the alias instead of the phone number and shows "Approve the request in your banking app" while the status page polls.
- **Agency settings.** The settings screen renders each provider's extra fields from the catalog. Credential errors now carry their code, so the screen shows localized messages (it always showed the generic one before).
- **Not done.** "Test connection" and webhook registration need the real API (increment 2). PI-SPI is not in the payment-method catalog, so agents cannot record a PI-SPI payment by hand; that is a separate decision.

### 12.2 Increment 2 as built, before sandbox access (2026-11-15)

The bank confirmed sandbox access is pending and no API reference is available, so the real adapter was built against what the guides say, with every assumption in one place:

- `gateways/pispi_contract.go` holds the paths, scopes, header name, request category, duplicate code and body field names.
- `gateways/pispi_client.go`: OAuth2 client credentials with a token cached across requests (refreshed a minute before expiry, dropped on a 401), `x-api-key` on every call, the participant code as a path prefix when set, mTLS from the stored certificate in live, RFC 7807 errors.
- `gateways/pispi_gateway.go`: request to pay (a retry with the same `txId` is accepted), read-back (404 = not visible yet = processing), webhook signature, amounts converted with the currency's own exponent.
- **Test connection** (`PATCH /settings/payment-gateways/{provider}` with `action: test_connection`, also a button per gateway in the settings screen) runs three read-only steps: get a token; list webhooks (`GET /webhooks`) to prove the API key, participant path and token; check the payee alias is a SHID. Failures are reported per step: invalid credentials (401), missing permission (403), address not found (404), unreachable.
- `gateways/pispi_gateway_test.go` runs the adapter against a local fake PI-SPI server that encodes the same assumptions.
- `token_url` is now required: the guides give no default token endpoint.

**Sandbox-day checklist.** With the agency's sandbox credentials saved in Configuration → Integrations → PI-SPI (never pasted in chat):
1. Run "Test connection". Each failing step names what to change in the contract file: token URL and scopes (step 1); base URL, participant prefix and API key header (step 2).
2. Send one request to pay of a small amount to a test payer alias. Confirm the body field names, the category value, the creation answer and the status names on read-back.
3. Register the webhook and confirm the payload, the `evCode` values, the signature header and the retry behaviour.
4. Resend the same `txId` and confirm how a duplicate is reported (409, `DU03`, or both).
5. Leave a request unanswered and record when it expires.
6. Update the contract file and the fake server together, then this section and §13.

## 13. Open questions (to confirm on the sandbox or with a participant)

1. Which alias types a payer can use (`SHID` only, or also a phone-number alias), and how renters find theirs.
2. Request expiry when `dateLimitePaiement` is not sent, and which `categorie` value fits rent collection (the guides use `500` for in-person).
3. Maximum `txId` length, so our 23-character reference stays valid.
4. The full list of webhook `evCode` values, and the retry policy when we answer with an error.
5. Whether the participant code is part of the path on every participant's deployment.
6. Fees, if any, charged by the agency's participant, and who bears them (same open item as the other providers).
7. Which banks and EMEs used by our pilot agencies have an approved API Business, and their onboarding lead time.
8. One unverified project note claims QR codes are not allowed for online payments; this does not affect request to pay, but should be checked before any QR work.

## 14. Sources

- BCEAO developer portal, API Business sandbox: <https://developer.pispi.bceao.int/home> (guides: request-to-pay overview, bulk requests, security, alias management).
- BCEAO press release, approval of the API Business: <https://www.bceao.int/fr/communique-presse/homologation-des-api-business-de-la-plateforme-interoperable-du-systeme-de>
- Developer guide (third party): <https://cyrilleadjalala.com/en/blog/pi-spi-guide-developpeur>
- Integration notes (third party): <https://absitech.dev/blog/pi-spi-integration-paiement-application>
- Community SDKs (not official): <https://github.com/lomiafrica/pi-spi-sdk>, <https://github.com/Olakouns/pi-spi-client-sdk>
