# API Simplification — Namespace + Action-Verb Inventory

**Status:** Inventory / planning — code-verified 2026-09-13. No code changes; this is the
scope-lock step before any migration PR.
**Companion to:** `00-api-simplification-status.md` (the shipped-vs-pending register) and
`api-review.md` (the principles). This doc adds the two things that folder lacked: a full
**namespace map** (for removing extraneous namespaces like `/rental`) and a **code-verified
action-verb inventory** (for the PATCH-with-action sweep).

## 0. Method & provenance

- **Path list & namespaces:** the live bundled spec `docs/api/openapi.yaml` (v1.26.0), **616 paths**.
- **Method counts & action-verbs:** the **actual Go route registrations** (`grep` over
  `internal/modules/**/*.go`, non-test), because the spec is known to drift. Where the two
  disagree, code wins — reconcile per slice before editing.
- **Frontend touchpoints:** `frontend/maagi-ui/src/services/*.ts` (paths are centralised in
  per-resource API modules) + inline refs.

## 1. Headline

| Metric | Value | Source |
|---|---|---|
| Total paths | **616** | spec |
| Route registrations GET / POST / PUT / PATCH / DELETE | **618 / 504 / 104 / 48 / 65** | code |
| PATCH vs POST skew | 48 PATCH vs 504 POST | code |

Two independent tracks fall out of this: **(A) namespace consolidation** (structural path moves)
and **(B) action-verb → PATCH-with-action** (~120 endpoints). Both are done **per module as
vertical slices** — backend routes+handlers+OpenAPI **and** the matching frontend service
module(s)+i18n in the *same* PR (no deferred FE sweep), guarded by Spectral + a before/after
route count.

## 2. Namespace inventory (616 paths, by first segment)

| Namespace | Paths | Namespace | Paths | Namespace | Paths |
|---|--:|---|--:|---|--:|
| /rental | 91 | /communications | 12 | /revenue | 7 |
| /owners | 72 | /tax | 11 | /recurring-schedules | 7 |
| /maintenance | 63 | /search | 11 | /payments | 7 |
| /users | 28 | /reporting | 11 | /listings | 7 |
| /accounts | 26 | /activities | 11 | /files | 6 |
| /tenants | 23 | /templates | 10 | /viewings | 5 |
| /sales | 20 | /ledger-adjustments | 10 | /vendors | 5 |
| /properties | 20 | /invoices | 10 | /reports | 5 |
| /expenses | 16 | /documents | 10 | /public | 5 |
| /notifications | 14 | /engagements | 9 | /outbox | 5 |
| /auth | 14 | /dashboards | 9 | /imports | 5 |
| … | | /analytics | 9 | /agreements | 8 |

(Full 49-namespace list in the raw grep; long tail: /sse 4, /ocr 4, /workflows 3, /secure 3,
/payment-destinations 3, /disbursements 3, /customizations 3, /ws 2, /units 2, /realtime 2,
/brand-settings 2, /admin 2, /health 1.)

### Key observation: financial is already flat, `/rental` and `/sales` are not

There is **no `/financial` wrapper** — financial resources already sit at the root
(`/invoices`, `/payments`, `/expenses`, `/revenue`, `/ledger-adjustments`, `/disbursements`,
`/recurring-schedules`, `/payment-destinations`). **That is the target shape.** The extraneous
*module* wrappers still to flatten are **`/rental`** and **`/sales`**, plus overlap cleanups.

## 3. Namespace consolidation map (Track A)

| Wrapper | Sub-resources (paths) | Proposed target | Notes / collisions |
|---|---|---|---|
| **/rental** (91) | renters 29, leases 27, renter-profiles 15, payments 12, prospects 6, reminders 1 | `/leases`, `/prospects`, `/renters` (merge `renter-profiles` in), `/rent-payments` | **Collision:** `/rental/payments` (rent) vs root `/payments` (financial) → rename rent side to `/rent-payments`. Biggest structural win. |
| **/sales** (20) | listings 8, viewings 6, offers 6 | `/listings`, `/viewings`, `/offers` | **Duplication:** root `/listings` (7) and `/viewings` (5) already exist — confirm whether `/sales/*` are the same handlers double-mounted or distinct, then dedupe to one. |
| **/accounts** (26) | renters 12, owners 9, agency 5 | decision needed | Financial account *views*. Either keep `/accounts/*` as a read-model namespace, or fold into `/renters/{id}/account`, `/owners/{id}/account`. **Design call — flag in slice.** |
| **/maintenance** (63) | work-orders 19, contractors 19, requests 11, preventive 7, reports/analytics/dashboard | **keep** `/maintenance/*` | This is a bounded domain, not a module wrapper — sub-resources are genuine children. Only review `/maintenance/{reports,analytics}` → `/reports?`. |
| **/owners** (72) | me 21, groups, advances, payment-waves, transfers, statements | **keep** `/owners` | Legit resource. The `/accounts/owners` (9) overlap is the dedup target, not `/owners` itself. |

### Cross-cutting entity duplication (resolve alongside Track A)

- **Renters appear in 3 places:** `/rental/renters` (29), `/rental/renter-profiles` (15),
  `/accounts/renters` (12) → converge on a single `/renters` resource + sub-resources.
- **Owners in 2 places:** `/owners` (72) + `/accounts/owners` (9).
- **Rent vs financial payments:** `/rental/payments` (12) vs `/payments` (7) — disambiguate.

## 4. Action-verb POST inventory (Track B)

~120 POST endpoints are state-transition verbs that should become `PATCH /resource/:id` with an
`action` field (per `CLAUDE-API-GUIDELINES.md`). Verb families by frequency (code-verified):

| Verb family | Count | → PATCH action |
|---|--:|---|
| reject / approve | 13 | `action: reject\|approve` |
| cancel | 9 | `action: cancel` |
| activate / deactivate / suspend | 12 | `action: activate\|deactivate\|suspend` |
| verify (incl. identity/verify, identity/reject) | 13 | `action: verify\|reject_identity` |
| complete / submit / resume / pause / start | ~17 | `action: …` (lifecycle) |
| mark-paid / clear / reverse / void | ~7 | `action: mark_paid\|clear\|reverse\|void` |
| send / resend / publish / archive / terminate | ~11 | `action: …` |
| assign / unassign | ~3 | `action: assign\|unassign` |
| process / process-overdue / generate / bulk | ~12 | keep as commands or `action:` per case |

Already shipped (per `00-api-simplification-status.md`): tenant-admin `suspend/activate/reset`,
outbox `requeue/discard`, lease `PUT`→410 → all done and returning 410 Gone. The rest are parked
**behind Casbin enforcement** (verb→permission gates re-map cleanly once Casbin is authoritative).

> **Gate:** Track B starts only after `AUTHZ_CASBIN_ENFORCE_ENABLED` is on (see
> `casbin-phase2-enforcement.md`). Track A (pure path moves) does **not** depend on Casbin and can
> begin immediately.

## 5. Frontend touchpoints (per wrapper)

Paths are centralised in `frontend/maagi-ui/src/services/*.ts`, so each slice's FE work is bounded:

| Namespace | FE files | path refs |
|---|--:|--:|
| /owners | 23 | 123 |
| /rental | 14 | 108 |
| /maintenance | 10 | 68 |
| /accounts | 1 | 49 |
| /sales | 1 | 25 |

Each slice updates the matching service module(s), any inline refs, and i18n keys in the same PR.

## 6. Recommended sequencing (vertical slices, batched)

Ordered by value-per-risk and to keep each a single reviewable PR + one CI run:

1. **Pilot: `/sales` → `/listings` + `/viewings` + `/offers`** (Track A). Smallest FE footprint
   (1 file / 25 refs) and a clear dedupe against existing root resources — proves the
   backend+OpenAPI+frontend+Spectral+route-count vertical-slice recipe cheaply.
2. **`/rental` flatten** (Track A) — biggest structural win: `/leases`, `/prospects`, `/renters`
   (absorb `renter-profiles`), `/rent-payments`. 14 FE files.
3. **Renters/owners/accounts convergence** (Track A) — resolve the triplication; decide the
   `/accounts` question here.
4. **Action-verb → PATCH sweep** (Track B), per module, **after Casbin enforcement is on** — one
   PR per resource family, reusing the proven PATCH-with-action pattern + the Spectral guardrail
   (already armed) and 410-Gone-for-one-release deprecation.

Guardrails for every slice: keep old routes one release returning **410 Gone** (`SendEndpointRemoved`),
update OpenAPI in the same PR (Spectral blocks structural errors), and assert a before/after route
count so nothing is silently dropped.

## 7. Open decisions to confirm before slice 1

1. `/accounts/*` — keep as a read-model namespace, or fold into `/renters|/owners` sub-resources?
2. Rent payments path name — `/rent-payments` vs `/leases/{id}/payments`?
3. `/sales/*` vs root `/listings`,`/viewings` — same handlers double-mounted, or distinct? (verify in the pilot)
4. `/maintenance` — keep the domain namespace (recommended) vs flatten? 
