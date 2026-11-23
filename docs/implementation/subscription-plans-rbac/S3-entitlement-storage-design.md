# S3 — EntitlementService & Storage Enforcement (design)

Build reference for **S3** of the plans/RBAC plan
([tracker](./IMPLEMENTATION-PLAN-AND-TRACKER.md)). Folds in the strong ideas from a reviewed
storage-enforcement design (`storage.md`, the ethosx system), **adapted to MAAGI's model**
(`config.plan_quotas` is the per-plan max; NULL = unlimited; FE-owned i18n; backend error codes).

## Revision History
| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-26 | Initial. Adopts the tracked-`used_bytes` + atomic reserve/release pattern for storage; defines the EntitlementService shape for S3. |

---

## The key idea we're adopting (and why it changes our earlier sketch)

Our S2/plans sketch said storage `CheckStorage` would **measure live S3 usage** then check. The
reviewed design is better and we should adopt it:

- **Live-S3-query is racy + slow:** summing S3 per upload is expensive, and "read usage → compare →
  write" has a **TOCTOU race** — two concurrent uploads both pass, both write, blow the cap.
- **Tracked counter + atomic reserve is race-free + fast:** keep a per-tenant `used_bytes`, and make
  the check-and-increment a **single atomic SQL statement** (Postgres row-locks the counter), so
  concurrent uploads serialize and can never exceed the cap.

**Decision to confirm:** enforce storage via a **tracked `used_bytes` counter** (reconciled against
real S3 by a periodic job), not a live S3 sum per upload. This still delivers your requirement — *hard
block before upload, ensure capacity first* — and adds concurrency-safety. The real-S3 number becomes
the **reconciliation source** (safety-net), not the hot-path check.

---

## MAAGI adaptation

### Max from the plan (no per-tenant max copy)
Unlike `storage.md` (which copies `max_bytes` into a `storage.quotas` row and re-syncs on plan change),
MAAGI already has the per-plan cap in **`config.plan_quotas (plan_code, 'storage_bytes', limit_value)`**,
read live via `tenant.organizations.plan_code`. So **no `SyncQuotaToPlan` is needed** — a plan change
just changes which `plan_quotas` row applies. We only track **usage** per tenant.

- **Unlimited = `limit_value IS NULL`** (enterprise). The reserve predicate handles NULL directly — no
  `1<<62` sentinel needed:
  `WHERE limit IS NULL OR used_bytes + $n <= limit`.

### Usage counter
A per-tenant usage row (storage): `used_bytes BIGINT, updated_at`. Home: **`storage.usage`** — created
alongside the `files`→`storage` rename (S5); until then a standalone `config`-adjacent table or a
`used_bytes` column on the existing files-metadata store. (One row per tenant; not the plan table.)

### `ReserveQuota` — atomic, upfront, concurrency-safe
```sql
-- reserve $n storage bytes for a tenant; 0 rows affected => would exceed => ErrQuotaExceeded
UPDATE storage.usage u
SET used_bytes = u.used_bytes + $2, updated_at = now()
FROM tenant.organizations o
JOIN config.plan_quotas q ON q.plan_code = o.plan_code AND q.quota_key = 'storage_bytes'
WHERE u.tenant_id = $1 AND o.id = $1
  AND (q.limit_value IS NULL OR u.used_bytes + $2 <= q.limit_value);
```
The predicate + the `SET` evaluate in one row-locked statement → no TOCTOU. (A missing `plan_quotas`
row ⇒ treat as unlimited/enforcement-off, logged.)

### Upload flow (reserve → work → release-on-failure)
1. Ensure the tenant's `storage.usage` row exists (seed `used_bytes=0`).
2. **Authoritative size** — read the body (internal callers) so the client can't under-report; the
   `/upload` handler caps the request body (`maxUploadBytes`).
3. `ReserveQuota(size)` — **413 here, before any byte reaches S3**, if over cap.
4. `PutObject` + insert the file-metadata row. On **any** failure → `ReleaseQuota(size)` + delete the
   S3 object. Counter never drifts from the files it represents.

**Streaming (`UploadStream`)** — reserve a **budget** (declared size, or `min(cap-remaining, body)`),
stream to S3 capped at the budget (abort `ErrTooLarge` if exceeded so a stream can't write past the
reservation), then **reconcile down**: `ReleaseQuota(budget − actual)` and store the actual size +
SHA-256. Always releases (never re-reserves) → stays race-free.

### Delete — decrement in the same transaction
Soft-delete (`SET deleted_at`) **and** `used_bytes` decrement in one txn, **credited once** (only when
a live row transitions to deleted) and **clamped** `GREATEST(used_bytes - size, 0)` so repeated deletes
never double-credit.

### Pre-flight vs enforcement
- **`CheckQuota(tenant, n)`** — a plain read (`used + n <= max`) for the **UI** (grey out the upload
  button, "not enough space"). **Non-authoritative** — never the enforcement path.
- **`ReserveQuota`** — the **single** enforcement point (atomic). One place, no drift.

### Reconciliation job (safety-net, not correctness)
`storage.recompute_usage` (periodic) sums real S3 / the live `files` rows and corrects `used_bytes`
after any out-of-band change. Not required for the enforcement path (the counter is maintained
transactionally), but it's where "measure from real S3" lives.

---

## EntitlementService (S3 scope)

One service, three question shapes (from the plans doc), now concretised:

| Method | Backs | Mechanism |
|---|---|---|
| `ReserveStorage(tenant, bytes)` / `ReleaseStorage` | file upload | **atomic reserve/release** (above) — the authoritative storage gate |
| `CheckStorage(tenant, bytes)` | UI pre-flight | plain read (non-authoritative) |
| `CheckQuota(tenant, quota_key)` | invite user, create property/owner/renter/vendor, `CreateRole` | `COUNT(*) < limit` from the owning repo vs `config.plan_quotas` |
| `ModuleEnabled(tenant, module_code)` | route/nav gate | `config.plan_modules` lookup |

**Count quotas vs the byte counter:** users/properties/owners/renters/vendors/custom_roles are
**low-frequency admin actions** — a `COUNT(*) < limit` check at create is fine; the residual
check-then-insert race (two concurrent creates exceeding by 1) is acceptable, and can be hardened later
with a serializable tx or a per-tenant advisory lock if a surface proves hot. **Storage** is the one
high-frequency, large-N path that needs the atomic counter — hence the reserve pattern applies there.

**Errors (backend codes, FE localizes):** `storage.quota_exceeded` (413), `storage.too_large` (413),
`entitlement.quota_exceeded` (403/409 for count quotas), `entitlement.module_disabled` (403). Downgrade
overflow = **soft-block new adds** (never force-reduce).

**Usage endpoint:** `GET` storage usage → `{ used_bytes, max_bytes, used_percent, file_count, unlimited }`
(FE progress bar / space warnings).

---

## Also worth adopting (related, beyond pure quota)

`storage.md`'s **visibility + `Authorize`** model is a clean fit for our files/storage module and the
feature-role matrix:
- **`visibility`** (`private`/`internal`/`public`) on files, enforced by an `Authorize(claims, file)`:
  public → allow; other-tenant → 403; `private` + `metadata.entity_type` → additionally require
  `<entity_type>:read`. This reuses our existing permission slugs (e.g. `properties:read`) — no new
  concepts — and dovetails with the matrix.
- **Entity-agnostic association** via `metadata {entity_type, entity_id, category}` + a GIN index, so
  "attach files to X" needs no per-entity storage code.
- These land naturally with the **`files`→`storage`** rename (S5); captured here so S3's storage work
  and S5's rename converge on the same `storage.files` / `storage.usage` shape.

> Scope note: S3 delivers the **quota/enforcement** mechanics above. The visibility/Authorize and the
> media-convenience layer are a **related files-module enhancement** — tracked for the storage
> workstream, not blocking S3's entitlement gates.

## Updates to prior docs (apply when S3 lands)
- Plans doc `EntitlementService.CheckStorage`: change "compare real S3 usage" → "atomic `ReserveStorage`
  against the tracked `used_bytes` counter; real S3 is the reconciliation source."
- Tracker S3: add the reserve/release + usage-counter + usage-endpoint + reconcile-job sub-tasks.
