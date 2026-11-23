# Next Steps: Page-by-Page Enhancement

## 🎯 Goal
Build beautiful, consistent, data-driven pages for each entity based on the backend structure.

---

## 📋 Page Enhancement Checklist

### Phase 1: Core List Pages (Current Priority)

#### ✅ **Already Done:**
- [x] OwnerManagementPage.vue - Filters redesigned
- [x] PropertiesPage.vue - Filters redesigned  
- [x] SidebarLayout - Dark teal theme
- [x] i18n translations - No more [object Object]

#### 🚧 **Next: Enhance Detail Pages**

**1. Property Detail Page** (`/properties/:id`)
- [ ] Tab layout with sections: Overview, Location, Characteristics, Financial, Documents, Images, Maintenance
- [ ] Image gallery with primary image carousel
- [ ] Owner quick access card
- [ ] Financial KPI cards (Purchase Price, Current Value, Rental Income)
- [ ] Features checklist with icons
- [ ] Map integration for GPS coordinates

**2. Owner Detail Page** (`/owners/:id` or `/property-owners/:id`)
- [ ] Tab layout: Overview, Properties, Financial, Documents, Bank Accounts
- [ ] Properties grid/list with thumbnails
- [ ] Financial statements table
- [ ] Bank accounts cards
- [ ] Verification status badge
- [ ] Document upload/management

**3. Renter Detail Page** (`/renter-management/:id`)
- [ ] Tab layout: Overview, Lease Info, Preferences, References, Documents
- [ ] Current lease card
- [ ] Employment & income section
- [ ] Emergency contact card
- [ ] References list
- [ ] Preferences chips/tags
- [ ] Verification status
- [ ] Credit score display

#### 🚧 **Then: Add Form/Onboarding Pages**

**4. Create Property Form** (`/properties/create`)
- [ ] Multi-step wizard (Already exists?)
- [ ] Step 1: Basic Info (Title, Type, Status)
- [ ] Step 2: Location (Address, GPS picker)
- [ ] Step 3: Characteristics (Bedrooms, Bathrooms, Area, etc.)
- [ ] Step 4: Features & Utilities (Checkboxes)
- [ ] Step 5: Financial (Prices)
- [ ] Step 6: Owner Selection
- [ ] Step 7: Images Upload
- [ ] Step 8: Documents
- [ ] Step 9: Review & Submit

**5. Onboard Owner Form** (`/property-owners/onboard`)
- [ ] Multi-step wizard (Already exists?)
- [ ] Step 1: Owner Type
- [ ] Step 2: Basic Info
- [ ] Step 3: Contact & Address
- [ ] Step 4: Tax & Financial
- [ ] Step 5: Documents
- [ ] Step 6: Bank Account (Optional)
- [ ] Step 7: Review

**6. Onboard Renter Form** (`/renter-management/onboard`)
- [ ] Multi-step wizard
- [ ] Step 1: Renter Type
- [ ] Step 2: Personal Info
- [ ] Step 3: Contact & Address
- [ ] Step 4: Employment & Income
- [ ] Step 5: Emergency Contact
- [ ] Step 6: References
- [ ] Step 7: Preferences
- [ ] Step 8: Documents
- [ ] Step 9: Review

---

## 🎨 Design System

### **Common Components Needed:**
1. **Card Component** - For detail page sections
2. **Tab Component** - For organizing detail pages
3. **Badge Component** - For status indicators
4. **KPI Card** - For stats/metrics
5. **Image Gallery** - For property/owner images
6. **Document Grid** - For file attachments
7. **Info List** - For displaying key-value pairs
8. **Map Component** - For GPS/location display

### **Color Scheme:**
- **Primary:** Dark teal `oklch(0.35 0.12 195)` in light mode
- **Active Status:** Teal/Green
- **Pending Status:** Yellow/Amber  
- **Suspended Status:** Red
- **Muted Text:** Gray

### **Spacing:**
- **Section Padding:** `p-6` or `p-8`
- **Card Gap:** `gap-6`
- **Element Spacing:** `mb-4` or `mt-4`

---

## 📝 Suggested Order of Implementation

1. **Property Detail Page** (Most important, has images)
2. **Owner Detail Page** (Simpler, good foundation)
3. **Renter Detail Page** (Most complex with preferences)
4. **Property Create Form** (Building on detail page)
5. **Owner Onboard Form** (Simplify current form)
6. **Renter Onboard Form** (Most complex form)

---

## 🔧 Technical Tasks

### Immediate Next Steps:
1. ✅ Fix filters - COMPLETED
2. 🔄 Create tab-based detail page layout
3. 🔄 Add Shadcn tab components
4. 🔄 Design card components
5. 🔄 Create image gallery component
6. 🔄 Add form components with validation

### Data Integration:
1. Connect all API endpoints properly
2. Remove mock data fallbacks
3. Handle loading/error states
4. Add optimistic updates
5. Implement real-time data refresh

---

## 📸 Example Layouts

### **Detail Page Structure:**
```
┌─────────────────────────────────────────┐
│  Header (Title, Status, Actions)      │
├─────────────────────────────────────────┤
│  Tabs: Overview | Details | Documents  │
├─────────────────────────────────────────┤
│                                         │
│  Content Section (Dynamic based on tab) │
│                                         │
│                                         │
└─────────────────────────────────────────┘
```

### **List Page Structure:**
```
┌─────────────────────────────────────────┐
│  Page Title + Action Buttons           │
├─────────────────────────────────────────┤
│  Search Bar                             │
├─────────────────────────────────────────┤
│  Filters (Compact Toolbar)              │
├─────────────────────────────────────────┤
│  Table                                  │
│  - Row 1                                │
│  - Row 2                                │
│  - ...                                  │
├─────────────────────────────────────────┤
│  Pagination                             │
└─────────────────────────────────────────┘
```
