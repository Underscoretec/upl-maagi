# Lease CSV Export — Proposal

**Date:** 2026-05-04
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).

## Revision History

| Date | Change |
|------|--------|
| 2026-05-04 | Initial draft — `GET /api/v1/rental/leases/export` joining lease + renter + property + unit + fees, with toggleable column families. |
| 2026-05-10 | Extended scope to also serve as the **single bundle export** for legacy migration (per `docs/proposals/agency/bulk-import/legacy-migration/legacy-id-persistence-and-payment-resolver.md`). Added: owner column family (`include_owner=true`); legacy ID columns gated by `include_legacy_ids=true` covering `legacy_owner_id`, `legacy_property_id`, `legacy_unit_id`, `legacy_renter_id`, `legacy_lease_id`, `legacy_lease_number`; `active_only=true` shorthand for the common case. The single denormalised lease export now replaces five separate per-entity exports for the migration use case. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `LeaseHandler.ExportLeasesCSV` (`lease_handler.go:124`) — lease+renter+property+owner cols. Tracked in docs/BACKLOG.md §C. |

---

## Problem

There is no way to bulk-export lease data from MAAGI. Agencies need this for:
- **Reporting** — portfolio overview in spreadsheets, sharing with owners or accountants
- **Migration** — extracting data before moving to another system or merging tenants
- **Audit** — reconciling leases against property registers or tax filings
- **Re-import** — round-tripping (export → modify → re-import) for bulk corrections

The renter export was just enhanced to include `renter_code`, `status`, `verification_status`, employment info, and ID details. A matching lease export would complete the picture.

---

## Proposed Endpoint

```
GET /api/v1/rental/leases/export
```

### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `status` | string | (all) | Filter: `draft`, `active`, `expired`, `terminated`, `renewed` |
| `active_only` | bool | `false` | Shorthand for `status=active`. Mutually exclusive with `status` (if both set, `status` wins). Common for the legacy-migration bundle use case. |
| `property_id` | uuid | (all) | Filter by property |
| `include_fees` | bool | `true` | Include recurring/one-time fee columns |
| `include_renter` | bool | `true` | Include renter name, code, email, phone |
| `include_property` | bool | `true` | Include property name, code, address |
| `include_owner` | bool | `false` | Include owner name, code, email — sourced via `properties.owner_id`. Required for the legacy-migration bundle since payment files carry `legacy_owner_id`. |
| `include_legacy_ids` | bool | `false` | Include the persisted `legacy_*_id` columns for every entity in the row. Permission-gated (`tenant.bulk_import`) because legacy IDs are an internal data-migration artefact. |

### Response

`Content-Type: text/csv` with `Content-Disposition: attachment; filename=leases_export_YYYY-MM-DD.csv`

### CSV Columns

#### Core Lease Fields (always included)

| Column | Source | Example |
|--------|--------|---------|
| `lease_id` | `leases.id` | `550e8400-...` |
| `lease_number` | `leases.lease_number` | `L-2025-0042` |
| `status` | `leases.status` | `active` |
| `lease_type` | `leases.lease_type` | `residential` |
| `start_date` | `leases.start_date` | `2025-01-01` |
| `end_date` | `leases.end_date` | `2025-12-31` |
| `signed_date` | `leases.signed_at` | `2024-12-20` |
| `move_in_date` | `leases.move_in_date` | `2025-01-01` |
| `monthly_rent` | `leases.monthly_rent.amount` | `350000` |
| `currency` | `leases.monthly_rent.currency` | `XOF` |
| `security_deposit` | `leases.security_deposit.amount` | `700000` |
| `total_monthly_charges` | Computed: rent + recurring fees | `360000` |
| `payment_day` | `lease_terms.payment_day` | `1` |
| `payment_frequency` | `lease_terms.payment_frequency` | `monthly` |
| `grace_period_days` | `lease_terms.grace_period_days` | `5` |
| `late_fee_percentage` | `lease_terms.late_fee_percentage` | `200` (basis pts) |
| `auto_renewal` | `lease_terms.auto_renewal` | `true` |
| `termination_date` | `leases.termination_date` | `` |
| `termination_reason` | `leases.special_conditions` | `` |
| `created_at` | `leases.created_at` | `2024-12-15` |

#### Renter Fields (when `include_renter=true`)

| Column | Source | Example |
|--------|--------|---------|
| `renter_id` | `renters.id` | `660e8400-...` |
| `renter_code` | `renters.renter_code` | `R-ABCDE` |
| `renter_name` | `renters.DisplayName()` | `Amadou Diallo` |
| `renter_email` | `renters.email` | `amadou@example.com` |
| `renter_phone` | `renters.phone` | `+2250700000000` |
| `renter_type` | `renters.renter_type` | `individual` |

#### Property Fields (when `include_property=true`)

| Column | Source | Example |
|--------|--------|---------|
| `property_id` | `properties.id` | `770e8400-...` |
| `property_code` | `properties.property_code` | `P-VILLA1` |
| `property_name` | `properties.title` | `Villa Cocody` |
| `property_address` | `properties.address.street` | `Rue des Jardins, Cocody` |
| `unit_id` | `units.id` | `880e8400-...` |
| `unit_number` | `units.unit_number` | `A-101` |

#### Owner Fields (when `include_owner=true`)

Sourced via `properties.owner_id`. Required for the legacy-migration bundle: legacy payment files carry the legacy owner identifier (`idpro` in the Butler export), so the pre-processor needs the `legacy_owner_id ↔ owner_code` link in the same row.

| Column | Source | Example |
|--------|--------|---------|
| `owner_id` | `owners.id` | `990e8400-...` |
| `owner_code` | `owners.owner_code` | `O-XYZ12` |
| `owner_name` | Computed: `company_name` for non-individuals, else `first_name + ' ' + last_name` | `YAPO Assamoi Robert` |
| `owner_email` | `owners.email` | `yapo@example.com` |
| `owner_type` | `owners.owner_type` | `individual` |

#### Legacy ID Fields (when `include_legacy_ids=true`)

Each `legacy_*_id` is sourced from the corresponding entity's `metadata` (or `import_metadata`) JSONB key, which the legacy combo import populates per `docs/proposals/agency/bulk-import/legacy-migration/legacy-id-persistence-and-payment-resolver.md` Phase A. Empty when the entity wasn't legacy-imported.

| Column | Source | Notes |
|--------|--------|-------|
| `legacy_lease_id` | `leases.metadata->>'legacy_lease_id'` | Optional even within legacy-imported leases — only present if the customer's source system tracked leases as first-class. |
| `legacy_lease_number` | `leases.metadata->>'legacy_lease_number'` | Same — alternative to `legacy_lease_id` when only a human-readable number existed. |
| `legacy_renter_id` | `renters.metadata->>'legacy_renter_id'` | Required by the payment resolver when no `legacy_lease_id` is available. |
| `legacy_property_id` | `properties.import_metadata->>'legacy_property_id'` | Required by the payment resolver. |
| `legacy_unit_id` | `units.import_metadata->>'legacy_unit_id'` | Resolves the multi-lease ambiguity for renters with multiple leases on the same property. |
| `legacy_owner_id` | `owners.metadata->>'legacy_owner_id'` | Already populated for every legacy-imported owner (verified 112/112 for Butler Homes). |

These columns are emitted alongside the regular `*_id` columns so the bundle can be loaded into a single dictionary on the pre-processor side: keyed on the legacy ID, valued on the MAAGI ID/code.

#### Fee Fields (when `include_fees=true`)

| Column | Source | Example |
|--------|--------|---------|
| `recurring_fees` | `metadata.fees.recurring_fees` | `Maintenance:10000,Gardening:5000` |
| `one_time_fees` | `metadata.fees.one_time_fees` | `Agency Fee:175000` |

Fees are serialized as `Name:Amount` pairs, comma-separated within the cell. This matches the import format used by `LegacyComboImportProcessor`.

---

## Implementation Estimate

| Component | Effort |
|-----------|--------|
| Handler: `ExportLeasesCSV` with query building | 1.5h |
| SQL: JOIN across leases, renters, properties, units, owners | 1.5h |
| Fee serialization (JSONB → `Name:Amount` pairs) | 30min |
| `active_only` shorthand + `include_owner` + `include_legacy_ids` flags | 30min |
| Permission gate on `include_legacy_ids` (`tenant.bulk_import`) | 30min |
| Route registration + API spec update | 15min |
| Unit test (column count, fee serialization, filters, legacy_id gating) | 1.5h |
| **Total** | **~6h** |

---

## Implementation Approach

### Handler Pattern

Follow the same pattern as the renter export (now using `encoding/csv`):

```go
func (h *LeaseHandler) ExportLeasesCSV(c *gin.Context) {
    tenantID := getTenantID(c)
    status := c.Query("status")
    propertyID := c.Query("property_id")
    includeFees := c.DefaultQuery("include_fees", "true") == "true"
    includeRenter := c.DefaultQuery("include_renter", "true") == "true"
    includeProperty := c.DefaultQuery("include_property", "true") == "true"

    // Query leases with JOINs based on include flags
    leases := repo.ListLeasesForExport(ctx, tenantID, filters)

    // Write CSV with encoding/csv
    var buf bytes.Buffer
    w := csv.NewWriter(&buf)
    w.Write(buildHeaders(includeFees, includeRenter, includeProperty))
    for _, lease := range leases {
        w.Write(buildRow(lease, includeFees, includeRenter, includeProperty))
    }
    w.Flush()

    c.Header("Content-Disposition", "attachment; filename=leases_export_YYYY-MM-DD.csv")
    c.Data(http.StatusOK, "text/csv", buf.Bytes())
}
```

### Route

```go
leases.GET("/export", leaseHandler.ExportLeasesCSV) // Before /:id to avoid conflict
```

### SQL Query

Single query with LEFT JOINs to avoid N+1. Owner JOIN + legacy-ID expressions are added when their respective `include_*` flags are set:

```sql
SELECT
    l.id, l.lease_number, l.status, l.lease_type,
    l.start_date, l.end_date, l.signed_at, l.move_in_date,
    (l.monthly_rent->>'amount')::numeric AS monthly_rent,
    COALESCE(l.monthly_rent->>'currency', 'XOF') AS currency,
    (l.security_deposit->>'amount')::numeric AS security_deposit,
    l.terms, l.metadata, l.termination_date, l.special_conditions,
    l.created_at,
    -- Renter fields
    r.id AS renter_id, r.renter_code, r.email AS renter_email,
    r.phone AS renter_phone, r.renter_type,
    r.first_name, r.last_name, r.company_name,
    -- Property fields
    p.id AS property_id, p.property_code, p.title AS property_name,
    p.address->>'street' AS property_address,
    u.id AS unit_id, u.unit_number,
    -- Owner fields (only when include_owner=true)
    o.id AS owner_id, o.owner_code, o.email AS owner_email, o.owner_type,
    o.first_name AS owner_first_name, o.last_name AS owner_last_name,
    o.company_name AS owner_company_name,
    -- Legacy IDs (only when include_legacy_ids=true)
    l.metadata->>'legacy_lease_id'              AS legacy_lease_id,
    l.metadata->>'legacy_lease_number'          AS legacy_lease_number,
    r.metadata->>'legacy_renter_id'             AS legacy_renter_id,
    p.import_metadata->>'legacy_property_id'    AS legacy_property_id,
    u.import_metadata->>'legacy_unit_id'        AS legacy_unit_id,
    o.metadata->>'legacy_owner_id'              AS legacy_owner_id
FROM rental.leases l
LEFT JOIN rental.renters r        ON r.id = l.renter_id
LEFT JOIN property.properties p   ON p.id = l.property_id
LEFT JOIN property.units u        ON u.id = l.unit_id
LEFT JOIN owner.owners o          ON o.id = p.owner_id            -- only when include_owner
WHERE l.tenant_id = ?
  AND l.deleted_at IS NULL
  AND (? = '' OR l.status = ?)
  AND (? = '' OR l.property_id::text = ?)
ORDER BY l.created_at DESC
LIMIT 10000
```

`active_only=true` collapses to `l.status = 'active'` when `status` is not also set.

### Fee Serialization

Parse `metadata.fees.recurring_fees` JSONB array into `Name:Amount` format:

```go
func serializeFees(fees []RecurringFee) string {
    parts := make([]string, 0, len(fees))
    for _, f := range fees {
        parts = append(parts, fmt.Sprintf("%s:%d", f.Name, f.Amount.Amount))
    }
    return strings.Join(parts, ",")
}
```

---

## Round-Trip Compatibility

The export format is designed to be compatible with the existing lease import processor (`LeaseImportProcessor` / `LegacyComboImportProcessor`):

| Export column | Import column | Notes |
|---------------|---------------|-------|
| `monthly_rent` | `lease_monthly_rent` | Same amount format (whole units) |
| `currency` | `lease_currency` | Same codes |
| `start_date` | `lease_start_date` | Same YYYY-MM-DD format |
| `end_date` | `lease_end_date` | Same format |
| `recurring_fees` | `lease_recurring_fees` | Same `Name:Amount` serialization |
| `payment_day` | `lease_payment_day` | Direct mapping |
| `renter_code` | `renter_code` | Renter resolution by code |
| `property_code` | `property_code` | Property resolution by code |

For a full round-trip, the agency would rename columns to match import headers. A future enhancement could add an `?export_format=import` query parameter that uses import-compatible column names directly.

---

## Alternatives Considered

### A. JSON Export (Rejected)

Could export as JSON for programmatic use. Rejected because:
- CSV is the standard for agency back-office workflows
- Excel/Google Sheets can open CSV directly
- JSON adds complexity without clear benefit for this use case

### B. XLSX Export (Deferred)

Could generate Excel files with multiple sheets (leases, payments, renters). Deferred because:
- Requires an XLSX library dependency
- CSV covers the primary use case
- Can be added later alongside CSV if needed

### C. Combined Export (Adopted, in this same endpoint)

The May-10 revision folded this into the lease export itself: with `include_owner=true&include_legacy_ids=true&active_only=true`, this single endpoint produces the denormalised bundle the legacy-migration pre-processor needs (lease + renter + property + unit + owner + legacy IDs in one row). No ZIP, no per-entity exports, no extra coordination needed.

### D. Five Per-Entity Bundle Exports (Rejected, May-10)

An earlier revision of the legacy-migration proposal called for five separate exports (owners, properties, units, renters, leases) which the pre-processor would join in memory. Rejected in favour of the denormalised single-file approach above because:
- Lease-grain output already carries every joined column the resolver needs.
- One file is simpler to download, archive, and version than five.
- The agency sees one click in the UI ("Export leases for migration") rather than five.
