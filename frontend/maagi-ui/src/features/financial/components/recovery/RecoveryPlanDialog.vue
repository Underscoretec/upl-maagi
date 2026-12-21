<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      role="dialog"
      aria-modal="true"
      :aria-label="t('paymentCenter.recovery.create.title')"
      data-testid="recovery-plan-dialog"
      @click.self="close"
      @keydown.esc="close"
    >
      <form class="flex max-h-full w-full max-w-xl flex-col rounded-lg bg-white shadow-xl" @submit.prevent="submit">
        <div class="border-b border-gray-100 px-6 py-4">
          <h3 class="text-base font-semibold text-gray-900">{{ t('paymentCenter.recovery.create.title') }}</h3>
          <p class="mt-1 text-sm text-gray-600">
            {{ t('paymentCenter.recovery.create.subtitle', { name: ownerName, owed: money(owed) }) }}
          </p>
        </div>

        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div>
              <label for="rp-total" class="mb-1 block text-sm text-gray-700">{{ t('paymentCenter.recovery.create.total') }}</label>
              <input id="rp-total" v-model.number="spread" type="number" min="0" :max="owed" step="any" class="input" data-testid="recovery-total" @input="rebuild">
            </div>
            <div>
              <label for="rp-count" class="mb-1 block text-sm text-gray-700">{{ t('paymentCenter.recovery.create.count') }}</label>
              <input id="rp-count" v-model.number="count" type="number" min="1" max="120" class="input" data-testid="recovery-count" @input="rebuild">
            </div>
            <div>
              <label for="rp-every" class="mb-1 block text-sm text-gray-700">{{ t('paymentCenter.recovery.create.every') }}</label>
              <select id="rp-every" v-model.number="everyMonths" class="input" data-testid="recovery-every" @change="rebuild">
                <option :value="1">{{ t('paymentCenter.recovery.create.monthly') }}</option>
                <option :value="3">{{ t('paymentCenter.recovery.create.quarterly') }}</option>
              </select>
            </div>
          </div>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div>
              <label for="rp-first" class="mb-1 block text-sm text-gray-700">{{ t('paymentCenter.recovery.create.firstDue') }}</label>
              <input id="rp-first" v-model="firstDue" type="date" :min="today" class="input" data-testid="recovery-first" @input="rebuild">
            </div>
            <div class="sm:col-span-2">
              <label for="rp-ref" class="mb-1 block text-sm text-gray-700">{{ t('paymentCenter.recovery.create.agreementRef') }}</label>
              <input id="rp-ref" v-model="agreementRef" type="text" maxlength="120" :placeholder="t('paymentCenter.recovery.create.agreementRefPlaceholder')" class="input" data-testid="recovery-ref">
            </div>
          </div>
          <p v-if="spread < owed && spread > 0" class="text-xs text-gray-500" data-testid="recovery-rest-due">
            {{ t('paymentCenter.recovery.create.restDueNow', { amount: money(owed - spread) }) }}
          </p>

          <fieldset>
            <div class="flex items-center justify-between">
              <legend class="text-sm font-medium text-gray-900">{{ t('paymentCenter.recovery.create.schedule') }}</legend>
              <button v-if="edited" type="button" class="text-xs font-medium text-primary-700 hover:underline" data-testid="recovery-respread" @click="edited = false; rebuild()">
                {{ t('paymentCenter.recovery.create.spreadEvenly') }}
              </button>
            </div>
            <p class="text-xs text-gray-500">{{ t('paymentCenter.recovery.create.scheduleHint') }}</p>
            <div class="mt-2 overflow-x-auto rounded-md border border-gray-200">
              <table class="w-full text-sm">
                <thead class="bg-gray-50 text-xs uppercase tracking-wide text-gray-500">
                  <tr>
                    <th class="px-3 py-2 text-left font-medium">#</th>
                    <th class="px-3 py-2 text-left font-medium">{{ t('paymentCenter.recovery.dueOn') }}</th>
                    <th class="px-3 py-2 text-right font-medium">{{ t('paymentCenter.recovery.amount') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100">
                  <tr v-for="(row, i) in rows" :key="i">
                    <td class="px-3 py-1.5 text-gray-500 tabular-nums">{{ i + 1 }}</td>
                    <td class="px-3 py-1.5">
                      <input :id="`rp-due-${i}`" v-model="row.dueOn" type="date" :min="today" class="input py-1" :aria-label="t('paymentCenter.recovery.dueOn')" :data-testid="`recovery-due-${i}`" @input="edited = true">
                    </td>
                    <td class="px-3 py-1.5">
                      <input :id="`rp-amount-${i}`" v-model.number="row.amount" type="number" min="0" step="any" class="input py-1 text-right tabular-nums" :aria-label="t('paymentCenter.recovery.amount')" :data-testid="`recovery-amount-${i}`" @input="edited = true">
                    </td>
                  </tr>
                </tbody>
                <tfoot class="bg-gray-50">
                  <tr>
                    <td colspan="2" class="px-3 py-2 text-sm font-medium text-gray-700">{{ t('paymentCenter.recovery.create.scheduleTotal') }}</td>
                    <td class="px-3 py-2 text-right text-sm font-semibold tabular-nums" :class="problem ? 'text-red-700' : 'text-gray-900'" data-testid="recovery-sum">{{ money(sum) }}</td>
                  </tr>
                </tfoot>
              </table>
            </div>
          </fieldset>

          <div>
            <label for="rp-notes" class="mb-1 block text-sm text-gray-700">{{ t('paymentCenter.recovery.create.notes') }}</label>
            <textarea id="rp-notes" v-model="notes" rows="2" maxlength="1000" class="input" data-testid="recovery-notes" />
          </div>
          <p class="text-xs text-gray-500">{{ t('paymentCenter.recovery.create.approvalHint') }}</p>
          <p v-if="problem" class="text-sm text-red-700" role="alert" data-testid="recovery-problem">{{ problem }}</p>
          <p v-if="error" class="text-sm text-red-700" role="alert" data-testid="recovery-error">{{ error }}</p>
        </div>

        <div class="flex justify-end gap-2 border-t border-gray-100 px-6 py-3">
          <button type="button" class="btn-secondary text-sm" @click="close">{{ t('common.cancel') }}</button>
          <button type="submit" class="btn-primary text-sm" :disabled="!!problem || busy" data-testid="recovery-submit">
            {{ t('paymentCenter.recovery.create.submit') }}
          </button>
        </div>
      </form>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { recoveryPlansApi, recoveryPlanErrorCode, type RecoveryPlan } from '@/services/recoveryPlansApi'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { recoveryPlanError } from './recoveryPlanErrors'

/**
 * Sets up a recovery plan for an owner who owes the agency: the instalments of the agreement. The
 * schedule is spread evenly from a count, a first due date and a frequency; each row can then be
 * changed to match the agreement. The plan waits for the agency owner.
 */
const props = defineProps<{
  modelValue: boolean
  ownerId: string
  ownerName: string
  /** What the owner owes now, display units. */
  owed: number
  currency: string
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'created', plan: RecoveryPlan): void
}>()
const { t, te } = useI18n()

interface Row { dueOn: string; amount: number }

const today = isoDay(new Date())
const spread = ref(0)
const count = ref(6)
const everyMonths = ref(1)
const firstDue = ref('')
const agreementRef = ref('')
const notes = ref('')
const rows = ref<Row[]>([])
const edited = ref(false)
const busy = ref(false)
const error = ref('')

function isoDay(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** The same day n months later (the last day of the month when it is shorter). */
function addMonths(iso: string, n: number): string {
  const [y, m, d] = iso.split('-').map(Number)
  const last = new Date(y, m - 1 + n + 1, 0).getDate()
  return isoDay(new Date(y, m - 1 + n, Math.min(d, last)))
}

/** Spreads the amount evenly in minor units; the last instalment takes the rounding. */
function rebuild(): void {
  if (edited.value) return
  const n = Math.max(1, Math.min(120, Math.floor(count.value || 1)))
  const minor = toMinorUnits(Math.max(0, spread.value || 0), props.currency)
  const each = Math.floor(minor / n)
  const start = firstDue.value || addMonths(today, 1)
  rows.value = Array.from({ length: n }, (_, i) => ({
    dueOn: addMonths(start, i * everyMonths.value),
    amount: fromMinorUnits(i === n - 1 ? minor - each * (n - 1) : each, props.currency),
  }))
}

watch(() => props.modelValue, isOpen => {
  if (!isOpen) return
  spread.value = props.owed
  count.value = 6
  everyMonths.value = 1
  firstDue.value = addMonths(today, 1)
  agreementRef.value = ''
  notes.value = ''
  edited.value = false
  error.value = ''
  rebuild()
}, { immediate: true })

const sum = computed(() => fromMinorUnits(rows.value.reduce((s, r) => s + toMinorUnits(r.amount || 0, props.currency), 0), props.currency))

const problem = computed(() => {
  if (!rows.value.length || rows.value.some(r => !r.dueOn || !(r.amount > 0))) return t('paymentCenter.recovery.problems.incomplete')
  if (rows.value.some(r => r.dueOn < today)) return t('paymentCenter.recovery.problems.past')
  if (rows.value.some((r, i) => i > 0 && r.dueOn <= rows.value[i - 1].dueOn)) return t('paymentCenter.recovery.problems.order')
  if (sum.value > props.owed) return t('paymentCenter.recovery.problems.exceeds', { owed: money(props.owed) })
  return ''
})

function money(amount: number): string {
  return formatMoney(amount, props.currency)
}

function close(): void {
  emit('update:modelValue', false)
}

async function submit(): Promise<void> {
  if (problem.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    const plan = await recoveryPlansApi.create({
      ownerId: props.ownerId,
      currency: props.currency,
      agreementRef: agreementRef.value,
      notes: notes.value,
      instalments: rows.value.map(r => ({ dueOn: r.dueOn, amount: r.amount })),
    })
    emit('created', plan)
    close()
  } catch (err) {
    error.value = recoveryPlanError(t, te, recoveryPlanErrorCode(err))
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.input {
  @apply block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500;
}
</style>
