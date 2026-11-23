# Agency Configuration Portal - Implementation Guide

**Related**: [Main Proposal](./agency-configuration-portal-proposal.md)

## Quick Start

This guide provides step-by-step instructions for implementing the agency configuration portal based on the selected alternative.

---

## Pre-Implementation Checklist

### 1. Backend Prerequisites

- [ ] Review and approve API endpoints for:
  - Team invitation management
  - Custom role creation and permission management
  - Notification configuration and scheduling
  - Document template management
  - Payment gateway configuration
  - Agency settings (branding, regional)

- [ ] Database schema updates:
  - Team invitation tables
  - Custom roles and permissions tables
  - Notification schedules and templates tables
  - Document templates tables
  - Payment gateway configuration tables
  - Agency settings tables

- [ ] Third-party integrations ready:
  - WhatsApp Business API (Twilio credentials)
  - SMS provider setup
  - Payment gateways (Stripe, Orange Money, Wave, MTN)
  - Email service configuration

### 2. Frontend Prerequisites

- [ ] Review existing components that can be reused
- [ ] Verify Pinia store structure for configuration state
- [ ] Confirm i18n translation keys structure
- [ ] Set up TypeScript interfaces for all configuration types
- [ ] Review routing strategy for configuration sections

### 3. Design System Alignment

- [ ] Confirm Tailwind configuration supports needed utilities
- [ ] Verify Heroicons library has required icons
- [ ] Review color palette against mockups
- [ ] Confirm responsive breakpoints
- [ ] Validate form component library

---

## Alternative 1: Unified Settings Hub

### File Structure

```
frontend/maagi-ui/src/
├── features/
│   └── settings/
│       ├── views/
│       │   └── SettingsView.vue (EXTEND EXISTING)
│       ├── components/
│       │   ├── team/
│       │   │   ├── TeamInvitationForm.vue (NEW)
│       │   │   ├── InvitationList.vue (ALREADY EXISTS - ENHANCE)
│       │   │   └── BulkInvitationUpload.vue (NEW)
│       │   ├── roles/
│       │   │   ├── PermissionBuilder.vue (NEW)
│       │   │   ├── PermissionMatrix.vue (ALREADY EXISTS - ENHANCE)
│       │   │   └── RoleCreationForm.vue (NEW)
│       │   ├── notifications/
│       │   │   ├── NotificationScheduleBuilder.vue (NEW)
│       │   │   ├── ChannelConfiguration.vue (NEW)
│       │   │   ├── WhatsAppSetup.vue (NEW)
│       │   │   └── TemplateEditor.vue (NEW)
│       │   ├── documents/
│       │   │   ├── TemplateLibrary.vue (NEW)
│       │   │   ├── TemplateEditor.vue (NEW)
│       │   │   └── TemplatePreview.vue (NEW)
│       │   ├── payments/
│       │   │   ├── PaymentGatewayConfig.vue (NEW)
│       │   │   ├── StripeSetup.vue (NEW)
│       │   │   ├── MobileMoneySetup.vue (NEW)
│       │   │   └── BankTransferSetup.vue (NEW)
│       │   └── general/
│       │       ├── AgencyInformation.vue (NEW)
│       │       ├── BrandingSettings.vue (NEW)
│       │       └── RegionalSettings.vue (NEW)
│       └── composables/
│           ├── useTeamManagement.ts (NEW)
│           ├── useRolePermissions.ts (ALREADY EXISTS - ENHANCE)
│           ├── useNotificationConfig.ts (NEW)
│           ├── useDocumentTemplates.ts (NEW)
│           ├── usePaymentConfig.ts (NEW)
│           └── useAgencySettings.ts (NEW)
├── services/
│   ├── teamInvitation.service.ts (ALREADY EXISTS - ENHANCE)
│   ├── roleService.ts (ALREADY EXISTS - ENHANCE)
│   ├── notificationConfig.service.ts (NEW)
│   ├── documentTemplate.service.ts (NEW)
│   ├── paymentConfig.service.ts (NEW)
│   └── agencySettings.service.ts (NEW)
└── stores/
    ├── teamManagement.ts (NEW)
    ├── roleManagement.ts (NEW)
    ├── notificationConfig.ts (NEW)
    ├── documentTemplates.ts (NEW)
    ├── paymentConfig.ts (NEW)
    └── agencySettings.ts (NEW)
```

### Implementation Steps

#### Step 1: Extend SettingsView.vue (Week 1)

```typescript
// Add new settings groups to existing SettingsView.vue
const settingsGroups = ref<SettingsGroup[]>([
  // ... existing groups (profile, notifications, security, privacy)

  // NEW GROUPS
  {
    id: 'agency-info',
    name: 'Agency Information',
    icon: 'building',
    adminOnly: true
  },
  {
    id: 'team',
    name: 'Team Management',
    icon: 'user',
    adminOnly: true
  },
  {
    id: 'roles',
    name: 'Roles & Permissions',
    icon: 'shield',
    adminOnly: true
  },
  {
    id: 'notification-config',
    name: 'Notification Configuration',
    icon: 'bell',
    adminOnly: true
  },
  {
    id: 'documents',
    name: 'Document Templates',
    icon: 'document',
    adminOnly: true
  },
  {
    id: 'payments',
    name: 'Payment Configuration',
    icon: 'credit-card',
    adminOnly: true
  },
  {
    id: 'regional',
    name: 'Regional Settings',
    icon: 'globe',
    adminOnly: true
  }
])
```

#### Step 2: Create Services (Week 1-2)

```typescript
// services/notificationConfig.service.ts
import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type {
  NotificationSchedule,
  ChannelConfig,
  MessageTemplate
} from '@/types/notificationConfig'

class NotificationConfigService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient()
  }

  async getSchedules(): Promise<NotificationSchedule[]> {
    const response = await this.client.get('/notification-config/schedules')
    return handleApiResponse(response)
  }

  async createSchedule(data: CreateScheduleData): Promise<NotificationSchedule> {
    const response = await this.client.post('/notification-config/schedules', data)
    return handleApiResponse(response)
  }

  async updateSchedule(id: string, data: UpdateScheduleData): Promise<NotificationSchedule> {
    const response = await this.client.put(`/notification-config/schedules/${id}`, data)
    return handleApiResponse(response)
  }

  async configureChannel(channel: string, config: ChannelConfig): Promise<void> {
    const response = await this.client.post(`/notification-config/channels/${channel}`, config)
    return handleApiResponse(response)
  }

  async testChannel(channel: string): Promise<{ success: boolean; message: string }> {
    const response = await this.client.post(`/notification-config/channels/${channel}/test`)
    return handleApiResponse(response)
  }
}

export const notificationConfigService = new NotificationConfigService()
```

#### Step 3: Create Pinia Stores (Week 2)

```typescript
// stores/notificationConfig.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { notificationConfigService } from '@/services/notificationConfig.service'
import type { NotificationSchedule, ChannelConfig } from '@/types/notificationConfig'

export const useNotificationConfigStore = defineStore('notificationConfig', () => {
  // State
  const schedules = ref<NotificationSchedule[]>([])
  const channels = ref<Record<string, ChannelConfig>>({})
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Getters
  const activeSchedules = computed(() =>
    schedules.value.filter(s => s.isActive)
  )

  const configuredChannels = computed(() =>
    Object.entries(channels.value)
      .filter(([, config]) => config.isConfigured)
      .map(([channel]) => channel)
  )

  // Actions
  async function fetchSchedules() {
    loading.value = true
    error.value = null
    try {
      schedules.value = await notificationConfigService.getSchedules()
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load schedules'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function createSchedule(data: CreateScheduleData) {
    loading.value = true
    error.value = null
    try {
      const newSchedule = await notificationConfigService.createSchedule(data)
      schedules.value.push(newSchedule)
      return newSchedule
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to create schedule'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function configureChannel(channel: string, config: ChannelConfig) {
    loading.value = true
    error.value = null
    try {
      await notificationConfigService.configureChannel(channel, config)
      channels.value[channel] = config
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to configure channel'
      throw err
    } finally {
      loading.value = false
    }
  }

  return {
    // State
    schedules,
    channels,
    loading,
    error,

    // Getters
    activeSchedules,
    configuredChannels,

    // Actions
    fetchSchedules,
    createSchedule,
    configureChannel
  }
})
```

#### Step 4: Create Composables (Week 2-3)

```typescript
// composables/useNotificationConfig.ts
import { ref, computed } from 'vue'
import { useNotificationConfigStore } from '@/stores/notificationConfig'

export function useNotificationConfig() {
  const store = useNotificationConfigStore()
  const saving = ref(false)
  const testing = ref(false)

  const isChannelConfigured = (channel: string) => {
    return store.configuredChannels.includes(channel)
  }

  const getChannelStatus = (channel: string): 'active' | 'testing' | 'not-configured' => {
    const config = store.channels[channel]
    if (!config) return 'not-configured'
    if (config.isActive) return 'active'
    if (config.isTestMode) return 'testing'
    return 'not-configured'
  }

  const saveChannelConfig = async (channel: string, config: ChannelConfig) => {
    saving.value = true
    try {
      await store.configureChannel(channel, config)
      return true
    } catch (error) {
      console.error('Failed to save channel config:', error)
      return false
    } finally {
      saving.value = false
    }
  }

  const testChannelConnection = async (channel: string) => {
    testing.value = true
    try {
      const result = await notificationConfigService.testChannel(channel)
      return result.success
    } catch (error) {
      console.error('Failed to test channel:', error)
      return false
    } finally {
      testing.value = false
    }
  }

  return {
    // State
    schedules: computed(() => store.schedules),
    channels: computed(() => store.channels),
    loading: computed(() => store.loading),
    error: computed(() => store.error),
    saving,
    testing,

    // Getters
    activeSchedules: computed(() => store.activeSchedules),
    configuredChannels: computed(() => store.configuredChannels),

    // Methods
    fetchSchedules: store.fetchSchedules,
    createSchedule: store.createSchedule,
    isChannelConfigured,
    getChannelStatus,
    saveChannelConfig,
    testChannelConnection
  }
}
```

#### Step 5: Build Components (Week 3-6)

Start with highest priority components:

1. **Week 3**: Team invitation components
2. **Week 4**: Custom role & permission builder
3. **Week 5**: Notification configuration
4. **Week 6**: Payment gateway setup

---

## Alternative 2: Modular Configuration Dashboard

### Implementation Steps

#### Step 1: Create Dashboard Layout (Week 1)

```typescript
// features/configuration/views/ConfigurationDashboard.vue
<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">Agency Configuration</h1>
      <p class="mt-1 text-sm text-gray-500">
        Manage your agency settings and preferences
      </p>
    </div>

    <!-- Quick Overview Stats -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <StatCard
        title="Team"
        :value="teamStats.totalMembers"
        subtitle="members"
        icon="users"
        :status="teamStats.pendingInvitations > 0 ? 'warning' : 'success'"
      />
      <StatCard
        title="Active Schedules"
        :value="notificationStats.activeSchedules"
        subtitle="schedules"
        icon="bell"
        status="success"
      />
      <StatCard
        title="Templates"
        :value="templateStats.customTemplates"
        subtitle="custom"
        icon="document"
        status="success"
      />
      <StatCard
        title="Payments"
        :value="paymentStats.enabledGateways"
        subtitle="enabled"
        icon="credit-card"
        :status="paymentStats.enabledGateways > 0 ? 'success' : 'warning'"
      />
    </div>

    <!-- Configuration Modules -->
    <div class="space-y-8">
      <!-- Core Settings -->
      <ConfigurationSection title="Core Settings">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <ModuleCard
            icon="building"
            title="Agency Information"
            :status="moduleStatus.agencyInfo"
            description="MAAGI Demo Company"
            secondaryText="Last updated: Today"
            @view="navigateTo('agency-info')"
          />
          <ModuleCard
            icon="users"
            title="Team Management"
            :status="moduleStatus.team"
            :description="`${teamStats.totalMembers} Active Members`"
            :secondaryText="`${teamStats.pendingInvitations} Pending Invitations`"
            primaryAction="Invite Members"
            @primary-action="showInviteModal = true"
            @view="navigateTo('team')"
          />
        </div>
      </ConfigurationSection>

      <!-- Communication & Automation -->
      <ConfigurationSection title="Communication & Automation">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <ModuleCard
            icon="bell"
            title="Notification Center"
            :status="moduleStatus.notifications"
            :badges="notificationBadges"
            :description="`${notificationStats.activeSchedules} Active Schedules`"
            primaryAction="Configure WhatsApp"
            @primary-action="showWhatsAppSetup = true"
            @view="navigateTo('notifications')"
          />
          <!-- More module cards -->
        </div>
      </ConfigurationSection>

      <!-- ... more sections -->
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import StatCard from '../components/StatCard.vue'
import ModuleCard from '../components/ModuleCard.vue'
import ConfigurationSection from '../components/ConfigurationSection.vue'

const router = useRouter()

const teamStats = ref({
  totalMembers: 12,
  activeMembers: 9,
  pendingInvitations: 3
})

const notificationStats = ref({
  activeSchedules: 47,
  configuredChannels: ['email', 'sms']
})

// ... more stats

const navigateTo = (module: string) => {
  router.push({ name: `config-${module}` })
}
</script>
```

#### Step 2: Create Reusable Card Components (Week 1-2)

```typescript
// components/ModuleCard.vue
<template>
  <div class="bg-white shadow rounded-lg overflow-hidden hover:shadow-md transition-shadow">
    <div class="p-6">
      <div class="flex items-start justify-between mb-4">
        <div class="flex items-center space-x-3">
          <div :class="[
            'w-12 h-12 rounded-lg flex items-center justify-center',
            iconBgClass
          ]">
            <component :is="iconComponent" class="w-6 h-6 text-white" />
          </div>
          <div>
            <h3 class="text-lg font-medium text-gray-900">{{ title }}</h3>
            <StatusBadge :status="status" class="mt-1" />
          </div>
        </div>
      </div>

      <p class="text-gray-600 mb-1">{{ description }}</p>
      <p class="text-sm text-gray-500">{{ secondaryText }}</p>

      <div v-if="badges && badges.length > 0" class="mt-3 flex flex-wrap gap-2">
        <Badge
          v-for="badge in badges"
          :key="badge.label"
          :variant="badge.variant"
          :label="badge.label"
        />
      </div>

      <div class="mt-6 flex items-center justify-between">
        <button
          v-if="primaryAction"
          @click="$emit('primaryAction')"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
        >
          {{ primaryAction }}
        </button>
        <button
          @click="$emit('view')"
          class="text-sm font-medium text-primary-600 hover:text-primary-700"
        >
          View Details →
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  BuildingOfficeIcon,
  UsersIcon,
  BellIcon,
  DocumentIcon,
  CreditCardIcon
} from '@heroicons/vue/24/outline'
import StatusBadge from './StatusBadge.vue'
import Badge from './Badge.vue'

interface Props {
  icon: 'building' | 'users' | 'bell' | 'document' | 'credit-card'
  title: string
  status: 'complete' | 'incomplete' | 'warning' | 'error'
  description: string
  secondaryText?: string
  primaryAction?: string
  badges?: Array<{ label: string; variant: string }>
}

const props = defineProps<Props>()
defineEmits(['primaryAction', 'view'])

const iconComponent = computed(() => {
  const icons = {
    'building': BuildingOfficeIcon,
    'users': UsersIcon,
    'bell': BellIcon,
    'document': DocumentIcon,
    'credit-card': CreditCardIcon
  }
  return icons[props.icon]
})

const iconBgClass = computed(() => {
  const classes = {
    'complete': 'bg-green-500',
    'incomplete': 'bg-orange-500',
    'warning': 'bg-yellow-500',
    'error': 'bg-red-500'
  }
  return classes[props.status]
})
</script>
```

---

## Alternative 3: Wizard-Based Setup Experience

### Implementation Steps

#### Step 1: Create Wizard Shell (Week 1)

```typescript
// features/configuration/views/SetupWizard.vue
<template>
  <div class="min-h-screen bg-gray-50 py-12">
    <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-gray-900">Agency Configuration</h1>
        <p class="mt-2 text-lg text-gray-600">
          Let's set up your agency in a few simple steps
        </p>
      </div>

      <!-- Progress Bar -->
      <WizardProgress
        :currentStep="currentStep"
        :totalSteps="totalSteps"
        :steps="steps"
      />

      <!-- Step Content -->
      <div class="bg-white shadow rounded-lg mt-8 p-8">
        <component
          :is="currentStepComponent"
          v-model="formData[currentStep]"
          @next="handleNext"
          @previous="handlePrevious"
          @skip="handleSkip"
        />
      </div>

      <!-- Navigation -->
      <div class="mt-8 flex items-center justify-between">
        <button
          v-if="currentStep > 0"
          @click="handlePrevious"
          class="inline-flex items-center px-6 py-3 border border-gray-300 shadow-sm text-base font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
        >
          ← Previous Step
        </button>
        <div v-else></div>

        <div class="flex items-center space-x-4">
          <button
            v-if="canSkip"
            @click="handleSkip"
            class="text-gray-500 hover:text-gray-700"
          >
            Skip This Step
          </button>
          <button
            @click="handleNext"
            :disabled="!canProceed"
            class="inline-flex items-center px-6 py-3 border border-transparent text-base font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
          >
            {{ isLastStep ? '🚀 Launch Configuration' : 'Continue →' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent } from 'vue'
import { useRouter } from 'vue-router'
import WizardProgress from '../components/wizard/WizardProgress.vue'

const router = useRouter()

const steps = [
  { id: 1, name: 'Agency Information', component: 'Step1AgencyInfo', required: true },
  { id: 2, name: 'Branding & Settings', component: 'Step2Branding', required: true },
  { id: 3, name: 'Team Setup', component: 'Step3Team', required: false },
  { id: 4, name: 'Roles & Permissions', component: 'Step4Roles', required: false },
  { id: 5, name: 'Notifications', component: 'Step5Notifications', required: false },
  { id: 6, name: 'Document Templates', component: 'Step6Templates', required: false },
  { id: 7, name: 'Payment Gateways', component: 'Step7Payments', required: false },
  { id: 8, name: 'Review & Launch', component: 'Step8Review', required: true }
]

const currentStep = ref(0)
const totalSteps = steps.length
const formData = ref<Record<number, any>>({})

const currentStepComponent = computed(() => {
  const componentName = steps[currentStep.value].component
  return defineAsyncComponent(() =>
    import(`../components/wizard/${componentName}.vue`)
  )
})

const canSkip = computed(() => !steps[currentStep.value].required)
const isLastStep = computed(() => currentStep.value === totalSteps - 1)
const canProceed = computed(() => {
  // Validate current step data
  const currentData = formData.value[currentStep.value]
  return currentData && currentData.isValid !== false
})

const handleNext = async () => {
  if (!canProceed.value) return

  if (isLastStep.value) {
    // Submit all configuration
    await submitConfiguration()
  } else {
    currentStep.value++
  }
}

const handlePrevious = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const handleSkip = () => {
  if (canSkip.value) {
    currentStep.value++
  }
}

const submitConfiguration = async () => {
  try {
    // Submit configuration to backend
    // Redirect to dashboard
    router.push({ name: 'configuration-dashboard' })
  } catch (error) {
    console.error('Failed to submit configuration:', error)
  }
}
</script>
```

---

## Testing Strategy

### Unit Tests

```typescript
// tests/unit/composables/useNotificationConfig.spec.ts
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useNotificationConfig } from '@/composables/useNotificationConfig'

describe('useNotificationConfig', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('should fetch schedules', async () => {
    const { fetchSchedules, schedules } = useNotificationConfig()

    await fetchSchedules()

    expect(schedules.value).toBeDefined()
    expect(Array.isArray(schedules.value)).toBe(true)
  })

  it('should identify configured channels', () => {
    const { isChannelConfigured } = useNotificationConfig()

    const emailConfigured = isChannelConfigured('email')
    expect(typeof emailConfigured).toBe('boolean')
  })
})
```

### E2E Tests

```typescript
// tests/e2e/configuration/team-invitation.spec.ts
import { test, expect } from '@playwright/test'

test.describe('Team Invitation Flow', () => {
  test('should invite team member successfully', async ({ page }) => {
    // Login as admin
    await page.goto('/login')
    await page.fill('[data-testid="email"]', 'admin@maagi-demo.com')
    await page.fill('[data-testid="password"]', 'password123')
    await page.click('[data-testid="login-button"]')

    // Navigate to team management
    await page.goto('/settings/team')

    // Open invitation form
    await page.click('[data-testid="invite-member-button"]')

    // Fill invitation form
    await page.fill('[data-testid="invitation-email"]', 'newuser@example.com')
    await page.selectOption('[data-testid="invitation-role"]', 'property-manager')

    // Submit invitation
    await page.click('[data-testid="send-invitation-button"]')

    // Verify success
    await expect(page.locator('[data-testid="success-message"]')).toBeVisible()
    await expect(page.locator('text=newuser@example.com')).toBeVisible()
  })
})
```

---

## Deployment Checklist

### Pre-Deployment

- [ ] All unit tests passing
- [ ] All E2E tests passing
- [ ] TypeScript compilation successful
- [ ] Linting errors resolved
- [ ] Accessibility audit passed (WCAG 2.1 AA)
- [ ] Performance metrics within targets
- [ ] All translations complete (English + French)
- [ ] Mobile responsiveness verified
- [ ] Cross-browser testing completed

### Backend Coordination

- [ ] API endpoints deployed and tested
- [ ] Database migrations executed
- [ ] Third-party integrations configured
- [ ] Environment variables set
- [ ] Webhook endpoints configured
- [ ] Rate limiting configured
- [ ] Monitoring and alerting active

### Post-Deployment

- [ ] Smoke testing in production
- [ ] User acceptance testing
- [ ] Documentation updated
- [ ] Training materials prepared
- [ ] Support team briefed
- [ ] Rollback plan documented

---

## Troubleshooting

### Common Issues

#### Issue: Invitation emails not sending
**Solution:**
- Verify email service configuration
- Check SMTP credentials in backend
- Review email template rendering
- Verify webhook endpoints

#### Issue: Permission builder not saving
**Solution:**
- Check API endpoint connectivity
- Verify permission data structure
- Review validation logic
- Check browser console for errors

#### Issue: Template editor not rendering
**Solution:**
- Verify Handlebars template syntax
- Check variable mapping
- Review PDF generation service
- Verify S3 storage configuration

---

## Support and Resources

- **Technical Documentation**: `/docs/api/`
- **Design System**: `/docs/design-system/`
- **Component Library**: `/frontend/maagi-ui/src/components/`
- **Testing Guide**: `/docs/testing/`

For questions or issues, contact the development team.
