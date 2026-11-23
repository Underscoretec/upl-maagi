# TenantOffboardingModal Component

A comprehensive Vue 3 modal component for graceful tenant deactivation workflow in the MAAGI real estate management system. This component implements a multi-step wizard for offboarding tenants with data retention, export capabilities, and safety confirmations.

## Location

```
/Users/seby/Projects/MAAGI/frontend/maagi-ui/src/features/tenants/components/TenantOffboardingModal.vue
```

## Features

### 🎯 Core Functionality

- **5-Step Wizard Workflow**: Guided process with clear progress indication
- **Pre-Offboarding Checklist**: Ensures all preparation tasks are completed
- **Deactivation Types**: Soft (reversible) vs Hard (permanent) deactivation options
- **Flexible Scheduling**: Immediate or scheduled offboarding with date/time picker
- **Grace Period Configuration**: 7, 30, 60, or 90-day data retention periods
- **User Notifications**: Optional email notifications with template preview
- **Data Export**: Comprehensive backup generation with format selection
- **Export Size Estimation**: Real-time calculation based on selected data
- **Strict Confirmation**: Tenant name matching and detailed reason requirements
- **Success State**: Clear next steps after successful initiation

### 🎨 UI/UX Features

- **Visual Step Progress**: Color-coded step indicators with completion status
- **Interactive Checklists**: Visual feedback for completed tasks
- **Warning Indicators**: Extra alerts for permanent actions
- **Responsive Design**: Mobile-friendly layout with Tailwind CSS
- **Smooth Transitions**: HeadlessUI transitions for polished experience
- **Loading States**: Processing indicators during async operations
- **Error Validation**: Real-time form validation with helpful error messages
- **Accessibility**: WCAG 2.1 AA compliant with proper ARIA labels

## Usage

### Basic Example

```vue
<template>
  <div>
    <button @click="openOffboardingModal">
      Offboard Tenant
    </button>

    <TenantOffboardingModal
      :is-open="isModalOpen"
      :tenant="selectedTenant"
      @close="handleClose"
      @confirm="handleOffboarding"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import TenantOffboardingModal from '@/features/tenants/components/TenantOffboardingModal.vue'

const isModalOpen = ref(false)
const selectedTenant = ref({
  id: 'tenant-123',
  name: 'Acme Real Estate',
  userCount: 45,
  propertyCount: 120
})

const openOffboardingModal = () => {
  isModalOpen.value = true
}

const handleClose = () => {
  isModalOpen.value = false
}

const handleOffboarding = (data: OffboardingData) => {
  console.log('Offboarding initiated:', data)

  // Process offboarding request
  // - Send to backend API
  // - Show success notification
  // - Update tenant list
  // - Navigate to operations center

  isModalOpen.value = false
}
</script>
```

### With Composable Integration

```vue
<script setup lang="ts">
import { ref } from 'vue'
import TenantOffboardingModal from '@/features/tenants/components/TenantOffboardingModal.vue'
import { useTenantOperationsService } from '@/features/tenants/composables/useTenantOperationsService'
import { useNotificationStore } from '@/stores/notification'

const operationsService = useTenantOperationsService()
const notifications = useNotificationStore()

const isModalOpen = ref(false)
const selectedTenant = ref(null)
const isProcessing = ref(false)

const handleOffboarding = async (data: OffboardingData) => {
  isProcessing.value = true

  try {
    const result = await operationsService.offboardTenant(data)

    notifications.success({
      title: 'Offboarding Initiated',
      message: `${data.tenantName} has been scheduled for ${data.deactivationType} deactivation.`
    })

    isModalOpen.value = false

    // Navigate to operations center to monitor progress
    router.push('/tenants/operations')

  } catch (error) {
    notifications.error({
      title: 'Offboarding Failed',
      message: error.message || 'Failed to initiate offboarding process.'
    })
  } finally {
    isProcessing.value = false
  }
}
</script>
```

## Props

### `isOpen`
- **Type**: `boolean`
- **Required**: Yes
- **Description**: Controls modal visibility
- **Example**: `:is-open="showModal"`

### `tenant`
- **Type**: `TenantOffboardingProps | null`
- **Required**: Yes
- **Description**: Tenant information for offboarding

**Interface:**
```typescript
interface TenantOffboardingProps {
  id: string              // Unique tenant identifier
  name: string            // Tenant organization name
  userCount: number       // Number of users (for export size calculation)
  propertyCount: number   // Number of properties (for export size calculation)
}
```

**Example:**
```typescript
const tenant = {
  id: 'tenant-abc-123',
  name: 'Downtown Properties LLC',
  userCount: 32,
  propertyCount: 85
}
```

## Events

### `close`
- **Payload**: None
- **Description**: Emitted when modal should be closed (via close button, cancel, or backdrop)
- **Example**: `@close="isModalOpen = false"`

### `confirm`
- **Payload**: `OffboardingData`
- **Description**: Emitted when offboarding is confirmed with all form data

**OffboardingData Interface:**
```typescript
interface OffboardingData {
  // Tenant Information
  tenantId: string
  tenantName: string

  // Step 1: Checklist
  checklistCompleted: boolean[]  // Array of 6 boolean values

  // Step 2: Deactivation Type
  deactivationType: 'soft' | 'hard' | null

  // Step 3: Scheduling
  scheduledDate: string          // 'immediate' or 'scheduled'
  scheduledDateTime: string      // ISO datetime string (if scheduled)
  gracePeriod: number            // 7 | 30 | 60 | 90
  notifyUsers: boolean

  // Step 4: Data Export
  dataExport: {
    enabled: boolean
    format: 'json' | 'csv' | 'pdf'
    includeUsers: boolean
    includeProperties: boolean
    includeFinancials: boolean
    includeDocuments: boolean
    includeAuditLogs: boolean
  }

  // Step 5: Confirmation
  confirmationText: string       // Must match tenant name
  reason: string                 // Minimum 20 characters
}
```

## Workflow Steps

### Step 1: Pre-Offboarding Checklist

Ensures all preparation tasks are completed before proceeding:

1. ✅ Notify all tenant users about deactivation
2. ✅ Export tenant data (automatic backup)
3. ✅ Archive active leases and contracts
4. ✅ Process final billing and payments
5. ✅ Disconnect third-party integrations
6. ✅ Review compliance requirements

**Validation**: All items must be checked to proceed.

### Step 2: Deactivation Type Selection

Choose between two deactivation modes:

**Soft Deactivation** (Recommended)
- Account suspended but data retained
- Users cannot log in
- Data accessible during grace period
- Can be reactivated
- Badge: Green "Recommended"
- Color: Orange theme

**Hard Deactivation** (Permanent)
- Account permanently deleted
- All data removed after grace period
- Cannot be undone
- Requires additional confirmation
- Badge: Red "Permanent"
- Color: Red theme
- Shows extra warning banner

**Validation**: One type must be selected to proceed.

### Step 3: Scheduling & Notifications

Configure when and how the offboarding occurs:

**Schedule Options:**
- **Immediate**: Begin offboarding process right away
- **Scheduled**: Choose specific date and time (minimum 1 hour in future)

**Grace Period:** (Data retention before permanent deletion)
- 7 days
- 30 days (Recommended)
- 60 days
- 90 days

**User Notifications:**
- Toggle: Enable/disable email notifications
- Email preview: Collapsible section showing notification template
- Subject and body preview with dynamic values

**Validation**: If scheduled, datetime must be provided.

### Step 4: Data Export

Configure comprehensive data backup:

**Auto-generate Export** (Toggle)
- Enabled by default
- Creates backup before offboarding

**Export Format:**
- JSON (Complete data structure)
- CSV (Spreadsheet-friendly)
- PDF Report (Human-readable)

**Data Inclusions:**
- ☑ User Data (accounts, profiles, permissions)
- ☑ Property Listings (properties, units, leases)
- ☑ Financial Records (payments, invoices, transactions)
- ☑ Documents and Files (uploads, contracts, attachments)
- ☐ Audit Logs (system activity, change history)

**Export Size Estimation:**
- Real-time calculation based on selections
- Shows estimated size (e.g., "~2.5 GB")
- Shows file count (e.g., "1247 files")
- 2-second calculation delay (simulated API call)

### Step 5: Final Confirmation

Review and confirm offboarding:

**Summary Panel:**
- Tenant Name
- Tenant ID
- Deactivation Type (badge with color)
- Scheduled Date
- Grace Period
- User Notification status
- Data Export configuration

**Confirmation Requirements:**
- Text input: Must type exact tenant name
- Textarea: Detailed reason (minimum 20 characters)
- Character counter for reason field

**Additional Warnings:**
- Hard deactivation shows red "Final Warning" banner
- Lists all data types that will be deleted
- Emphasizes irreversibility

**Success State:**
- Green checkmark icon
- Success message
- Next steps list:
  - Email notifications sent (if enabled)
  - Data export available for download (if enabled)
  - Grace period countdown
  - Link to Operations Center

## Validation Rules

### Step 1 (Checklist)
- All 6 checklist items must be checked
- Visual progress counter updates in real-time

### Step 2 (Deactivation Type)
- One type must be selected (soft or hard)
- Hard type triggers warning banner

### Step 3 (Scheduling)
- If scheduled: datetime must be at least 1 hour in future
- Grace period must be selected (default: 30 days)

### Step 4 (Data Export)
- No strict validation (all optional)
- Export size recalculates on any change

### Step 5 (Confirmation)
- Confirmation text must exactly match tenant name (case-sensitive)
- Reason must be at least 20 characters
- Both requirements must be met to enable submit button

## Styling & Theming

### Color Schemes

**Soft Deactivation** (Orange theme):
- Border: `border-orange-500`
- Background: `bg-orange-50`
- Button: `bg-orange-600 hover:bg-orange-700`
- Icon: `text-orange-600`

**Hard Deactivation** (Red theme):
- Border: `border-red-500`
- Background: `bg-red-50`
- Button: `bg-red-600 hover:bg-red-700`
- Icon: `text-red-600`

**Primary Actions** (Blue theme):
- Button: `bg-primary-600 hover:bg-primary-700`
- Focus ring: `focus:ring-primary-500`

### Step Indicators

**Completed Steps:**
- Background: `bg-primary-600`
- Text: `text-white`
- Icon: Checkmark

**Current Step:**
- Background: `bg-primary-100`
- Border: `border-2 border-primary-600`
- Text: `text-primary-600`

**Future Steps:**
- Background: `bg-gray-200`
- Text: `text-gray-500`

### Responsive Breakpoints

- Modal max-width: `max-w-4xl`
- Mobile-friendly padding and spacing
- Grid layouts adapt to screen size
- Touch-friendly button sizes on mobile

## Mock API Behavior

The component includes simulated API calls for demonstration:

### Data Export Size Calculation
- **Delay**: 2 seconds
- **Calculation**: Based on user/property counts and selected data types
- **Format**: Displays in MB or GB with file count

### Offboarding Submission
- **Delay**: 2 seconds
- **Success Rate**: 95%
- **Success**: Shows success state, emits confirm event after 2.5s
- **Failure**: Shows error alert (5% of time for demo)

## Accessibility (WCAG 2.1 AA)

### Keyboard Navigation
- Tab through all interactive elements
- Enter/Space to activate buttons and checkboxes
- Escape to close modal
- Arrow keys in date/time pickers

### Screen Readers
- Proper ARIA labels on all inputs
- Dialog role on modal
- Live regions for dynamic content
- Descriptive button text

### Visual Indicators
- Color is not the only indicator (icons + text)
- High contrast ratios (4.5:1 minimum)
- Focus states visible on all interactive elements
- Error messages associated with form fields

### Form Labels
- All inputs have associated labels
- Required fields marked with asterisk
- Helper text provides context
- Error messages are descriptive

## Testing

### Unit Tests

Location: `src/features/tenants/components/__tests__/TenantOffboardingModal.test.ts`

**Test Coverage:**
- Component rendering and visibility
- Step navigation (forward and backward)
- Checklist completion tracking
- Deactivation type selection
- Scheduling and notification configuration
- Data export configuration
- Form validation at each step
- Final confirmation requirements
- Success state display
- Event emission (close and confirm)
- Reactive data updates

**Run Tests:**
```bash
npm run test:unit TenantOffboardingModal.test.ts
```

### Demo Component

Location: `src/features/tenants/components/__tests__/TenantOffboardingModal.demo.vue`

**Features:**
- Live component demonstration
- Multiple tenant selection
- Result display
- Usage instructions
- Props and emits documentation

**Run Demo:**
```bash
# Add route to your dev environment
npm run dev
# Navigate to demo route
```

## Integration Examples

### With Operations Center

```vue
<template>
  <div class="operations-center">
    <TenantTable
      :tenants="tenants"
      @offboard="handleOffboardRequest"
    />

    <TenantOffboardingModal
      :is-open="showOffboardingModal"
      :tenant="selectedTenant"
      @close="showOffboardingModal = false"
      @confirm="processOffboarding"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import TenantOffboardingModal from './TenantOffboardingModal.vue'
import { useTenantOperationsService } from '../composables/useTenantOperationsService'

const operationsService = useTenantOperationsService()
const showOffboardingModal = ref(false)
const selectedTenant = ref(null)

const handleOffboardRequest = (tenant) => {
  selectedTenant.value = tenant
  showOffboardingModal.value = true
}

const processOffboarding = async (data) => {
  await operationsService.initiateOffboarding(data)
  showOffboardingModal.value = false
  // Refresh tenant list
}
</script>
```

### With Role-Based Access Control

```vue
<script setup lang="ts">
import { useRolePermissions } from '@/composables/useRolePermissions'

const { hasPermission } = useRolePermissions()

const canOffboardTenant = computed(() => {
  return hasPermission('tenants:delete') ||
         hasPermission('tenants:offboard')
})
</script>

<template>
  <PermissionGuard requires-permission="tenants:offboard">
    <button @click="openOffboardingModal">
      Offboard Tenant
    </button>

    <TenantOffboardingModal
      v-if="canOffboardTenant"
      :is-open="isModalOpen"
      :tenant="selectedTenant"
      @close="isModalOpen = false"
      @confirm="handleOffboarding"
    />
  </PermissionGuard>
</template>
```

## Best Practices

### 1. Always Validate Tenant Data

```typescript
const handleOffboarding = (data: OffboardingData) => {
  // Backend validation
  if (data.deactivationType === 'hard') {
    // Extra confirmation for permanent deletion
    if (!confirm('Are you absolutely sure?')) {
      return
    }
  }

  // Process offboarding
}
```

### 2. Handle Errors Gracefully

```typescript
const processOffboarding = async (data: OffboardingData) => {
  try {
    await api.offboardTenant(data)
  } catch (error) {
    if (error.code === 'ACTIVE_LEASES') {
      notifications.error('Cannot offboard: Active leases exist')
    } else if (error.code === 'PENDING_PAYMENTS') {
      notifications.error('Cannot offboard: Pending payments')
    } else {
      notifications.error('Offboarding failed: ' + error.message)
    }
  }
}
```

### 3. Provide User Feedback

```typescript
const handleOffboarding = async (data: OffboardingData) => {
  const loading = notifications.loading('Initiating offboarding...')

  try {
    const result = await operationsService.offboardTenant(data)

    loading.dismiss()
    notifications.success({
      title: 'Offboarding Initiated',
      message: `${data.tenantName} will be ${data.deactivationType === 'soft' ? 'suspended' : 'deleted'} ${data.scheduledDate === 'immediate' ? 'immediately' : 'on ' + data.scheduledDateTime}`,
      duration: 5000
    })

    // Navigate or refresh
  } catch (error) {
    loading.dismiss()
    notifications.error({
      title: 'Offboarding Failed',
      message: error.message
    })
  }
}
```

### 4. Track Offboarding Operations

```typescript
const processOffboarding = async (data: OffboardingData) => {
  const operationId = await operationsService.initiateOffboarding(data)

  // Store operation for monitoring
  offboardingOperations.value.push({
    id: operationId,
    tenantId: data.tenantId,
    tenantName: data.tenantName,
    type: data.deactivationType,
    scheduledDate: data.scheduledDate,
    status: 'pending'
  })

  // Navigate to operations monitoring
  router.push(`/tenants/operations/${operationId}`)
}
```

## Troubleshooting

### Modal Not Appearing
- Check `isOpen` prop is set to `true`
- Verify z-index is not conflicting (component uses `z-50`)
- Ensure HeadlessUI is properly installed

### Step Navigation Issues
- Verify validation logic in `canProceed` computed property
- Check console for validation errors
- Ensure all required fields are filled

### Form Validation Not Working
- Check computed properties: `confirmationTextError`, `reasonError`
- Verify tenant name matching is case-sensitive
- Ensure reason field has minimum 20 characters

### Export Size Calculation Stuck
- Check browser console for errors
- Verify tenant prop has `userCount` and `propertyCount`
- Wait for 2-second calculation delay

## Future Enhancements

Potential improvements for future versions:

1. **Multi-language Support**: i18n integration for all text content
2. **Custom Checklist Items**: Allow adding tenant-specific checklist items
3. **Batch Offboarding**: Support multiple tenant offboarding
4. **Offboarding Templates**: Predefined configurations for common scenarios
5. **Audit Trail**: Display offboarding history for tenant
6. **Data Preview**: Show sample data before export
7. **Progress Tracking**: Real-time progress bar during data export
8. **Email Customization**: Edit notification email templates
9. **Rollback Support**: Ability to cancel scheduled offboarding
10. **Compliance Reports**: Generate compliance documentation

## Related Components

- `TenantLifecycleModal.vue` - General tenant lifecycle operations
- `BulkOperationsModal.vue` - Bulk tenant operations
- `TenantHealthDashboard.vue` - Tenant health monitoring
- `TenantOperationsCenterView.vue` - Operations monitoring dashboard

## Support

For questions or issues related to this component:

1. Check this documentation
2. Review test cases for usage examples
3. See demo component for live examples
4. Consult MAAGI frontend architecture documentation

## License

Part of the MAAGI Real Estate Management System.
Copyright © 2025 MAAGI. All rights reserved.
