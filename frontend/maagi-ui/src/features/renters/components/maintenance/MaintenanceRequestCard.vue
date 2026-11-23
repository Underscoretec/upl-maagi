<template>
  <div class="maintenance-request-card bg-white border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow duration-200">
    <div class="flex items-start justify-between">
      <div class="flex-1 min-w-0">
        <!-- Title and Status -->
        <div class="flex items-center space-x-3 mb-2">
          <h4 class="text-base font-medium text-gray-900 truncate">
            {{ request.title }}
          </h4>
          <span 
            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
            :class="getStatusBadgeClass(request.status)"
          >
            {{ $t(`renter.maintenance.status.${request.status}`) }}
          </span>
        </div>

        <!-- Description -->
        <p class="text-sm text-gray-600 mb-3 line-clamp-2">
          {{ request.description }}
        </p>

        <!-- Metadata -->
        <div class="flex items-center space-x-4 text-xs text-gray-500 mb-3">
          <div class="flex items-center space-x-1">
            <component :is="getCategoryIcon(request.category)" class="h-4 w-4" />
            <span class="capitalize">{{ $t(`renter.maintenance.categories.${request.category}`) }}</span>
          </div>
          <div class="flex items-center space-x-1">
            <MapPinIcon class="h-4 w-4" />
            <span>{{ request.location }}</span>
          </div>
          <div class="flex items-center space-x-1">
            <CalendarIcon class="h-4 w-4" />
            <span>{{ formatDate(request.reportedDate) }}</span>
          </div>
        </div>

        <!-- Priority and Urgency -->
        <div class="flex items-center space-x-2 mb-3">
          <span 
            class="inline-flex items-center px-2 py-1 rounded text-xs font-medium"
            :class="getPriorityBadgeClass(request.priority)"
          >
            <component :is="getPriorityIcon(request.priority)" class="h-3 w-3 mr-1" />
            {{ $t(`renter.maintenance.priority.${request.priority}`) }}
          </span>
          <span 
            v-if="request.urgency === 'emergency'"
            class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-red-100 text-red-800"
          >
            <ExclamationTriangleIcon class="h-3 w-3 mr-1" />
            {{ $t('renter.maintenance.urgency.emergency') }}
          </span>
          <span 
            v-if="isOverdue"
            class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-orange-100 text-orange-800"
          >
            <ClockIcon class="h-3 w-3 mr-1" />
            {{ $t('renter.maintenance.overdue') }}
          </span>
        </div>

        <!-- Progress Information -->
        <div v-if="showProgress" class="mb-3">
          <div class="flex items-center justify-between text-xs text-gray-600 mb-1">
            <span>{{ getProgressLabel() }}</span>
            <span v-if="request.scheduledDate">
              {{ $t('renter.maintenance.scheduled') }}: {{ formatDate(request.scheduledDate) }}
            </span>
          </div>
          <div class="w-full bg-gray-200 rounded-full h-2">
            <div 
              class="h-2 rounded-full transition-all duration-300"
              :class="getProgressBarClass()"
              :style="{ width: `${getProgressPercentage()}%` }"
            ></div>
          </div>
        </div>

        <!-- Contractor Information -->
        <div v-if="request.assignedContractorName" class="flex items-center space-x-1 text-xs text-gray-600 mb-3">
          <UserIcon class="h-4 w-4" />
          <span>{{ $t('renter.maintenance.assignedTo') }}: {{ request.assignedContractorName }}</span>
        </div>

        <!-- Cost Information -->
        <div v-if="request.estimatedCost || request.actualCost" class="flex items-center space-x-4 text-xs text-gray-600 mb-3">
          <div v-if="request.estimatedCost" class="flex items-center space-x-1">
            <BanknotesIcon class="h-4 w-4" />
            <span>{{ $t('renter.maintenance.estimated') }}: ${{ request.estimatedCost }}</span>
          </div>
          <div v-if="request.actualCost" class="flex items-center space-x-1">
            <BanknotesIcon class="h-4 w-4" />
            <span>{{ $t('renter.maintenance.actual') }}: ${{ request.actualCost }}</span>
          </div>
        </div>

        <!-- Rating (for completed requests) -->
        <div v-if="request.status === 'completed' && !request.tenantRating" class="mb-3">
          <div class="flex items-center space-x-2">
            <StarIcon class="h-4 w-4 text-yellow-400" />
            <button
              @click="$emit('rate-request', request)"
              class="text-xs text-blue-600 hover:text-blue-500 font-medium"
            >
              {{ $t('renter.maintenance.rateService') }}
            </button>
          </div>
        </div>

        <!-- Existing Rating -->
        <div v-if="request.tenantRating" class="flex items-center space-x-1 mb-3">
          <div class="flex items-center space-x-1">
            <StarIcon 
              v-for="i in 5" 
              :key="i"
              class="h-3 w-3"
              :class="i <= request.tenantRating ? 'text-yellow-400' : 'text-gray-300'"
            />
          </div>
          <span class="text-xs text-gray-600">{{ request.tenantRating }}/5</span>
        </div>
      </div>

      <!-- Action Menu -->
      <div class="flex-shrink-0 ml-4">
        <div class="relative">
          <button
            @click="showMenu = !showMenu"
            class="inline-flex items-center p-2 text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 rounded-full"
          >
            <EllipsisVerticalIcon class="h-5 w-5" />
          </button>
          
          <!-- Dropdown Menu -->
          <div
            v-if="showMenu"
            class="absolute right-0 mt-2 w-48 bg-white rounded-md shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none z-10"
            @click.stop
          >
            <div class="py-1">
              <button
                @click="handleAction('view-details')"
                class="group flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 w-full text-left"
              >
                <EyeIcon class="h-4 w-4 mr-3 text-gray-400 group-hover:text-gray-500" />
                {{ $t('common.viewDetails') }}
              </button>
              
              <button
                v-if="canContactSupport"
                @click="handleAction('contact-support')"
                class="group flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 w-full text-left"
              >
                <ChatBubbleLeftIcon class="h-4 w-4 mr-3 text-gray-400 group-hover:text-gray-500" />
                {{ $t('renter.maintenance.contactSupport') }}
              </button>
              
              <button
                v-if="canEdit"
                @click="handleAction('edit')"
                class="group flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 w-full text-left"
              >
                <PencilIcon class="h-4 w-4 mr-3 text-gray-400 group-hover:text-gray-500" />
                {{ $t('common.edit') }}
              </button>
              
              <button
                v-if="canCancel"
                @click="handleAction('cancel')"
                class="group flex items-center px-4 py-2 text-sm text-red-700 hover:bg-red-50 w-full text-left"
              >
                <XMarkIcon class="h-4 w-4 mr-3 text-red-400 group-hover:text-red-500" />
                {{ $t('common.cancel') }}
              </button>

              <button
                v-if="request.status === 'completed' && !request.tenantRating"
                @click="handleAction('rate-request')"
                class="group flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 w-full text-left"
              >
                <StarIcon class="h-4 w-4 mr-3 text-gray-400 group-hover:text-yellow-400" />
                {{ $t('renter.maintenance.rateService') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Click Outside Handler -->
    <div
      v-if="showMenu"
      class="fixed inset-0 z-0"
      @click="showMenu = false"
    ></div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  MapPinIcon,
  CalendarIcon,
  UserIcon,
  BanknotesIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  StarIcon,
  EllipsisVerticalIcon,
  EyeIcon,
  ChatBubbleLeftIcon,
  PencilIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import {
  WrenchScrewdriverIcon,
  BoltIcon,
  FireIcon,
  HomeIcon,
  PaintBrushIcon,
  BuildingOfficeIcon,
  ShieldCheckIcon,
  SparklesIcon,
  CogIcon
} from '@heroicons/vue/24/solid'
import type { MaintenanceRequest } from '@/types/maintenance'

interface Props {
  request: MaintenanceRequest
  compact?: boolean
}

interface Emits {
  (event: 'view-details', request: MaintenanceRequest): void
  (event: 'contact-support', request: MaintenanceRequest): void
  (event: 'edit-request', request: MaintenanceRequest): void
  (event: 'cancel-request', request: MaintenanceRequest): void
  (event: 'rate-request', request: MaintenanceRequest): void
}

const props = withDefaults(defineProps<Props>(), {
  compact: false
})

const emit = defineEmits<Emits>()
const { t } = useI18n()

// Local state
const showMenu = ref(false)

// Computed properties
const isOverdue = computed(() => {
  if (props.request.status === 'completed' || props.request.status === 'closed' || props.request.status === 'cancelled') {
    return false
  }
  if (props.request.scheduledDate) {
    return new Date(props.request.scheduledDate) < new Date()
  }
  // Consider requests overdue if they've been open for more than 7 days
  const reportedDate = new Date(props.request.reportedDate)
  const daysSinceReported = (new Date().getTime() - reportedDate.getTime()) / (1000 * 60 * 60 * 24)
  return daysSinceReported > 7
})

const showProgress = computed(() => {
  return ['assigned', 'in_progress'].includes(props.request.status)
})

const canEdit = computed(() => {
  return ['submitted', 'acknowledged'].includes(props.request.status)
})

const canCancel = computed(() => {
  return ['submitted', 'acknowledged', 'assigned'].includes(props.request.status)
})

const canContactSupport = computed(() => {
  return !['completed', 'closed', 'cancelled'].includes(props.request.status)
})

// Methods
const formatDate = (dateString: string | null | undefined): string => {
  return formatTimestamp(dateString, { format: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const getCategoryIcon = (category: string) => {
  const icons: Record<string, any> = {
    plumbing: WrenchScrewdriverIcon,
    electrical: BoltIcon,
    hvac: FireIcon,
    appliance: HomeIcon,
    carpentry: BuildingOfficeIcon,
    painting: PaintBrushIcon,
    flooring: HomeIcon,
    roofing: BuildingOfficeIcon,
    landscaping: HomeIcon,
    security: ShieldCheckIcon,
    cleaning: SparklesIcon,
    general: CogIcon,
    emergency: ExclamationTriangleIcon
  }
  return icons[category] || CogIcon
}

const getPriorityIcon = (priority: string) => {
  const icons: Record<string, any> = {
    low: ClockIcon,
    medium: ClockIcon,
    high: ExclamationTriangleIcon,
    urgent: ExclamationTriangleIcon
  }
  return icons[priority] || ClockIcon
}

const getStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    acknowledged: 'bg-yellow-100 text-yellow-800',
    assigned: 'bg-orange-100 text-orange-800',
    in_progress: 'bg-purple-100 text-purple-800',
    waiting_parts: 'bg-gray-100 text-gray-800',
    waiting_approval: 'bg-gray-100 text-gray-800',
    completed: 'bg-green-100 text-green-800',
    closed: 'bg-gray-100 text-gray-800',
    cancelled: 'bg-red-100 text-red-800',
    on_hold: 'bg-yellow-100 text-yellow-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getPriorityBadgeClass = (priority: string): string => {
  const classes: Record<string, string> = {
    low: 'bg-green-100 text-green-800',
    medium: 'bg-yellow-100 text-yellow-800',
    high: 'bg-orange-100 text-orange-800',
    urgent: 'bg-red-100 text-red-800'
  }
  return classes[priority] || 'bg-gray-100 text-gray-800'
}

const getProgressLabel = (): string => {
  switch (props.request.status) {
    case 'assigned':
      return t('renter.maintenance.progress.assigned')
    case 'in_progress':
      return t('renter.maintenance.progress.inProgress')
    default:
      return ''
  }
}

const getProgressPercentage = (): number => {
  switch (props.request.status) {
    case 'submitted':
      return 20
    case 'acknowledged':
      return 40
    case 'assigned':
      return 60
    case 'in_progress':
      return 80
    case 'completed':
      return 100
    default:
      return 0
  }
}

const getProgressBarClass = (): string => {
  switch (props.request.status) {
    case 'assigned':
      return 'bg-orange-500'
    case 'in_progress':
      return 'bg-purple-500'
    case 'completed':
      return 'bg-green-500'
    default:
      return 'bg-blue-500'
  }
}

const handleAction = (action: string) => {
  showMenu.value = false
  
  switch (action) {
    case 'view-details':
      emit('view-details', props.request)
      break
    case 'contact-support':
      emit('contact-support', props.request)
      break
    case 'edit':
      emit('edit-request', props.request)
      break
    case 'cancel':
      emit('cancel-request', props.request)
      break
    case 'rate-request':
      emit('rate-request', props.request)
      break
  }
}

// Handle click outside
const handleClickOutside = (event: Event) => {
  const target = event.target as HTMLElement
  if (!target.closest('.maintenance-request-card')) {
    showMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.maintenance-request-card {
  font-family: 'Inter', sans-serif;
}

/* Line clamp utility */
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

/* Hover effects */
.maintenance-request-card:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
}

/* Status transitions */
.transition-all {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

/* Menu animations */
.absolute.right-0 {
  animation: slideIn 0.2s ease-out;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .maintenance-request-card {
    padding: 1rem;
  }
  
  .flex.items-center.space-x-4 {
    flex-direction: column;
    align-items: flex-start;
    space-x: 0;
  }
  
  .flex.items-center.space-x-4 > * + * {
    margin-left: 0;
    margin-top: 0.25rem;
  }
}

/* Accessibility improvements */
button:focus {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

/* Progress bar animation */
.progress-bar {
  transition: width 0.5s ease-in-out;
}

/* Badge hover effects */
.inline-flex:hover {
  transform: scale(1.05);
  transition: transform 0.1s ease;
}
</style>