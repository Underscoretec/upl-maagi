<script setup lang="ts">
/**
 * ExpenseScheduleCreatePage — scaffold a new recurring expense template.
 *
 * The 21 canonical categories and 4 bearer types mirror the same list used
 * by ExpenseCreatePage (backend-authoritative). Keep them in sync if
 * ExpenseCategory / ExpenseBearerType ever changes.
 */
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Loader2, AlertCircle, ArrowLeft, Repeat, Info } from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import AccountPicker from '@/components/ui/AccountPicker.vue'
import PropertySearchPicker from '@/components/ui/PropertySearchPicker.vue'

import { expenseScheduleApi } from '@/services/expenseScheduleApi'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { useApiError } from '@/composables/useApiError'
import type {
  CreateExpenseScheduleRequest,
  RecurringFrequency,
} from '@/types/expenseSchedule'
import type { ExpenseCategory, ExpenseBearerType } from '@/types/expense'

const router = useRouter()
const { t } = useTranslation()

const categories: ExpenseCategory[] = [
  'maintenance',
  'repair',
  'insurance',
  'utilities',
  'hoa_fees',
  'property_tax',
  'land_tax',
  'cleaning',
  'security',
  'gardening',
  'office_rent',
  'software_subscription',
  'marketing',
  'professional_legal',
  'professional_accounting',
  'bank_fees',
  'office_supplies',
  'travel',
  'damage',
  'late_penalty',
  'other',
]

const bearerTypes: ExpenseBearerType[] = ['owner', 'renter', 'agency', 'passthrough']

const frequencies: RecurringFrequency[] = [
  'weekly',
  'biweekly',
  'monthly',
  'quarterly',
  'semiannual',
  'annually',
]

const form = ref({
  name: '',
  description: '',
  category: 'utilities' as ExpenseCategory,
  bearer_type: 'renter' as ExpenseBearerType,
  bearer_id: '',
  property_id: '',
  vendor_id: '',
  amount: null as number | null,
  currency: 'XOF',
  frequency: 'monthly' as RecurringFrequency,
  start_date: new Date().toISOString().split('T')[0] || '',
  end_date: '',
  auto_approve: false,
})

const loading = ref(false)
const { message: errorMsg, capture: captureSubmitError, clear: clearSubmitError } = useApiError()

const canSubmit = computed(
  () =>
    !loading.value &&
    !!form.value.name.trim() &&
    !!form.value.description.trim() &&
    !!form.value.amount &&
    form.value.amount > 0 &&
    !!form.value.start_date,
)

function toMinorUnits(major: number, currency: string): number {
  const zeroDigit = new Set(['XOF', 'JPY', 'KRW', 'VND', 'XAF'])
  return zeroDigit.has(currency.toUpperCase())
    ? Math.round(major)
    : Math.round(major * 100)
}

async function onSubmit() {
  if (!canSubmit.value) return
  loading.value = true
  clearSubmitError()
  try {
    const body: CreateExpenseScheduleRequest = {
      name: form.value.name.trim(),
      description: form.value.description.trim(),
      category: form.value.category,
      bearer_type: form.value.bearer_type,
      amount: {
        amount: toMinorUnits(form.value.amount ?? 0, form.value.currency),
        currency: form.value.currency.toUpperCase(),
      },
      frequency: form.value.frequency,
      start_date: form.value.start_date,
      auto_approve: form.value.auto_approve,
    }
    if (form.value.bearer_id.trim()) body.bearer_id = form.value.bearer_id.trim()
    if (form.value.property_id.trim()) body.property_id = form.value.property_id.trim()
    if (form.value.vendor_id.trim()) body.vendor_id = form.value.vendor_id.trim()
    if (form.value.end_date) body.end_date = form.value.end_date

    await expenseScheduleApi.create(body)
    toast.success(t('toasts.schedule.created', 'Schedule created'))
    router.push({ name: 'expense-schedules' })
  } catch (err) {
    captureSubmitError(err)
    toast.error(friendlyApiError(err))
  } finally {
    loading.value = false
  }
}

/** Map bearer_type → account picker type. 'passthrough' has no direct account picker. */
const bearerPickerType = computed<'owner' | 'renter' | 'agency' | ''>(() => {
  if (form.value.bearer_type === 'owner') return 'owner'
  if (form.value.bearer_type === 'renter') return 'renter'
  if (form.value.bearer_type === 'agency') return 'agency'
  return ''
})

// Clear bearer_id when the bearer type changes (agency auto-resolves inside picker).
watch(
  () => form.value.bearer_type,
  () => {
    form.value.bearer_id = ''
  },
)

const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'
const btnGhost =
  'inline-flex items-center gap-1.5 rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring'
const inputBase =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'
const labelBase = 'mb-1 block text-sm font-medium text-foreground'
</script>

<template>
  <div class="space-y-6 p-6">
    <PageHeader
      :title="t('schedules.create.title', 'New recurring schedule')"
      :subtitle="
        t(
          'schedules.create.subtitle',
          'Define the template the scheduler will use to auto-generate expenses on a cadence.',
        )
      "
      :breadcrumbs="[
        { label: t('schedules.title', 'Recurring schedules'), path: '/expense-schedules' },
        { label: t('schedules.create.title', 'New schedule'), path: '/expense-schedules/new' },
      ]"
    >
      <template #actions>
        <button
          type="button"
          :class="btnGhost"
          @click="router.push({ name: 'expense-schedules' })"
        >
          <ArrowLeft class="h-4 w-4" />
          {{ t('common.backToList', 'Back to list') }}
        </button>
      </template>
    </PageHeader>

    <form class="space-y-6" @submit.prevent="onSubmit">
      <!-- Identity -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-4">
        <div class="flex items-center gap-2 text-sm font-semibold text-foreground">
          <Repeat class="h-4 w-4 text-primary-700" />
          {{ t('schedules.create.section.identity', 'Template') }}
        </div>

        <div>
          <label :class="labelBase">
            {{ t('schedules.fields.name', 'Name') }}<span class="text-destructive">*</span>
          </label>
          <input
            v-model="form.name"
            :class="inputBase"
            required
            :placeholder="t('schedules.fields.namePlaceholder', 'e.g. Monthly water bill — 123 Main St')"
          />
        </div>

        <div>
          <label :class="labelBase">
            {{ t('schedules.fields.description', 'Description') }}<span class="text-destructive">*</span>
          </label>
          <textarea v-model="form.description" :class="inputBase + ' min-h-[80px]'" rows="3" required />
        </div>
      </section>

      <!-- Classification -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-4">
        <div class="text-sm font-semibold text-foreground">
          {{ t('schedules.create.section.classification', 'Classification') }}
        </div>

        <div class="grid gap-4 md:grid-cols-2">
          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.category', 'Category') }}<span class="text-destructive">*</span>
            </label>
            <select v-model="form.category" :class="inputBase" required>
              <option v-for="c in categories" :key="c" :value="c">
                {{ t(`expenses.categories.${c}`, c) }}
              </option>
            </select>
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.bearerType', 'Bearer type') }}<span class="text-destructive">*</span>
            </label>
            <select v-model="form.bearer_type" :class="inputBase" required>
              <option v-for="b in bearerTypes" :key="b" :value="b">
                {{ t(`expenses.bearers.${b}`, b) }}
              </option>
            </select>
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.bearer', 'Bearer (optional)') }}
            </label>
            <div
              v-if="form.bearer_type === 'passthrough'"
              class="flex items-start gap-2 rounded-md border border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground"
            >
              <Info class="mt-0.5 h-3.5 w-3.5 shrink-0" />
              <span>
                {{
                  t(
                    'schedules.fields.bearerPassthroughHint',
                    'Pass-through expenses skip a direct bearer — the agency advances payment and recoups later via the ledger.',
                  )
                }}
              </span>
            </div>
            <AccountPicker
              v-else
              v-model="form.bearer_id"
              :account-type="bearerPickerType"
            />
          </div>

          <div>
            <PropertySearchPicker v-model="form.property_id" />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.vendor', 'Vendor (optional)') }}
            </label>
            <AccountPicker v-model="form.vendor_id" account-type="vendor" />
          </div>
        </div>
      </section>

      <!-- Amount + cadence -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-4">
        <div class="text-sm font-semibold text-foreground">
          {{ t('schedules.create.section.amount', 'Amount & cadence') }}
        </div>

        <div class="grid gap-4 md:grid-cols-3">
          <div class="md:col-span-2">
            <label :class="labelBase">
              {{ t('schedules.fields.amount', 'Amount (major units)') }}<span class="text-destructive">*</span>
            </label>
            <input
              v-model.number="form.amount"
              type="number"
              min="0"
              step="0.01"
              :class="inputBase"
              required
            />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.currency', 'Currency') }}<span class="text-destructive">*</span>
            </label>
            <input v-model="form.currency" :class="inputBase" maxlength="3" required />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.frequency', 'Frequency') }}<span class="text-destructive">*</span>
            </label>
            <select v-model="form.frequency" :class="inputBase" required>
              <option v-for="f in frequencies" :key="f" :value="f">
                {{ t(`schedules.frequency.${f}`, f) }}
              </option>
            </select>
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.startDate', 'Start date') }}<span class="text-destructive">*</span>
            </label>
            <input v-model="form.start_date" type="date" :class="inputBase" required />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('schedules.fields.endDate', 'End date (optional)') }}
            </label>
            <input v-model="form.end_date" type="date" :class="inputBase" />
          </div>
        </div>

        <label class="flex items-start gap-2 rounded-md border border-border bg-muted/40 p-3 text-sm text-foreground">
          <input v-model="form.auto_approve" type="checkbox" class="mt-0.5" />
          <span>
            <strong class="font-medium">
              {{ t('schedules.fields.autoApprove', 'Auto-approve generated expenses') }}
            </strong>
            <br />
            <span class="text-xs text-muted-foreground">
              {{
                t(
                  'schedules.fields.autoApproveHint',
                  'When enabled, generated expenses skip the pending_approval state. Use only for trusted, predictable vendors.',
                )
              }}
            </span>
          </span>
        </label>
      </section>

      <div
        v-if="errorMsg"
        class="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive"
      >
        <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
        <span>{{ errorMsg }}</span>
      </div>

      <div class="flex items-center justify-end gap-3">
        <button
          type="button"
          :class="btnGhost"
          @click="router.push({ name: 'expense-schedules' })"
        >
          {{ t('common.cancel', 'Cancel') }}
        </button>
        <button type="submit" :class="btnPrimary" :disabled="!canSubmit">
          <Loader2 v-if="loading" class="h-4 w-4 animate-spin" />
          {{ t('schedules.create.submit', 'Create schedule') }}
        </button>
      </div>
    </form>
  </div>
</template>
