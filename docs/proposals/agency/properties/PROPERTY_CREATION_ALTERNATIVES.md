# Property Creation UX Alternatives

## Context

With the introduction of the Engagement module, the concept of "purpose" (rental vs. sales vs. tax) now belongs to the **engagement**, not the property. A single property can have multiple concurrent engagements of different types (e.g., rental management + tax administration). The current property creation wizard (screenshot below) forces users to choose "Property for Sale" or "Property for Rent" as Step 1, which:

1. **Conflates two distinct concepts** — a property's physical reality vs. the services the agency provides for it
2. **Limits flexibility** — a property can't be both for sale and for rent without re-creating it
3. **Creates a confusing mental model** — agents must decide "purpose" before describing what the property actually is
4. **Duplicates engagement data** — financial details (price, commission) entered in the wizard are actually engagement-specific, not property-specific

### Current Wizard Steps
| Step | Name | Purpose-Dependent? |
|------|------|--------------------|
| 1 | Property Purpose | **Entirely** (sale vs. rent selection) |
| 2 | Property Basics | No (type, title, address, dimensions) |
| 3 | Owner & Structure | No (owner selection, multi-unit toggle) |
| 4 | Financial Details | **Heavily** (sale price vs. monthly rent, validation rules change) |
| 5 | Features & Photos | No (amenities, images) |
| 6 | Review & Submit | No (summary display) |

### Backend Reality
The backend `CreatePropertyRequest` has **no purpose field**. The property domain is a pure physical/legal entity. Financial and service details are handled entirely by the Engagement module. This means the frontend wizard is artificially coupling concepts that the backend already separates.

### Design Principles
All three alternatives below follow these principles:
- A **property is a property** — it describes a physical asset, not a business relationship
- **Engagements define services** — rental, sales, and tax administration are engagement concerns
- **Financial details belong to engagements** — commission rates, asking prices, and monthly rents are engagement-specific
- **Progressive disclosure** — don't ask for information until it's needed
- **Speed matters** — agents adding 100+ properties during onboarding need efficiency

---

## Alternative A: "Property-First, Engage Later"

### Philosophy
Complete separation of concerns. The property wizard captures **only** what a property **is**. Engagements are created separately from the property detail page.

### Wizard Steps (4 steps, down from 6)

```
Step 1: Property Basics
  - Property type (residential, commercial, land, etc.)
  - Title
  - Description
  - Address / location
  - Area, bedrooms, bathrooms, year built

Step 2: Owner & Structure
  - Owner search/selection
  - Single-unit vs. multi-unit toggle
  - Ownership model (if multi-unit)

Step 3: Features & Photos
  - Interior/exterior amenities
  - Photos, virtual tour URL

Step 4: Review & Submit
  - Summary of all entered data
  - "Create Property" button
```

### Post-Creation Flow
After the property is created, the user lands on the property detail page where a prominent CTA guides them to add an engagement:

```
┌─────────────────────────────────────────────────────┐
│  Property: Villa Cocody                              │
│  Status: Available                                   │
│                                                      │
│  ┌─────────────────────────────────────────────────┐ │
│  │  🎯 Get Started                                 │ │
│  │                                                  │ │
│  │  Add an engagement to start managing this        │ │
│  │  property. What service will you provide?        │ │
│  │                                                  │ │
│  │  [🏠 Rental Management]  [🏷️ Sales Brokerage]    │ │
│  │  [📋 Tax Administration]                         │ │
│  └─────────────────────────────────────────────────┘ │
│                                                      │
│  Overview | Documents                                │
└─────────────────────────────────────────────────────┘
```

Clicking an engagement type opens the engagement creation form (already built) pre-filled with the property and owner. Financial details (commission, pricing) are entered as part of the engagement.

### Pros
- Cleanest separation of concerns — matches the backend model exactly
- Simplest wizard (4 steps, no conditional logic)
- Properties can have zero, one, or many engagements naturally
- No wizard refactoring needed for new engagement types in the future
- Easiest to implement (remove 2 steps, add a CTA card)

### Cons
- Two-step process to get a fully operational property (create property + create engagement)
- Agents onboarding many properties must do extra clicks per property
- The "empty" property detail page before an engagement is added may feel incomplete
- Financial overview on the property page is initially blank

### Implementation Effort: **Low**
- Remove `PropertyPurposeForm` (Step 1)
- Remove `PropertyFinancialsForm` (Step 4) from the wizard
- Renumber steps: Basics → Owner → Features → Review
- Add "Get Started" engagement CTA card on property detail page (new component)
- No backend changes needed

---

## Alternative B: "Streamlined Wizard with Optional Engagement"

### Philosophy
Keep a single unified flow for users who want to set everything up at once, but make the engagement step **optional** and clearly labeled as a separate concept.

### Wizard Steps (5 steps)

```
Step 1: Property Basics
  - Property type, title, description
  - Address / location
  - Area, bedrooms, bathrooms, year built

Step 2: Owner & Structure
  - Owner search/selection
  - Single-unit vs. multi-unit

Step 3: Features & Photos
  - Amenities, photos, virtual tour

Step 4: First Engagement (Optional — can skip)
  ┌──────────────────────────────────────────────┐
  │  Would you like to set up a management        │
  │  engagement for this property now?             │
  │                                                │
  │  ○ Yes, set up now                             │
  │  ○ No, I'll add engagements later     [Skip →] │
  │                                                │
  │  ─── If "Yes" ───                              │
  │                                                │
  │  Engagement Type:                              │
  │  [🏠 Rental] [🏷️ Sales] [📋 Tax]               │
  │                                                │
  │  ── Rental selected ──                         │
  │  Monthly Rent: [________] [XOF ▼]             │
  │  Security Deposit: [________]                  │
  │  Commission: [___]% / Fixed / Negotiable       │
  │  Start Date: [________]                        │
  │  End Date: [________] (optional)               │
  │                                                │
  │  ── Sales selected ──                          │
  │  Asking Price: [________] [XOF ▼]             │
  │  Commission: [___]%                            │
  │  Start Date: [________]                        │
  │  End Date: [________] (optional)               │
  │                                                │
  │  ── Tax selected ──                            │
  │  Commission: [___]%                            │
  │  Notes: [________]                             │
  └──────────────────────────────────────────────┘

Step 5: Review & Submit
  - Property summary
  - Engagement summary (if created)
  - "Create Property" / "Create Property + Engagement"
```

### Submission Behavior
- If engagement was skipped: `POST /properties` only
- If engagement was configured: `POST /properties` then `POST /engagements` (chained), with auto-activation if the user checks "Activate immediately"

### Pros
- Single flow for the common case (property + first engagement)
- Explicitly separates property data from engagement data in the UI
- Teaches users the engagement mental model ("this is optional, engagements are separate")
- Skip option respects that not every property needs an engagement immediately
- Engagement-type-specific fields only appear after type selection (no upfront purpose choice)

### Cons
- More complex than Alternative A (conditional step with 3 sub-forms)
- Chained API calls on submit (property + engagement) — need error handling for partial success
- Step 4 still has conditional logic, though now it's engagement-driven rather than purpose-driven
- Users might always skip Step 4 once they learn they can add engagements later

### Implementation Effort: **Medium**
- Replace `PropertyPurposeForm` with a new `PropertyEngagementForm` (optional step)
- Refactor `PropertyFinancialsForm` into engagement-type-specific sub-forms
- Update wizard submission logic to chain property + engagement creation
- Add "Skip" navigation logic to the wizard stepper
- No backend changes needed (reuses existing engagement API)

---

## Alternative C: "Quick Add + Progressive Enhancement"

### Philosophy
Optimize for speed with a minimal "Quick Add" flow, then progressively enhance from the property detail page. Inspired by how modern CRMs handle record creation — create fast, enrich later.

### Two Entry Points

#### Entry Point 1: Quick Add (Modal — 1 screen)

Triggered from a "+" button in the sidebar or a "Quick Add Property" button on the properties list page. Opens a compact modal:

```
┌──────────────────────────────────────────────────┐
│  Quick Add Property                          [×] │
│                                                  │
│  Property Type    [Villa           ▼]            │
│  Title *          [Villa Cocody Riviera    ]     │
│  Owner *          [🔍 Search owner...      ]     │
│                                                  │
│  Location                                        │
│  City *           [Abidjan                 ]     │
│  Neighborhood     [Cocody                  ]     │
│  District         [Riviera 3               ]     │
│                                                  │
│  Quick Details (optional)                        │
│  Bedrooms [3]  Bathrooms [2]  Area [250] m²     │
│                                                  │
│  ┌────────────────────────────────────────────┐  │
│  │ 📌 After creating, you'll be guided to     │  │
│  │    set up an engagement (rental, sales,     │  │
│  │    or tax management) for this property.    │  │
│  └────────────────────────────────────────────┘  │
│                                                  │
│           [Cancel]  [Create & Set Up →]          │
│                     [Create Only]                │
└──────────────────────────────────────────────────┘
```

**"Create & Set Up"** → Creates property, navigates to property detail page with engagement setup wizard auto-opened.

**"Create Only"** → Creates property, navigates to property detail page.

#### Entry Point 2: Full Wizard (Page — for detailed entry)

Available from "Create Property (Detailed)" link on the properties list page. Same as Alternative A's 4-step wizard:

```
Step 1: Property Basics (type, title, address, dimensions)
Step 2: Owner & Structure
Step 3: Features & Photos
Step 4: Review & Submit
```

### Property Detail Page: Guided Setup

After Quick Add, the property detail page shows a guided setup checklist that progressively enhances the property:

```
┌─────────────────────────────────────────────────────┐
│  Villa Cocody Riviera                                │
│  Available • Villa • Cocody, Riviera 3, Abidjan     │
│                                                      │
│  ┌─────────────────────────────────────────────────┐ │
│  │  Property Setup                          2 / 4  │ │
│  │  ━━━━━━━━━━━━━━━━━━░░░░░░░░░░░░░░░░░░          │ │
│  │                                                  │ │
│  │  ✅ Basic information added                      │ │
│  │  ✅ Owner assigned                               │ │
│  │  ⬜ Add engagement    [+ Rental] [+ Sales]       │ │
│  │  ⬜ Upload photos      [Upload →]                │ │
│  └─────────────────────────────────────────────────┘ │
│                                                      │
│  Overview | Rental | Sales | Documents               │
└─────────────────────────────────────────────────────┘
```

The engagement buttons open an inline form or navigate to the engagement creation page with the property pre-selected. Once an engagement is added, the corresponding tab (Rental/Sales) lights up on the property detail page.

### Pros
- Fastest path to creating a property (one modal, ~30 seconds)
- Progressive enhancement — agents can add details when ready, not forced upfront
- Clear separation: property creation is fast, engagement setup is a deliberate next step
- Guided checklist on detail page provides discoverability without blocking
- Great for bulk onboarding (quick add 50 properties, then set up engagements)
- Two entry points serve different needs (quick vs. thorough)

### Cons
- Two different creation flows to maintain (modal + wizard)
- The quick add modal might feel too minimal for users who want to do everything at once
- Setup checklist is a new UX pattern that needs design work
- "Create & Set Up" button's redirect-to-engagement flow needs careful UX choreography

### Implementation Effort: **Medium-High**
- New `QuickAddPropertyModal.vue` component
- Simplified 4-step wizard (same as Alternative A)
- New `PropertySetupChecklist.vue` component for the detail page
- Update property detail page layout to show checklist for "incomplete" properties
- No backend changes needed

---

## Comparison Matrix

| Criterion | A: Property-First | B: Optional Engagement | C: Quick Add |
|-----------|-------------------|----------------------|--------------|
| **Steps to first property** | 4 wizard steps | 4–5 wizard steps | 1 modal screen |
| **Steps to first engagement** | 4 + separate form | 5 (inline) | 1 modal + inline form |
| **Separation of concerns** | Complete | Clear but combined | Complete |
| **Bulk onboarding speed** | Medium | Medium | Fast |
| **Learning curve** | Low | Medium | Low |
| **Implementation effort** | Low | Medium | Medium-High |
| **Wizard complexity** | Simple (no conditionals) | Medium (optional step) | Simple modal + simple wizard |
| **Backend changes** | None | None | None |
| **Future-proof** | Excellent | Good | Excellent |
| **Mental model clarity** | High (property ≠ engagement) | High (explicit "optional") | High (progressive) |

## Recommendation

**Alternative A** is recommended for immediate implementation due to its low effort and clean architecture alignment. It can be enhanced with **Alternative C's Quick Add modal** as a fast-follow, giving users both a detailed wizard and a speed-optimized entry point.

Alternative B is a reasonable middle ground but risks perpetuating the "do everything in one wizard" pattern that becomes hard to maintain as engagement types evolve.

---

## Appendix: Fields by Concept

### Property Fields (purpose-agnostic)
- Property type, title, description
- Address (street, city, neighborhood, district, country, coordinates)
- Physical characteristics (area, bedrooms, bathrooms, year built)
- Ownership (owner ID, ownership model, multi-unit flag)
- Features (interior, exterior, accessibility amenities)
- Media (photos, virtual tour URL)
- Status (available, rented, sold, archived, draft)

### Engagement Fields (purpose-specific)
- Engagement type (rental, sales, tax)
- Commission rate and type
- Start date, end date
- Notes, metadata
- Status (draft, active, paused, closed)

### Downstream Entity Fields (engagement-driven)
- **Rental engagement** → leases, renter accounts, monthly rent, security deposit
- **Sales engagement** → listings (asking price, features, photos), viewings, offers, transactions
- **Tax engagement** → tax declarations, assessments, notices
