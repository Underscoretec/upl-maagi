<script setup lang="ts">
/**
 * VendorDetailPage — full vendor profile: identity, contact, payment,
 * bank details, account balance, and linked expenses.
 *
 * Styling convention: raw HTML + design-system tokens — no shadcn wrappers,
 * no reka-ui primitives. Matches ExpensesListPage / ExpenseCreatePage /
 * VendorCreatePage.
 *
 * Data sources (see services/vendorApi.ts):
 *   • GET  /api/v1/vendors/:id          — identity
 *   • GET  /api/v1/vendors/:id/account  — balance (may 403 → fallback)
 *   • GET  /api/v1/vendors/:id/expenses — paginated expense history
 *   • PATCH /api/v1/vendors/:id         — update (backend enforces authz)
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Briefcase,
  ArrowLeft,
  SquarePen,
  Check,
  X as CancelIcon,
  Loader2,
  AlertCircle,
  Contact,
  Phone,
  IdCard,
  Activity,
  Landmark,
  Wallet,
  StickyNote,
  Receipt,
  ChevronLeft,
  ChevronRight,
} from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { vendorApi } from '@/services/vendorApi'
import { formatMoney } from '@/utils/currency'
import { formatDateTime } from '@/utils/formatDateTime'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { useApiError } from '@/composables/useApiError'
import type {
  Vendor,
  VendorAccount,
  UpdateVendorRequest,
  VendorBankDetails,
} from '@/types/vendor'
import type { Expense, ExpenseStatus } from '@/types/expense'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const vendorId = computed(() => route.params.id as string)
// Edit button is always visible; backend enforces via PATCH /vendors/:id auth.
const canUpdate = computed(() => true)

// ---------- Remote state ----------
const vendor = ref<Vendor | null>(null)
const account = ref<VendorAccount | null>(null)
const expenses = ref<Expense[]>([])
const expenseTotal = ref(0)
const expensePage = ref(1)
const expenseLimit = 10

const isLoading = ref(false)
const isLoadingExpenses = ref(false)
const { message: error, capture: captureFetchError, clear: clearFetchError } = useApiError()

// ---------- Edit mode ----------
const isEditing = ref(false)
const isSaving = ref(false)
const { message: saveError, capture: captureSaveError, clear: clearSaveError } = useApiError()

// Working copy used only while editing
const editForm = ref<UpdateVendorRequest & { bank: VendorBankDetails }>({
  display_name: '',
  legal_name: '',
  business_type: '',
  tax_id: '',
  email: '',
  phone: '',
  payment_terms: '',
  notes: '',
  bank_details: undefined,
  bank: {},
})

// ---------- Lifecycle ----------
onMounted(() => {
  void fetchAll()
})

watch(vendorId, (next, prev) => {
  if (next && next !== prev) void fetchAll()
})

async function fetchAll() {
  isLoading.value = true
  clearFetchError()
  try {
    vendor.value = await vendorApi.getVendor(vendorId.value)
    // Account + expenses in parallel; swallow individual failures so the main
    // profile still renders even if a sibling endpoint 403s.
    void fetchAccount()
    void fetchExpenses()
  } catch (err: unknown) {
    captureFetchError(err)
  } finally {
    isLoading.value = false
  }
}

async function fetchAccount() {
  try {
    account.value = await vendorApi.getVendorAccount(vendorId.value)
  } catch {
    account.value = null
  }
}

async function fetchExpenses() {
  isLoadingExpenses.value = true
  try {
    const result = await vendorApi.getVendorExpenses(
      vendorId.value,
      expensePage.value,
      expenseLimit,
    )
    expenses.value = result.expenses
    expenseTotal.value = result.total
  } catch {
    expenses.value = []
    expenseTotal.value = 0
  } finally {
    isLoadingExpenses.value = false
  }
}

// ---------- Pagination ----------
const totalPages = computed(() =>
  Math.max(1, Math.ceil(expenseTotal.value / expenseLimit)),
)

// Pre-rendered strings that contain i18next `{{var}}` placeholders —
// cannot live inline in the template, Vue's compiler mistakes `{{...}}`
// inside an interpolation for a nested Mustache.
const expenseCountLabel = computed(() =>
  t('vendors.detail.expensesCount', '{{count}} total', { count: expenseTotal.value }),
)
const pageOfLabel = computed(() =>
  t('common.pageOf', 'Page {{page}} of {{total}}', {
    page: expensePage.value,
    total: totalPages.value,
  }),
)

function prevPage() {
  if (expensePage.value <= 1) return
  expensePage.value -= 1
  void fetchExpenses()
}
function nextPage() {
  if (expensePage.value >= totalPages.value) return
  expensePage.value += 1
  void fetchExpenses()
}

// ---------- Edit flow ----------
function startEdit() {
  if (!vendor.value) return
  const v = vendor.value
  editForm.value = {
    display_name: v.display_name,
    legal_name: v.legal_name ?? '',
    business_type: v.business_type ?? '',
    tax_id: v.tax_id ?? '',
    email: v.email ?? '',
    phone: v.phone ?? '',
    payment_terms: v.payment_terms ?? '',
    notes: v.notes ?? '',
    bank: { ...(v.bank_details ?? {}) },
  }
  clearSaveError()
  isEditing.value = true
}

function cancelEdit() {
  isEditing.value = false
  clearSaveError()
}

async function saveEdit() {
  if (!vendor.value) return
  isSaving.value = true
  clearSaveError()
  try {
    const b = editForm.value.bank
    const hasBank =
      !!b.bank_name || !!b.account_number || !!b.account_holder || !!b.swift_code || !!b.iban

    const payload: UpdateVendorRequest = {
      display_name: editForm.value.display_name?.trim() || undefined,
      legal_name: editForm.value.legal_name?.trim() || undefined,
      business_type: editForm.value.business_type?.trim() || undefined,
      tax_id: editForm.value.tax_id?.trim() || undefined,
      email: editForm.value.email?.trim() || undefined,
      phone: editForm.value.phone?.trim() || undefined,
      payment_terms: editForm.value.payment_terms?.trim() || undefined,
      notes: editForm.value.notes?.trim() || undefined,
      bank_details: hasBank
        ? {
            bank_name: b.bank_name || undefined,
            account_number: b.account_number || undefined,
            account_holder: b.account_holder || undefined,
            swift_code: b.swift_code || undefined,
            iban: b.iban || undefined,
          }
        : undefined,
    }

    const updated = await vendorApi.updateVendor(vendorId.value, payload)
    vendor.value = updated
    isEditing.value = false
    toast.success({ key: 'toasts.vendor.updated', fallback: 'Vendor updated successfully' })
  } catch (err: unknown) {
    captureSaveError(err)
    toast.error(friendlyApiError(err))
  } finally {
    isSaving.value = false
  }
}

// ---------- Display helpers ----------
function kindLabel(kind: string): string {
  return t(`vendors.kinds.${kind}`, kind.replace(/_/g, ' '))
}
function statusLabel(status: string): string {
  return t(`vendors.statuses.${status}`, status)
}
function statusVariant(
  status: string,
): 'default' | 'secondary' | 'destructive' | 'outline' {
  switch (status) {
    case 'active':
      return 'default'
    case 'suspended':
      return 'secondary'
    case 'closed':
    case 'inactive':
      return 'destructive'
    default:
      return 'outline'
  }
}

function expenseStatusVariant(
  status: ExpenseStatus,
): 'default' | 'secondary' | 'destructive' | 'outline' {
  switch (status) {
    case 'approved':
    case 'paid':
      return 'default'
    case 'pending_approval':
      return 'secondary'
    case 'rejected':
    case 'voided':
      return 'destructive'
    default:
      return 'outline'
  }
}

function expenseStatusLabel(s: string): string {
  return t(`expenses.statuses.${s}`, s.replace(/_/g, ' '))
}

function goToExpense(id: string) {
  router.push({ name: 'expense-detail', params: { id } })
}

const hasBankDetails = computed(() => {
  const b = vendor.value?.bank_details
  if (!b) return false
  return !!(b.bank_name || b.account_number || b.account_holder || b.swift_code || b.iban)
})

// ---------- Token-based classes ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-4 py-2 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnGhost =
  'inline-flex items-center gap-1 rounded-md px-2 py-1 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-50'

const inputClass =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const textareaClass =
  'w-full min-h-[80px] rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring resize-y'

const fieldLabel =
  'block text-xs font-semibold uppercase tracking-wider text-muted-foreground'
</script>

<template>
  <div class="max-w-6xl mx-auto space-y-6">
    <!-- Header -->
    <PageHeader
      :title="vendor?.display_name ?? t('vendors.detail.title', 'Vendor details')"
      :breadcrumbs="[
        { label: t('vendors.title', 'Vendors'), path: '/vendors' },
        { label: vendor?.display_name ?? vendorId.slice(0, 8) },
      ]"
    >
      <template #actions>
        <button
          type="button"
          :class="btnSecondary"
          @click="router.push({ name: 'vendors' })"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('common.backToList', 'Back to list') }}
        </button>
        <template v-if="vendor">
          <template v-if="!isEditing">
            <button
              v-if="canUpdate"
              type="button"
              :class="btnPrimary"
              @click="startEdit"
            >
              <SquarePen class="w-4 h-4" />
              {{ t('common.edit', 'Edit') }}
            </button>
          </template>
          <template v-else>
            <button
              type="button"
              :class="btnSecondary"
              :disabled="isSaving"
              @click="cancelEdit"
            >
              <CancelIcon class="w-4 h-4" />
              {{ t('common.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              :class="btnPrimary"
              :disabled="isSaving || !editForm.display_name?.trim()"
              @click="saveEdit"
            >
              <Loader2 v-if="isSaving" class="w-4 h-4 animate-spin" />
              <Check v-else class="w-4 h-4" />
              {{ isSaving
                ? t('common.saving', 'Saving...')
                : t('common.saveChanges', 'Save changes')
              }}
            </button>
          </template>
        </template>
      </template>
    </PageHeader>

    <!-- Loading -->
    <div v-if="isLoading" class="flex items-center justify-center py-16">
      <Loader2 class="w-8 h-8 animate-spin text-primary-700" />
    </div>

    <!-- Error -->
    <div
      v-else-if="error"
      class="rounded-xl border border-destructive/30 bg-destructive/5 p-6 shadow-sm"
    >
      <div class="flex items-center gap-3 text-destructive">
        <AlertCircle class="w-5 h-5 shrink-0" />
        <p>{{ error }}</p>
      </div>
      <button
        type="button"
        :class="[btnSecondary, 'mt-4']"
        @click="fetchAll"
      >
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>

    <!-- Body -->
    <template v-else-if="vendor">
      <!-- Save error banner -->
      <div
        v-if="saveError"
        class="flex items-start gap-3 rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive"
      >
        <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
        <span>{{ saveError }}</span>
      </div>

      <!-- Identity card -->
      <div class="rounded-xl border border-border bg-card p-6 shadow-sm">
        <div class="flex items-start gap-4">
          <div class="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-primary-700/10">
            <Briefcase class="w-7 h-7 text-primary-700" />
          </div>
          <div class="flex-1 min-w-0">
            <div v-if="!isEditing" class="flex flex-wrap items-center gap-3">
              <h2 class="text-xl font-semibold text-foreground truncate">
                {{ vendor.display_name }}
              </h2>
              <Badge variant="outline">{{ kindLabel(vendor.vendor_kind) }}</Badge>
              <Badge :variant="statusVariant(vendor.status)">
                {{ statusLabel(vendor.status) }}
              </Badge>
            </div>
            <div v-else class="space-y-1.5">
              <label :class="fieldLabel">
                {{ t('vendors.form.displayName', 'Display name') }}
              </label>
              <input
                v-model="editForm.display_name"
                type="text"
                :class="inputClass"
                required
              />
            </div>
            <p
              v-if="!isEditing && vendor.legal_name"
              class="mt-1 text-sm text-muted-foreground truncate"
            >
              {{ vendor.legal_name }}
            </p>
            <p class="mt-2 text-xs text-muted-foreground">
              {{ t('common.createdOn', 'Created on') }}
              {{ formatDateTime(vendor.created_at).date }}
            </p>
          </div>
        </div>
      </div>

      <!-- Stats row -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <!-- Outstanding balance -->
        <div class="rounded-xl border border-border bg-card p-5 shadow-sm">
          <div class="flex items-center gap-2 text-muted-foreground">
            <Wallet class="w-4 h-4" />
            <span class="text-xs font-semibold uppercase tracking-wider">
              {{ t('vendors.detail.balance', 'Outstanding balance') }}
            </span>
          </div>
          <p class="mt-2 text-2xl font-semibold text-foreground">
            <template v-if="account">{{ formatMoney(account.balance) }}</template>
            <span v-else class="text-muted-foreground text-base">—</span>
          </p>
          <p v-if="account" class="text-xs text-muted-foreground mt-1">
            {{ t('vendors.detail.accountStatus', 'Account') }}: {{ account.status }}
          </p>
        </div>

        <!-- Expenses linked -->
        <div class="rounded-xl border border-border bg-card p-5 shadow-sm">
          <div class="flex items-center gap-2 text-muted-foreground">
            <Receipt class="w-4 h-4" />
            <span class="text-xs font-semibold uppercase tracking-wider">
              {{ t('vendors.detail.expenseCount', 'Expenses') }}
            </span>
          </div>
          <p class="mt-2 text-2xl font-semibold text-foreground">{{ expenseTotal }}</p>
          <p class="text-xs text-muted-foreground mt-1">
            {{ t('vendors.detail.expensesTotalHelp', 'Linked records') }}
          </p>
        </div>

        <!-- Status -->
        <div class="rounded-xl border border-border bg-card p-5 shadow-sm">
          <div class="flex items-center gap-2 text-muted-foreground">
            <Activity class="w-4 h-4" />
            <span class="text-xs font-semibold uppercase tracking-wider">
              {{ t('vendors.detail.statusLabel', 'Status') }}
            </span>
          </div>
          <p class="mt-2 text-lg font-semibold text-foreground capitalize">
            {{ statusLabel(vendor.status) }}
          </p>
          <p class="text-xs text-muted-foreground mt-1">
            {{ t('common.lastUpdated', 'Last updated') }}
            {{ formatDateTime(vendor.updated_at).date }}
          </p>
        </div>
      </div>

      <!-- Two-column info: Identity + Contact -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Identity details -->
        <div class="rounded-xl border border-border bg-card p-6 shadow-sm space-y-5">
          <h3 class="flex items-center gap-2 text-sm font-semibold uppercase tracking-wider text-foreground">
            <IdCard class="w-4 h-4 text-muted-foreground" />
            {{ t('vendors.form.identity', 'Identity') }}
          </h3>
          <dl class="space-y-4">
            <div class="space-y-1">
              <dt :class="fieldLabel">{{ t('vendors.form.legalName', 'Legal name') }}</dt>
              <dd v-if="!isEditing" class="text-sm text-foreground">
                {{ vendor.legal_name || '—' }}
              </dd>
              <dd v-else>
                <input v-model="editForm.legal_name" type="text" :class="inputClass" />
              </dd>
            </div>
            <div class="space-y-1">
              <dt :class="fieldLabel">{{ t('vendors.form.businessType', 'Business type') }}</dt>
              <dd v-if="!isEditing" class="text-sm text-foreground">
                {{ vendor.business_type || '—' }}
              </dd>
              <dd v-else>
                <input v-model="editForm.business_type" type="text" :class="inputClass" />
              </dd>
            </div>
            <div class="space-y-1">
              <dt :class="fieldLabel">{{ t('vendors.form.taxId', 'Tax ID') }}</dt>
              <dd v-if="!isEditing" class="text-sm text-foreground font-mono">
                {{ vendor.tax_id || '—' }}
              </dd>
              <dd v-else>
                <input v-model="editForm.tax_id" type="text" :class="inputClass" />
              </dd>
            </div>
          </dl>
        </div>

        <!-- Contact -->
        <div class="rounded-xl border border-border bg-card p-6 shadow-sm space-y-5">
          <h3 class="flex items-center gap-2 text-sm font-semibold uppercase tracking-wider text-foreground">
            <Contact class="w-4 h-4 text-muted-foreground" />
            {{ t('vendors.form.contact', 'Contact') }}
          </h3>
          <dl class="space-y-4">
            <div class="space-y-1">
              <dt :class="fieldLabel">{{ t('vendors.form.email', 'Email') }}</dt>
              <dd v-if="!isEditing" class="text-sm">
                <a
                  v-if="vendor.email"
                  :href="`mailto:${vendor.email}`"
                  class="text-primary-700 hover:underline"
                >
                  {{ vendor.email }}
                </a>
                <span v-else class="text-muted-foreground">—</span>
              </dd>
              <dd v-else>
                <input v-model="editForm.email" type="email" :class="inputClass" />
              </dd>
            </div>
            <div class="space-y-1">
              <dt :class="fieldLabel">{{ t('vendors.form.phone', 'Phone') }}</dt>
              <dd v-if="!isEditing" class="text-sm">
                <a
                  v-if="vendor.phone"
                  :href="`tel:${vendor.phone}`"
                  class="text-primary-700 hover:underline"
                >
                  <Phone class="inline w-3.5 h-3.5 mr-1 -mt-0.5" />{{ vendor.phone }}
                </a>
                <span v-else class="text-muted-foreground">—</span>
              </dd>
              <dd v-else>
                <input v-model="editForm.phone" type="tel" :class="inputClass" />
              </dd>
            </div>
            <div class="space-y-1">
              <dt :class="fieldLabel">{{ t('vendors.form.paymentTerms', 'Payment terms') }}</dt>
              <dd v-if="!isEditing" class="text-sm text-foreground">
                {{ vendor.payment_terms || '—' }}
              </dd>
              <dd v-else>
                <input v-model="editForm.payment_terms" type="text" :class="inputClass" />
              </dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Bank details -->
      <div
        v-if="isEditing || hasBankDetails"
        class="rounded-xl border border-border bg-card p-6 shadow-sm space-y-5"
      >
        <h3 class="flex items-center gap-2 text-sm font-semibold uppercase tracking-wider text-foreground">
          <Landmark class="w-4 h-4 text-muted-foreground" />
          {{ t('vendors.detail.bankDetails', 'Bank details') }}
        </h3>

        <div v-if="!isEditing" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <dt :class="fieldLabel">{{ t('vendors.form.bankName', 'Bank name') }}</dt>
            <dd class="text-sm text-foreground">{{ vendor.bank_details?.bank_name || '—' }}</dd>
          </div>
          <div>
            <dt :class="fieldLabel">{{ t('vendors.form.accountHolder', 'Account holder') }}</dt>
            <dd class="text-sm text-foreground">{{ vendor.bank_details?.account_holder || '—' }}</dd>
          </div>
          <div>
            <dt :class="fieldLabel">{{ t('vendors.form.accountNumber', 'Account number') }}</dt>
            <dd class="text-sm text-foreground font-mono">{{ vendor.bank_details?.account_number || '—' }}</dd>
          </div>
          <div>
            <dt :class="fieldLabel">{{ t('vendors.form.swiftCode', 'SWIFT / BIC') }}</dt>
            <dd class="text-sm text-foreground font-mono">{{ vendor.bank_details?.swift_code || '—' }}</dd>
          </div>
          <div class="sm:col-span-2">
            <dt :class="fieldLabel">{{ t('vendors.form.iban', 'IBAN') }}</dt>
            <dd class="text-sm text-foreground font-mono">{{ vendor.bank_details?.iban || '—' }}</dd>
          </div>
        </div>

        <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="space-y-1.5">
            <label :class="fieldLabel">{{ t('vendors.form.bankName', 'Bank name') }}</label>
            <input v-model="editForm.bank.bank_name" type="text" :class="inputClass" />
          </div>
          <div class="space-y-1.5">
            <label :class="fieldLabel">{{ t('vendors.form.accountHolder', 'Account holder') }}</label>
            <input v-model="editForm.bank.account_holder" type="text" :class="inputClass" />
          </div>
          <div class="space-y-1.5">
            <label :class="fieldLabel">{{ t('vendors.form.accountNumber', 'Account number') }}</label>
            <input v-model="editForm.bank.account_number" type="text" :class="inputClass" />
          </div>
          <div class="space-y-1.5">
            <label :class="fieldLabel">{{ t('vendors.form.swiftCode', 'SWIFT / BIC') }}</label>
            <input v-model="editForm.bank.swift_code" type="text" :class="inputClass" />
          </div>
          <div class="space-y-1.5 sm:col-span-2">
            <label :class="fieldLabel">{{ t('vendors.form.iban', 'IBAN') }}</label>
            <input v-model="editForm.bank.iban" type="text" :class="inputClass" />
          </div>
        </div>
      </div>

      <!-- Notes -->
      <div
        v-if="isEditing || vendor.notes"
        class="rounded-xl border border-border bg-card p-6 shadow-sm space-y-4"
      >
        <h3 class="flex items-center gap-2 text-sm font-semibold uppercase tracking-wider text-foreground">
          <StickyNote class="w-4 h-4 text-muted-foreground" />
          {{ t('vendors.form.notes', 'Notes') }}
        </h3>
        <p
          v-if="!isEditing"
          class="text-sm text-foreground whitespace-pre-wrap leading-relaxed"
        >
          {{ vendor.notes }}
        </p>
        <textarea
          v-else
          v-model="editForm.notes"
          :class="textareaClass"
          :placeholder="t('vendors.form.notesPlaceholder', 'Additional information, contracts, ...')"
        />
      </div>

      <!-- Recent expenses -->
      <div class="rounded-xl border border-border bg-card shadow-sm">
        <div class="flex items-center justify-between border-b border-border px-6 py-4">
          <h3 class="flex items-center gap-2 text-sm font-semibold uppercase tracking-wider text-foreground">
            <Receipt class="w-4 h-4 text-muted-foreground" />
            {{ t('vendors.detail.expensesTitle', 'Expenses') }}
          </h3>
          <span class="text-xs text-muted-foreground">{{ expenseCountLabel }}</span>
        </div>

        <div v-if="isLoadingExpenses" class="flex items-center justify-center py-10">
          <Loader2 class="w-6 h-6 animate-spin text-primary-700" />
        </div>

        <div v-else-if="expenses.length === 0" class="px-6 py-10 text-center">
          <Receipt class="w-10 h-10 text-muted-foreground mx-auto mb-2" />
          <p class="text-sm text-muted-foreground">
            {{ t('vendors.detail.noExpenses', 'No expenses linked to this vendor yet.') }}
          </p>
        </div>

        <table v-else class="w-full text-sm">
          <thead class="bg-muted/40">
            <tr>
              <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {{ t('expenses.fields.reference', 'Reference') }}
              </th>
              <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {{ t('expenses.fields.description', 'Description') }}
              </th>
              <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {{ t('expenses.fields.incurredDate', 'Date') }}
              </th>
              <th class="text-right py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {{ t('expenses.fields.amount', 'Amount') }}
              </th>
              <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {{ t('expenses.fields.status', 'Status') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr
              v-for="exp in expenses"
              :key="exp.id"
              class="cursor-pointer transition-colors hover:bg-muted/40"
              @click="goToExpense(exp.id)"
            >
              <td class="py-3 px-6 font-mono text-xs text-foreground">
                {{ exp.reference || exp.id.slice(0, 8) }}
              </td>
              <td class="py-3 px-6 text-foreground truncate max-w-xs">
                {{ exp.description }}
              </td>
              <td class="py-3 px-6 text-muted-foreground">
                {{ formatDateTime(exp.incurred_date).date }}
              </td>
              <td class="py-3 px-6 text-right font-medium text-foreground tabular-nums">
                {{ formatMoney(exp.total_amount) }}
              </td>
              <td class="py-3 px-6">
                <Badge :variant="expenseStatusVariant(exp.status)">
                  {{ expenseStatusLabel(exp.status) }}
                </Badge>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Pagination -->
        <div
          v-if="expenses.length > 0 && totalPages > 1"
          class="flex items-center justify-between border-t border-border px-6 py-3"
        >
          <span class="text-xs text-muted-foreground">{{ pageOfLabel }}</span>
          <div class="flex items-center gap-1">
            <button
              type="button"
              :class="btnGhost"
              :disabled="expensePage <= 1 || isLoadingExpenses"
              @click="prevPage"
            >
              <ChevronLeft class="w-4 h-4" />
              {{ t('common.previous', 'Previous') }}
            </button>
            <button
              type="button"
              :class="btnGhost"
              :disabled="expensePage >= totalPages || isLoadingExpenses"
              @click="nextPage"
            >
              {{ t('common.next', 'Next') }}
              <ChevronRight class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
