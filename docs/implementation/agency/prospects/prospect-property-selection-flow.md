# Prospect Property Selection — End-to-End Trace

**Date:** 2026-05-27
**Status:** Documentation — captures current behaviour after the upfront-filter fix
**Related:** `prospect-approval-document-flow.md` (sibling doc covering the post-approval document generation path), bug-fix work that added `has_active_engagement` plumbing.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-27 | Initial document. Traces the full picker → backend → SQL chain for the prospect's "Add visit properties" flow, after the upfront filter on `has_active_engagement=rental` was added to prevent properties without a rental engagement from being selectable. Covers the three endpoints involved in one picker session. |

---

## TL;DR

When the user picks properties on a prospect (the "Schedule visit" / `interested_properties` flow):

1. `PropertySelectorModal` opens with `engagement-type="rental"`.
2. It calls **`GET /api/v1/properties?has_active_engagement=rental&limit=100`**.
3. Backend SQL filter excludes any property that lacks an `active` row in `engagement.engagements` with `engagement_type='rental'`.
4. On row expand, the modal lazy-loads units via **`GET /api/v1/properties/:id/units`**.
5. On confirm, the prospect's `interested_properties` array is saved via **`PUT /api/v1/rental/prospects/:id`**.

The decisive filter is the **SQL `EXISTS`** at the repository layer. Everything upstream (handler → service → API client → modal prop) is plumbing. To extend this picker to a different prospect type (e.g. sales prospects), the only change anywhere in the chain is to pass `engagement-type="sales"` on the consuming view's `<PropertySelectorModal>`.

---

## 1. UI trigger

**View:** `frontend/maagi-ui/src/features/prospects/views/ProspectDetailView.vue:368-376`

```vue
<PropertySelectorModal
  :is-open="showVisitPropertySelector"
  :selected-property-ids="currentProspect?.interested_properties || []"
  :max-selections="3"
  :filter-status="['available', 'partially_rented']"
  engagement-type="rental"
  @close="showVisitPropertySelector = false"
  @confirm="handleVisitPropertiesSelected"
/>
```

Two filters work together here:
- `filterStatus` — applied **client-side** after the fetch returns, restricts the displayed list to property statuses the UI cares about (`available`, `partially_rented`).
- `engagement-type="rental"` — passed **through to the backend** as a query param; the BE filters out anything without an active rental engagement before sending rows over the wire.

## 2. Modal fetches properties

**Component:** `frontend/maagi-ui/src/shared/components/PropertySelectorModal.vue:491`

```ts
async function fetchProperties() {
  loading.value = true
  try {
    // has_active_engagement (when set) is enforced server-side so flows that
    // REQUIRE an engagement type (e.g. rental → lease creation) never surface
    // ineligible properties in the picker.
    const apiFilters: Record<string, any> = { limit: 100 }
    if (props.engagementType) {
      apiFilters.has_active_engagement = props.engagementType
    }
    const result = await propertyApi.getProperties(apiFilters)
    const allowedStatuses = new Set(props.filterStatus)
    allProperties.value = allowedStatuses.size > 0
      ? result.properties.filter(p => allowedStatuses.has(p.status))
      : result.properties
  } catch (err) {
    console.error('PropertySelectorModal: failed to fetch properties', err)
    allProperties.value = []
  } finally {
    loading.value = false
  }
}
```

Prop interface (`PropertySelectorModal.vue:351-364`):

```ts
interface Props {
  isOpen: boolean
  selectedPropertyIds?: string[]
  maxSelections?: number
  filterStatus?: string[]
  /**
   * Restrict results to properties that have at least one active engagement
   * of this type. Passed through to the backend as ?has_active_engagement=<type>.
   *  - 'rental'  → prospect-to-renter / lease creation
   *  - 'sales'   → sales-prospect flows
   * Omit (undefined) to keep the previous behaviour (no engagement filter).
   */
  engagementType?: string
}
```

## 3. API client → HTTP

**Service:** `frontend/maagi-ui/src/services/propertyApi.ts:147`

```ts
async getProperties(filters?: PropertyFilters): Promise<PropertyListResponse> {
  const queryParams = buildQueryParams(filters || {})
  const response = await this.client.get(`/properties?${queryParams}`)
  // … transform + return …
}
```

`buildQueryParams` (`apiClient.ts:551`) URL-encodes every key in the filters object — that's how `has_active_engagement=rental` reaches the wire without needing a typed field on `PropertyFilters`.

**Outgoing request:**
```
GET /api/v1/properties?has_active_engagement=rental&limit=100
Authorization: Bearer <jwt>
```

## 4. Backend handler

**Handler:** `internal/modules/property/presentation/handlers/property_handler.go:370`

Route is mounted under `/api/v1/properties` directly (the property module groups onto `authAPI` — no `/rental/` prefix here, unlike prospects).

Accepted query parameters (`:392-418`):

| Param | Type | Default | Notes |
|---|---|---|---|
| `limit`, `offset` | int | from `PaginationParams` | |
| `status` | string | none | Whitelisted (`available`, `partially_rented`, `rented`, …); 400 on invalid |
| `include` | csv | none | `units` triggers preload + a different repo method |
| `has_active_engagement` | enum | none | `rental` / `sales` / `tax`; SQL `EXISTS` filter |
| `has_available_unit` | bool | none | SQL `EXISTS` on `property.units` |
| `search` | string | none | LIKE on title/description/code/city/neighborhood |
| `ownerId` / `owner_id` | UUID | none | |

The handler parses `has_active_engagement` into a `*string` (nil = no filter):

```go
var hasActiveEngagementType *string
if engType := strings.TrimSpace(c.Query("has_active_engagement")); engType != "" {
    hasActiveEngagementType = &engType
}
```

Then routes to one of two service methods depending on `include`:
- Default → `propertyService.ListProperties(ctx, tenantID, …, hasActiveEngagementType, hasAvailableUnit)`
- `?include=units` → `propertyService.ListPropertiesWithUnits(…)` (same args + preload)

## 5. Service → repo

**Service:** `internal/modules/property/application/services/property_service.go:720`

```go
func (s *PropertyService) ListProperties(
    ctx context.Context, tenantID domain.ID, limit, offset int,
    statusFilter *propertyDomain.PropertyStatus,
    hasActiveEngagementType *string,
    hasAvailableUnit *bool,
) (*PropertiesResponse, error) {
    properties, total, err := s.propertyRepo.FindByTenantWithStatusFilter(
        ctx, tenantID, limit, offset, statusFilter, hasActiveEngagementType, hasAvailableUnit,
    )
    // … wrap + return …
}
```

Service is a thin pass-through. The actual filtering lives at the repo.

## 6. SQL — the actual gate

**Repository:** `internal/modules/property/infrastructure/repositories/property_repository.go:263-316`

```go
func (r *PropertyRepository) FindByTenantWithStatusFilter(
    ctx context.Context, tenantID domain.ID, limit, offset int,
    statusFilter *propertyDomain.PropertyStatus,
    hasActiveEngagementType *string,
    hasAvailableUnit *bool,
) ([]*propertyDomain.Property, int64, error) {
    query := database.GetDB(ctx, r.db).WithContext(ctx).
        Where("tenant_id = ?", tenantID)

    // Status filter (or default exclusion of inactive/terminated/sold)
    if statusFilter != nil {
        query = query.Where("property_status = ?", *statusFilter)
    } else {
        query = query.Where("property_status NOT IN (?)", []propertyDomain.PropertyStatus{
            propertyDomain.PropertyStatusInactive,
            propertyDomain.PropertyStatusTerminated,
            propertyDomain.PropertyStatusSold,
        })
    }

    // ★ The engagement-type gate
    if hasActiveEngagementType != nil && *hasActiveEngagementType != "" {
        query = query.Where(
            `EXISTS (
                SELECT 1 FROM engagement.engagements e
                 WHERE e.property_id    = properties.id
                   AND e.tenant_id      = properties.tenant_id
                   AND e.engagement_type = ?
                   AND e.status         = 'active'
            )`,
            *hasActiveEngagementType,
        )
    }

    // Optional unit-level filter
    if hasAvailableUnit != nil && *hasAvailableUnit {
        query = query.Where(
            `EXISTS (
                SELECT 1 FROM property.units u
                 WHERE u.property_id = properties.id
                   AND u.tenant_id   = properties.tenant_id
                   AND u.status      = ?
            )`,
            propertyDomain.UnitStatusAvailable,
        )
    }

    // Count + paginate + preload + return …
}
```

For a property to appear in the picker for a rental prospect, it must satisfy **all** of:
- `tenant_id` matches the caller's tenant (RLS-aware via `database.GetDB(ctx, r.db)`).
- `property_status` is not in `{inactive, terminated, sold}` (default exclusion) OR matches the explicit `?status=` filter when one is set.
- At least one row exists in `engagement.engagements` with the same tenant + property, `engagement_type='rental'`, `status='active'`.
- (If `?has_available_unit=true`) At least one row in `property.units` with `status='available'`.

The companion method `FindByTenantWithStatusFilterAndOptions` (`:318`) applies the exact same filter set when `?include=units` is requested.

## 7. Per-property unit lookup (lazy)

When the user clicks to expand a property card in the picker, units are loaded on demand instead of pre-fetched for every property:

`PropertySelectorModal.vue:524` →

```
GET /api/v1/properties/:id/units
```

Handled by a separate route on `PropertyHandler`. Returns the units array (unfiltered — UI may further filter to available units depending on the parent prop set).

## 8. Save selection

When the user clicks **Confirm**, the picker emits the selection back to the prospect view, which writes the array to the prospect record:

`ProspectDetailView.vue:1004` (in `handleVisitPropertiesSelected`):

```ts
await updateProspect(prospectId.value, {
  interested_properties: properties.map(p => p.propertyId)
})
```

This is a standard prospect update:

```
PUT /api/v1/rental/prospects/:id
Content-Type: application/json

{ "interested_properties": ["<uuid>", "<uuid>", …] }
```

The error path now toasts via `apiErrorMessage` + `useToast` (see `prospects.errors.saveInterestedPropertiesFailed` in the locales).

## Sequence summary

```
[FE]  open picker (engagement-type="rental")
      └─ PropertySelectorModal.fetchProperties()
         └─ GET /api/v1/properties?has_active_engagement=rental&limit=100
            ↓
[BE]  PropertyHandler.ListProperties
      └─ PropertyService.ListProperties
         └─ PropertyRepository.FindByTenantWithStatusFilter
            └─ WHERE tenant_id = $1
               AND property_status NOT IN ('inactive','terminated','sold')
               AND EXISTS (
                 SELECT 1 FROM engagement.engagements e
                  WHERE e.property_id = properties.id
                    AND e.engagement_type = 'rental'
                    AND e.status = 'active'
               )
            ↓
[FE]  Apply client-side filter on UI statuses (available, partially_rented)
      Render checkbox list of properties

[FE]  User expands a property
      └─ GET /api/v1/properties/:id/units
            ↓
[BE]  PropertyHandler.GetUnits → returns units array

[FE]  User clicks Confirm
      └─ updateProspect(prospectId, { interested_properties: [...] })
         └─ PUT /api/v1/rental/prospects/:id
```

## Endpoints exercised per picker session (recap)

| # | Method + path | When |
|---|---|---|
| 1 | `GET /api/v1/properties?has_active_engagement=rental&limit=100` | Modal opens |
| 2 | `GET /api/v1/properties/:id/units` | User expands a property row (lazy) |
| 3 | `PUT /api/v1/rental/prospects/:id` body `{ interested_properties: [...] }` | User clicks Confirm |

## Why the engagement filter lives at the SQL level (not client-side)

Earlier versions of the picker did all the filtering in the modal after fetching every property. That's how property `U6ESX-HJRDQ-Y` (Villa en chantier — `Disponible` status, no rental engagement) ended up clickable: it passed the client-side status filter, then failed downstream at lease creation with `ErrNoRentalEngagement` → 409. Moving the engagement check to a server-side `EXISTS` clause:
1. Keeps the picker honest — users only see properties the next step can actually use.
2. Avoids transferring ineligible rows over the wire.
3. Reuses the same gate for any future server (admin UI, scripts) that hits `/api/v1/properties?has_active_engagement=rental`.

The client-side `filterStatus` filter stays as a secondary UX-level filter (status display labels), not a correctness filter.

## Extending to other prospect types

To enable a sales-prospect picker (or any other engagement-typed flow):

1. In the consuming view, change `engagement-type="rental"` → `engagement-type="sales"` on the `<PropertySelectorModal>`.
2. (No backend change needed.) The repo's `EXISTS` clause already takes whatever string is passed, and the `engagement.engagement_type` column accepts the value.

Other engagement types currently recognised: `rental`, `sales`, `tax` (per the handler's Swagger `Enums` doc at `property_handler.go:362`).
