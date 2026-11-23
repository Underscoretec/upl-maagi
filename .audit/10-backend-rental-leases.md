# Phase 1 — backend slice: rental-leases (prefix RLEA-)

## Status: complete

Commit audited: `4a1761f32` (main). Static audit only — nothing was run.

## 1. Scope covered

- Routes: `internal/modules/rental/presentation/routes/rental_routes.go` (leases, lease parties, amendments, transfers, auto-renewal opt-out, renters, renter identity, renter invitations, prospects, proformas), `renter_portal_routes.go` (legacy middleware **B**), public deprecated `/api/v1/rental/invitations/*` (`cmd/api/bootstrap/modules/rental.go:859-874`) and the canonical `/api/v1/invitations/accept` renter fallback (`user/interfaces/http/handlers/team_invitation_handler.go:363-376`).
- Middleware path traced: `auth/interfaces/http/middleware/auth_middleware.go` (A: `RequireAuth`, `RequirePermission`), `shared/presentation/middleware/auth.go` (B), `tenant_context.go`, `data_access.go` (persona default-deny), `shared/authz/persona/{persona.go,routes.yaml,model.conf}`.
- Handlers: `lease_handler*.go`, `lease_amendment_handler.go`, `lease_transfer_handler.go`, `lease_auto_renewal_handler.go`, `prospect_handler.go`, `prospect_proforma_handler.go`, `renter_handler*.go`, `renter_identity_handler.go`, `renter_portal_handler.go`.
- Services/domain: `lease_lifecycle.go`, `lease_crud.go`, `lease_service.go`, `lease_parties.go`, `lease_amendment_service.go`, `lease_transfer_service.go`, `lease_auto_renewal_service.go`, `prospect_proforma_service.go`, `renter_invitation_service.go`, `renter_sensitive_data_service.go`, `renter_service.go`; `domain/lease.go`, `lease_status.go`, `lease_amendment.go`, `prospect_proforma.go`, `renter.go`.
- Repos: `renter_portal_repo*.go`, `lease_pgx_writer.go`; user repo `FindByEmailGlobal` (cross-module, needed for invitations).
- Events: `infrastructure/events/rental_event_handlers.go`, `event_publisher.go`, `application/handlers/renter_status_event_handler.go`, rental `RegisterEventHandlers` (`bootstrap/modules/rental.go:1020`), property event producers, Temporal `internal/workflows/lease/activation.go`, `bootstrap/modules/temporal.go:196-210`.
- Role templates: `configs/roles/real-estate-professional.yaml`.

Skipped (other slice `rental-ops`): rent payments, reminders, settlements, moves, bulk import, documentgen. Vetting sub-handlers (credit/background/employment/reference checks) only skimmed. gRPC rental service not reviewed (Phase 2, L9). Proforma migration SQL not re-read line by line beyond the permission grant.

## 2. Summary

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| RLEA-01 | Critical | Invitations / Auth | Renter-invitation accept issues tokens for any existing account matching the renter's (staff-editable) email, without its password | Confirmed (same tenant); Needs verification (cross-tenant) |
| RLEA-02 | High | AuthZ | Lease lifecycle, bulk status, parties, amendments, transfers, prospects and proforma actions are auth-only; read-only staff roles can mutate them, and ungated aliases bypass the gated PATCH | Confirmed |
| RLEA-03 | High | AuthZ / PII | `PUT /renters/:id/identity` has no permission check — any staff can overwrite passport / national ID | Confirmed |
| RLEA-04 | High | IDOR | Renter portal `documents/:id/download?type=invoice` is not scoped to the calling renter | Confirmed |
| RLEA-05 | High | State machine | `POST /leases/:id/transition` (the UI path) skips activation/termination side effects; `renew` marks a lease renewed with no successor | Confirmed |
| RLEA-06 | High | State machine | `RenewLease` ignores `Lease.Renew`'s error and swaps its arguments → renews terminated/cancelled/non-renewable leases, creating a duplicate lease and schedule | Confirmed |
| RLEA-07 | High | Money / State | `PATCH /leases/:id` rewrites rent (incl. negative/zero), currency, renter, unit, dates on active leases; recalculates pending payments; amendments apply immediately | Confirmed |
| RLEA-08 | Medium | AuthZ / Business control | `leases:approve_terms` only guards the proforma path; terms can be changed after approval or approval skipped entirely | Confirmed |
| RLEA-09 | Medium | Events | Lease termination never publishes `rental.lease.terminated`; renter demotion is dead; termination steps are not transactional | Confirmed |
| RLEA-10 | Medium | Events | Rental's property-event handlers are never constructed; property module never publishes status/ownership events; names differ three ways | Confirmed |
| RLEA-11 | Medium | Tenant integrity | Lease/party/transfer renter, unit, property IDs from the body are not checked against the tenant; FK checks bypass RLS | Likely |
| RLEA-12 | Medium | Concurrency | No optimistic locking or row locks on lease updates; concurrent transitions lose updates | Confirmed |
| RLEA-13 | Medium | AuthZ | Full-identity access uses a hard-coded role-name allowlist (agency_owner excluded; permission catalog ignored); identity edits keep "verified" status | Confirmed |
| RLEA-14 | Medium | Storage | Renter portal pre-signs `contract_url` / `pdf_path` with no tenant-prefix check; `contract_url` is staff-writable | Needs verification |
| RLEA-15 | Medium | Broken flow | `GET /renters/:id/invoices` reads `c.Param("renter_id")` on an `:id` route → always 400; role allowlist also wrong | Confirmed |
| RLEA-16 | Medium | Auth / Sessions | Neither middleware A nor B checks session revocation; 24 h access tokens survive logout/deactivation (corrects map §2) | Confirmed |
| RLEA-17 | Low | Broken flow | Lease auto-renewal is never invoked by any job; bulk terminate without a date always fails | Confirmed |
| RLEA-18 | Low | Money | Money sums ignore component currency; no rent/deposit/fee currency equality check | Confirmed |
| RLEA-19 | Low | Invitations | Invitation token stored in plaintext; accept errors returned raw; validate→accept not atomic | Confirmed |
| RLEA-20 | Low | Errors | Systematic `err.Error()` in response `details` (≈68 sites in rental handlers) | Confirmed |
| RLEA-21 | Info | AuthZ | Persona default-deny effectively confines renter/owner/vendor tokens to `/renters/me*` etc. | Confirmed |
| RLEA-22 | Info | Events / Temporal | ActivationWorkflow is idempotent (deterministic ID); PortalInviteEventHandler never registered; dead `AcceptRenterInvitation` (user_id from body) | Confirmed |

Counts: Critical 1 · High 6 · Medium 9 · Low 4 · Info 2.

## 3. Findings

### RLEA-01 | Critical | Invitations / Auth | Renter-invitation accept issues tokens for any existing account matching the renter's (staff-editable) email, without its password
**Evidence:** `internal/modules/rental/presentation/handlers/renter_handler_invitations.go:370-386,464`
```go
if existing, findErr := h.userRepo.FindByEmailGlobal(txCtx, email); findErr == nil && existing != nil {
    user = existing                       // no password check
} else { ... NewUserWithRole(email, password, ...) }
... AcceptInvitation(txCtx, {Token, UserID: user.GetID(), ...})
accessToken, refreshToken, err := h.authService.GenerateTokens(user)   // :464
```
Same flow on the canonical endpoint: `team_invitation_handler.go:367-375` (`PublicAcceptToken` → `respondWithTokens(c, user, …)`). `details.Email` is the renter's **current** email (`renter_invitation_service.go:273-276`), and editing the email does not reset a pending token (`domain/renter.go:206,248`; `renter_service.go:560-616` checks duplicates only among renters, not users). The token is 256-bit random and `json:"-"`, but it is emailed to whatever address the renter had when the invite was sent.
**Impact:** Any staff user with `renters:create` + `renters:write` (leasing_agent, property_agent, agency_staff, property_manager, agency_manager…) can: create a renter with their own mailbox, `POST /renters/:id/invite` (auth-only), receive the token, `PATCH /renters/:id` the email to the agency owner's (or any colleague's) email, then call the public accept with any password → receives a valid access + refresh token **for the owner's account** (its tenant and all its roles). `FindByEmailGlobal` resolves the user through the SECURITY DEFINER `identity.find_user_tenant_ids_by_email` (all tenants, active users), then reads the row via `InTenantTx`, which enlists in the caller's tenant-A transaction (`pgx_tx_context.go:84-104`), so with RLS enforced the cross-tenant case falls back to creating a new tenant-A user. If RLS is not effective on `identity.users` (empty `executionRole`, a login role with BYPASSRLS, or no FORCE), an agency self-registered via public `POST /tenants/register` can take over **any** account, including `sysadmin@maagi.com`.
**Confidence:** Confirmed for same-tenant takeover (full path traced). Cross-tenant: Needs verification (runtime check that `identity.users` RLS applies under the pilot pool's `SET LOCAL ROLE` in each environment).
**Suggested direction:** Never issue tokens for a pre-existing account from an invitation token: require that user to authenticate (login/OTP) and confirm the link, or bind the token to the email it was sent to and invalidate it whenever the renter's email changes.

### RLEA-02 | High | AuthZ | Lease lifecycle, bulk status, parties, amendments, transfers, prospects and proforma actions are auth-only; read-only staff roles can mutate them, and ungated aliases bypass the gated PATCH
**Evidence:** `rental_routes.go:112-185` (`/transition`, `/sign`, `/activate`, `/terminate`, `/cancel`, `/renew`, `/bulk/status`, `/parties*`, `/amendments*` incl. `/approve`, `/transfers*` incl. `/approve`, `/opt-out-renewal`), `:274-285` (`/employment`, `/financial`, `/references`, `/documents`, `/verify`, `/reject`), `:333-348` (`/invite`, identity), `:359-387` (all prospect routes except `PATCH /proforma/versions/:version`). Handlers (`lease_handler_lifecycle.go:122-791`, `lease_amendment_handler.go`, `lease_transfer_handler.go`, `prospect_handler.go`, `prospect_proforma_handler.go:89-149`) and services (`lease_lifecycle.go`, `lease_amendment_service.go:199`, `lease_transfer_service.go:191`) contain no permission/role check. Contrast: `PATCH /leases/:id` (same actions via `{action}`) requires `leases:write` (`:108`) and `PATCH /renters/:id {action:verify}` requires `renters:write` (`:267`), so the deprecated POST aliases are an ungated route to the same operations.
**Impact:** Role templates give `maintenance_coordinator`, `finance_manager`, `collections_agent`, `accountant` only `leases:read`/`renters:read` (`real-estate-professional.yaml:300-301,337-338,537-538,560-561`), yet they can activate, terminate, cancel, renew or reopen leases, bulk-terminate the portfolio, approve their own rent amendments and lease transfers (change the renter of an active lease), add/remove lease parties, convert/approve/reject prospects, issue/accept/withdraw proformas, send portal invitations (the enabler for RLEA-01). DataAccessMiddleware does not restrict `finance_manager` either: it matches `"financial_manager"`/`"Financial Manager"`, not the template's `finance_manager`/`"Finance Manager"` (`data_access.go:135,286-291`). Renter/owner/vendor tokens are blocked by persona default-deny (RLEA-21); other tenants are blocked by `GetByIDWithTenant` + RLS.
**Confidence:** Confirmed.
**Suggested direction:** Gate every mutating route with `RequirePermission` (e.g. `leases:write`, `leases:approve`, `renters:write`, `prospects:*`), or remove the deprecated aliases; add maker-checker for amendment/transfer approval.

### RLEA-03 | High | AuthZ / PII | `PUT /renters/:id/identity` has no permission check — any staff can overwrite passport / national ID
**Evidence:** route `rental_routes.go:346` (auth-only); `renter_identity_handler.go:186-259` → `renter_sensitive_data_service.go:169-238` (`UpdateRenterIdentity` never calls `HasFullAccessPermission`, unlike Get/Verify/Reject at `:101,247,280`), then `SaveRenterProfileEntity`.
**Impact:** Any staff role in the tenant (incl. maintenance_coordinator, collections_agent, accountant) can replace a renter's encrypted identity numbers and ID dates; `id_verification_status` is left as it was, so a previously "verified" identity now vouches for attacker-supplied numbers (identity fraud / KYC bypass). The access is audited, but not prevented.
**Confidence:** Confirmed.
**Suggested direction:** Apply the same permission check as the read/verify paths (preferably a real permission such as `renters:identity_write`) and reset verification status when identity fields change.

### RLEA-04 | High | IDOR | Renter portal `documents/:id/download?type=invoice` is not scoped to the calling renter
**Evidence:** `renter_portal_repo_interactions.go:389-401`
```sql
SELECT d.pdf_path FROM documents.documents d
WHERE d.related_entity = CONCAT('invoice:', ?) AND d.tenant_id = ?
  AND d.document_type = 'invoice' ...
```
(the `receipt` and `lease_agreement` branches do join `l.renter_id = ?`, `:417-418,436-437`). The handler then pre-signs the path for 1 h (`renter_portal_handler.go:381-385`).
**Impact:** A renter who obtains another renter's invoice UUID (same agency) downloads that renter's invoice PDF (name, address, amounts, payment references). UUIDs are not guessable, which limits exploitation to leaked IDs (shared links, emails, logs).
**Confidence:** Confirmed (missing ownership predicate); exploitation needs a target invoice ID.
**Suggested direction:** Join the invoice to the renter (invoice.renter_id / lease.renter_id = caller) in the `invoice` branch, as the other branches do.

### RLEA-05 | High | State machine | `POST /leases/:id/transition` (the UI path) skips activation/termination side effects; `renew` marks a lease renewed with no successor
**Evidence:** `lease_lifecycle.go:508-587`; used by the UI (`frontend/maagi-ui/src/services/leaseApi.ts:873`, `composables/useWorkflow.ts:72`).
- `activate`: `activateLeaseWithGate` + `leaseRepo.Update` only — no `txWriter.ActivateLeaseWithEvent`, no `markUnitOccupied`, no `rental.lease.activated` outbox event (compare `ActivateLease` `:149-198`).
- `terminate`: no unit vacate, no cancellation of pending payments (compare `TerminateLease` `:201-256`).
- `renew` `:558-564`: `lease.Renew(userID, domain.NewID(), …)` → status `renewed` pointing at a random, never-created lease; no renewal lease, no schedule.
- `reopen` `:571-575`: sets `Status = draft` directly (cancelled → draft per `configs/reference/workflow_definitions.json`), without re-reserving the unit.
**Impact:** Leases activated from the UI never trigger renter promotion, the Temporal ActivationWorkflow (schedule ensure + portal invite) or unit occupancy; terminated leases leave units "rented" and pending rent payments open; "renewed" leases stop billing with no successor lease. Data drifts between rental, property and financial.
**Confidence:** Confirmed.
**Suggested direction:** Have `TransitionLease` dispatch to the same service methods (`ActivateLease`, `TerminateLease`, `RenewLease`, `CancelLease`) instead of calling domain methods directly.

### RLEA-06 | High | State machine | `RenewLease` ignores `Lease.Renew`'s error and swaps its arguments
**Evidence:** `lease_lifecycle.go:313-393`, line 354: `existingLease.Renew(newLease.ID, renewedBy, req.NewEndDate)` — signature is `Renew(renewedBy, newLeaseID, newEndDate) error` (`domain/lease.go:362`); return value discarded. The new lease is created (`:357`) and its payment schedule generated (`:366`) regardless; renewal linkage fields are not persisted (`lease_pgx_writer.go` has no renewed_* columns). Reached by `PATCH /leases/:id {action:renew}` and ungated `POST /leases/:id/renew`.
**Impact:** Renewing a terminated, cancelled, draft, non-renewable lease, or one whose new end date is before the current end, still creates a second lease for the same renter/property (no unit, no overlap check) with a full rent schedule → double billing. On success the old lease's `updated_by` is set to the new lease's ID (audit corruption). No `LeaseRenewed` event.
**Confidence:** Confirmed.
**Suggested direction:** Call `Renew` with the correct argument order before creating anything, abort on error, and do both writes and the schedule in one transaction.

### RLEA-07 | High | Money / State | `PATCH /leases/:id` rewrites rent, currency, renter, unit, dates on active leases; amendments apply immediately
**Evidence:** `lease_crud.go:570-660` — no status guard and no validation on `monthly_rent`/`security_deposit` (amount sign, currency), `renter_id` (`:587`), `property_id`, `unit_id`, `start_date`/`end_date` (only end > start). If financials change, `UpdatePendingAmounts` rewrites `amount_due` of pending payments (`:657`). Amendments: `lease_amendment_service.go:228-235` sets the new rent immediately (ignores `EffectiveDate`), does not recalc pending payments, accepts any currency (`domain/lease_amendment.go:177-183` checks only `> 0`), and the creator may approve their own amendment.
**Impact:** A `leases:write` user (leasing_agent, agency_staff…) can set rent to 0 or negative on an active lease (pending payments get negative `amount_due`), switch the currency (XOF→EUR, 1 unit = 1 minor unit mismatch), swap the renter (bypassing the transfer workflow) or move the lease to another unit, after invoices/receipts already exist. Already-issued invoices keep old figures; future ones use new figures; no audit trail of the financial change beyond `updated_by`.
**Confidence:** Confirmed.
**Suggested direction:** Restrict PATCH field edits to draft/pending leases (or to non-financial fields) and route rent/term changes on active leases through amendments with effective dates, currency checks and approval.

### RLEA-08 | Medium | AuthZ / Business control | `leases:approve_terms` only guards the proforma path
**Evidence:** `rental_routes.go:376` gates only `DecideProformaApproval`. `ActOnProforma` evaluates approval at `accept` against the draft lease's **live** terms (`prospect_proforma_service.go:235-241`); `SaveProformaTerms` locks terms (`:151-154`), but `PATCH /leases/:id` on the same draft lease is not locked (RLEA-07). `agreedProformaLease` returns `ok=false` when no proforma exists, so the legacy create-lease path skips approval (`:430-446`); `POST /leases` never evaluates approval (`lease_crud.go:17`, no approval code).
**Impact:** A leasing agent can (a) skip the proforma and create the lease with off-default terms, or (b) get terms approved and then edit rent/fees on the draft lease before conversion. The agency owner's approval control (migration `20261114124115_leases_approve_terms_permission.sql`) is advisory.
**Confidence:** Confirmed.
**Suggested direction:** Enforce the approval evaluation server-side wherever a lease is created or its draft terms change, and lock the draft lease once its proforma is issued/agreed.

### RLEA-09 | Medium | Events | Lease termination never publishes `rental.lease.terminated`; renter demotion is dead; termination is not transactional
**Evidence:** `RentalEventPublisher.PublishLeaseTerminated` (`infrastructure/events/event_publisher.go:76`) has no callers; `TerminateLease`/`CancelLease`/`RenewLease` end with `// TODO: Publish …` (`lease_lifecycle.go:254,309,371`). `RenterStatusEventHandler.HandleLeaseTerminated` subscribes to `rental.lease.terminated` (`renter_status_event_handler.go:344,364`). Lease update, unit vacate and payment cancellation are separate writes with errors ignored (`lease_lifecycle.go:213-252`).
**Impact:** Renters are never moved to former/inactive when their last lease ends; their portal role/access stays. A failure mid-termination leaves a terminated lease with an occupied unit or open payments.
**Confidence:** Confirmed.
**Suggested direction:** Publish the terminated (and renewed/cancelled) events through the outbox in the same transaction as the lease update, as `ActivateLease` does.

### RLEA-10 | Medium | Events | Rental's property-event handlers are never constructed; property module never publishes status/ownership events
**Evidence:** `RentalEventHandlers.RegisterEventHandlers` (`rental_event_handlers.go:236-276`, subscribes `property.status_changed` / `property.ownership_transferred`) is only reached via `IntegrationConfig` (`infrastructure/config/integration_config.go:76,249,260`), which nothing constructs. Property publishes nothing: domain events are typed `PropertyStatusChanged` / `PropertyOwnershipTransferred` (`property/domain/events.go:75,177`), added to the aggregate (`property.go:576,631,830`) but never drained; `PropertyServiceWithEvents` has no constructor callers. Streams/registrar declare `property.status-changed` / `property.ownership-transferred` (`nats_event_bus_streams.go:20,24`, `event_type_registrar.go:28,56`).
**Impact:** Business effect lost (by design of `RentalIntegrationService`, `integration_service.go:51-126`): active leases on a property marked `sold` are not terminated with 30-day notice; renters are not notified of an ownership change. Three different names for the same event across producer, streams and consumer. (Corrects map lead L11: the handlers do not merely miss events — they are never subscribed.)
**Confidence:** Confirmed.
**Suggested direction:** Decide whether these reactions are wanted; if yes, publish property events via the outbox under one canonical name and wire the consumer; if not, delete the dead integration code.

### RLEA-11 | Medium | Tenant integrity | Body-supplied renter/unit/property IDs are not checked against the tenant
**Evidence:** `PatchLease` assigns `property_id`/`unit_id`/`renter_id` as given (`lease_crud.go:581-589`); `CreateTransfer` takes `ToRenterID` from the body (`lease_transfer_service.go` ~`:83-97`) and `ApproveTransfer` writes it to the lease (`:222`); `AddLeaseParty` uses `req.RenterID` without lookup (`lease_parties.go:31-53`). FKs are id-only (`baseline_schema.sql:25581,25588` `fk_leases_renter`, `fk_leases_unit`), and PostgreSQL FK checks are not subject to RLS.
**Impact:** A lease in tenant A can reference tenant B's renter/unit/property (UUID must be known). Reads stay fenced by RLS, but cross-tenant links corrupt integrity (`ON DELETE SET NULL` from tenant B nulls tenant A's lease), break activation/termination (unit not found), and put foreign IDs in events.
**Confidence:** Likely (code path confirmed; RLS-vs-FK behaviour is standard PostgreSQL).
**Suggested direction:** Resolve every referenced ID through the tenant-scoped repository before assignment, or use composite `(tenant_id, id)` FKs.

### RLEA-12 | Medium | Concurrency | No optimistic locking or row locks on lease updates
**Evidence:** `lease_pgx_writer.go` update `WHERE id = $1 AND tenant_id = $29` with no version predicate; no `FOR UPDATE` in lease repos. All transitions are read-modify-write in the service.
**Impact:** Concurrent activate/terminate/cancel/PATCH lose updates (e.g. a termination overwritten by an activation that read the earlier state); double activation can double-occupy a unit and emit two activation events (Temporal dedups by workflow ID; the renter-status handler is naturally idempotent).
**Confidence:** Confirmed.
**Suggested direction:** Add a version column check (or `SELECT … FOR UPDATE`) on lease transitions.

### RLEA-13 | Medium | AuthZ | Full-identity access uses a hard-coded role-name allowlist
**Evidence:** `renter_sensitive_data_service.go:57-80` — allows `agency_admin`, `agency_manager`, `property_manager`, `leasing_agent` (+ names); **not** `agency_owner`/"Agency Owner"; custom roles and the permission catalog are ignored. Identity edits do not reset `id_verification_status` (`:213-225`).
**Impact:** The agency owner gets 403 on full identity, verify and reject (inconsistent with commit `215114a45` "agency owner has every admin right"); any future role needs a code change. See RLEA-03 for the unchecked write.
**Confidence:** Confirmed.
**Suggested direction:** Replace the allowlist with a permission check (`renters:identity_read` / `_write`) granted via role templates.

### RLEA-14 | Medium | Storage | Renter portal pre-signs stored paths with no tenant-prefix validation
**Evidence:** `renter_portal_handler.go:381-385` pre-signs `storagePath` from `l.contract_url` / `d.pdf_path` (`renter_portal_repo_interactions.go:425-440`); `FileStorageAdapter.GeneratePresignedURL` does no tenant check (`files/infrastructure/storage/file_storage_adapter.go:87-93`). `contract_url` is writable via `PATCH /leases/:id` and `signed_contract_url` on sign.
**Impact:** A staff user who knows another tenant's object key can store it as a lease's contract URL and download it through a renter account they control (e.g. one they invited for themselves). Exploitation needs the foreign key, which normally embeds tenant and random IDs.
**Confidence:** Needs verification (key format and whether the storage layer enforces tenant prefixes elsewhere — files slice).
**Suggested direction:** Validate that any key being pre-signed belongs to the caller's tenant prefix (`ValidateTenantAccess`) and stop accepting arbitrary contract URLs from clients.

### RLEA-15 | Medium | Broken flow | `GET /renters/:id/invoices` always returns 400
**Evidence:** route `rental_routes.go:309` is `/:id/invoices`; handler reads `c.Param("renter_id")` (`renter_handler_invoices.go:34`) → empty → "Renter ID is required". The role allowlist (`:111`) also omits agency_owner/agency_manager and compares a renter's `user_id` with `renter_id` (`:98-107`).
**Impact:** Renter-profile invoice tab never loads. If the param is fixed without fixing the allowlist, owners would see invoices filtered client-side only.
**Confidence:** Confirmed.
**Suggested direction:** Read `c.Param("id")` and replace the role allowlist with `RequirePermission` on the route.

### RLEA-16 | Medium | Auth / Sessions | Neither middleware checks session revocation
**Evidence:** A: `RequireAuth` → `AuthService.ValidateToken` → `AuthenticationService.ValidateToken` (`auth_service.go:67`, `authentication_service.go:481-497`) verifies the HMAC signature and expiry only. B: `shared/presentation/middleware/auth.go:52-71` same. `jwt_expiry: "24h"` (`configs/app/production.yaml:44`).
**Impact:** Logged-out, deactivated or demoted users (e.g. a renter whose access the agency revokes) keep API access, including the renter portal, for up to 24 h. Corrects map §2, which says only B lacks the session check.
**Confidence:** Confirmed.
**Suggested direction:** (auth slice) check a session/jti or token-version on each request, or shorten access-token lifetime.

### RLEA-17 | Low | Broken flow | Auto-renewal never runs; bulk terminate without a date always fails
**Evidence:** `LeaseAutoRenewalService.ProcessAutoRenewal` / `FindAutoRenewableLeases` (`lease_auto_renewal_service.go:86,129`) have no callers (only `OptOutRenewal` is routed). `BulkUpdateStatus` defaults `termDate := time.Now()` (`lease_lifecycle.go:424`), then `Lease.Terminate` rejects `terminationDate.Before(time.Now())` (`domain/lease.go:338`).
**Impact:** Leases flagged `auto_renewal` silently expire; bulk termination without an explicit future date fails every item.
**Confidence:** Confirmed.
**Suggested direction:** Schedule the auto-renewal sweep (River) or remove the flag; compare termination dates at day granularity in the agency time zone.

### RLEA-18 | Low | Money | Money sums ignore component currency
**Evidence:** `domain/lease.go:484-596` adds deposit, fees, amenity and legacy surcharges into a total in `MonthlyRent.Currency` without comparing currencies; `NewLease` validates sign only (`:215-221`). Money is otherwise int64 minor units; late fee uses basis points (`lease_terms.go:313`); auto-renewal increase uses integer BPS (`lease_auto_renewal_service.go:161`). No float money math found in this slice (floats only in renter quality score / income ratio).
**Impact:** A deposit or fee entered in another currency is silently summed into the rent currency.
**Confidence:** Confirmed.
**Suggested direction:** Reject mismatched currencies at lease create/patch and in the sum helpers.

### RLEA-19 | Low | Invitations | Token storage and accept hygiene
**Evidence:** Token = 32 random bytes hex, 7-day expiry (`renter_invitation_service.go:129,172-178`), stored plaintext in `rental.renters.invitation_token` (non-unique index `baseline_schema.sql:22082`) and looked up by `rental.lookup_invitation_tenant` (SECURITY DEFINER, `:1758-1767`, token-only, pending-only — no user-supplied IDs). Single use: token cleared on accept (`:313`) but validate→link is not atomic. Public accept returns `err.Error()` as the message (`renter_handler_invitations.go:459`).
**Impact:** A DB/backup reader can use pending tokens; raw DB errors reach anonymous callers.
**Confidence:** Confirmed.
**Suggested direction:** Store a hash of the token; return coded errors.

### RLEA-20 | Low | Errors | Systematic raw error text in responses
**Evidence:** `presentation.SendErrorResponse` copies `err.Error()` into `details` (`shared/presentation/errors.go:59-61`); ≈68 500-responses in `rental/presentation/handlers` pass the raw error (e.g. `lease_handler_lifecycle.go:204`, `renter_portal_handler.go:211`). Domain transition errors created with `fmt.Errorf` fall through to 500 (`ActivateLease` maps only sentinel errors).
**Impact:** SQL/constraint text and internal IDs leak; client errors reported as 500.
**Confidence:** Confirmed.
**Suggested direction:** (cross-cutting) log the error, return a code.

### RLEA-21 | Info | AuthZ | Persona default-deny confines external personas
**Evidence:** `data_access.go:186-200` + `persona/routes.yaml:10-36`: renter → `/renters/me*`, `/renter-statements/me*`, `/rental/invitations/*`, realtime SSE, files; owner → `/owners/me*`, notifications, files; vendor → no routes and cannot sign in (`persona.CanSignIn`, `authentication_service.go:510`). JWT carries both role names and slugs (`getUserRoles`, `:568-591`), all mapped. Applies to both middleware A and B routes in this slice. Portal handlers resolve the renter from the token's `user_id` (`renter_portal_handler.go:124-144`), and repos filter `l.renter_id = ? AND l.tenant_id = ?` — except RLEA-04.
**Caveats:** custom roles that are not named renter/owner/vendor are treated as staff; `/files/entity/*` grants are tenant-scoped, not persona-scoped (files slice).

### RLEA-22 | Info | Events / Temporal
- `ActivateLease` writes lease + unit + `rental.lease.activated` outbox row in one tx (`lease_lifecycle.go:163-170`); Temporal starter uses a deterministic workflow ID with `REJECT_DUPLICATE` (`internal/workflows/starter/consumer.go:252,283`) → idempotent; tenant comes from the outbox event.
- `PortalInviteEventHandler` is never registered: `register_routes.go:581` passes `nil` email service, so portal invites only come from the Temporal workflow (when Temporal is enabled).
- `AcceptRenterInvitation` (links any `user_id` from the body) is not routed — dead code; keep it unrouted or delete it.

## 4. AuthZ matrix

Legend: ✅ blocked · ❌ reachable · ⚠️ partial. "Owner"/"vendor"/"renter" = persona tokens of the same agency; "other-tenant" = staff token of another agency.

| Route group | Route-level gate | Handler/service check | Renter | Owner | Vendor | Read-only staff (maint./finance/collections/accountant) | Other tenant |
|---|---|---|---|---|---|---|---|
| `POST /leases` | `leases:create` (`rental_routes.go:99`) | — | ✅ persona | ✅ | ✅ | ✅ (no leases:create) | ✅ |
| `PATCH /leases/:id` (edits + actions) | `leases:write` (`:108`) | none on fields (RLEA-07) | ✅ | ✅ | ✅ | ✅ | ✅ |
| `POST /leases/:id/{transition,sign,activate,terminate,cancel,renew}`, `/bulk/status` | none (`:112-130`) | none | ✅ | ✅ | ✅ | ❌ | ✅ (`GetByIDWithTenant`) |
| `/leases/:id/parties*` | none (`:124-127`) | tenant compare (`lease_parties.go:21`) | ✅ | ✅ | ✅ | ❌ | ✅ (but RLEA-11) |
| `/leases/:id/amendments*` incl. approve | none (`:160-165`) | none; self-approval possible | ✅ | ✅ | ✅ | ❌ | ✅ |
| `/leases/:id/transfers*` incl. approve | none (`:179-185`) | none | ✅ | ✅ | ✅ | ❌ | ✅ (ToRenterID RLEA-11) |
| `GET /leases*`, export, stats | none | tenant predicate/RLS | ✅ | ✅ | ✅ | ✅ (has leases:read) | ✅ |
| `POST /renters`, `PUT/PATCH/DELETE /renters/:id` | `renters:create/write/delete` (`:256-268`) | — | ✅ | ✅ | ✅ | ✅ | ✅ |
| `/renters/:id/{employment,financial,preferences,rental-history,references,documents,verify,reject}` | none (`:274-285`) | none | ✅ | ✅ | ✅ | ❌ | ✅ |
| `/renters/:id/invite*` | none (`:333-339`) | none | ✅ | ✅ | ✅ | ❌ (RLEA-01 enabler) | ✅ |
| `GET /renters/:id/identity/full`, verify/reject | none (`:344-348`) | role allowlist (RLEA-13) | ✅ | ✅ | ✅ | ✅ (not in allowlist) | ✅ |
| `PUT /renters/:id/identity` | none (`:346`) | **none** (RLEA-03) | ✅ | ✅ | ✅ | ❌ | ✅ |
| `/renters/:id/account-statement*` | `agency_financials:view` (`:316-325`) | — | ✅ | ✅ | ✅ | ⚠️ per template | ✅ |
| `GET /renters/:id/invoices` | none | broken (RLEA-15) | ✅ | ✅ | ✅ | ✅ (always 400) | ✅ |
| `GET /renters/me/invoices` (A) | none | self-scoped via user_id | ✅ own only | ✅ | ✅ | n/a | ✅ |
| `/renters/me/*` portal (B) | none | user_id → renter; repo `renter_id` filter | ⚠️ RLEA-04 (invoice docs) | ✅ | ✅ | n/a (404) | ✅ |
| `/prospects*` (CRUD, transition, approve, convert, vetting) | none (`:359-387`) | none | ✅ | ✅ | ✅ | ❌ | ✅ |
| `/prospects/:id/proforma` PATCH, `/lease-terms` PUT | none (`:373-374`) | none | ✅ | ✅ | ✅ | ❌ | ✅ |
| `PATCH /prospects/:id/proforma/versions/:v` | `leases:approve_terms` (`:376`) | — | ✅ | ✅ | ✅ | ✅ | ✅ (bypass: RLEA-08) |
| `/rental/invitations/*`, `/invitations/accept` (public) | none | token | — | — | — | — | ❌ RLEA-01 (same tenant confirmed; cross-tenant depends on RLS) |

AuthZ verdict:
- **Renter token:** confined to `/renters/me*` by persona default-deny; reads only its own data except invoice PDFs by ID (RLEA-04); cannot touch leases, prospects or other renters' PII.
- **Owner token:** blocked from every rental route in this slice (persona grants only `/owners/me*`); no access to renter PII here.
- **Vendor token:** cannot sign in at all (no persona grants). The real intra-tenant exposure is **staff roles with read-only templates**, which can run every ungated lease/prospect/identity mutation (RLEA-02/03), plus same-tenant account takeover via invitations (RLEA-01). Other-tenant tokens are fenced by `GetByIDWithTenant` + RLS, except the FK-reference gap (RLEA-11).

## 5. Cross-module leads

- **auth/user:** invitation accept issuing tokens for existing users also exists in the canonical `team_invitation_handler.go:367-375`; check the team-invitation path for the same pattern. `identity.find_user_tenant_ids_by_email` is callable by the app role for any email (enumeration across tenants).
- **auth:** neither A nor B checks sessions (RLEA-16); B falls back to a hard-coded JWT secret when `JWT_SECRET` is unset and env is empty/development (map L2) — forged tokens would reach the renter portal for any user/tenant.
- **tenant-dbcontext:** `DataAccessMiddleware.isFinancialManager`/`isPropertyManager`/`isPropertyOwner` match names/slugs that differ from the professional template (`finance_manager`, "Finance Manager", `property_owner`) → those path restrictions never apply.
- **tenant settings:** `approvals.lease_terms.mode` and workflow overrides (`reopenable_states`) are tenant settings written via auth-only routes (map L4) — a staff user can disable term approval or make `terminated` reopenable.
- **files:** `GeneratePresignedURL` has no tenant-prefix validation (RLEA-14); persona grant `/files/entity/*` is tenant-scoped, not persona-scoped.
- **property:** domain events are accumulated on the aggregate but never published; `PropertyServiceWithEvents` is dead code (RLEA-10).
- **rental-ops:** termination/renewal/cancel leave rent_payments and unit state inconsistent (RLEA-05/06/09); `UpdatePendingAmounts` accepts negative totals.
- **gRPC (L9):** check whether the rental gRPC service exposes lease transitions without the REST gates.

## 6. Doc vs code mismatches

1. Map §2 says middleware A has a session lookup and only B lacks it; in code both validate signature/expiry only (RLEA-16).
2. Map L11: the rental property handlers are not just mis-named; they are never constructed or subscribed, and the property module emits `PropertyStatusChanged`/`PropertyOwnershipTransferred` — a third name (RLEA-10).
3. `lease_lifecycle.go` docstring says `TransitionLease` keeps "domain events and business-rule enforcement consistent" with the per-action methods; it does not (RLEA-05).
4. `PatchLease` docstring: "Status transitions are NOT handled here — callers must use the per-action endpoints"; the handler does dispatch actions via `dispatchLeaseTransition`, and field edits have no status guard.
5. `rental_routes.go:303-305` says `/renters/me/invoices` is "allowlisted for renters" — true, via `persona/routes.yaml`, not via the route.
6. Swagger for `GET /renters/{renter_id}/invoices` documents a `renter_id` param while the route uses `:id` (RLEA-15).
7. `ProspectService.DecideProformaApproval` says "The caller enforces the permission" — only for that one route (RLEA-08).

## 7. Not verified statically

- Whether RLS on `identity.users` actually applies inside the pilot-pool tenant transaction in each environment (empty `executionRole`, login-role BYPASSRLS, FORCE) — decides whether RLEA-01 is cross-tenant (incl. platform admin).
- Object-key format in Garage/S3 and whether any layer enforces tenant prefixes before pre-signing (RLEA-14).
- Whether Temporal is enabled in staging/production (affects portal invites after activation).
- Exact role assignments in live DB catalogs (`config.role_template_*`) vs the YAML used here.
- gRPC rental lease operations (out of slice).
