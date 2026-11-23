<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { ArrowLeft, Loader2 } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { documentApi } from '@/services/documentApi'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { invoiceApi } from '@/services/invoiceApi'
import { renterApi } from '@/services/renterApi'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'
import { propertyApi } from '@/services/propertyApi'
import { initializeFormData } from '@/utils/templateFields'
import TemplateFieldsForm from '@/components/templates/TemplateFieldsForm.vue'
import type { TemplateField } from '@/types/template'
import type { RentalInvoice } from '@/types/invoice'
import type { Renter, Property } from '@/types'

const router = useRouter()
const route = useRoute()
const toast = useToast()
const { t } = useTranslation()
const favoriteStore = useFavoriteTemplatesStore()

const breadcrumbItems = [
  { label: 'Documents' },
  { label: t('documents.generate.title', 'Generate Document') },
  { label: 'Rent Receipt' },
]

const formData = reactive({
  payment_id: '',
  invoice_id: '',
  payment_date: new Date().toISOString().split('T')[0],
  payment_amount: 0,
  payment_method: 'cash',
})

const invoices = ref<RentalInvoice[]>([])
const isLoading = ref(false)
const isSubmitting = ref(false)
const selectedInvoice = ref<RentalInvoice | null>(null)
const selectedRenter = ref<Renter | null>(null)
const selectedProperty = ref<Property | null>(null)

// Computed property for DatePicker v-model compatibility
const paymentDate = computed({
  get(): string {
    const date = formData.payment_date
    return (date ?? new Date().toISOString().split('T')[0]) as string
  },
  set(value: string) {
    formData.payment_date = value
  },
})

// Document templates from API
const availableDocumentTemplates = ref<any[]>([])
const selectedDocumentTemplateId = ref<string>('')
const isLoadingTemplates = ref(false)
const defaultTemplateForType = ref<{ id: string; name: string } | null>(null)
const DOCUMENT_TYPE = 'receipt' as const

// Template fields and form data (prepopulated from context, user can edit)
const templateFields = ref<TemplateField[]>([])
const templateFormData = ref<Record<string, unknown>>({})
const isLoadingFields = ref(false)

const loadTemplateFields = async (templateId: string) => {
  isLoadingFields.value = true
  try {
    const template = await documentApi.getTemplate(templateId)
    templateFields.value = template.fields || []
    templateFormData.value = initializeFormData(templateFields.value)
    prepopulateReceiptFormData()
  } catch {
    templateFields.value = []
    templateFormData.value = {}
  } finally {
    isLoadingFields.value = false
  }
}

/** Prepopulate templateFormData from payment/invoice/renter/property context */
function prepopulateReceiptFormData() {
  const paymentAmount = formData.payment_amount || selectedInvoice.value?.total_amount || 0
  const currency = selectedInvoice.value?.currency || 'XOF'
  const paymentDateObj = formData.payment_date ? new Date(formData.payment_date + 'T12:00:00') : new Date()
  const callPeriod = `${String(paymentDateObj.getMonth() + 1).padStart(2, '0')}/${paymentDateObj.getFullYear()}`
  const paymentDateFormatted = `${String(paymentDateObj.getDate()).padStart(2, '0')}/${String(paymentDateObj.getMonth() + 1).padStart(2, '0')}/${paymentDateObj.getFullYear()}`
  const monthlyRent = selectedInvoice.value?.line_items?.find((i: { line_type: string }) => i.line_type === 'rent')?.unit_price ?? paymentAmount
  const charges = selectedInvoice.value?.line_items?.find((i: { line_type: string }) => i.line_type === 'utilities')?.total ?? 0
  const renterData = selectedRenter.value
    ? {
        name: `${selectedRenter.value.first_name} ${selectedRenter.value.last_name}`,
        companyName: selectedRenter.value.company_name,
        phone: selectedRenter.value.phone,
        email: selectedRenter.value.email,
        address: selectedRenter.value.address
          ? [selectedRenter.value.address.street, selectedRenter.value.address.city, selectedRenter.value.address.district, selectedRenter.value.address.country].filter(Boolean).join(', ')
          : undefined,
      }
    : undefined
  const propertyData = selectedProperty.value
    ? {
        title: selectedProperty.value.title,
        property_code: selectedProperty.value.property_code,
        city: selectedProperty.value.address?.city || '',
        state: selectedProperty.value.address?.district || '',
        zip: selectedProperty.value.address?.postal_code || '',
        address: selectedProperty.value.address?.street || '',
        situation: selectedProperty.value.address?.city && selectedProperty.value.title ? `${selectedProperty.value.address.city} / ${selectedProperty.value.title}` : selectedProperty.value.title || '—',
        descriptif: (selectedProperty.value as { bedrooms?: number }).bedrooms != null ? `Appartement ${(selectedProperty.value as { bedrooms?: number }).bedrooms} pièce(s)` : selectedProperty.value.title || '—',
      }
    : undefined
  const receiptNumber = `QL${String(Date.now()).slice(-6)}-${paymentDateObj.getFullYear().toString().slice(-2)}`
  const base: Record<string, unknown> = {
    receiptNumber,
    paymentDate: formData.payment_date,
    issueDate: formData.payment_date,
    paymentAmount,
    amountPaid: paymentAmount,
    amount_paid: paymentAmount,
    totalAmount: paymentAmount,
    paymentMethod: formData.payment_method,
    transactionId: formData.payment_id || '',
    transaction_id: formData.payment_id || '',
    paymentId: formData.payment_id || '',
    payment_id: formData.payment_id || '',
    currency,
    paymentDateFormatted,
    date: paymentDateFormatted,
    callPeriod,
    monthlyRent,
    charges,
    renter: renterData,
    customer: {
      name: renterData?.name || '',
      company: renterData?.companyName || '',
      email: renterData?.email || '',
      address: renterData?.address || '',
      city: selectedProperty.value?.address?.city || '',
      state: selectedProperty.value?.address?.district || '',
      zip: selectedProperty.value?.address?.postal_code || '',
    },
    customerName: renterData?.name || '',
    customer_name: renterData?.name || '',
    customerEmail: renterData?.email || '',
    customer_email: renterData?.email || '',
    customerCompany: renterData?.companyName || '',
    customer_company: renterData?.companyName || '',
    customerAddress: renterData?.address || '',
    customer_address: renterData?.address || '',
    city: selectedProperty.value?.address?.city || '',
    state: selectedProperty.value?.address?.district || '',
    zip: selectedProperty.value?.address?.postal_code || '',
    email: renterData?.email || '',
    name: renterData?.name || '',
    company: renterData?.companyName || '',
    address: renterData?.address || '',
    property: propertyData,
    tenant: renterData ? { name: renterData.name, address: renterData.address } : undefined,
    invoiceNumber: selectedInvoice.value?.invoice_number || '',
    invoice_number: selectedInvoice.value?.invoice_number || '',
    details: selectedInvoice.value?.line_items?.[0]?.description || t('documents.receipt.defaultDetails', 'Rent payment'),
    description: selectedInvoice.value?.line_items?.[0]?.description || t('documents.receipt.defaultDetails', 'Rent payment'),
    notes: '',
    checkNumber: '',
    check_number: '',
    lastFourDigits: '',
    last_four_digits: '',
    items: [
      {
        description: selectedInvoice.value?.line_items?.[0]?.description || t('documents.receipt.defaultItemDescription', 'Rent payment'),
        details: selectedInvoice.value?.line_items?.[0]?.description || t('documents.receipt.defaultItemDetails', 'Monthly rent'),
        amount: paymentAmount,
      },
    ],
    item1: {
      description: selectedInvoice.value?.line_items?.[0]?.description || t('documents.receipt.defaultItemDescription', 'Rent payment'),
      details: selectedInvoice.value?.line_items?.[0]?.description || t('documents.receipt.defaultItemDetails', 'Monthly rent'),
      amount: paymentAmount,
    },
  }
  Object.keys(templateFormData.value).forEach((key) => {
    if (key in base) (templateFormData.value as Record<string, unknown>)[key] = base[key]
  })
}

watch(selectedDocumentTemplateId, (id) => {
  if (id) loadTemplateFields(id)
  else {
    templateFields.value = []
    templateFormData.value = {}
  }
})

const loadData = async () => {
  isLoading.value = true
  try {
    const response = await invoiceApi.getInvoices({ page: 1, page_size: 100 })
    invoices.value = response.data.invoices || []
  } catch (error) {
    console.error('Failed to load invoices:', error)
  } finally {
    isLoading.value = false
  }
}

const applyPrefillFromQuery = async () => {
  const q = route.query
  const qPaymentId = typeof q.paymentId === 'string' ? q.paymentId : ''
  const qInvoiceId = typeof q.invoiceId === 'string' ? q.invoiceId : ''
  const qAmount = typeof q.amount === 'string' ? Number(q.amount) : NaN
  const qMethod = typeof q.method === 'string' ? q.method : ''
  const qPaymentDate = typeof q.paymentDate === 'string' ? q.paymentDate : ''

  if (qPaymentId) formData.payment_id = qPaymentId
  if (qInvoiceId) formData.invoice_id = qInvoiceId
  if (!Number.isNaN(qAmount) && qAmount >= 0) formData.payment_amount = qAmount
  if (qMethod) formData.payment_method = qMethod
  if (qPaymentDate) formData.payment_date = qPaymentDate

  if (qInvoiceId) {
    await handleInvoiceSelect(qInvoiceId)
  } else {
    prepopulateReceiptFormData()
  }
}

// Load document templates (and backend default for this type)
const loadDocumentTemplates = async () => {
  isLoadingTemplates.value = true
  defaultTemplateForType.value = null
  try {
    const [response, defaultFromApi] = await Promise.all([
      documentApi.listTemplates(DOCUMENT_TYPE),
      documentApi.getDefaultTemplate(DOCUMENT_TYPE),
    ])
    const templates = response.templates || response.Templates || []
    availableDocumentTemplates.value = favoriteStore.sortWithFavoritesFirst(templates)
    if (defaultFromApi && templates.some((t: any) => (t.id || t.template_id) === (defaultFromApi.id || defaultFromApi.template_id))) {
      const id = defaultFromApi.id || defaultFromApi.template_id || ''
      defaultTemplateForType.value = { id, name: defaultFromApi.name || (defaultFromApi as any).Name || '' }
      selectedDocumentTemplateId.value = id
    } else {
      const fallback = templates.find((t: any) => t.is_default || t.IsDefault) || templates[0]
      if (fallback) selectedDocumentTemplateId.value = fallback.id || fallback.template_id || ''
    }
  } catch (error: any) {
    console.error('Failed to load document templates:', error)
  } finally {
    isLoadingTemplates.value = false
  }
}

const handleSubmit = async () => {
  if (!formData.payment_id && !formData.invoice_id) {
    toast.error({
      key: 'receipt.generate.validation',
      fallback: 'Please select a payment or invoice',
    })
    return
  }

  isSubmitting.value = true
  try {
    // Use selected template ID from UI, or fallback to first available
    let templateId: string | undefined = selectedDocumentTemplateId.value || undefined

    // If no template selected, try to find one
    if (!templateId && availableDocumentTemplates.value.length > 0) {
      const defaultTemplate = availableDocumentTemplates.value.find((t: any) => t.is_default || t.IsDefault) || availableDocumentTemplates.value[0]
      templateId = defaultTemplate?.id || defaultTemplate?.ID || defaultTemplate?.template_id || ''
    }

    // If still no template, show error
    if (!templateId) {
      toast.error({
        key: 'receipt.generate.noTemplate',
        fallback: 'No receipt template available. Please create a template first in Documents > Templates.',
      }, { timeout: 8000 })
      isSubmitting.value = false
      return
    }

    // Prepare renter data
    const renterData = selectedRenter.value
      ? {
          name: `${selectedRenter.value.first_name} ${selectedRenter.value.last_name}`,
          companyName: selectedRenter.value.company_name,
          phone: selectedRenter.value.phone,
          email: selectedRenter.value.email,
          address: selectedRenter.value.address
            ? {
                street: selectedRenter.value.address.street,
                city: selectedRenter.value.address.city,
                district: selectedRenter.value.address.district,
                country: selectedRenter.value.address.country,
                postal_code: selectedRenter.value.address.postal_code,
              }
            : undefined,
        }
      : undefined

    // Prepare property data (base + AGIRE Quittance fields: situation, descriptif)
    const paymentAmount = formData.payment_amount || selectedInvoice.value?.total_amount || 0
    const currency = selectedInvoice.value?.currency || 'XOF'
    const propertyData = selectedProperty.value
      ? {
          title: selectedProperty.value.title,
          property_code: selectedProperty.value.property_code,
          address: selectedProperty.value.address
            ? {
                street: selectedProperty.value.address.street,
                city: selectedProperty.value.address.city,
                country: selectedProperty.value.address.country,
              }
            : undefined,
          situation: selectedProperty.value.address?.city && selectedProperty.value.title
            ? `${selectedProperty.value.address.city} / ${selectedProperty.value.title}`
            : selectedProperty.value.address?.street || selectedProperty.value.title || '—',
          descriptif: (selectedProperty.value as { bedrooms?: number }).bedrooms != null
            ? `Appartement ${(selectedProperty.value as { bedrooms?: number }).bedrooms} pièce(s)`
            : selectedProperty.value.title || '—',
        }
      : undefined

    // Tenant (for AGIRE Quittance template: name + single-line address)
    const tenantData = renterData
      ? {
          name: renterData.name,
          address: renterData.address
            ? [renterData.address.street, renterData.address.city, renterData.address.district, renterData.address.country]
                .filter(Boolean)
                .join(', ')
            : undefined,
        }
      : undefined

    // Period and amounts for AGIRE Quittance (call period, monthly rent, charges)
    const paymentDateObj = formData.payment_date ? new Date(formData.payment_date + 'T12:00:00') : new Date()
    const callPeriod = `${String(paymentDateObj.getMonth() + 1).padStart(2, '0')}/${paymentDateObj.getFullYear()}`
    const periodLabel = `${String(paymentDateObj.getMonth() + 1).padStart(2, '0')}-${paymentDateObj.getFullYear()}`
    const monthlyRent = selectedInvoice.value?.line_items?.find((i: { line_type: string }) => i.line_type === 'rent')?.unit_price ?? paymentAmount
    const charges = selectedInvoice.value?.line_items?.find((i: { line_type: string }) => i.line_type === 'utilities')?.total ?? 0
    const rentTotal = paymentAmount - charges

    // Generate receipt number (QL prefix for Quittance de Loyer style)
    const receiptNumber = `QL${String(Date.now()).slice(-6)}-${paymentDateObj.getFullYear().toString().slice(-2)}`

    // Document title using POC naming convention: "{Type} - {Entity} - {Period}"
    // e.g. "Rent Receipt - John Doe - 04-2026"
    const receiptTitle = (() => {
      const typeLabel = 'Rent Receipt'
      const entityLabel = renterData?.name || ''
      if (entityLabel && periodLabel) return `${typeLabel} - ${entityLabel} - ${periodLabel}`
      return `${typeLabel}${periodLabel ? ` - ${periodLabel}` : ''}`
    })()

    // Base data – includes AGIRE Quittance fields for receipt templates that use them
    const baseData: Record<string, unknown> = {
      title: receiptTitle,
      receiptNumber,
      paymentId: formData.payment_id || `PAY-${Date.now()}`,
      invoiceId: formData.invoice_id,
      invoiceNumber: selectedInvoice.value?.invoice_number || '',
      paymentDate: formData.payment_date,
      issueDate: formData.payment_date,
      paymentAmount,
      paymentMethod: formData.payment_method,
      currency,
      renter: renterData,
      property: propertyData,
      tenant: tenantData,
      callPeriod,
      callAmount: paymentAmount,
      monthlyRent,
      charges,
      paymentTable: {
        periodLabel,
        rent: rentTotal,
        charges,
        total: paymentAmount,
      },
      amountRemaining: 0,
      agentName: '',
    }
    const data = templateFields.value.length > 0 && Object.keys(templateFormData.value).length > 0
      ? { ...baseData, ...templateFormData.value }
      : baseData
    const generateRequest: any = {
      document_type: 'receipt',
      language: 'en',
      // Persist POC-formatted title on the document entity itself.
      title: receiptTitle,
      data,
    }
    // Only include template_id if we have one (optional per Postman collection)
    if (templateId) {
      generateRequest.template_id = templateId
    }
    await documentApi.generateDocument(generateRequest)

    toast.success({
      key: 'receipt.generate.success',
      fallback: 'Receipt generated successfully',
    })

    setTimeout(() => {
      router.push('/documents')
    }, 1500)
  } catch (error: unknown) {
    if (error instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(error, { toast, router, t })
      return
    }
    const err = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
    const errorMessage = err?.response?.data?.message || err?.message || 'Failed to generate receipt'
    const errorDetails = err?.response?.data?.details || ''

    // Check if it's a template not found error
    if (errorMessage.includes('template not found') || errorDetails.includes('template not found')) {
      toast.error({
        key: 'receipt.generate.noTemplate',
        fallback: 'No receipt template available. Please create a template first in Documents > Templates, or ask the backend team to set up default templates.',
      })
    } else {
      toast.error({
        key: 'receipt.generate.error',
        fallback: errorMessage,
      })
    }
  } finally {
    isSubmitting.value = false
  }
}

const handleInvoiceSelect = async (val: string) => {
  selectedInvoice.value = invoices.value.find((inv: RentalInvoice) => inv.id === val) || null
  if (selectedInvoice.value) {
    formData.payment_amount = selectedInvoice.value.total_amount || 0

    // Load renter and property details if available
    if (selectedInvoice.value.renter_id) {
      try {
        const renter = await renterApi.getRenterById(selectedInvoice.value.renter_id)
        selectedRenter.value = renter
      } catch (err) {
        console.error('Failed to load renter:', err)
      }
    }

    if (selectedInvoice.value.property_id) {
      try {
        const property = await propertyApi.getPropertyById(selectedInvoice.value.property_id)
        selectedProperty.value = property
      } catch (err) {
        console.error('Failed to load property:', err)
      }
    }
    prepopulateReceiptFormData()
  }
}

onMounted(async () => {
  await loadData()
  await loadDocumentTemplates()
  if (selectedDocumentTemplateId.value) {
    await loadTemplateFields(selectedDocumentTemplateId.value)
  }
  await applyPrefillFromQuery()
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <div class="max-w-4xl mx-auto">
      <PageHeader
        :title="t('receipts.generate.title', 'Generate Rent Receipt')"
        :description="t('receipts.generate.description', 'Create a payment receipt document')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <Button variant="ghost" size="sm" @click="router.push('/documents/generate')">
            <ArrowLeft class="h-4 w-4" />
            {{ t('common.buttons.back', 'Back') }}
          </Button>
        </template>
      </PageHeader>

      <div class="bg-white border border-zinc-200 rounded-lg p-6 space-y-6">
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ t('receipts.generate.invoiceLabel', 'Invoice (Optional)') }}
          </label>
          <SearchableSelect
            v-model="formData.invoice_id"
            :options="
              invoices.map((inv) => ({
                value: inv.id,
                label: `${inv.invoice_number} - ${inv.total_amount} XOF`,
              }))
            "
            :placeholder="t('receipts.generate.invoicePlaceholder', 'Select an invoice')"
            @update:model-value="handleInvoiceSelect"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ t('receipts.generate.paymentIdLabel', 'Payment ID') }}
          </label>
          <input
            v-model="formData.payment_id"
            type="text"
            :placeholder="t('receipts.generate.paymentIdPlaceholder', 'Enter payment ID (optional if invoice selected)')"
            class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
          />
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
              {{ t('receipts.generate.paymentDateLabel', 'Payment Date') }}
            </label>
            <DatePicker
              v-model="paymentDate"
              :placeholder="t('receipts.generate.paymentDatePlaceholder', 'Select payment date')"
              required
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
              {{ t('receipts.generate.paymentAmountLabel', 'Payment Amount') }}
            </label>
            <input
              v-model.number="formData.payment_amount"
              type="number"
              min="0"
              class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
            />
          </div>
        </div>

        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ t('receipts.generate.paymentMethodLabel', 'Payment Method') }}
          </label>
          <select
            v-model="formData.payment_method"
            class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
          >
            <option value="cash">{{ t('features.payments.methods.cash', 'Cash') }}</option>
            <option value="mobile_money">{{ t('features.payments.methods.mobile_money', 'Mobile Money') }}</option>
            <option value="check">{{ t('features.payments.methods.check', 'Check') }}</option>
          </select>
        </div>

        <!-- Document Template: show selector only when no app default is set -->
        <div class="space-y-4 border-t pt-4">
          <div v-if="defaultTemplateForType" class="flex items-center gap-2 text-sm text-muted-foreground">
            {{ t('receipts.generate.usingTemplate', 'Using template:') }} <strong class="text-foreground">{{ defaultTemplateForType.name }}</strong>.
            <router-link to="/administration/templates" class="text-primary hover:underline">{{ t('documents.defaultTemplate.changeInDocuments', 'Change in Documents') }}</router-link>
          </div>
          <template v-else>
            <div>
              <label for="document_template" class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
                {{ t('receipts.generate.selectTemplateLabel', 'Select Template') }}
              </label>
              <div v-if="isLoadingTemplates" class="flex items-center space-x-2 text-sm text-zinc-500">
                <Loader2 class="h-4 w-4 animate-spin" />
                <span>{{ t('documents.management.loadingTemplates', 'Loading templates...') }}</span>
              </div>
              <select
                v-else
                id="document_template"
                v-model="selectedDocumentTemplateId"
                class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
              >
                <option value="">{{ t('documents.management.noTemplateDefault', 'No template (use default)') }}</option>
                <option
                  v-for="template in availableDocumentTemplates"
                  :key="template.id || template.ID || template.template_id"
                  :value="template.id || template.ID || template.template_id"
                >
                  {{ template.name || template.Name }}
                  <span v-if="template.is_default || template.IsDefault">(Default)</span>
                  <span v-if="template.description || template.Description"> - {{ template.description || template.Description }}</span>
                </option>
              </select>
              <p v-if="availableDocumentTemplates.length === 0 && !isLoadingTemplates" class="text-sm text-zinc-500 mt-1">
                {{ t('documents.management.noTemplatesAvailable', 'No templates available') }}. <router-link to="/administration/templates" class="text-primary-600 hover:underline">{{ t('documents.management.createOne', 'Create one') }}</router-link>
              </p>
              <p class="text-xs text-muted-foreground mt-1">
                {{ t('receipts.generate.templateHint', 'Set a default template in Documents → Templates to skip this step next time.') }}
              </p>
            </div>
          </template>
        </div>

        <!-- Template fields (prepopulated from context, user can edit) -->
        <div v-if="templateFields.length > 0" class="space-y-4 border-t border-zinc-200 pt-4">
          <div class="rounded-lg border border-zinc-200 bg-zinc-50/50 p-3">
            <p class="text-sm font-medium text-zinc-900 mb-2 font-sans">
              {{ t('receipt.templateFields', 'Template fields') }}
            </p>
            <p class="text-xs text-zinc-500 mb-2 font-sans">
              {{ t('receipt.templateFieldsHint', 'Values are prepopulated from your selection; edit as needed before generating.') }}
            </p>
            <TemplateFieldsForm
              v-model="templateFormData"
              :fields="templateFields"
            />
          </div>
        </div>

        <div class="flex items-center justify-end gap-3 pt-4 border-t border-zinc-200">
          <Button variant="outline" @click="router.push('/documents/generate')">
            Cancel
          </Button>
          <Button variant="default" @click="handleSubmit" :disabled="isSubmitting">
            <Loader2 v-if="isSubmitting" class="h-4 w-4 animate-spin" />
            <span v-else>{{ t('documents.management.generateReceipt', 'Generate Receipt') }}</span>
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
