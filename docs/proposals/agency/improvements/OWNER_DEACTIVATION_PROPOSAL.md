# Proposal: Owner Deactivation via UI

**Author:** Claude
**Date:** January 9, 2026
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Priority:** High

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `Owner.Deactivate` (`owner.go:323`) + `OwnerDetailView.vue`. Tracked in docs/BACKLOG.md §C. |

## 1. Executive Summary

This proposal addresses the ability to deactivate property owners from the UI, covering:
1. **Single Owner Deactivation** - Deactivate individual owners with reason tracking
2. **Bulk/Multiple Owner Deactivation** - Batch deactivation for multiple selected owners
3. **Import Process** - Support for `status` field during CSV import

---

## 2. Current State

### 2.1 Backend Capabilities (Already Implemented)

The backend **already supports** owner status management:

**Owner Domain Model** (`internal/modules/owner/domain/owner.go`):
```go
type Owner struct {
    // ...
    Status             string `json:"status" gorm:"column:status;default:'active'"`
    // ...
}

// Status values: 'active', 'inactive', 'suspended', 'deleted'

func (o *Owner) Activate(userID domain.ID) { ... }
func (o *Owner) Deactivate(userID domain.ID) { ... }
func (o *Owner) IsActive() bool { ... }
```

**Service Layer** (`internal/modules/owner/application/services/owner_service_facade.go`):
```go
if req.Status != nil {
    if *req.Status == "active" {
        owner.Activate(userID)
    } else if *req.Status == "inactive" {
        owner.Deactivate(userID)
    }
}
```

**Domain Events**: `OwnerStatusChangedEvent` is emitted on status changes.

**Database**: `owner.owners.status VARCHAR(50)` with constraint `CHECK (status IN ('active', 'inactive', 'suspended', 'deleted'))`

### 2.2 Current Limitations

| Area | Current State | Gap |
|------|---------------|-----|
| Single Deactivation | API supports via `PATCH /owners/:id` | No UI button/action |
| Bulk Deactivation | No API endpoint | No endpoint, no UI |
| Import | Defaults to `status='active'` | No `status` field in template |
| Reactivation | API supports | No UI option |

---

## 3. Proposed Solution

### 3.1 Single Owner Deactivation

#### 3.1.1 Owner Detail View Actions

Add a dropdown menu or action button on the owner detail view:

```
┌─────────────────────────────────────────────────────────────┐
│  John Smith                           [Edit] [Actions ▼]    │
│  Individual Owner • Active                                  │
├─────────────────────────────────────────────────────────────┤
│                                     ┌──────────────────────┐│
│                                     │ 📧 Send Invitation   ││
│                                     │ 🔒 Deactivate Owner  ││
│                                     │ 🗑️ Delete Owner      ││
│                                     └──────────────────────┘│
```

#### 3.1.2 Deactivation Confirmation Modal

When clicking "Deactivate Owner", show a confirmation modal:

```
┌─────────────────────────────────────────────────────────────┐
│  ⚠️ Deactivate Owner                                    [X] │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Are you sure you want to deactivate John Smith?            │
│                                                             │
│  This action will:                                          │
│  • Remove the owner from active management                  │
│  • Disable their portal access (if any)                     │
│  • Retain all historical data and documents                 │
│                                                             │
│  ℹ️ The owner can be reactivated later if needed.           │
│                                                             │
│  Reason for deactivation (optional):                        │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Property sold / Contract ended                       │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│                        [Cancel]  [Deactivate]               │
└─────────────────────────────────────────────────────────────┘
```

#### 3.1.3 Reactivation for Inactive Owners

For already inactive owners, show "Reactivate" option:

```
┌─────────────────────────────────────────────────────────────┐
│  John Smith                           [Edit] [Actions ▼]    │
│  Individual Owner • Inactive                                │
├─────────────────────────────────────────────────────────────┤
│                                     ┌──────────────────────┐│
│                                     │ ✅ Reactivate Owner  ││
│                                     │ 🗑️ Delete Owner      ││
│                                     └──────────────────────┘│
```

#### 3.1.4 Status Badge Styling

| Status | Badge Color | Icon |
|--------|-------------|------|
| Active | Green (`bg-green-100 text-green-800`) | ● |
| Inactive | Gray (`bg-gray-100 text-gray-600`) | ○ |
| Suspended | Yellow (`bg-yellow-100 text-yellow-800`) | ⚠ |

---

### 3.2 Bulk Owner Deactivation

#### 3.2.1 Owner List View with Selection

Add checkboxes for multi-select:

```
┌─────────────────────────────────────────────────────────────┐
│ Search owners...     [All Types ▼] [All Status ▼]           │
├─────────────────────────────────────────────────────────────┤
│ [✓] Select All (3 selected)         [Bulk Actions ▼]        │
│                                     ├──────────────────────┤│
│                                     │ 🔒 Deactivate (3)    ││
│                                     │ ✅ Reactivate (3)    ││
│                                     │ 📧 Send Invitations  ││
│                                     └──────────────────────┘│
├─────────────────────────────────────────────────────────────┤
│ [✓] 👤 John Smith      │ Individual │ Active  │ ...        │
│ [✓] 🏢 ABC Corp        │ Company    │ Active  │ ...        │
│ [✓] 👤 Jane Doe        │ Individual │ Active  │ ...        │
│ [ ] 👤 Bob Wilson      │ Individual │ Inactive│ ...        │
└─────────────────────────────────────────────────────────────┘
```

#### 3.2.2 Bulk Deactivation Modal

```
┌─────────────────────────────────────────────────────────────┐
│  ⚠️ Bulk Deactivation                                   [X] │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  You are about to deactivate 3 owners:                      │
│                                                             │
│  • John Smith (Individual)                                  │
│  • ABC Corp (Company)                                       │
│  • Jane Doe (Individual)                                    │
│                                                             │
│  ⚠️ 1 owner has active properties that will remain linked.  │
│                                                             │
│  Reason for deactivation:                                   │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Batch cleanup - inactive accounts                    │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│                        [Cancel]  [Deactivate 3 Owners]      │
└─────────────────────────────────────────────────────────────┘
```

#### 3.2.3 Backend API for Bulk Operations

**New Endpoint**: `PATCH /api/v1/owners/bulk-status`

```json
// Request
{
  "owner_ids": ["uuid1", "uuid2", "uuid3"],
  "status": "inactive",
  "reason": "Batch cleanup - inactive accounts"
}

// Response
{
  "success": true,
  "message": "3 owners deactivated successfully",
  "data": {
    "processed": 3,
    "failed": 0,
    "results": [
      {"owner_id": "uuid1", "status": "success"},
      {"owner_id": "uuid2", "status": "success"},
      {"owner_id": "uuid3", "status": "success"}
    ]
  }
}
```

---

### 3.3 Import Process with Status Field

#### 3.3.1 Update Import Template

Add `status` field to the owner import template:

**File**: `internal/modules/import/infrastructure/processors/owner_import_processor.go`

```go
{
    Name:        "status",
    DisplayName: "Status",
    Required:    false,
    DataType:    "string",
    Description: "Owner status: 'active' (default) or 'inactive'. Use 'inactive' to import historical/archived owners.",
    Example:     "active",
    Validators: []importDomain.Validator{
        {
            Type:    "enum",
            Param:   "active,inactive",
            Message: "Status must be 'active' or 'inactive'",
        },
    },
},
```

#### 3.3.2 CSV Import Example

```csv
first_name,last_name,email,owner_type,phone,status
John,Smith,john@example.com,individual,+123456789,active
Jane,Doe,jane@example.com,individual,+987654321,inactive
ABC,Corp,abc@corp.com,company,+111222333,active
```

#### 3.3.3 Import Processor Logic

```go
// In processRow function
status := row["status"]
if status == "" {
    status = "active" // Default for new imports
}
if status != "active" && status != "inactive" {
    return nil, fmt.Errorf("invalid status: %s (must be 'active' or 'inactive')", status)
}
owner.Status = status
```

#### 3.3.4 Import UI Indicator

Show status in import preview:

```
┌─────────────────────────────────────────────────────────────┐
│  Import Preview (3 rows)                                    │
├─────────────────────────────────────────────────────────────┤
│ NAME          │ TYPE       │ EMAIL            │ STATUS      │
├───────────────┼────────────┼──────────────────┼─────────────┤
│ John Smith    │ Individual │ john@example.com │ 🟢 Active   │
│ Jane Doe      │ Individual │ jane@example.com │ ⚪ Inactive │
│ ABC Corp      │ Company    │ abc@corp.com     │ 🟢 Active   │
└─────────────────────────────────────────────────────────────┘
```

---

## 4. Status Filter Enhancement

### 4.1 Add Status Filter to Owner List

Add a status filter dropdown alongside existing filters:

```
┌─────────────────────────────────────────────────────────────┐
│ Search...  [All Types ▼] [All Status ▼] [Contact Person ▼]  │
│                          ├─────────────┤                    │
│                          │ All Status  │                    │
│                          │ ● Active    │                    │
│                          │ ○ Inactive  │                    │
│                          └─────────────┘                    │
└─────────────────────────────────────────────────────────────┘
```

### 4.2 Default Filter Behavior

- **Default**: Show "Active" owners only (most common use case)
- **"All Status"**: Shows both active and inactive owners
- Status filter persists in URL query params for bookmarking

---

## 5. i18n Translations

### 5.1 English (`en/owner.json`)

```json
{
  "status": {
    "label": "Status",
    "active": "Active",
    "inactive": "Inactive",
    "suspended": "Suspended"
  },
  "actions": {
    "deactivate": "Deactivate Owner",
    "reactivate": "Reactivate Owner",
    "bulkDeactivate": "Deactivate Selected",
    "bulkReactivate": "Reactivate Selected"
  },
  "deactivation": {
    "title": "Deactivate Owner",
    "bulkTitle": "Bulk Deactivation",
    "confirmMessage": "Are you sure you want to deactivate {name}?",
    "bulkConfirmMessage": "You are about to deactivate {count} owners:",
    "consequences": {
      "title": "This action will:",
      "removeFromManagement": "Remove the owner from active management",
      "disablePortal": "Disable their portal access (if any)",
      "retainData": "Retain all historical data and documents"
    },
    "reactivateNote": "The owner can be reactivated later if needed.",
    "activePropertiesWarning": "{count} owner has active properties that will remain linked. | {count} owners have active properties that will remain linked.",
    "reasonLabel": "Reason for deactivation (optional)",
    "reasonPlaceholder": "Property sold / Contract ended",
    "cancelButton": "Cancel",
    "confirmButton": "Deactivate",
    "bulkConfirmButton": "Deactivate {count} Owners"
  },
  "reactivation": {
    "title": "Reactivate Owner",
    "confirmMessage": "Are you sure you want to reactivate {name}?",
    "confirmButton": "Reactivate"
  },
  "statusFilter": {
    "label": "Status",
    "all": "All Status",
    "active": "Active",
    "inactive": "Inactive"
  },
  "messages": {
    "deactivateSuccess": "Owner deactivated successfully",
    "reactivateSuccess": "Owner reactivated successfully",
    "bulkDeactivateSuccess": "{count} owners deactivated successfully",
    "bulkReactivateSuccess": "{count} owners reactivated successfully"
  }
}
```

### 5.2 French (`fr/owner.json`)

```json
{
  "status": {
    "label": "Statut",
    "active": "Actif",
    "inactive": "Inactif",
    "suspended": "Suspendu"
  },
  "actions": {
    "deactivate": "Désactiver le propriétaire",
    "reactivate": "Réactiver le propriétaire",
    "bulkDeactivate": "Désactiver la sélection",
    "bulkReactivate": "Réactiver la sélection"
  },
  "deactivation": {
    "title": "Désactiver le propriétaire",
    "bulkTitle": "Désactivation groupée",
    "confirmMessage": "Êtes-vous sûr de vouloir désactiver {name} ?",
    "bulkConfirmMessage": "Vous allez désactiver {count} propriétaires :",
    "consequences": {
      "title": "Cette action va :",
      "removeFromManagement": "Retirer le propriétaire de la gestion active",
      "disablePortal": "Désactiver son accès au portail (le cas échéant)",
      "retainData": "Conserver toutes les données et documents historiques"
    },
    "reactivateNote": "Le propriétaire peut être réactivé ultérieurement si nécessaire.",
    "activePropertiesWarning": "{count} propriétaire a des biens actifs qui resteront liés. | {count} propriétaires ont des biens actifs qui resteront liés.",
    "reasonLabel": "Raison de la désactivation (facultatif)",
    "reasonPlaceholder": "Bien vendu / Contrat terminé",
    "cancelButton": "Annuler",
    "confirmButton": "Désactiver",
    "bulkConfirmButton": "Désactiver {count} propriétaires"
  },
  "reactivation": {
    "title": "Réactiver le propriétaire",
    "confirmMessage": "Êtes-vous sûr de vouloir réactiver {name} ?",
    "confirmButton": "Réactiver"
  },
  "statusFilter": {
    "label": "Statut",
    "all": "Tous les statuts",
    "active": "Actif",
    "inactive": "Inactif"
  },
  "messages": {
    "deactivateSuccess": "Propriétaire désactivé avec succès",
    "reactivateSuccess": "Propriétaire réactivé avec succès",
    "bulkDeactivateSuccess": "{count} propriétaires désactivés avec succès",
    "bulkReactivateSuccess": "{count} propriétaires réactivés avec succès"
  }
}
```

---

## 6. Implementation Checklist

### 6.1 Backend Tasks

| Task | File | Effort |
|------|------|--------|
| Add bulk status update endpoint | `owner_handler.go` | 2h |
| Add bulk status service method | `owner_service_facade.go` | 1h |
| Add `status` field to import template | `owner_import_processor.go` | 0.5h |
| Handle status field in import processing | `owner_import_processor.go` | 0.5h |
| Add deactivation reason to audit log | Domain events | 1h |

### 6.2 Frontend Tasks

| Task | File | Effort |
|------|------|--------|
| Add Actions dropdown to owner detail | `OwnerDetailView.vue` | 1h |
| Create deactivation modal component | `OwnerDeactivateModal.vue` | 2h |
| Add status badge component | `StatusBadge.vue` | 0.5h |
| Add checkbox selection to owner list | `OwnerListView.vue` | 2h |
| Add bulk actions bar | `OwnerListView.vue` | 1.5h |
| Create bulk deactivation modal | `BulkDeactivateModal.vue` | 2h |
| Add status filter dropdown | `OwnerListView.vue` | 1h |
| Update import preview with status | `ImportPreview.vue` | 1h |
| Add i18n translations (EN) | `locales/en/owner.json` | 0.5h |
| Add i18n translations (FR) | `locales/fr/owner.json` | 0.5h |

**Total Estimated Effort:** 15-17 hours

---

## 7. API Specifications

### 7.1 Single Owner Status Update (Existing)

```
PATCH /api/v1/owners/:id
Content-Type: application/json

{
  "status": "inactive"
}
```

### 7.2 Bulk Status Update (New)

```
PATCH /api/v1/owners/bulk-status
Content-Type: application/json

{
  "owner_ids": ["uuid1", "uuid2", "uuid3"],
  "status": "inactive",
  "reason": "Batch cleanup"
}

Response:
{
  "success": true,
  "message": "3 owners updated successfully",
  "data": {
    "processed": 3,
    "failed": 0,
    "results": [...]
  }
}
```

---

## 8. Acceptance Criteria

### 8.1 Single Deactivation
- [ ] Owner detail view shows Actions dropdown
- [ ] "Deactivate Owner" option appears for active owners
- [ ] "Reactivate Owner" option appears for inactive owners
- [ ] Confirmation modal shows with consequences and reason field
- [ ] Status changes immediately after confirmation
- [ ] Success toast notification appears
- [ ] Status badge updates to reflect new status

### 8.2 Bulk Deactivation
- [ ] Owner list has checkbox selection column
- [ ] "Select All" checkbox works correctly
- [ ] Bulk Actions button appears when items selected
- [ ] Shows count of selected items
- [ ] Bulk deactivation modal lists selected owners
- [ ] Shows warning about owners with active properties
- [ ] Deactivation completes for all selected owners
- [ ] Success message shows count of processed owners

### 8.3 Import Process
- [ ] Import template includes `status` field
- [ ] `status` field accepts "active" or "inactive"
- [ ] Invalid status values are rejected with clear error
- [ ] Empty status defaults to "active"
- [ ] Import preview shows status with visual indicator

### 8.4 Status Filter
- [ ] Status filter dropdown appears in owner list
- [ ] Filter defaults to "Active" owners
- [ ] "All Status" shows both active and inactive
- [ ] Filter state persists in URL

---

## 9. Security Considerations

- **Permission Required**: `owners:manage` or equivalent
- **Audit Trail**: All status changes logged with user ID, timestamp, and reason
- **No Cascade Delete**: Deactivation does NOT delete properties or financial data
- **Portal Access**: Deactivated owners lose portal access but retain read-only historical data

---

## 10. Future Enhancements

### 10.1 Scheduled Deactivation
Allow scheduling automatic deactivation:
- "Deactivate on date: [date picker]"
- Useful for contract end dates

### 10.2 Bulk Import Actions
Support bulk operations in CSV:
- `action` column: `create`, `update`, `deactivate`
- Enables import-based lifecycle management

### 10.3 Deactivation Reasons Dropdown
Predefined deactivation reasons:
- Contract ended
- Property sold
- Owner deceased
- Owner request
- Non-compliance
- Other (free text)

---

## 11. Conclusion

This proposal provides a comprehensive solution for owner deactivation:

| Capability | Implementation |
|------------|----------------|
| Single Deactivation | Actions dropdown + confirmation modal |
| Bulk Deactivation | Multi-select + bulk actions + new API endpoint |
| Import Support | New `status` field in template |
| Reactivation | Same UI patterns for activating inactive owners |
| Filtering | Status filter with "Active" as default |

The backend infrastructure already exists - this is primarily a **UI enhancement** with one new bulk API endpoint.
