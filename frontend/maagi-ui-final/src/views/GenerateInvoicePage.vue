<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  ArrowLeft,
  ArrowRight,
  Loader2,
  Eye,
  CheckCircle,
  AlertCircle,
  FileText,
  Check,
} from 'lucide-vue-next'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { documentApi, type GenerateDocumentRequest } from '@/services/documentApi'
import { normalizePropertyAddressForTemplate } from '@/services/invoiceApi'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { renterApi } from '@/services/renterApi'
import { leaseApi, getLeaseDisplayLabel, type LeaseInvoicePreview } from '@/services/leaseApi'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'
import { useOnboardingTourStore } from '@/stores/onboardingTour'
import type { Renter, Property, Owner } from '@/types'
import type { Lease } from '@/services/leaseApi'
import type { TemplateField } from '@/types/template'
import type { PaymentTerms } from '@/types/invoice'
import { getPaymentTerms, calculateFirstPayment, calculateRegularPayment } from '@/types/invoice'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const favoriteStore = useFavoriteTemplatesStore()
const route = useRoute()
const { t } = useTranslation()
const toast = useToast()
const defaultTemplateForType = ref<{ id: string; name: string } | null>(null)
const DOCUMENT_TYPE = 'invoice' as const

const breadcrumbItems = [
  { label: t('documents.title', 'Documents') },
  { label: t('documents.generate.title', 'Generate Document') },
  { label: t('invoices.generateInvoice', 'Invoice') },
]

// Fields we auto-fill from renter + lease + invoice details; the rest are "left to fill"
const AUTO_FILLED_FIELDS = new Set([
  'invoiceNumber',
  'invoice_number',
  'invoiceDate',
  'invoice_date',
  'dueDate',
  'due_date',
  'renter',
  'owner',
  'property',
  'customer',
  'items',
  'total',
  'subtotal',
  'currency',
  'taxAmount',
  'amountPaid',
  'balanceDue',
  'status',
  'notes',
])

const SYSTEM_INJECTED_FIELDS = new Set(['brand'])

// Step management
const currentStep = ref(1)
const fieldsLeftToFill = computed(() =>
  templateFields.value.filter(
    (f) => !AUTO_FILLED_FIELDS.has(f.name) && !SYSTEM_INJECTED_FIELDS.has(f.name),
  ),
)
const hasFieldsToFillStep = computed(() => fieldsLeftToFill.value.length > 0)
const totalSteps = computed(
  () => 3 + (hasFieldsToFillStep.value ? 1 : 0) + (hasMultipleDefaults.value ? 1 : 0),
)
const stepLabels = computed(() => {
  const base: string[] = []
  if (hasMultipleDefaults.value) {
    base.push(t('documents.generate.selectTemplateStep', 'Select Template'))
  }
  base.push(
    t('invoices.steps.renter', 'Select Renter'),
    t('invoices.steps.leaseAndDetails', 'Lease & Invoice Details'),
  )
  if (hasFieldsToFillStep.value) {
    base.push(t('invoices.steps.fillTemplateFields', 'Fill template fields'))
  }
  base.push(t('invoices.steps.review', 'Review & Generate'))
  return base
})
const reviewStepIndex = computed(() => totalSteps.value)

// Form data
const formData = reactive<{
  renter_id: string
  lease_id: string
  invoice_date: string
  due_date: string
  is_first_payment: boolean
  country_code: string
  monthly_rent: number
  notes: string
  templateFieldValues: Record<string, unknown>
}>({
  renter_id: '',
  lease_id: '',
  invoice_date: new Date().toISOString().split('T')[0] || '',
  due_date: '',
  is_first_payment: false,
  country_code: 'CI',
  monthly_rent: 0,
  notes: '',
  templateFieldValues: {},
})

// Data
const renters = ref<Renter[]>([])
const selectedRenter = ref<Renter | null>(null)
const renterLeases = ref<Lease[]>([])
const selectedLease = ref<Lease | null>(null)
const selectedProperty = ref<Property | null>(null)
const selectedOwner = ref<Owner | null>(null)
const isLoadingData = ref(true)
const isLoadingLeases = ref(false)
/** Invoice line items from GET /rental/leases/:id/invoice-preview when available (backend source of truth) */
const leaseInvoicePreview = ref<LeaseInvoicePreview | null>(null)
const isLoadingLeasePreview = ref(false)

// Document templates (include is_default for multiple-defaults step)
type TemplateItem = { id?: string; template_id?: string; name: string; is_default?: boolean; IsDefault?: boolean }
const availableDocumentTemplates = ref<TemplateItem[]>([])
const selectedDocumentTemplateId = ref<string>('')
const defaultTemplates = computed(() =>
  availableDocumentTemplates.value.filter((t) => t.is_default || t.IsDefault),
)
const hasMultipleDefaults = computed(() => defaultTemplates.value.length > 1)
const isLoadingTemplates = ref(false)
const templateFields = ref<TemplateField[]>([])
const selectedTemplatePreview = ref<string>('')
const isLoadingPreview = ref(false)
const showPreview = ref(false)

// UI state
const isSubmitting = ref(false)
const showSuccess = ref(false)
const showError = ref(false)
const errorMessage = ref('')

const paymentTerms = ref<PaymentTerms>(getPaymentTerms('CI'))

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 1:
      return hasMultipleDefaults.value
        ? !!selectedDocumentTemplateId.value
        : !!formData.renter_id
    case 2:
      return hasMultipleDefaults.value
        ? !!formData.renter_id
        : !!formData.lease_id && !!formData.invoice_date && !!formData.due_date
    case 3:
      return hasMultipleDefaults.value
        ? !!formData.lease_id && !!formData.invoice_date && !!formData.due_date
        : true
    default:
      return true
  }
})

// Compute due date from invoice date + grace period
watch(
  () => [formData.invoice_date, formData.is_first_payment, paymentTerms.value],
  () => {
    if (!formData.invoice_date) {
      formData.due_date = ''
      return
    }
    const invoiceDate = new Date(formData.invoice_date)
    const graceDays = paymentTerms.value.grace_period_days ?? 5
    invoiceDate.setDate(invoiceDate.getDate() + graceDays)
    formData.due_date = invoiceDate.toISOString().split('T')[0] ?? ''
  },
)

watch(
  () => formData.renter_id,
  async (renterId) => {
    if (!renterId) {
      selectedRenter.value = null
      renterLeases.value = []
      selectedLease.value = null
      formData.lease_id = ''
      return
    }
    isLoadingLeases.value = true
    try {
      const [renter, leases] = await Promise.all([
        renterApi.getRenterById(renterId),
        leaseApi.getLeasesByRenter(renterId),
      ])
      selectedRenter.value = renter
      renterLeases.value = Array.isArray(leases) ? leases : []
      if (renterLeases.value.length === 1) {
        formData.lease_id = renterLeases.value[0]?.id || ''
      } else {
        formData.lease_id = ''
      }
    } catch (error) {
      console.error('Failed to load renter data:', error)
      toast.error({
        key: 'invoices.errors.loadRenter',
        fallback: 'Failed to load renter information',
      })
    } finally {
      isLoadingLeases.value = false
    }
  },
)

watch(
  () => formData.lease_id,
  async (leaseId) => {
    if (!leaseId || !renterLeases.value.length) {
      selectedLease.value = null
      selectedProperty.value = null
      selectedOwner.value = null
      formData.monthly_rent = 0
      leaseInvoicePreview.value = null
      return
    }
    const lease = renterLeases.value.find((l) => l.id === leaseId)
    selectedLease.value = lease ?? null
    if (lease) {
      const rentAmount = typeof lease.monthly_rent === 'object' && lease.monthly_rent?.amount != null
        ? lease.monthly_rent.amount
        : (lease as { monthly_rent?: { amount: number } }).monthly_rent?.amount ?? 0
      formData.monthly_rent = rentAmount
      try {
        const [prop, owner] = await Promise.all([
          lease.property_id ? propertyApi.getPropertyById(lease.property_id) : Promise.resolve(null),
          lease.landlord_id ? ownerApi.getOwnerById(lease.landlord_id) : Promise.resolve(null),
        ])
        selectedProperty.value = prop ?? null
        selectedOwner.value = owner ?? null
      } catch (e) {
        console.warn('Failed to load property/owner from lease:', e)
      }
    }
    leaseInvoicePreview.value = null
  },
)

// Fetch lease invoice-preview when lease + month are set (backend source of truth for line items)
watch(
  () => [formData.lease_id, formData.invoice_date] as const,
  async ([leaseId, invoiceDate]) => {
    if (!leaseId || !invoiceDate || invoiceDate.length < 7) {
      leaseInvoicePreview.value = null
      return
    }
    const month = invoiceDate.slice(0, 7)
    isLoadingLeasePreview.value = true
    leaseInvoicePreview.value = null
    try {
      const preview = await leaseApi.getLeaseInvoicePreview(leaseId, month)
      leaseInvoicePreview.value = preview
    } catch (e) {
      console.warn('Lease invoice preview not available:', e)
    } finally {
      isLoadingLeasePreview.value = false
    }
  },
)

onMounted(async () => {
  await loadDocumentTemplates()

  isLoadingData.value = true
  try {
    const res = await renterApi.getRenters({ page_size: 100 })
    renters.value = res.data?.renters ?? []
  } catch (error) {
    console.error('Failed to load renters:', error)
    toast.error({
      key: 'invoices.errors.loadRenters',
      fallback: 'Failed to load renters',
    })
  } finally {
    isLoadingData.value = false
  }

  const renterIdFromQuery = route.query.renterId
  if (renterIdFromQuery && typeof renterIdFromQuery === 'string' && renterIdFromQuery.trim()) {
    formData.renter_id = renterIdFromQuery.trim()
  }
})

// Build invoice data for preview and generation (same shape as InvoiceGenerationPage fallback).
// Prefer lease invoice-preview from backend when available (line items, subtotal, total).
function buildInvoiceData(): Record<string, unknown> {
  const terms = paymentTerms.value
  let items: Array<{ name: string; quantity: number; unitPrice: number; taxAmount: number; totalAmount: number }> = []
  let total = 0
  let currency = 'XOF'
  let dueDateFromPreview: string | null = null

  const preview = leaseInvoicePreview.value
  if (preview?.items?.length && preview.subtotal_amount != null && preview.total_amount != null) {
    items = preview.items.map((it) => {
      const unitPrice = it.unit_price?.amount ?? 0
      const totalAmount = it.quantity * unitPrice
      return {
        name: it.description || 'Line item',
        quantity: it.quantity,
        unitPrice,
        taxAmount: 0,
        totalAmount,
      }
    })
    total = preview.total_amount.amount
    currency = preview.total_amount.currency || currency
    dueDateFromPreview = (preview.due_date
      ? (preview.due_date.includes('T') ? preview.due_date.split('T')[0] : preview.due_date.slice(0, 10))
      : (formData.invoice_date ? (formData.invoice_date.includes('T') ? formData.invoice_date.split('T')[0] : formData.invoice_date.slice(0, 10)) : null)) ?? null
  } else if (formData.is_first_payment) {
    const calc = calculateFirstPayment(formData.monthly_rent, terms)
    items = [
      { name: `Advance Rent - ${terms.advance_months} months`, quantity: terms.advance_months, unitPrice: formData.monthly_rent, taxAmount: 0, totalAmount: calc.advancePayment },
      { name: 'Current Month Rent', quantity: 1, unitPrice: formData.monthly_rent, taxAmount: 0, totalAmount: calc.currentMonth },
      { name: `Security Deposit - ${terms.security_deposit_months} month`, quantity: terms.security_deposit_months, unitPrice: formData.monthly_rent, taxAmount: 0, totalAmount: calc.securityDeposit },
    ]
    total = calc.total
  } else {
    const calc = calculateRegularPayment(formData.monthly_rent, terms)
    items = [{ name: 'Monthly Rent', quantity: 1, unitPrice: formData.monthly_rent, taxAmount: 0, totalAmount: calc }]
    total = calc
  }

  const invoiceDate = formData.invoice_date?.includes('T') ? formData.invoice_date.split('T')[0] : formData.invoice_date ?? ''
  const dueDate = dueDateFromPreview ?? (formData.due_date?.includes('T') ? formData.due_date.split('T')[0] : formData.due_date ?? '')
  const invoiceNumber = `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-6)}`

  const ownerData = selectedOwner.value
    ? {
        name: `${selectedOwner.value.first_name} ${selectedOwner.value.last_name}`,
        companyName: selectedOwner.value.company_name,
        phone: selectedOwner.value.phone,
        email: selectedOwner.value.email,
        address: selectedOwner.value.address ? { street: selectedOwner.value.address.street, city: selectedOwner.value.address.city, region: selectedOwner.value.address.region, country: selectedOwner.value.address.country, postal_code: selectedOwner.value.address.postal_code } : undefined,
      }
    : undefined

  const renterData = selectedRenter.value
    ? {
        name: `${selectedRenter.value.first_name} ${selectedRenter.value.last_name}`,
        companyName: selectedRenter.value.company_name,
        phone: selectedRenter.value.phone,
        email: selectedRenter.value.email,
        address: selectedRenter.value.address ? { street: selectedRenter.value.address.street, city: selectedRenter.value.address.city, region: selectedRenter.value.address.region, country: selectedRenter.value.address.country, postal_code: selectedRenter.value.address.postal_code } : undefined,
      }
    : undefined

  const rawAddress = selectedProperty.value?.address
  const addressForTemplate = normalizePropertyAddressForTemplate(rawAddress)
  const addressDisplay =
    typeof addressForTemplate === 'string'
      ? addressForTemplate
      : addressForTemplate
        ? [addressForTemplate.street, addressForTemplate.district, addressForTemplate.city, addressForTemplate.country].filter(Boolean).join(', ')
        : undefined

  const propertyData = selectedProperty.value
    ? {
        title: selectedProperty.value.title,
        property_code: selectedProperty.value.property_code,
        address: addressDisplay,
        city: undefined,
      }
    : undefined

  // Build customer data from renter (the invoice recipient)
  const customerData = selectedRenter.value
    ? {
        name: `${selectedRenter.value.first_name} ${selectedRenter.value.last_name}`.trim(),
        company: selectedRenter.value.company_name || '',
        address: selectedRenter.value.address?.street || '',
        city: selectedRenter.value.address?.city || '',
        state: selectedRenter.value.address?.region || '',
        zipCode: selectedRenter.value.address?.postal_code || '',
        email: selectedRenter.value.email || '',
        phone: selectedRenter.value.phone || '',
      }
    : undefined

  // Document title using POC naming convention: "{Type} - {Entity} - {Period}"
  // e.g. "Rental Invoice - John Doe - 2026-04". Falls back gracefully when
  // renter or invoice month is missing.
  const invoicePeriod = invoiceDate ? invoiceDate.slice(0, 7) : ''
  const invoiceEntityLabel = renterData?.name || ''
  const invoiceTitle = invoiceEntityLabel && invoicePeriod
    ? `Rental Invoice - ${invoiceEntityLabel} - ${invoicePeriod}`
    : `Rental Invoice${invoicePeriod ? ` - ${invoicePeriod}` : ''}`

  const base: Record<string, unknown> = {
    title: invoiceTitle,
    invoiceNumber,
    invoiceDate,
    dueDate,
    status: 'unpaid',
    isPaid: false,
    currency,
    items,
    subtotal: total,
    taxAmount: 0,
    total,
    amountPaid: 0,
    balanceDue: total,
    owner: ownerData,
    renter: renterData,
    customer: customerData,
    property: propertyData,
    notes: formData.notes || undefined,
  }

  for (const f of fieldsLeftToFill.value) {
    const val = formData.templateFieldValues[f.name]
    if (val !== undefined && val !== null) base[f.name] = val
  }
  return base
}

function ensureTemplateFieldValuesInit() {
  const base = buildInvoiceData()
  for (const f of fieldsLeftToFill.value) {
    if (formData.templateFieldValues[f.name] === undefined) {
      const v = base[f.name]
      formData.templateFieldValues[f.name] = typeof v === 'object' && v !== null ? { ...(v as object) } : v
    }
  }
}

// Load default template + fields first (same as GenerateStatementPage), then template list for fallback
async function loadDocumentTemplates() {
  isLoadingTemplates.value = true
  defaultTemplateForType.value = null
  templateFields.value = []
  selectedDocumentTemplateId.value = ''
  let defaultTemplate: { id?: string; template_id?: string; name?: string } | null = null
  try {
    const result = await documentApi.getDefaultTemplateWithFields(DOCUMENT_TYPE)
    defaultTemplate = result.template
    const fields = result.fields ?? []
    if (defaultTemplate) {
      const id = defaultTemplate.id ?? defaultTemplate.template_id ?? ''
      const name = defaultTemplate.name ?? ''
      defaultTemplateForType.value = { id, name }
      selectedDocumentTemplateId.value = id
      templateFields.value = fields
    }

    const response = await documentApi.listTemplates(DOCUMENT_TYPE)
    const templates = (response.templates ?? response.Templates ?? []) as TemplateItem[]
    // Only list default template(s) for invoice on generate flow, not all templates
    const defaultsOnly = templates.filter((t) => t.is_default === true || t.IsDefault === true)
    availableDocumentTemplates.value = favoriteStore.sortWithFavoritesFirst(defaultsOnly)
    // When no default from GET /templates/default/invoice, use template with is_default: true, else first
    if (!defaultTemplate && defaultsOnly.length) {
      const fallback = defaultsOnly[0]
      if (fallback) {
        selectedDocumentTemplateId.value = fallback.id ?? fallback.template_id ?? ''
      }
    }
    if (selectedDocumentTemplateId.value && selectedRenter.value && selectedLease.value) {
      await loadTemplatePreview(selectedDocumentTemplateId.value)
    }
  } catch (error) {
    console.error('Failed to load document templates:', error)
  } finally {
    isLoadingTemplates.value = false
  }
}

async function loadTemplatePreview(templateId: string) {
  if (!templateId) {
    selectedTemplatePreview.value = ''
    showPreview.value = false
    return
  }
  isLoadingPreview.value = true
  showPreview.value = true
  try {
    const data = buildInvoiceData()
    const response = await documentApi.previewTemplate(templateId, { data })
    selectedTemplatePreview.value = response.html ?? ''
  } catch (error) {
    console.error('Failed to load template preview:', error)
    selectedTemplatePreview.value = ''
  } finally {
    isLoadingPreview.value = false
  }
}

watch(
  () => [selectedDocumentTemplateId.value, selectedRenter.value, selectedLease.value, formData.invoice_date, formData.due_date, formData.is_first_payment, formData.monthly_rent],
  () => {
    if (selectedDocumentTemplateId.value && selectedRenter.value && selectedLease.value) {
      loadTemplatePreview(selectedDocumentTemplateId.value)
    }
  },
)

watch(selectedDocumentTemplateId, async (id) => {
  if (!id || defaultTemplateForType.value?.id === id) return
  try {
    const full = await documentApi.getTemplate(id)
    templateFields.value = full.fields ?? []
  } catch {
    templateFields.value = []
  }
})

const fillStepIndex = computed(() =>
  hasFieldsToFillStep.value ? (hasMultipleDefaults.value ? 4 : 3) : -1,
)
const nextStep = () => {
  if (currentStep.value < totalSteps.value && canProceed.value) {
    const next = currentStep.value + 1
    if (fillStepIndex.value >= 0 && next === fillStepIndex.value) {
      ensureTemplateFieldValuesInit()
    }
    currentStep.value = next
    if (currentStep.value === reviewStepIndex.value && selectedDocumentTemplateId.value) {
      loadTemplatePreview(selectedDocumentTemplateId.value)
    }
  }
}

const prevStep = () => {
  if (currentStep.value > 1) currentStep.value--
}

const handleComplete = async () => {
  if (!selectedRenter.value) {
    toast.error({ key: 'invoices.errors.noRenter', fallback: 'Please select a renter' })
    return
  }
  if (!selectedLease.value) {
    toast.error({ key: 'invoices.errors.noLease', fallback: 'Please select a lease' })
    return
  }

  isSubmitting.value = true
  showError.value = false

  try {
    // Use the default template (is_default: true) or API default; selectedDocumentTemplateId is set in loadDocumentTemplates
    const templateId = selectedDocumentTemplateId.value || undefined
    const invoiceData = buildInvoiceData()
    const generateRequest: GenerateDocumentRequest = {
      document_type: 'invoice',
      language: 'en',
      // Persist the POC-formatted title on the document entity itself,
      // not just inside the template data bag.
      title: (invoiceData.title as string | undefined) || undefined,
      data: invoiceData,
    }
    if (templateId) {
      generateRequest.template_id = templateId
    }
    generateRequest.related_entity = `lease:${selectedLease.value.id}`

    await documentApi.generateDocument(generateRequest)

    showSuccess.value = true
    useOnboardingTourStore().markStepComplete('generate-invoice')
    toast.success({
      key: 'invoices.generate.success',
      fallback: 'Invoice generated successfully',
    })
    setTimeout(() => router.push('/documents'), 2000)
  } catch (err: unknown) {
    console.error('Failed to generate invoice:', err)
    showError.value = true
    if (err instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(err, { toast, router, t })
      errorMessage.value = t('documents.messages.templateNotPublished', 'This template has no published version. Go to Administration > Templates and publish a version before generating.')
      return
    }
    const errAny = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    const errorMsg = errAny?.response?.data?.message ?? errAny?.message ?? 'Failed to generate invoice'
    const errorDetails = errAny?.response?.data?.details ?? ''
    if (errorMsg.includes('template not found') || errorDetails.includes('template not found')) {
      errorMessage.value = t('invoices.errors.noTemplate', 'No invoice template available. Please create a template first in Documents > Templates.')
    } else {
      errorMessage.value = errorMsg
    }
    toast.error({ key: 'invoices.generate.error', fallback: errorMessage.value })
  } finally {
    isSubmitting.value = false
  }
}

function humanizeProp(prop: string): string {
  return prop
    .replace(/_/g, ' ')
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .replace(/^\w/, (c) => c.toUpperCase())
}

/**
 * Translate a template field name to the user's locale. Tries exact key,
 * camelCase variant, then falls back to the humanized name. Same pattern
 * used by GenerateStatementPage so the two flows produce identical labels
 * for the same field (UAT-022).
 */
function translateFieldName(name: string): string {
  if (!name) return ''
  const directKey = `invoices.fieldLabels.${name}`
  const direct = t(directKey, '')
  if (direct && direct !== directKey) return direct
  // Try camelCase variant (snake_case → camelCase)
  const camel = name.replace(/_([a-z])/g, (_, c) => c.toUpperCase())
  if (camel !== name) {
    const camelKey = `invoices.fieldLabels.${camel}`
    const camelTr = t(camelKey, '')
    if (camelTr && camelTr !== camelKey) return camelTr
  }
  // Also try the statement field-labels namespace — many fields are shared
  // (owner, currency, status, …) and re-translating them in two places is
  // pointless drift.
  const sharedKey = `statements.fieldLabels.${name}`
  const sharedTr = t(sharedKey, '')
  if (sharedTr && sharedTr !== sharedKey) return sharedTr
  return humanizeProp(name)
}

function translateFieldLabel(field: { name: string; label?: string }): string {
  const byName = translateFieldName(field.name)
  if (byName && byName !== humanizeProp(field.name)) return byName
  return field.label || humanizeProp(field.name)
}

function getTemplateFieldProp(fieldName: string, prop: string): string {
  const obj = formData.templateFieldValues[fieldName] as Record<string, string> | undefined
  return obj?.[prop] ?? ''
}
function setTemplateFieldProp(fieldName: string, prop: string, value: string): void {
  const obj = formData.templateFieldValues[fieldName] as Record<string, string> | undefined
  if (obj) obj[prop] = value
  else formData.templateFieldValues[fieldName] = { [prop]: value }
}
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Header -->
    <div data-tour="generate-invoice" class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4">
      <PageHeader
        :title="t('invoices.generate.title', 'Generate Invoice')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <Button variant="ghost" size="sm" @click="router.push('/documents/generate')">
            <ArrowLeft class="h-4 w-4 mr-2" />
            {{ t('common.buttons.back', 'Back') }}
          </Button>
        </template>
      </PageHeader>
    </div>

    <!-- Main Content -->
    <div class="max-w-4xl mx-auto px-6 py-8">
      <!-- Progress Steps -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div
            v-for="(step, index) in stepLabels"
            :key="index"
            class="flex items-center flex-1"
          >
            <div class="flex items-center">
              <div
                :class="[
                  'flex items-center justify-center w-10 h-10 rounded-full border-2 transition-colors',
                  currentStep > index + 1 ? 'bg-primary-600 border-primary text-white' : currentStep === index + 1 ? 'bg-primary-600 border-primary text-white' : 'bg-white border-zinc-300 text-zinc-500',
                ]"
              >
                <CheckCircle v-if="currentStep > index + 1" class="h-6 w-6" />
                <span v-else class="font-semibold">{{ index + 1 }}</span>
              </div>
              <div class="ml-3 hidden sm:block">
                <div :class="['text-sm font-medium', currentStep >= index + 1 ? 'text-zinc-900' : 'text-zinc-500']">
                  {{ step }}
                </div>
              </div>
            </div>
            <div
              v-if="index < stepLabels.length - 1"
              :class="['flex-1 h-0.5 mx-4', currentStep > index + 1 ? 'bg-primary-600' : 'bg-zinc-300']"
            />
          </div>
        </div>
      </div>

      <!-- Step Content -->
      <div class="bg-white rounded-lg shadow-sm border border-zinc-200 p-6">
        <Transition name="step-fade" mode="out-in">
          <div :key="currentStep">
            <!-- Step 1a: Select Template (only when multiple defaults) – card grid -->
            <div v-if="hasMultipleDefaults && currentStep === 1" class="space-y-6">
              <div>
                <h2 class="text-xl font-semibold text-zinc-900">
                  {{ t('documents.generate.selectTemplateStep', 'Select Template') }}
                </h2>
                <p class="mt-1 text-sm text-muted-foreground">
                  {{ t('documents.generate.multipleDefaultsHint', 'More than one default template is set. Choose which one to use for this document.') }}
                </p>
              </div>
              <div v-if="isLoadingTemplates" class="flex items-center justify-center py-12">
                <Loader2 class="h-8 w-8 animate-spin text-primary-600" />
              </div>
              <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <button
                  v-for="tpl in defaultTemplates"
                  :key="tpl.id ?? tpl.template_id"
                  type="button"
                  :aria-pressed="selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')"
                  @click="selectedDocumentTemplateId = tpl.id ?? tpl.template_id ?? ''"
                  :class="[
                    'relative flex flex-col items-center text-center rounded-xl border-2 p-6 transition-all min-h-[160px]',
                    'hover:border-primary-500 hover:shadow-lg hover:bg-primary-50/30',
                    selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')
                      ? 'border-primary-600 bg-primary-50/50 shadow-md ring-2 ring-primary-600 ring-offset-2'
                      : 'border-zinc-200 bg-white',
                  ]"
                >
                  <div
                    :class="[
                      'flex items-center justify-center w-14 h-14 rounded-xl mb-4',
                      selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')
                        ? 'bg-primary-600 text-white'
                        : 'bg-zinc-100 text-zinc-600',
                    ]"
                  >
                    <FileText class="h-7 w-7" />
                  </div>
                  <span class="text-base font-semibold text-zinc-900 line-clamp-2">
                    {{ tpl.name || t('documents.noTemplateSelected', 'Untitled Template') }}
                  </span>
                  <span
                    v-if="selectedDocumentTemplateId === (tpl.id ?? tpl.template_id ?? '')"
                    class="absolute top-3 right-3 flex h-7 w-7 items-center justify-center rounded-full bg-primary-600 text-white"
                    aria-hidden="true"
                  >
                    <Check class="h-4 w-4" />
                  </span>
                </button>
              </div>
            </div>

            <!-- Step 1 / 2: Select Renter -->
            <div v-if="currentStep === (hasMultipleDefaults ? 2 : 1)" class="space-y-6">
              <h2 class="text-xl font-semibold text-zinc-900">
                {{ t('invoices.steps.renter', 'Select Renter') }}
              </h2>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('invoices.form.renter', 'Renter') }}
                  <RequiredField :required="true" />
                </label>
                <SearchableSelect
                  v-model="formData.renter_id"
                  :options="renters.map((r) => ({ value: r.id, label: `${(r.first_name || '').trim()} ${(r.last_name || '').trim()}`.trim() || r.email }))"
                  :placeholder="t('invoices.form.renterPlaceholder', 'Search and select a renter')"
                  :loading="isLoadingData"
                />
              </div>
              <div v-if="selectedRenter" class="mt-6 p-4 bg-zinc-50 rounded-lg">
                <h3 class="text-sm font-medium text-zinc-900 mb-2">
                  {{ t('invoices.renterInfo', 'Renter Information') }}
                </h3>
                <div class="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <span class="text-zinc-500">{{ t('common.name', 'Name') }}:</span>
                    <span class="ml-2 font-medium">{{ selectedRenter.first_name }} {{ selectedRenter.last_name }}</span>
                  </div>
                  <div>
                    <span class="text-zinc-500">{{ t('common.email', 'Email') }}:</span>
                    <span class="ml-2 font-medium">{{ selectedRenter.email }}</span>
                  </div>
                  <div>
                    <span class="text-zinc-500">{{ t('common.phone', 'Phone') }}:</span>
                    <span class="ml-2 font-medium">{{ selectedRenter.phone || '—' }}</span>
                  </div>
                  <div v-if="renterLeases.length > 0" class="col-span-2">
                    <span class="text-zinc-500">{{ t('invoices.leasesCount', 'Leases') }}:</span>
                    <span class="ml-2 font-medium">{{ renterLeases.length }}</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Step 2 / 3: Lease & Invoice Details -->
            <div v-if="currentStep === (hasMultipleDefaults ? 3 : 2)" class="space-y-6">
              <h2 class="text-xl font-semibold text-zinc-900">
                {{ t('invoices.steps.leaseAndDetails', 'Lease & Invoice Details') }}
              </h2>
              <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('invoices.form.lease', 'Lease') }}
                  <RequiredField :required="true" />
                </label>
                <SearchableSelect
                  v-model="formData.lease_id"
                  :options="renterLeases.map((l) => ({
                    value: l.id,
                    label: getLeaseDisplayLabel(l),
                  }))"
                  :placeholder="t('invoices.form.leasePlaceholder', 'Select a lease')"
                  :loading="isLoadingLeases"
                />
              </div>
              <div v-if="selectedLease" class="p-4 bg-zinc-50 rounded-lg text-sm">
                <div class="grid grid-cols-2 gap-2">
                  <span class="text-zinc-500">{{ t('invoices.monthlyRent', 'Monthly rent') }}:</span>
                  <span class="font-medium">{{ formData.monthly_rent }} XOF</span>
                </div>
              </div>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">
                    {{ t('invoices.form.invoiceDate', 'Invoice Date') }}
                    <RequiredField :required="true" />
                  </label>
                  <DatePicker
                    v-model="formData.invoice_date"
                    :placeholder="t('invoices.form.selectInvoiceDate', 'Select invoice date')"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-zinc-700 mb-2">
                    {{ t('invoices.form.dueDate', 'Due Date') }}
                  </label>
                  <DatePicker
                    v-model="formData.due_date"
                    :placeholder="t('invoices.form.dueDatePlaceholder', 'Due date')"
                  />
                </div>
              </div>
              <div>
                <label class="flex items-center gap-2 cursor-pointer">
                  <input v-model="formData.is_first_payment" type="checkbox" class="rounded border-zinc-300" />
                  <span class="text-sm font-medium text-zinc-700">{{ t('invoices.form.firstPayment', 'First payment (advance + deposit)') }}</span>
                </label>
              </div>
            </div>

            <!-- Step 3 / 4 (optional): Fill template fields -->
            <div v-if="hasFieldsToFillStep && currentStep === (hasMultipleDefaults ? 4 : 3)" class="space-y-6">
              <h2 class="text-xl font-semibold text-zinc-900">
                {{ t('invoices.steps.fillTemplateFields', 'Fill template fields') }}
              </h2>
              <p class="text-sm text-muted-foreground">
                {{ t('invoices.fillTemplateFieldsHint', 'The template expects these fields. Fill in what you need.') }}
              </p>
              <div class="space-y-4">
                <template v-for="f in fieldsLeftToFill" :key="f.name">
                  <div v-if="f.type === 'object' && f.props?.length" class="rounded-lg border border-border p-4 space-y-3">
                    <p class="text-sm font-medium text-foreground">{{ translateFieldLabel(f) }}</p>
                    <div class="grid gap-3 sm:grid-cols-2">
                      <template v-for="prop in f.props" :key="prop">
                        <div>
                          <label class="block text-xs font-medium text-muted-foreground mb-1">{{ translateFieldName(prop) }}</label>
                          <input
                            :value="getTemplateFieldProp(f.name, prop)"
                            type="text"
                            class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                            :placeholder="translateFieldName(prop)"
                            @input="setTemplateFieldProp(f.name, prop, ($event.target as HTMLInputElement).value)"
                          />
                        </div>
                      </template>
                    </div>
                  </div>
                  <div v-else-if="f.type === 'array'" class="rounded-lg border border-border p-3">
                    <p class="text-sm font-medium text-foreground">{{ translateFieldLabel(f) }}</p>
                    <p class="text-xs text-muted-foreground mt-1">{{ t('invoices.fillTemplateFields.arrayHint', 'Uses default values.') }}</p>
                  </div>
                  <div v-else>
                    <label class="block text-sm font-medium text-foreground mb-1">{{ translateFieldLabel(f) }}</label>
                    <input
                      v-model="formData.templateFieldValues[f.name]"
                      :type="f.type === 'number' ? 'number' : 'text'"
                      class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                      :placeholder="translateFieldLabel(f)"
                    />
                  </div>
                </template>
              </div>
            </div>

            <!-- Review & Generate -->
            <div v-if="currentStep === reviewStepIndex" class="space-y-6">
              <h2 class="text-xl font-semibold text-zinc-900">
                {{ t('invoices.steps.review', 'Review & Generate') }}
              </h2>
              <div v-if="defaultTemplateForType" class="flex items-center gap-2 text-sm text-muted-foreground">
                {{ t('documents.defaultTemplate.usingForThis', 'Using template') }}: <strong class="text-foreground">{{ defaultTemplateForType.name }}</strong>.
                <router-link to="/administration/templates" class="text-primary hover:underline">{{ t('documents.defaultTemplate.changeInDocuments', 'Change in Documents') }}</router-link>
              </div>
              <div v-else class="space-y-2">
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                  {{ t('invoices.form.template', 'Invoice Template') }}
                </label>
                <SearchableSelect
                  v-model="selectedDocumentTemplateId"
                  :options="availableDocumentTemplates.map((t) => ({ value: t.id || t.template_id || '', label: t.name || 'Untitled Template' }))"
                  :placeholder="t('invoices.form.templatePlaceholder', 'Select a template (optional)')"
                  :loading="isLoadingTemplates"
                />
              </div>
              <div v-if="templateFields.length > 0" class="rounded-lg border border-border bg-muted/30 p-3">
                <p class="text-sm font-medium text-foreground mb-2">{{ t('invoices.templateFields', 'Template fields') }}</p>
                <p class="text-xs text-muted-foreground mb-2">{{ t('invoices.templateFieldsHint', 'The preview below shows how your selections fill these fields.') }}</p>
                <div class="flex flex-wrap gap-2">
                  <span
                    v-for="f in templateFields"
                    :key="f.name"
                    class="inline-flex items-center rounded-md bg-muted px-2 py-1 text-xs font-medium text-muted-foreground"
                  >
                    {{ translateFieldLabel(f) }}
                  </span>
                </div>
              </div>
              <div v-if="showPreview" class="mt-6">
                <div class="flex items-center justify-between mb-4">
                  <h3 class="text-lg font-semibold text-zinc-900">{{ t('invoices.preview', 'Preview') }}</h3>
                  <Button
                    variant="outline"
                    size="sm"
                    @click="loadTemplatePreview(selectedDocumentTemplateId)"
                    :disabled="isLoadingPreview || !selectedDocumentTemplateId"
                  >
                    <Eye class="h-4 w-4 mr-2" />
                    {{ t('common.buttons.refresh', 'Refresh Preview') }}
                  </Button>
                </div>
                <div v-if="isLoadingPreview" class="flex items-center justify-center p-12 border border-zinc-200 rounded-lg bg-zinc-50">
                  <Loader2 class="h-6 w-6 animate-spin text-primary-600 mr-2" />
                  <span class="text-zinc-600">{{ t('invoices.loadingPreview', 'Loading preview...') }}</span>
                </div>
                <div v-else-if="selectedTemplatePreview" class="border border-zinc-200 rounded-lg overflow-hidden">
                  <iframe :srcdoc="selectedTemplatePreview" class="w-full h-[600px] border-0" frameborder="0" />
                </div>
                <div v-else class="p-12 border border-zinc-200 rounded-lg bg-zinc-50 text-center text-zinc-500">
                  {{ t('invoices.noPreview', 'No preview available') }}
                </div>
              </div>
              <div class="mt-6 p-4 bg-zinc-50 rounded-lg">
                <h3 class="text-sm font-medium text-zinc-900 mb-3">{{ t('invoices.summary.title', 'Summary') }}</h3>
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-zinc-600">{{ t('invoices.summary.renter', 'Renter') }}:</span>
                    <span class="font-medium">{{ selectedRenter?.first_name }} {{ selectedRenter?.last_name }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-zinc-600">{{ t('invoices.summary.lease', 'Lease') }}:</span>
                    <span class="font-medium">{{ selectedLease ? getLeaseDisplayLabel(selectedLease) : '—' }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-zinc-600">{{ t('invoices.summary.invoiceDate', 'Invoice date') }}:</span>
                    <span class="font-medium">{{ formData.invoice_date }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-zinc-600">{{ t('invoices.summary.dueDate', 'Due date') }}:</span>
                    <span class="font-medium">{{ formData.due_date }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-zinc-600">{{ t('invoices.summary.firstPayment', 'First payment') }}:</span>
                    <span class="font-medium">{{ formData.is_first_payment ? t('common.yes', 'Yes') : t('common.no', 'No') }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </Transition>
      </div>

      <!-- Navigation -->
      <div class="mt-6 flex items-center justify-between">
        <Button variant="outline" :disabled="currentStep === 1" @click="prevStep">
          <ArrowLeft class="h-4 w-4 mr-2" />
          {{ t('common.buttons.previous', 'Previous') }}
        </Button>
        <div class="flex gap-3">
          <Button v-if="currentStep < totalSteps" :disabled="!canProceed" @click="nextStep">
            {{ t('common.buttons.next', 'Next') }}
            <ArrowRight class="h-4 w-4 ml-2" />
          </Button>
          <Button
            v-else
            :disabled="!canProceed || isSubmitting"
            @click="handleComplete"
          >
            <Loader2 v-if="isSubmitting" class="h-4 w-4 mr-2 animate-spin" />
            <CheckCircle v-else class="h-4 w-4 mr-2" />
            {{ t('invoices.generate.button', 'Generate Invoice') }}
          </Button>
        </div>
      </div>
    </div>

    <!-- Success Modal -->
    <div v-if="showSuccess" class="fixed inset-0 bg-zinc-900/80 flex items-center justify-center z-50" @click="showSuccess = false">
      <div class="bg-white rounded-lg p-6 max-w-md w-full mx-4" @click.stop>
        <div class="flex items-center justify-center w-12 h-12 bg-green-100 rounded-full mx-auto mb-4">
          <CheckCircle class="h-6 w-6 text-green-600" />
        </div>
        <h3 class="text-lg font-semibold text-zinc-900 text-center mb-2">
          {{ t('invoices.generate.success', 'Invoice Generated!') }}
        </h3>
        <p class="text-sm text-zinc-600 text-center mb-4">
          {{ t('invoices.generate.successMessage', 'The invoice has been generated successfully.') }}
        </p>
        <Button class="w-full" @click="router.push('/documents')">
          {{ t('common.buttons.viewDocuments', 'View Documents') }}
        </Button>
      </div>
    </div>

    <!-- Error Modal -->
    <div v-if="showError" class="fixed inset-0 bg-zinc-900/70 flex items-center justify-center z-50" @click="showError = false">
      <div class="bg-white rounded-lg p-6 max-w-md w-full mx-4" @click.stop>
        <div class="flex items-center justify-center w-12 h-12 bg-red-100 rounded-full mx-auto mb-4">
          <AlertCircle class="h-6 w-6 text-red-600" />
        </div>
        <h3 class="text-lg font-semibold text-zinc-900 text-center mb-2">
          {{ t('invoices.generate.error', 'Generation Failed') }}
        </h3>
        <p class="text-sm text-zinc-600 text-center mb-4">{{ errorMessage }}</p>
        <Button class="w-full" @click="showError = false">
          {{ t('common.buttons.close', 'Close') }}
        </Button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.step-fade-enter-active,
.step-fade-leave-active {
  transition: opacity 0.2s ease;
}
.step-fade-enter-from,
.step-fade-leave-to {
  opacity: 0;
}
</style>
