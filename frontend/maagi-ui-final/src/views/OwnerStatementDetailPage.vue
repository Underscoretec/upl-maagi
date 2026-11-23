<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { ownerApi } from '@/services/ownerApi'
import { propertyApi } from '@/services/propertyApi'
import { documentApi } from '@/services/documentApi'
import PageHeader from '@/components/ui/PageHeader.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import Icon from '@/components/ui/Icon.vue'
import type { Property } from '@/types'
import { useToast } from '@/composables/useToast'
import {
  Receipt,
  TrendingUp,
  TrendingDown,
  FileText,
  Plus,
  CheckCircle,
  XCircle,
  Send,
  Download,
  Calendar,
  ArrowLeft,
  AlertCircle,
  ThumbsUp,
  X,
  Eye,
} from 'lucide-vue-next'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const toast = useToast()

// State
const owner = ref<any>(null)
const statement = ref<any>(null)
const properties = ref<Property[]>([])
const incomeEntries = ref<any[]>([])
const expenseEntries = ref<any[]>([])
const adjustmentEntries = ref<any[]>([])
const isLoading = ref(true)
const activeTab = ref<'income' | 'expenses' | 'adjustments'>('income')
const showAddIncomeModal = ref(false)
const showAddAdjustmentModal = ref(false)
const approvingId = ref<string | null>(null)
const isDownloading = ref(false)
const showPdfViewer = ref(false)
const pdfViewerUrl = ref('')

// Form data for adding entries
const incomeForm = ref({
  property_id: '',
  amount: '',
  description: '',
  payment_date: new Date().toISOString().split('T')[0],
  reference: '',
})

const adjustmentForm = ref({
  adjustment_type: 'credit' as 'credit' | 'debit',
  amount: '',
  description: '',
  adjustment_date: new Date().toISOString().split('T')[0],
  reference: '',
})

// Computed properties for DatePicker v-model compatibility
const incomePaymentDate = computed({
  get(): string {
    const date = incomeForm.value.payment_date
    return (date ?? new Date().toISOString().split('T')[0]) as string
  },
  set(value: string) {
    incomeForm.value.payment_date = value
  },
})

const adjustmentDate = computed({
  get(): string {
    const date = adjustmentForm.value.adjustment_date
    return (date ?? new Date().toISOString().split('T')[0]) as string
  },
  set(value: string) {
    adjustmentForm.value.adjustment_date = value
  },
})

// Computed
const ownerName = computed(() => {
  if (!owner.value) return ''
  if (owner.value.owner_type === 'company' && owner.value.company_name) {
    return owner.value.company_name
  }
  return `${owner.value.first_name} ${owner.value.last_name}`
})

// Normalize amount/currency to support both the legacy flat shape (amount: number)
// and the new expense-module shape (amount: { amount, currency }) returned by the
// ledger-sourced statement endpoint. See docs/architecture/expense-module-architecture.md.
function entryAmount(entry: any): number {
  if (entry == null) return 0
  const raw = entry.amount
  if (typeof raw === 'number') return raw
  if (raw && typeof raw.amount === 'number') return raw.amount
  return 0
}

function entryCurrency(entry: any): string {
  return entry?.amount?.currency || entry?.currency || 'XOF'
}

function entryDate(entry: any): string | undefined {
  return (
    entry?.expense_date ||
    entry?.incurred_date ||
    entry?.payment_date ||
    entry?.adjustment_date ||
    entry?.posted_at ||
    entry?.recorded_at ||
    entry?.created_at
  )
}

function entryVendor(entry: any): string {
  return entry?.vendor || entry?.vendor_name || entry?.vendor_display_name || ''
}

function entryCategory(entry: any): string {
  const raw = entry?.category
  if (!raw) return ''
  const key = `expenses.categories.${raw}`
  const label = t(key, raw as string)
  return typeof label === 'string' ? label : String(raw)
}

function entryStatus(entry: any): string | undefined {
  return entry?.approval_status ?? entry?.status
}

const totalIncome = computed(() => {
  return incomeEntries.value.reduce((sum, entry) => sum + entryAmount(entry), 0)
})

const totalExpenses = computed(() => {
  return expenseEntries.value.reduce((sum, entry) => sum + entryAmount(entry), 0)
})

const totalAdjustments = computed(() => {
  return adjustmentEntries.value.reduce((sum, entry) => {
    const amount = entryAmount(entry)
    return entry.adjustment_type === 'credit' ? sum + amount : sum - amount
  }, 0)
})

const netAmount = computed(() => {
  return totalIncome.value - totalExpenses.value + totalAdjustments.value
})

const breadcrumbItems = computed(() => [
  { label: t('owners.title', 'Property Owners'), path: '/owner-management' },
  { label: ownerName.value, path: `/owner-management/${route.params.ownerId}` },
  { label: t('owners.financial.title', 'Financial'), path: `/owner-management/${route.params.ownerId}/financial` },
  { label: t('owners.statement.details', 'Statement Details') },
])

/**
 * Localized statement header label. Defined in script (not inline in template)
 * because the i18n default value contains `{{number}}` — a literal
 * Handlebars-style interpolation token — and Vue's template parser chokes on
 * `{{ }}` nested inside `{{ }}` (sees an unterminated string).
 */
const statementHeaderLabel = computed(() =>
  t('owners.statement.detailTitle', {
    number: statement.value?.statement_number || `#${(statement.value?.id || '').slice(0, 8)}`,
    defaultValue: 'Statement {{number}}',
  }),
)
const statementPeriodLabel = computed(() =>
  t('owners.statement.periodLabel', {
    from: formatDate(statement.value?.period?.start_date),
    to: formatDate(statement.value?.period?.end_date),
    defaultValue: 'Period: {{from}} → {{to}}',
  }),
)

// Methods
const loadStatement = async () => {
  isLoading.value = true
  try {
    const ownerId = route.params.ownerId as string
    const statementId = route.params.statementId as string

    const [ownerResponse, statementResponse, propertiesResponse] = await Promise.allSettled([
      ownerApi.getOwnerById(ownerId),
      ownerApi.getStatement(ownerId, statementId),
      propertyApi.getPropertiesByOwner(ownerId),
    ])

    if (ownerResponse.status === 'fulfilled') {
      owner.value = ownerResponse.value
    }
    if (statementResponse.status === 'fulfilled') {
      statement.value = statementResponse.value
      // Extract line items from statement
      incomeEntries.value = statement.value.rental_income || []
      expenseEntries.value = statement.value.expenses || []
      adjustmentEntries.value = statement.value.adjustments || []
    }
    if (propertiesResponse.status === 'fulfilled') {
      properties.value = propertiesResponse.value.data.properties || []
    }
  } catch (error) {
    console.error('Failed to load statement:', error)
  } finally {
    isLoading.value = false
  }
}

const formatDate = (dateString?: string | null) => {
  // Defensive: backend nests period dates under `statement.period`, and older
  // code paths sometimes pass an empty string. Return an em-dash instead of
  // rendering literal "Invalid Date" on screen.
  if (!dateString) return '—'
  const d = new Date(dateString)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

const formatPrice = (amount: number, currency: string = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    draft: 'bg-muted text-muted-foreground',
    generated: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    sent: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    paid: 'bg-primary/10 text-primary',
    overdue: 'bg-destructive/10 text-destructive',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.draft
}

const sendStatement = async () => {
  if (!owner.value || !statement.value) return
  try {
    await ownerApi.sendStatement(owner.value.id, statement.value.id)
    toast.success(t('owners.statement.sentSuccess', 'Statement sent successfully'))
  } catch (error) {
    console.error('Failed to send statement:', error)
    toast.error(t('owners.statement.sentError', 'Failed to send statement'))
  }
}

const getStatementDocumentId = (): string | null => {
  const docPath = statement.value?.document_path || ''
  const match = docPath.match(/documents\/([^/]+)/)
  return match?.[1] || null
}

const viewStatementPdf = async () => {
  if (!statement.value) return
  isDownloading.value = true
  try {
    const documentId = getStatementDocumentId()
    if (!documentId) {
      toast.error(t('owners.statement.noPdf', 'No PDF available for this statement yet'))
      return
    }

    // Fetch PDF as blob so we bypass S3 Content-Disposition: attachment headers.
    // `documentApi.downloadDocument()` triggers a browser save; for the
    // inline viewer we want the raw blob, so call the endpoint directly.
    const resp = await fetch(`/api/v1/documents/${documentId}/download`, {
      credentials: 'include',
    })
    if (!resp.ok) throw new Error(`Document download failed: ${resp.status}`)
    const blob = await resp.blob()
    // Revoke any previous object URL to avoid memory leaks
    if (pdfViewerUrl.value) URL.revokeObjectURL(pdfViewerUrl.value)
    pdfViewerUrl.value = URL.createObjectURL(blob)
    showPdfViewer.value = true
  } catch (err) {
    console.error('Failed to open statement PDF:', err)
    toast.error(t('owners.statement.pdfError', 'Failed to load statement PDF'))
  } finally {
    isDownloading.value = false
  }
}

const downloadFromViewer = () => {
  if (!pdfViewerUrl.value) return
  const a = window.document.createElement('a')
  a.href = pdfViewerUrl.value
  a.download = `statement-${statement.value?.statement_number || statement.value?.id || 'download'}.pdf`
  window.document.body.appendChild(a)
  a.click()
  window.document.body.removeChild(a)
}

const addIncome = async () => {
  if (!owner.value || !statement.value) return

  try {
    await ownerApi.recordRentalIncome(owner.value.id, statement.value.id, {
      property_id: incomeForm.value.property_id,
      amount: parseFloat(incomeForm.value.amount),
      description: incomeForm.value.description,
      payment_date: incomeForm.value.payment_date,
      reference: incomeForm.value.reference,
    })
    await loadStatement()
    showAddIncomeModal.value = false
    incomeForm.value = {
      property_id: '',
      amount: '',
      description: '',
      payment_date: new Date().toISOString().split('T')[0],
      reference: '',
    }
    toast.success(t('owners.statement.incomeAdded', 'Rental income added successfully'))
  } catch (error) {
    console.error('Failed to add rental income:', error)
    toast.error(t('owners.statement.incomeAddError', 'Failed to add rental income'))
  }
}

const isExpensePending = (entry: any) => {
  const status = entry.approval_status ?? entry.status
  const requiresApproval = entry.requires_approval !== false
  return requiresApproval && (status === 'pending' || status === undefined)
}

// Route the statement "Add Expense" CTA to the new expense module, pre-filling the
// owner so bearer_type defaults to `owner`. The ledger is read-only — the legacy
// per-statement recordExpense endpoint is deprecated in favor of this flow.
const goToRecordExpenseForOwner = () => {
  if (!owner.value) return
  router.push({
    name: 'expense-create',
    query: { owner_id: owner.value.id as string },
  })
}

const isAdjustmentPending = (entry: any) => {
  const status = entry.approval_status ?? entry.status
  const requiresApproval = entry.requires_approval !== false
  return requiresApproval && (status === 'pending' || status === undefined)
}

const handleApproveExpense = async (entry: any) => {
  if (!owner.value || !statement.value || approvingId.value) return
  approvingId.value = entry.id
  try {
    await ownerApi.approveExpense(entry.id)
    await loadStatement()
    toast.success(t('owners.statement.expenseApproved') || 'Expense approved')
  } catch (error: any) {
    const msg = error?.response?.data?.message ?? error?.message ?? 'Failed to approve expense'
    toast.error(msg)
  } finally {
    approvingId.value = null
  }
}

const handleApproveAdjustment = async (entry: any) => {
  if (!owner.value || !statement.value || approvingId.value) return
  approvingId.value = entry.id
  try {
    await ownerApi.approveAdjustment(entry.id)
    await loadStatement()
    toast.success(t('owners.statement.adjustmentApproved') || 'Adjustment approved')
  } catch (error: any) {
    const msg = error?.response?.data?.message ?? error?.message ?? 'Failed to approve adjustment'
    toast.error(msg)
  } finally {
    approvingId.value = null
  }
}

const addAdjustment = async () => {
  if (!owner.value || !statement.value) return

  try {
    await ownerApi.recordAdjustment(owner.value.id, statement.value.id, {
      adjustment_type: adjustmentForm.value.adjustment_type,
      amount: parseFloat(adjustmentForm.value.amount),
      description: adjustmentForm.value.description,
      adjustment_date: adjustmentForm.value.adjustment_date,
      reference: adjustmentForm.value.reference,
    })
    await loadStatement()
    showAddAdjustmentModal.value = false
    adjustmentForm.value = {
      adjustment_type: 'credit',
      amount: '',
      description: '',
      adjustment_date: new Date().toISOString().split('T')[0],
      reference: '',
    }
    toast.success(t('owners.statement.adjustmentAdded', 'Adjustment added successfully'))
  } catch (error) {
    console.error('Failed to add adjustment:', error)
    toast.error(t('owners.statement.adjustmentAddError', 'Failed to add adjustment'))
  }
}

const goBack = () => {
  router.push(`/owner-management/${route.params.ownerId}/financial`)
}

// Backend renders the PDF asynchronously after `POST /owners/:id/statements`,
// so on first load `statement.document_path` is often empty. Poll the
// statement until the path populates (or 30s timeout). Stops as soon as the
// PDF is ready so the download / preview button activates without a refresh.
let pdfPollHandle: ReturnType<typeof setInterval> | null = null
function stopPdfPolling() {
  if (pdfPollHandle) {
    clearInterval(pdfPollHandle)
    pdfPollHandle = null
  }
}
async function pollStatementForPdf() {
  const ownerId = route.params.ownerId as string
  const statementId = route.params.statementId as string
  if (!ownerId || !statementId) return
  let attempts = 0
  const MAX_ATTEMPTS = 20  // 20 × 1.5s = 30s window
  stopPdfPolling()
  pdfPollHandle = setInterval(async () => {
    attempts++
    if (attempts > MAX_ATTEMPTS) {
      stopPdfPolling()
      return
    }
    try {
      const fresh = await ownerApi.getStatement(ownerId, statementId)
      if (fresh?.document_path) {
        statement.value = fresh
        incomeEntries.value = fresh.rental_incomes || []
        expenseEntries.value = fresh.expenses || []
        adjustmentEntries.value = fresh.adjustments || []
        stopPdfPolling()
      }
    } catch {
      // Tolerated — next tick retries
    }
  }, 1500)
}

onMounted(async () => {
  await loadStatement()
  if (!statement.value?.document_path) {
    void pollStatementForPdf()
  }
})

onBeforeUnmount(() => {
  stopPdfPolling()
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div
          class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
        ></div>
      </div>

      <!-- Content -->
      <div v-else-if="statement && owner">
        <!-- Header -->
        <PageHeader
          :title="statementHeaderLabel"
          :description="statementPeriodLabel"
          :breadcrumbs="breadcrumbItems"
        >
          <template #actions>
            <button
              @click="viewStatementPdf"
              :disabled="isDownloading"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <div v-if="isDownloading" class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent" />
              <Eye v-else class="w-4 h-4" />
              {{ isDownloading ? t('owners.statement.loadingPdf', 'Loading…') : t('owners.statement.viewPdf', 'View PDF') }}
            </button>
            <button
              @click="sendStatement"
              v-if="statement.status !== 'sent'"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
            >
              <Send class="w-4 h-4" />
              {{ t('owners.statement.sendStatement', 'Send Statement') }}
            </button>
          </template>
        </PageHeader>

        <!-- Summary Cards -->
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
          <div class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <div class="flex items-center gap-2 text-sm text-muted-foreground mb-2">
              <TrendingUp class="w-4 h-4" />
              {{ t('owners.statement.totalIncome', 'Total Income') }}
            </div>
            <div class="text-2xl font-bold text-green-600">{{ formatPrice(totalIncome) }}</div>
          </div>
          <div class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <div class="flex items-center gap-2 text-sm text-muted-foreground mb-2">
              <TrendingDown class="w-4 h-4" />
              {{ t('owners.statement.totalExpenses', 'Total Expenses') }}
            </div>
            <div class="text-2xl font-bold text-red-600">{{ formatPrice(totalExpenses) }}</div>
          </div>
          <div class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <div class="flex items-center gap-2 text-sm text-muted-foreground mb-2">
              <Receipt class="w-4 h-4" />
              {{ t('owners.statement.adjustments', 'Adjustments') }}
            </div>
            <div class="text-2xl font-bold text-primary">{{ formatPrice(totalAdjustments) }}</div>
          </div>
          <div class="bg-primary/5 border border-primary rounded-lg p-6">
            <div class="flex items-center gap-2 text-sm text-muted-foreground mb-2">
              <FileText class="w-4 h-4" />
              {{ t('owners.statement.netAmount', 'Net Amount') }}
            </div>
            <div class="text-2xl font-bold text-primary">{{ formatPrice(netAmount) }}</div>
          </div>
        </div>

        <!-- Main Content Tabs -->
        <div class="bg-card border border-zinc-200/60 rounded-lg">
          <!-- Tab Navigation -->
          <div class="flex items-center gap-1 p-2 border-b border-border">
            <button
              @click="activeTab = 'income'"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'income'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:bg-accent hover:text-foreground',
              ]"
            >
              {{ t('owners.statement.income', 'Income') }} ({{ incomeEntries.length }})
            </button>
            <button
              @click="activeTab = 'expenses'"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'expenses'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:bg-accent hover:text-foreground',
              ]"
            >
              {{ t('owners.statement.expenses', 'Expenses') }} ({{ expenseEntries.length }})
            </button>
            <button
              @click="activeTab = 'adjustments'"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'adjustments'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:bg-accent hover:text-foreground',
              ]"
            >
              {{ t('owners.statement.adjustments', 'Adjustments') }} ({{ adjustmentEntries.length }})
            </button>
          </div>

          <!-- Income Tab Content -->
          <div v-if="activeTab === 'income'" class="p-6">
            <div class="flex items-center justify-between mb-4">
              <h3 class="text-lg font-semibold text-foreground">{{ t('owners.statement.rentalIncome', 'Rental Income') }}</h3>
              <button
                @click="showAddIncomeModal = true"
                class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
              >
                <Plus class="w-4 h-4" />
                {{ t('owners.statement.addIncome', 'Add Income') }}
              </button>
            </div>

            <div v-if="incomeEntries.length === 0" class="text-center py-8">
              <FileText class="w-12 h-12 text-muted-foreground mx-auto mb-2" />
              <p class="text-muted-foreground">{{ t('owners.statement.noIncome', 'No income entries yet') }}</p>
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="entry in incomeEntries"
                :key="entry.id"
                class="border border-zinc-200/60 rounded-lg p-4 hover:bg-accent/50 transition-colors"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <div class="flex items-center gap-2">
                      <Icon icon="mdi:home-outline" :size="16" class="text-muted-foreground" />
                      <span class="font-medium text-foreground">
                        {{ entry.description || t('owners.statement.rentalIncome', 'Rental Income') }}
                      </span>
                    </div>
                    <div class="text-sm text-muted-foreground mt-1">
                      <span v-if="entry.property_id">
                        {{ t('owners.statement.property', 'Property') }}:
                        {{
                          properties.find((p) => p.id === entry.property_id)?.title ||
                          entry.property_id
                        }}
                      </span>
                      <span v-if="entry.payment_date" class="ml-4">
                        {{ t('owners.statement.date', 'Date') }}: {{ formatDate(entry.payment_date) }}
                      </span>
                    </div>
                    <div v-if="entry.reference" class="text-sm text-muted-foreground mt-1">
                      {{ t('owners.statement.reference', 'Reference') }}: {{ entry.reference }}
                    </div>
                  </div>
                  <div class="text-right">
                    <div class="text-lg font-semibold text-green-600">
                      {{ formatPrice(entryAmount(entry), entryCurrency(entry)) }}
                    </div>
                    <div class="text-xs text-muted-foreground">
                      {{ formatDate(entry.recorded_at || entry.created_at) }}
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Total Income -->
            <div v-if="incomeEntries.length > 0" class="mt-6 pt-6 border-t border-border">
              <div class="flex items-center justify-between">
                <span class="text-lg font-semibold text-foreground">{{ t('owners.statement.totalIncome', 'Total Income') }}</span>
                <span class="text-2xl font-bold text-green-600">{{
                  formatPrice(totalIncome)
                }}</span>
              </div>
            </div>

            <!-- Add Income Modal -->
            <div
              v-if="showAddIncomeModal"
              class="fixed inset-0 bg-zinc-900/30 z-50 flex items-center justify-center p-4"
            >
              <div
                class="bg-card border border-zinc-200/60 rounded-lg p-6 max-w-md w-full max-h-[90vh] overflow-y-auto"
              >
                <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('owners.statement.addRentalIncome', 'Add Rental Income') }}</h3>
                <div class="space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-foreground mb-2"> {{ t('owners.statement.property', 'Property') }} </label>
                    <select
                      v-model="incomeForm.property_id"
                      class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
                    >
                      <option value="">{{ t('owners.statement.selectProperty', 'Select Property') }}</option>
                      <option
                        v-for="property in properties"
                        :key="property.id"
                        :value="property.id"
                      >
                        {{ property.title }}
                      </option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-foreground mb-2"> {{ t('owners.statement.amount', 'Amount') }} </label>
                    <input
                      v-model="incomeForm.amount"
                      type="number"
                      step="0.01"
                      placeholder="0.00"
                      class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
                    />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-foreground mb-2">
                      {{ t('owners.statement.description', 'Description') }}
                    </label>
                    <input
                      v-model="incomeForm.description"
                      type="text"
                      :placeholder="$t('statements.placeholders.monthlyRent')"
                      class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
                    />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-foreground mb-2">
                      {{ t('owners.statement.paymentDate', 'Payment Date') }}
                    </label>
                    <DatePicker
                      v-model="incomePaymentDate"
                      :placeholder="$t('statements.placeholders.selectPaymentDate')"
                    />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-foreground mb-2">
                      {{ t('owners.statement.referenceOptional', 'Reference (Optional)') }}
                    </label>
                    <input
                      v-model="incomeForm.reference"
                      type="text"
                      :placeholder="$t('statements.placeholders.paymentReference')"
                      class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
                    />
                  </div>
                  <div class="flex gap-3">
                    <button
                      @click="showAddIncomeModal = false"
                      class="flex-1 px-4 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
                    >
                      {{ t('common.buttons.cancel', 'Cancel') }}
                    </button>
                    <button
                      @click="addIncome"
                      class="flex-1 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
                    >
                      {{ t('owners.statement.addIncome', 'Add Income') }}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Expenses Tab Content -->
          <div v-if="activeTab === 'expenses'" class="p-6">
            <div class="flex items-center justify-between mb-4">
              <h3 class="text-lg font-semibold text-foreground">{{ t('owners.statement.expenses', 'Expenses') }}</h3>
              <button
                @click="goToRecordExpenseForOwner"
                class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
              >
                <Plus class="w-4 h-4" />
                {{ t('owners.statement.addExpense', 'Add Expense') }}
              </button>
            </div>

            <div v-if="expenseEntries.length === 0" class="text-center py-8">
              <TrendingDown class="w-12 h-12 text-muted-foreground mx-auto mb-2" />
              <p class="text-muted-foreground">{{ t('owners.statement.noExpenses', 'No expense entries yet') }}</p>
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="entry in expenseEntries"
                :key="entry.id"
                class="border border-zinc-200/60 rounded-lg p-4 hover:bg-accent/50 transition-colors cursor-pointer"
                @click="entry.id && router.push({ name: 'expense-detail', params: { id: entry.id } })"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <div class="font-medium text-foreground">
                      {{ entry.description || t('expenses.detail.title', 'Expense') }}
                    </div>
                    <div class="text-sm text-muted-foreground mt-1">
                      <span v-if="entry.category">{{ t('owners.statement.category', 'Category') }}: {{ entryCategory(entry) }}</span>
                      <span v-if="entryVendor(entry)" class="ml-4">{{ t('owners.statement.vendor', 'Vendor') }}: {{ entryVendor(entry) }}</span>
                    </div>
                    <div class="text-sm text-muted-foreground mt-1">
                      <span v-if="entryDate(entry)"
                        >{{ t('owners.statement.date', 'Date') }}: {{ formatDate(entryDate(entry)!) }}</span
                      >
                      <span v-if="entry.invoice_number || entry.reference" class="ml-4">
                        {{ t('owners.statement.invoice', 'Invoice') }}: {{ entry.invoice_number || entry.reference }}
                      </span>
                    </div>
                    <div v-if="entryStatus(entry)" class="mt-2 flex items-center gap-2">
                      <span
                        :class="[
                          'px-2 py-1 rounded-full text-xs font-medium',
                          entryStatus(entry) === 'approved' || entryStatus(entry) === 'paid'
                            ? 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300'
                            : 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
                        ]"
                      >
                        {{ entryStatus(entry) }}
                      </span>
                      <button
                        v-if="isExpensePending(entry)"
                        type="button"
                        :disabled="approvingId === entry.id"
                        @click.stop="handleApproveExpense(entry)"
                        class="inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-medium bg-primary text-white hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
                      >
                        <ThumbsUp class="w-3 h-3" />
                        {{ approvingId === entry.id ? '…' : (t('owners.statement.approve') || 'Approve') }}
                      </button>
                    </div>
                  </div>
                  <div class="text-right">
                    <div class="text-lg font-semibold text-red-600">
                      {{ formatPrice(entryAmount(entry), entryCurrency(entry)) }}
                    </div>
                    <div class="text-xs text-muted-foreground">
                      {{ formatDate(entry.recorded_at || entry.created_at) }}
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="expenseEntries.length > 0" class="mt-6 pt-6 border-t border-border">
              <div class="flex items-center justify-between">
                <span class="text-lg font-semibold text-foreground">{{ t('owners.statement.totalExpenses', 'Total Expenses') }}</span>
                <span class="text-2xl font-bold text-red-600">{{
                  formatPrice(totalExpenses)
                }}</span>
              </div>
            </div>
          </div>

          <!-- Adjustments Tab Content -->
          <div v-if="activeTab === 'adjustments'" class="p-6">
            <div class="flex items-center justify-between mb-4">
              <h3 class="text-lg font-semibold text-foreground">{{ t('owners.statement.adjustments', 'Adjustments') }}</h3>
              <button
                @click="showAddAdjustmentModal = true"
                class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
              >
                <Plus class="w-4 h-4" />
                {{ t('owners.statement.addAdjustment', 'Add Adjustment') }}
              </button>
            </div>

            <div v-if="adjustmentEntries.length === 0" class="text-center py-8">
              <Receipt class="w-12 h-12 text-muted-foreground mx-auto mb-2" />
              <p class="text-muted-foreground">{{ t('owners.statement.noAdjustments', 'No adjustment entries yet') }}</p>
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="entry in adjustmentEntries"
                :key="entry.id"
                class="border border-zinc-200/60 rounded-lg p-4 hover:bg-accent/50 transition-colors"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <div class="flex items-center gap-2">
                      <span
                        :class="[
                          'px-2 py-1 rounded-full text-xs font-medium',
                          entry.adjustment_type === 'credit'
                            ? 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300'
                            : 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
                        ]"
                      >
                        {{ entry.adjustment_type }}
                      </span>
                      <span class="font-medium text-foreground">{{ entry.description }}</span>
                    </div>
                    <div class="text-sm text-muted-foreground mt-1">
                      <span v-if="entryDate(entry)"
                        >{{ t('owners.statement.date', 'Date') }}: {{ formatDate(entryDate(entry)!) }}</span
                      >
                      <span v-if="entry.reference" class="ml-4"
                        >{{ t('owners.statement.reference', 'Reference') }}: {{ entry.reference }}</span
                      >
                    </div>
                    <div v-if="entryStatus(entry)" class="mt-2 flex items-center gap-2">
                      <span
                        :class="[
                          'px-2 py-1 rounded-full text-xs font-medium',
                          entryStatus(entry) === 'approved'
                            ? 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300'
                            : 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
                        ]"
                      >
                        {{ entryStatus(entry) }}
                      </span>
                      <button
                        v-if="isAdjustmentPending(entry)"
                        type="button"
                        :disabled="approvingId === entry.id"
                        @click="handleApproveAdjustment(entry)"
                        class="inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-medium bg-primary text-white hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
                      >
                        <ThumbsUp class="w-3 h-3" />
                        {{ approvingId === entry.id ? '…' : (t('owners.statement.approve') || 'Approve') }}
                      </button>
                    </div>
                  </div>
                  <div class="text-right">
                    <div
                      :class="[
                        'text-lg font-semibold',
                        entry.adjustment_type === 'credit' ? 'text-green-600' : 'text-red-600',
                      ]"
                    >
                      {{ entry.adjustment_type === 'credit' ? '+' : '-' }}
                      {{ formatPrice(entryAmount(entry), entryCurrency(entry)) }}
                    </div>
                    <div class="text-xs text-muted-foreground">
                      {{ formatDate(entry.recorded_at || entry.created_at) }}
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="adjustmentEntries.length > 0" class="mt-6 pt-6 border-t border-border">
              <div class="flex items-center justify-between">
                <span class="text-lg font-semibold text-foreground">{{ t('owners.statement.totalAdjustments', 'Total Adjustments') }}</span>
                <span
                  class="text-2xl font-bold"
                  :class="totalAdjustments >= 0 ? 'text-green-600' : 'text-red-600'"
                >
                  {{ totalAdjustments >= 0 ? '+' : '' }}{{ formatPrice(totalAdjustments) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Not Found State -->
      <div v-else class="text-center py-12">
        <AlertCircle class="w-16 h-16 text-muted-foreground mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-foreground mb-2">{{ t('owners.statement.notFound', 'Statement not found') }}</h3>
        <button @click="goBack" class="mt-4 text-primary hover:text-primary/80 transition-colors">
          {{ t('owners.statement.backToStatements', 'Back to Statements') }}
        </button>
      </div>
    </div>

    <!-- Legacy per-statement Add Expense modal removed — expenses are now created
         through the expense module (see `goToRecordExpenseForOwner`). The ledger is
         read-only (docs/architecture/expense-module-architecture.md). -->

    <!-- Add Adjustment Modal -->
    <div
      v-if="showAddAdjustmentModal"
      class="fixed inset-0 bg-zinc-900/30 z-50 flex items-center justify-center p-4"
    >
      <div
        class="bg-card border border-zinc-200/60 rounded-lg p-6 max-w-md w-full max-h-[90vh] overflow-y-auto"
      >
        <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('owners.statement.addAdjustment', 'Add Adjustment') }}</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('owners.statement.adjustmentType', 'Adjustment Type') }}</label>
            <select
              v-model="adjustmentForm.adjustment_type"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            >
              <option value="credit">{{ t('owners.statement.credit', 'Credit') }}</option>
              <option value="debit">{{ t('owners.statement.debit', 'Debit') }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('owners.statement.amount', 'Amount') }}</label>
            <input
              v-model="adjustmentForm.amount"
              type="number"
              step="0.01"
              placeholder="0.00"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('owners.statement.description', 'Description') }}</label>
            <input
              v-model="adjustmentForm.description"
              type="text"
              :placeholder="$t('statements.placeholders.adjustmentDescription')"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('owners.statement.adjustmentDate', 'Adjustment Date') }}</label>
            <DatePicker
              v-model="adjustmentDate"
              :placeholder="$t('statements.placeholders.selectAdjustmentDate')"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2"
              >{{ t('owners.statement.referenceOptional', 'Reference (Optional)') }}</label
            >
            <input
              v-model="adjustmentForm.reference"
              type="text"
              :placeholder="$t('statements.placeholders.referenceNumber')"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            />
          </div>
          <div class="flex gap-3">
            <button
              @click="showAddAdjustmentModal = false"
              class="flex-1 px-4 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              @click="addAdjustment"
              class="flex-1 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
            >
              {{ t('owners.statement.addAdjustment', 'Add Adjustment') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- PDF Viewer Modal -->
    <Teleport to="body">
      <div
        v-if="showPdfViewer"
        class="fixed inset-0 z-[60] flex items-center justify-center bg-zinc-900/40 backdrop-blur-sm"
        @click.self="showPdfViewer = false"
      >
        <div class="relative w-[95vw] max-w-5xl h-[90vh] bg-card rounded-xl shadow-2xl flex flex-col overflow-hidden">
          <!-- Header -->
          <div class="flex items-center justify-between px-5 py-3 border-b border-border bg-muted/40">
            <h3 class="text-sm font-semibold text-foreground truncate">
              {{ statementHeaderLabel }}
            </h3>
            <div class="flex items-center gap-2">
              <button
                @click="downloadFromViewer"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
              >
                <Download class="w-3.5 h-3.5" />
                {{ t('owners.statement.downloadPdf', 'Download PDF') }}
              </button>
              <button
                @click="showPdfViewer = false"
                class="p-1.5 rounded-md text-muted-foreground hover:text-foreground hover:bg-accent transition-colors"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>
          <!-- PDF iframe -->
          <div class="flex-1 min-h-0">
            <iframe
              :src="pdfViewerUrl"
              class="w-full h-full border-0"
              frameborder="0"
            />
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
