<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  FileText,
  Calendar,
  Receipt,
  Calculator,
  CheckCircle,
  ArrowLeft,
  ArrowRight,
  Loader2,
  Info,
  AlertCircle,
  Eye,
  Check,
} from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import TemplatePreview from '@/components/templates/TemplatePreview.vue'
import { documentApi } from '@/services/documentApi'
import { propertyApi } from '@/services/propertyApi'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'
import { renterApi } from '@/services/renterApi'
import { prospectApi } from '@/services/prospectApi'
import { leaseApi, getLeaseDisplayLabel } from '@/services/leaseApi'
import { ownerApi } from '@/services/ownerApi'
import { brandService } from '@/services/brandService'
import type { Property, Renter, Owner } from '@/types'
import type { Prospect } from '@/services/prospectApi'
import type { Lease } from '@/services/leaseApi'
import type {
  PaymentTerms,
} from '@/types/invoice'
import { getPaymentTerms, calculateFirstPayment, calculateRegularPayment } from '@/types/invoice'
import type { TemplateField } from '@/types/template'
import { initializeFormData } from '@/utils/templateFields'
import TemplateFieldsForm from '@/components/templates/TemplateFieldsForm.vue'
import { debounce } from '@/utils/async'
import Handlebars from 'handlebars'
import { registerDocumentHandlebarsHelpers } from '@/utils/handlebarsHelpers'
import ShadowPreview from '@/components/ui/ShadowPreview.vue'
import DocumentLoader from '@/components/ui/DocumentLoader.vue'
import { getTemplateVariants, type TemplateVariant } from '@/data/templateVariants'

const route = useRoute()
const router = useRouter()
const { t, i18next } = useTranslation()
const favoriteStore = useFavoriteTemplatesStore()
// Template gallery state
const showTemplateGallery = ref(true)
const activeTab = ref<string>('invoice')
const selectedTemplate = ref<any>(null)

// Template fields and form data
const templateFields = ref<TemplateField[]>([])
const templateFormData = ref<Record<string, any>>({})
const isLoadingFields = ref(false)

// Form data (property/owner derived from selected lease)
const formData = reactive({
  lease_id: '',
  property_id: '',
  renter_id: '',
  owner_id: '',
  invoice_date: new Date().toISOString().split('T')[0], // Today's date in YYYY-MM-DD
  due_date: '',
  is_first_payment: false,
  country_code: 'CI',
  monthly_rent: 0,
  notes: '',
})

/** Combined customer option for selector: renters + prospects with composite id */
type CustomerOption = (Renter | Prospect) & { compositeId: string; customerType: 'renter' | 'prospect' }

const renters = ref<Renter[]>([])
const customers = ref<CustomerOption[]>([]) // Renters + prospects (no users API)
const selectedProperty = ref<Property | null>(null)
const selectedRenter = ref<Renter | null>(null)
const selectedOwner = ref<Owner | null>(null)
const selectedCustomerId = ref<string>('')
const selectedCustomer = ref<CustomerOption | null>(null)
const selectedLease = ref<Lease | null>(null)
const selectedLeaseId = ref<string>('')
const renterLeases = ref<Lease[]>([])
const isLoadingLeases = ref(false)
const paymentTerms = ref<PaymentTerms>(getPaymentTerms('CI'))

// Computed property for DatePicker v-model compatibility
const invoiceDate = computed({
  get(): string {
    const date = formData.invoice_date
    return (date ?? new Date().toISOString().split('T')[0]) as string
  },
  set(value: string) {
    formData.invoice_date = value
  },
})

// Document templates from API
const availableDocumentTemplates = ref<any[]>([])
// Template design variants (from templateVariants.ts)
const templateDesignVariants = ref<TemplateVariant[]>([])
const selectedDocumentTemplateId = ref<string>('')
const isLoadingTemplates = ref(false)
const selectedTemplateHtml = ref<string>('')
const isLoadingTemplate = ref(false)
const showPreview = ref(false)
const previewData = ref<Record<string, any>>({})
const previewHtml = ref<string>('')
const isGeneratingPreview = ref(false)

const countryOptions = [
  { code: 'CI', name: "Côte d'Ivoire" },
  { code: 'SN', name: 'Senegal' },
  { code: 'GH', name: 'Ghana' },
]

// UI state
const isSubmitting = ref(false)
const showSuccess = ref(false)
const showError = ref(false)
const errorMessage = ref('')
const isLoadingData = ref(true)

// Validation: template + lease required (lease implies renter, property, owner)
const canProceed = computed(() => {
  return !!selectedDocumentTemplateId.value && !!selectedLease.value
})

const previewInfo = computed(() => {
  if (!formData.monthly_rent) return null

  // Manual calculation based on payment terms
  const terms = paymentTerms.value

  if (formData.is_first_payment) {
    const calc = calculateFirstPayment(formData.monthly_rent, terms)
    return {
      type: 'First Payment',
      breakdown: [
        { label: `Advance (${terms.advance_months} months)`, amount: calc.advancePayment },
        { label: 'Current Month', amount: calc.currentMonth },
        {
          label: `Security Deposit (${terms.security_deposit_months} month)`,
          amount: calc.securityDeposit,
        },
      ],
      total: calc.total,
    }
  }

  const calc = calculateRegularPayment(formData.monthly_rent, terms)
  return {
    type: 'Regular Monthly Payment',
    breakdown: [{ label: `Rent (${terms.subsequent_months} month)`, amount: calc }],
    total: calc,
  }
})

watch(
  () => formData.country_code,
  (countryCode) => {
    paymentTerms.value = getPaymentTerms(countryCode)
    formData.is_first_payment = false
  },
)

// When customer changes: if renter, fetch their leases; if prospect, clear leases
watch(
  () => selectedCustomer.value,
  async (customer) => {
    selectedLeaseId.value = ''
    selectedLease.value = null
    renterLeases.value = []
    selectedProperty.value = null
    selectedOwner.value = null
    formData.lease_id = ''
    formData.property_id = ''
    formData.owner_id = ''
    formData.monthly_rent = 0

    if (!customer) return
    if (customer.customerType === 'prospect') return

    // Renter: fetch leases for this renter
    const renterId = customer.id
    isLoadingLeases.value = true
    try {
      const leases = await leaseApi.getLeasesByRenter(renterId)
      renterLeases.value = Array.isArray(leases) ? leases : []
      // Auto-select first active lease or first lease
      const active = renterLeases.value.find((l) => l.status === 'active')
      const first = renterLeases.value[0]
      if (active) selectedLeaseId.value = active.id
      else if (first) selectedLeaseId.value = first.id
    } catch (err) {
      console.warn('Failed to load leases for renter:', err)
      renterLeases.value = []
    } finally {
      isLoadingLeases.value = false
    }
  },
  { deep: true }
)

// When lease is selected (by id): load property and owner from lease
watch(
  () => selectedLeaseId.value,
  async (leaseId) => {
    if (!leaseId) {
      selectedLease.value = null
      selectedProperty.value = null
      selectedOwner.value = null
      formData.lease_id = ''
      formData.property_id = ''
      formData.owner_id = ''
      formData.monthly_rent = 0
      if (selectedTemplateHtml.value) {
        updatePreviewData()
        updatePreview()
      }
      return
    }

    const lease = renterLeases.value.find((l) => l.id === leaseId)
    if (!lease) return

    selectedLease.value = lease
    formData.lease_id = lease.id
    formData.property_id = lease.property_id
    formData.owner_id = lease.landlord_id
    formData.monthly_rent = typeof lease.monthly_rent === 'object' && lease.monthly_rent?.amount != null
      ? Number(lease.monthly_rent.amount)
      : 0

    try {
      const [property, owner] = await Promise.all([
        propertyApi.getPropertyById(lease.property_id).catch(() => null),
        lease.landlord_id ? ownerApi.getOwnerById(lease.landlord_id).catch(() => null) : Promise.resolve(null),
      ])
      selectedProperty.value = property ?? null
      selectedOwner.value = owner ?? null
      if (selectedTemplateHtml.value) {
        updatePreviewData()
        updatePreview()
      }
    } catch (err) {
      console.error('Failed to load property/owner from lease:', err)
      if (selectedTemplateHtml.value) updatePreviewData()
    }
  },
)

watch(
  () => formData.renter_id,
  async (renterId) => {
    if (!renterId) {
      selectedRenter.value = null
      return
    }

    try {
      const renter = await renterApi.getRenterById(renterId)
      selectedRenter.value = renter
      // Clear any previous errors if successful
      if (showError.value && errorMessage.value.includes('renter')) {
        showError.value = false
        errorMessage.value = ''
      }
    } catch (err: any) {
      console.error('Failed to load renter:', err)

      // Handle 404 specifically - renter profile not found
      // This can happen if the selected customer (renter or prospect) doesn't have a renter profile yet
      if (err?.response?.status === 404) {
        console.warn('Renter profile not found, but renter is optional. Proceeding without renter details.')
        // Clear the selected renter but allow form to proceed
        selectedRenter.value = null
        // Don't show error for 404 - renter is optional
        // Just clear any previous errors
        if (showError.value && errorMessage.value.includes('renter')) {
          showError.value = false
          errorMessage.value = ''
        }
      } else {
        // For other errors, show a warning but don't block the form
        // since renter is optional
        console.warn('Could not load renter details, but renter is optional:', err?.response?.data?.message || err?.message)
        selectedRenter.value = null
        // Only show error for non-404 errors if it's critical
        if (err?.response?.status && err.response.status >= 500) {
          showError.value = true
          errorMessage.value = 'Failed to load renter details. You can still proceed without renter information.'
        }
      }
    }
  },
)

watch(
  [() => formData.invoice_date, () => formData.is_first_payment, () => paymentTerms.value],
  () => {
    if (!formData.invoice_date) {
      formData.due_date = ''
      return
    }

    const invoiceDate = new Date(formData.invoice_date)
    const graceDays = paymentTerms.value.grace_period_days || 5
    invoiceDate.setDate(invoiceDate.getDate() + graceDays)
    const dueDateStr = invoiceDate.toISOString().split('T')[0]

    if (dueDateStr) {
      formData.due_date = dueDateStr
    }
  },
)

const loadData = async () => {
  isLoadingData.value = true
  showError.value = false
  errorMessage.value = ''

  try {
    // Load renters and prospects only (invoice is driven by customer → lease; no property list)
    const [rentersRes, prospectsRes] = await Promise.all([
      renterApi.getRenters({ page_size: 100 }).catch((err) => {
        console.warn('⚠️ Failed to load renters, continuing with empty list:', err)
        return { success: true, data: { renters: [], total: 0, page: 1, page_size: 100 } }
      }),
      prospectApi.getProspects({ page_size: 100 }).catch((err) => {
        console.warn('⚠️ Failed to load prospects, continuing with empty list:', err)
        return { success: true, data: { prospects: [], total: 0, page: 1, page_size: 100 } }
      }),
    ])

    const renterList = rentersRes.data.renters || []
    renters.value = renterList
    const prospectList = prospectsRes.data.prospects || []

    // Customer selector: renters + prospects with composite ids
    const renterOptions: CustomerOption[] = renterList.map((r) => ({
      ...r,
      compositeId: `renter-${r.id}`,
      customerType: 'renter' as const,
    }))
    const prospectOptions: CustomerOption[] = prospectList.map((p) => ({
      ...p,
      compositeId: `prospect-${p.id}`,
      customerType: 'prospect' as const,
    }))
    customers.value = [...renterOptions, ...prospectOptions]

    // Pre-select renter when coming from renter detail (e.g. Generate document → Invoice)
    const queryRenterId = route.query.renterId as string | undefined
    if (queryRenterId && renterOptions.some((r) => r.id === queryRenterId)) {
      selectedCustomerId.value = `renter-${queryRenterId}`
    }
  } catch (err) {
    console.error('Failed to load data:', err)
    showError.value = true

    if (err && typeof err === 'object' && 'response' in err) {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const axiosError = err as any
      const status = axiosError.response?.status
      if (status === 401) {
        errorMessage.value = 'Authentication failed. Please log in again.'
      } else if (status === 403) {
        errorMessage.value = 'You don’t have permission to load this data. If you believe you should have access, contact your administrator.'
      } else if (status === 500) {
        errorMessage.value = 'Server error. Please try again later.'
      } else {
        errorMessage.value = 'Failed to load customer list. Please check your connection.'
      }
    } else {
      errorMessage.value = 'Failed to load customer list'
    }
  } finally {
    isLoadingData.value = false
  }
}

// Removed step navigation - using single page layout now

const handleCancel = () => {
  router.push('/documents')
}

const handleComplete = async () => {
  // Ensure template form data is populated before generating
  if (templateFields.value.length > 0) {
    populateFormWithEntityData()
  }

  isSubmitting.value = true
  showError.value = false
  errorMessage.value = ''

  try {
    if (!selectedLease.value) {
      throw new Error('Please select a customer (renter) and a lease')
    }

    // Invoice is generated in the context of the selected lease (renter, property, owner come from lease)

    // Check for invoice date and due date - can be in formData or templateFormData
    const invoiceDate = formData.invoice_date || templateFormData.value.invoiceDate || templateFormData.value.invoice_date
    const dueDate = formData.due_date || templateFormData.value.dueDate || templateFormData.value.due_date

    if (!invoiceDate || !dueDate) {
      const missingFields = []
      if (!invoiceDate) missingFields.push('Invoice Date')
      if (!dueDate) missingFields.push('Due Date')
      throw new Error(`${missingFields.join(' and ')} ${missingFields.length > 1 ? 'are' : 'is'} required`)
    }

    // Use selected template ID
    const templateId = selectedDocumentTemplateId.value || undefined

    // Check if template has a published version before generating
    if (templateId) {
      try {
        const versions = await documentApi.listTemplateVersions(templateId)
        const hasPublishedVersion = versions.some((v) => v.is_published)

        if (!hasPublishedVersion && versions.length > 0) {
          // Find the latest version (highest version_number)
          const latestVersion = versions.reduce((latest, current) => {
            return (current.version_number || 0) > (latest.version_number || 0) ? current : latest
          })

          // Try to automatically publish the latest version if it exists
          if (latestVersion.id || latestVersion.version_id) {
            try {
              await documentApi.publishTemplateVersion(
                templateId,
                (latestVersion.id || latestVersion.version_id) as string
              )
            } catch (publishError) {
              // If auto-publish fails, show helpful error
              throw new Error(
                'This template does not have a published version. Please go to Templates Management, view the template versions, and publish a version before generating documents.'
              )
            }
          } else {
            throw new Error(
              'This template does not have a published version. Please go to Templates Management, view the template versions, and publish a version before generating documents.'
            )
          }
        } else if (versions.length === 0) {
          throw new Error(
            'This template has no versions. Please create a version in Templates Management before generating documents.'
          )
        }
      } catch (versionError: any) {
        // If it's our custom error, throw it as-is
        if (versionError.message && versionError.message.includes('does not have a published version')) {
          throw versionError
        }
        // If it's a different error (e.g., template not found), log it but continue
        console.warn('Could not check template versions:', versionError)
        // Continue with generation - backend will handle the error if template is invalid
      }
    }

    // Use template form data if available, otherwise use fallback calculation
    let dataToUse: Record<string, any>

    if (templateFields.value.length > 0 && Object.keys(templateFormData.value).length > 0) {
      // Use template form data
      dataToUse = { ...templateFormData.value }

      // Ensure required fields are set
      if (!dataToUse.invoiceNumber && !dataToUse.invoice_number) {
        dataToUse.invoiceNumber = `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-6)}`
      }
      if (!dataToUse.invoiceDate && !dataToUse.invoice_date) {
        const invoiceDate = formData.invoice_date || new Date().toISOString().split('T')[0]
        if (invoiceDate) {
          dataToUse.invoiceDate = invoiceDate.includes('T')
            ? invoiceDate.split('T')[0]
            : invoiceDate
        }
      }
      if (!dataToUse.dueDate && !dataToUse.due_date) {
        dataToUse.dueDate = formData.due_date.includes('T')
          ? formData.due_date.split('T')[0]
          : formData.due_date
      }
      if (!dataToUse.status) {
        dataToUse.status = 'unpaid'
      }
      if (!dataToUse.currency) {
        dataToUse.currency = 'XOF'
      }
    } else {
      // Fallback: Calculate totals (backward compatibility)
      const terms = paymentTerms.value
      let subtotal = 0
      let total = 0
      const items: Array<{
        name: string
        quantity: number
        unitPrice: number
        taxAmount: number
        totalAmount: number
      }> = []

      if (formData.is_first_payment) {
        const calc = calculateFirstPayment(formData.monthly_rent, terms)
        items.push({
          name: `Advance Rent - ${terms.advance_months} months`,
          quantity: terms.advance_months,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc.advancePayment,
        })
        items.push({
          name: 'Current Month Rent',
          quantity: 1,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc.currentMonth,
        })
        items.push({
          name: `Security Deposit - ${terms.security_deposit_months} month`,
          quantity: terms.security_deposit_months,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc.securityDeposit,
        })
        total = calc.total
        subtotal = calc.total
      } else {
        const calc = calculateRegularPayment(formData.monthly_rent, terms)
        items.push({
          name: 'Monthly Rent',
          quantity: 1,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc,
        })
        total = calc
        subtotal = calc
      }

      // Format dates
      const invoiceDate = formData.invoice_date && formData.invoice_date.includes('T')
        ? formData.invoice_date.split('T')[0]
        : formData.invoice_date || ''
      const dueDate = formData.due_date && formData.due_date.includes('T')
        ? formData.due_date.split('T')[0]
        : formData.due_date || ''

      // Generate invoice number
      const invoiceNumber = `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-6)}`

      // Prepare owner data
      const ownerData = selectedOwner.value
        ? {
            name: `${selectedOwner.value.first_name} ${selectedOwner.value.last_name}`,
            companyName: selectedOwner.value.company_name,
            phone: selectedOwner.value.phone,
            email: selectedOwner.value.email,
            address: selectedOwner.value.address
              ? {
                  street: selectedOwner.value.address.street,
                  city: selectedOwner.value.address.city,
                  region: selectedOwner.value.address.region,
                  country: selectedOwner.value.address.country,
                  postal_code: selectedOwner.value.address.postal_code,
                }
              : undefined,
            taxInfo: selectedOwner.value.tax_info
              ? {
                  tax_id: selectedOwner.value.tax_info.tax_id,
                  tax_type: selectedOwner.value.tax_info.tax_type,
                }
              : undefined,
          }
        : undefined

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
                  region: selectedRenter.value.address.region,
                  country: selectedRenter.value.address.country,
                  postal_code: selectedRenter.value.address.postal_code,
                }
              : undefined,
          }
        : undefined

      // Prepare property data
      const propertyData = selectedProperty.value
        ? {
            title: selectedProperty.value.title,
            property_code: selectedProperty.value.property_code,
            address: selectedProperty.value.address
              ? {
                  street: selectedProperty.value.address.street,
                  city: selectedProperty.value.address.city,
                  district: selectedProperty.value.address.district,
                  country: selectedProperty.value.address.country,
                }
              : undefined,
          }
        : undefined

      dataToUse = {
        invoiceNumber,
        invoiceDate,
        dueDate,
        status: 'unpaid',
        currency: 'XOF',
        items,
        subtotal,
        taxAmount: 0,
        total,
        amountPaid: 0,
        balanceDue: total,
        owner: ownerData,
        renter: renterData,
        property: propertyData,
        notes: formData.notes || undefined,
      }
    }

    // Use document generation API - match Postman collection structure exactly
    // Endpoint: POST /api/v1/documents/generate
    // Required: document_type, language, data
    // Optional: template_id
    const generateRequest: any = {
      document_type: 'invoice',
      language: 'en',
      data: dataToUse,
    }
    // Only include template_id if we have one (optional per Postman collection)
    if (templateId) {
      generateRequest.template_id = templateId
    }

    // Link document to the lease (backend tracking)
    generateRequest.related_entity = `lease:${selectedLease.value.id}`

    const response = await documentApi.generateDocument(generateRequest)

    showSuccess.value = true
    setTimeout(() => {
      router.push('/documents')
    }, 2000)
  } catch (err: unknown) {
    console.error('❌ Failed to create invoice:', err)
    showError.value = true
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const errAny = err as any
    const errorMsg = errAny?.response?.data?.message || errAny?.message || 'Failed to create invoice'
    const errorDetails = errAny?.response?.data?.details || ''

    console.error('❌ Error details:', {
      message: errorMsg,
      details: errorDetails,
      status: errAny?.response?.status,
      url: errAny?.config?.url,
      method: errAny?.config?.method,
    })

    // Check for template version errors
    if (errorDetails.includes('no published version found') ||
        errorDetails.includes('published template version not found') ||
        errorMsg.includes('does not have a published version')) {
      errorMessage.value =
        'This template does not have a published version. Please go to Templates Management, ' +
        'view the template versions, and publish a version before generating documents.'
    } else if (errorMsg.includes('template not found') || errorDetails.includes('template not found')) {
      errorMessage.value = 'No invoice template available. Please create a template first in Documents > Templates, or ask the backend team to set up default templates.'
    } else {
      errorMessage.value = errorMsg
      if (errorDetails) {
        errorMessage.value += `: ${errorDetails}`
      }
    }
  } finally {
    isSubmitting.value = false
  }
}

// Document type labels
const documentTypeLabels: Record<string, string> = {
  invoice: 'Invoices',
  receipt: 'Receipts',
  lease: 'Lease Agreements',
  notice: 'Notices',
  statement: 'Statements',
  contract: 'Contracts',
  inspection: 'Inspections',
  letter: 'Letters',
  proposal_invoice: 'Proposals & Invoices',
  report: 'Reports',
  work_order: 'Work Orders',
}

// Group templates by document type (combines API templates and design variants)
const groupedTemplates = computed(() => {
  const groups: Record<string, any[]> = {}

  // Add API templates
  availableDocumentTemplates.value.forEach((template: any) => {
    const type = template.document_type || 'other'
    if (!groups[type]) groups[type] = []
    groups[type].push({
      ...template,
      source: 'api',
      isVariant: false,
    })
  })

  // Add design variants
  templateDesignVariants.value.forEach((variant: TemplateVariant) => {
    const type = variant.category || 'other'
    if (!groups[type]) groups[type] = []
    groups[type].push({
      id: variant.id,
      template_id: variant.id,
      name: variant.name,
      document_type: variant.category,
      description: variant.description,
      html_template: variant.template,
      is_default: false,
      is_active: true,
      source: 'variant',
      isVariant: true,
      variant: variant,
    })
  })

  return groups
})

// Load all document templates (no filter) and design variants
const loadDocumentTemplates = async () => {
  isLoadingTemplates.value = true
  try {
    // Load all templates from API
    const response = await documentApi.listTemplates()
    const templates = response.templates || response.Templates || []
    availableDocumentTemplates.value = favoriteStore.sortWithFavoritesFirst(templates)

    // Load template design variants
    try {
      // Define default templates for variants (same as CreateTemplatePage)
      const defaultTemplates: Record<string, string> = {
        invoice: `<!doctype html><html><head><style>body{font-family:Arial,sans-serif;padding:20px}h1{color:#333;border-bottom:2px solid #2563EB;padding-bottom:10px}.header{display:flex;justify-content:space-between;margin-bottom:30px}.invoice-details{text-align:right}table{width:100%;border-collapse:collapse;margin:20px 0}th{background:#f3f4f6;text-align:left;padding:10px}td{padding:10px;border-bottom:1px solid #e5e7eb}.total{text-align:right;font-size:1.2em;font-weight:bold;margin-top:20px}</style></head><body><div class="header"><div><h1>INVOICE</h1><div style="margin-top:10px">{{data.company.name}}<br>{{data.company.address.city}}</div></div><div class="invoice-details"><strong>Invoice #:</strong> {{data.invoiceNumber}}<br><strong>Date:</strong> {{formatDate data.invoiceDate "DD MMM YYYY"}}<br><strong>Due Date:</strong> {{formatDate data.dueDate "DD MMM YYYY"}}</div></div><div style="margin-bottom:30px"><strong>Bill To:</strong><br>{{data.renter.name}}<br>{{data.renter.email}}</div><table><thead><tr><th>Description</th><th>Quantity</th><th>Unit Price</th><th>Amount</th></tr></thead><tbody>{{#each data.items}}<tr><td>{{name}}</td><td>{{#if quantity}}{{quantity}}{{else}}-{{/if}}</td><td>{{formatCurrency unitPrice ../data.currency}}</td><td>{{formatCurrency totalAmount ../data.currency}}</td></tr>{{/each}}</tbody></table><div class="total">Total: {{formatCurrency data.total data.currency}}</div></body></html>`,
        receipt: `<!doctype html><html><head><style>body{font-family:Arial,sans-serif;padding:20px;max-width:800px;margin:0 auto;border:1px solid #ddd}.header{text-align:center;border-bottom:2px solid #2563EB;padding-bottom:20px;margin-bottom:20px}h1{margin:0;color:#333}.receipt-info{display:flex;justify-content:space-between;margin-bottom:20px}.amount-box{background:#f0fdf4;border:1px solid #2563EB;padding:15px;text-align:center;font-size:1.5em;color:#15803d;border-radius:8px;margin:20px 0}</style></head><body><div class="header"><h1>PAYMENT RECEIPT</h1><p>{{data.company.name}}</p></div><div class="receipt-info"><div><strong>Receipt #:</strong> {{data.receiptNumber}}<br><strong>Date:</strong> {{formatDate data.paymentDate "DD MMM YYYY"}}</div><div><strong>Payment Method:</strong> {{data.paymentMethod}}</div></div><div class="amount-box">{{formatCurrency data.paymentAmount data.currency}}</div><p>Received from <strong>{{data.renter.name}}</strong> for rental payment.</p><p><strong>Property:</strong> {{data.property.address.street}}</p><p><strong>Period:</strong> {{data.period.month}} {{data.period.year}}</p><div style="margin-top:40px;border-top:1px dashed #ccc;padding-top:10px;font-size:0.8em;text-align:center">Thank you for your payment!</div></body></html>`,
        lease: `<!doctype html><html><head><style>body{font-family:Arial,sans-serif;padding:40px;line-height:1.6}h1{text-align:center;margin-bottom:30px;text-transform:uppercase}h2{color:#333;border-bottom:1px solid #ccc;padding-bottom:5px;margin-top:20px}.section{margin-bottom:20px}.parties{display:flex;justify-content:space-between;margin-bottom:30px}.party{width:45%}</style></head><body><h1>LEASE AGREEMENT</h1><div class="parties"><div class="party"><strong>Landlord:</strong><br>{{data.company.name}}<br>{{data.company.address.city}}</div><div class="party"><strong>Tenant:</strong><br>{{data.renterName}}</div></div><div class="section"><h2>1. PROPERTY</h2><p>The Landlord agrees to rent to the Tenant the property located at: <strong>{{data.propertyAddress}}</strong>.</p></div><div class="section"><h2>2. TERM</h2><p>The lease begins on <strong>{{formatDate data.startDate "DD MMM YYYY"}}</strong> and ends on <strong>{{formatDate data.endDate "DD MMM YYYY"}}</strong>.</p></div><div class="section"><h2>3. RENT</h2><p>The Tenant agrees to pay a monthly rent of <strong>{{formatCurrency data.monthlyRent data.currency}}</strong>.</p></div><div style="margin-top:50px;display:flex;justify-content:space-between"><div style="border-top:1px solid #000;width:40%;padding-top:10px">Landlord Signature</div><div style="border-top:1px solid #000;width:40%;padding-top:10px">Tenant Signature</div></div></body></html>`,
        notice: `<!doctype html><html><head><style>body{font-family:Arial,sans-serif;padding:40px;line-height:1.6}h1{text-align:center;color:#dc2626;margin-bottom:30px}p{margin-bottom:15px}.date{text-align:right;margin-bottom:30px}</style></head><body><div class="date">{{formatDate data.documentDate "DD MMM YYYY"}}</div><h1>NOTICE TO TENANT</h1><p><strong>To:</strong> {{data.renter.name}}</p><p><strong>Property:</strong> {{data.property.address.street}}</p><p>This notice serves to inform you regarding the above property.</p><p>Please contact the management office immediately.</p><div style="margin-top:40px"><p>Sincerely,</p><p>{{data.company.name}}</p></div></body></html>`,
        statement: `<!doctype html><html><head><style>body{font-family:Arial,sans-serif;padding:20px}h1{color:#333;border-bottom:2px solid #2563EB;padding-bottom:10px}table{width:100%;border-collapse:collapse;margin:20px 0}th,td{padding:10px;border-bottom:1px solid #eee;text-align:left}.amount{text-align:right}.summary{margin-top:30px;background:#f9f9f9;padding:20px}</style></head><body><h1>FINANCIAL STATEMENT</h1><p><strong>Owner:</strong> {{data.ownerName}}</p><p><strong>Period:</strong> {{data.period}}</p><table><thead><tr><th>Date</th><th>Description</th><th class="amount">Amount</th></tr></thead><tbody>{{#each data.transactions}}<tr><td>{{date}}</td><td>{{description}}</td><td class="amount">{{formatCurrency amount ../data.currency}}</td></tr>{{/each}}</tbody></table><div class="summary"><p><strong>Total Income:</strong> {{formatCurrency data.totalIncome data.currency}}</p><p><strong>Total Expenses:</strong> {{formatCurrency data.totalExpenses data.currency}}</p><h3>Net Income: {{formatCurrency data.netIncome data.currency}}</h3></div></body></html>`
      }
      const variants = await getTemplateVariants(defaultTemplates)
      templateDesignVariants.value = variants
    } catch (variantError) {
      console.warn('Failed to load template variants:', variantError)
      templateDesignVariants.value = []
    }

    // Set active tab to invoice if available, otherwise first available document type
    if (Object.keys(groupedTemplates.value).length > 0) {
      const firstKey = Object.keys(groupedTemplates.value)[0]
      activeTab.value = groupedTemplates.value.invoice ? 'invoice' : (firstKey || 'invoice')
    }

    // When a default invoice template exists, select it and skip the gallery (same as owner statement flow)
    try {
      const defaultInvoice = await documentApi.getDefaultTemplate('invoice')
      if (defaultInvoice && Object.keys(groupedTemplates.value).length > 0) {
        const defaultId = defaultInvoice.id || (defaultInvoice as any).template_id
        if (defaultId) {
          const found = (Object.values(groupedTemplates.value) as any[][]).flat().find(
            (t: any) => (t.id || t.template_id) === defaultId
          )
          if (found) {
            await selectTemplate(defaultId)
          }
        }
      }
    } catch {
      // Non-fatal: keep gallery visible if default fetch fails
    }

    // When opened from renter detail (Generate document → Invoice), skip gallery: use first invoice template
    if (showTemplateGallery.value && route.query.renterId && groupedTemplates.value.invoice?.length) {
      const first = groupedTemplates.value.invoice[0]
      const firstId = first.id || (first as any).template_id
      if (firstId) await selectTemplate(firstId)
    }
  } catch (error: any) {
    console.error('Failed to load document templates:', error)
  } finally {
    isLoadingTemplates.value = false
  }
}

// Select template from gallery
const selectTemplate = async (templateId: string) => {
  // Find template in grouped templates (could be from API or variant)
  let template: any = null
  for (const templates of Object.values(groupedTemplates.value)) {
    const found = templates.find((t: any) =>
      (t.id || t.template_id) === templateId
    )
    if (found) {
      template = found
      break
    }
  }

  if (template) {
    selectedTemplate.value = template
    selectedDocumentTemplateId.value = templateId

    // Hide gallery
    showTemplateGallery.value = false

    // Show loading animation if invoice type
    if (template.document_type === 'invoice') {
      isLoadingTemplate.value = true
    }

    // If it's a design variant, use its HTML directly
    if (template.isVariant && template.variant) {
      selectedTemplateHtml.value = template.variant.template
      templateFields.value = []
      templateFormData.value = {}
      showPreview.value = true

      // Register Handlebars helpers
      registerHandlebarsHelpers()

      // Update preview
      await updatePreview()
      isLoadingTemplate.value = false
    } else {
      // Load template details from API
      await loadTemplateHtml(templateId)
      isLoadingTemplate.value = false
    }
  }
}

// Store branding settings
const brandSettings = ref<any>(null)

// Load branding settings
const loadBrandingSettings = async () => {
  try {
    brandSettings.value = await brandService.getMergedBrandSettings()
    // Update preview if template is loaded
    if (selectedTemplateHtml.value) {
      updatePreviewData()
    }
  } catch (error) {
    console.error('Failed to load branding settings:', error)
  }
}

// Load template HTML content and fields
const loadTemplateHtml = async (templateId: string) => {
  if (!templateId) {
    selectedTemplateHtml.value = ''
    templateFields.value = []
    templateFormData.value = {}
    showPreview.value = false
    return
  }

  isLoadingFields.value = true
  showPreview.value = true

  try {
    const template = await documentApi.getTemplate(templateId)

    selectedTemplateHtml.value = template.html_template || ''

    // Load template fields
    templateFields.value = template.fields || []

    // Initialize form data if fields exist
    if (templateFields.value.length > 0) {
      templateFormData.value = initializeFormData(templateFields.value)
      // Populate with entity data
      populateFormWithEntityData()
    } else {
      // Fallback: use existing form data structure
      templateFormData.value = {}
    }

    // Register Handlebars helpers
    registerHandlebarsHelpers()

    // Update preview data when template is loaded
    await updatePreview()
  } catch (error: any) {
    console.error('Failed to load template:', error)
    selectedTemplateHtml.value = ''
    templateFields.value = []
    templateFormData.value = {}
  } finally {
    isLoadingFields.value = false
  }
}

const registerHandlebarsHelpers = () => {
  registerDocumentHandlebarsHelpers()
}

// Populate form data with selected entity data (preserves user input)
const populateFormWithEntityData = () => {
  if (!templateFormData.value || templateFields.value.length === 0) return

  // Populate customer/renter data from selectedCustomer (renter or prospect) or selectedRenter (fallback)
  const customerSource = selectedCustomer.value || selectedRenter.value
  if (customerSource) {
    const phone = (customerSource as { phone?: string; phone_number?: string }).phone
      ?? (customerSource as { phone?: string; phone_number?: string }).phone_number
      ?? ''
    const customerField = templateFields.value.find(f => f.name === 'customer' || f.name === 'renter')
    if (customerField && customerField.type === 'object') {
      if (!templateFormData.value[customerField.name]) {
        templateFormData.value[customerField.name] = {}
      }
      const customer = templateFormData.value[customerField.name]
      if (customerField.props) {
        customerField.props.forEach(prop => {
          // Only populate if field is empty (preserve user input)
          if (prop === 'name' && !customer.name) {
            customer.name = `${customerSource.first_name || ''} ${customerSource.last_name || ''}`.trim()
          } else if (prop === 'email' && !customer.email) {
            customer.email = customerSource.email || ''
          } else if (prop === 'phone' && !customer.phone) {
            customer.phone = phone
          } else if (prop === 'company' && !customer.company) {
            customer.company = (customerSource as any).company_name || ''
          } else if (prop === 'address' && !customer.address) {
            customer.address = (customerSource as any).address?.street || ''
          } else if (prop === 'city' && !customer.city) {
            customer.city = (customerSource as any).address?.city || ''
          } else if (prop === 'state' && !customer.state) {
            customer.state = (customerSource as any).address?.region || ''
          } else if (prop === 'zipCode' && !customer.zipCode) {
            customer.zipCode = (customerSource as any).address?.postal_code || ''
          }
        })
      }
    }
  }

  // Populate property data (preserves user input)
  if (selectedProperty.value) {
    const propertyField = templateFields.value.find(f => f.name === 'property')
    if (propertyField && propertyField.type === 'object') {
      if (!templateFormData.value[propertyField.name]) {
        templateFormData.value[propertyField.name] = {}
      }
      const property = templateFormData.value[propertyField.name]
      if (propertyField.props) {
        propertyField.props.forEach(prop => {
          // Only populate if field is empty (preserve user input)
          if (prop === 'address' && !property.address) {
            property.address = selectedProperty.value!.address?.street || selectedProperty.value!.title || ''
          } else if (prop === 'city' && !property.city) {
            property.city = selectedProperty.value!.address?.city || selectedProperty.value!.city || ''
          } else if (prop === 'state' && !property.state) {
            property.state = selectedProperty.value!.address?.district || selectedProperty.value!.region || ''
          } else if (prop === 'zipCode' && !property.zipCode) {
            // Note: postal_code not available in current API response structure
            property.zipCode = ''
          } else if (prop === 'unit' && !property.unit) {
            property.unit = selectedProperty.value!.property_code || ''
          }
        })
      }
    }
  }

  // Set invoice dates
  const invoiceDateField = templateFields.value.find(f => f.name === 'invoiceDate' || f.name === 'invoice_date')
  if (invoiceDateField && formData.invoice_date) {
    templateFormData.value[invoiceDateField.name] = formData.invoice_date
  }

  const dueDateField = templateFields.value.find(f => f.name === 'dueDate' || f.name === 'due_date')
  if (dueDateField && formData.due_date) {
    templateFormData.value[dueDateField.name] = formData.due_date
  }

  // Generate invoice number if field exists
  const invoiceNumberField = templateFields.value.find(f => f.name === 'invoiceNumber' || f.name === 'invoice_number')
  if (invoiceNumberField && !templateFormData.value[invoiceNumberField.name]) {
    templateFormData.value[invoiceNumberField.name] = `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-6)}`
  }
}

// Update preview data based on current form state
const updatePreviewData = () => {
  try {
    // Use actual form data for preview, with fallbacks for missing data
    const invoiceDate = formData.invoice_date || new Date().toISOString().split('T')[0]
    const dueDate = formData.due_date || (formData.invoice_date ? new Date(new Date(formData.invoice_date).getTime() + 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0] : new Date(Date.now() + 5 * 24 * 60 * 60 * 1000).toISOString().split('T')[0])
    const invoiceNumber = `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-6)}`

    // Calculate items based on current form state
    const terms = paymentTerms.value
    let items: Array<{
      name: string
      quantity: number
      unitPrice: number
      taxAmount: number
      totalAmount: number
    }> = []
    let subtotal = 0
    let total = 0

    if (formData.monthly_rent > 0) {
      if (formData.is_first_payment) {
        const calc = calculateFirstPayment(formData.monthly_rent, terms)
        items.push({
          name: `Advance Rent - ${terms.advance_months} months`,
          quantity: terms.advance_months,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc.advancePayment,
        })
        items.push({
          name: 'Current Month Rent',
          quantity: 1,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc.currentMonth,
        })
        items.push({
          name: `Security Deposit - ${terms.security_deposit_months} month`,
          quantity: terms.security_deposit_months,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc.securityDeposit,
        })
        total = calc.total
        subtotal = calc.total
      } else {
        const calc = calculateRegularPayment(formData.monthly_rent, terms)
        items.push({
          name: 'Monthly Rent',
          quantity: 1,
          unitPrice: formData.monthly_rent,
          taxAmount: 0,
          totalAmount: calc,
        })
        total = calc
        subtotal = calc
      }
    } else {
      // Fallback sample data if no rent amount entered
      items = [
        {
          name: 'Monthly Rent',
          quantity: 1,
          unitPrice: 150000,
          taxAmount: 0,
          totalAmount: 150000,
        },
      ]
      subtotal = 150000
      total = 150000
    }

    // Prepare owner data
    const ownerData = selectedOwner.value
      ? {
          name: `${selectedOwner.value.first_name} ${selectedOwner.value.last_name}`,
          companyName: selectedOwner.value.company_name,
          phone: selectedOwner.value.phone,
          email: selectedOwner.value.email,
          address: selectedOwner.value.address
            ? {
                street: selectedOwner.value.address.street,
                city: selectedOwner.value.address.city,
                region: selectedOwner.value.address.region,
                country: selectedOwner.value.address.country,
                postal_code: selectedOwner.value.address.postal_code,
              }
            : undefined,
          taxInfo: selectedOwner.value.tax_info
            ? {
                tax_id: selectedOwner.value.tax_info.tax_id,
                tax_type: selectedOwner.value.tax_info.tax_type,
              }
            : undefined,
        }
      : undefined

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
                region: selectedRenter.value.address.region,
                country: selectedRenter.value.address.country,
                postal_code: selectedRenter.value.address.postal_code,
              }
            : undefined,
        }
      : undefined

    // Prepare property data
    const propertyData = selectedProperty.value
      ? {
          title: selectedProperty.value.title,
          property_code: selectedProperty.value.property_code,
          address: selectedProperty.value.address
            ? {
                street: selectedProperty.value.address.street,
                city: selectedProperty.value.address.city,
                district: selectedProperty.value.address.district,
                country: selectedProperty.value.address.country,
              }
            : undefined,
        }
      : undefined

    // Get customer/renter name (from selectedCustomer = renter or prospect)
    const customerName = selectedCustomer.value
      ? `${selectedCustomer.value.first_name || ''} ${selectedCustomer.value.last_name || ''}`.trim() || selectedCustomer.value.email || 'Customer'
      : renterData?.name || 'Customer'

    const customerEmail = selectedCustomer.value?.email || renterData?.email || ''
    const customerPhone = (selectedCustomer.value as { phone?: string; phone_number?: string })?.phone
      ?? (selectedCustomer.value as { phone?: string; phone_number?: string })?.phone_number
      ?? renterData?.phone
      ?? ''

    // Map data structure to match template expectations (same as CreateTemplatePage sample data)
    previewData.value = {
      invoiceNumber,
      invoiceDate,
      dueDate,
      status: 'unpaid',
      currency: 'XOF',
      items,
      subtotal,
      taxAmount: 0,
      total,
      amountPaid: 0,
      balanceDue: total,
      // Map owner to company (template expects 'company')
      // Use owner from property if available, otherwise show placeholder
      company: ownerData
        ? {
            name: ownerData.companyName || ownerData.name || `${ownerData.name || 'Property Owner'}`,
            contact_name: ownerData.name || '',
            phone: ownerData.phone || '',
            email: ownerData.email || '',
            address: ownerData.address
              ? {
                  street: ownerData.address.street || '',
                  city: ownerData.address.city || '',
                  region: ownerData.address.region || '',
                  country: ownerData.address.country || '',
                  postal_code: ownerData.address.postal_code || '',
                }
              : { city: '' },
            logo_url: '',
          }
        : selectedProperty.value
          ? {
              // If property is selected but owner not loaded yet, show placeholder
              name: 'Property Owner',
              contact_name: 'Owner information',
              phone: '',
              email: '',
              address: { city: '' },
              logo_url: '',
            }
          : {
              name: 'Property Management Company',
              contact_name: '',
              phone: '',
              email: '',
              address: { city: '' },
              logo_url: '',
            },
      renter: {
        name: customerName,
        email: customerEmail,
        phone: customerPhone,
        address: renterData?.address || (selectedCustomer.value as Renter)?.address || undefined,
      },
      property: propertyData
        ? {
            title: propertyData.title || '',
            type: 'Appartement', // Default type
            bedrooms: 0, // Could be extracted from property if available
            address: propertyData.address || {
              street: '',
              city: '',
            },
          }
        : {
            title: 'Property',
            type: 'Appartement',
            bedrooms: 0,
            address: {
              street: '',
              city: '',
            },
          },
      // Add lease information if available (template expects this)
      lease: selectedProperty.value
        ? {
            type: 'Habitation', // Default lease type
            duration: 1, // Default duration
            start_date: new Date().toISOString().split('T')[0],
            monthly_rent: formData.monthly_rent || 0,
            payment_frequency: 'Mensuel',
          }
        : {
            type: 'Habitation',
            duration: 1,
            start_date: new Date().toISOString().split('T')[0],
            monthly_rent: formData.monthly_rent || 0,
            payment_frequency: 'Mensuel',
          },
      notes: formData.notes || undefined,
      // Inject brand settings into preview data
      brand: brandSettings.value ? {
        primaryColor: brandSettings.value.primaryColor,
        secondaryColor: brandSettings.value.secondaryColor,
        accentColor: brandSettings.value.accentColor,
        textColor: brandSettings.value.textColor,
        backgroundColor: brandSettings.value.backgroundColor,
        logoUrl: brandSettings.value.logoUrl,
        logoWidth: brandSettings.value.logoWidth,
        logoHeight: brandSettings.value.logoHeight,
        fontFamily: brandSettings.value.fontFamily,
        headingFont: brandSettings.value.headingFont,
        footerText: brandSettings.value.footerText,
      } : undefined,
      // Also map branding to branding object for backward compatibility with templates using {{branding.*}}
      branding: brandSettings.value ? {
        companyName: brandSettings.value.companyName, // Not available in MergedBrandSettings directly but company.name is used
        logoUrl: brandSettings.value.logoUrl,
        primaryColor: brandSettings.value.primaryColor,
        secondaryColor: brandSettings.value.secondaryColor,
        accentColor: brandSettings.value.accentColor,
        textColor: brandSettings.value.textColor,
        backgroundColor: brandSettings.value.backgroundColor,
        fontFamily: brandSettings.value.fontFamily,
        headingFont: brandSettings.value.headingFont,
        footerText: brandSettings.value.footerText,
      } : undefined,
    }
  } catch (error: any) {
    console.error('Failed to prepare preview data:', error)
    previewData.value = {}
  }
}

// Update preview with template form data (new approach)
const updatePreview = async () => {
  if (!selectedTemplateHtml.value) {
    console.warn('⚠️ Cannot generate preview: No template HTML loaded')
    previewHtml.value = ''
    return
  }

  isGeneratingPreview.value = true

  try {
    // Always compute fallback data (has totals/currency/brand-safe defaults)
    updatePreviewData()
    const fallbackData = previewData.value

    // Prefer template-driven data when fields exist; otherwise fallback
    let dataToUse: Record<string, any> = templateFields.value.length > 0
      ? templateFormData.value
      : fallbackData

    // Merge fallback for missing or incompatible shapes
    // Handle incorrectly typed fields from API (e.g., invoiceNumber marked as "array" but should be string)
    const normalizedData: Record<string, any> = { ...fallbackData }

    // Override with template form data, but normalize types
    Object.keys(dataToUse).forEach(key => {
      const value = (dataToUse as any)[key]
      const field = templateFields.value.find(f => f.name === key)

      // Normalize incorrectly typed fields
      if (key === 'invoiceNumber' || key === 'invoiceDate' || key === 'dueDate') {
        // These are marked as "array" in API but should be strings
        if (typeof value === 'string' && value) {
          normalizedData[key] = value
        } else if (Array.isArray(value) && value.length > 0) {
          normalizedData[key] = value[0] // Take first element if it's an array
        } else {
          normalizedData[key] = fallbackData[key] || ''
        }
      } else if (key === 'items') {
        // Items should always be an array
        if (Array.isArray(value) && value.length > 0) {
          normalizedData[key] = value
        } else {
          normalizedData[key] = fallbackData.items || []
        }
      } else if (key === 'total' || key === 'subtotal') {
        // Total should be a number/string, not array
        if (typeof value === 'number' || (typeof value === 'string' && value)) {
          normalizedData[key] = value
        } else if (Array.isArray(value) && value.length > 0) {
          normalizedData[key] = value[0]
        } else {
          normalizedData[key] = fallbackData[key] || 0
        }
      } else if (field?.type === 'object' && typeof value === 'object' && value !== null) {
        // Merge object fields
        normalizedData[key] = {
          ...(fallbackData[key] || {}),
          ...value,
        }
      } else if (value !== '' && value !== null && value !== undefined) {
        // Use template value if it's not empty
        normalizedData[key] = value
      }
    })

    // Ensure required fields are present
    dataToUse = {
      ...normalizedData,
      // Force required structure
      company: {
        ...(fallbackData.company || {}),
        ...(normalizedData.company || {}),
      },
      renter: {
        ...(fallbackData.renter || {}),
        ...(normalizedData.renter || {}),
      },
      items: Array.isArray(normalizedData.items) && normalizedData.items.length > 0
        ? normalizedData.items
        : fallbackData.items || [],
      invoiceDate: normalizedData.invoiceDate || fallbackData.invoiceDate,
      dueDate: normalizedData.dueDate || fallbackData.dueDate,
      invoiceNumber: normalizedData.invoiceNumber || fallbackData.invoiceNumber,
      total: normalizedData.total ?? fallbackData.total,
      currency: normalizedData.currency || fallbackData.currency || 'XOF',
    }

    // Get branding
    const branding = await brandService.getMergedBrandSettings()

    // Get company/owner info
    const companyName = selectedOwner.value?.company_name || dataToUse.company?.name || 'Company Name'
    const companyPhone = selectedOwner.value?.phone || dataToUse.company?.phone || ''
    const companyEmail = selectedOwner.value?.email || dataToUse.company?.email || 'info@company.com'
    const companyAddress = selectedOwner.value?.address?.street || dataToUse.company?.address?.street || ''

    const brandingData = {
      companyName,
      logoUrl: branding.logoUrl || dataToUse.company?.logo_url || '',
      phone: companyPhone,
      email: companyEmail,
      website: dataToUse.company?.website || '',
      address: companyAddress,
      primaryColor: branding.primaryColor || '#2563eb',
      secondaryColor: branding.secondaryColor || '#3B82F6',
      accentColor: branding.accentColor || '#f97316',
      textColor: branding.textColor || '#1a1a1a',
      backgroundColor: branding.backgroundColor || '#ffffff',
      fontFamily: branding.fontFamily || 'Inter, sans-serif',
      headingFont: branding.headingFont || 'Inter, sans-serif',
      footerText: branding.footerText || '',
    }

    let templateHtml = selectedTemplateHtml.value

    // Replace branding placeholders
    templateHtml = templateHtml.replace(/\{\{branding\.(\w+)\}\}/g, (match, key) => {
      const value = (brandingData as Record<string, unknown>)[key] || ''
      return String(value)
    })

    const template = Handlebars.compile(templateHtml)

    // Ensure company data is properly structured
    const finalData = {
      ...dataToUse,
      company: {
        ...(dataToUse.company || {}),
        name: companyName,
        logo_url: brandingData.logoUrl,
        phone: companyPhone,
        email: companyEmail,
        website: brandingData.website,
        address: {
          ...(dataToUse.company?.address || {}),
          street: companyAddress,
        },
      },
    }

    const rendered = template({
      data: finalData,
      branding: brandingData,
      locale: i18next.language || 'en',
    })

    previewHtml.value = rendered
    previewData.value = finalData

  } catch (error) {
    console.error('❌ Failed to update preview:', error)
    previewHtml.value = `<div style="padding:20px;color:red;border:1px solid red;border-radius:8px;margin:20px;">
      <h3 style="margin-bottom:10px;">Preview Error</h3>
      <p>${(error as Error).message}</p>
      <details style="margin-top:10px;font-size:12px;color:#666;">
        <summary>Debug Info</summary>
        <pre style="margin-top:5px;padding:10px;background:#f5f5f5;border-radius:4px;overflow:auto;">${JSON.stringify({
          hasTemplateHtml: !!selectedTemplateHtml.value,
          templateHtmlLength: selectedTemplateHtml.value?.length || 0,
          hasTemplateFields: templateFields.value.length > 0,
          hasTemplateFormData: Object.keys(templateFormData.value).length > 0,
        }, null, 2)}</pre>
      </details>
    </div>`
  } finally {
    isGeneratingPreview.value = false
  }
}

// Debounced preview update for real-time updates
const debouncedPreviewUpdate = debounce(async () => {
  await updatePreview()
}, 400)

// Watch for template selection changes (legacy - now handled by selectTemplate)
watch(selectedDocumentTemplateId, async (newTemplateId) => {
  if (newTemplateId && !showTemplateGallery.value) {
    await loadTemplateHtml(newTemplateId)
  } else if (!newTemplateId) {
    selectedTemplateHtml.value = ''
    templateFields.value = []
    templateFormData.value = {}
    previewHtml.value = ''
    showPreview.value = false
  }
})

// Watch for form data changes to update preview (fallback mode)
watch(
  [
    () => formData.property_id,
    () => formData.renter_id,
    () => formData.monthly_rent,
    () => formData.is_first_payment,
    () => formData.invoice_date,
    () => formData.due_date,
    () => formData.country_code,
    () => formData.notes,
  ],
  () => {
    // Update preview data if template is loaded
    if (selectedTemplateHtml.value) {
      if (templateFields.value.length === 0) {
        // Fallback mode - update preview data and regenerate preview
        updatePreviewData()
        updatePreview()
      } else {
        // Template fields mode - update entity data and preview
        populateFormWithEntityData()
        debouncedPreviewUpdate()
      }
    }
  },
  { deep: true }
)

// Watch for selected customer ID (composite id: renter-{id} or prospect-{id})
watch(
  () => selectedCustomerId.value,
  (customerId) => {
    if (customerId) {
      selectedCustomer.value = customers.value.find(c => c.compositeId === customerId) || null
    } else {
      selectedCustomer.value = null
    }
  }
)

// Watch for selected customer object
watch(
  () => selectedCustomer.value,
  (customer) => {
    if (customer && selectedTemplateHtml.value) {
      if (templateFields.value.length > 0) {
        populateFormWithEntityData()
        debouncedPreviewUpdate()
      } else {
        // Fallback mode - update preview when customer changes
        updatePreviewData()
        updatePreview()
      }
    }
  },
  { deep: true }
)

// Watch for selected property
watch(
  () => selectedProperty.value,
  (property) => {
    if (property && selectedTemplateHtml.value) {
      if (templateFields.value.length > 0) {
        populateFormWithEntityData()
        debouncedPreviewUpdate()
      } else {
        // Fallback mode - update preview when property changes
        updatePreviewData()
        updatePreview()
      }
    }
  },
  { deep: true }
)

// Watch for selected owner/renter changes (fallback)
watch(
  [() => selectedOwner.value, () => selectedRenter.value],
  () => {
    // Update preview data if template is loaded
    if (selectedTemplateHtml.value) {
      if (templateFields.value.length > 0) {
        // Populate form with entity data
        populateFormWithEntityData()
        debouncedPreviewUpdate()
      } else {
        // Fallback mode - update preview data and regenerate preview
        updatePreviewData()
        updatePreview()
      }
    }
  },
  { deep: true }
)

// Watch template form data for real-time preview updates
watch(
  () => templateFormData.value,
  () => {
    if (selectedTemplateHtml.value && templateFields.value.length > 0) {
      debouncedPreviewUpdate()
    }
  },
  { deep: true }
)

onMounted(async () => {
  await loadData()
  await loadDocumentTemplates()
  await loadBrandingSettings()

  // If default was applied in loadDocumentTemplates (gallery skipped), ensure preview is ready
  if (!showTemplateGallery.value && selectedDocumentTemplateId.value) {
    if (!selectedTemplateHtml.value) {
      await loadTemplateHtml(selectedDocumentTemplateId.value)
    } else {
      await updatePreview()
    }
  }
})
</script>

<template>
  <div class="h-[calc(100vh-64px)] overflow-hidden bg-zinc-50 flex flex-col">
    <!-- Header -->
    <div class="bg-card border-b border-border px-6 py-4">
      <div class="max-w-7xl mx-auto">
        <PageTitle
          :title="showTemplateGallery ? t('documents.generate.title', 'Generate Document') : t('invoices.generateInvoice')"
          size="md"
        >
          <template #actions>
            <button
              @click="handleCancel"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
            >
              <ArrowLeft class="w-4 h-4" />
              {{ t('common.buttons.cancel') }}
            </button>
          </template>
        </PageTitle>
      </div>
    </div>

    <!-- Main Content Area -->
    <div class="flex-1 flex overflow-hidden">
      <!-- Template Gallery View -->
      <div v-if="showTemplateGallery" class="flex-1 overflow-y-auto bg-background">
        <div class="max-w-7xl mx-auto p-6">
          <!-- Error Alert -->
          <div v-if="showError" class="mb-6 p-4 border border-red-200 rounded-lg bg-red-50">
            <div class="flex items-center">
              <AlertCircle class="w-4 h-4 text-red-600" />
              <div class="ml-2 text-red-800 text-sm">{{ errorMessage }}</div>
            </div>
          </div>

          <div class="mb-6">
            <h1 class="text-2xl font-bold text-foreground mb-2">{{ t('invoices.selectTemplate', 'Select a Template') }}</h1>
            <p class="text-muted-foreground">{{ t('invoices.chooseTemplate', 'Choose a document template to get started') }}</p>
          </div>

          <!-- Document Type Tabs -->
          <div v-if="isLoadingTemplates" class="flex items-center justify-center py-12">
            <Loader2 class="h-6 w-6 animate-spin text-primary" />
            <span class="ml-2 text-sm text-muted-foreground">{{ t('invoices.loadingTemplates', 'Loading templates...') }}</span>
          </div>

          <div v-else-if="Object.keys(groupedTemplates).length > 0" class="space-y-6">
            <!-- Tabs -->
            <div class="flex gap-2 border-b border-border overflow-x-auto">
              <button
                v-for="(templates, type) in groupedTemplates"
                :key="type"
                @click="activeTab = type"
                :class="[
                  'px-4 py-2 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
                  activeTab === type
                    ? 'border-primary text-primary'
                    : 'border-transparent text-muted-foreground hover:text-foreground',
                ]"
              >
                {{ documentTypeLabels[type] || type }} ({{ templates.length }})
              </button>
            </div>

            <!-- Template Grid -->
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              <div
                v-for="template in groupedTemplates[activeTab]"
                :key="template.id || template.template_id"
                @click="selectTemplate(template.id || template.template_id)"
                :class="[
                  'relative border-2 rounded-lg p-4 cursor-pointer transition-all hover:shadow-lg bg-card',
                  selectedDocumentTemplateId === (template.id || template.template_id)
                    ? 'border-primary bg-primary/5 shadow-md'
                    : 'border-border hover:border-primary/50',
                ]"
              >
                <div v-if="selectedDocumentTemplateId === (template.id || template.template_id)" class="absolute top-3 right-3 bg-primary text-white rounded-full p-1.5">
                  <Check class="h-4 w-4" />
                </div>

                <div class="flex items-start gap-3 mb-3">
                  <div class="p-2 bg-primary/10 rounded-lg">
                    <FileText class="h-5 w-5 text-primary" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center gap-2 mb-1">
                      <span class="text-xs px-2 py-0.5 rounded bg-muted text-muted-foreground font-medium">
                        {{ template.document_type }}
                      </span>
                      <span v-if="template.is_default" class="text-xs px-2 py-0.5 rounded bg-green-100 text-green-700 font-medium">
                        Default
                      </span>
                    </div>
                    <h3 class="text-sm font-semibold text-foreground mb-1">{{ template.name }}</h3>
                    <p class="text-xs text-muted-foreground line-clamp-2">{{ template.description || 'Document template' }}</p>
                    <span v-if="template.isVariant" class="text-xs px-2 py-0.5 rounded bg-primary-100 text-primary-700 font-medium mt-1 inline-block">
                      Design Variant
                    </span>
                  </div>
                </div>
              </div>
              
            </div>

            <div v-if="groupedTemplates[activeTab]?.length === 0" class="text-center py-12 text-muted-foreground">
              <FileText class="h-12 w-12 mx-auto mb-3 text-zinc-300" />
              <p>{{ t('invoices.noTemplatesForType', 'No templates available for this document type') }}</p>
            </div>
          </div>

          <div v-else class="text-center py-12 text-muted-foreground">
            <FileText class="h-12 w-12 mx-auto mb-3 text-zinc-300" />
            <p>{{ t('invoices.noTemplates', 'No templates available') }}</p>
          </div>
        </div>
      </div>

      <!-- Loading Animation (for invoice type) -->
      <div v-else-if="isLoadingTemplate && selectedTemplate?.document_type === 'invoice'" class="flex-1 flex items-center justify-center bg-background">
        <DocumentLoader :message="t('invoices.loadingDocument', 'Loading your document experience...')" />
      </div>

      <!-- Form + Preview Layout -->
      <template v-else>
        <!-- Left Panel: Form -->
        <div class="w-[500px] border-r border-border bg-card overflow-y-auto shrink-0">
          <div class="p-6 space-y-6">
            <!-- Error Alert -->
            <div v-if="showError" class="p-4 border border-red-200 rounded-lg bg-red-50">
              <div class="flex items-center">
                <AlertCircle class="w-4 h-4 text-red-600" />
                <div class="ml-2 text-red-800 text-sm">{{ errorMessage }}</div>
              </div>
            </div>

            <!-- Success Alert -->
            <div v-if="showSuccess" class="p-4 border border-green-200 rounded-lg bg-green-50">
              <div class="flex items-center">
                <CheckCircle class="w-4 h-4 text-green-600" />
                <div class="ml-2 text-green-800 text-sm">{{ t('invoices.messages.invoiceCreated') }}</div>
              </div>
            </div>

            <!-- Customer Selection -->
            <div class="space-y-4">
              <h2 class="text-sm font-semibold uppercase text-muted-foreground tracking-wider">{{ t('invoices.form.customer', 'Customer') }}</h2>

              <template v-if="isLoadingData">
                <div class="h-10 w-full bg-zinc-200 rounded-md animate-pulse"></div>
              </template>
              <template v-else>
                <div class="space-y-2">
                  <SearchableSelect
                    v-model="selectedCustomerId"
                    :options="
                      customers.map((c) => {
                        const phone = (c as { phone?: string; phone_number?: string }).phone
                          ?? (c as { phone?: string; phone_number?: string }).phone_number
                          ?? ''
                        const typeLabel = c.customerType === 'renter' ? t('invoices.form.renterLabel', 'Renter') : t('invoices.form.prospectLabel', 'Prospect')
                        return {
                          value: c.compositeId,
                          label: `${(c.first_name || '').trim()} ${(c.last_name || '').trim()}`.trim() || c.email,
                          description: [typeLabel, c.email, phone].filter(Boolean).join(' • '),
                        }
                      })
                    "
                    :placeholder="t('invoices.form.selectCustomer', 'Select a customer (renter or prospect)')"
                    :search-placeholder="t('invoices.form.searchCustomers', 'Search customers...')"
                    :label="t('invoices.form.customer', 'Customer')"
                    :required="false"
                  />
                </div>
              </template>
            </div>

            <div class="h-px bg-border"></div>

            <!-- Lease Selection (shown when customer is a renter; property/owner derived from lease) -->
            <div v-if="selectedCustomer?.customerType === 'renter'" class="space-y-4">
              <h2 class="text-sm font-semibold uppercase text-muted-foreground tracking-wider">{{ t('invoices.form.lease', 'Lease') }}</h2>

              <template v-if="isLoadingLeases">
                <div class="h-10 w-full bg-zinc-200 rounded-md animate-pulse"></div>
              </template>
              <template v-else-if="renterLeases.length === 0">
                <p class="text-sm text-muted-foreground">
                  {{ t('invoices.form.noLeasesFound', 'No leases found for this renter. Create a lease first in Leases.') }}
                </p>
              </template>
              <template v-else>
                <div class="space-y-2">
                  <SearchableSelect
                    v-model="selectedLeaseId"
                    :options="
                      renterLeases.map((l) => ({
                        value: l.id,
                        label: getLeaseDisplayLabel(l),
                        description: l.start_date && l.end_date
                          ? `${l.start_date.slice(0, 10)} – ${l.end_date.slice(0, 10)}${l.status && l.status !== 'active' ? ` (${l.status})` : ''}`
                          : undefined,
                      }))
                    "
                    :placeholder="t('invoices.form.selectLease', 'Select a lease')"
                    :search-placeholder="t('invoices.form.searchLeases', 'Search leases...')"
                    :label="t('invoices.form.lease', 'Lease')"
                    :required="true"
                  />
                  <p v-if="selectedLease" class="text-xs text-muted-foreground">
                    {{ t('invoices.form.leasePropertyNote', 'Property and owner are taken from the selected lease.') }}
                  </p>
                </div>
              </template>
            </div>
            <div v-else-if="selectedCustomer?.customerType === 'prospect'" class="space-y-4">
              <p class="text-sm text-muted-foreground">
                {{ t('invoices.form.prospectNote', 'Invoices are generated for renters with a lease. Select a renter above to choose a lease.') }}
              </p>
            </div>

            <div class="h-px bg-border"></div>

            <!-- Template Fields Form -->
            <div v-if="templateFields.length > 0" class="space-y-4">
              <h2 class="text-sm font-semibold uppercase text-muted-foreground tracking-wider">{{ t('invoices.form.templateData', 'Template Data') }}</h2>
              <div v-if="isLoadingFields" class="flex items-center justify-center py-8">
                <Loader2 class="h-5 w-5 animate-spin text-muted-foreground" />
              </div>
              <div v-else class="max-h-[600px] overflow-y-auto pr-2">
                <TemplateFieldsForm
                  :fields="templateFields"
                  v-model="templateFormData"
                />
              </div>
            </div>

            <!-- Fallback Form (for templates without fields) -->
            <div v-else-if="selectedDocumentTemplateId && !isLoadingFields" class="space-y-4">
              <h2 class="text-sm font-semibold uppercase text-muted-foreground tracking-wider">{{ t('invoices.form.invoiceDetails', 'Invoice Details') }}</h2>

              <div class="space-y-4">
                <div class="space-y-2">
                  <label for="invoice_date" class="block text-sm font-medium text-zinc-700">
                    {{ t('invoices.form.invoiceDate', 'Invoice Date') }} <RequiredField />
                  </label>
                  <DatePicker
                    id="invoice_date"
                    v-model="invoiceDate"
                    :placeholder="t('invoices.form.selectInvoiceDate', 'Select invoice date')"
                    required
                  />
                </div>

                <div class="space-y-2">
                  <label for="monthly_rent" class="block text-sm font-medium text-zinc-700">
                    {{ t('invoices.form.monthlyRent', 'Monthly Rent (XOF)') }} <RequiredField />
                  </label>
                  <input
                    id="monthly_rent"
                    v-model.number="formData.monthly_rent"
                    type="number"
                    min="0"
                    step="0.01"
                    class="w-full px-3 py-2 border border-zinc-300 rounded-md text-sm focus:ring-2 focus:ring-primary focus:border-primary"
                  />
                </div>

                <div class="space-y-2">
                  <label for="notes" class="block text-sm font-medium text-zinc-700">
                    {{ t('invoices.form.notes') }}
                  </label>
                  <textarea
                    id="notes"
                    v-model="formData.notes"
                    rows="3"
                    class="w-full px-3 py-2 border border-zinc-300 rounded-md text-sm resize-none focus:ring-2 focus:ring-primary focus:border-primary"
                    :placeholder="t('invoices.form.notesPlaceholder', 'Additional notes...')"
                  />
                </div>
              </div>
            </div>

            <!-- Generate Button -->
            <div class="pt-4 border-t border-border">
              <button
                @click="handleComplete"
                :disabled="!canProceed || isSubmitting"
                class="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 text-sm font-medium text-primary-foreground bg-primary border border-transparent rounded-md hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                :title="!canProceed ? `${!selectedLease ? t('invoices.form.missingCustomerLease', 'Missing: Customer & lease') : ''} ${!selectedDocumentTemplateId ? t('invoices.form.missingTemplate', 'Missing: Template') : ''}`.trim() : ''"
              >
                <Loader2 v-if="isSubmitting" class="w-4 h-4 animate-spin" />
                <FileText v-else class="w-4 h-4" />
                {{ isSubmitting ? t('common.labels.loading') : t('invoices.form.generate') }}
              </button>
              <p v-if="!canProceed" class="mt-2 text-xs text-muted-foreground text-center">
                {{ !selectedLease ? t('invoices.form.pleaseSelectCustomerLease', 'Please select a customer (renter) and a lease') : '' }}
                {{ !selectedLease && !selectedDocumentTemplateId ? ` ${t('common.and', 'and')} ` : '' }}
                {{ !selectedDocumentTemplateId ? t('invoices.form.pleaseSelectTemplate', 'Please select a template') : '' }}
              </p>
            </div>
          </div>
        </div>

        <!-- Right Panel: Preview -->
        <div class="flex-1 bg-muted/30 flex flex-col overflow-hidden relative">
          <div class="absolute top-4 right-4 z-10 flex items-center gap-2 bg-background/80 backdrop-blur border border-border p-1.5 rounded-lg shadow-sm">
            <button
              @click="updatePreview"
              class="p-1.5 hover:bg-muted rounded transition-colors"
              :title="t('invoices.refreshPreview', 'Refresh Preview')"
            >
              <Loader2 class="h-4 w-4" :class="{ 'animate-spin': isGeneratingPreview }" />
            </button>
          </div>

          <!-- Preview Container -->
          <div class="flex-1 flex items-center justify-center overflow-auto p-8">
            <div v-if="isLoadingTemplate && selectedTemplate?.document_type !== 'invoice'" class="flex flex-col items-center justify-center py-12">
              <Loader2 class="h-8 w-8 animate-spin text-primary mb-4" />
              <p class="text-sm text-muted-foreground">{{ t('invoices.loadingTemplate', 'Loading template...') }}</p>
            </div>
            <div v-else-if="!selectedDocumentTemplateId" class="flex flex-col items-center justify-center py-12 text-muted-foreground">
              <FileText class="h-12 w-12 mb-4 text-zinc-300" />
              <p class="text-sm">{{ t('invoices.selectTemplatePreview', 'Select a template to see preview') }}</p>
            </div>
            <div v-else-if="isGeneratingPreview && !previewHtml" class="flex flex-col items-center justify-center py-12 text-muted-foreground">
              <Loader2 class="h-8 w-8 animate-spin text-primary mb-4" />
              <p class="text-sm">{{ t('invoices.generatingPreview', 'Generating preview...') }}</p>
            </div>
            <div v-else-if="previewHtml" class="w-full max-w-full min-h-full p-8 bg-white shadow-lg rounded-sm transition-all duration-300" :class="{ 'opacity-50 blur-[1px]': isGeneratingPreview }">
              <ShadowPreview :html="previewHtml" class="w-full h-full max-w-full" />
            </div>
            <div v-else class="flex flex-col items-center justify-center h-[297mm] text-muted-foreground">
              <Eye class="h-12 w-12 mb-4 text-zinc-300" />
              <p class="text-sm">{{ t('invoices.previewWillAppear', 'Preview will appear here') }}</p>
              <p class="text-xs mt-2 text-zinc-400">{{ t('invoices.template', 'Template') }}: {{ selectedDocumentTemplateId ? t('invoices.loaded', 'Loaded') : t('invoices.notSelected', 'Not selected') }}</p>
              <p class="text-xs text-zinc-400">HTML: {{ selectedTemplateHtml ? t('invoices.ready', 'Ready') : t('invoices.missing', 'Missing') }}</p>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.step-fade-enter-active,
.step-fade-leave-active {
  transition: all 0.3s ease;
}

.step-fade-enter-from {
  opacity: 0;
  transform: translateX(20px);
}

.step-fade-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

.preview-content {
  font-family: var(--font-sans);
}

.preview-content * {
  max-width: 100%;
}

.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
