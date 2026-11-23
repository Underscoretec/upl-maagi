# Properties as First-Class Entity - Enhancement Proposal

**Date**: 2025-01-26
**Status**: Proposed
**Author**: MAAGI Development Team
**Context**: Agency Portal Enhancement

## Executive Summary

This proposal outlines the enhancement of the Properties module to establish it as a true first-class entity alongside Owners, with improved navigation, comprehensive views, and flexible workflows for property management.

## Current State Analysis

### Existing Implementation

Based on the screenshot analysis, the Properties module currently has:

**✅ Already Implemented:**
- Top-level navigation entry "Properties" (showing count badge: 48)
- Properties list view at `/properties`
- Search functionality
- Filter and Refresh buttons
- "Add Property" action button
- Table view with columns:
  - Property Title (with description)
  - Property Code
  - Type (house, office, land, warehouse, retail, apartment)
  - Status (Available - shown in green badges)
  - Price (in FCFA currency)
- Grid/List view toggle buttons
- Checkbox selection for bulk actions
- Property icons/thumbnails
- 9 total properties displayed

**Properties Currently Visible:**
1. Belleview - House - FCFA 12,000
2. Bureau Commercial Centre-Ville - Office - FCFA 9,350,000,000
3. Terrain à Bâtir - Saly - Land - FCFA 3,960,000,000
4. Entrepôt Industriel Thiaroye - Warehouse - FCFA 13,200,000,000
5. Boutique Commerciale Sandaga - Retail - FCFA 3,520,000,000
6. Studio Meublé à Mermoz - Apartment - FCFA 1,980,000,000

### Current Architecture

**Existing Files** (Need to verify and enhance):
- `/src/features/properties/views/PropertyListView.vue` - ✅ Exists
- `/src/features/properties/components/*` - Need to check
- `/src/stores/property.ts` - Need to enhance
- Property-related routes in router

## Gaps and Enhancement Opportunities

### 1. Property List View Enhancements

**Current State:**
- ✅ Basic table with essential columns
- ✅ Search and filter buttons (UI only)
- ✅ View toggle (list/grid)
- ✅ Bulk selection

**Needed Enhancements:**

#### A. Advanced Filtering System
Currently has a "Filter" button but filters need to be expanded:

```typescript
// Enhanced Filter Interface
interface PropertyFilters {
  // Existing
  search?: string

  // NEW - Property Status Filters
  status?: 'available' | 'occupied' | 'under_maintenance' | 'reserved' | 'sold'
  listingType?: 'for_rent' | 'for_sale' | 'both'

  // NEW - Owner Filters
  ownerId?: string
  ownerName?: string

  // NEW - Location Filters
  city?: string
  region?: string
  district?: string

  // NEW - Property Type Filters (expand existing)
  propertyType?: 'house' | 'apartment' | 'office' | 'warehouse' | 'land' | 'retail' | 'commercial'

  // NEW - Price Range Filters
  minPrice?: number
  maxPrice?: number
  currency?: 'XOF' | 'USD' | 'EUR'

  // NEW - Size Filters
  minArea?: number
  maxArea?: number
  bedrooms?: number
  bathrooms?: number

  // NEW - Features
  furnished?: boolean
  parking?: boolean
  securityFeatures?: boolean

  // Sorting
  sortBy?: 'price' | 'created_at' | 'title' | 'status' | 'area'
  sortOrder?: 'asc' | 'desc'

  // Pagination
  page?: number
  limit?: number
}
```

**Implementation:**
- Create `PropertyFilters.vue` component
- Add filter panel that slides out from the right
- Include saved filter presets:
  - "Available for Rent"
  - "Available for Sale"
  - "Vacant Properties"
  - "High Value Properties"
  - "Needs Maintenance"
- Filter count badge on Filter button
- "Clear All Filters" option

#### B. Enhanced Table Columns

**Add Optional Columns:**
- Owner Name (with link to owner profile)
- Location (City/District)
- Area/Size
- Bedrooms/Bathrooms
- Occupancy Status
- Last Updated
- Actions (Quick View, Edit, More)

**Column Customization:**
- Allow users to show/hide columns
- Save column preferences
- Reorder columns via drag-and-drop

#### C. Grid View Implementation

Currently shows grid toggle button but needs implementation:

```vue
<!-- Grid View Card Component -->
<template>
  <div class="property-grid">
    <div
      v-for="property in properties"
      :key="property.id"
      class="property-card"
    >
      <!-- Property Image -->
      <div class="property-image">
        <img :src="property.primaryImage" :alt="property.title" />
        <div class="property-badges">
          <span class="status-badge">{{ property.status }}</span>
          <span class="type-badge">{{ property.type }}</span>
        </div>
      </div>

      <!-- Property Info -->
      <div class="property-info">
        <h3 class="property-title">{{ property.title }}</h3>
        <p class="property-code">{{ property.code }}</p>
        <p class="property-location">
          <MapPinIcon /> {{ property.location.city }}
        </p>

        <!-- Property Stats -->
        <div class="property-stats">
          <span v-if="property.bedrooms">
            <BedIcon /> {{ property.bedrooms }}
          </span>
          <span v-if="property.bathrooms">
            <BathIcon /> {{ property.bathrooms }}
          </span>
          <span v-if="property.area">
            <AreaIcon /> {{ property.area }} m²
          </span>
        </div>

        <!-- Price -->
        <div class="property-price">
          {{ formatCurrency(property.price) }}
          <span class="price-period" v-if="property.rentPeriod">
            /{{ property.rentPeriod }}
          </span>
        </div>

        <!-- Owner -->
        <div class="property-owner">
          <UserIcon />
          <router-link :to="`/owners/${property.ownerId}`">
            {{ property.ownerName }}
          </router-link>
        </div>

        <!-- Actions -->
        <div class="property-actions">
          <button @click="viewProperty(property)" class="btn-primary">
            View Details
          </button>
          <button @click="quickView(property)" class="btn-outline">
            <EyeIcon />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
```

#### D. Bulk Actions Enhancement

Expand beyond basic selection:
- Bulk status updates
- Bulk owner assignment
- Bulk export (PDF, CSV, Excel)
- Bulk delete (with confirmation)
- Generate reports for selected properties

#### E. Quick Actions Menu

Add quick access actions:
- "Add Property" (primary button - already exists ✅)
- "Import Properties" (CSV/Excel upload)
- "Export All" (with filter respect)
- "Property Reports"
- "Maintenance Dashboard"

### 2. Property Detail View Implementation

**NEW - Create Comprehensive Detail View**

**Route:** `/properties/:id`

**Layout Structure:**
```vue
<template>
  <div class="property-detail-view">
    <!-- Header -->
    <PropertyDetailHeader
      :property="property"
      @edit="editProperty"
      @delete="deleteProperty"
      @share="shareProperty"
    />

    <!-- Image Gallery -->
    <PropertyImageGallery
      :images="property.images"
      :primaryImage="property.primaryImage"
    />

    <!-- Tabbed Content -->
    <div class="property-tabs">
      <TabNavigation
        :tabs="tabs"
        v-model="activeTab"
      />

      <TabPanel v-show="activeTab === 'overview'">
        <PropertyOverviewTab :property="property" />
      </TabPanel>

      <TabPanel v-show="activeTab === 'financials'">
        <PropertyFinancialsTab :property="property" />
      </TabPanel>

      <TabPanel v-show="activeTab === 'occupants'">
        <PropertyOccupantsTab :property="property" />
      </TabPanel>

      <TabPanel v-show="activeTab === 'maintenance'">
        <PropertyMaintenanceTab :property="property" />
      </TabPanel>

      <TabPanel v-show="activeTab === 'documents'">
        <PropertyDocumentsTab :property="property" />
      </TabPanel>
    </div>
  </div>
</template>
```

#### Tab 1: Overview
**Components to Create:**
- Property address and location (with map integration)
- Property specifications:
  - Type, Area, Bedrooms, Bathrooms
  - Year built, Condition
  - Features and amenities
- Owner information:
  - Owner name with profile link
  - Contact information
  - Ownership since date
- Listing details:
  - Price/Rent
  - Listing type (For Rent/Sale)
  - Availability status
  - Property code
- Quick statistics:
  - Total rent collected (if rental)
  - Occupancy rate
  - Average maintenance cost
  - Last inspection date

#### Tab 2: Financials
**Components to Create:**
- Rental Income Section:
  - Monthly/Annual income
  - Payment history chart
  - Rent collection rate
  - Outstanding payments
- Expenses Section:
  - Maintenance costs
  - Property taxes
  - Insurance
  - Management fees
  - Utilities (if owner-paid)
- Commission Structure:
  - Commission type and rate
  - Commission history
  - Payment schedule
- ROI Metrics:
  - Return on investment
  - Net operating income
  - Cap rate
  - Cash flow analysis
- Tax Information:
  - Tax ID
  - Tax status
  - Tax payment history
  - Upcoming tax deadlines

#### Tab 3: Occupants
**Components to Create:**

**For Rental Properties:**
- Current Tenant Section:
  - Tenant name and contact
  - Lease start/end dates
  - Monthly rent amount
  - Security deposit
  - Payment status
  - Lease document link
  - "View Tenant Profile" button
- Lease Terms:
  - Lease duration
  - Renewal terms
  - Notice period
  - Special conditions
- Payment History:
  - Table of rent payments
  - Payment method
  - Late payments highlighted
- Occupancy History:
  - Timeline of past tenants
  - Average occupancy duration
  - Turnover rate

**For Sale Properties:**
- Interested Buyers:
  - List of prospects
  - Viewing history
  - Offer status
  - Contact information
- Sale History:
  - Previous sale attempts
  - Price history
  - Offer history
- Buyer Notes:
  - Agent notes
  - Buyer preferences
  - Follow-up actions

**For Vacant Properties:**
- Vacancy Information:
  - Vacant since date
  - Reason for vacancy
  - Marketing status
  - Showing schedule
- Previous Occupant:
  - Last tenant/owner
  - Move-out date
  - Move-out condition
  - Security deposit status

#### Tab 4: Maintenance
**Components to Create:**
- Active Requests:
  - Open maintenance tickets
  - Priority level
  - Assigned vendor
  - Estimated completion
  - Status tracking
- Maintenance History:
  - Timeline of completed work
  - Work description
  - Cost breakdown
  - Vendor information
  - Before/after photos
- Scheduled Maintenance:
  - Upcoming preventive maintenance
  - Recurring tasks (HVAC, plumbing checks)
  - Calendar view
  - Vendor assignments
- Maintenance Costs:
  - YTD maintenance spend
  - Average cost per request
  - Cost by category
  - Budget vs. actual
- Vendor Management:
  - Preferred vendors list
  - Vendor ratings
  - Contact information
  - Service history

#### Tab 5: Documents (NEW)
**Components to Create:**
- Property Documents:
  - Title deeds
  - Ownership papers
  - Property certificates
  - Building permits
- Lease Documents:
  - Current lease agreement
  - Previous leases
  - Addendums
  - Renewal documents
- Financial Documents:
  - Tax documents
  - Insurance policies
  - Utility bills
  - Invoices and receipts
- Maintenance Documents:
  - Work orders
  - Warranties
  - Inspection reports
  - Contractor agreements
- Photos and Media:
  - Property photos
  - Floor plans
  - Virtual tours
  - Marketing materials
- Document Upload:
  - Drag-and-drop upload
  - Document categorization
  - Version control
  - Access permissions

### 3. Property Creation Flow Enhancement

**Current Flow** (Assumed):
- Single form or basic wizard
- May not have optimal owner assignment

**Enhanced Two-Path Flow:**

#### Path A: From Properties List (Primary)

**Location:** `/properties` → "Add Property" button → `/properties/create`

```vue
<!-- Multi-Step Wizard -->
<template>
  <PropertyCreationWizard>
    <!-- Step 1: Property Basics -->
    <WizardStep
      :step="1"
      title="Property Information"
      description="Enter basic property details"
    >
      <PropertyBasicsForm
        v-model="propertyData"
        @next="goToStep(2)"
      />
      <!-- Fields:
        - Property Title
        - Property Type
        - Listing Type (For Rent/Sale/Both)
        - Address (with autocomplete)
        - City, Region, District
        - Property Description
        - Area/Size
        - Bedrooms, Bathrooms
        - Year Built
      -->
    </WizardStep>

    <!-- Step 2: Owner Assignment -->
    <WizardStep
      :step="2"
      title="Owner Assignment"
      description="Assign property to an owner"
    >
      <OwnerAssignmentForm
        v-model="propertyData.owner"
        @next="goToStep(3)"
        @back="goToStep(1)"
      />
      <!-- Options:
        1. Search Existing Owners
           - Searchable dropdown with owner details
           - Show owner's existing properties
           - Quick view of owner info

        2. Create New Owner (Quick Form)
           - Inline owner creation
           - Minimal fields (name, email, phone, type)
           - Full owner profile can be completed later
           - "Save & Continue" adds owner and proceeds

        3. Assign Later
           - Skip owner assignment
           - Can be assigned from property details later
           - Shows as "Unassigned" in list
      -->
    </WizardStep>

    <!-- Step 3: Financial Setup -->
    <WizardStep
      :step="3"
      title="Financial Details"
      description="Set pricing and commission structure"
    >
      <PropertyFinancialsForm
        v-model="propertyData.financials"
        @next="goToStep(4)"
        @back="goToStep(2)"
      />
      <!-- Fields:
        - Price/Rent Amount
        - Currency (XOF, USD, EUR)
        - Rent Period (Monthly, Yearly) if rental
        - Security Deposit
        - Commission Type (%, Fixed)
        - Commission Rate/Amount
        - Payment Terms
        - Tax Information
      -->
    </WizardStep>

    <!-- Step 4: Features & Media -->
    <WizardStep
      :step="4"
      title="Additional Information"
      description="Add features and photos"
    >
      <PropertyFeaturesForm
        v-model="propertyData.features"
        @next="goToStep(5)"
        @back="goToStep(3)"
      />
      <!-- Sections:
        1. Features & Amenities
           - Furnished (Yes/No)
           - Parking spaces
           - Security features
           - Utilities included
           - Appliances
           - Internet/WiFi

        2. Property Photos
           - Drag & drop upload
           - Multiple image support
           - Set primary image
           - Image captions
           - Automatic thumbnail generation

        3. Documents (Optional)
           - Upload property documents
           - Title deeds
           - Certificates
      -->
    </WizardStep>

    <!-- Step 5: Review & Confirm -->
    <WizardStep
      :step="5"
      title="Review"
      description="Review and create property"
    >
      <PropertyReviewForm
        :propertyData="propertyData"
        @confirm="createProperty"
        @back="goToStep(4)"
        @edit-step="goToStep"
      />
      <!-- Display:
        - Summary of all entered data
        - Edit buttons for each section
        - "Create Property" button
        - "Save as Draft" option
      -->
    </WizardStep>
  </PropertyCreationWizard>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { usePropertyStore } from '@/stores/property'

const router = useRouter()
const propertyStore = usePropertyStore()

const propertyData = ref({
  title: '',
  type: '',
  listingType: '',
  address: {},
  specifications: {},
  owner: null,
  financials: {},
  features: {},
  images: []
})

const currentStep = ref(1)

const goToStep = (step: number) => {
  currentStep.value = step
}

const createProperty = async () => {
  try {
    const newProperty = await propertyStore.createProperty(propertyData.value)
    router.push(`/properties/${newProperty.id}`)
  } catch (error) {
    // Handle error
  }
}
</script>
```

#### Path B: From Owner Profile (Contextual)

**Location:** `/owners/:id` → Properties Tab → "Add Property" button

**Differences:**
- Step 2 (Owner Assignment) is **pre-filled and locked**
- User starts at Step 1 but owner is already selected
- Shows "Adding property for [Owner Name]" in wizard header
- Success returns to owner's properties tab
- Property is immediately visible in owner's property list

**Implementation:**
```vue
<!-- In OwnerDetailView.vue - Properties Tab -->
<template>
  <div class="owner-properties-tab">
    <div class="tab-header">
      <h3>Properties ({{ ownerProperties.length }})</h3>
      <router-link
        :to="{
          name: 'properties-create',
          query: { ownerId: owner.id }
        }"
        class="btn-primary"
      >
        <PlusIcon /> Add Property
      </router-link>
    </div>

    <!-- Properties Grid/List -->
    <PropertyGrid
      :properties="ownerProperties"
      :showOwner="false"
    />
  </div>
</template>

<!-- In PropertyCreationWizard.vue -->
<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

onMounted(() => {
  // Pre-fill owner if coming from owner profile
  if (route.query.ownerId) {
    propertyData.value.owner = {
      id: route.query.ownerId,
      locked: true // Prevent changing owner
    }
    // Optionally skip to Step 1 (instead of showing Step 2)
  }
})
</script>
```

### 4. Enhanced Owner Profile Integration

**File:** `/src/features/owners/views/OwnerDetailView.vue`

**Current State:** Likely has basic tabs

**Enhancement:** Improve Properties Tab

```vue
<!-- Owner Detail View - Properties Tab Enhancement -->
<template>
  <TabPanel name="properties">
    <div class="owner-properties-section">
      <!-- Summary Cards -->
      <div class="properties-summary">
        <StatCard
          icon="building"
          label="Total Properties"
          :value="ownerProperties.length"
        />
        <StatCard
          icon="check-circle"
          label="Rented"
          :value="rentedCount"
          color="success"
        />
        <StatCard
          icon="circle"
          label="Vacant"
          :value="vacantCount"
          color="warning"
        />
        <StatCard
          icon="dollar-sign"
          label="For Sale"
          :value="forSaleCount"
          color="primary"
        />
      </div>

      <!-- Filters for Owner's Properties -->
      <div class="properties-filters">
        <select v-model="propertyFilter" class="filter-select">
          <option value="all">All Properties</option>
          <option value="rented">Rented</option>
          <option value="vacant">Vacant</option>
          <option value="for_sale">For Sale</option>
        </select>

        <div class="view-toggle">
          <button
            :class="{ active: viewMode === 'grid' }"
            @click="viewMode = 'grid'"
          >
            <GridIcon />
          </button>
          <button
            :class="{ active: viewMode === 'list' }"
            @click="viewMode = 'list'"
          >
            <ListIcon />
          </button>
        </div>

        <button class="btn-primary" @click="addProperty">
          <PlusIcon /> Add Property
        </button>
      </div>

      <!-- Properties Display -->
      <PropertyGrid
        v-if="viewMode === 'grid'"
        :properties="filteredProperties"
        :showOwner="false"
        @property-click="viewProperty"
      />

      <PropertyTable
        v-else
        :properties="filteredProperties"
        :columns="['title', 'code', 'type', 'status', 'price', 'actions']"
        :showOwner="false"
        @property-click="viewProperty"
      />

      <!-- Empty State -->
      <div v-if="ownerProperties.length === 0" class="empty-state">
        <BuildingIcon class="empty-icon" />
        <h3>No Properties Yet</h3>
        <p>Add properties to this owner's portfolio</p>
        <button class="btn-primary" @click="addProperty">
          Add First Property
        </button>
      </div>

      <!-- Property Quick Metrics -->
      <div class="property-metrics">
        <h4>Portfolio Overview</h4>
        <div class="metrics-grid">
          <MetricCard
            label="Total Property Value"
            :value="formatCurrency(totalValue)"
          />
          <MetricCard
            label="Monthly Rental Income"
            :value="formatCurrency(monthlyIncome)"
          />
          <MetricCard
            label="Average Property Value"
            :value="formatCurrency(averageValue)"
          />
          <MetricCard
            label="Occupancy Rate"
            :value="`${occupancyRate}%`"
          />
        </div>
      </div>
    </div>
  </TabPanel>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const propertyFilter = ref('all')
const viewMode = ref<'grid' | 'list'>('grid')

const props = defineProps<{
  owner: Owner
  ownerProperties: Property[]
}>()

const filteredProperties = computed(() => {
  if (propertyFilter.value === 'all') return props.ownerProperties

  return props.ownerProperties.filter(p => {
    switch (propertyFilter.value) {
      case 'rented':
        return p.status === 'occupied' && p.listingType === 'for_rent'
      case 'vacant':
        return p.status === 'available'
      case 'for_sale':
        return p.listingType === 'for_sale'
      default:
        return true
    }
  })
})

const rentedCount = computed(() =>
  props.ownerProperties.filter(p =>
    p.status === 'occupied' && p.listingType === 'for_rent'
  ).length
)

const vacantCount = computed(() =>
  props.ownerProperties.filter(p => p.status === 'available').length
)

const forSaleCount = computed(() =>
  props.ownerProperties.filter(p => p.listingType === 'for_sale').length
)

const totalValue = computed(() =>
  props.ownerProperties.reduce((sum, p) => sum + (p.price || 0), 0)
)

const monthlyIncome = computed(() =>
  props.ownerProperties
    .filter(p => p.status === 'occupied' && p.listingType === 'for_rent')
    .reduce((sum, p) => sum + (p.monthlyRent || 0), 0)
)

const averageValue = computed(() =>
  props.ownerProperties.length > 0
    ? totalValue.value / props.ownerProperties.length
    : 0
)

const occupancyRate = computed(() => {
  const rentableProperties = props.ownerProperties.filter(p =>
    p.listingType === 'for_rent'
  )
  if (rentableProperties.length === 0) return 0

  const occupied = rentableProperties.filter(p => p.status === 'occupied').length
  return Math.round((occupied / rentableProperties.length) * 100)
})

const addProperty = () => {
  router.push({
    name: 'properties-create',
    query: { ownerId: props.owner.id }
  })
}

const viewProperty = (property: Property) => {
  router.push(`/properties/${property.id}`)
}
</script>
```

### 5. Navigation Enhancement

**File:** `/src/components/dashboard/AdaptiveNavigation.vue` or `/src/router/index.ts`

**Current:** Properties shows count (48)

**Enhancement:**
```typescript
// Navigation Configuration
const navigationItems = [
  {
    id: 'dashboard',
    label: 'Dashboard',
    icon: 'layout-dashboard',
    route: '/agency/overview',
    badge: null
  },
  {
    id: 'property-owners',
    label: 'Property Owners',
    icon: 'users',
    route: '/owners',
    badge: { count: 20, variant: 'primary' },
    children: [
      { label: 'All Owners', route: '/owners' },
      { label: 'Add Owner', route: '/owners/create' },
      { label: 'Owner Reports', route: '/owners/reports' }
    ]
  },
  {
    id: 'properties',
    label: 'Properties',
    icon: 'building',
    route: '/properties',
    badge: { count: 48, variant: 'info' },
    children: [
      { label: 'All Properties', route: '/properties' },
      { label: 'Available', route: '/properties?status=available' },
      { label: 'Occupied', route: '/properties?status=occupied' },
      { label: 'For Sale', route: '/properties?listing_type=for_sale' },
      { label: 'Add Property', route: '/properties/create' },
      { label: 'Property Reports', route: '/properties/reports' }
    ]
  },
  // ... rest of navigation
]
```

### 6. Cross-Linking Strategy

**Owner → Property Links:**
- Owner list: Show property count as clickable badge
- Owner details: Properties tab with grid/list of properties
- Each property card: Click to view property details

**Property → Owner Links:**
- Property list: Show owner name (if assigned)
- Property details: Owner section with link to owner profile
- Owner quick view modal on hover

**Breadcrumb Navigation:**
```
Properties > Bureau Commercial Centre-Ville > Overview
Properties > Filter: Available for Rent > Results
Owners > Amadou Diop > Properties > Add Property
```

## Bulk Operations & Import System

### Overview

MAAGI already has a comprehensive bulk import system implemented in the backend (`/internal/modules/import/`) that supports importing owners, properties, and leases. This section outlines how to integrate bulk operations seamlessly into the agency portal workflow.

### Existing Backend Infrastructure

**✅ Already Implemented:**

**Backend Components:**
- **Domain Models**:
  - `ImportJob` - Tracks import job status, progress, and validation errors
  - `ImportTemplate` - Provides CSV templates for owners, properties, and leases
  - `ValidationError` - Structured error reporting for failed records

- **Import Types**: Support for three entity types
  - `owners` - Property owner bulk import
  - `properties` - Property bulk import
  - `leases` - Lease/rental agreement bulk import

- **Validators**: Entity-specific validation
  - `OwnerValidator` - Email uniqueness, owner type (individual/corporate), required fields
  - `PropertyValidator` - Property type, address validation, owner linking
  - `LeaseValidator` - Property linking, date validation, rent calculations

- **HTTP Endpoints** (`/api/v1/import/`):
  - `GET /templates` - Download CSV templates
  - `POST /validate` - Validate CSV before import
  - `POST /execute` - Execute import job
  - `GET /:id/status` - Track import progress
  - `GET /:id/report` - Get detailed error report
  - `GET /jobs` - List import history

- **Features**:
  - Batch processing (100 records per batch)
  - Real-time progress tracking
  - Detailed validation with row-level error reporting
  - Tenant isolation (all imports scoped to user's tenant)
  - CSV parsing with header detection

**Frontend Components** (Basic):
- `FileUploader.vue` - Drag & drop file upload (CSV only)
- `ImportProgress.vue` - Basic progress tracking
- `ValidationResults.vue` - Display validation errors
- `TemplateDownload.vue` - Download CSV templates
- `import.service.ts` - API service for import operations

### What Needs to Be Added

#### 1. Enhanced CSV Templates (Aligned with MAAGI Data Model)

The existing templates need to be updated to match MAAGI's Senegalese real estate context:

**Updated Property Import Template:**
```csv
property_code,title,description,owner_email,property_type,listing_type,status,price,currency,monthly_rent,rent_period,security_deposit,street,city,region,district,postal_code,country,area,area_unit,bedrooms,bathrooms,floors,year_built,condition,furnished,parking_spaces,commission_type,commission_rate,commission_amount
TST01-DKR01-X,"Villa Almadies","Luxueuse villa avec vue mer",owner@example.com,house,for_rent,available,0,XOF,500000,monthly,1000000,"Route de la Corniche Ouest",Dakar,Dakar,Almadies,12000,Senegal,250,sqm,4,3,2,2020,excellent,true,2,percentage,10,
TST02-DKR02-Y,"Bureau Centre-Ville","Espace bureau moderne",owner@example.com,office,for_sale,available,150000000,XOF,,,,"Rue Vincens",Dakar,Dakar,Plateau,11000,Senegal,120,sqm,0,2,1,2018,good,false,1,fixed,,2000000
TST03-THIES-Z,"Appartement Résidentiel","Appartement 3 pièces",owner@example.com,apartment,for_rent,occupied,0,XOF,350000,monthly,700000,"Avenue Lamine Gueye",Thies,Thies,Centre-Ville,21000,Senegal,85,sqm,2,1,0,2019,good,false,1,percentage,8,
```

**Field Mappings:**
- `currency`: Always `XOF` (West African CFA franc)
- `property_type`: `house | apartment | office | warehouse | land | retail | commercial | industrial`
- `listing_type`: `for_rent | for_sale | both`
- `status`: `available | occupied | under_maintenance | reserved | sold | off_market`
- `city`: Senegalese cities (Dakar, Thies, Saint-Louis, Kaolack, Ziguinchor, etc.)
- `region`: Senegalese regions
- `commission_type`: `percentage | fixed`
- `condition`: `excellent | good | fair | needs_repair`

**Updated Owner Import Template:**
```csv
email,first_name,last_name,company_name,manager_name,phone,owner_type,status,profession,nationality,date_of_birth,place_of_birth,street,city,region,postal_code,country,tax_management_preference,default_commission_type,default_commission_value
amadou.diop@example.com,Amadou,Diop,,,+221771234567,individual,active,Entrepreneur,Senegalese,1980-05-15,Dakar,Rue 10,Dakar,Dakar,12000,Senegal,agency_managed,percentage,10
fatou.sall@example.com,Fatou,Sall,,,+221772345678,individual,active,Médecin,Senegalese,1975-08-20,Thies,Avenue Hassan II,Thies,Thies,21000,Senegal,self_managed,percentage,8
,,,"Société Immobilière Sahel","Cheikh Ndiaye",+221773456789,corporate,active,,,,15 Boulevard de la République,Dakar,Dakar,12000,Senegal,agency_managed,fixed,50000
```

**Field Mappings:**
- `owner_type`: `individual | corporate`
- `status`: `active | inactive | pending | suspended`
- `nationality`: Common: `Senegalese`, `French`, `Mauritanian`, etc.
- `phone`: International format with `+221` (Senegal country code)
- `tax_management_preference`: `agency_managed | self_managed`
- `default_commission_type`: `percentage | fixed`

#### 2. UI Integration Points

**A. Property List View Integration**

Add bulk operations toolbar to `/properties` view:

```vue
<!-- In PropertyListView.vue -->
<template>
  <div class="property-list-view">
    <!-- Header with bulk actions -->
    <div class="list-header">
      <h1>Properties ({{ totalProperties }})</h1>

      <!-- Bulk Actions Toolbar -->
      <div class="bulk-actions">
        <button @click="openImportWizard" class="btn-outline">
          <UploadIcon /> Import Properties
        </button>
        <button
          @click="exportSelected"
          :disabled="!hasSelection"
          class="btn-outline"
        >
          <DownloadIcon /> Export Selected
        </button>
        <button
          @click="bulkUpdateStatus"
          :disabled="!hasSelection"
          class="btn-outline"
        >
          <EditIcon /> Update Status
        </button>
        <button
          @click="bulkDelete"
          :disabled="!hasSelection"
          class="btn-outline text-red-600"
        >
          <TrashIcon /> Delete Selected
        </button>
      </div>

      <button @click="openCreateWizard" class="btn-primary">
        <PlusIcon /> Add Property
      </button>
    </div>

    <!-- Selection info bar -->
    <div v-if="hasSelection" class="selection-bar">
      <span>{{ selectedCount }} properties selected</span>
      <button @click="clearSelection" class="btn-link">Clear Selection</button>
    </div>

    <!-- Properties Table/Grid -->
    <PropertyTable
      v-model:selection="selectedProperties"
      :properties="properties"
      :show-checkboxes="true"
    />
  </div>
</template>
```

**B. Owner List View Integration**

Similar bulk operations for owners:

```vue
<!-- In OwnerListView.vue -->
<div class="bulk-actions">
  <button @click="openImportWizard('owners')" class="btn-outline">
    <UploadIcon /> Import Owners
  </button>
  <button @click="exportOwners" class="btn-outline">
    <DownloadIcon /> Export Owners
  </button>
</div>
```

**C. Dedicated Bulk Import Page**

Create `/agency/bulk-import` page with wizard flow:

```
/agency/bulk-import
  Step 1: Select Import Type (Owners | Properties | Leases)
  Step 2: Download Template (with sample data)
  Step 3: Upload CSV File
  Step 4: Validate & Preview (show first 10 rows + errors)
  Step 5: Execute Import (real-time progress)
  Step 6: View Results (success/failure summary)
```

#### 3. Enhanced Frontend Components

**A. Import Wizard Component**

```vue
<!-- /src/features/bulk-import/components/ImportWizard.vue -->
<template>
  <div class="import-wizard">
    <!-- Progress Steps -->
    <StepIndicator :steps="steps" :current="currentStep" />

    <!-- Step 1: Import Type Selection -->
    <div v-if="currentStep === 1">
      <ImportTypeSelector
        v-model="importConfig.type"
        @next="validateAndNext"
      />
    </div>

    <!-- Step 2: Template Download -->
    <div v-if="currentStep === 2">
      <TemplateDownload
        :import-type="importConfig.type"
        @downloaded="goToNext"
        @skip="goToNext"
      />
    </div>

    <!-- Step 3: File Upload -->
    <div v-if="currentStep === 3">
      <FileUploader
        @file-selected="handleFileUpload"
        :accept="['.csv']"
      />
    </div>

    <!-- Step 4: Validation & Preview -->
    <div v-if="currentStep === 4">
      <ValidationResults
        :validation-result="validationResult"
        :preview-data="previewData"
        @confirm="executeImport"
        @back="goToPrevious"
      />
    </div>

    <!-- Step 5: Import Progress -->
    <div v-if="currentStep === 5">
      <ImportProgress
        :job-id="currentJobId"
        @complete="handleImportComplete"
      />
    </div>

    <!-- Step 6: Results Summary -->
    <div v-if="currentStep === 6">
      <ImportResultsSummary
        :job="completedJob"
        @view-entities="navigateToEntities"
        @start-new="resetWizard"
      />
    </div>
  </div>
</template>
```

**B. Validation Results Component (Enhanced)**

```vue
<!-- Enhanced ValidationResults.vue -->
<template>
  <div class="validation-results">
    <!-- Summary Cards -->
    <div class="summary-grid">
      <StatCard
        icon="file"
        label="Total Records"
        :value="validationResult.totalRecords"
      />
      <StatCard
        icon="check-circle"
        label="Valid Records"
        :value="validRecords"
        color="success"
      />
      <StatCard
        icon="alert-circle"
        label="Errors"
        :value="errorCount"
        color="error"
      />
      <StatCard
        icon="warning"
        label="Warnings"
        :value="warningCount"
        color="warning"
      />
    </div>

    <!-- Preview Table (First 10 rows) -->
    <div class="preview-section">
      <h3>Preview (First 10 Records)</h3>
      <table class="preview-table">
        <thead>
          <tr>
            <th v-for="header in headers" :key="header">{{ header }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(row, index) in previewData"
            :key="index"
            :class="{ 'has-error': rowHasError(index) }"
          >
            <td v-for="(value, key) in row" :key="key">
              {{ value }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Error List -->
    <div v-if="hasErrors" class="error-section">
      <h3>Validation Errors ({{ errorCount }})</h3>
      <div class="error-list">
        <div
          v-for="error in validationResult.validationErrors"
          :key="`${error.row}-${error.column}`"
          class="error-item"
        >
          <div class="error-header">
            <span class="error-row">Row {{ error.row }}</span>
            <span class="error-column">{{ error.column }}</span>
          </div>
          <p class="error-message">{{ error.message }}</p>
        </div>
      </div>
    </div>

    <!-- Actions -->
    <div class="actions">
      <button @click="$emit('back')" class="btn-outline">
        <ArrowLeftIcon /> Back
      </button>
      <button
        @click="downloadErrorReport"
        v-if="hasErrors"
        class="btn-outline"
      >
        <DownloadIcon /> Download Error Report
      </button>
      <button
        @click="$emit('confirm')"
        :disabled="!canProceed"
        class="btn-primary"
      >
        Import {{ validRecords }} Records <ArrowRightIcon />
      </button>
    </div>
  </div>
</template>
```

**C. Import Results Summary Component**

```vue
<!-- /src/features/bulk-import/components/ImportResultsSummary.vue -->
<template>
  <div class="import-results-summary">
    <!-- Success Animation -->
    <div class="success-icon">
      <CheckCircleIcon class="text-green-600" />
    </div>

    <h2>Import Completed</h2>

    <!-- Results Grid -->
    <div class="results-grid">
      <StatCard
        icon="database"
        label="Total Records"
        :value="job.totalRecords"
      />
      <StatCard
        icon="check"
        label="Successfully Imported"
        :value="job.successfulRecords"
        color="success"
      />
      <StatCard
        icon="x"
        label="Failed"
        :value="job.failedRecords"
        color="error"
      />
      <StatCard
        icon="clock"
        label="Duration"
        :value="duration"
      />
    </div>

    <!-- Error Summary (if any) -->
    <div v-if="job.failedRecords > 0" class="error-summary">
      <h3>Failed Records</h3>
      <p>{{ job.failedRecords }} records failed to import. Common errors:</p>
      <ul>
        <li v-for="(count, error) in errorSummary" :key="error">
          {{ error }}: {{ count }} occurrences
        </li>
      </ul>
      <button @click="downloadErrorReport" class="btn-outline">
        <DownloadIcon /> Download Full Error Report
      </button>
    </div>

    <!-- Actions -->
    <div class="actions">
      <button @click="$emit('view-entities')" class="btn-primary">
        View Imported {{ entityType }}s
      </button>
      <button @click="$emit('start-new')" class="btn-outline">
        Start New Import
      </button>
      <router-link to="/agency/overview" class="btn-link">
        Return to Dashboard
      </router-link>
    </div>
  </div>
</template>
```

#### 4. Bulk Export Functionality

**Export Selected Properties to CSV:**

```typescript
// /src/services/export.service.ts
export class ExportService {
  async exportPropertiesToCSV(propertyIds: string[]): Promise<void> {
    const properties = await propertyService.getByIds(propertyIds)

    const csvData = properties.map(p => ({
      property_code: p.code,
      title: p.title,
      description: p.description,
      owner_email: p.ownerEmail,
      property_type: p.type,
      listing_type: p.listingType,
      status: p.status,
      price: p.price,
      currency: 'XOF',
      monthly_rent: p.monthlyRent,
      city: p.address.city,
      region: p.address.region,
      area: p.specifications.area,
      bedrooms: p.specifications.bedrooms,
      bathrooms: p.specifications.bathrooms,
      // ... all other fields
    }))

    const csv = this.convertToCSV(csvData)
    this.downloadFile(csv, `properties_export_${Date.now()}.csv`)
  }

  async exportAllProperties(filters: PropertyFilters): Promise<void> {
    const properties = await propertyService.list(filters)
    // Same as above
  }
}
```

#### 5. Bulk Update Operations

**Bulk Status Update:**

```vue
<!-- BulkStatusUpdate.vue -->
<template>
  <Modal v-model="isOpen" title="Update Property Status">
    <p>Update status for {{ selectedCount }} properties</p>

    <select v-model="newStatus" class="form-select">
      <option value="available">Available</option>
      <option value="occupied">Occupied</option>
      <option value="under_maintenance">Under Maintenance</option>
      <option value="reserved">Reserved</option>
      <option value="sold">Sold</option>
      <option value="off_market">Off Market</option>
    </select>

    <template #actions>
      <button @click="cancel" class="btn-outline">Cancel</button>
      <button @click="confirmUpdate" class="btn-primary">
        Update {{ selectedCount }} Properties
      </button>
    </template>
  </Modal>
</template>

<script setup lang="ts">
const confirmUpdate = async () => {
  await propertyService.bulkUpdateStatus(selectedProperties, newStatus)
  // Refresh list
  // Show success notification
}
</script>
```

#### 6. Import History View

**Track Past Imports:**

```vue
<!-- /src/features/bulk-import/views/ImportHistoryView.vue -->
<template>
  <div class="import-history-view">
    <h1>Import History</h1>

    <!-- Filters -->
    <div class="filters">
      <select v-model="typeFilter">
        <option value="">All Types</option>
        <option value="owners">Owners</option>
        <option value="properties">Properties</option>
        <option value="leases">Leases</option>
      </select>

      <select v-model="statusFilter">
        <option value="">All Statuses</option>
        <option value="completed">Completed</option>
        <option value="failed">Failed</option>
        <option value="processing">Processing</option>
      </select>
    </div>

    <!-- Import Jobs Table -->
    <table class="import-jobs-table">
      <thead>
        <tr>
          <th>Import Type</th>
          <th>File Name</th>
          <th>Status</th>
          <th>Total Records</th>
          <th>Successful</th>
          <th>Failed</th>
          <th>Date</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="job in importJobs" :key="job.id">
          <td>
            <span class="badge">{{ job.type }}</span>
          </td>
          <td>{{ job.fileName }}</td>
          <td>
            <StatusBadge :status="job.status" />
          </td>
          <td>{{ job.totalRecords }}</td>
          <td class="text-green-600">{{ job.successfulRecords }}</td>
          <td class="text-red-600">{{ job.failedRecords }}</td>
          <td>{{ formatDate(job.createdAt) }}</td>
          <td>
            <button @click="viewReport(job)" class="btn-sm">
              View Report
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
```

### Integration with Agency Workflow

**1. Dashboard Quick Action:**
```vue
<!-- In AgencyDashboard.vue -->
<QuickAction
  icon="upload"
  label="Bulk Import"
  description="Import owners, properties, or leases"
  @click="navigateTo('/agency/bulk-import')"
/>
```

**2. Navigation Menu Entry:**
```typescript
{
  id: 'bulk-operations',
  label: 'Bulk Operations',
  icon: 'database',
  route: '/agency/bulk-import',
  badge: null,
  permissions: ['bulk_import:execute']
}
```

**3. Contextual Entry Points:**
- **Property List**: "Import Properties" button in toolbar
- **Owner List**: "Import Owners" button in toolbar
- **Lease/Rental List**: "Import Leases" button in toolbar
- **Dashboard**: "Bulk Import" quick action card

### Backend Enhancements Needed

**1. Update Templates to Match MAAGI Data Model:**

```go
// Update GetPropertiesTemplate() in import_template.go
func GetPropertiesTemplate() ImportTemplate {
    return ImportTemplate{
        ID:          "properties",
        Name:        "Properties",
        Type:        "properties",
        Description: "Import properties with MAAGI-specific fields",
        Headers: []string{
            "property_code",
            "title",
            "description",
            "owner_email",
            "property_type",
            "listing_type",
            "status",
            "price",
            "currency",        // NEW: Always XOF
            "monthly_rent",
            "rent_period",
            "security_deposit",
            "street",
            "city",
            "region",
            "district",        // NEW: Senegalese districts
            "postal_code",
            "country",
            "area",
            "area_unit",
            "bedrooms",
            "bathrooms",
            "floors",
            "year_built",
            "condition",
            "furnished",
            "parking_spaces",
            "commission_type",
            "commission_rate",
            "commission_amount",
        },
        SampleData: [][]string{
            {
                "TST01-DKR01-X",
                "Villa Almadies",
                "Luxueuse villa avec vue mer",
                "amadou.diop@example.com",
                "house",
                "for_rent",
                "available",
                "0",
                "XOF",
                "500000",
                "monthly",
                "1000000",
                "Route de la Corniche Ouest",
                "Dakar",
                "Dakar",
                "Almadies",
                "12000",
                "Senegal",
                "250",
                "sqm",
                "4",
                "3",
                "2",
                "2020",
                "excellent",
                "true",
                "2",
                "percentage",
                "10",
                "",
            },
        },
    }
}
```

**2. Add Bulk Export Endpoint:**

```go
// POST /api/v1/properties/export
func (h *PropertyHandler) BulkExport(c *gin.Context) {
    // Get property IDs or filters
    // Generate CSV
    // Return file download
}
```

**3. Add Bulk Update Endpoint:**

```go
// POST /api/v1/properties/bulk-update
func (h *PropertyHandler) BulkUpdate(c *gin.Context) {
    type BulkUpdateRequest struct {
        PropertyIDs []string               `json:"property_ids"`
        Updates     map[string]interface{} `json:"updates"`
    }

    // Validate tenant access
    // Update properties in transaction
    // Return updated count
}
```

### Success Metrics

**Import Performance:**
- Import success rate > 95%
- Validation speed < 2 seconds for 1000 records
- Import speed > 50 records/second
- File upload success rate > 99%

**User Adoption:**
- 40% of agencies use bulk import within first month
- Average import size: 100-500 records
- Repeat import usage > 30%

**Error Handling:**
- Clear validation messages for 100% of errors
- Error resolution rate > 90% after first feedback
- Support tickets related to import < 5%

### Future Enhancements

1. **Excel Support**: Add .xlsx file support (currently CSV only)
2. **Scheduled Imports**: Recurring imports from FTP/SFTP
3. **Import Templates**: Save and reuse column mappings
4. **Duplicate Detection**: Intelligent handling of duplicate properties
5. **Incremental Updates**: Update only changed records
6. **Field Transformations**: Custom data transformations (e.g., currency conversion)
7. **Import from External APIs**: Direct integration with property listing sites
8. **Bulk Image Upload**: Import property images in batch via ZIP file

## Data Model Enhancements

### Property Model Expansion

```typescript
interface Property {
  // Existing fields
  id: string
  code: string // e.g., "FP5YU-CELY9-N"
  title: string
  description: string
  type: PropertyType
  status: PropertyStatus
  price: number
  currency: string

  // NEW fields needed
  listingType: 'for_rent' | 'for_sale' | 'both'

  // Owner relationship
  ownerId: string
  ownerName: string // Denormalized for display
  ownershipStartDate: string

  // Location details
  address: {
    street: string
    city: string
    region: string
    district: string
    postalCode?: string
    country: string
    coordinates?: {
      latitude: number
      longitude: number
    }
  }

  // Specifications
  specifications: {
    area: number // Square meters
    areaUnit: 'sqm' | 'sqft'
    bedrooms?: number
    bathrooms?: number
    floors?: number
    yearBuilt?: number
    condition: 'excellent' | 'good' | 'fair' | 'needs_repair'
    furnished: boolean
    parkingSpaces?: number
  }

  // Features
  features: {
    security: string[]
    amenities: string[]
    utilities: string[]
    appliances: string[]
  }

  // Financial details
  financials: {
    // For rental
    monthlyRent?: number
    securityDeposit?: number
    rentPeriod?: 'monthly' | 'quarterly' | 'yearly'

    // Commission
    commissionType: 'percentage' | 'fixed'
    commissionRate?: number // Percentage
    commissionAmount?: number // Fixed amount

    // Costs
    maintenanceCostYTD: number
    propertyTaxes: number
    insurance: number
  }

  // Occupancy
  occupancy: {
    currentTenantId?: string
    currentTenantName?: string
    leaseStartDate?: string
    leaseEndDate?: string
    leaseStatus?: 'active' | 'expiring_soon' | 'expired'
    lastOccupiedDate?: string
    vacancyReason?: string
  }

  // Media
  images: PropertyImage[]
  primaryImageId: string
  virtualTourUrl?: string
  floorPlanUrl?: string

  // Documents
  documents: PropertyDocument[]

  // Metadata
  createdAt: string
  updatedAt: string
  createdBy: string
  lastModifiedBy: string
  version: number

  // Computed/Statistics (from API)
  stats?: {
    totalRentCollected: number
    occupancyRate: number
    averageMaintenanceCost: number
    lastInspectionDate: string
    maintenanceRequestsCount: number
  }
}

interface PropertyImage {
  id: string
  url: string
  thumbnail: string
  caption?: string
  order: number
  isPrimary: boolean
  uploadedAt: string
}

interface PropertyDocument {
  id: string
  name: string
  type: 'deed' | 'lease' | 'certificate' | 'tax' | 'insurance' | 'other'
  url: string
  uploadedAt: string
  uploadedBy: string
  size: number
}

type PropertyType =
  | 'house'
  | 'apartment'
  | 'office'
  | 'warehouse'
  | 'land'
  | 'retail'
  | 'commercial'
  | 'industrial'

type PropertyStatus =
  | 'available'
  | 'occupied'
  | 'under_maintenance'
  | 'reserved'
  | 'sold'
  | 'off_market'
```

## Implementation Roadmap

### Phase 1: Property List Enhancements (Week 1-2)
**Files to modify:**
- `/src/features/properties/views/PropertyListView.vue`
- Create `/src/features/properties/components/PropertyFilters.vue`
- Create `/src/features/properties/components/PropertyGrid.vue`
- Create `/src/features/properties/components/PropertyCard.vue`
- Enhance `/src/stores/property.ts`

**Tasks:**
1. ✅ Property list already exists - analyze current implementation
2. Build advanced filter panel component
3. Implement grid view mode
4. Add column customization
5. Implement bulk selection checkboxes
6. Add owner links in table
7. Improve search functionality
8. Add bulk operations toolbar (import, export, update, delete)

### Phase 2: Property Detail View (Week 3-4)
**Files to create:**
- `/src/features/properties/views/PropertyDetailView.vue`
- `/src/features/properties/components/PropertyDetailHeader.vue`
- `/src/features/properties/components/PropertyImageGallery.vue`
- `/src/features/properties/components/tabs/PropertyOverviewTab.vue`
- `/src/features/properties/components/tabs/PropertyFinancialsTab.vue`
- `/src/features/properties/components/tabs/PropertyOccupantsTab.vue`
- `/src/features/properties/components/tabs/PropertyMaintenanceTab.vue`
- `/src/features/properties/components/tabs/PropertyDocumentsTab.vue`

**Tasks:**
1. Create base detail view layout
2. Implement image gallery with lightbox
3. Build Overview tab
4. Build Financials tab with charts
5. Build Occupants tab
6. Build Maintenance tab
7. Build Documents tab with upload
8. Add edit/delete actions
9. Implement breadcrumb navigation

### Phase 3: Property Creation Enhancement (Week 5)
**Files to modify/create:**
- Enhance `/src/features/properties/views/PropertyCreateView.vue`
- Create `/src/features/properties/components/creation/PropertyCreationWizard.vue`
- Create `/src/features/properties/components/creation/PropertyBasicsForm.vue`
- Create `/src/features/properties/components/creation/OwnerAssignmentForm.vue`
- Create `/src/features/properties/components/creation/PropertyFinancialsForm.vue`
- Create `/src/features/properties/components/creation/PropertyFeaturesForm.vue`
- Create `/src/features/properties/components/creation/PropertyReviewForm.vue`

**Tasks:**
1. Implement multi-step wizard
2. Build property basics form
3. Build owner assignment with search
4. Add quick owner creation
5. Build financials form
6. Build features and upload form
7. Create review step
8. Handle dual entry paths
9. Add save as draft functionality

### Phase 4: Owner Integration (Week 6)
**Files to modify:**
- `/src/features/owners/views/OwnerDetailView.vue`
- Enhance owner properties tab
- Update owner list to show property count

**Tasks:**
1. Enhance owner properties tab UI
2. Add property statistics cards
3. Implement property filtering in tab
4. Add grid/list toggle
5. Create property metrics section
6. Update owner list view
7. Add cross-linking

### Phase 5: Bulk Operations Integration (Week 7-8)
**Files to modify/create:**
- Enhance `/src/components/import/FileUploader.vue`
- Enhance `/src/components/import/ValidationResults.vue`
- Enhance `/src/components/import/ImportProgress.vue`
- Create `/src/features/bulk-import/views/BulkImportView.vue`
- Create `/src/features/bulk-import/components/ImportWizard.vue`
- Create `/src/features/bulk-import/components/ImportResultsSummary.vue`
- Create `/src/features/bulk-import/views/ImportHistoryView.vue`
- Create `/src/services/export.service.ts`
- Update `/internal/modules/import/domain/import_template.go` (backend)

**Tasks:**
1. Update backend CSV templates to match MAAGI data model (XOF, Senegalese cities)
2. Enhance existing import components for better UX
3. Create import wizard with 6-step flow
4. Integrate import buttons into Property and Owner list views
5. Implement bulk export functionality (CSV download)
6. Implement bulk update (status, owner assignment)
7. Implement bulk delete with confirmation
8. Create dedicated bulk import page (`/agency/bulk-import`)
9. Create import history view with filtering
10. Add bulk operations to navigation menu
11. Add backend bulk export endpoint
12. Add backend bulk update endpoint
13. Test import/export with large datasets (1000+ records)

### Phase 6: Navigation & Polish (Week 9)
**Files to modify:**
- `/src/components/dashboard/AdaptiveNavigation.vue`
- `/src/router/index.ts`
- Various components for consistency

**Tasks:**
1. Update navigation structure
2. Add property submenu items
3. Add bulk operations menu entry
4. Implement breadcrumbs
5. Add loading states
6. Improve error handling
7. Add animations/transitions
8. Responsive design testing
9. Accessibility audit
10. Performance optimization

### Phase 7: Testing & Documentation (Week 10)
**Tasks:**
1. Unit tests for components
2. Integration tests for workflows
3. E2E tests for critical paths (including bulk import)
4. Bulk operations performance testing
5. User acceptance testing
6. Documentation updates
7. Training materials (include bulk import guide)
8. Migration guide
9. API documentation (include bulk endpoints)
10. Create video tutorial for bulk import feature

## API Requirements

### Existing Endpoints (Verify)
```
GET    /api/v1/properties              # List properties
GET    /api/v1/properties/:id          # Get property details
POST   /api/v1/properties              # Create property
PUT    /api/v1/properties/:id          # Update property
DELETE /api/v1/properties/:id          # Delete property
```

### New/Enhanced Endpoints Needed

**Property Detail & Management:**
```
GET    /api/v1/properties/:id/financials       # Get financial details
GET    /api/v1/properties/:id/occupants        # Get occupancy history
GET    /api/v1/properties/:id/maintenance      # Get maintenance records
GET    /api/v1/properties/:id/documents        # List documents
POST   /api/v1/properties/:id/documents        # Upload document
GET    /api/v1/properties/:id/statistics       # Get property stats

GET    /api/v1/owners/:id/properties           # Get owner's properties
POST   /api/v1/owners/:id/properties           # Create property for owner
```

**Bulk Operations Endpoints:**
```
# Bulk Import (✅ Already Implemented)
GET    /api/v1/import/templates                # Download CSV templates
POST   /api/v1/import/validate                 # Validate CSV before import
POST   /api/v1/import/execute                  # Execute import job
GET    /api/v1/import/:id/status               # Track import progress
GET    /api/v1/import/:id/report               # Get detailed error report
GET    /api/v1/import/jobs                     # List import history

# Bulk Export (NEW)
POST   /api/v1/properties/export               # Export properties to CSV
  Request: { property_ids: string[], filters: PropertyFilters }
  Response: CSV file download

POST   /api/v1/owners/export                   # Export owners to CSV
  Request: { owner_ids: string[], filters: OwnerFilters }
  Response: CSV file download

# Bulk Update (NEW)
POST   /api/v1/properties/bulk-update          # Bulk update properties
  Request: {
    property_ids: string[],
    updates: {
      status?: PropertyStatus,
      owner_id?: string,
      listing_type?: ListingType,
      commission_type?: CommissionType,
      commission_rate?: number
    }
  }
  Response: { updated_count: number, errors: Error[] }

# Bulk Delete (NEW)
POST   /api/v1/properties/bulk-delete          # Bulk delete properties
  Request: { property_ids: string[] }
  Response: { deleted_count: number, errors: Error[] }
```

## Benefits

### For Users
1. **Improved Workflow**: Seamless property management from any context
2. **Better Organization**: Clear separation between owners and properties
3. **Enhanced Discovery**: Powerful filtering and search capabilities
4. **Complete Information**: All property details in one comprehensive view
5. **Flexible Entry**: Multiple ways to accomplish the same task

### For Developers
1. **Clear Architecture**: Well-defined separation of concerns
2. **Reusable Components**: Modular design for maintainability
3. **Scalability**: Easy to add new features and property types
4. **Type Safety**: Strong TypeScript typing throughout
5. **Testability**: Component-based structure aids testing

### For Business
1. **Reduced Errors**: Guided workflows prevent data entry mistakes
2. **Time Savings**: Faster property management operations
3. **Better Insights**: Comprehensive statistics and metrics
4. **Professional Appearance**: Polished UI reflects well on platform
5. **User Satisfaction**: Intuitive interface increases adoption

## Success Metrics

### Phase 1 (List Enhancements)
- Filter usage rate > 60%
- Grid/list toggle adoption > 40%
- Search success rate > 80%
- Page load time < 2s

### Phase 2 (Detail View)
- Tab engagement rate (all tabs viewed) > 50%
- Time to find property information < 30s
- User satisfaction score > 4.2/5

### Phase 3 (Creation Flow)
- Property creation completion rate > 85%
- Average creation time < 5 minutes
- Owner assignment rate > 95%
- Draft save usage > 20%

### Phase 4 (Owner Integration)
- Cross-navigation click-through rate > 40%
- Owner→Property navigation > 30%
- Property→Owner navigation > 25%

### Overall
- User task completion rate > 90%
- System error rate < 2%
- Mobile responsiveness score > 90
- Accessibility score (WCAG 2.1 AA) = 100%

## Risk Mitigation

### Technical Risks
1. **Performance with Large Datasets**
   - Mitigation: Implement pagination, virtual scrolling, lazy loading

2. **Complex State Management**
   - Mitigation: Use Pinia stores, clear state boundaries

3. **Browser Compatibility**
   - Mitigation: Progressive enhancement, polyfills where needed

### UX Risks
1. **User Learning Curve**
   - Mitigation: In-app tutorials, tooltips, help documentation

2. **Feature Overwhelm**
   - Mitigation: Progressive disclosure, sensible defaults

3. **Mobile Experience**
   - Mitigation: Mobile-first design, responsive layouts

### Business Risks
1. **Development Timeline**
   - Mitigation: Phased rollout, MVP approach

2. **Resource Allocation**
   - Mitigation: Clear priorities, parallel work streams

3. **User Adoption**
   - Mitigation: Beta testing, user feedback loops

## Conclusion

This proposal establishes Properties as a true first-class entity alongside Owners, providing comprehensive management capabilities through enhanced views, flexible workflows, and strong integration. The phased implementation approach allows for iterative development while delivering value at each stage.

The existing property list foundation provides a solid starting point, requiring enhancement rather than complete rebuild. The proposed tabbed detail view, dual-creation-path workflow, and enhanced owner integration will significantly improve the user experience and operational efficiency.

## Next Steps

1. **Review and Approval**: Stakeholder review of this proposal
2. **Technical Planning**: Detailed technical specifications for Phase 1
3. **Design Mockups**: Create UI/UX designs for new components
4. **Sprint Planning**: Break down Phase 1 into 2-week sprints
5. **Development Kickoff**: Begin Phase 1 implementation

## Appendix

### A. Existing Property Types Reference
Based on screenshot:
- house
- office
- land
- warehouse
- retail
- apartment

### B. Currency Format
- FCFA (West African CFA franc)
- Format: "FCFA 12,000" or "FCFA 9,350,000,000"

### C. Property Code Format
- Pattern: `[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z]`
- Examples: "FP5YU-CELY9-N", "TST08-DEM08-X"

### D. Related Documentation
- Owner Module Documentation
- API Endpoint Specifications
- Database Schema
- UI Component Library
- Design System Guidelines
