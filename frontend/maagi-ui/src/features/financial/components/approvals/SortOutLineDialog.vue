<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
    role="dialog"
    aria-modal="true"
    :aria-label="t('paymentCenter.sortOut.title')"
    data-testid="sort-out-dialog"
    @click.self="emit('close')"
    @keydown.esc="emit('close')"
  >
    <form class="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-xl bg-white p-6 shadow-2xl" @submit.prevent="submit">
      <h2 class="text-lg font-semibold text-gray-900">{{ t('paymentCenter.sortOut.title') }}</h2>

      <!-- The line as it was imported -->
      <div class="mt-3 rounded-md bg-gray-50 p-3 text-sm" data-testid="sort-out-line">
        <p class="font-medium text-gray-900">{{ item.description || '—' }}</p>
        <p class="mt-1 text-gray-600">
          <span class="tabular-nums">{{ formatMoney(item.amount, item.currency) }}</span>
          <template v-if="item.since"> · {{ formatCalendarDate(item.since) }}</template>
          <template v-if="item.reference"> · {{ item.reference }}</template>
        </p>
        <p class="mt-1 text-amber-800" data-testid="sort-out-reason">{{ reasonText }}</p>
      </div>

      <fieldset class="mt-4">
        <legend class="text-sm font-medium text-gray-700">{{ t('paymentCenter.sortOut.question') }}</legend>
        <div class="mt-2 space-y-1.5">
          <label v-for="o in OUTCOMES" :key="o" class="flex items-start gap-2 text-sm text-gray-800">
            <input v-model="outcome" type="radio" class="mt-0.5" :value="o" :data-testid="`sort-out-outcome-${o}`">
            <span>
              {{ t(`paymentCenter.sortOut.outcome.${o}`) }}
              <span class="block text-xs text-gray-500">{{ t(`paymentCenter.sortOut.outcomeHint.${o}`) }}</span>
            </span>
          </label>
        </div>
      </fieldset>

      <div v-if="needsOwner" class="mt-4">
        <OwnerSearchPicker v-model="ownerId" input-id="sort-out-owner" :label="t('paymentCenter.sortOut.owner')" :initial-name="item.payeeName" />
      </div>

      <div v-if="isCost" class="mt-4">
        <label class="block text-sm font-medium text-gray-700" for="sort-out-category">{{ t('paymentCenter.sortOut.category') }}</label>
        <select id="sort-out-category" v-model="category" class="input mt-1 w-full" data-testid="sort-out-category">
          <option v-for="c in CATEGORIES" :key="c" :value="c">{{ t(`expenses.category.${c}`) }}</option>
        </select>
      </div>

      <div v-if="outcome === 'owner_payout'" class="mt-4">
        <label class="block text-sm font-medium text-gray-700" for="sort-out-method">{{ t('paymentCenter.sortOut.method') }}</label>
        <select id="sort-out-method" v-model="method" class="input mt-1 w-full" data-testid="sort-out-method">
          <option v-for="m in METHODS" :key="m" :value="m">{{ t(`paymentCenter.method.${m}`) }}</option>
        </select>
      </div>

      <div class="mt-4">
        <label class="block text-sm font-medium text-gray-700" for="sort-out-note">{{ t('paymentCenter.sortOut.note') }}</label>
        <textarea id="sort-out-note" v-model="note" rows="2" maxlength="1000" class="input mt-1 w-full" data-testid="sort-out-note" />
      </div>

      <p class="mt-4 text-xs text-gray-500">{{ t('paymentCenter.sortOut.final') }}</p>
      <p v-if="error" class="mt-3 rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert" data-testid="sort-out-error">{{ error }}</p>

      <div class="mt-5 flex justify-end gap-2">
        <button type="button" class="btn-secondary text-sm" data-testid="sort-out-cancel" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button type="submit" class="btn-primary text-sm" :disabled="busy" data-testid="sort-out-submit">{{ t('paymentCenter.sortOut.submit') }}</button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
/**
 * Sorts out an imported statement line from Approvals and exceptions: which owner it belongs to and
 * what it was. The line's money left trust when it was imported; this records it as an owner or
 * agency expense, an advance, or a payout to the owner, dated as the line. A line settled before
 * go-live or imported twice records nothing. The decision is final.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { PaymentException } from '@/services/paymentExceptionsApi'
import { reviewItemApi, reviewErrorCode, type ReviewOutcome, type ReviewPatch } from '@/services/reviewItemApi'
import OwnerSearchPicker from '../OwnerSearchPicker.vue'

const props = defineProps<{ item: PaymentException }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'done'): void }>()

const { t, te } = useI18n()

const OUTCOMES: ReviewOutcome[] = ['owner_cost', 'agency_cost', 'owner_advance', 'owner_payout', 'settled_before_go_live', 'duplicate']
const CATEGORIES = ['repair', 'maintenance', 'cleaning', 'security', 'gardening', 'utilities', 'insurance', 'property_tax', 'land_tax', 'hoa_fees', 'professional_legal', 'other']
const METHODS = ['mobile_money', 'bank_transfer', 'cash', 'check', 'other']

const outcome = ref<ReviewOutcome>('owner_cost')
const ownerId = ref(props.item.payeeId)
const category = ref(CATEGORIES.includes(props.item.category) ? props.item.category : 'other')
const method = ref('mobile_money')
const note = ref('')
const busy = ref(false)
const error = ref('')

const needsOwner = computed(() => ['owner_cost', 'owner_advance', 'owner_payout'].includes(outcome.value))
const isCost = computed(() => outcome.value === 'owner_cost' || outcome.value === 'agency_cost')
const reasonText = computed(() => {
  const key = `paymentCenter.sortOut.reason.${props.item.detail}`
  return te(key) ? t(key) : t('paymentCenter.sortOut.reason.other')
})

function errorMessage(err: unknown): string {
  const key = `paymentCenter.sortOut.errors.${reviewErrorCode(err) ?? ''}`
  return te(key) ? t(key) : t('paymentCenter.sortOut.errors.generic')
}

async function submit(): Promise<void> {
  error.value = ''
  if (needsOwner.value && !ownerId.value) {
    error.value = t('paymentCenter.sortOut.errors.review_owner_required')
    return
  }
  const body: ReviewPatch = { action: 'decide', outcome: outcome.value, note: note.value.trim() || undefined }
  if (needsOwner.value) body.owner_id = ownerId.value
  if (isCost.value) body.category = category.value
  if (outcome.value === 'owner_payout') body.method = method.value
  busy.value = true
  try {
    await reviewItemApi.patch(props.item.entityId, body)
    emit('done')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    busy.value = false
  }
}
</script>
