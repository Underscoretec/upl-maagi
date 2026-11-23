# Property Code UI Integration Proposal

## Executive Summary
This proposal outlines the integration of the new property code system (format: `ABC12-XY345-K`) into the MAAGI UI, providing users with a quick, memorable way to identify and share properties.

## Current State Analysis

### Existing UI Components
- **PropertyCard.vue**: Displays property summary in card format
- **PropertyList.vue**: Table and grid views for property listings  
- **PropertyDetailView.vue**: Full property information page
- **Property Type**: Currently missing `propertyCode` field

## Proposed UI Changes

### 1. Data Model Updates

#### Update Property Interface
```typescript
// src/types/property.ts
export interface Property {
  id: string
  propertyCode?: string        // New field
  propertyCodeVersion?: number // New field (1 or 2)
  title: string
  // ... existing fields
}
```

### 2. Property Code Display Locations

#### A. Property Card Component
**Location**: Top-right corner badge or beneath the title
**Visual Design**:
```vue
<!-- PropertyCard.vue -->
<template>
  <div class="card">
    <!-- Image section -->
    <div class="relative h-48">
      <!-- Existing image content -->
      
      <!-- Property Code Badge (Option 1: Overlay) -->
      <div class="absolute top-3 right-3 bg-white/90 backdrop-blur-sm rounded-lg px-3 py-1.5 shadow-md">
        <div class="flex items-center space-x-2">
          <HashtagIcon class="h-4 w-4 text-gray-500" />
          <span class="text-sm font-mono font-semibold text-gray-900">
            {{ property.propertyCode }}
          </span>
        </div>
      </div>
    </div>
    
    <!-- Content section -->
    <div class="p-4">
      <!-- Option 2: Under title -->
      <div class="flex items-start justify-between mb-2">
        <div>
          <h3 class="text-lg font-semibold">{{ property.title }}</h3>
          <div class="flex items-center mt-1 text-sm text-gray-600">
            <IdentificationIcon class="h-4 w-4 mr-1" />
            <span class="font-mono">{{ property.propertyCode }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
```

#### B. Property List Table View
**Location**: New column after title or as subtitle
```vue
<!-- PropertyList.vue table header -->
<th class="table-header">
  {{ $t('property.list.code') }}
</th>

<!-- Table row -->
<td class="table-cell">
  <div class="flex items-center space-x-2">
    <span class="font-mono text-sm bg-gray-100 px-2 py-1 rounded">
      {{ property.propertyCode }}
    </span>
    <button 
      @click="copyCode(property.propertyCode)"
      class="text-gray-400 hover:text-gray-600"
      :title="$t('common.copyToClipboard')"
    >
      <ClipboardDocumentIcon class="h-4 w-4" />
    </button>
  </div>
</td>
```

#### C. Property Detail View
**Location**: Prominent display in header section
```vue
<!-- PropertyDetailView.vue -->
<div class="flex items-start justify-between">
  <div>
    <!-- Title and Status -->
    <div class="flex items-center space-x-4">
      <h1 class="text-3xl font-bold">{{ property.title }}</h1>
      <PropertyStatusBadge :status="property.status" />
    </div>
    
    <!-- Property Code Display -->
    <div class="mt-3 flex items-center space-x-4">
      <div class="inline-flex items-center bg-primary-50 text-primary-700 px-4 py-2 rounded-lg">
        <HashtagIcon class="h-5 w-5 mr-2" />
        <span class="font-mono font-semibold text-lg">
          {{ property.propertyCode }}
        </span>
        <button
          @click="copyPropertyCode"
          class="ml-3 text-primary-600 hover:text-primary-800"
        >
          <ClipboardDocumentIcon class="h-5 w-5" />
        </button>
      </div>
      
      <!-- QR Code Button -->
      <button
        @click="showQRCode = true"
        class="btn-outline"
      >
        <QrCodeIcon class="h-5 w-5 mr-2" />
        {{ $t('property.showQR') }}
      </button>
    </div>
  </div>
</div>
```

### 3. New Component: PropertyCodeDisplay

Create a reusable component for consistent property code display:

```vue
<!-- components/PropertyCodeDisplay.vue -->
<template>
  <div 
    :class="[
      'inline-flex items-center',
      sizeClasses[size],
      variant === 'filled' ? 'bg-primary-50 text-primary-700' : 'text-gray-700',
      customClass
    ]"
  >
    <component 
      :is="icon" 
      v-if="showIcon"
      :class="iconClasses[size]"
    />
    
    <span :class="['font-mono', fontSizeClasses[size]]">
      {{ formattedCode }}
    </span>
    
    <button
      v-if="showCopy"
      @click="handleCopy"
      :class="['ml-2', buttonClasses[size]]"
      :title="$t('common.copyToClipboard')"
    >
      <ClipboardDocumentIcon v-if="!copied" :class="iconClasses[size]" />
      <ClipboardDocumentCheckIcon v-else :class="[iconClasses[size], 'text-green-600']" />
    </button>
    
    <button
      v-if="showQR"
      @click="$emit('show-qr')"
      :class="['ml-2', buttonClasses[size]]"
      :title="$t('property.showQR')"
    >
      <QrCodeIcon :class="iconClasses[size]" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { 
  HashtagIcon, 
  IdentificationIcon,
  ClipboardDocumentIcon,
  ClipboardDocumentCheckIcon,
  QrCodeIcon
} from '@heroicons/vue/24/outline'

interface Props {
  code: string
  size?: 'xs' | 'sm' | 'md' | 'lg'
  variant?: 'filled' | 'plain'
  icon?: 'hashtag' | 'identification' | 'none'
  showIcon?: boolean
  showCopy?: boolean
  showQR?: boolean
  customClass?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  variant: 'plain',
  icon: 'hashtag',
  showIcon: true,
  showCopy: true,
  showQR: false
})

const emit = defineEmits(['copied', 'show-qr'])

const copied = ref(false)

const formattedCode = computed(() => {
  // Ensure proper formatting
  return props.code?.toUpperCase() || ''
})

const icon = computed(() => {
  switch(props.icon) {
    case 'hashtag': return HashtagIcon
    case 'identification': return IdentificationIcon
    default: return null
  }
})

// Size-based styling
const sizeClasses = {
  xs: 'px-2 py-0.5 rounded text-xs',
  sm: 'px-2.5 py-1 rounded-md text-sm',
  md: 'px-3 py-1.5 rounded-lg text-base',
  lg: 'px-4 py-2 rounded-lg text-lg'
}

const iconClasses = {
  xs: 'h-3 w-3 mr-1',
  sm: 'h-4 w-4 mr-1.5',
  md: 'h-5 w-5 mr-2',
  lg: 'h-6 w-6 mr-2'
}

const fontSizeClasses = {
  xs: 'text-xs',
  sm: 'text-sm',
  md: 'text-base',
  lg: 'text-lg'
}

const buttonClasses = {
  xs: 'p-0.5',
  sm: 'p-1',
  md: 'p-1',
  lg: 'p-1.5'
}

async function handleCopy() {
  try {
    await navigator.clipboard.writeText(props.code)
    copied.value = true
    emit('copied', props.code)
    
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch (error) {
    console.error('Failed to copy:', error)
  }
}
</script>
```

### 4. Property Code Features

#### A. Quick Search by Code
Add property code search to the main search bar:
```vue
<!-- PropertyList.vue search enhancement -->
<input
  v-model="searchQuery"
  type="text"
  :placeholder="$t('property.list.searchPlaceholder')"
  @input="handleSearch"
/>

<script>
function handleSearch() {
  // Detect if input matches property code pattern
  const codePattern = /^[A-Z0-9]{3,5}(-[A-Z0-9]{4,5})?(-[A-Z0-9])?$/i
  
  if (codePattern.test(searchQuery.value)) {
    // Trigger property code search
    searchByCode(searchQuery.value)
  } else {
    // Regular search
    searchProperties(searchQuery.value)
  }
}
</script>
```

#### B. QR Code Modal
```vue
<!-- components/PropertyQRModal.vue -->
<template>
  <BaseModal v-model:visible="visible" :title="$t('property.qrCode')">
    <div class="text-center p-6">
      <div class="bg-white p-4 rounded-lg inline-block">
        <canvas ref="qrCanvas"></canvas>
      </div>
      
      <div class="mt-4">
        <p class="text-sm text-gray-600 mb-2">
          {{ $t('property.scanToView') }}
        </p>
        <div class="font-mono text-lg font-semibold">
          {{ propertyCode }}
        </div>
      </div>
      
      <div class="mt-6 flex justify-center space-x-3">
        <button @click="downloadQR" class="btn-primary">
          <ArrowDownTrayIcon class="h-5 w-5 mr-2" />
          {{ $t('common.download') }}
        </button>
        <button @click="printQR" class="btn-outline">
          <PrinterIcon class="h-5 w-5 mr-2" />
          {{ $t('common.print') }}
        </button>
      </div>
    </div>
  </BaseModal>
</template>
```

#### C. Property Code Validation Visual Feedback
```vue
<!-- For input fields accepting property codes -->
<div class="relative">
  <input
    v-model="propertyCode"
    @input="validateCode"
    :class="[
      'input',
      codeValidation.isValid === true && 'border-green-500',
      codeValidation.isValid === false && 'border-red-500'
    ]"
    placeholder="ABC12-XY345-K"
  />
  
  <div v-if="codeValidation.isValid !== null" class="absolute inset-y-0 right-0 pr-3 flex items-center">
    <CheckCircleIcon v-if="codeValidation.isValid" class="h-5 w-5 text-green-500" />
    <XCircleIcon v-else class="h-5 w-5 text-red-500" />
  </div>
</div>

<p v-if="codeValidation.message" :class="[
  'mt-1 text-sm',
  codeValidation.isValid ? 'text-green-600' : 'text-red-600'
]">
  {{ codeValidation.message }}
</p>
```

### 5. Localization Updates

```typescript
// src/locales/en.json
{
  "property": {
    "code": "Property Code",
    "propertyCode": "Property Code",
    "enterCode": "Enter property code",
    "invalidCode": "Invalid property code format",
    "validCode": "Valid property code",
    "codeFormat": "Format: ABC12-XY345-K",
    "scanToView": "Scan to view property details",
    "showQR": "Show QR Code",
    "copyCode": "Copy code",
    "codeCopied": "Property code copied!",
    "searchByCode": "Search by property code or title...",
    "list": {
      "code": "Code",
      "searchPlaceholder": "Search by title, location, or property code..."
    }
  }
}
```

### 6. API Integration

```typescript
// src/services/propertyApi.ts
export const propertyApi = {
  // Existing methods...
  
  async findByCode(code: string): Promise<Property> {
    const response = await api.get(`/properties/codes/${code}`)
    return response.data.property
  },
  
  async validateCode(code: string): Promise<PropertyCodeValidation> {
    const response = await api.post('/properties/codes/validate', { code })
    return response.data
  }
}
```

### 7. Store Updates

```typescript
// src/stores/property.ts
export const usePropertyStore = defineStore('property', {
  state: () => ({
    // ... existing state
  }),
  
  actions: {
    async findPropertyByCode(code: string) {
      this.isLoading = true
      try {
        const property = await propertyApi.findByCode(code)
        return property
      } catch (error) {
        this.error = 'Property not found with code: ' + code
        throw error
      } finally {
        this.isLoading = false
      }
    },
    
    async validatePropertyCode(code: string) {
      try {
        return await propertyApi.validateCode(code)
      } catch (error) {
        console.error('Code validation failed:', error)
        return { isValid: false, message: 'Validation error' }
      }
    }
  }
})
```

## Implementation Priorities

### Phase 1 - Core Display (Week 1)
1. Update Property type interface
2. Add PropertyCodeDisplay component
3. Integrate into PropertyCard, PropertyList, and PropertyDetailView
4. Add copy-to-clipboard functionality

### Phase 2 - Search & Navigation (Week 2)
1. Implement property code search
2. Add code validation feedback
3. Create quick lookup feature
4. Add to property filters

### Phase 3 - Enhanced Features (Week 3)
1. QR code generation and display
2. Property code sharing functionality
3. Bulk property code operations
4. Analytics and tracking

## Design Guidelines

### Visual Hierarchy
- **Primary Display**: Use monospace font for better readability
- **Color Coding**: 
  - Valid codes: Primary/blue colors
  - Invalid codes: Red/error colors
  - Neutral display: Gray tones

### Accessibility
- Ensure proper ARIA labels for screen readers
- Provide keyboard shortcuts for copy action
- Include tooltips for all interactive elements
- Support high contrast mode

### Responsive Design
- Mobile: Simplified display, tap-to-copy
- Tablet: Full code with actions
- Desktop: All features including QR codes

## Testing Requirements

### Unit Tests
```typescript
// PropertyCodeDisplay.spec.ts
describe('PropertyCodeDisplay', () => {
  it('displays property code correctly')
  it('handles copy to clipboard')
  it('shows correct validation state')
  it('emits proper events')
})
```

### E2E Tests
```typescript
// property-code-search.spec.ts
test('search by property code', async ({ page }) => {
  await page.fill('[data-testid="search-input"]', 'ABC12-XY345-K')
  await page.keyboard.press('Enter')
  await expect(page.locator('[data-testid="property-detail"]')).toBeVisible()
})
```

## Success Metrics
1. **Adoption Rate**: % of users utilizing property codes
2. **Search Efficiency**: Reduction in time to find properties
3. **Sharing Frequency**: Number of times codes are copied/shared
4. **Error Rate**: Failed code lookups vs successful ones

## Conclusion
This implementation will provide users with a powerful, memorable way to identify and share properties, improving overall user experience and operational efficiency.