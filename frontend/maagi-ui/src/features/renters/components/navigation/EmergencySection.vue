<template>
  <div class="emergency-section mb-4 p-4 bg-red-50 border border-red-200 rounded-lg">
    <!-- Emergency Header -->
    <div class="flex items-center mb-3">
      <ExclamationTriangleIcon class="h-5 w-5 text-red-600 mr-2 flex-shrink-0" />
      <h3 class="text-sm font-semibold text-red-900">
        {{ $t('renter.emergency.title') }}
      </h3>
    </div>
    
    <!-- Emergency Actions -->
    <div class="space-y-2">
      <!-- Report Emergency Button -->
      <button
        @click="reportEmergency"
        class="w-full flex items-center justify-center px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 focus:ring-2 focus:ring-red-500 focus:ring-offset-2 rounded-lg transition-colors duration-200"
        :class="{ 'opacity-50 cursor-not-allowed': reporting }"
        :disabled="reporting"
      >
        <PhoneIcon class="h-4 w-4 mr-2" />
        <span v-if="!reporting">{{ $t('renter.emergency.reportEmergency') }}</span>
        <span v-else class="flex items-center">
          <div class="animate-spin h-4 w-4 border border-white border-t-transparent rounded-full mr-2"></div>
          {{ $t('renter.emergency.reporting') }}
        </span>
      </button>
      
      <!-- Emergency Contacts -->
      <div class="bg-white rounded-lg border border-red-200 p-3">
        <h4 class="text-xs font-medium text-red-900 mb-2">
          {{ $t('renter.emergency.contacts') }}
        </h4>
        
        <div class="space-y-2">
          <!-- Primary Emergency Contact -->
          <div 
            v-if="emergencyContacts.primary"
            class="flex items-center justify-between text-xs"
          >
            <div class="flex items-center">
              <UserIcon class="h-3 w-3 text-red-500 mr-1.5" />
              <span class="text-red-700 font-medium">
                {{ emergencyContacts.primary.name }}
              </span>
            </div>
            <a 
              :href="`tel:${emergencyContacts.primary.phone}`"
              class="flex items-center text-red-600 hover:text-red-800 font-medium"
            >
              <PhoneIcon class="h-3 w-3 mr-1" />
              {{ emergencyContacts.primary.phone }}
            </a>
          </div>
          
          <!-- Property Manager Contact -->
          <div 
            v-if="emergencyContacts.propertyManager"
            class="flex items-center justify-between text-xs"
          >
            <div class="flex items-center">
              <BuildingOfficeIcon class="h-3 w-3 text-red-500 mr-1.5" />
              <span class="text-red-700">
                {{ $t('renter.emergency.propertyManager') }}
              </span>
            </div>
            <a 
              :href="`tel:${emergencyContacts.propertyManager.phone}`"
              class="flex items-center text-red-600 hover:text-red-800 font-medium"
            >
              <PhoneIcon class="h-3 w-3 mr-1" />
              {{ emergencyContacts.propertyManager.phone }}
            </a>
          </div>
          
          <!-- Maintenance Emergency Line -->
          <div 
            v-if="emergencyContacts.maintenance"
            class="flex items-center justify-between text-xs"
          >
            <div class="flex items-center">
              <WrenchScrewdriverIcon class="h-3 w-3 text-red-500 mr-1.5" />
              <span class="text-red-700">
                {{ $t('renter.emergency.maintenanceEmergency') }}
              </span>
            </div>
            <a 
              :href="`tel:${emergencyContacts.maintenance.phone}`"
              class="flex items-center text-red-600 hover:text-red-800 font-medium"
            >
              <PhoneIcon class="h-3 w-3 mr-1" />
              {{ emergencyContacts.maintenance.phone }}
            </a>
          </div>
          
          <!-- No Contacts Available -->
          <div 
            v-if="!hasAnyContacts"
            class="text-xs text-red-600 italic text-center py-2"
          >
            {{ $t('renter.emergency.noContacts') }}
          </div>
        </div>
      </div>
      
      <!-- Emergency Instructions -->
      <div class="bg-white rounded-lg border border-red-200 p-3">
        <h4 class="text-xs font-medium text-red-900 mb-2 flex items-center">
          <InformationCircleIcon class="h-3 w-3 mr-1" />
          {{ $t('renter.emergency.instructions') }}
        </h4>
        <div class="text-xs text-red-700 space-y-1">
          <p>{{ $t('renter.emergency.instruction1') }}</p>
          <p>{{ $t('renter.emergency.instruction2') }}</p>
          <p>{{ $t('renter.emergency.instruction3') }}</p>
        </div>
      </div>
      
      <!-- Alternative Actions -->
      <div class="flex space-x-2">
        <button
          @click="goToMaintenanceRequest"
          class="flex-1 px-3 py-2 text-xs font-medium text-red-700 bg-white border border-red-300 hover:bg-red-50 rounded-lg transition-colors duration-200"
        >
          {{ $t('renter.emergency.submitMaintenance') }}
        </button>
        <button
          @click="contactSupport"
          class="flex-1 px-3 py-2 text-xs font-medium text-red-700 bg-white border border-red-300 hover:bg-red-50 rounded-lg transition-colors duration-200"
        >
          {{ $t('renter.emergency.contactSupport') }}
        </button>
      </div>
    </div>
    
    <!-- Emergency Modal/Alert -->
    <div 
      v-if="showEmergencyAlert"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4"
      @click="closeEmergencyAlert"
    >
      <div 
        class="bg-white rounded-lg p-6 max-w-md w-full"
        @click.stop
      >
        <div class="flex items-center mb-4">
          <ExclamationTriangleIcon class="h-6 w-6 text-red-600 mr-2" />
          <h3 class="text-lg font-semibold text-red-900">
            {{ $t('renter.emergency.confirmTitle') }}
          </h3>
        </div>
        
        <p class="text-sm text-gray-700 mb-6">
          {{ $t('renter.emergency.confirmMessage') }}
        </p>
        
        <div class="flex space-x-3">
          <button
            @click="confirmEmergency"
            class="flex-1 px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 rounded-lg transition-colors"
            :disabled="reporting"
          >
            {{ $t('renter.emergency.confirm') }}
          </button>
          <button
            @click="closeEmergencyAlert"
            class="flex-1 px-4 py-2 text-sm font-medium text-gray-700 bg-gray-200 hover:bg-gray-300 rounded-lg transition-colors"
          >
            {{ $t('common.cancel') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, inject } from 'vue'
import { useRouter } from 'vue-router'
import { 
  ExclamationTriangleIcon,
  PhoneIcon,
  UserIcon,
  BuildingOfficeIcon,
  WrenchScrewdriverIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'

interface EmergencyContact {
  name?: string
  phone: string
  type: 'primary' | 'propertyManager' | 'maintenance'
  available24h?: boolean
}

interface Props {
  emergencyContacts?: {
    primary?: EmergencyContact
    propertyManager?: EmergencyContact
    maintenance?: EmergencyContact
  }
  showInstructions?: boolean
  compactMode?: boolean
}

interface Emits {
  (event: 'emergency-reported', details: any): void
  (event: 'contact-called', contact: EmergencyContact): void
  (event: 'support-contacted'): void
}

const props = withDefaults(defineProps<Props>(), {
  emergencyContacts: () => ({
    primary: undefined,
    propertyManager: undefined,
    maintenance: undefined
  }),
  showInstructions: true,
  compactMode: false
})

const emit = defineEmits<Emits>()
const router = useRouter()

// Injected services (if available)
const apiClient = inject('apiClient', null)

// Local state
const reporting = ref(false)
const showEmergencyAlert = ref(false)

// Computed properties
const hasAnyContacts = computed(() => {
  const { primary, propertyManager, maintenance } = props.emergencyContacts
  return !!(primary || propertyManager || maintenance)
})

// Methods
const reportEmergency = () => {
  showEmergencyAlert.value = true
}

const confirmEmergency = async () => {
  reporting.value = true
  
  try {
    // Create emergency maintenance request
    const emergencyData = {
      category: 'emergency',
      priority: 'urgent',
      title: 'Emergency Situation Reported',
      description: 'Emergency situation reported through renter portal. Immediate attention required.',
      requestor_type: 'tenant',
      reported_at: new Date().toISOString(),
      contact_method: 'phone'
    }
    
    // If API client is available, submit the emergency request
    if (apiClient) {
      try {
        await apiClient.post('/maintenance/request', emergencyData)
      } catch (error) {
        console.error('Failed to submit emergency request:', error)
      }
    }
    
    emit('emergency-reported', emergencyData)
    
    // Close alert and show success (you might want to show a success message)
    showEmergencyAlert.value = false
    
    // Optionally navigate to maintenance view or show confirmation
    router.push({ name: 'renter-maintenance' })
    
  } catch (error) {
    console.error('Emergency report failed:', error)
  } finally {
    reporting.value = false
  }
}

const closeEmergencyAlert = () => {
  showEmergencyAlert.value = false
}

const goToMaintenanceRequest = () => {
  router.push({ name: 'renter-maintenance-request' })
}

const contactSupport = () => {
  emit('support-contacted')
  // You might want to open a support chat or email modal here
}
</script>

<style scoped>
.emergency-section {
  /* Ensure emergency section stands out */
  box-shadow: 0 2px 8px rgba(220, 38, 38, 0.1);
}

/* Pulsing animation for emergency button */
.emergency-section button:first-of-type {
  animation: emergency-pulse 2s ease-in-out infinite;
}

@keyframes emergency-pulse {
  0%, 100% {
    box-shadow: 0 0 0 0 rgba(220, 38, 38, 0.4);
  }
  50% {
    box-shadow: 0 0 0 4px rgba(220, 38, 38, 0.1);
  }
}

/* Loading spinner for reporting state */
@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Modal backdrop */
.fixed.inset-0 {
  backdrop-filter: blur(2px);
}

/* Ensure phone links are properly styled */
a[href^="tel:"] {
  text-decoration: none;
}

a[href^="tel:"]:hover {
  text-decoration: underline;
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .emergency-section {
    margin-left: -1rem;
    margin-right: -1rem;
    border-left: none;
    border-right: none;
    border-radius: 0;
  }
}
</style>