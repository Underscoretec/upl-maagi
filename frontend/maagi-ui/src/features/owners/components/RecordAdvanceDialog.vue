<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
    role="dialog"
    aria-modal="true"
    :aria-label="t('owner.advances.record.title')"
    data-testid="record-advance-dialog"
  >
    <div class="bg-white rounded-lg shadow-xl w-full max-w-xl max-h-[90vh] overflow-y-auto p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-4">{{ t('owner.advances.record.title') }}</h2>

      <form class="space-y-4" @submit.prevent="submit">
        <!-- Requested amount -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-requested">
            {{ t('owner.advances.record.requestedAmount') }}
          </label>
          <div class="flex gap-2 items-center">
            <input
              id="adv-requested"
              v-model.number="requestedAmount"
              type="number"
              min="1"
              step="any"
              class="input flex-1"
              data-testid="advance-requested-amount"
            />
            <span class="text-sm text-gray-500">{{ currency }}</span>
          </div>
        </div>

        <!-- Funds check -->
        <div v-if="checking || check || checkError" class="rounded-md border border-gray-200 bg-gray-50 p-3 text-sm" data-testid="funds-check">
          <p v-if="checking" class="text-gray-500">{{ t('owner.advances.record.checking') }}</p>
          <p v-else-if="checkError" class="text-red-700" role="alert">{{ checkError }}</p>
          <template v-else-if="check">
            <dl class="space-y-1">
              <div class="flex justify-between">
                <dt class="text-gray-600">{{ t('owner.advances.record.fundsInReserve') }}</dt>
                <dd class="font-medium" data-testid="check-reserve">{{ money(check.reserve) }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-gray-600">{{ t('owner.advances.record.paidFromReserve') }}</dt>
                <dd class="font-medium" data-testid="check-from-reserve">{{ money(check.from_reserve) }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-gray-600">{{ t('owner.advances.record.toAdvance') }}</dt>
                <dd class="font-semibold" data-testid="check-to-advance">{{ money(check.to_advance) }}</dd>
              </div>
            </dl>
            <p v-if="noAdvanceNeeded" class="mt-2 text-green-800" data-testid="no-advance-needed">
              {{ t('owner.advances.record.noAdvanceNeeded') }}
            </p>
            <p v-else-if="check.from_reserve.amount_major > 0" class="mt-2 text-gray-600">
              {{ t('owner.advances.record.partialNote') }}
            </p>
          </template>
        </div>

        <!-- Amount to advance -->
        <div v-if="check && !noAdvanceNeeded">
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-amount">
            {{ t('owner.advances.record.advanceAmount') }}
          </label>
          <div class="flex gap-2 items-center">
            <input
              id="adv-amount"
              v-model.number="advanceAmount"
              type="number"
              min="1"
              step="any"
              class="input flex-1"
              data-testid="advance-amount"
            />
            <span class="text-sm text-gray-500">{{ currency }}</span>
          </div>
        </div>

        <!-- Reason -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-reason">
            {{ t('owner.advances.record.reason') }}
          </label>
          <textarea
            id="adv-reason"
            v-model="reason"
            rows="3"
            maxlength="1000"
            class="input w-full"
            :placeholder="t('owner.advances.record.reasonPlaceholder')"
            data-testid="advance-reason"
          ></textarea>
        </div>

        <!-- Funding source -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-funding">
            {{ t('owner.advances.record.fundingSource') }}
          </label>
          <select id="adv-funding" v-model="fundingSource" class="input w-full" data-testid="advance-funding">
            <option value="agency_funds">{{ t('owner.advances.fundingSource.agency_funds') }}</option>
            <option value="trust">{{ t('owner.advances.fundingSource.trust') }}</option>
          </select>
        </div>

        <!-- Recovery start -->
        <fieldset>
          <legend class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('owner.advances.record.recoveryStart') }}
          </legend>
          <div class="flex flex-wrap items-center gap-4">
            <label class="inline-flex items-center gap-2 text-sm">
              <input v-model="recoveryChoice" type="radio" value="next" data-testid="recovery-next" />
              {{ t('owner.advances.recovery.nextSettlement') }}
            </label>
            <label class="inline-flex items-center gap-2 text-sm">
              <input v-model="recoveryChoice" type="radio" value="month" data-testid="recovery-month-choice" />
              {{ t('owner.advances.record.fromMonth') }}
            </label>
            <input
              v-if="recoveryChoice === 'month'"
              v-model="recoveryMonth"
              type="month"
              class="input"
              :aria-label="t('owner.advances.record.recoveryStart')"
              data-testid="recovery-month"
            />
          </div>
        </fieldset>

        <!-- Agreement note -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-agreement">
            {{ t('owner.advances.record.agreementNote') }}
          </label>
          <textarea
            id="adv-agreement"
            v-model="agreementNote"
            rows="2"
            class="input w-full"
            :placeholder="t('owner.advances.record.agreementNotePlaceholder')"
            data-testid="advance-agreement"
          ></textarea>
        </div>

        <!-- Recoupment -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-mode">
            {{ t('owner.advances.record.recoupmentMode') }}
          </label>
          <select id="adv-mode" v-model="recoupmentMode" class="input w-full" data-testid="advance-mode">
            <option value="full">{{ t('owner.advances.recoupmentModes.full') }}</option>
            <option value="percentage">{{ t('owner.advances.recoupmentModes.percentage') }}</option>
            <option value="fixed_amount">{{ t('owner.advances.recoupmentModes.fixed_amount') }}</option>
          </select>
        </div>
        <div v-if="recoupmentMode === 'percentage'">
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-rate">
            {{ t('owner.advances.record.rate') }}
          </label>
          <input id="adv-rate" v-model.number="recoupmentRate" type="number" min="1" max="100" class="input w-full" data-testid="advance-rate" />
        </div>
        <div v-if="recoupmentMode === 'fixed_amount'">
          <label class="block text-sm font-medium text-gray-700 mb-1" for="adv-fixed">
            {{ t('owner.advances.record.fixedAmount') }}
          </label>
          <input id="adv-fixed" v-model.number="recoupmentFixed" type="number" min="1" step="any" class="input w-full" data-testid="advance-fixed" />
        </div>

        <p v-if="formError" class="p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm" role="alert" data-testid="advance-form-error">
          {{ formError }}
        </p>

        <div class="flex justify-end gap-3 pt-2">
          <button type="button" class="btn-outline text-sm" :disabled="submitting" @click="emit('close')">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" class="btn-primary text-sm" :disabled="!canSubmit || submitting" data-testid="advance-submit">
            {{ t('owner.advances.record.submit') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import {
  ownerAdvanceApi,
  type AdvanceFundingSource,
  type CreateAdvancePayload,
  type FundsCheck,
  type MoneyResponse,
  type OwnerAdvance,
  type RecoupmentMode,
} from '@/services/ownerAdvanceApi'
import { advanceErrorMessage } from '@/features/owners/utils/advanceErrors'

const props = withDefaults(defineProps<{
  ownerId: string
  currency?: string
  debounceMs?: number
}>(), { currency: undefined, debounceMs: 400 })

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created', advance: OwnerAdvance): void
}>()

const { t, te } = useI18n()
const currency = computed(() => props.currency ?? getDefaultCurrency())

const requestedAmount = ref<number | null>(null)
const advanceAmount = ref<number | null>(null)
const check = ref<FundsCheck | null>(null)
const checking = ref(false)
const checkError = ref('')
const reason = ref('')
const fundingSource = ref<AdvanceFundingSource>('agency_funds')
const recoveryChoice = ref<'next' | 'month'>('next')
const recoveryMonth = ref('')
const agreementNote = ref('')
const recoupmentMode = ref<RecoupmentMode>('full')
const recoupmentRate = ref<number | null>(null)
const recoupmentFixed = ref<number | null>(null)
const submitting = ref(false)
const formError = ref('')

const noAdvanceNeeded = computed(() => !!check.value && check.value.to_advance.amount_major <= 0)
const canSubmit = computed(() => !!check.value && !noAdvanceNeeded.value && !checking.value)

function money(m: MoneyResponse | null | undefined): string {
  return m ? formatMoney(m.amount_major, m.currency) : '-'
}

let timer: ReturnType<typeof setTimeout> | null = null
let seq = 0

async function runCheck(amount: number) {
  const mySeq = ++seq
  checking.value = true
  checkError.value = ''
  try {
    const result = await ownerAdvanceApi.fundsCheck(props.ownerId, amount, currency.value)
    if (mySeq !== seq) return
    check.value = result
    // The advance is only the part the reserve cannot cover; the user may adjust it.
    advanceAmount.value = result ? result.to_advance.amount_major : null
  } catch (err) {
    if (mySeq !== seq) return
    check.value = null
    advanceAmount.value = null
    checkError.value = advanceErrorMessage(t, te, err)
  } finally {
    if (mySeq === seq) checking.value = false
  }
}

watch(requestedAmount, (value) => {
  if (timer) clearTimeout(timer)
  seq++
  check.value = null
  checkError.value = ''
  advanceAmount.value = null
  if (!value || value <= 0) {
    checking.value = false
    return
  }
  checking.value = true
  timer = setTimeout(() => runCheck(value), props.debounceMs)
})

onBeforeUnmount(() => {
  if (timer) clearTimeout(timer)
  seq++
})

async function submit() {
  formError.value = ''
  if (!advanceAmount.value || advanceAmount.value <= 0) {
    formError.value = t('owner.advances.errors.invalid_principal')
    return
  }
  if (reason.value.trim().length < 20) {
    formError.value = t('owner.advances.errors.reason_too_short')
    return
  }
  if (recoveryChoice.value === 'month' && !/^\d{4}-(0[1-9]|1[0-2])$/.test(recoveryMonth.value)) {
    formError.value = t('owner.advances.errors.invalid_recovery_start')
    return
  }
  const cur = currency.value
  const payload: CreateAdvancePayload = {
    principal_amount: { amount: advanceAmount.value, currency: cur },
    recoupment_mode: recoupmentMode.value,
    reason: reason.value.trim(),
    funding_source: fundingSource.value,
    recovery_start: recoveryChoice.value === 'month' ? recoveryMonth.value : '',
    agreement_note: agreementNote.value.trim(),
  }
  if (recoupmentMode.value === 'percentage') {
    if (!recoupmentRate.value || recoupmentRate.value < 1 || recoupmentRate.value > 100) {
      formError.value = t('owner.advances.errors.invalid_rate')
      return
    }
    payload.recoupment_rate = recoupmentRate.value
  }
  if (recoupmentMode.value === 'fixed_amount') {
    if (!recoupmentFixed.value || recoupmentFixed.value <= 0) {
      formError.value = t('owner.advances.errors.invalid_fixed')
      return
    }
    payload.recoupment_fixed = { amount: recoupmentFixed.value, currency: cur }
  }
  submitting.value = true
  try {
    const created = await ownerAdvanceApi.create(props.ownerId, payload)
    emit('created', created)
  } catch (err) {
    formError.value = advanceErrorMessage(t, te, err)
  } finally {
    submitting.value = false
  }
}
</script>
