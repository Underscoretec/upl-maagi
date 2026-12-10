<template>
  <div class="relative inline-block text-left" ref="menuRef">
    <!-- Kebab trigger — disabled (greyed, no hover, no click) for terminal
         rows so the operator gets a visual signal that no action is possible
         instead of opening an empty menu. -->
    <button
      type="button"
      class="inline-flex items-center rounded-md p-1 focus:outline-none focus:ring-2 focus:ring-blue-500"
      :class="hasActions
        ? 'text-gray-400 hover:text-gray-600'
        : 'text-gray-200 cursor-not-allowed'"
      :aria-label="t('paymentCenter.table.actions')"
      :disabled="!hasActions"
      :title="hasActions ? '' : t('disbursement.transitions.noActionsAvailable')"
      @click="hasActions && (isOpen = !isOpen)"
      @keydown.esc="isOpen = false"
    >
      <svg class="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
        <path d="M12 5a1.5 1.5 0 110-3 1.5 1.5 0 010 3zm0 7a1.5 1.5 0 110-3 1.5 1.5 0 010 3zm0 7a1.5 1.5 0 110-3 1.5 1.5 0 010 3z" />
      </svg>
    </button>

    <!-- Dropdown menu -->
    <Transition
      enter-active-class="transition ease-out duration-100"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <div
        v-if="isOpen"
        class="absolute z-20 mt-2 w-52 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
        :class="placement === 'left'
          ? 'left-0 origin-top-left'
          : 'right-0 origin-top-right'"
        role="menu"
        @keydown.esc="isOpen = false"
      >
        <div class="py-1">
          <!-- Request signature — draft only -->
          <button
            v-if="disbursement.status === 'draft'"
            type="button"
            role="menuitem"
            class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-50 hover:text-gray-900"
            :data-testid="`action-request-signature-${disbursement.id}`"
            @click="handleAction('request_signature')"
          >
            <svg class="mr-3 h-4 w-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
            </svg>
            {{ t('disbursement.transitions.requestSignature') }}
          </button>

          <!-- Mark deposited — pending_signature only -->
          <button
            v-if="disbursement.status === 'pending_signature'"
            type="button"
            role="menuitem"
            class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-50 hover:text-gray-900"
            :data-testid="`action-mark-deposited-${disbursement.id}`"
            :title="hasPayments ? t('disbursement.transitions.markDepositedRemaining') : ''"
            @click="openDialog('deposited')"
          >
            <svg class="mr-3 h-4 w-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
            </svg>
            {{ t('disbursement.transitions.markDeposited') }}
          </button>

          <!-- Confirm — deposited only -->
          <button
            v-if="disbursement.status === 'deposited'"
            type="button"
            role="menuitem"
            class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-50 hover:text-gray-900"
            :data-testid="`action-confirm-${disbursement.id}`"
            @click="openDialog('confirmed')"
          >
            <svg class="mr-3 h-4 w-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            {{ t('disbursement.transitions.confirm') }}
          </button>

          <!-- Validate — confirmed only -->
          <button
            v-if="disbursement.status === 'confirmed'"
            type="button"
            role="menuitem"
            class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-50 hover:text-gray-900"
            :data-testid="`action-validate-${disbursement.id}`"
            @click="handleAction('validate')"
          >
            <svg class="mr-3 h-4 w-4 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
            {{ t('disbursement.transitions.validate') }}
          </button>

          <div
            v-if="canCancel || canFail"
            class="border-t border-gray-100 my-1"
          />

          <!-- Cancel — any pre-validated state -->
          <button
            v-if="canCancel"
            type="button"
            role="menuitem"
            class="flex w-full items-center px-4 py-2 text-sm text-orange-600 hover:bg-orange-50"
            :data-testid="`action-cancel-${disbursement.id}`"
            @click="openDialog('cancel')"
          >
            <svg class="mr-3 h-4 w-4 text-orange-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
            {{ t('disbursement.transitions.cancel') }}
          </button>

          <!-- Fail — any pre-validated state -->
          <button
            v-if="canFail"
            type="button"
            role="menuitem"
            class="flex w-full items-center px-4 py-2 text-sm text-red-600 hover:bg-red-50"
            :data-testid="`action-fail-${disbursement.id}`"
            @click="openDialog('fail')"
          >
            <svg class="mr-3 h-4 w-4 text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.732-.833-2.502 0L3.732 16.5C2.962 18.333 3.924 20 5.464 20z" />
            </svg>
            {{ t('disbursement.transitions.fail') }}
          </button>
        </div>
      </div>
    </Transition>

    <!-- Document ID dialog (deposit or confirm) -->
    <Teleport to="body">
      <div
        v-if="activeDialog === 'deposited' || activeDialog === 'confirmed'"
        class="fixed inset-0 z-50 flex items-center justify-center"
        @keydown.esc="closeDialog"
      >
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="closeDialog" />
        <div class="relative z-10 w-full max-w-md rounded-lg bg-white p-6 shadow-xl">
          <h3 class="text-base font-semibold text-gray-900 mb-4">
            {{ activeDialog === 'deposited' ? t('disbursement.transitions.depositDialogTitle') : t('disbursement.transitions.confirmDialogTitle') }}
          </h3>
          <p v-if="activeDialog === 'deposited' && hasPayments" class="mb-4 text-sm text-gray-600" data-testid="deposit-remaining-hint">
            {{ t('disbursement.transitions.markDepositedRemaining') }}
          </p>
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ activeDialog === 'deposited' ? t('disbursement.transitions.depositReference') : t('disbursement.transitions.confirmationReference') }}
            </label>
            <input
              v-model="dialogDocumentId"
              type="text"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              :placeholder="t('disbursement.transitions.referencePlaceholder')"
            />
            <p class="mt-1 text-xs text-gray-500">
              {{ t('disbursement.transitions.referenceHint') }}
            </p>
          </div>
          <div class="flex justify-end gap-3">
            <button type="button" class="px-4 py-2 text-sm text-gray-700 border border-gray-300 rounded-md hover:bg-gray-50" @click="closeDialog">
              {{ t('disbursement.transitions.cancelAction') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 text-sm text-white bg-blue-600 rounded-md hover:bg-blue-700 focus:ring-2 focus:ring-blue-500 disabled:opacity-50"
              :disabled="isActing"
              @click="confirmDocumentDialog"
            >
              {{ t('disbursement.transitions.confirmAction') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Reason dialog (cancel or fail) -->
      <div
        v-if="activeDialog === 'cancel' || activeDialog === 'fail'"
        class="fixed inset-0 z-50 flex items-center justify-center"
        @keydown.esc="closeDialog"
      >
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="closeDialog" />
        <div class="relative z-10 w-full max-w-md rounded-lg bg-white p-6 shadow-xl">
          <h3 class="text-base font-semibold text-gray-900 mb-4">
            {{ activeDialog === 'cancel' ? t('disbursement.transitions.cancelDialogTitle') : t('disbursement.transitions.failDialogTitle') }}
          </h3>
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('disbursement.transitions.reason') }}
            </label>
            <textarea
              v-model="dialogReason"
              rows="3"
              :placeholder="t('disbursement.transitions.reasonPlaceholder')"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            />
          </div>
          <div class="flex justify-end gap-3">
            <button type="button" class="px-4 py-2 text-sm text-gray-700 border border-gray-300 rounded-md hover:bg-gray-50" @click="closeDialog">
              {{ t('disbursement.transitions.cancelAction') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 text-sm text-white rounded-md focus:ring-2 disabled:opacity-50"
              :class="activeDialog === 'cancel' ? 'bg-orange-500 hover:bg-orange-600 focus:ring-orange-500' : 'bg-red-600 hover:bg-red-700 focus:ring-red-500'"
              :disabled="isActing"
              @click="confirmReasonDialog"
            >
              {{ t('disbursement.transitions.confirmAction') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDisbursementsStore } from '@/stores/disbursements'
import type { Disbursement, DisbursementStatus } from '@/stores/disbursements'
import type { TransitionAction } from '@/services/disbursementApi'

const { t } = useI18n()
const store = useDisbursementsStore()

// ─── Props ────────────────────────────────────────────────────────────────────

const props = withDefaults(defineProps<{
  disbursement: Disbursement
  /**
   * Dropdown alignment. 'right' (default) aligns the menu's right edge with
   * the kebab — correct for table rows where the kebab sits in the
   * rightmost column. 'left' opens the menu rightward — use in the detail
   * drawer where the kebab is on the left side of the actions area and
   * 'right' alignment would push the menu off the drawer's left edge and
   * get clipped by the drawer's overflow.
   */
  placement?: 'left' | 'right'
  /** True when partial payments were already recorded: mark-deposited then pays the remainder. */
  hasPayments?: boolean
}>(), {
  placement: 'right',
  hasPayments: false,
})

const emit = defineEmits<{
  (e: 'transitioned', disbursement: Disbursement): void
}>()

// ─── State ────────────────────────────────────────────────────────────────────

const isOpen = ref(false)
const isActing = ref(false)
const menuRef = ref<HTMLElement | null>(null)
type DialogType = 'deposited' | 'confirmed' | 'cancel' | 'fail' | null
const activeDialog = ref<DialogType>(null)
const dialogDocumentId = ref('')
const dialogReason = ref('')

// ─── Computed ─────────────────────────────────────────────────────────────────

const PRE_VALIDATED_STATES: DisbursementStatus[] = ['draft', 'pending_signature', 'deposited', 'confirmed']

const canCancel = computed(() => PRE_VALIDATED_STATES.includes(props.disbursement.status))
const canFail = computed(() => PRE_VALIDATED_STATES.includes(props.disbursement.status))

// True iff at least one menu action is meaningful for the current status.
// Terminal rows (validated/cancelled/failed) get a disabled kebab so the
// operator sees an explicit "nothing to do" signal instead of a clickable
// trigger that opens an empty dropdown.
const hasActions = computed(() => PRE_VALIDATED_STATES.includes(props.disbursement.status))

// ─── Click-outside handler ────────────────────────────────────────────────────

function handleClickOutside(e: MouseEvent): void {
  if (menuRef.value && !menuRef.value.contains(e.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => document.addEventListener('mousedown', handleClickOutside))
onUnmounted(() => document.removeEventListener('mousedown', handleClickOutside))

// ─── Methods ──────────────────────────────────────────────────────────────────

function openDialog(type: DialogType): void {
  activeDialog.value = type
  dialogDocumentId.value = ''
  dialogReason.value = ''
  isOpen.value = false
}

function closeDialog(): void {
  activeDialog.value = null
}

async function handleAction(action: TransitionAction, payload?: Record<string, unknown>): Promise<void> {
  isActing.value = true
  isOpen.value = false
  try {
    const updated = await store.transition(props.disbursement.id, action, payload)
    if (updated) emit('transitioned', updated)
  } finally {
    isActing.value = false
    closeDialog()
  }
}

async function confirmDocumentDialog(): Promise<void> {
  if (!activeDialog.value) return
  const action: TransitionAction = activeDialog.value === 'deposited' ? 'mark_deposited' : 'confirm'
  // Send the free-text input as deposit_reference / confirmation_reference.
  // The backend accepts either a document UUID or a reference; the dialog now
  // collects the reference (most agencies don't upload scans).
  const ref = dialogDocumentId.value.trim() || undefined
  const payload = activeDialog.value === 'deposited'
    ? { depositReference: ref }
    : { confirmationReference: ref }
  await handleAction(action, payload)
}

async function confirmReasonDialog(): Promise<void> {
  if (!activeDialog.value) return
  const action: TransitionAction = activeDialog.value === 'cancel' ? 'cancel' : 'fail'
  await handleAction(action, { reason: dialogReason.value || undefined })
}
</script>
