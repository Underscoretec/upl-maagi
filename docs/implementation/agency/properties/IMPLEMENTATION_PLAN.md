# Property Creation Refactor — Alternative A: "Property-First, Engage Later"

## Overview

**Objective**: Decouple property creation from engagement/purpose selection by simplifying the property creation wizard from 6 steps to 4 steps, removing the "Property Purpose" and "Financial Details" steps, and adding an engagement CTA on the property detail page.

**Reference**: [Property Creation UX Alternatives](../../proposals/agency/properties/PROPERTY_CREATION_ALTERNATIVES.md)

**Branch**: `fix/agency-bugs`
**Start Date**: 2026-02-14
**Estimated Effort**: Low (2-3 sessions)

---

## Design Principles

1. **A property is a property** — it describes a physical asset, not a business relationship
2. **Engagements define services** — rental, sales, and tax administration are engagement concerns
3. **Financial details belong to engagements** — commission rates, asking prices, and monthly rents are engagement-specific
4. **No backend changes needed** — the backend `CreatePropertyRequest` already has no purpose field; only the frontend wizard artificially couples these concepts

---

## Current State

### Wizard Structure (6 steps)

| Step | Component | Purpose-Dependent? | Action |
|------|-----------|-------------------|--------|
| 1 | `PropertyPurposeForm.vue` (191 lines) | **Entirely** — sale vs. rent selection | **Remove** |
| 2 | `PropertyBasicsForm.vue` (669 lines) | No — type, title, address, dimensions | Keep (becomes Step 1) |
| 3 | `OwnerStructureForm.vue` (1007 lines) | No — owner, multi-unit, units | Keep (becomes Step 2) |
| 4 | `PropertyFinancialsForm.vue` (670 lines) | **Heavily** — sale price vs. monthly rent | **Remove** |
| 5 | `PropertyFeaturesForm.vue` (436 lines) | No — amenities, photos | Keep (becomes Step 3) |
| 6 | `PropertyReviewForm.vue` (407 lines) | No — summary display | Keep (becomes Step 4), remove financial section |

### Key Files

| File | Lines | Role |
|------|-------|------|
| `PropertyCreationWizard.vue` | 586 | Wizard orchestrator (step config, navigation, submission) |
| `PropertyPurposeForm.vue` | 191 | Step 1 — purpose selection (to be removed) |
| `PropertyBasicsForm.vue` | 669 | Step 2 — property basics |
| `OwnerStructureForm.vue` | 1007 | Step 3 — owner + multi-unit |
| `PropertyFinancialsForm.vue` | 670 | Step 4 — financial details (to be removed) |
| `PropertyFeaturesForm.vue` | 436 | Step 5 — features & photos |
| `PropertyReviewForm.vue` | 407 | Step 6 — review & submit |
| `PropertyDetailView.vue` | 369 | Property detail page (tabs, engagement loading) |
| `PropertyOverviewTab.vue` | 281 | Overview tab (no engagement CTA currently) |

---

## Target State

### Wizard Structure (4 steps)

| Step | Component | Content |
|------|-----------|---------|
| 1 | `PropertyBasicsForm.vue` | Property type, title, description, address, area, bedrooms, bathrooms |
| 2 | `OwnerStructureForm.vue` | Owner selection, single/multi-unit toggle, units |
| 3 | `PropertyFeaturesForm.vue` | Amenities, photos, virtual tour URL |
| 4 | `PropertyReviewForm.vue` | Summary (no financials section), terms, submit |

### Post-Creation Flow

After property creation, user lands on the property detail page where:
- If **no engagements** exist, an **Engagement CTA card** is shown prominently on the Overview tab
- CTA offers buttons for each engagement type: Rental Management, Sales Brokerage, Tax Administration
- Clicking a type navigates to the engagement creation form with property + owner pre-filled
- After wizard submit, redirect to the new property's detail page (instead of the property list)

---

## Implementation Phases

### Phase 1: Wizard Simplification

Remove the purpose and financial steps from the wizard, update step configuration, clean up form data.

**Files Modified:**
- `frontend/maagi-ui/src/features/properties/components/PropertyCreationWizard.vue`
  - Remove `PropertyPurposeForm` and `PropertyFinancialsForm` imports
  - Update `steps` array: 4 entries instead of 6
  - Remove `purpose` and `financials` from `stepValidation` record
  - Remove `purpose` field from `formData` initial state
  - Remove financial fields (`price`, `currency`) from `formData` if they were purpose-driven
  - Update `submitProperty()` redirect: navigate to `properties-detail` instead of `properties-list`

- `frontend/maagi-ui/src/features/properties/components/forms/PropertyReviewForm.vue`
  - Remove the "Financial Details" review section (lines 124-178)
  - Update `edit-step` indices:
    - Basics → `$emit('edit-step', 0)` (was 1)
    - Owner → `$emit('edit-step', 1)` (was 2)
    - Features → `$emit('edit-step', 2)` (was 3/4)
  - Remove `financialMetadata` computed and `formatXOF` function (no longer needed in review)

### Phase 2: Engagement CTA on Property Detail Page

Add a prominent engagement creation prompt for properties with no engagements.

**Files Created:**
- `frontend/maagi-ui/src/features/properties/components/EngagementCTA.vue`
  - "Get Started" card with 3 engagement type buttons (Rental, Sales, Tax)
  - Accepts `property` prop (for ID and owner info)
  - Each button navigates to engagement creation with `propertyId` and `ownerId` query params
  - Styled with gradient background, icons, and clear call-to-action copy
  - Shows only when property has zero engagements

**Files Modified:**
- `frontend/maagi-ui/src/features/properties/components/tabs/PropertyOverviewTab.vue`
  - Accept new `engagements` prop (array of engagements for this property)
  - Import and render `EngagementCTA` component when `engagements.length === 0`
  - Place CTA between the property details grid and the address section
  - Remove the "listing type" field from property details (line 17-19) — listing type is an engagement concern

- `frontend/maagi-ui/src/features/properties/views/PropertyDetailView.vue`
  - Pass `propertyEngagements` to `PropertyOverviewTab` as `:engagements` prop
  - Ensure engagement data is available when overview tab renders

- `frontend/maagi-ui/src/features/engagements/views/EngagementCreateView.vue`
  - Read `propertyId` from route query params on mount
  - If present, auto-select the property in the dropdown (pre-fill the form)

### Phase 3: Cleanup & Translations

Remove obsolete components, update translations for the new 4-step wizard, add CTA translations.

**Files Removed (or deprecated):**
- `frontend/maagi-ui/src/features/properties/components/forms/PropertyPurposeForm.vue` — no longer used
- `frontend/maagi-ui/src/features/properties/components/forms/PropertyFinancialsForm.vue` — no longer used

**Files Modified:**
- `frontend/maagi-ui/src/locales/enhanced/en/properties.json`
  - Update `wizard.steps` — remove `purpose` and `financials` step titles/descriptions
  - Add CTA translations under `properties.detail.engagementCTA.*`
  - Keep purpose/financial translation keys for backward compatibility (they may be used elsewhere), but mark with comments

- `frontend/maagi-ui/src/locales/enhanced/fr/properties.json`
  - Mirror all English translation changes in French

### Phase 4: Verification & Testing

Ensure the simplified wizard works end-to-end and the engagement CTA functions correctly.

**Verification Steps:**
1. `npm run type-check` — no TypeScript errors
2. `npm run lint` — no linting issues
3. `npm run build` — production build succeeds
4. Manual testing:
   - Create a property via the 4-step wizard — verify all steps work
   - After creation, verify redirect to property detail page
   - On property detail page, verify Engagement CTA appears (no engagements)
   - Click an engagement type button — verify navigation to engagement creation with property pre-filled
   - Create an engagement — verify CTA disappears and engagement tab appears
   - Verify the 4-step wizard works with multi-unit properties (owner + units in Step 2)
   - Verify pre-selected owner flow (from owner detail page → create property)

---

## Detailed Change Specifications

### PropertyCreationWizard.vue — Step Configuration

**Before:**
```typescript
const steps = [
  { id: 'purpose', component: PropertyPurposeForm },
  { id: 'basics', component: PropertyBasicsForm },
  { id: 'ownerStructure', component: OwnerStructureForm },
  { id: 'financials', component: PropertyFinancialsForm },
  { id: 'features', component: PropertyFeaturesForm },
  { id: 'review', component: PropertyReviewForm }
]
```

**After:**
```typescript
const steps = [
  { id: 'basics', component: PropertyBasicsForm },
  { id: 'ownerStructure', component: OwnerStructureForm },
  { id: 'features', component: PropertyFeaturesForm },
  { id: 'review', component: PropertyReviewForm }
]
```

### PropertyCreationWizard.vue — Step Validation

**Before:**
```typescript
const stepValidation = ref<Record<string, boolean>>({
  purpose: false,
  basics: false,
  ownerStructure: false,
  financials: false,
  features: false,
  review: false
})
```

**After:**
```typescript
const stepValidation = ref<Record<string, boolean>>({
  basics: false,
  ownerStructure: false,
  features: false,
  review: false
})
```

### PropertyCreationWizard.vue — Form Data

Remove `purpose` field from initial state:
```typescript
const formData = ref<Partial<CreatePropertyRequest>>({
  title: '',
  description: '',
  type: '' as any,
  status: 'draft',
  ownerId: preselectedOwnerId.value || '',
  // ... (keep all physical property fields)
  // Remove: purpose, price, currency (engagement concerns)
})
```

### PropertyCreationWizard.vue — Submission Redirect

**Before:**
```typescript
router.push({ name: 'properties-list' })
```

**After:**
```typescript
// Navigate to the new property's detail page
const newProperty = await propertyStore.createProperty(propertyData)
router.push({ name: 'properties-detail', params: { id: newProperty.id } })
```

### PropertyReviewForm.vue — Remove Financial Section

Remove lines 124-178 (the entire "Financial Details" review card). Update edit-step indices to reflect the new 4-step layout.

### EngagementCTA.vue — New Component

```
┌─────────────────────────────────────────────────────┐
│  Get Started                                         │
│                                                      │
│  Add an engagement to start managing this            │
│  property. What service will you provide?            │
│                                                      │
│  [🏠 Rental Management]  [🏷️ Sales Brokerage]       │
│  [📋 Tax Administration]                             │
└─────────────────────────────────────────────────────┘
```

- Gradient background (`bg-gradient-to-r from-blue-50 to-indigo-50`)
- 3 engagement type buttons with icons
- Each button links to `/engagements/create?propertyId=<id>`
- Accepts `property: Property` and `engagements: Engagement[]` props
- Only renders when `engagements.length === 0`

### PropertyOverviewTab.vue — Integration

Add engagement CTA between property details and address section:
```vue
<!-- Engagement CTA (when no engagements) -->
<EngagementCTA
  v-if="engagements.length === 0"
  :property="property"
/>
```

Remove the "listing type" display field (line 16-19) — this is an engagement concern, not a property attribute.

---

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Users expect financial fields during property creation | Medium | Engagement CTA on detail page guides them immediately after creation |
| Properties without engagements feel "incomplete" | Low | CTA card is prominent and visually guides the next step |
| Existing draft properties with purpose/financial data | Low | Data is stored in `metadata` — no data loss, just not shown in wizard |
| Translation keys for removed steps still referenced elsewhere | Low | Keep keys in locale files, just remove from wizard step config |

---

## Out of Scope

- **Alternative C's Quick Add modal** — can be added as a fast-follow enhancement
- **Property edit wizard** — follows the same pattern but is a separate task
- **Backend changes** — none needed; the backend already treats properties as purpose-agnostic
- **Engagement creation form changes** — already supports `propertyId` query param (implemented in previous session)
