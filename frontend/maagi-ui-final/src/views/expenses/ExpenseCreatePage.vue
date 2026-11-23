<script setup lang="ts">
/**
 * ExpenseCreatePage — record a new expense.
 *
 * Design conventions follow the project token-based styling (see ExpensesListPage,
 * AccountsListView, SystemOverviewPage): plain HTML controls + CSS custom-property
 * tokens. We avoid reka-ui <Select> (causes pointer-events lock).
 *
 * Uses SearchableSelect for property/vendor lookups and DatePicker for dates.
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Receipt, Loader2, AlertCircle, ArrowLeft, ScanLine } from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import OCRUploader from '@/components/expenses/OCRUploader.vue'

import { useExpensesStore } from '@/stores/expensesStore'
import { propertyApi } from '@/services/propertyApi'
import { vendorApi } from '@/services/vendorApi'
import { ownerApi } from '@/services/ownerApi'
import { renterApi } from '@/services/renterApi'
import { useOcrFeatureFlag } from '@/composables/useOcrFeatureFlag'
import type { OcrField } from '@/services/ocrApi'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import type {
  CreateExpenseRequest,
  UpdateExpenseRequest,
  ExpenseCategory,
  ExpenseBearerType,
} from '@/types/expense'

const route = useRoute()
const router = useRouter()
const { t, i18next } = useTranslation()
const store = useExpensesStore()

const { isEnabled: isOcrEnabled } = useOcrFeatureFlag()

// Tracks whether the user explicitly picked a bearer; we only auto-fill when
// they haven't, so we don't surprise them with a reset later.
const bearerTouched = ref(false)

const ocrLanguage = computed<'fr' | 'en'>(() => {
  const lang = (i18next?.language ?? 'en').toLowerCase()
  return lang.startsWith('fr') ? 'fr' : 'en'
})

// ---------- Pre-fill from query ----------
// Entry points (see PropertyDetailPage / OwnerDetailPage / OwnerStatementDetailPage):
//   /expenses/new?property_id=<uuid>
//   /expenses/new?owner_id=<uuid>          (auto-sets bearer_type=owner, bearer_id=<uuid>)
//   /expenses/new?bearer_type=renter&bearer_id=<uuid>
//   /expenses/new?vendor_id=<uuid>
const qp = computed(() => route.query)
function qparam(key: string): string {
  const v = qp.value[key]
  return typeof v === 'string' ? v : ''
}

// ---------- Form state ----------
const form = ref({
  category: '' as string,
  subcategory: '',
  description: '',
  reference: '',
  amount: null as number | null,
  currency: 'XOF',
  tax_amount: null as number | null,
  bearer_type: 'agency' as string,
  bearer_id: '',
  property_id: '',
  unit_id: '',
  vendor_id: '',
  incurred_date: new Date().toISOString().split('T')[0] || '',
  due_date: '',
  notes: '',
})

// ---------- Edit mode ----------
// The same component powers both /expenses/new (create) and
// /expenses/:id/edit (edit). In edit mode we hydrate `form` from the
// loaded expense and call store.update on submit instead of store.create.
//
// Backend update is restricted to: description, reference, amount,
// tax_amount, due_date, subcategory, metadata. Other fields (category,
// bearer_type, bearer_id, incurred_date, property_id, vendor_id) are
// shown read-only as context.
const isEditMode = computed(() => route.name === 'expense-edit')
const editingExpenseId = computed(() =>
  isEditMode.value ? (route.params.id as string) : null,
)
const isLoadingExpense = ref(false)

async function hydrateForEdit(id: string): Promise<void> {
  isLoadingExpense.value = true
  try {
    await store.fetchOne(id)
    const e = store.currentExpense
    if (!e) return
    // Stop the category->bearer auto-suggest from clobbering loaded values.
    bearerTouched.value = true
    form.value.category = e.category as string
    form.value.subcategory = e.subcategory ?? ''
    form.value.description = e.description ?? ''
    form.value.reference = e.reference ?? ''
    form.value.amount = e.amount?.amount ?? null
    form.value.currency = (e.amount?.currency as string) ?? 'XOF'
    form.value.tax_amount = e.tax_amount?.amount ?? null
    form.value.bearer_type = e.bearer_type as string
    form.value.bearer_id = e.bearer_id ?? ''
    form.value.property_id = e.property_id ?? ''
    form.value.unit_id = (e as { unit_id?: string }).unit_id ?? ''
    form.value.vendor_id = e.vendor_id ?? ''
    if (e.incurred_date) {
      form.value.incurred_date = e.incurred_date.split('T')[0] ?? ''
    }
    if (e.due_date) {
      form.value.due_date = e.due_date.split('T')[0] ?? ''
    }
    form.value.notes = (e.metadata?.notes as string) ?? ''
  } catch (err) {
    console.error('Failed to load expense for edit:', err)
    toast.error({ key: 'expenses.detail.loadError', fallback: 'Failed to load expense' })
    router.push({ name: 'expenses' })
  } finally {
    isLoadingExpense.value = false
  }
}

onMounted(() => {
  if (isEditMode.value && editingExpenseId.value) {
    void hydrateForEdit(editingExpenseId.value)
  } else {
    // Convenience: ?owner_id=X is shorthand for bearer_type=owner + bearer_id=X
    const ownerId = qparam('owner_id')
    if (ownerId) {
      form.value.bearer_type = 'owner'
      form.value.bearer_id = ownerId
      bearerTouched.value = true
    }
    // Explicit overrides take precedence over the shorthand.
    const bearerType = qparam('bearer_type')
    if (bearerType) {
      form.value.bearer_type = bearerType
      bearerTouched.value = true
    }
    const bearerId = qparam('bearer_id')
    if (bearerId) form.value.bearer_id = bearerId

    const propertyId = qparam('property_id')
    if (propertyId) form.value.property_id = propertyId

    const vendorId = qparam('vendor_id')
    if (vendorId) form.value.vendor_id = vendorId
  }

  loadProperties()
  loadVendors()
  loadOwners()
  loadRenters()
})

// ---------- Lookup data ----------
const propertyOptions = ref<{ value: string; label: string }[]>([])
const vendorOptions = ref<{ value: string; label: string }[]>([])
const ownerOptions = ref<{ value: string; label: string }[]>([])
const renterOptions = ref<{ value: string; label: string }[]>([])
const isLoadingProperties = ref(false)
const isLoadingVendors = ref(false)
const isLoadingOwners = ref(false)
const isLoadingRenters = ref(false)

async function loadProperties(ownerId?: string) {
  isLoadingProperties.value = true
  try {
    // When the bearer is an owner, scope the dropdown to that owner's
    // properties only (issue #503). Otherwise list every property the agent
    // can see.
    const filters: { page_size: number; owner_id?: string } = { page_size: 200 }
    if (ownerId) filters.owner_id = ownerId
    const res = await propertyApi.getProperties(filters)
    const properties = res.data?.properties || []
    propertyOptions.value = properties.map((p: { id: string; title?: string }) => ({
      value: p.id,
      label: p.title || p.id.slice(0, 8),
    }))
  } catch {
    // Non-critical — user can still type manually or skip
  } finally {
    isLoadingProperties.value = false
  }
}

// Refilter the property dropdown whenever the bearer changes. For an
// owner bearer with a concrete id, fetch only that owner's properties; for
// any other bearer (agency, renter, owner-without-id), show all properties.
// If the currently-selected property is no longer in the filtered list, clear
// it so the form doesn't silently submit a mismatched (owner, property) pair.
watch(
  () => [form.value.bearer_type, form.value.bearer_id] as const,
  async ([btype, bid]) => {
    const scopedOwnerId = btype === 'owner' && bid ? bid : undefined
    await loadProperties(scopedOwnerId)
    if (
      form.value.property_id &&
      !propertyOptions.value.some((o) => o.value === form.value.property_id)
    ) {
      form.value.property_id = ''
    }
  },
)

// ---------- Unit selection (PoC parity) ----------
// Buildings and concessions have multiple units; expenses can be scoped to a
// specific unit. When a property is selected we fetch its units via
// GET /properties/:id/units. Single-unit properties (no units returned) show
// a "no separate units" hint; multi-unit properties get a dropdown. Matches
// the maagi-ui PoC `RecordExpenseView.vue` pattern.
interface UnitOption {
  value: string
  label: string
}
const unitOptions = ref<UnitOption[]>([])
const isLoadingUnits = ref(false)
const hasNoUnits = ref(false)

async function loadUnitsForProperty(propertyId: string) {
  unitOptions.value = []
  hasNoUnits.value = false
  if (!propertyId) return
  isLoadingUnits.value = true
  try {
    const units = await propertyApi.getUnitsByProperty(propertyId)
    if (!units || units.length === 0) {
      hasNoUnits.value = true
      return
    }
    unitOptions.value = units.map((u) => {
      const uu = u as typeof u & { name?: string; unit_code?: string }
      const name = u.unit_number || uu.name || uu.unit_code || u.id.slice(0, 8)
      const status = u.status ? ` — ${t(`expenses.form.unitStatuses.${u.status}`, String(u.status))}` : ''
      return { value: u.id, label: `${name}${status}` }
    })
  } catch (err) {
    console.warn('Failed to load units for property', propertyId, err)
    unitOptions.value = []
  } finally {
    isLoadingUnits.value = false
  }
}

// React to property changes: clear the previously selected unit and refresh
// the unit list. Keeps the form in sync whether the user picks from the
// dropdown, lands via ?property_id=, or hydrates in edit mode.
watch(
  () => form.value.property_id,
  (next, prev) => {
    if (next !== prev) {
      // Only clear unit when the user actively changes the property — not
      // when edit-mode hydration sets it (the edit hydrator restores both
      // property_id and unit_id, and we don't want to wipe unit_id).
      if (prev !== '' && next !== prev) {
        form.value.unit_id = ''
      }
    }
    void loadUnitsForProperty(next)
  },
)

async function loadVendors() {
  isLoadingVendors.value = true
  try {
    const res = await vendorApi.listVendors({}, 1, 200)
    vendorOptions.value = (res.vendors || []).map((v) => ({
      value: v.id,
      label: v.display_name || v.id.slice(0, 8),
    }))
  } catch {
    // Non-critical
  } finally {
    isLoadingVendors.value = false
  }
}

/**
 * Owner picker — required when bearer_type === 'owner'. The backend
 * rejects approval otherwise: "BearerID (owner account ID) is required for
 * owner-bearer expenses". The POC pattern: `bearer_id` is the owner profile
 * id; the backend resolves the associated financial account internally.
 */
async function loadOwners() {
  isLoadingOwners.value = true
  try {
    const { owners } = await ownerApi.getOwners({ page: 1, page_size: 200 })
    ownerOptions.value = (owners || []).map((o) => {
      const isCompany = ['company', 'trust', 'partnership'].includes(o.owner_type)
      const name = isCompany && o.company_name
        ? o.company_name
        : `${o.first_name || ''} ${o.last_name || ''}`.trim() || o.id.slice(0, 8)
      const code = o.owner_code ? ` (${o.owner_code})` : ''
      const email = o.email ? ` — ${o.email}` : ''
      return { value: o.id, label: `${name}${code}${email}` }
    })
  } catch {
    // Non-critical — user can still pass bearer_id via query param.
  } finally {
    isLoadingOwners.value = false
  }
}

/** Renter picker — required when bearer_type === 'renter'. */
async function loadRenters() {
  isLoadingRenters.value = true
  try {
    const res = await renterApi.getRenters({ page: 1, page_size: 200 })
    // RenterListResponse nests the array under data.renters (typed by the
    // service); fall through gracefully when missing.
    const list = (res?.data?.renters ?? []) as Array<{
      id: string
      first_name?: string
      last_name?: string
      email?: string
    }>
    renterOptions.value = list.map((r) => {
      const name = `${r.first_name || ''} ${r.last_name || ''}`.trim() || r.id.slice(0, 8)
      const email = r.email ? ` — ${r.email}` : ''
      return { value: r.id, label: `${name}${email}` }
    })
  } catch {
    // Non-critical
  } finally {
    isLoadingRenters.value = false
  }
}

// ---------- Categories ----------
// Values MUST match backend `ExpenseCategory` enum
// (see internal/modules/financial/domain/expense_category.go).
const categories: { value: ExpenseCategory; labelKey: string }[] = [
  // Property operations
  { value: 'maintenance', labelKey: 'expenses.categories.maintenance' },
  { value: 'repair', labelKey: 'expenses.categories.repair' },
  { value: 'insurance', labelKey: 'expenses.categories.insurance' },
  { value: 'utilities', labelKey: 'expenses.categories.utilities' },
  { value: 'hoa_fees', labelKey: 'expenses.categories.hoa_fees' },
  { value: 'property_tax', labelKey: 'expenses.categories.property_tax' },
  { value: 'land_tax', labelKey: 'expenses.categories.land_tax' },
  { value: 'cleaning', labelKey: 'expenses.categories.cleaning' },
  { value: 'security', labelKey: 'expenses.categories.security' },
  { value: 'gardening', labelKey: 'expenses.categories.gardening' },
  // Agency management
  { value: 'office_rent', labelKey: 'expenses.categories.office_rent' },
  { value: 'software_subscription', labelKey: 'expenses.categories.software_subscription' },
  { value: 'marketing', labelKey: 'expenses.categories.marketing' },
  { value: 'professional_legal', labelKey: 'expenses.categories.professional_legal' },
  { value: 'professional_accounting', labelKey: 'expenses.categories.professional_accounting' },
  { value: 'bank_fees', labelKey: 'expenses.categories.bank_fees' },
  { value: 'office_supplies', labelKey: 'expenses.categories.office_supplies' },
  { value: 'travel', labelKey: 'expenses.categories.travel' },
  // Renter-attributable
  { value: 'damage', labelKey: 'expenses.categories.damage' },
  { value: 'late_penalty', labelKey: 'expenses.categories.late_penalty' },
  // Catch-all
  { value: 'other', labelKey: 'expenses.categories.other' },
]

const categoryOptions = computed(() =>
  categories.map((c) => ({
    value: c.value,
    label: t(c.labelKey, c.value.replace(/_/g, ' ')),
  })),
)

const bearerTypes: { value: ExpenseBearerType; labelKey: string }[] = [
  { value: 'owner', labelKey: 'expenses.bearerTypes.owner' },
  { value: 'renter', labelKey: 'expenses.bearerTypes.renter' },
  { value: 'agency', labelKey: 'expenses.bearerTypes.agency' },
  { value: 'passthrough', labelKey: 'expenses.bearerTypes.passthrough' },
]

/**
 * Default bearer per category — mirrors the backend `ExpenseCategory.DefaultBearer()`
 * method in `internal/modules/financial/domain/expense_category.go`.
 *
 * This is purely a UX hint: the backend validates the final bearer choice, but
 * the user won't have to touch it for the common case. They can still override.
 */
const defaultBearerByCategory: Record<ExpenseCategory, ExpenseBearerType> = {
  maintenance: 'owner',
  repair: 'owner',
  utilities: 'owner',
  insurance: 'owner',
  property_tax: 'owner',
  land_tax: 'owner',
  hoa_fees: 'owner',
  cleaning: 'owner',
  gardening: 'owner',
  security: 'owner',
  marketing: 'agency',
  professional_legal: 'agency',
  professional_accounting: 'agency',
  office_rent: 'agency',
  office_supplies: 'agency',
  software_subscription: 'agency',
  bank_fees: 'agency',
  travel: 'agency',
  damage: 'renter',
  late_penalty: 'renter',
  other: 'agency',
}

// Auto-suggest a bearer the first time the user picks a category, unless they
// already chose one explicitly (via query param or manual selection).
watch(
  () => form.value.category,
  (cat) => {
    if (!cat) return
    if (bearerTouched.value) return
    const suggested = defaultBearerByCategory[cat as ExpenseCategory]
    if (suggested) form.value.bearer_type = suggested
  },
)

function handleBearerChange() {
  // User intentionally set a bearer — stop auto-suggesting from now on.
  bearerTouched.value = true
  // Clear bearer_id when the type changes so we don't carry an owner id
  // into a renter-bearer slot (or vice-versa). The user will pick a new one
  // from the inline picker below.
  form.value.bearer_id = ''
}

// ---------- OCR integration ----------
// `receiptFileIds` captures files uploaded via the OCR dropzone so we can
// attach them as receipts right after the expense is created. Works even when
// OCR extracts zero fields (we still keep the upload as a proof-of-purchase).
const receiptFileIds = ref<string[]>([])

function handleOcrFileUploaded(fileId: string) {
  if (!receiptFileIds.value.includes(fileId)) {
    receiptFileIds.value.push(fileId)
  }
}

function handleOcrFeatureDisabled() {
  // Probe returned a stale "enabled"; the composable will flip the flag to
  // false on its next mount. For this render, we hide the uploader immediately.
  ocrBannerDismissed.value = true
}

const ocrBannerDismissed = ref(false)

function handleOcrApply(fields: OcrField[]) {
  const byName = new Map(fields.map((f) => [f.name, f.value]))

  // Map well-known OCR field names → form fields. Only apply when the target
  // form field is empty, so we don't clobber user input after they tweak.
  const getString = (name: string): string | null => {
    const v = byName.get(name)
    if (typeof v === 'string' && v.trim()) return v.trim()
    if (typeof v === 'number') return String(v)
    return null
  }
  const getNumber = (name: string): number | null => {
    const v = byName.get(name)
    if (typeof v === 'number' && isFinite(v)) return v
    if (typeof v === 'string') {
      const n = Number(v.replace(/[^0-9.-]/g, ''))
      if (isFinite(n) && n > 0) return n
    }
    return null
  }

  // Amount (try several candidate keys the extractors use)
  if (form.value.amount == null) {
    const amt = getNumber('amount') ?? getNumber('total') ?? getNumber('total_amount')
    if (amt != null) form.value.amount = amt
  }
  // Currency
  if (form.value.currency === 'XOF') {
    const cur = getString('currency')
    if (cur && /^[A-Z]{3}$/.test(cur)) form.value.currency = cur
  }
  // Tax amount
  if (form.value.tax_amount == null) {
    const tax = getNumber('tax') ?? getNumber('tax_amount') ?? getNumber('vat')
    if (tax != null) form.value.tax_amount = tax
  }
  // Vendor name → description hint
  if (!form.value.description.trim()) {
    const vendor = getString('vendor') ?? getString('vendor_name') ?? getString('merchant')
    if (vendor) form.value.description = vendor
  }
  // Reference / invoice number
  if (!form.value.reference) {
    const ref = getString('invoice_number') ?? getString('reference') ?? getString('receipt_number')
    if (ref) form.value.reference = ref
  }
  // Incurred date — accept ISO-ish strings (YYYY-MM-DD) or parseable dates
  const rawDate = getString('date') ?? getString('invoice_date')
  if (rawDate) {
    const iso = /^\d{4}-\d{2}-\d{2}/.test(rawDate)
      ? rawDate.slice(0, 10)
      : (() => {
          const d = new Date(rawDate)
          return isNaN(d.getTime()) ? null : d.toISOString().split('T')[0]
        })()
    if (iso) form.value.incurred_date = iso
  }

  toast.success({ key: 'toasts.expense.ocrApplied', fallback: 'Fields applied from receipt' })
}

// ---------- Validation ----------
const isSubmitting = ref(false)

// Owner and renter bearers must have a concrete bearer_id picked. Agency
// and passthrough don't need one (tenant's agency account is implicit;
// passthrough flows resolve at posting time).
const bearerIdRequired = computed(
  () => form.value.bearer_type === 'owner' || form.value.bearer_type === 'renter',
)

const canSubmitForm = computed(() => {
  return (
    !!form.value.category &&
    !!form.value.description.trim() &&
    form.value.amount != null &&
    form.value.amount > 0 &&
    !!form.value.bearer_type &&
    !!form.value.incurred_date &&
    (!bearerIdRequired.value || !!form.value.bearer_id) &&
    !isSubmitting.value
  )
})

// ---------- Submit ----------
async function handleSubmit() {
  if (!canSubmitForm.value) return
  isSubmitting.value = true
  store.clearError()

  try {
    if (isEditMode.value && editingExpenseId.value) {
      // Update path — backend only accepts the subset below.
      const updatePayload: UpdateExpenseRequest = {
        description: form.value.description.trim(),
        reference: form.value.reference || undefined,
        amount: {
          amount: form.value.amount!,
          currency: form.value.currency,
        },
        tax_amount:
          form.value.tax_amount != null && form.value.tax_amount > 0
            ? { amount: form.value.tax_amount, currency: form.value.currency }
            : undefined,
        due_date: form.value.due_date || undefined,
        subcategory: form.value.subcategory || undefined,
        metadata: form.value.notes ? { notes: form.value.notes } : undefined,
      }
      await store.update(editingExpenseId.value, updatePayload)
      toast.success({
        key: 'toasts.expense.updated',
        fallback: 'Expense updated successfully',
      })
      router.push({ name: 'expense-detail', params: { id: editingExpenseId.value } })
      return
    }

    // Create path
    const payload: CreateExpenseRequest = {
      category: form.value.category as ExpenseCategory,
      subcategory: form.value.subcategory || undefined,
      description: form.value.description.trim(),
      reference: form.value.reference || undefined,
      amount: {
        amount: form.value.amount!,
        currency: form.value.currency,
      },
      tax_amount:
        form.value.tax_amount != null && form.value.tax_amount > 0
          ? { amount: form.value.tax_amount, currency: form.value.currency }
          : undefined,
      bearer_type: form.value.bearer_type as ExpenseBearerType,
      bearer_id: form.value.bearer_id || undefined,
      property_id: form.value.property_id || undefined,
      unit_id: form.value.unit_id || undefined,
      vendor_id: form.value.vendor_id || undefined,
      incurred_date: form.value.incurred_date,
      due_date: form.value.due_date || undefined,
      metadata: form.value.notes ? { notes: form.value.notes } : undefined,
    }

    const created = await store.create(payload)

    // Attach any receipts uploaded through the OCR dropzone. Best-effort: if
    // the backend rejects one we still land the user on the detail page and
    // surface a softer toast rather than failing the whole submission.
    if (receiptFileIds.value.length > 0) {
      const failed: string[] = []
      for (const fid of receiptFileIds.value) {
        try {
          await store.attachReceipt(created.id, fid)
        } catch {
          failed.push(fid)
        }
      }
      if (failed.length > 0) {
        toast.error({
          key: 'toasts.expense.receiptAttachPartial',
          fallback: 'Expense saved, but some receipts could not be attached',
        })
      }
    }

    toast.success({
      key: 'toasts.expense.recorded',
      fallback: 'Expense recorded successfully',
    })
    router.push({ name: 'expense-detail', params: { id: created.id } })
  } catch (err) {
    toast.error(friendlyApiError(err))
  } finally {
    isSubmitting.value = false
  }
}

function handleCancel() {
  router.push({ name: 'expenses' })
}

// ---------- Token-based classes (mirrors ExpensesListPage) ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-4 py-2.5 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const inputClass =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const selectClass =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const textareaClass =
  'w-full min-h-[100px] rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring resize-y'

const labelClass = 'block text-sm font-medium text-foreground'
</script>

<template>
  <div class="max-w-3xl mx-auto space-y-6">
    <!-- Header -->
    <PageHeader
      :title="isEditMode
        ? t('expenses.actions.edit', 'Edit expense')
        : t('expenses.actions.create', 'Record expense')"
      :description="isEditMode
        ? t('expenses.editDescription', 'Update the editable fields on this draft expense.')
        : t('expenses.createDescription', 'Create a new expense record.')"
      :breadcrumbs="[
        { label: t('expenses.title', 'Expenses'), path: '/expenses' },
        {
          label: isEditMode
            ? t('expenses.actions.edit', 'Edit expense')
            : t('expenses.actions.create', 'Record expense'),
        },
      ]"
    >
      <template #actions>
        <button type="button" :class="btnSecondary" @click="handleCancel">
          <ArrowLeft class="w-4 h-4" />
          {{ t('common.cancel', 'Cancel') }}
        </button>
      </template>
    </PageHeader>

    <!--
      Edit mode banner — only a subset of fields are editable on the
      backend (description, reference, amount, tax, due_date, subcategory,
      metadata). The other fields are still rendered for context but
      disabled. Bearer cannot be changed here; use delete + recreate or
      ask the backend team for a bearer-update flow.
    -->
    <div
      v-if="isEditMode"
      class="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900"
    >
      <p class="font-semibold mb-0.5">
        {{ t('expenses.edit.limitedFieldsTitle', 'Limited editing') }}
      </p>
      <p class="text-amber-800/90">
        {{
          t(
            'expenses.edit.limitedFieldsHint',
            'Only description, reference, amount, tax, due date, subcategory, and notes can be changed. Bearer, category, property, vendor, and incurred date are fixed once recorded — delete and recreate the expense to change them.',
          )
        }}
      </p>
    </div>

    <div v-if="isLoadingExpense" class="rounded-lg border border-border bg-card p-6 text-sm text-muted-foreground">
      {{ t('common.labels.loading', 'Loading…') }}
    </div>

    <!-- Form card -->
    <div class="rounded-xl border border-border bg-card shadow-sm">
      <div class="p-6 space-y-6">
        <!-- Card heading -->
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-700/10">
            <Receipt class="w-5 h-5 text-primary-700" />
          </div>
          <div>
            <h2 class="text-lg font-semibold text-foreground">
              {{ t('expenses.expenseDetails', 'Expense Details') }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{ t('expenses.fillInExpenseInfo', 'Fill in the expense information') }}
            </p>
          </div>
        </div>

        <!-- Error banner -->
        <div
          v-if="store.error"
          class="flex items-center gap-3 rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive"
        >
          <AlertCircle class="w-4 h-4 shrink-0" />
          <span>{{ store.error }}</span>
        </div>

        <!-- OCR quick-scan (feature-flagged) -->
        <section
          v-if="isOcrEnabled && !ocrBannerDismissed"
          class="space-y-2"
          :aria-label="t('expenses.form.ocrSection', 'Scan receipt')"
        >
          <div class="flex items-center gap-2">
            <ScanLine class="w-4 h-4 text-primary-700" />
            <h3 class="text-sm font-semibold text-foreground">
              {{ t('expenses.form.ocrSection', 'Scan receipt') }}
            </h3>
            <span class="text-xs text-muted-foreground">
              {{ t('expenses.form.ocrOptional', '(optional — auto-fills fields)') }}
            </span>
          </div>
          <OCRUploader
            document-type="receipt"
            :language="ocrLanguage"
            @file-uploaded="handleOcrFileUploaded"
            @apply="handleOcrApply"
            @feature-disabled="handleOcrFeatureDisabled"
          />
        </section>

        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- ━━━ Section: Classification ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold text-foreground uppercase tracking-wider">
              {{ t('expenses.form.classification', 'Classification') }}
            </legend>

            <!-- Category -->
            <div class="space-y-1.5">
              <label for="category" :class="labelClass">
                {{ t('expenses.form.category', 'Category') }}
                <span class="text-destructive">*</span>
              </label>
              <SearchableSelect
                v-model="form.category"
                :options="categoryOptions"
                :placeholder="t('expenses.form.selectCategory', 'Select a category...')"
                :search-placeholder="t('expenses.form.searchCategory', 'Search categories...')"
                :disabled="isEditMode"
                required
              />
            </div>

            <!-- Bearer type -->
            <div class="space-y-1.5">
              <label for="bearer_type" :class="labelClass">
                {{ t('expenses.table.bearer', 'Bearer') }}
                <span class="text-destructive">*</span>
              </label>
              <select
                id="bearer_type"
                v-model="form.bearer_type"
                :class="selectClass"
                :disabled="isEditMode"
                required
                @change="handleBearerChange"
              >
                <option v-for="bt in bearerTypes" :key="bt.value" :value="bt.value">
                  {{ t(bt.labelKey, bt.value) }}
                </option>
              </select>
              <p class="text-xs text-muted-foreground">
                {{ t('expenses.form.bearerHint', 'Who bears the cost of this expense?') }}
              </p>
            </div>

            <!--
              Bearer entity picker — appears only for owner / renter bearers.
              The backend rejects approval if bearer_type === 'owner' has no
              bearer_id ("BearerID required for owner-bearer expenses").
              For agency bearers, the tenant's agency account is implicit
              and no picker is needed.
            -->
            <div v-if="form.bearer_type === 'owner'" class="space-y-1.5">
              <label :class="labelClass">
                {{ t('expenses.form.bearerOwner', 'Owner') }}
                <span class="text-destructive">*</span>
              </label>
              <SearchableSelect
                v-model="form.bearer_id"
                :options="ownerOptions"
                :placeholder="t('expenses.form.selectOwner', 'Select owner...')"
                :search-placeholder="t('expenses.form.searchOwner', 'Search owners...')"
                :loading="isLoadingOwners"
                :disabled="isEditMode"
              />
              <p class="text-xs text-muted-foreground">
                {{ t('expenses.form.ownerBearerHint', 'Required: which owner bears this expense.') }}
              </p>
            </div>

            <div v-else-if="form.bearer_type === 'renter'" class="space-y-1.5">
              <label :class="labelClass">
                {{ t('expenses.form.bearerRenter', 'Renter') }}
                <span class="text-destructive">*</span>
              </label>
              <SearchableSelect
                v-model="form.bearer_id"
                :options="renterOptions"
                :placeholder="t('expenses.form.selectRenter', 'Select renter...')"
                :search-placeholder="t('expenses.form.searchRenter', 'Search renters...')"
                :loading="isLoadingRenters"
                :disabled="isEditMode"
              />
              <p class="text-xs text-muted-foreground">
                {{ t('expenses.form.renterBearerHint', 'Required: which renter bears this expense.') }}
              </p>
            </div>
          </fieldset>

          <!-- ━━━ Section: Details ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold text-foreground uppercase tracking-wider">
              {{ t('expenses.form.details', 'Details') }}
            </legend>

            <!-- Description -->
            <div class="space-y-1.5">
              <label for="description" :class="labelClass">
                {{ t('expenses.form.description', 'Description') }}
                <span class="text-destructive">*</span>
              </label>
              <textarea
                id="description"
                v-model="form.description"
                :class="textareaClass"
                :placeholder="t('expenses.form.descriptionPlaceholder', 'Enter expense description...')"
                required
              />
            </div>

            <!-- Amount + Currency (2-col) -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label for="amount" :class="labelClass">
                  {{ t('expenses.form.amount', 'Amount') }}
                  <span class="text-destructive">*</span>
                </label>
                <input
                  id="amount"
                  v-model.number="form.amount"
                  type="number"
                  min="0"
                  step="1"
                  :class="inputClass"
                  :placeholder="t('expenses.form.amountPlaceholder', '0')"
                  required
                />
              </div>
              <div class="space-y-1.5">
                <label for="currency" :class="labelClass">
                  {{ t('expenses.form.currency', 'Currency') }}
                </label>
                <select id="currency" v-model="form.currency" :class="selectClass">
                  <option value="XOF">XOF (FCFA)</option>
                  <option value="XAF">XAF (FCFA)</option>
                  <option value="EUR">EUR</option>
                  <option value="USD">USD</option>
                  <option value="GBP">GBP</option>
                </select>
              </div>
            </div>

            <!-- Tax amount (optional) -->
            <div class="space-y-1.5">
              <label for="tax_amount" :class="labelClass">
                {{ t('expenses.form.taxAmount', 'Tax amount (optional)') }}
              </label>
              <input
                id="tax_amount"
                v-model.number="form.tax_amount"
                type="number"
                min="0"
                step="1"
                :class="inputClass"
                :placeholder="t('expenses.form.taxAmountPlaceholder', '0')"
              />
            </div>

            <!-- Reference -->
            <div class="space-y-1.5">
              <label for="reference" :class="labelClass">
                {{ t('expenses.form.reference', 'Reference / Invoice number') }}
              </label>
              <input
                id="reference"
                v-model="form.reference"
                type="text"
                :class="inputClass"
                :placeholder="t('expenses.form.referencePlaceholder', 'INV-2026-001')"
              />
            </div>
          </fieldset>

          <!-- ━━━ Section: Dates ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold text-foreground uppercase tracking-wider">
              {{ t('expenses.form.dates', 'Dates') }}
            </legend>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label :class="labelClass">
                  {{ t('expenses.form.incurredDate', 'Incurred date') }}
                  <span class="text-destructive">*</span>
                </label>
                <DatePicker
                  v-model="form.incurred_date"
                  :placeholder="t('expenses.form.selectDate', 'Select date')"
                  :disabled="isEditMode"
                />
              </div>
              <div class="space-y-1.5">
                <label :class="labelClass">
                  {{ t('expenses.form.dueDate', 'Due date (optional)') }}
                </label>
                <DatePicker
                  v-model="form.due_date"
                  :placeholder="t('expenses.form.selectDate', 'Select date')"
                />
              </div>
            </div>
          </fieldset>

          <!-- ━━━ Section: Linked records ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold text-foreground uppercase tracking-wider">
              {{ t('expenses.form.linkedRecords', 'Linked records') }}
            </legend>

            <!-- Property -->
            <div class="space-y-1.5">
              <label :class="labelClass">
                {{ t('expenses.form.property', 'Property') }}
              </label>
              <SearchableSelect
                v-model="form.property_id"
                :options="propertyOptions"
                :placeholder="t('expenses.form.selectProperty', 'Select property...')"
                :search-placeholder="t('expenses.form.searchProperty', 'Search properties...')"
                :loading="isLoadingProperties"
                :disabled="isEditMode"
              />
            </div>

            <!-- Unit (buildings/concessions) — only meaningful once a property
                 is picked. We mirror the PoC pattern: loading state →
                 single-unit hint → searchable dropdown. -->
            <div class="space-y-1.5">
              <label :class="labelClass">
                {{ t('expenses.form.unit', 'Unit') }}
                <span class="ml-1 text-xs font-normal text-muted-foreground">
                  {{ t('common.optional', '(optional)') }}
                </span>
              </label>
              <div
                v-if="!form.property_id"
                class="w-full rounded-md border border-input bg-muted/30 px-3 py-2 text-sm text-muted-foreground"
              >
                {{ t('expenses.form.unitSelectPropertyFirst', 'Select a property first') }}
              </div>
              <div
                v-else-if="isLoadingUnits"
                class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-muted-foreground flex items-center gap-2"
              >
                <Loader2 class="w-3.5 h-3.5 animate-spin" />
                {{ t('common.loading', 'Loading...') }}
              </div>
              <div
                v-else-if="hasNoUnits"
                class="w-full rounded-md border border-input bg-muted/30 px-3 py-2 text-sm text-muted-foreground"
              >
                {{ t('expenses.form.unitSingleUnit', 'This property has no separate units.') }}
              </div>
              <SearchableSelect
                v-else
                v-model="form.unit_id"
                :options="unitOptions"
                :placeholder="t('expenses.form.selectUnit', 'Select unit...')"
                :search-placeholder="t('expenses.form.searchUnit', 'Search units...')"
                :disabled="isEditMode"
              />
            </div>

            <!-- Vendor -->
            <div class="space-y-1.5">
              <label :class="labelClass">
                {{ t('expenses.form.vendor', 'Vendor') }}
              </label>
              <SearchableSelect
                v-model="form.vendor_id"
                :options="vendorOptions"
                :placeholder="t('expenses.form.selectVendor', 'Select vendor...')"
                :search-placeholder="t('expenses.form.searchVendor', 'Search vendors...')"
                :loading="isLoadingVendors"
                :disabled="isEditMode"
              />
            </div>
          </fieldset>

          <!-- ━━━ Section: Notes ━━━ -->
          <fieldset class="space-y-4">
            <legend class="text-sm font-semibold text-foreground uppercase tracking-wider">
              {{ t('expenses.form.additionalInfo', 'Additional information') }}
            </legend>

            <div class="space-y-1.5">
              <label for="notes" :class="labelClass">
                {{ t('expenses.form.notes', 'Notes') }}
              </label>
              <textarea
                id="notes"
                v-model="form.notes"
                :class="[textareaClass, 'min-h-[80px]']"
                :placeholder="t('expenses.form.notesPlaceholder', 'Additional notes...')"
              />
            </div>
          </fieldset>

          <!-- ━━━ Actions ━━━ -->
          <div class="flex items-center justify-end gap-3 border-t border-border pt-6">
            <button type="button" :class="btnSecondary" :disabled="isSubmitting" @click="handleCancel">
              {{ t('common.cancel', 'Cancel') }}
            </button>
            <button type="submit" :class="btnPrimary" :disabled="!canSubmitForm">
              <Loader2 v-if="isSubmitting" class="w-4 h-4 animate-spin" />
              <Receipt v-else class="w-4 h-4" />
              {{
                isSubmitting
                  ? (isEditMode
                      ? t('expenses.form.saving', 'Saving...')
                      : t('expenses.form.recording', 'Recording...'))
                  : (isEditMode
                      ? t('expenses.form.saveChanges', 'Save changes')
                      : t('expenses.form.submit', 'Record Expense'))
              }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
