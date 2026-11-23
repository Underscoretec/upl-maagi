<template>
  <div class="bg-white rounded-lg border p-6">
    <h2 class="text-lg font-semibold text-gray-900 mb-6">{{ t('reports.submit.title') }}</h2>

    <!-- Catalogue loading -->
    <div v-if="catalogueLoading" class="text-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto" aria-hidden="true" />
      <p class="mt-3 text-sm text-gray-500">{{ t('common.loading') }}</p>
    </div>

    <!-- Catalogue error -->
    <div v-else-if="catalogueError" class="text-center py-8 text-red-600 text-sm">
      {{ catalogueError }}
    </div>

    <form v-else @submit.prevent="handleSubmit" novalidate>
      <!-- Report type -->
      <div class="mb-4">
        <label for="report-type" class="block text-sm font-medium text-gray-700 mb-1">
          {{ t('reports.submit.report_type') }}
          <span class="text-red-500" aria-hidden="true">*</span>
        </label>
        <select
          id="report-type"
          v-model="form.report_type"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          :aria-invalid="!!errors.report_type"
          data-testid="report-type-select"
          required
        >
          <option value="">— {{ t('reports.submit.report_type') }} —</option>
          <option
            v-for="entry in catalogue?.report_types"
            :key="entry.id"
            :value="entry.id"
          >
            {{ t(entry.display_name_key) }}
          </option>
        </select>
        <p v-if="errors.report_type" class="mt-1 text-xs text-red-600" role="alert">
          {{ errors.report_type }}
        </p>
        <p v-if="selectedEntry" class="mt-1 text-xs text-gray-500">
          {{ t(selectedEntry.description_key) }}
        </p>
      </div>

      <!-- Granularity (only when both are supported) -->
      <div v-if="selectedEntry && selectedEntry.supported_granularities.length > 1" class="mb-4">
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ t('reports.submit.granularity_label') }}
        </label>
        <div class="flex flex-wrap gap-2">
          <label
            v-for="g in selectedEntry.supported_granularities"
            :key="g"
            :class="[
              'inline-flex items-center gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
              form.granularity === g
                ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
            ]"
          >
            <input
              type="radio"
              :value="g"
              v-model="form.granularity"
              class="h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-500"
              :data-testid="`granularity-${g}`"
            />
            <span class="font-medium">{{ t(`reports.submit.granularity.${g}`) }}</span>
          </label>
        </div>
      </div>

      <!-- Format -->
      <div v-if="selectedEntry" class="mb-4">
        <label class="block text-sm font-medium text-gray-700 mb-2">
          {{ t('reports.submit.format_label') }}
          <span class="text-red-500" aria-hidden="true">*</span>
        </label>
        <div class="flex flex-wrap gap-2">
          <label
            v-for="f in selectedEntry.supported_formats"
            :key="f"
            :class="[
              'inline-flex items-center gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
              form.format === f
                ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
            ]"
          >
            <input
              type="radio"
              :value="f"
              v-model="form.format"
              class="h-4 w-4 border-gray-300 text-primary-600 focus:ring-primary-500"
              :data-testid="`format-${f}`"
            />
            <span class="font-medium">{{ t(`reports.submit.format.${f}`) }}</span>
          </label>
        </div>
      </div>

      <!-- Dynamic params: renter_balances -->
      <template v-if="form.report_type === 'renter_balances'">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-4">
          <div>
            <label for="rb-start-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('reports.submit.params.start_date') }}
            </label>
            <input
              id="rb-start-date"
              type="date"
              v-model="rbParams.start_date"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="param-start-date"
            />
          </div>
          <div>
            <label for="rb-end-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('reports.submit.params.end_date') }}
            </label>
            <input
              id="rb-end-date"
              type="date"
              v-model="rbParams.end_date"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="param-end-date"
            />
          </div>
        </div>
        <div class="mb-4">
          <label for="rb-status" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('reports.submit.params.status') }}
          </label>
          <select
            id="rb-status"
            multiple
            v-model="rbParams.status"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm h-28"
            data-testid="param-status"
          >
            <option value="pending">{{ t('reports.submit.status.pending') }}</option>
            <option value="partial">{{ t('reports.submit.status.partial') }}</option>
            <option value="paid">{{ t('reports.submit.status.paid') }}</option>
            <option value="overdue">{{ t('reports.submit.status.overdue') }}</option>
            <option value="waived">{{ t('reports.submit.status.waived') }}</option>
          </select>
        </div>
        <div class="mb-4">
          <label for="rb-min-outstanding" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('reports.submit.params.min_outstanding') }}
          </label>
          <input
            id="rb-min-outstanding"
            type="number"
            min="0"
            v-model.number="rbParams.min_outstanding"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            data-testid="param-min-outstanding"
          />
        </div>
      </template>

      <!-- Dynamic params: owner_disbursements -->
      <template v-if="form.report_type === 'owner_disbursements'">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-4">
          <div>
            <label for="od-start-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('reports.submit.params.start_date') }}
            </label>
            <input
              id="od-start-date"
              type="date"
              v-model="odParams.start_date"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="param-start-date"
            />
          </div>
          <div>
            <label for="od-end-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('reports.submit.params.end_date') }}
            </label>
            <input
              id="od-end-date"
              type="date"
              v-model="odParams.end_date"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="param-end-date"
            />
          </div>
        </div>
        <div class="mb-4">
          <label for="od-mode" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('reports.submit.params.disbursement_mode') }}
          </label>
          <select
            id="od-mode"
            v-model="odParams.mode"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            data-testid="param-mode"
          >
            <option value="all">{{ t('reports.submit.disbursement_mode.all') }}</option>
            <option value="advances_only">{{ t('reports.submit.disbursement_mode.advances_only') }}</option>
            <option value="ledger_only">{{ t('reports.submit.disbursement_mode.ledger_only') }}</option>
          </select>
        </div>
      </template>

      <!-- Dynamic params: expenses_by_bearer -->
      <template v-if="form.report_type === 'expenses_by_bearer'">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-4">
          <div>
            <label for="eb-start-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('reports.submit.params.start_date') }}
            </label>
            <input
              id="eb-start-date"
              type="date"
              v-model="ebParams.start_date"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="param-start-date"
            />
          </div>
          <div>
            <label for="eb-end-date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('reports.submit.params.end_date') }}
            </label>
            <input
              id="eb-end-date"
              type="date"
              v-model="ebParams.end_date"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              data-testid="param-end-date"
            />
          </div>
        </div>
        <div class="mb-4">
          <label for="eb-bearer-type" class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('reports.submit.params.bearer_type') }}
          </label>
          <select
            id="eb-bearer-type"
            v-model="ebParams.bearer_type"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            data-testid="param-bearer-type"
          >
            <option value="">{{ t('reports.submit.bearer_type.all') }}</option>
            <option value="owner">{{ t('reports.submit.bearer_type.owner') }}</option>
            <option value="renter">{{ t('reports.submit.bearer_type.renter') }}</option>
            <option value="agency">{{ t('reports.submit.bearer_type.agency') }}</option>
            <option value="passthrough">{{ t('reports.submit.bearer_type.passthrough') }}</option>
          </select>
        </div>
        <div class="mb-4">
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('reports.submit.params.categories') }}
          </label>
          <p class="text-xs text-gray-500 mb-2">{{ t('reports.submit.params.categories_hint') }}</p>
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
            <label
              v-for="c in expenseCategoryOptions"
              :key="c"
              class="inline-flex items-center gap-2 px-3 py-2 rounded-md border border-gray-300 cursor-pointer hover:bg-gray-50 text-sm"
              :class="ebParams.category?.includes(c) ? 'bg-primary-50 border-primary-400 text-primary-700' : 'bg-white text-gray-700'"
            >
              <input
                type="checkbox"
                :value="c"
                v-model="ebParams.category"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :data-testid="`param-category-${c}`"
              />
              <span>{{ t(`reports.submit.category.${c}`) }}</span>
            </label>
          </div>
        </div>
      </template>

      <!-- Detail-mode page size guard -->
      <div
        v-if="form.granularity === 'detail' && form.format === 'json'"
        class="mb-4 p-3 bg-amber-50 border border-amber-200 rounded-md text-sm text-amber-800"
      >
        {{ t('reports.submit.detail_pagination_notice') }}
        <label for="page-size" class="block mt-2 font-medium">{{ t('reports.submit.params.page_size') }}</label>
        <input
          id="page-size"
          type="number"
          min="1"
          max="500"
          v-model.number="detailPageSize"
          class="mt-1 block w-32 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          data-testid="param-page-size"
        />
        <p v-if="errors.page_size" class="mt-1 text-xs text-red-600" role="alert">
          {{ errors.page_size }}
        </p>
      </div>

      <!-- Validation summary -->
      <div v-if="errors.form" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-md text-sm text-red-700" role="alert">
        {{ errors.form }}
      </div>

      <!-- Submit -->
      <div class="flex justify-end">
        <button
          type="submit"
          class="inline-flex items-center gap-2 px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-md hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="submitting || !form.report_type"
          data-testid="submit-report-btn"
        >
          <span
            v-if="submitting"
            class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full"
            aria-hidden="true"
          />
          {{ t('reports.submit.submit_button') }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useReportsStore } from '@/stores/reports'
import { useToast } from '@/composables/useToast'
import type {
  ReportType,
  ReportGranularity,
  ReportFormat,
  RenterBalancesParams,
  OwnerDisbursementsParams,
  ExpensesByBearerParams,
  SubmitReportRequest,
} from '@/types/reports'

const { t } = useI18n()
const router = useRouter()
const store = useReportsStore()
const toast = useToast()

// ---------------------------------------------------------------------------
// Catalogue loading
// ---------------------------------------------------------------------------

const catalogueLoading = ref(false)
const catalogueError = ref<string | null>(null)

const catalogue = computed(() => store.catalogue)

const selectedEntry = computed(() =>
  catalogue.value?.report_types.find((e) => e.id === form.value.report_type) ?? null
)

onMounted(async () => {
  if (!catalogue.value) {
    catalogueLoading.value = true
    try {
      await store.fetchCatalogue()
    } catch {
      catalogueError.value = t('errors.generic') || 'Failed to load report catalogue'
    } finally {
      catalogueLoading.value = false
    }
  }
})

// ---------------------------------------------------------------------------
// Form state
// ---------------------------------------------------------------------------

const form = ref<{
  report_type: ReportType | ''
  granularity: ReportGranularity
  format: ReportFormat
}>({
  report_type: '',
  granularity: 'rollup',
  format: 'json',
})

// Per-type param state (kept separate so switching types doesn't clear dates)
const rbParams = ref<RenterBalancesParams>({ status: [] })
const odParams = ref<OwnerDisbursementsParams>({ mode: 'all' })
const ebParams = ref<ExpensesByBearerParams>({ category: [] })
const detailPageSize = ref(50)

// Expense categories shown in the checkbox grid. Mirrors the values stored on
// financial.expenses.category in the dev/prod data set. Empty selection on
// submit means "no category filter" — the backend skips the WHERE clause.
const expenseCategoryOptions = [
  'maintenance',
  'repair',
  'utilities',
  'office_rent',
  'office_supplies',
  'security',
  'software_subscription',
  'bank_fees',
  'cleaning',
  'property_tax',
  'tax',
  'travel',
  'professional_legal',
  'professional_accounting',
  'insurance',
  'management',
  'marketing',
  'other',
] as const

const errors = ref<Record<string, string>>({})
const submitting = ref(false)

// Reset granularity when the catalogue entry changes
watch(selectedEntry, (entry) => {
  if (entry && !entry.supported_granularities.includes(form.value.granularity)) {
    form.value.granularity = entry.supported_granularities[0]
  }
  if (entry && !entry.supported_formats.includes(form.value.format)) {
    form.value.format = entry.supported_formats[0]
  }
})

// ---------------------------------------------------------------------------
// Validation
// ---------------------------------------------------------------------------

function validate(): boolean {
  errors.value = {}

  if (!form.value.report_type) {
    errors.value.report_type = 'Please select a report type.'
    return false
  }

  // Backend rule: granularity=detail + format=json + page_size > 500 is rejected
  if (
    form.value.granularity === 'detail' &&
    form.value.format === 'json' &&
    detailPageSize.value > 500
  ) {
    errors.value.page_size = 'Page size cannot exceed 500 for detail JSON reports.'
    return false
  }

  return true
}

// ---------------------------------------------------------------------------
// Submission
// ---------------------------------------------------------------------------

function buildParams(): RenterBalancesParams | OwnerDisbursementsParams | ExpensesByBearerParams {
  switch (form.value.report_type) {
    case 'renter_balances': {
      const p: RenterBalancesParams = {}
      if (rbParams.value.start_date) p.start_date = rbParams.value.start_date
      if (rbParams.value.end_date) p.end_date = rbParams.value.end_date
      if (rbParams.value.status?.length) p.status = rbParams.value.status
      if (rbParams.value.min_outstanding) p.min_outstanding = rbParams.value.min_outstanding
      if (form.value.granularity === 'detail' && form.value.format === 'json') {
        p.page_size = detailPageSize.value
      }
      return p
    }
    case 'owner_disbursements': {
      const p: OwnerDisbursementsParams = {}
      if (odParams.value.start_date) p.start_date = odParams.value.start_date
      if (odParams.value.end_date) p.end_date = odParams.value.end_date
      if (odParams.value.mode) p.mode = odParams.value.mode
      return p
    }
    case 'expenses_by_bearer': {
      const p: ExpensesByBearerParams = {}
      if (ebParams.value.start_date) p.start_date = ebParams.value.start_date
      if (ebParams.value.end_date) p.end_date = ebParams.value.end_date
      if (ebParams.value.bearer_type) p.bearer_type = ebParams.value.bearer_type
      if (ebParams.value.category?.length) p.category = ebParams.value.category
      return p
    }
    default:
      return {}
  }
}

async function handleSubmit(): Promise<void> {
  if (!validate()) return

  submitting.value = true
  errors.value = {}

  const req: SubmitReportRequest = {
    report_type: form.value.report_type as ReportType,
    granularity: form.value.granularity,
    format: form.value.format,
    params: buildParams(),
  }

  try {
    const { job, inlined } = await store.submitJob(req)

    if (inlined) {
      // Fast path: navigate directly to the detail view
      router.push({ name: 'analytics-reports-detail', params: { id: job.job_id } })
    } else {
      toast.success(t('reports.submit.queued_toast'))
      router.push({ name: 'analytics-reports' })
    }
  } catch (err: unknown) {
    const anyErr = err as { status?: number; response?: { headers?: Record<string, string> } }
    if (anyErr?.status === 429) {
      const retryAfter = anyErr?.response?.headers?.['retry-after'] ?? '30'
      toast.error(t('reports.submit.too_many_jobs', { seconds: retryAfter }))
    } else {
      toast.error((err as Error).message ?? 'Failed to submit report')
    }
  } finally {
    submitting.value = false
  }
}
</script>
