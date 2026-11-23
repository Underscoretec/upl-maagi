# Owner Revenue Data Flow — Fix for Bug #254

**Date:** 2026-05-02
**Status:** Proposal — awaiting approval
**Bug:** #254 — Owner statistics: monthly_revenue always zero

---

## Problem

`GET /api/v1/owners/:id/properties/stats` returns `monthly_revenue` using the property's `CurrentValue` (market valuation, e.g. 50,000,000 XOF) instead of actual rent income. After the initial fix removed the wrong data source, it now returns `0`.

## Architecture Principle

**All financial data flows through the financial module.** The property module should not query leases, payments, or revenue directly. The current data flow is:

```
Frontend Dashboard
  ├─ Property data  → Property Module (counts, status, occupancy)
  ├─ Revenue data   → Financial Module (collected rent, commissions, expenses)
  └─ Owner summary  → Owner Module (aggregates both via GetOwnerAnalytics)
```

## Current State

### What already works

| Endpoint | Module | Revenue Data | Status |
|----------|--------|-------------|--------|
| `GET /owners/me/analytics` | Owner | Monthly revenue from active leases (SUM of `lease.monthly_rent`) | Working correctly |
| `GET /owners/me/analytics` | Owner | 6-month revenue trend from actual payments | Working correctly |
| `GET /owners/me/home` | Owner | Revenue from `rental_income` entries | Working correctly |
| `GET /reporting/...` | Reporting | Revenue aggregations | Working correctly |
| `SSE /sse/financial` | Financial | Real-time revenue updates | Working correctly |

### What's broken

| Endpoint | Module | Revenue Data | Status |
|----------|--------|-------------|--------|
| `GET /owners/:id/properties/stats` | Property | `monthly_revenue` | Returns 0 (was returning property valuation before fix) |

## Root Cause

`GetPropertyOwnerStats` in the property module tried to compute revenue independently by summing `property.CurrentValue` — a property valuation field, not rent. The property module has no access to lease or payment data (correct DDD boundary), so it can't compute revenue.

## Proposed Fix

### Option A: Remove `monthly_revenue` from property stats (Recommended)

The property stats endpoint should return **property-related metrics only** — not financial data. Remove `monthly_revenue` from the response and let the frontend source revenue from the owner analytics endpoint which already works correctly.

**Backend change:**
- `GetPropertyOwnerStats` — remove `monthly_revenue` from the response map (it's already 0 after the initial fix)
- Or keep the field as `0` with a `revenue_source` field pointing to the correct endpoint

**Frontend change:**
- The owner dashboard should call **both**:
  - `GET /owners/:id/properties/stats` → property counts, occupancy, units
  - `GET /owners/me/analytics` → monthly revenue, revenue trend
- Or consolidate into a single call to `/owners/me/analytics` which already has all the data

**Effort:** Small — remove field or redirect frontend.

### Option B: Add revenue to property stats via the financial module

If the property stats endpoint MUST include revenue (for backward compatibility), add a cross-module interface:

```go
// In the property module — interface definition
type OwnerRevenueProvider interface {
    GetMonthlyRevenue(ctx context.Context, ownerID, tenantID domain.ID) (int64, string, error)
}

// In the financial module — implementation
func (s *RevenueService) GetMonthlyRevenue(ctx context.Context, ownerID, tenantID domain.ID) (int64, string, error) {
    // Query active lease monthly rents for this owner's properties
    // Same query as owner_portal_repository.go:1770-1777
}
```

Wire via dependency injection at bootstrap — the property service receives the interface, the financial module provides the implementation.

**Effort:** Medium — new interface, implementation, bootstrap wiring.

### Option C: Consolidate into the owner module endpoint

The owner module's `GetOwnerAnalytics` already returns everything the frontend needs:
- `total_properties`, `total_units`, `occupied_units`, `occupancy_rate`
- `monthly_revenue` (from active leases — correct)
- `revenue_trend` (6-month actual payments — correct)
- `occupancy_trend` (6-month occupancy — correct)

The property module's `GetPropertyOwnerStats` is redundant — it returns the same property/occupancy data but with wrong revenue. The frontend could stop calling the property endpoint entirely and use the owner analytics endpoint as the single source.

**Effort:** Small — frontend routing change only.

## Recommendation

**Option A** for immediate fix (remove the misleading field), with **Option C** as the follow-up (consolidate into the owner analytics endpoint which already works correctly).

The key principle: **don't duplicate financial data across modules**. The owner analytics endpoint already does it right — let it be the source of truth.

## Existing Revenue Infrastructure

For reference, the system already has comprehensive revenue tracking:

| Component | Location | Data |
|-----------|----------|------|
| Owner analytics (projected) | `owner_portal_repository.go:1770` | SUM of `lease.monthly_rent` for active leases |
| Owner analytics (actual) | `owner_portal_repository.go:1789` | SUM from `rent_payments` where `status = 'paid'` |
| Revenue service | `financial/application/services/` | Revenue CRUD + statistics |
| Revenue repository | `financial/infrastructure/repositories/revenue_repository.go` | Monthly revenue, trends, projections |
| Real-time updates | `SSE /sse/financial` | Live revenue notifications |
| Reporting | `GET /reporting/...` | Aggregated financial reports |
| Dashboard KPIs | `useDashboardRealtimeKPIs.ts` | Frontend real-time revenue display |
