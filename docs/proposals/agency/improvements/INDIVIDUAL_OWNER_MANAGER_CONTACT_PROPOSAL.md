# UI Proposal: Manager/Contact Person for Individual Property Owners

**Author:** Claude
**Date:** January 9, 2026
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Priority:** Medium

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `manager_name` in `OwnerCreateView.vue`/`OwnerEditView.vue`. Tracked in docs/BACKLOG.md §C. |

## 1. Executive Summary

This proposal adds an **optional manager/contact person** field for individual property owners. Currently, the `manager_name` field is only visible/enabled for non-individual owner types (company, trust, partnership, joint_tenancy). However, individual owners often delegate property management to third parties such as:

- Property management companies
- Family members (children managing elderly parents' properties)
- Attorneys or legal representatives
- Trusted friends or associates

This enhancement allows agencies to capture and display the designated contact person for individual owners without changing their owner type.

---

## 2. Current State

### 2.1 Backend Model

The `manager_name` field **already exists** in the Owner domain model and database:

**File:** `internal/modules/owner/domain/owner.go`
```go
type Owner struct {
    // ...
    ManagerName    string `json:"manager_name,omitempty" gorm:"column:manager_name"`
    // ...
}
```

**Database:** `owner.owners.manager_name VARCHAR(255)`

### 2.2 Import Processor Behavior

The import processor already accepts `manager_name` for all owner types:

**File:** `internal/modules/import/infrastructure/processors/owner_import_processor.go`
```go
{
    Name:        "manager_name",
    DisplayName: "Manager Name",
    Required:    false,
    DataType:    "string",
    Description: "Manager or contact person name for companies",
    Example:     "Jane Doe",
},
```

### 2.3 Current Limitation

The **UI** conditionally hides the manager/contact person field for individual owners, assuming only companies need this field. This is a UI-only restriction.

---

## 3. Proposed Solution

### 3.1 UI Changes Required

#### 3.1.1 Owner Form Component

**Current behavior:** Manager name field is hidden when `owner_type === 'individual'`

**Proposed behavior:** Manager name field is always visible but with context-aware labeling

```vue
<template>
  <!-- Manager/Contact Person Section -->
  <div class="form-section">
    <!-- For non-individual owners: "Manager Name" -->
    <!-- For individual owners: "Designated Contact Person" -->
    <label>
      {{ ownerType === 'individual'
        ? $t('owner.designatedContact')
        : $t('owner.managerName')
      }}
      <span class="optional-badge">{{ $t('common.optional') }}</span>
    </label>

    <input
      v-model="form.manager_name"
      type="text"
      :placeholder="ownerType === 'individual'
        ? $t('owner.designatedContactPlaceholder')
        : $t('owner.managerNamePlaceholder')"
    />

    <p class="help-text">
      {{ ownerType === 'individual'
        ? $t('owner.designatedContactHelp')
        : $t('owner.managerNameHelp')
      }}
    </p>
  </div>
</template>
```

#### 3.1.2 i18n Translations

**English (`en/owner.json`):**
```json
{
  "owner": {
    "managerName": "Manager Name",
    "managerNamePlaceholder": "e.g., Jane Smith (Property Manager)",
    "managerNameHelp": "Name of the manager or primary contact for this organization",

    "designatedContact": "Designated Contact Person",
    "designatedContactPlaceholder": "e.g., John Smith Jr. (Son)",
    "designatedContactHelp": "Optional: Person authorized to be contacted on behalf of the owner (property manager, family member, legal representative, etc.)"
  }
}
```

**French (`fr/owner.json`):**
```json
{
  "owner": {
    "managerName": "Nom du gestionnaire",
    "managerNamePlaceholder": "ex. : Marie Dupont (Gestionnaire immobilier)",
    "managerNameHelp": "Nom du gestionnaire ou contact principal de cette organisation",

    "designatedContact": "Contact désigné",
    "designatedContactPlaceholder": "ex. : Jean Dupont Jr. (Fils)",
    "designatedContactHelp": "Facultatif : Personne autorisée à être contactée au nom du propriétaire (gestionnaire immobilier, membre de la famille, représentant légal, etc.)"
  }
}
```

#### 3.1.3 Owner Detail View

Update the owner detail/profile view to display the contact person for individual owners:

```vue
<template>
  <div class="owner-detail">
    <!-- ... other fields ... -->

    <!-- Show for all owner types if manager_name is populated -->
    <div v-if="owner.manager_name" class="detail-row">
      <dt>
        {{ owner.owner_type === 'individual'
          ? $t('owner.designatedContact')
          : $t('owner.managerName')
        }}
      </dt>
      <dd>{{ owner.manager_name }}</dd>
    </div>
  </div>
</template>
```

#### 3.1.4 Owner List Table (Optional Enhancement)

Consider adding a column or indicator in the owners list to show when an individual owner has a designated contact:

```vue
<template>
  <td>
    {{ owner.display_name }}
    <span
      v-if="owner.owner_type === 'individual' && owner.manager_name"
      class="contact-badge"
      :title="$t('owner.hasDesignatedContact', { name: owner.manager_name })"
    >
      <UserGroupIcon class="h-4 w-4" />
    </span>
  </td>
</template>
```

---

## 4. Visual Mockup

### 4.1 Owner Form - Individual Owner

```
┌─────────────────────────────────────────────────────────────┐
│  Create Property Owner                                       │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Owner Type: ○ Individual  ○ Company  ○ Trust  ○ Other     │
│                                                             │
│  ─────────── Personal Information ───────────              │
│                                                             │
│  First Name *          Last Name *                         │
│  ┌─────────────────┐   ┌─────────────────┐                 │
│  │ John            │   │ Smith           │                 │
│  └─────────────────┘   └─────────────────┘                 │
│                                                             │
│  Email                 Phone                               │
│  ┌─────────────────┐   ┌─────────────────┐                 │
│  │ john@example.com│   │ +1-555-0123     │                 │
│  └─────────────────┘   └─────────────────┘                 │
│                                                             │
│  ─────────── Designated Contact (Optional) ───────────     │
│                                                             │
│  Designated Contact Person                    [Optional]   │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ John Smith Jr. (Son)                                │   │
│  └─────────────────────────────────────────────────────┘   │
│  ℹ️ Person authorized to be contacted on behalf of the     │
│     owner (property manager, family member, legal rep.)    │
│                                                             │
│  ─────────── Address ───────────                           │
│  ...                                                        │
│                                                             │
│                              [Cancel]  [Save Owner]         │
└─────────────────────────────────────────────────────────────┘
```

### 4.2 Owner Detail View - With Contact Person

```
┌─────────────────────────────────────────────────────────────┐
│  John Smith                                    [Edit] [···] │
│  Individual Owner                                           │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Contact Information                                        │
│  ─────────────────────────────────────────────────────────  │
│  Email:           john@example.com                          │
│  Phone:           +1-555-0123                               │
│  Secondary Phone: +1-555-0456                               │
│                                                             │
│  Designated Contact Person                                  │
│  ─────────────────────────────────────────────────────────  │
│  👤 John Smith Jr. (Son)                                    │
│                                                             │
│  Properties (3)                                             │
│  ─────────────────────────────────────────────────────────  │
│  ...                                                        │
└─────────────────────────────────────────────────────────────┘
```

---

## 5. Use Cases

| Scenario | Owner Type | Manager/Contact Field Usage |
|----------|------------|----------------------------|
| Elderly owner with children managing properties | Individual | "Marie Smith (Daughter)" |
| Owner living abroad | Individual | "Local Property Manager - ABC Realty" |
| Owner with power of attorney | Individual | "Me. Jean Dupont (Attorney)" |
| Owner preferring not to be contacted directly | Individual | "Personal Assistant - Jane Doe" |
| Traditional company | Company | "Operations Manager - John Doe" |
| Family trust | Trust | "Trustee - Sarah Johnson" |

---

## 6. Backend Impact

**No backend changes required.** The `manager_name` field already:
- Exists in the domain model
- Is stored in the database
- Is included in API requests/responses
- Is supported in CSV imports

This is purely a **UI enhancement** to expose the existing functionality for individual owners.

---

## 7. Import Template Update

Update the import template description to clarify the field applies to all owner types:

**Current:**
```go
{
    Name:        "manager_name",
    DisplayName: "Manager Name",
    Required:    false,
    DataType:    "string",
    Description: "Manager or contact person name for companies",
    Example:     "Jane Doe",
},
```

**Proposed:**
```go
{
    Name:        "manager_name",
    DisplayName: "Manager/Contact Person",
    Required:    false,
    DataType:    "string",
    Description: "Manager (for companies/trusts) or designated contact person (for individuals) - e.g., property manager, family member, or legal representative",
    Example:     "Jane Doe (Property Manager)",
},
```

---

## 8. Implementation Checklist

### Frontend Tasks

| Task | Component | Effort |
|------|-----------|--------|
| Update owner form to show manager field for individuals | `OwnerForm.vue` | 1h |
| Add context-aware label/placeholder logic | `OwnerForm.vue` | 0.5h |
| Update owner detail view to display contact person | `OwnerDetail.vue` | 0.5h |
| Add i18n translations (EN) | `locales/en/owner.json` | 0.5h |
| Add i18n translations (FR) | `locales/fr/owner.json` | 0.5h |
| Optional: Add indicator to owner list | `OwnerList.vue` | 1h |
| Test form behavior for all owner types | - | 1h |

**Total Estimated Effort:** 4-5 hours

### Backend Tasks

| Task | Effort |
|------|--------|
| Update import template description | 0.25h |

---

## 9. Acceptance Criteria

- [ ] Individual owner form shows "Designated Contact Person" field (optional)
- [ ] Company/trust/partnership forms continue to show "Manager Name" field
- [ ] Help text is context-appropriate for each owner type
- [ ] Owner detail view displays contact person when populated
- [ ] Field label changes based on owner type
- [ ] Translations available in English and French
- [ ] Existing data (manager_name for companies) is not affected
- [ ] CSV import continues to work with manager_name for all owner types

---

## 10. Future Considerations

### 10.1 Extended Contact Information
In the future, consider capturing additional details about the designated contact:
- Contact relationship (property manager, family, attorney, etc.)
- Contact phone number (if different from owner)
- Contact email (if different from owner)
- Preferred contact method

### 10.2 Contact Preferences
Allow specifying when to contact the designated person vs. the owner:
- Always contact designated person first
- Contact owner for financial matters only
- Contact designated person for maintenance issues

---

## 11. Conclusion

This is a low-effort, high-value enhancement that:
1. Requires **no backend changes** (field already exists)
2. Improves data capture for individual owner management scenarios
3. Provides better context through role-appropriate labeling
4. Supports common real-world use cases (elderly owners, absentee owners, etc.)

The implementation is straightforward and can be completed in a single sprint.
