<template>
  <div
    v-if="show"
    ref="menuRef"
    class="context-menu"
    :style="menuStyle"
    @click.stop
  >
    <div class="menu-header">
      <h4 class="menu-title">{{ renter?.name }}</h4>
      <RenterStageBadge v-if="renter?.lifecycle_stage" :stage="renter.lifecycle_stage as 'screening' | 'onboarding' | 'active' | 'offboarding'" size="xs" />
    </div>

    <div class="menu-items">
      <!-- View/Edit Actions -->
      <button
        class="menu-item"
        @click="handleAction('view')"
      >
        <EyeIcon class="menu-icon" />
        <span>{{ t('common.view') }}</span>
      </button>

      <button
        class="menu-item"
        @click="handleAction('edit')"
      >
        <PencilIcon class="menu-icon" />
        <span>{{ t('common.edit') }}</span>
      </button>

      <div class="menu-divider" />

      <!-- Stage-Specific Actions -->
      <template v-if="renter?.lifecycle_stage === 'screening'">
        <button
          v-if="canApprove"
          class="menu-item menu-item-success"
          @click="handleAction('approve')"
        >
          <CheckCircleIcon class="menu-icon" />
          <span>{{ t('renters.actions.approve') }}</span>
        </button>

        <button
          v-if="canReject"
          class="menu-item menu-item-danger"
          @click="handleAction('reject')"
        >
          <XCircleIcon class="menu-icon" />
          <span>{{ t('renters.actions.reject') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('schedule_interview')"
        >
          <CalendarIcon class="menu-icon" />
          <span>{{ t('renters.actions.scheduleInterview') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('request_documents')"
        >
          <DocumentTextIcon class="menu-icon" />
          <span>{{ t('renters.actions.requestDocuments') }}</span>
        </button>
      </template>

      <template v-else-if="renter?.lifecycle_stage === 'onboarding'">
        <button
          class="menu-item"
          @click="handleAction('send_lease')"
        >
          <DocumentIcon class="menu-icon" />
          <span>{{ t('renters.actions.sendLease') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('schedule_walkthrough')"
        >
          <HomeIcon class="menu-icon" />
          <span>{{ t('renters.actions.scheduleWalkthrough') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('move_to_active')"
        >
          <ArrowRightIcon class="menu-icon" />
          <span>{{ t('renters.actions.moveToActive') }}</span>
        </button>
      </template>

      <template v-else-if="renter?.lifecycle_stage === 'active'">
        <button
          class="menu-item"
          @click="handleAction('send_notice')"
        >
          <EnvelopeIcon class="menu-icon" />
          <span>{{ t('renters.actions.sendNotice') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('schedule_inspection')"
        >
          <MagnifyingGlassIcon class="menu-icon" />
          <span>{{ t('renters.actions.scheduleInspection') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('initiate_renewal')"
        >
          <ArrowPathIcon class="menu-icon" />
          <span>{{ t('renters.actions.initiateRenewal') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('start_offboarding')"
        >
          <ArrowRightIcon class="menu-icon" />
          <span>{{ t('renters.actions.startOffboarding') }}</span>
        </button>
      </template>

      <template v-else-if="renter?.lifecycle_stage === 'offboarding'">
        <button
          class="menu-item"
          @click="handleAction('schedule_final_inspection')"
        >
          <ClipboardDocumentCheckIcon class="menu-icon" />
          <span>{{ t('renters.actions.scheduleFinalInspection') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('calculate_deposit')"
        >
          <CalculatorIcon class="menu-icon" />
          <span>{{ t('renters.actions.calculateDeposit') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('finalize_offboarding')"
        >
          <CheckIcon class="menu-icon" />
          <span>{{ t('renters.actions.finalizeOffboarding') }}</span>
        </button>
      </template>

      <div class="menu-divider" />

      <!-- Portal Invitation Actions -->
      <template v-if="showInvitationActions">
        <button
          v-if="canSendInvitation"
          class="menu-item menu-item-success"
          @click="handleAction('send_invitation')"
        >
          <EnvelopeIcon class="menu-icon" />
          <span>{{ t('renters.actions.sendInvitation') }}</span>
        </button>

        <button
          v-if="canResendInvitation"
          class="menu-item"
          @click="handleAction('resend_invitation')"
        >
          <ArrowPathIcon class="menu-icon" />
          <span>{{ t('renters.actions.resendInvitation') }}</span>
        </button>

        <button
          v-if="canCancelInvitation"
          class="menu-item menu-item-danger"
          @click="handleAction('cancel_invitation')"
        >
          <XCircleIcon class="menu-icon" />
          <span>{{ t('renters.actions.cancelInvitation') }}</span>
        </button>

        <div class="menu-divider" />
      </template>

      <!-- Communication Actions -->
      <button
        class="menu-item"
        @click="handleAction('send_email')"
      >
        <AtSymbolIcon class="menu-icon" />
        <span>{{ t('renters.actions.sendEmail') }}</span>
      </button>

      <button
        v-if="renter?.phone"
        class="menu-item"
        @click="handleAction('call')"
      >
        <PhoneIcon class="menu-icon" />
        <span>{{ t('renters.actions.call') }}</span>
      </button>

      <div class="menu-divider" />

      <!-- Maintenance Integration -->
      <button
        v-if="renter?.lifecycle_stage === 'active'"
        class="menu-item"
        @click="handleAction('view_maintenance_requests')"
      >
        <WrenchScrewdriverIcon class="menu-icon" />
        <span>{{ t('renters.actions.viewMaintenanceRequests') }}</span>
      </button>

      <!-- Payment Actions -->
      <button
        v-if="renter?.lifecycle_stage === 'active'"
        class="menu-item"
        @click="handleAction('view_payment_history')"
      >
        <CreditCardIcon class="menu-icon" />
        <span>{{ t('renters.actions.viewPaymentHistory') }}</span>
      </button>

      <!-- Document Generation (active renters with lease) -->
      <template v-if="renter?.lifecycle_stage === 'active' && renter?.lease">
        <button
          class="menu-item"
          @click="handleAction('generate_receipt')"
        >
          <DocumentArrowDownIcon class="menu-icon" />
          <span>{{ t('documents.templates.generate.generateReceipt') }}</span>
        </button>

        <button
          class="menu-item"
          @click="handleAction('generate_invoice')"
        >
          <DocumentArrowDownIcon class="menu-icon" />
          <span>{{ t('documents.templates.generate.generateInvoice') }}</span>
        </button>
      </template>

      <!-- Reports -->
      <button
        class="menu-item"
        @click="handleAction('generate_report')"
      >
        <DocumentChartBarIcon class="menu-icon" />
        <span>{{ t('renters.actions.generateReport') }}</span>
      </button>

      <!-- Danger Zone -->
      <div class="menu-divider" />

      <button
        v-if="canDelete"
        class="menu-item menu-item-danger"
        @click="handleAction('delete')"
      >
        <TrashIcon class="menu-icon" />
        <span>{{ t('common.delete') }}</span>
      </button>
    </div>
  </div>

  <!-- Backdrop -->
  <div
    v-if="show"
    class="context-menu-backdrop"
    @click="$emit('close')"
  />
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import type { Renter } from '@/types/renter'
import {
  EyeIcon,
  PencilIcon,
  CheckCircleIcon,
  XCircleIcon,
  CalendarIcon,
  DocumentTextIcon,
  DocumentIcon,
  DocumentArrowDownIcon,
  HomeIcon,
  ArrowRightIcon,
  EnvelopeIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  ClipboardDocumentCheckIcon,
  CalculatorIcon,
  CheckIcon,
  AtSymbolIcon,
  PhoneIcon,
  WrenchScrewdriverIcon,
  CreditCardIcon,
  DocumentChartBarIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import RenterStageBadge from './RenterStageBadge.vue'

interface Props {
  renter: Renter | null
  position: { x: number; y: number }
  show: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'action', action: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useRoleAwareI18n()
const { hasPermission } = useRolePermissions()

const menuRef = ref<HTMLElement | null>(null)

// Computed properties
const canApprove = computed(() => {
  return hasPermission('applicants', 'approve') &&
         props.renter?.application_status === 'under_review'
})

const canReject = computed(() => {
  return hasPermission('applicants', 'reject') &&
         ['submitted', 'under_review'].includes(props.renter?.application_status || '')
})

const canDelete = computed(() => {
  return hasPermission('renters', 'delete') &&
         ['screening', 'rejected'].includes(props.renter?.lifecycle_stage || '')
})

// Invitation permission checks
const showInvitationActions = computed(() => {
  // Only show invitation actions for active or onboarding renters
  return ['active', 'onboarding'].includes(props.renter?.lifecycle_stage || '')
})

const canSendInvitation = computed(() => {
  return hasPermission('renters', 'invite') &&
         !props.renter?.has_linked_user &&
         props.renter?.invitation_status === 'none'
})

const canResendInvitation = computed(() => {
  return hasPermission('renters', 'invite') &&
         !props.renter?.has_linked_user &&
         props.renter?.invitation_status === 'pending'
})

const canCancelInvitation = computed(() => {
  return hasPermission('renters', 'invite') &&
         props.renter?.invitation_status === 'pending'
})

const menuStyle = computed(() => {
  if (!props.show) return {}

  const { x, y } = props.position

  // Adjust position to keep menu within viewport
  const adjustedX = Math.min(x, window.innerWidth - 280)
  const adjustedY = Math.min(y, window.innerHeight - 400)

  return {
    left: `${Math.max(0, adjustedX)}px`,
    top: `${Math.max(0, adjustedY)}px`
  }
})

// Methods
const handleAction = (action: string) => {
  emit('action', action)
  emit('close')
}

const handleClickOutside = (event: Event) => {
  if (menuRef.value && !menuRef.value.contains(event.target as Node)) {
    emit('close')
  }
}

const handleEscapeKey = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    emit('close')
  }
}

// Lifecycle
onMounted(() => {
  nextTick(() => {
    document.addEventListener('click', handleClickOutside)
    document.addEventListener('keydown', handleEscapeKey)
  })
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleEscapeKey)
})
</script>

<style scoped>
.context-menu {
  @apply fixed z-50 w-64 bg-white rounded-lg shadow-lg border border-gray-200;
  @apply transform origin-top-left;
}

.context-menu-backdrop {
  @apply fixed inset-0 z-40;
}

.menu-header {
  @apply p-3 border-b border-gray-100 flex items-center justify-between;
}

.menu-title {
  @apply text-sm font-medium text-gray-900 truncate flex-1 mr-2;
}

.menu-items {
  @apply py-1;
}

.menu-item {
  @apply w-full flex items-center px-3 py-2 text-sm text-gray-700;
  @apply hover:bg-gray-50 transition-colors text-left;
  @apply focus:outline-none focus:bg-gray-50;
}

.menu-item-success {
  @apply text-green-700 hover:bg-green-50 focus:bg-green-50;
}

.menu-item-danger {
  @apply text-red-700 hover:bg-red-50 focus:bg-red-50;
}

.menu-icon {
  @apply h-4 w-4 mr-3 flex-shrink-0;
}

.menu-divider {
  @apply my-1 border-t border-gray-100;
}

/* Animation */
.context-menu {
  animation: menu-appear 0.15s ease-out;
}

@keyframes menu-appear {
  from {
    opacity: 0;
    transform: scale(0.95) translateY(-10px);
  }
  to {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}

/* Mobile adjustments */
@media (max-width: 768px) {
  .context-menu {
    @apply w-56;
  }

  .menu-item {
    @apply py-3;
  }
}

/* High contrast mode */
@media (prefers-contrast: high) {
  .context-menu {
    @apply border-2 border-gray-600;
  }

  .menu-item:hover,
  .menu-item:focus {
    @apply bg-gray-200;
  }

  .menu-item-success:hover,
  .menu-item-success:focus {
    @apply bg-green-200;
  }

  .menu-item-danger:hover,
  .menu-item-danger:focus {
    @apply bg-red-200;
  }
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .context-menu {
    animation: none;
  }

  .menu-item {
    transition: none;
  }
}
</style>