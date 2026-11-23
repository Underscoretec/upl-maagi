<template>
  <div
    :class="cardClasses"
    :tabindex="0"
    role="button"
    :aria-label="cardAriaLabel"
    @click="$emit('click', renter)"
    @keydown.enter="$emit('click', renter)"
    @keydown.space.prevent="$emit('click', renter)"
  >
    <!-- Card Header -->
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center space-x-2">
        <!-- Renter Avatar -->
        <div class="renter-avatar">
          <span class="avatar-text">{{ renterInitials }}</span>
        </div>

        <!-- Priority Indicator -->
        <div v-if="renter.priority === 'high'" class="priority-indicator">
          <ExclamationTriangleIcon class="h-4 w-4 text-red-500" />
        </div>
      </div>

      <!-- Actions Menu -->
      <button
        type="button"
        class="action-button"
        :aria-label="t('renters.actions.moreOptions')"
        @click.stop="showActionsMenu"
      >
        <EllipsisVerticalIcon class="h-4 w-4" />
      </button>
    </div>

    <!-- Renter Info -->
    <div class="renter-info mb-3">
      <h4 class="renter-name">{{ renter.name }}</h4>
      <p class="renter-email">{{ renter.email }}</p>
      <p v-if="renter.phone" class="renter-phone">{{ renter.phone }}</p>
    </div>

    <!-- Property Info -->
    <div v-if="renter.property" class="property-info mb-3">
      <div class="flex items-center text-sm text-gray-600">
        <BuildingOfficeIcon class="h-4 w-4 mr-1" />
        <span class="truncate">{{ renter.property.title }}</span>
      </div>
    </div>

    <!-- Stage-Specific Content -->
    <div class="stage-content mb-3">
      <!-- Screening Stage -->
      <template v-if="stage === 'screening'">
        <div class="screening-info">
          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.screening.applicationScore') }}</span>
            <span
              class="font-medium"
              :class="getScoreColor(renter.application_score)"
            >
              {{ renter.application_score }}%
            </span>
          </div>

          <div v-if="renter.credit_score" class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.screening.creditScore') }}</span>
            <span class="font-medium">{{ renter.credit_score }}</span>
          </div>

          <div class="screening-progress">
            <div class="progress-bar">
              <div
                class="progress-fill"
                :style="{ width: `${screeningProgress}%` }"
              />
            </div>
            <span class="text-xs text-gray-500 mt-1">
              {{ t('renters.screening.progress', { progress: screeningProgress }) }}
            </span>
          </div>
        </div>
      </template>

      <!-- Onboarding Stage -->
      <template v-if="stage === 'onboarding'">
        <div class="onboarding-info">
          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.onboarding.documentsCollected') }}</span>
            <span class="font-medium">
              {{ renter.documents_collected || 0 }}/{{ renter.documents_required || 5 }}
            </span>
          </div>

          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.onboarding.moveInDate') }}</span>
            <span class="font-medium">{{ formatDate(renter.move_in_date) }}</span>
          </div>

          <div class="onboarding-tasks">
            <div class="task-item" :class="{ 'completed': renter.lease_signed }">
              <CheckCircleIcon v-if="renter.lease_signed" class="h-4 w-4 text-green-500" />
              <ClockIcon v-else class="h-4 w-4 text-gray-400" />
              <span class="text-sm">{{ t('renters.onboarding.leaseSigning') }}</span>
            </div>
          </div>
        </div>
      </template>

      <!-- Active Stage -->
      <template v-if="stage === 'active'">
        <div class="active-info">
          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.active.monthlyRent') }}</span>
            <span class="font-medium">{{ formatCurrency(renter.monthly_rent) }}</span>
          </div>

          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.active.paymentStatus') }}</span>
            <RenterStatusBadge :status="renter.payment_status" size="xs" />
          </div>

          <div v-if="renter.lease_end_date" class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('renters.active.leaseExpires') }}</span>
            <span class="font-medium">{{ formatDate(renter.lease_end_date) }}</span>
          </div>
        </div>
      </template>

      <!-- Offboarding Stage -->
      <template v-if="stage === 'offboarding'">
        <div class="offboarding-info">
          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.offboarding.moveOutDate') }}</span>
            <span class="font-medium">{{ formatDate(renter.move_out_date) }}</span>
          </div>

          <div class="flex items-center justify-between text-sm mb-2">
            <span class="text-gray-600">{{ t('renters.offboarding.depositAmount') }}</span>
            <span class="font-medium">{{ formatCurrency(renter.security_deposit) }}</span>
          </div>

          <div class="offboarding-tasks">
            <div class="task-item" :class="{ 'completed': renter.final_inspection_completed }">
              <CheckCircleIcon v-if="renter.final_inspection_completed" class="h-4 w-4 text-green-500" />
              <ClockIcon v-else class="h-4 w-4 text-gray-400" />
              <span class="text-sm">{{ t('renters.offboarding.finalInspection') }}</span>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Status Badges -->
    <div class="flex items-center justify-between">
      <div class="flex items-center space-x-1">
        <RenterStageBadge :stage="stage" size="xs" variant="compact" />
        <RenterStatusBadge :status="renter.status" size="xs" variant="compact" />
      </div>

      <!-- Alert Indicators -->
      <div v-if="hasAlerts" class="flex items-center space-x-1">
        <SmartBadge
          v-if="renter.alert_count > 0"
          :count="renter.alert_count"
          variant="warning"
          size="xs"
        />
        <SmartBadge
          v-if="renter.issue_count > 0"
          :count="renter.issue_count"
          variant="error"
          size="xs"
        />
      </div>
    </div>

    <!-- Days Since Application (for screening stage) -->
    <div v-if="stage === 'screening'" class="mt-2 text-xs text-gray-500 text-center">
      {{ t('renters.screening.daysSince', { days: daysSinceApplication }) }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { Renter } from '@/types/renter'
import {
  EllipsisVerticalIcon,
  ExclamationTriangleIcon,
  BuildingOfficeIcon,
  CheckCircleIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import RenterStageBadge from './RenterStageBadge.vue'
import RenterStatusBadge from './RenterStatusBadge.vue'
import SmartBadge from '../SmartBadge.vue'

interface Props {
  renter: Renter
  stage: 'screening' | 'onboarding' | 'active' | 'offboarding'
}

interface Emits {
  (e: 'click', renter: Renter): void
  (e: 'action', action: { type: string; renterId: string }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useRoleAwareI18n()

// Computed properties
const renterInitials = computed(() => {
  const names = props.renter.name.split(' ')
  return names.map(name => name[0]).join('').toUpperCase().slice(0, 2)
})

const cardAriaLabel = computed(() => {
  return t('renters.accessibility.kanbanCard', {
    name: props.renter.name,
    stage: t(`renters.lifecycle.${props.stage}`)
  })
})

const hasAlerts = computed(() => {
  return props.renter.alert_count > 0 || props.renter.issue_count > 0
})

const screeningProgress = computed(() => {
  const steps = ['application', 'documents', 'credit_check', 'background_check', 'references']
  let completed = 0

  if (props.renter.application_status !== 'submitted') completed++
  if (props.renter.documents_verified) completed++
  if (props.renter.credit_score) completed++
  if (props.renter.background_check_completed) completed++
  if (props.renter.references_verified) completed++

  return Math.round((completed / steps.length) * 100)
})

const daysSinceApplication = computed(() => {
  if (!props.renter.created_at) return 0
  const now = new Date()
  const created = new Date(props.renter.created_at)
  const diffTime = Math.abs(now.getTime() - created.getTime())
  return Math.ceil(diffTime / (1000 * 60 * 60 * 24))
})

const cardClasses = computed(() => [
  'kanban-card',
  'bg-white border border-gray-200 rounded-lg p-4',
  'hover:shadow-md hover:border-gray-300',
  'cursor-pointer transition-all duration-200',
  'focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2',
  {
    'border-red-200 bg-red-50': props.renter.priority === 'high',
    'border-yellow-200 bg-yellow-50': props.renter.needs_attention,
  }
])

// Methods
const getScoreColor = (score: number): string => {
  if (score >= 80) return 'text-green-600'
  if (score >= 60) return 'text-yellow-600'
  return 'text-red-600'
}

const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const formatDate = (dateString: string): string => {
  const result = formatCalendarDate(dateString)
  return result === '-' ? '' : result
}

const showActionsMenu = (event: Event) => {
  emit('action', { type: 'show-menu', renterId: props.renter.id })
}
</script>

<style scoped>
.kanban-card {
  min-height: 200px;
  width: 280px;
  margin-bottom: 12px;
}

.renter-avatar {
  @apply h-8 w-8 bg-gradient-to-br from-purple-500 to-pink-600 rounded-full flex items-center justify-center flex-shrink-0;
}

.avatar-text {
  @apply text-white text-sm font-medium;
}

.priority-indicator {
  @apply flex items-center justify-center;
}

.action-button {
  @apply p-1 text-gray-400 hover:text-gray-600 rounded hover:bg-gray-100 transition-colors;
}

.renter-name {
  @apply text-sm font-medium text-gray-900 truncate;
}

.renter-email {
  @apply text-xs text-gray-600 truncate;
}

.renter-phone {
  @apply text-xs text-gray-600;
}

.property-info {
  @apply border-t border-gray-100 pt-2;
}

.stage-content {
  @apply min-h-[60px];
}

.progress-bar {
  @apply w-full bg-gray-200 rounded-full h-1.5;
}

.progress-fill {
  @apply bg-purple-600 h-1.5 rounded-full transition-all duration-300;
}

.task-item {
  @apply flex items-center space-x-2 text-xs;
}

.task-item.completed {
  @apply text-green-700;
}

/* Mobile optimizations */
@media (max-width: 768px) {
  .kanban-card {
    width: 260px;
    min-height: 180px;
  }

  .renter-avatar {
    @apply h-7 w-7;
  }

  .avatar-text {
    @apply text-xs;
  }
}

/* High contrast mode */
@media (prefers-contrast: high) {
  .kanban-card {
    @apply border-2;
  }

  .kanban-card:hover {
    @apply border-gray-600;
  }

  .kanban-card:focus {
    @apply ring-4;
  }
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .kanban-card,
  .progress-fill,
  .action-button {
    transition: none;
  }
}
</style>