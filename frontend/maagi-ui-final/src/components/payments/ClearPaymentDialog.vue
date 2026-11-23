<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { X, CheckCircle2 } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'

interface Props {
  isOpen: boolean
  /** Mode controls the wording + which fields are required. */
  mode: 'clear' | 'reverse'
  isSubmitting?: boolean
}

const props = withDefaults(defineProps<Props>(), { isSubmitting: false })
const emit = defineEmits<{
  close: []
  submit: [payload: { reference?: string; reason?: string; notes?: string }]
}>()

const { t } = useTranslation()

const reference = ref('')
const reason = ref('')
const notes = ref('')

watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      reference.value = ''
      reason.value = ''
      notes.value = ''
    }
  },
)

const canSubmit = computed(() => {
  if (props.mode === 'clear') return reference.value.trim().length > 0 && !props.isSubmitting
  return reason.value.trim().length > 0 && !props.isSubmitting
})

const title = computed(() =>
  props.mode === 'clear'
    ? t('leases.payments.clearance.clearTitle', 'Mark cheque as cleared')
    : t('leases.payments.clearance.reverseTitle', 'Reverse payment'),
)

const subtitle = computed(() =>
  props.mode === 'clear'
    ? t('leases.payments.clearance.clearSubtitle', 'Confirm the bank cleared this cheque. The amount will then count as paid on this lease.')
    : t('leases.payments.clearance.reverseSubtitle', 'Use this for bounced cheques or to undo a payment recorded in error.'),
)

function onSubmit() {
  if (!canSubmit.value) return
  if (props.mode === 'clear') {
    emit('submit', { reference: reference.value.trim(), notes: notes.value.trim() || undefined })
  } else {
    emit('submit', { reason: reason.value.trim(), notes: notes.value.trim() || undefined })
  }
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-[80] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
    @click.self="emit('close')"
  >
    <div class="relative w-full max-w-lg bg-card rounded-2xl shadow-2xl border border-border overflow-hidden">
      <div class="flex items-center justify-between px-6 py-4 border-b border-border bg-primary/5">
        <div class="flex items-center gap-3 min-w-0">
          <div
            class="w-10 h-10 rounded-2xl flex items-center justify-center shrink-0"
            :class="mode === 'clear' ? 'bg-emerald-100 text-emerald-600' : 'bg-rose-100 text-rose-600'"
          >
            <CheckCircle2 class="w-5 h-5" />
          </div>
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-foreground truncate">{{ title }}</h2>
            <p class="text-sm text-muted-foreground truncate">{{ subtitle }}</p>
          </div>
        </div>
        <button type="button" class="p-2 rounded-md hover:bg-muted transition-colors shrink-0" @click="emit('close')">
          <X class="w-5 h-5 text-muted-foreground" />
        </button>
      </div>

      <form class="px-6 py-5 space-y-4" @submit.prevent="onSubmit">
        <template v-if="mode === 'clear'">
          <div>
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('leases.payments.clearance.referenceLabel', 'Bank clearance reference') }}
              <span class="text-destructive">*</span>
            </label>
            <input
              v-model="reference"
              type="text"
              autocomplete="off"
              required
              class="w-full px-3 py-2.5 rounded-lg border border-border bg-background text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary/40"
              :placeholder="t('leases.payments.clearance.referencePlaceholder', 'e.g. bank confirmation #')"
            />
            <p class="mt-1.5 text-xs text-muted-foreground">
              {{ t('leases.payments.clearance.referenceHint', 'Recorded on the payment so reconciliation matches the bank statement.') }}
            </p>
          </div>
        </template>
        <template v-else>
          <div>
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('leases.payments.clearance.reasonLabel', 'Reason for reversal') }}
              <span class="text-destructive">*</span>
            </label>
            <select
              v-model="reason"
              required
              class="w-full px-3 py-2.5 rounded-lg border border-border bg-background text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary/40"
            >
              <option value="" disabled>{{ t('leases.payments.clearance.reasonPlaceholder', 'Select a reason') }}</option>
              <option value="bounced">{{ t('leases.payments.clearance.reasonBounced', 'Cheque bounced (insufficient funds)') }}</option>
              <option value="duplicate">{{ t('leases.payments.clearance.reasonDuplicate', 'Recorded in duplicate') }}</option>
              <option value="wrong_amount">{{ t('leases.payments.clearance.reasonWrongAmount', 'Wrong amount recorded') }}</option>
              <option value="wrong_lease">{{ t('leases.payments.clearance.reasonWrongLease', 'Recorded on the wrong lease') }}</option>
              <option value="other">{{ t('leases.payments.clearance.reasonOther', 'Other') }}</option>
            </select>
          </div>
        </template>
        <div>
          <label class="block text-sm font-medium text-foreground mb-1.5">
            {{ t('leases.payments.clearance.notesLabel', 'Notes') }}
            <span class="text-muted-foreground text-xs font-normal">{{ t('common.optional', '(optional)') }}</span>
          </label>
          <textarea
            v-model="notes"
            rows="3"
            class="w-full px-3 py-2.5 rounded-lg border border-border bg-background text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary/40 resize-none"
            :placeholder="t('leases.payments.clearance.notesPlaceholder', 'Add any context for the audit log…')"
          />
        </div>
      </form>

      <div class="flex justify-end gap-2 px-6 py-3 border-t border-border bg-muted/30">
        <button
          type="button"
          class="px-4 py-2 rounded-lg border border-border bg-card hover:bg-muted text-sm font-medium transition-colors"
          @click="emit('close')"
        >
          {{ t('common.buttons.cancel', 'Cancel') }}
        </button>
        <button
          type="button"
          :disabled="!canSubmit"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          :class="mode === 'clear' ? 'bg-emerald-600 hover:bg-emerald-700' : 'bg-rose-600 hover:bg-rose-700'"
          @click="onSubmit"
        >
          <span v-if="isSubmitting" class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent" />
          {{ mode === 'clear'
            ? t('leases.payments.clearance.clearAction', 'Mark cleared')
            : t('leases.payments.clearance.reverseAction', 'Reverse payment') }}
        </button>
      </div>
    </div>
  </div>
</template>
