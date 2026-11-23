<script setup lang="ts">
/**
 * DisbursementTransitionMenu — kebab-trigger dropdown that surfaces the
 * status-gated lifecycle actions for a single disbursement row.
 *
 * Available actions per status:
 *   draft              → request_signature
 *   pending_signature  → mark_deposited (deposit document dialog)
 *   deposited          → confirm (confirmation document dialog)
 *   confirmed          → validate (one-click)
 *   any pre-validated  → cancel | fail (reason dialog)
 *   validated/cancelled/failed → terminal — kebab is disabled for clarity
 */
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  MoreVertical,
  PenLine,
  Banknote,
  ShieldCheck,
  CheckCircle2,
  X as XIcon,
  AlertTriangle,
} from 'lucide-vue-next'
import { useDisbursementsStore, type Disbursement } from '@/stores/disbursements'
import type { TransitionAction, DisbursementStatus } from '@/services/disbursementApi'
import Button from '@/components/ui/Button.vue'
import { Loader2 } from 'lucide-vue-next'

const { t } = useTranslation()
const store = useDisbursementsStore()

const props = withDefaults(
  defineProps<{
    disbursement: Disbursement
    /**
     * Display mode:
     *   - `kebab` (default): tiny ⋮ trigger that opens a dropdown. Right
     *     density for table rows.
     *   - `inline`: full-width action buttons rendered straight in the
     *     parent. Right for the detail drawer where there's plenty of room.
     */
    variant?: 'kebab' | 'inline'
  }>(),
  { variant: 'kebab' },
)
const emit = defineEmits<{
  (e: 'transitioned', disbursement: Disbursement): void
}>()

const isOpen = ref(false)
const isActing = ref(false)
const menuRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const dropdownRef = ref<HTMLElement | null>(null)
type DialogType = 'deposited' | 'confirmed' | 'cancel' | 'fail' | null
const activeDialog = ref<DialogType>(null)
const dialogDocumentId = ref('')
const dialogReason = ref('')

const PRE_VALIDATED_STATES: DisbursementStatus[] = [
  'draft',
  'pending_signature',
  'deposited',
  'confirmed',
]

const canCancel = computed(() => PRE_VALIDATED_STATES.includes(props.disbursement.status))
const canFail = computed(() => PRE_VALIDATED_STATES.includes(props.disbursement.status))
const hasActions = computed(() => PRE_VALIDATED_STATES.includes(props.disbursement.status))

// Absolute viewport coordinates for the teleported dropdown. The dropdown
// has to live in <body> (Teleport) so it escapes the table's `overflow-hidden`
// wrapper that clips the rounded corners — `position: absolute` inside the
// row would otherwise hide the menu behind that clip.
const dropdownTop = ref(0)
const dropdownRight = ref(0)
const DROPDOWN_WIDTH = 224 // matches `w-56` (Tailwind 14rem)
const DROPDOWN_MARGIN = 6

function positionDropdown(): void {
  if (!triggerRef.value) return
  const rect = triggerRef.value.getBoundingClientRect()
  dropdownTop.value = rect.bottom + DROPDOWN_MARGIN
  // Anchor by `right` so the menu's right edge lines up with the trigger's
  // right edge — same affordance as `right-0` had pre-teleport.
  dropdownRight.value = Math.max(8, window.innerWidth - rect.right)
}

async function toggleMenu(): Promise<void> {
  if (!hasActions.value) return
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    await nextTick()
    positionDropdown()
  }
}

function onWindowChange() {
  if (isOpen.value) positionDropdown()
}

function handleClickOutside(e: MouseEvent): void {
  const target = e.target as Node
  if (triggerRef.value?.contains(target)) return
  if (dropdownRef.value?.contains(target)) return
  isOpen.value = false
}

onMounted(() => {
  document.addEventListener('mousedown', handleClickOutside)
  window.addEventListener('scroll', onWindowChange, true)
  window.addEventListener('resize', onWindowChange)
})
onUnmounted(() => {
  document.removeEventListener('mousedown', handleClickOutside)
  window.removeEventListener('scroll', onWindowChange, true)
  window.removeEventListener('resize', onWindowChange)
})

// Per the PoC pattern, the deposit / confirmation dialog asks for a single
// optional free-text reference (bank slip number, transfer ref, …). The PoC
// does NOT ask for a file upload — Serge was clear that pattern is out of
// scope for the current backend. Whatever the operator types is forwarded
// as `deposit_reference` / `confirmation_reference` (free-text fields on
// the backend DTO, NOT the UUID `*_document_id` fields).
const dialogError = ref<string | null>(null)

function openDialog(type: DialogType): void {
  activeDialog.value = type
  dialogDocumentId.value = ''
  dialogReason.value = ''
  dialogError.value = null
  isOpen.value = false
}

function closeDialog(): void {
  activeDialog.value = null
  dialogError.value = null
}

async function handleAction(
  action: TransitionAction,
  payload?: Record<string, unknown>,
): Promise<boolean> {
  isActing.value = true
  isOpen.value = false
  try {
    const updated = await store.transition(props.disbursement.id, action, payload)
    if (updated) {
      emit('transitioned', updated)
      closeDialog()
      return true
    }
    // Failure path — keep the dialog open so the caller can show the error
    // inline (store.error holds the backend code/message).
    return false
  } finally {
    isActing.value = false
  }
}

async function confirmDocumentDialog(): Promise<void> {
  if (!activeDialog.value) return
  dialogError.value = null
  const ref = dialogDocumentId.value.trim()
  const action: TransitionAction =
    activeDialog.value === 'deposited' ? 'mark_deposited' : 'confirm'
  const payload =
    activeDialog.value === 'deposited'
      ? { deposit_reference: ref || undefined }
      : { confirmation_reference: ref || undefined }
  const ok = await handleAction(action, payload)
  if (!ok && store.error) dialogError.value = store.error
}

async function confirmReasonDialog(): Promise<void> {
  if (!activeDialog.value) return
  const action: TransitionAction = activeDialog.value === 'cancel' ? 'cancel' : 'fail'
  await handleAction(action, { reason: dialogReason.value || undefined })
}
</script>

<template>
  <!-- INLINE MODE: full-width buttons rendered straight in the parent — no
       kebab trigger, no dropdown. Used in the detail drawer where vertical
       space is plentiful and the user expects clear, labelled actions. -->
  <div v-if="variant === 'inline'" class="space-y-2">
    <p
      v-if="!hasActions"
      class="text-sm italic text-muted-foreground"
    >
      {{ t('disbursement.transitions.noActionsAvailable', 'No actions available — this disbursement is finalised') }}
    </p>

    <template v-else>
      <!-- Forward action — only one is meaningful per status, so it gets the
           primary visual weight. -->
      <button
        v-if="disbursement.status === 'draft'"
        type="button"
        class="w-full inline-flex items-center justify-center gap-2 h-10 px-4 rounded-md bg-primary-700 text-white text-sm font-medium hover:bg-primary-800 transition-colors disabled:opacity-50"
        :disabled="isActing"
        @click="handleAction('request_signature')"
      >
        <PenLine class="h-4 w-4" />
        {{ t('disbursement.transitions.requestSignature', 'Request signature') }}
      </button>
      <button
        v-if="disbursement.status === 'pending_signature'"
        type="button"
        class="w-full inline-flex items-center justify-center gap-2 h-10 px-4 rounded-md bg-primary-700 text-white text-sm font-medium hover:bg-primary-800 transition-colors disabled:opacity-50"
        :disabled="isActing"
        @click="openDialog('deposited')"
      >
        <Banknote class="h-4 w-4" />
        {{ t('disbursement.transitions.markDeposited', 'Mark as deposited') }}
      </button>
      <button
        v-if="disbursement.status === 'deposited'"
        type="button"
        class="w-full inline-flex items-center justify-center gap-2 h-10 px-4 rounded-md bg-primary-700 text-white text-sm font-medium hover:bg-primary-800 transition-colors disabled:opacity-50"
        :disabled="isActing"
        @click="openDialog('confirmed')"
      >
        <ShieldCheck class="h-4 w-4" />
        {{ t('disbursement.transitions.confirm', 'Confirm') }}
      </button>
      <button
        v-if="disbursement.status === 'confirmed'"
        type="button"
        class="w-full inline-flex items-center justify-center gap-2 h-10 px-4 rounded-md bg-emerald-600 text-white text-sm font-medium hover:bg-emerald-700 transition-colors disabled:opacity-50"
        :disabled="isActing"
        @click="handleAction('validate')"
      >
        <CheckCircle2 class="h-4 w-4" />
        {{ t('disbursement.transitions.validate', 'Validate') }}
      </button>

      <!-- Side-actions — always-available secondary buttons. Stacked side by
           side so they read as "alternative outcomes" rather than the
           default next step. -->
      <div v-if="canCancel || canFail" class="grid grid-cols-2 gap-2 pt-2">
        <button
          v-if="canCancel"
          type="button"
          class="inline-flex items-center justify-center gap-2 h-10 px-4 rounded-md border border-amber-200 text-amber-700 text-sm font-medium hover:bg-amber-50 transition-colors disabled:opacity-50"
          :disabled="isActing"
          @click="openDialog('cancel')"
        >
          <XIcon class="h-4 w-4" />
          {{ t('disbursement.transitions.cancel', 'Cancel') }}
        </button>
        <button
          v-if="canFail"
          type="button"
          class="inline-flex items-center justify-center gap-2 h-10 px-4 rounded-md border border-rose-200 text-rose-700 text-sm font-medium hover:bg-rose-50 transition-colors disabled:opacity-50"
          :disabled="isActing"
          @click="openDialog('fail')"
        >
          <AlertTriangle class="h-4 w-4" />
          {{ t('disbursement.transitions.fail', 'Mark as failed') }}
        </button>
      </div>
    </template>
  </div>

  <!-- KEBAB MODE (default): compact dropdown trigger for use in table rows.
       The dropdown itself is teleported to <body> so it escapes the table
       card's `overflow-hidden` (used for the rounded corners) — without the
       teleport the menu was being clipped inside the card. -->
  <div v-else ref="menuRef" class="relative inline-block text-left">
    <button
      ref="triggerRef"
      type="button"
      class="inline-flex items-center rounded-md p-1 focus:outline-none focus:ring-2 focus:ring-ring transition-colors"
      :class="
        hasActions
          ? 'text-muted-foreground hover:text-foreground hover:bg-muted/40'
          : 'text-muted-foreground/40 cursor-not-allowed'
      "
      :aria-label="t('paymentCenter.table.actions', 'Actions')"
      :disabled="!hasActions"
      :title="hasActions ? '' : t('disbursement.transitions.noActionsAvailable', 'No actions available — this disbursement is finalised')"
      @click="toggleMenu"
      @keydown.esc="isOpen = false"
    >
      <MoreVertical class="h-5 w-5" />
    </button>

    <Teleport to="body">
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
        ref="dropdownRef"
        class="fixed z-[80] w-56 origin-top-right rounded-md border border-border bg-popover shadow-lg focus:outline-none"
        :style="{ top: `${dropdownTop}px`, right: `${dropdownRight}px` }"
        role="menu"
        @keydown.esc="isOpen = false"
      >
        <div class="py-1">
          <button
            v-if="disbursement.status === 'draft'"
            type="button"
            role="menuitem"
            class="flex w-full items-center gap-3 px-4 py-2 text-sm text-foreground hover:bg-muted/40"
            @click="handleAction('request_signature')"
          >
            <PenLine class="h-4 w-4 text-muted-foreground" />
            {{ t('disbursement.transitions.requestSignature', 'Request signature') }}
          </button>

          <button
            v-if="disbursement.status === 'pending_signature'"
            type="button"
            role="menuitem"
            class="flex w-full items-center gap-3 px-4 py-2 text-sm text-foreground hover:bg-muted/40"
            @click="openDialog('deposited')"
          >
            <Banknote class="h-4 w-4 text-muted-foreground" />
            {{ t('disbursement.transitions.markDeposited', 'Mark as deposited') }}
          </button>

          <button
            v-if="disbursement.status === 'deposited'"
            type="button"
            role="menuitem"
            class="flex w-full items-center gap-3 px-4 py-2 text-sm text-foreground hover:bg-muted/40"
            @click="openDialog('confirmed')"
          >
            <ShieldCheck class="h-4 w-4 text-muted-foreground" />
            {{ t('disbursement.transitions.confirm', 'Confirm') }}
          </button>

          <button
            v-if="disbursement.status === 'confirmed'"
            type="button"
            role="menuitem"
            class="flex w-full items-center gap-3 px-4 py-2 text-sm text-foreground hover:bg-muted/40"
            @click="handleAction('validate')"
          >
            <CheckCircle2 class="h-4 w-4 text-emerald-500" />
            {{ t('disbursement.transitions.validate', 'Validate') }}
          </button>

          <div v-if="canCancel || canFail" class="border-t border-border my-1" />

          <button
            v-if="canCancel"
            type="button"
            role="menuitem"
            class="flex w-full items-center gap-3 px-4 py-2 text-sm text-amber-700 hover:bg-amber-50"
            @click="openDialog('cancel')"
          >
            <XIcon class="h-4 w-4 text-amber-500" />
            {{ t('disbursement.transitions.cancel', 'Cancel') }}
          </button>

          <button
            v-if="canFail"
            type="button"
            role="menuitem"
            class="flex w-full items-center gap-3 px-4 py-2 text-sm text-rose-700 hover:bg-rose-50"
            @click="openDialog('fail')"
          >
            <AlertTriangle class="h-4 w-4 text-rose-500" />
            {{ t('disbursement.transitions.fail', 'Mark as failed') }}
          </button>
        </div>
      </div>
    </Transition>
    </Teleport>
  </div>

  <!-- Dialogs are shared between both variants — they live as a sibling root
       node so they render regardless of which trigger surface is active. -->
  <Teleport to="body">
      <div
        v-if="activeDialog === 'deposited' || activeDialog === 'confirmed'"
        class="fixed inset-0 z-[80] flex items-center justify-center"
        @keydown.esc="closeDialog"
      >
        <div class="fixed inset-0 bg-black/50" @click="closeDialog" />
        <div class="relative z-10 w-full max-w-md rounded-xl border border-border bg-card p-6 shadow-xl mx-4">
          <h3 class="text-base font-semibold text-foreground mb-4">
            {{
              activeDialog === 'deposited'
                ? t('disbursement.transitions.depositDialogTitle', 'Confirm deposit')
                : t('disbursement.transitions.confirmDialogTitle', 'Confirm receipt')
            }}
          </h3>
          <div class="mb-4">
            <label class="block text-xs font-medium text-foreground mb-1">
              {{
                activeDialog === 'deposited'
                  ? t('disbursement.transitions.depositReferenceLabel', 'Deposit reference')
                  : t('disbursement.transitions.confirmationReferenceLabel', 'Confirmation reference')
              }}
            </label>
            <input
              v-model="dialogDocumentId"
              type="text"
              class="block w-full h-10 px-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
              :placeholder="t('disbursement.transitions.referencePlaceholder', 'Bank slip number, transfer reference, …')"
              @keydown.enter.prevent="confirmDocumentDialog"
            />
            <p class="mt-2 text-[11px] text-muted-foreground">
              {{
                t(
                  'disbursement.transitions.referenceHint',
                  'Optional. Use whatever identifier your bank or workflow provides — no specific format required.',
                )
              }}
            </p>
            <p v-if="dialogError" class="mt-2 text-xs text-rose-600">
              {{ t(`disbursement.errors.${dialogError}`, dialogError) }}
            </p>
          </div>

          <div class="flex justify-end gap-2">
            <Button variant="outline" size="sm" @click="closeDialog">
              {{ t('disbursement.transitions.cancelAction', 'Cancel') }}
            </Button>
            <Button size="sm" :disabled="isActing" @click="confirmDocumentDialog">
              <Loader2 v-if="isActing" class="w-4 h-4 animate-spin" />
              {{ t('disbursement.transitions.confirmAction', 'Confirm') }}
            </Button>
          </div>
        </div>
      </div>

      <!-- Reason dialog (cancel or fail) -->
      <div
        v-if="activeDialog === 'cancel' || activeDialog === 'fail'"
        class="fixed inset-0 z-[80] flex items-center justify-center"
        @keydown.esc="closeDialog"
      >
        <div class="fixed inset-0 bg-black/50" @click="closeDialog" />
        <div class="relative z-10 w-full max-w-md rounded-xl border border-border bg-card p-6 shadow-xl mx-4">
          <h3 class="text-base font-semibold text-foreground mb-4">
            {{
              activeDialog === 'cancel'
                ? t('disbursement.transitions.cancelDialogTitle', 'Cancel disbursement')
                : t('disbursement.transitions.failDialogTitle', 'Mark as failed')
            }}
          </h3>
          <div class="mb-4">
            <label class="block text-xs font-medium text-foreground mb-1">
              {{ t('disbursement.transitions.reason', 'Reason') }}
            </label>
            <textarea
              v-model="dialogReason"
              rows="3"
              :placeholder="t('disbursement.transitions.reasonPlaceholder', 'Provide a reason')"
              class="block w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
            />
          </div>
          <div class="flex justify-end gap-2">
            <Button variant="outline" size="sm" @click="closeDialog">
              {{ t('disbursement.transitions.cancelAction', 'Cancel') }}
            </Button>
            <Button
              size="sm"
              :variant="activeDialog === 'cancel' ? 'default' : 'destructive'"
              :disabled="isActing"
              @click="confirmReasonDialog"
            >
              {{ t('disbursement.transitions.confirmAction', 'Confirm') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>
</template>
