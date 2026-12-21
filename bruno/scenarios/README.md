# MAAGI API — end-to-end scenarios

Multi-step, real-world business flows, in contrast to the per-endpoint smoke
requests in the sibling folders (which just list/get one resource). Each scenario
is a folder of sequenced requests (`NN-*.bru`, `seq: NN`) that create → act →
assert → tear down, chaining ids between steps via run-scoped `bru.setVar`
(namespaced per scenario, e.g. `sc_onb_*`, `sc_rlp_*`, so scenarios don't clobber
each other).

## Running

Scenarios are tagged `scenario` + `mutating`, so:
- `make api-smoke` (`--tags read`) **skips** them — it stays safe against any
  target including prod.
- `make api-test` (full suite) **runs** them, after `auth/login.bru` (seq 1)
  populates `{{token}}` (and `{{userId}}`).

```bash
# just the scenarios, against a local/disposable tenant:
cd bruno && npx bru run scenarios -r --env default
```

> ⚠️ **Run against a local or disposable/seeded tenant, never prod and never a
> shared working DB.** These flows mutate data, and several leave rows that the
> REST API cannot delete (see Teardown below) — repeated runs accumulate them.
> They are self-cleaning only to the extent the API exposes deletes.

Credentials default to `admin@maagi-demo.com` / `password123` (overridable via
`MAAGI_TEST_EMAIL` / `MAAGI_TEST_PASSWORD`). Some scenarios need **seed data** to
exist in the target tenant (an active rental engagement, an available unit, an
active lease) — the fixture-reuse steps assert the GET succeeded but will produce
downstream failures if the tenant is empty.

## Scenarios

| # | Flow | Fixtures needed | Teardown (API) |
|---|---|---|---|
| 01 | **owner-property-onboarding** — owner → property → sales engagement → sales listing → verify | none (creates its own) | withdraws listing + closes engagement; **property + owner persist** (the listing has no DELETE and FK-blocks the property delete, so the deletes are omitted) |
| 02 | **prospect-to-renter** — prospect → submit → vet → approve → convert → verify | a property with an active **rental** engagement | deletes the renter; **prospect persists** (delete is 409 after conversion) |
| 03 | **engagement-lifecycle** — owner+property fixture → engagement draft → activate → pause → re-activate → close | none (creates its own) | closes engagement (no DELETE — terminal) + deletes property (DELETE needs a JSON body); **owner persists** (see the DeleteOwner bug below) |
| 04 | **maintenance-lifecycle** — contractor → request (review→approve) → work order (assign→start→complete) | an existing property (reused) | **none** — maintenance resources expose no DELETE; residual contractor/request/work-order rows need SQL cleanup (see `scripts/ops/smoke-e2e-maintenance-transitions.sh`) |
| 05 | **move-in-move-out** — move-out event → exit inspection → two-party sign → settlement (solde de tout compte) → finalize | an existing **active lease** (reused) | cancels the move event; **condition report + finalized settlement persist** (no delete; finalize emits an irreversible event) |
| 06 | **owner-statement-disbursement** — owner statement → prepare disbursement → request_signature → verify | an existing owner (reused) | cancels the disbursement (persists cancelled) + soft-deletes the statement. **Scoped to before `mark_deposited`** — that step posts to the ledger and is irreversible; it is deliberately NOT in this scenario |
| 07 | **renter-lease-payment** (invoice mode) — owner+property+rental-engagement+unit fixtures → renter → lease (draft) → **sign** (materializes first invoice) → settle first invoice via `/payments/invoice-settlement` → activate → verify invoice paid | none (creates its own) | terminates lease + closes engagement + deletes renter; **lease, first invoice, payment, unit, property, owner persist** (no API delete / FK-blocked) |
| 08 | **proforma-approval** — owner+property+rental-engagement+unit fixtures → prospect → approve (no proforma PDF) → save terms that differ from the defaults (3-month deposit + custom fee) → send v1 → terms locked / `create_lease` refused → accept (justification required) → pending approval → agency owner rejects (note required) → v2 → default terms (no approval) → send → accept → agreed (proforma PDF) → `create_lease` finalizes the same draft lease | none (creates its own); the runner must hold `leases:approve_terms` (admin / agency owner) | closes engagement; **prospect, proformas, draft→finalized lease, renter, first invoice, unit, property, owner persist** |
| 09 | **renter-maintenance-scope** — renter login → profile + an active lease → agency `/maintenance/requests` list and create are 403 for renters → `POST /renters/me/maintenance` forces the requestor (client `requestor_id`/`requestor_type` ignored) and resolves the lease unit → foreign property 403 `MAINTENANCE_NOT_YOUR_UNIT` → list is own-scope only (no other renter or unit) → another renter's request 404 → unknown action 400, rating before completion 409 → cancel → cancel again 409 | a renter user with an **active lease** (`MAAGI_TEST_RENTER_EMAIL` / `MAAGI_TEST_RENTER_PASSWORD`, default `renter01@maagi-demo.com`); the runner token (admin) for the agency read in step 10 | cancels the request it created; **the cancelled request persists** (maintenance has no DELETE) |
| 10 | **owner-portal** (read-only) — owner login → `GET /owners/me/properties` lists the owner's properties (regression: owners with a property got a 500) → every owner page (home, balance, financial summary/statements, statements, payments, overdue, documents, messages, activities, agreements, engagements, analytics, maintenance, annual statement) is 200 → persona routes: the agency owner list, the renter portal and agency maintenance are 403 `PERSONA_ROUTE_FORBIDDEN` | an owner user who owns **at least one property** (`MAAGI_TEST_OWNER_EMAIL` / `MAAGI_TEST_OWNER_PASSWORD`, default `amadou.diop@example.com`) | none — read-only |
| 11 | **phone-sign-in** — borrow two active users → give one a phone → send a code (read from the SMS sink) → a wrong code is refused (4 attempts left) → the right code signs in to that account and its session opens the profile → the code cannot be used twice → both users share a new phone → the code answers 409 `account_selection_required` listing both with their agency → an account not offered is refused → the same code opens the chosen account → it cannot then open the other → a phone no account uses answers 404 `no_account_for_phone` | two active users besides the runner in its agency; the **mock** SMS provider with MailHog (`MAAGI_TEST_MAILHOG_URL`, default `http://localhost:8025`) — local only | puts back both users' phones; a user who had **no** phone keeps an unused test number (the API cannot clear a phone) |
| 12 | **invited-renter-phone-sign-in** — create a renter with a phone → invite them to the renter portal → read the invitation link from the email → accept it (a new account) → send a code to the renter's phone (read from the SMS sink) → the code signs in to the accepted account, which took the renter's phone | the **mock** SMS provider with MailHog (`MAAGI_TEST_MAILHOG_URL`, default `http://localhost:8025`) for the invitation email and the code — local only | deactivates the account and deletes the renter |

## Known non-teardownable residue

By design the REST API has no hard-delete for several aggregates (history/audit
integrity). After a run the target tenant retains, per scenario: the owner +
property + closed engagement + withdrawn listing (01); the converted prospect
(02); the owner + closed engagement (03 deletes the property but the owner
delete is blocked — see the DeleteOwner bug below); contractor/request/work-order
rows (04); the cancelled move event + its report + finalized settlement (05); the
cancelled disbursement (06); the terminated lease + first invoice + payment +
unit + property + owner (07); and the prospect + proforma versions + lease + renter + first
invoice + unit + property + owner (08). This is why scenarios must run against a
disposable/seeded tenant, not a shared or production database.

## Billing-mode note (scenario 07)

Scenario 07 targets the platform default — **invoice** billing mode
(`financial.invoice_generation_enabled` ON). In invoice mode the first invoice is
materialized at **sign** time (not create), settled via
`POST /payments/invoice-settlement` (method `cash` = synchronous), and the
activation gate requires that first invoice to be `paid`. The lease `start_date`
is set in the past so activation isn't blocked by "cannot activate before start
date". If a tenant runs in **schedule** mode instead (flag OFF), lease creation
stages a `first_payment` row settled via `PATCH /rent-payments/:id {action:process}`
— a schedule-mode variant would differ only in steps 8–10.

## API quirks surfaced by these scenarios (now fixed)

Running the scenarios end-to-end exposed a few server-side inconsistencies.
All three are now fixed (the scenarios' workarounds remain harmless):

- **`DELETE /properties/:id` required a JSON body** — FIXED. `ShouldBindJSON`
  rejected an empty body with `400 "Invalid request payload: EOF"`. The handler
  (`property_handler_crud.go`) now ignores an empty-body EOF, so a bodyless
  DELETE succeeds; `reason` stays optional. The teardowns still send
  `{ "reason": "..." }`, which also works.
- **`DELETE /owners/:id` counted soft-deleted properties** — FIXED. The delete
  gate (`owner_service.go` `DeleteOwner`) now consults a property-module liveness
  reader (`PropertyActivityReader`) that counts only still-active properties
  (not Inactive/Terminated), so an owner whose only property was deleted can now
  be deleted. (The rejection is also mapped to 409, not 500.)
- **`POST /payments/invoice-settlement` returned PascalCase JSON** — FIXED.
  `RecordInvoicePaymentResult` (and nested `CorrelatePaymentResult`) now carry
  snake_case json tags, so the response is `data.payment_id` /
  `data.pending_clearance` per the API-wide convention — see scenario 07 step 10.
