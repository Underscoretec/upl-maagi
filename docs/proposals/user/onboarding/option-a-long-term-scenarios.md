# Option A: Long-Term Scenarios — Concrete Examples

**Context:** `users.tenant_id` stays. New users get memberships (no duplicates). Existing duplicates coexist.

---

## Current State (2 duplicate users)

```
ceo@butlerhomes.com
  ├─ User A (pending)  in Butler Homes [47bc10ce]  ← tenant INACTIVE, user never activated
  ├─ User B (active)   in Butler Homes [1f5ad259]  ← tenant onboarding, actually using this one
  ├─ Membership A → Butler Homes [47bc10ce]  (backfilled from User A — points to inactive tenant)
  └─ Membership B → Butler Homes [1f5ad259]  (backfilled from User B)
  Problem: 2 user records, 2 memberships. First tenant was abandoned and re-created.

francoisezorogou@gmail.com
  ├─ User C (active)   in AGIRE Group SARL [5825f022]  role: property_owner
  ├─ User D (active)   in UAT LLC [f71a4ee7]           role: property_owner
  ├─ Membership C → AGIRE Group SARL  (backfilled)
  └─ Membership D → UAT LLC  (backfilled)
  Problem: different passwords possible, 2 user_ids across system
```

---

## Scenario 1: Platform Admin Creates 3rd Tenant for ceo@butlerhomes.com

**Action:** Platform admin calls `POST /api/v1/tenants` with `admin_email: ceo@butlerhomes.com` for a new agency "BH Premium".

**What happens (with our Phase 3b code):**
1. `UserProvisioningService.ProvisionUserFromTenantCreation()` runs
2. `FindByEmailGlobal` finds User B (active) 
3. Auto-link: creates Membership E → BH Premium, skips activation email
4. Sends notification email: "You have been added to BH Premium"

**Result:**
```
ceo@butlerhomes.com
  ├─ User A (pending)  in Butler Homes [47bc10ce]     ← legacy, still stuck
  ├─ User B (active)   in Butler Homes [1f5ad259]     ← home tenant
  ├─ Membership A → Butler Homes [47bc10ce]            ← legacy backfill
  ├─ Membership B → Butler Homes [1f5ad259]            ← legacy backfill
  └─ Membership E → BH Premium [new-uuid]              ← NEW, via auto-link
```

**Login experience:**
- CEO logs in with User B's password → `FindAllByEmail` returns User A + User B (2 records)
- `discoverMembershipOnlyTenants` finds Membership E (BH Premium) as an extra tenant
- Tenant selector shows: Butler Homes (from User B) + BH Premium (from Membership E)
- Butler Homes from User A may also appear (if pending users are included) — **potential confusion**

**Switching to BH Premium:**
- Path A (duplicate user) → no user record in BH Premium → falls through
- Path B (membership) → Membership E found → switch succeeds using User B's identity
- JWT: `CurrentTenantID = BH Premium`, `PrimaryTenantID = Butler Homes [1f5ad259]`
- RLS: `app.current_tenant_id = BH Premium` → all queries scoped correctly

**What works:** Login, switching, data access — all functional.
**What's awkward:** User A (pending) creates a phantom duplicate. CEO has 2 user_ids in the system.

---

## Scenario 2: francoisezorogou@gmail.com Gets Invited to a 3rd Org as Agency Manager

**Action:** Agency admin of "NewCorp" invites `francoisezorogou@gmail.com` as `agency_manager`.

**What happens (with our Phase 3c code):**
1. `AcceptInvitation` → `FindByEmail(email, NewCorp tenant)` → not found
2. `FindByEmailGlobal` → finds User C (active in AGIRE Group SARL)
3. Auto-link: creates Membership F → NewCorp with role `agency_manager`
4. Frontend shows "Link Account" UI → user clicks → membership created

**Result:**
```
francoisezorogou@gmail.com
  ├─ User C (active)   in AGIRE Group SARL   role: property_owner
  ├─ User D (active)   in UAT LLC            role: property_owner
  ├─ Membership C → AGIRE Group SARL         role: property_owner (backfill)
  ├─ Membership D → UAT LLC                  role: property_owner (backfill)
  └─ Membership F → NewCorp                  role: agency_manager  ← NEW
```

**Login experience:**
- Logs in → `FindAllByEmail` returns User C + User D (2 records)
- `discoverMembershipOnlyTenants` finds Membership F (NewCorp)
- Tenant selector shows: AGIRE Group SARL, UAT LLC, NewCorp
- User selects NewCorp

**Switching to NewCorp:**
- Path A → no user record → falls through
- Path B (membership) → Membership F found → switch using User C's identity
- JWT: `CurrentTenantID = NewCorp`, roles come from User C (property_owner)

**Problem: Wrong role in JWT.** The user is `agency_manager` in NewCorp (per membership), but the JWT carries `property_owner` from User C. The membership has `role_id` pointing to the correct agency_manager role, but the current code uses User C's role for JWT generation, not the membership's role.

**Impact:** User sees the owner portal UI instead of the agency dashboard. Permissions are wrong. Data access may be incorrect.

**Fix needed:** When switching via membership path, the JWT role must come from `membership.role_id`, not from `user.PrimaryRole`.

---

## Scenario 3: Same User, Same Role, 5 Organizations

**Action:** Platform admin creates 5 agencies over time, all with `admin@biggroup.com`.

**What happens:**
- 1st tenant: Full activation → User record created, Membership backfilled
- 2nd–5th tenants: Auto-link → Membership created, notification email sent

**Result:**
```
admin@biggroup.com
  ├─ User X (active) in Agency 1   ← home tenant, has password
  ├─ Membership 1 → Agency 1       ← backfill
  ├─ Membership 2 → Agency 2       ← auto-link
  ├─ Membership 3 → Agency 3       ← auto-link
  ├─ Membership 4 → Agency 4       ← auto-link
  └─ Membership 5 → Agency 5       ← auto-link
```

**Login:** Single user record → `FindAllByEmail` returns 1 user → `discoverMembershipOnlyTenants` finds 4 extra → tenant selector shows all 5. Works correctly.

**Switching:** Each switch goes through membership path → uses User X's identity. JWT role is User X's role (agency_owner from Agency 1) regardless of which agency is selected.

**Problem:** Same as Scenario 2 — role comes from User X, not from the membership. If all 5 memberships have the same role (agency_owner), this works fine. If one membership has a different role (e.g. `property_manager` in Agency 4), the wrong UI/permissions are applied.

**Password:** Single password. Change once, works everywhere. No divergence.

---

## Scenario 4: Existing Duplicate User Changes Password

**Action:** `francoisezorogou@gmail.com` changes password while logged into AGIRE Group SARL.

**What happens:**
- Password change updates User C's `password_hash`
- User D (in UAT LLC) still has the old password
- Next login: `FindAllByEmail` returns both users, verifies password against both → either old or new password works (any match succeeds)
- If user later changes password in UAT LLC, User D gets a different new password

**Result:** Password divergence. User can log in with either password, but it's confusing.

**With 5 orgs (Scenario 3):** Single user record, single password. No divergence. Only legacy duplicates have this issue.

---

## Scenario 5: Agency Admin Suspends User From One Org

**Action:** Agency admin of UAT LLC wants to remove `francoisezorogou@gmail.com` from their org.

**For legacy duplicate (User D):**
- Admin deactivates User D → `status = 'inactive'`
- `find_user_tenant_ids_by_email` only returns active users → UAT LLC disappears from switcher
- User C (AGIRE Group SARL) is unaffected
- Works correctly

**For membership-based user (Scenario 3, Agency 4):**
- Admin suspends Membership 4 → `status = 'suspended'`
- `find_user_memberships_by_email` only returns active memberships → Agency 4 disappears from switcher
- Other memberships unaffected
- Works correctly

---

## Summary: What Works and What Breaks

| Scenario | Login | Switch | Correct Role | Password | Status |
|----------|:-----:|:------:|:------------:|:--------:|--------|
| New user, single org | OK | N/A | OK | OK | Clean |
| New user, 5 orgs (same role) | OK | OK | OK | OK | Clean |
| New user, 3 orgs (different roles) | OK | OK | **WRONG** | OK | **Needs fix** |
| Legacy duplicate, same role | OK | OK | OK | Divergence possible | Acceptable |
| Legacy duplicate, invited to new org with different role | OK | OK | **WRONG** | Divergence (legacy only) | **Needs fix** |
| User suspension (legacy) | OK | OK | OK | OK | Clean |
| User suspension (membership) | OK | OK | OK | OK | Clean |

---

## The One Fix Required for Option A

The membership path in `SwitchTenant()` currently does:

```go
return s.generateSwitchResponse(ctx, user, targetTenantID, primaryTenantID)
```

This uses the primary user's role for JWT generation. It must instead load the role from the membership:

```go
// Load role from membership
membership, _ := s.membershipRepo.FindByUserAndTenant(ctx, user.ID, targetTenantID)
if membership != nil && membership.RoleID != nil {
    role, _ := s.roleRepo.FindByID(ctx, *membership.RoleID)
    if role != nil {
        // Override user's role for this JWT
        user.PrimaryRole = role  // or pass role separately to generateSwitchResponse
    }
}
return s.generateSwitchResponse(ctx, user, targetTenantID, primaryTenantID)
```

**Without this fix:** Option A works perfectly for same-role multi-org users (the majority case — agency owners managing multiple agencies). It breaks for mixed-role users (e.g. property_owner in one org, agency_manager in another).

**With this fix:** Option A handles all scenarios correctly.

---

## Long-Term Trajectory

```
Year 1 (now):
  - 2 legacy duplicates
  - New users get memberships automatically
  - Same-role multi-org works out of the box
  - Mixed-role multi-org works after the one fix above

Year 2+:
  - Legacy duplicates become a smaller % of total users
  - Optional cleanup: merge legacy duplicates, delete extra records
  - users.tenant_id stays as "home tenant" — no harm
  - Membership model handles all multi-org complexity
```

The dual-path code (legacy + membership) adds ~20 lines of fallback logic in `SwitchTenant` and `GetAvailableTenants`. This is stable, tested, and doesn't grow — it's the same 20 lines whether there are 2 or 200 legacy duplicates.
