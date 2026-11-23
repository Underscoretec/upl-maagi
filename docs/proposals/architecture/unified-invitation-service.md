# Unified Invitation Service

**Status:** Proposal · 2026-10-25
**Scope:** Consolidate the parallel invitation flows (agency staff, owner, renter — and future vendor) onto one `InvitationService` with a `party_type` dimension, pluggable accept-time linkers, and per-recipient templates. Unifies the surface on one `/api/v1/invitations/*` namespace.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-25 | **Phase-2 findings + pivot.** Renter invitations are stored on the renter entity (not a table) and renter accept links an *existing* user (vs team/owner accept *creates* one). Pivoted the consolidation from a physical one-table merge to a **unified service facade** (one surface + party-type-aware bulk, delegating to the two flows); deferred the physical table merge as optional. |
| 2026-10-25 | Bulk invitations made a first-class requirement (§Bulk). The engine already has a per-row bulk model (`CreateBulkInvitations` → `BulkInvitationResult`); the target makes it party-type-aware so renter/vendor get bulk via the shared path. |
| 2026-10-25 | Initial proposal. Written after the API-simplification v2 review surfaced two parallel invitation systems + a namespace collision blocking the `/rental/invitations` flatten (BACKLOG row 75). |

## Problem

Invitation handling is split across modules with partial, inconsistent convergence:

| Flow | Service | Namespace | Accept side-effect |
|---|---|---|---|
| Agency **staff** | `user/.../team_invitation_service.go` (`TeamInvitationService`) | `POST /api/v1/invitations/accept` | create user + `TenantMembership` + role |
| **Owner** | `owner/.../invitation_service.go` — *"satisfied by TeamInvitationService"* (delegates via `OwnerUserLinker`) | (shares the team flow) | link `owner.user_id` |
| **Renter** | `rental/.../renter_invitation_service.go` (`RenterInvitationService`) — **separate parallel implementation** | `POST /api/v1/rental/invitations/accept` | link renter → user |
| **Vendor** | — none | — | — |

So the system is **already two-thirds consolidated**: staff and owner share `TeamInvitationService` (owner plugs in through an `OwnerUserLinker` hook). The **renter flow is the outlier** — a second, parallel implementation of the same lifecycle (generate token → email → validate → accept → link user → resend → status), living in the rental module under the deprecated `/rental/*` namespace.

Two concrete costs:

1. **Duplication.** Token issuance, email dispatch, validation, acceptance, resend, and status tracking are implemented twice (team vs renter), with their own request/response DTOs and email services.
2. **Namespace collision (blocks BACKLOG 75).** `/api/v1/invitations/{validate,accept}` is already taken by the team/owner flow, so the renter flow can't simply flatten `/rental/invitations/*` → `/invitations/*` — a direct move would collide (duplicate gin routes). This is why the `/rental/invitations` flatten stalled.

## Goal

One invitation engine. Every recipient type is a **party_type** (`staff | owner | renter | vendor`) that selects three pluggable concerns while sharing the entire lifecycle:

- **Linker** — the accept-time side-effect (create user + membership + role for staff; link `owner.user_id`; link renter → user; link vendor → user). The `OwnerUserLinker` already proves this seam.
- **Template** — the email content/branding per recipient type (your instinct: *"same service, maybe just different template"*).
- **Authorization + target resolution** — who may invite this party type, and how the invited entity is resolved.

One published surface: `/api/v1/invitations/*`, with `party_type` carried in the create request (and, where needed, the validate/accept payloads). The token itself already disambiguates validate/accept, so those can stay party-type-agnostic.

## Target design

### Service
A single `InvitationService` (promote the existing `TeamInvitationService`, which already carries the general hooks) owning the lifecycle: `Create`, `Validate(token)`, `Accept(token, …)`, `Resend`, status. It resolves a `party_type` → `InvitationLinker` strategy at accept time.

```
type InvitationLinker interface {
    // Called inside the accept transaction after the user account is resolved/created.
    LinkOnAccept(ctx, tenantID, invitation, userID) error
    PartyType() string
}
```

Register one linker per party type: `StaffLinker` (role + membership), `OwnerLinker` (today's `OwnerUserLinker`), `RenterLinker` (new — moves the renter-link logic out of `RenterInvitationService`), `VendorLinker` (future). Templates resolve per `party_type` through the existing template/customizations layer.

### Implementation findings (2026-10-25, during Phase 2)
Reading the renter flow for the fold surfaced two divergences that reshape the approach:

1. **Storage differs.** Staff/owner invitations are rows in `user_management.team_invitations`. **Renter invitations are not a table** — the token/status live as **columns on the renter entity** (`invitation_token`, `invitation_status`, `user_id` on the renter row); `RenterInvitationService` *"stores invitation tokens directly in the renter entity."*
2. **Accept semantics differ.** Team/owner **accept creates the user** from the invitation (name + password/magic-link). Renter **accept links an already-existing `user_id`** to the renter (`AcceptRenterInvitationRequest{token, user_id}`) — no user creation.

### Decision — unified service facade (revised 2026-10-25)
Given the divergence, the consolidation is a **unified `InvitationService` facade** that routes by `party_type` to the two underlying flows, rather than a forced physical one-table merge:

- **One surface + bulk:** the facade exposes `Create(party_type, …)`, `CreateBulk([]…)` (party-type-aware, per-row `BulkInvitationResult`), `Validate(token)`, `Accept(…)`, over `/api/v1/invitations/*`. Renter gains **bulk for free** (the facade loops + delegates). This is the user-visible win and is low-risk.
- **Underlying flows stay** behind the facade for now: staff/owner → the `team_invitations` engine (creates user); renter → the renter-entity flow (links existing user). The `InvitationLinker` seam (Phase 1) remains for the create-user path.
- **Physical one-table merge is deferred** (optional, later): moving the renter token off the renter entity into `team_invitations` + reconciling create-vs-link accept semantics is a larger migration with real risk to live renter onboarding; it earns little beyond what the facade already delivers. Revisit only if a concrete need appears.

So the `party_type` column + renter-row migration from the earlier "one table" decision are **not** required for the consolidation; the facade + the Phase-1 seam suffice.

### Bulk (first-class)
Bulk create is a core requirement — agencies onboard staff and renters in batches. The engine already models it well for staff/owner (`CreateBulkInvitations([]CreateInvitationRequest) → BulkInvitationResult{Successful, Failed, EmailSendFailures}`): **partial success**, one `Failed` entry per rejected row (with reason), and email-send failures reported separately (the invitation is created even if the email bounces). The unified service keeps exactly this shape and makes it **party-type-aware** so renter and (future) vendor bulk run through the same path:

- `CreateBulk(ctx, []CreateInvitationRequest) (*BulkInvitationResult, error)` where each row carries its own `party_type` (mixed-type batches allowed) — the per-row linker + template are selected per row.
- Each row is independent: a bad row never aborts the batch; it lands in `Failed{email/target, party_type, error}`.
- Reuse the existing `BulkInvitationResult` (generalize the `BulkInvitationError`/`EmailSendFailure` identifier from `email`+`role` to `target`+`party_type` so renter/vendor rows report cleanly).
- Surface: `POST /api/v1/invitations/bulk` (supersedes `POST /api/v1/users/invitations/bulk`, kept as a deprecated alias one release). Folding renter into the engine gives renter bulk **for free** (today `RenterInvitationService` has only single `SendInvitation`).

### Surface
- Canonical: `POST /api/v1/invitations` (create, body carries `party_type`), `POST /api/v1/invitations/bulk` (party-type-aware, per-row results), `GET /api/v1/invitations/validate?token=`, `POST /api/v1/invitations/accept`, `POST /api/v1/invitations/{id}/resend`.
- The existing team/owner routes already live here — no change for them.
- `/api/v1/rental/invitations/*` becomes a **deprecated alias with redirect** to the canonical routes (renter invitation URLs are embedded in already-sent emails — never hard-move). Sunset once the email-link TTL passes.

### What differs per party_type

| party_type | Who may invite | Linker side-effect | Template |
|---|---|---|---|
| staff | agency admin/manager | create user + `TenantMembership` + role | staff-invite |
| owner | agency staff | link `owner.user_id` (owner portal) | owner-invite |
| renter | agency staff | link renter → user (renter portal) | renter-invite |
| vendor (future) | agency staff | link vendor → user (vendor portal) | vendor-invite |

## Phased plan

1. **Seam + rename (no behaviour change).** Formalize the `InvitationLinker` interface; refactor the existing staff + owner hooks to implement it; rename `TeamInvitationService` → `InvitationService`. No route/API change.
2. **Facade + renter bulk (revised).** Build the `InvitationService` **facade** routing `Create`/`CreateBulk`/`Validate`/`Accept` by `party_type` to the team engine (staff/owner — creates user) and the renter-entity flow (renter — links existing user). Renter gains **bulk for free** via the facade's `CreateBulk`. Underlying services are kept behind the facade; the physical table merge is deferred. Generalize `BulkInvitationError`/`EmailSendFailure` identifiers from `email`+`role` to `target`+`party_type`.
3. **Namespace migration.** Point new renter-invitation **emails** at `/invitations/accept`; turn `/rental/invitations/*` into a deprecated alias **with redirect** (keeps already-sent email links working); Sunset after the invitation-link TTL. Add canonical `POST /invitations/bulk`; deprecate `POST /users/invitations/bulk` → it one release. Unblocks BACKLOG 75.
4. **Frontend.** Renter-portal accept view consumes the canonical endpoint; agency "invite" flows converge on one component parameterized by `party_type`.
5. **Vendor (infra in place; activation when needed).** Already wired so vendors flip on without a rework: the `vendor` party-type const exists, the facade routes `party_type=vendor` through the team engine, and `enrichForParty` records the classification (`metadata.party_type=vendor` + `vendor_id`) so `TeamInvitation.PartyType()` resolves `vendor` and the invitation is created + listed like any other. **Activation needs only:** a `VendorLinker` (vendor→user link) registered via `RegisterLinker`, wiring the accept-side registry dispatch into the team engine's accept for non-staff party types (the deferred Phase-2 unification — owner currently backfills on its own unconditional path), and a vendor email template. No new endpoints.

## Compatibility & risk

- **Emails embed invitation URLs** — the `/rental/invitations/*` alias must stay (redirecting) until the longest-lived outstanding renter-invitation token expires. Never hard-remove.
- **Acceptance is transactional** (user create/link). The linker runs inside the accept tx; keep per-type failures isolated.
- **Renter portal accept flow** is the main FE touch-point; migrate it in lockstep with Phase 3.
- Low data risk: the renter invitation data folds into the generalized aggregate via a migration (map `renter_id` → `party_id`, `party_type='renter'`), or the renter store is read by the `RenterLinker` without moving rows (decide in Phase 2).

## Out of scope
- Vendor onboarding beyond the invitation link (Phase 5 is just the linker + template).
- The broader renter-portal feature set.

## Verification
- Unit: one lifecycle test suite over `InvitationService` parameterized by `party_type`; per-linker tests.
- Integration: staff/owner/renter create → validate → accept → link, each asserting the correct side-effect; the `/rental/invitations/*` alias redirects.
- Smoke: existing team + owner invite flows unchanged; renter invite end-to-end on the canonical path.

## Links
- `api-simplification-recommendations-v2.md` §3 (merge families) · `v2-incremental-plan.md` Phase 4.
- BACKLOG row 75 (`/rental/invitations/*` flatten — unblocked by this).
- Existing seam: `TeamInvitationService.SetOwnerUserLinker` / `owner/.../invitation_service.go`.
