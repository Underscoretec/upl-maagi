<template>
  <div class="min-h-screen bg-gray-100 p-8">
    <div class="max-w-4xl mx-auto">
      <div class="bg-white rounded-lg shadow-lg p-6">
        <h1 class="text-2xl font-bold text-gray-900 mb-2">
          Tenant Offboarding Modal Demo
        </h1>
        <p class="text-sm text-gray-600 mb-6">
          Click the button below to open the tenant offboarding workflow modal
        </p>

        <!-- Demo Controls -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Select Tenant
            </label>
            <select
              v-model="selectedTenantId"
              class="block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            >
              <option v-for="tenant in mockTenants" :key="tenant.id" :value="tenant.id">
                {{ tenant.name }} ({{ tenant.userCount }} users, {{ tenant.propertyCount }} properties)
              </option>
            </select>
          </div>

          <div class="flex items-end">
            <button
              @click="openModal"
              class="w-full inline-flex items-center justify-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-orange-600 hover:bg-orange-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-orange-500"
            >
              <ExclamationTriangleIcon class="h-5 w-5 mr-2" />
              Open Offboarding Modal
            </button>
          </div>
        </div>

        <!-- Result Display -->
        <div v-if="lastSubmission" class="mt-6 p-4 bg-green-50 border border-green-200 rounded-lg">
          <h3 class="text-sm font-medium text-green-900 mb-2">Last Offboarding Submission</h3>
          <pre class="text-xs text-green-800 overflow-auto">{{ JSON.stringify(lastSubmission, null, 2) }}</pre>
        </div>

        <!-- Usage Instructions -->
        <div class="mt-8 p-6 bg-blue-50 border border-blue-200 rounded-lg">
          <h3 class="text-sm font-semibold text-blue-900 mb-2">Component Features:</h3>
          <ul class="text-sm text-blue-800 space-y-1 list-disc list-inside">
            <li>5-step offboarding workflow with clear progress indication</li>
            <li>Pre-offboarding checklist (all items must be completed)</li>
            <li>Soft vs Hard deactivation selection with visual differentiation</li>
            <li>Flexible scheduling (immediate or custom date/time)</li>
            <li>Configurable grace period (7, 30, 60, or 90 days)</li>
            <li>Optional user notifications with email preview</li>
            <li>Comprehensive data export configuration</li>
            <li>Real-time export size estimation</li>
            <li>Strict confirmation requirements (name matching + reason)</li>
            <li>Extra warnings for hard deactivation</li>
            <li>Success state with next steps guidance</li>
            <li>Fully responsive and accessible design</li>
          </ul>
        </div>

        <!-- Component Props -->
        <div class="mt-6 p-6 bg-gray-50 border border-gray-200 rounded-lg">
          <h3 class="text-sm font-semibold text-gray-900 mb-3">Component Props:</h3>
          <pre class="text-xs text-gray-800 overflow-auto"><code>interface Props {
  isOpen: boolean
  tenant: {
    id: string
    name: string
    userCount: number
    propertyCount: number
  } | null
}</code></pre>

          <h3 class="text-sm font-semibold text-gray-900 mt-4 mb-3">Component Emits:</h3>
          <pre class="text-xs text-gray-800 overflow-auto"><code>const emit = defineEmits&lt;{
  (e: 'close'): void
  (e: 'confirm', data: OffboardingData): void
}&gt;()</code></pre>
        </div>
      </div>
    </div>

    <!-- Modal Component -->
    <TenantOffboardingModal
      :is-open="isModalOpen"
      :tenant="selectedTenant"
      @close="handleClose"
      @confirm="handleConfirm"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import TenantOffboardingModal from '../TenantOffboardingModal.vue'

// Mock tenant data
const mockTenants = [
  {
    id: 'tenant-001',
    name: 'Acme Real Estate',
    userCount: 45,
    propertyCount: 120
  },
  {
    id: 'tenant-002',
    name: 'Prime Properties Inc',
    userCount: 12,
    propertyCount: 35
  },
  {
    id: 'tenant-003',
    name: 'Urban Living Management',
    userCount: 78,
    propertyCount: 250
  },
  {
    id: 'tenant-004',
    name: 'Sunset Realty Group',
    userCount: 8,
    propertyCount: 15
  }
]

// State
const isModalOpen = ref(false)
const selectedTenantId = ref('tenant-001')
const lastSubmission = ref<any>(null)

// Computed
const selectedTenant = computed(() => {
  return mockTenants.find(t => t.id === selectedTenantId.value) || null
})

// Methods
const openModal = () => {
  isModalOpen.value = true
  lastSubmission.value = null
}

const handleClose = () => {
  isModalOpen.value = false
}

const handleConfirm = (data: any) => {
  console.log('Offboarding confirmed:', data)
  lastSubmission.value = data

  // Simulate success notification
  setTimeout(() => {
    isModalOpen.value = false
    alert(`Offboarding initiated successfully for ${data.tenantName}!`)
  }, 100)
}
</script>
