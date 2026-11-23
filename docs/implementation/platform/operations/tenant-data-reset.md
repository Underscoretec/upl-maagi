# Tenant Data Reset Operation

## Overview

The tenant data reset operation permanently deletes **all data** for a given tenant while preserving the tenant record itself. This allows system administrators to clear a tenant's data without having to recreate the tenant, its configuration, or its users.

## API Endpoint

```
POST /api/v1/tenants/:id/reset
```

**Authorization**: System Administrator only (SystemAdminOnlyMiddleware)

### Request Body

```json
{
  "reason": "Testing data cleanup after QA cycle",
  "confirmation": "MAAGI Demo Company"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `reason` | string | Yes | Audit trail reason for the reset |
| `confirmation` | string | Yes | Must exactly match the tenant's name (server-side validation) |

### Response

```json
{
  "success": true,
  "data": {
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "tables_reset": 45,
    "rows_deleted": {
      "audit_management.audit_events": 1234,
      "financial.payments": 56,
      "rental.leases": 12,
      "property.properties": 8
    }
  }
}
```

## Safety Guards

1. **System tenant protection**: The system tenant (`00000000-0000-0000-0000-000000000001`) cannot be reset. The operation returns an error if attempted.
2. **Name confirmation**: The `confirmation` field must exactly match the tenant name (case-sensitive). This prevents accidental resets.
3. **Transactional**: The entire reset runs inside a single database transaction. If any phase fails, all changes are rolled back.
4. **Audit reason**: A reason is required and logged for compliance/audit purposes.

## Deletion Phases

Data is deleted in strict FK-dependency order (children before parents) across 12 phases:

| Phase | Schema | Tables | Description |
|-------|--------|--------|-------------|
| 1 | `audit_management` | `audit_events` | Audit trail records |
| 2 | `messaging` | `messages`, `conversation_participants`, `conversations` | Communication records |
| 3 | `financial` | `ledger_entries`, `renter_accounts`, `owner_accounts`, `agency_accounts`, `invoice_items`, `invoices`, `payments`, `transactions`, `commissions`, `revenues`, `recurring_invoice_schedules` | Financial records |
| 4 | `tax` | `tax_documents`, `tax_installments`, `tax_payments`, `tax_declarations`, `property_assessments`, `tax_accounts` | Tax management |
| 5 | `maintenance` | `preventive_schedules`, `contractors`, `maintenance_requests`, `work_orders` | Maintenance records |
| 6 | `rental` | `prospect_lifecycle_events`, `vetting_workflows`, `prospects`, `lease_amendments`, `lease_transfers`, `lease_parties`, `lease_renewals`, `rent_payments`, `renter_profiles`, `leases`, `bulk_import_records`, `bulk_import_jobs` | Rental/lease records |
| 7 | `owner` | `owner_statements`, `owner_rental_incomes`, `owner_adjustments`, `owner_payments`, `owner_financial_accounts`, `agreement_amendments`, `management_agreements`, `owner_documents`, `property_owners`, `owners` | Owner management |
| 8 | `property` | `property_images`, `property_documents`, `sales_offers`, `property_viewings`, `sales_listings`, `rental_listings`, `properties` | Property records |
| 9 | `documents_management` | `documents`, `template_versions`, `templates`, `brand_settings` | Document management |
| 9 | `files` | `files` | File storage records |
| 10 | `engagement` | `engagements` | Engagement records |
| 11 | `import_management` | `import_jobs` | Import job history |
| 12 | `auth` | `refresh_tokens`, `sessions`, `login_attempts` | Auth tokens/sessions |
| 12 | `user_management` | `onboarding_progress`, `user_roles`, `role_audit_log`, `team_invitations`, `users` | User records |
| 12 | `tenant` | `registrations` | Tenant registrations (tenant record preserved) |

## What is NOT Deleted

- The **tenant record** itself (name, domain, settings, configuration)
- **Workflow definitions** (these are platform-level, not tenant-scoped data)
- **System-level configuration** (roles, permissions templates)

## Frontend UI

The reset operation is accessible from the **Tenant Operations Center** (`/system/operations-center`):

1. Click the reset icon (circular arrows) on a tenant row
2. A modal appears with two-step confirmation:
   - Enter a reason for the reset
   - Type the tenant's exact name to confirm
3. On success, a toast notification confirms the operation with a summary
4. The tenant list refreshes automatically

## Testing

### Manual Testing Steps

1. Log in as `sysadmin@maagi.com` (password: `password123`)
2. Navigate to **Tenant Operations Center**
3. Click the reset icon on a non-system tenant (e.g., "MAAGI Demo Company")
4. Enter a reason and type the tenant name to confirm
5. Verify the success toast shows the number of tables cleared
6. Verify the tenant still appears in the list (record preserved)
7. Verify data modules are empty for that tenant

### Edge Cases to Test

- Attempting to reset the system tenant (should be rejected)
- Mismatching the tenant name in confirmation (button stays disabled)
- Resetting a tenant with no data (should succeed with 0 rows)
- Network failure during reset (transaction should roll back)

### Backend Verification

```bash
# Check tenant still exists after reset
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/tenants/$TENANT_ID

# Verify data is cleared (e.g., properties)
curl -H "Authorization: Bearer $TOKEN" \
  -H "X-Tenant-ID: $TENANT_ID" \
  http://localhost:8080/api/v1/properties
# Should return empty list

# Check database directly
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT COUNT(*) FROM property.properties WHERE tenant_id = '$TENANT_ID';"
```

## Implementation Files

| Component | File |
|-----------|------|
| Service method | `internal/modules/tenant/application/services/tenant_service.go` |
| HTTP handler | `internal/modules/tenant/presentation/handlers/tenant_handler.go` |
| Route registration | `internal/modules/tenant/presentation/routes/tenant_routes.go` |
| Frontend API | `frontend/maagi-ui/src/features/tenants/services/tenantApiService.ts` |
| Frontend UI | `frontend/maagi-ui/src/features/tenants/views/TenantOperationsCenterView.vue` |
| i18n (EN) | `frontend/maagi-ui/src/locales/enhanced/en/tenant.json` |
| i18n (FR) | `frontend/maagi-ui/src/locales/enhanced/fr/tenant.json` |
| OpenAPI spec | `docs/api/openapi.yaml` |
