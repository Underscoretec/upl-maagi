<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { ownerApi } from '@/services/ownerApi'
import { propertyApi } from '@/services/propertyApi'
import { taxApi } from '@/services/taxApi'
import type { Owner, BankAccount, CreateBankAccountInput, UpdateBankAccountInput } from '@/types/owner'
import type { Property } from '@/types/property'
import type { PropertyTaxAccount, PropertyTaxAssessment, ManagementType, TaxPeriod } from '@/types/tax'
import type { CreatePropertyTaxAssessmentRequest } from '@/types/tax'
import PageHeader from '@/components/ui/PageHeader.vue'
import { LMap, LTileLayer, LMarker, LPopup } from '@vue-leaflet/vue-leaflet'
import 'leaflet/dist/leaflet.css'
import type { LatLngExpression } from 'leaflet'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import L from 'leaflet'

// Fix for default marker icon in Leaflet
delete (L.Icon.Default.prototype as any)._getIconUrl
L.Icon.Default.mergeOptions({
  iconRetinaUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-icon-2x.png',
  iconUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-icon.png',
  shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-shadow.png',
})
import { ChevronLeft, ChevronRight, ChevronDown } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import OwnerPaymentDestinations from '@/components/disbursements/OwnerPaymentDestinations.vue'
import OwnerExpensesSection from '@/components/owners/OwnerExpensesSection.vue'
import { customConfirm } from '@/utils/confirm'
import { toast } from '@/utils/toast'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { useRolePermissions, CANONICAL_ROLES, DOMAINS } from '@/composables/useRolePermissions'
import DatePicker from '@/components/ui/DatePicker.vue'

const { t } = useTranslation()
const { can, record403Permission } = useRolePermissions()
const canAddPropertyToOwner = computed(() => can('properties:*') || can('properties:write'))
// Let the UI expose owner tax actions broadly; backend still enforces auth/permissions on tax APIs.
const canManageOwnerTax = computed(() => true)
const canEditOwner = computed(() => can('owners:*') || can('owners:write'))
// Agency admins (anyone with full owner write) approve / reject owner profiles
// — backend enforces the actual auth on POST /owners/:id/{verify,reject}.
const canVerifyOwner = computed(() => can('owners:*') || can('owners:write'))
// Financial gate removed (issue #477) — trust backend access control.
const canViewFullData = computed(() => true)
const route = useRoute()
const router = useRouter()

const ownerId = computed(() => route.params.id as string)
const showGenerateDocumentDropdown = ref(false)
const generateDocumentDropdownRef = ref<HTMLElement | null>(null)

/**
 * Documents & Verification — backend now ships /owners/:id/documents
 * (Issue #259), so the section is live. Upload via uploadOwnerDocument,
 * list via listOwnerDocuments. The hidden file input + per-row trigger
 * lets staff upload directly into the relevant slot (identity_card,
 * title_deed, bank_statement, ...) without leaving the page.
 */
const showDocumentsVerification = true
const ownerDocuments = ref<Array<Record<string, unknown>>>([])
const isLoadingOwnerDocs = ref(false)
const uploadingDocType = ref<string | null>(null)
const docFileInput = ref<HTMLInputElement | null>(null)
const pendingUploadType = ref<string | null>(null)

const hasOwnerDocument = (docType: string): boolean => {
  // Prefer the freshly-fetched ownerDocuments list; fall back to
  // owner.documents for backwards compatibility with older responses.
  if (ownerDocuments.value.some((d) => d.document_type === docType)) return true
  return Boolean(owner.value?.documents?.some((d) => d.document_type === docType))
}

async function fetchOwnerDocuments(): Promise<void> {
  if (!owner.value?.id) return
  isLoadingOwnerDocs.value = true
  try {
    const data = await ownerApi.listOwnerDocuments(owner.value.id, { page: 1, limit: 50 })
    const items =
      (data?.items as Array<Record<string, unknown>> | undefined) ??
      (data?.documents as Array<Record<string, unknown>> | undefined) ??
      []
    ownerDocuments.value = Array.isArray(items) ? items : []
  } catch (err) {
    console.error('Failed to load owner documents:', err)
    ownerDocuments.value = []
  } finally {
    isLoadingOwnerDocs.value = false
  }
}

function triggerOwnerDocUpload(docType: string): void {
  if (!docFileInput.value) return
  pendingUploadType.value = docType
  docFileInput.value.value = ''
  docFileInput.value.click()
}

async function handleOwnerDocFileChange(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  const docType = pendingUploadType.value
  if (!file || !owner.value?.id || !docType) return
  uploadingDocType.value = docType
  try {
    await ownerApi.uploadOwnerDocument(owner.value.id, file, {
      document_type: docType,
    })
    await fetchOwnerDocuments()
  } catch (err) {
    console.error('Failed to upload owner document:', err)
    window.alert(t('owners.detail.uploadFailed', 'Failed to upload document'))
  } finally {
    uploadingDocType.value = null
    pendingUploadType.value = null
    if (input) input.value = ''
  }
}

// State
const owner = ref<Owner | null>(null)
const bankAccounts = ref<BankAccount[]>([])
const properties = ref<Property[]>([])
const statements = ref<Array<Record<string, unknown>>>([])
const paymentSchedule = ref<Record<string, unknown> | null>(null)
const balance = ref<Record<string, unknown> | null>(null)
const financialSummary = ref<Record<string, unknown> | null>(null)
const isLoading = ref(true)
const isLoadingBankAccounts = ref(false)
const isLoadingProperties = ref(false)
const isLoadingFinancial = ref(false)
const taxAccounts = ref<PropertyTaxAccount[]>([])
const taxAssessments = ref<PropertyTaxAssessment[]>([])
const isLoadingTaxAccounts = ref(false)
const isLoadingTaxAssessments = ref(false)
const taxAccountModalOpen = ref(false)
const taxAccountModalMode = ref<'create' | 'edit'>('create')
const editingTaxAccount = ref<PropertyTaxAccount | null>(null)
const taxAccountForm = ref({
  jurisdiction_code: 'CI',
  account_number: '',
  current_management_type: 'self' as ManagementType,
  registration_date: '',
})
const isSavingTaxAccount = ref(false)

// Add assessment modal
const assessmentModalOpen = ref(false)
const isSavingAssessment = ref(false)
const assessmentForm = ref({
  tax_account_id: '',
  property_id: '',
  assessment_number: '',
  tax_year: new Date().getFullYear(),
  tax_period: 'annual' as TaxPeriod,
  assessed_value_amount: 0,
  assessed_value_currency: 'XOF',
  tax_rate: 0,
  tax_authority: '',
  assessment_date: '',
  issued_date: '',
  due_date: '',
  notes: '',
})
const TAX_PERIOD_OPTIONS = computed<{ value: TaxPeriod; label: string }[]>(() => [
  { value: 'annual', label: t('owners.detail.taxPeriodAnnual', 'Annual') },
  { value: 'semi_annual', label: t('owners.detail.taxPeriodSemiAnnual', 'Semi-annual') },
  { value: 'quarterly', label: t('owners.detail.taxPeriodQuarterly', 'Quarterly') },
  { value: 'monthly', label: t('owners.detail.taxPeriodMonthly', 'Monthly') },
])

// Owner properties for Add Assessment modal (fetched when opening modal).
const ownerPropertiesForAssessment = ref<Property[]>([])
const isLoadingOwnerPropertiesForAssessment = ref(false)

// For the selected property in the assessment form, get tax_account_id from an existing assessment (if any).
// Backend still requires tax_account_id until it auto-creates property-level accounts; when none exists we show a clear message.
const assessmentTaxAccountIdForSelectedProperty = computed(() => {
  const pid = assessmentForm.value.property_id
  if (!pid) return null
  const a = taxAssessments.value.find((ax) => ax.property_id === pid)
  return a?.tax_account_id ?? null
})

const selectedPropertyHasTaxEnabled = computed(() => {
  return !!assessmentForm.value.property_id && !!assessmentTaxAccountIdForSelectedProperty.value
})

const JURISDICTION_OPTIONS = [
  { code: 'CI', name: "Côte d'Ivoire" },
  { code: 'SN', name: 'Senegal' },
  { code: 'BF', name: 'Burkina Faso' },
  { code: 'ML', name: 'Mali' },
  { code: 'GH', name: 'Ghana' },
  { code: 'NG', name: 'Nigeria' },
  { code: 'TG', name: 'Togo' },
  { code: 'BJ', name: 'Benin' },
]

// Jurisdictions that already have a tax account (one account per jurisdiction)
const existingTaxAccountJurisdictions = computed(() => {
  const codes = taxAccounts.value.map((a) => a.jurisdiction_code || a.jurisdiction_name).filter(Boolean) as string[]
  return [...new Set(codes)]
})

const propertyViewMode = ref<'grid' | 'map'>('grid')
const mapCenter = ref<LatLngExpression>([14.7167, -17.4677]) // Default to Dakar
const mapZoom = ref(12)
// Pagination state
const currentPage = ref(1)
const pageSize = ref(10)
const totalProperties = ref(0)

// Add property flow: modal lists available properties when "Add Property" is clicked
const addPropertyModalOpen = ref(false)
const availableProperties = ref<Property[]>([])
const isLoadingAvailable = ref(false)
const linkingPropertyId = ref<string | null>(null)
const propertySearchQuery = ref('')
const propertyFilterStatus = ref<'all' | 'available'>('all')

// Property stats (GET /owners/:id/properties/stats)
const propertyStats = ref<Record<string, unknown> | null>(null)

// Full owner / full bank (elevated permission)
const fullOwnerModalOpen = ref(false)
const fullOwnerData = ref<Owner | null>(null)
const isLoadingFullOwner = ref(false)
const fullBankModalOpen = ref(false)
const bankAccountsFull = ref<BankAccount[]>([])
const isLoadingBankFull = ref(false)

// Add bank account modal – field limits match owner.owner_financial_accounts (VARCHAR lengths)
const BANK_ACCOUNT_LIMITS = {
  account_holder_name: 255,
  bank_name: 255,
  account_number: 255,
  bank_code: 20,
  iban: 50,
  swift: 20,
  currency: 3,
  notes: 2000,
} as const

const addBankAccountModalOpen = ref(false)
const isAddingBank = ref(false)
const newBankAccountData = reactive<CreateBankAccountInput & { currency?: string }>({
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  bank_code: '',
  iban: '',
  swift: '',
  account_type: 'bank',
  currency: 'XOF',
  is_primary: true,
  notes: '',
})

const bankAccountErrors = reactive<Record<string, string>>({
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  bank_code: '',
  iban: '',
  swift: '',
  currency: '',
  notes: '',
})

function validateBankAccountField(field: keyof typeof bankAccountErrors, value: string | undefined): string {
  const v = (value ?? '').trim()
  const maxMsg = (max: number) =>
    t('owners.edit.bankAccountValidation.maxLength', { max, defaultValue: `Max ${max} characters` })
  switch (field) {
    case 'account_holder_name':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.account_holder_name ? maxMsg(BANK_ACCOUNT_LIMITS.account_holder_name) : ''
    case 'bank_name':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.bank_name ? maxMsg(BANK_ACCOUNT_LIMITS.bank_name) : ''
    case 'account_number':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.account_number ? maxMsg(BANK_ACCOUNT_LIMITS.account_number) : ''
    case 'bank_code':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.bank_code ? maxMsg(BANK_ACCOUNT_LIMITS.bank_code) : ''
    case 'iban':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.iban ? maxMsg(BANK_ACCOUNT_LIMITS.iban) : ''
    case 'swift':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.swift ? maxMsg(BANK_ACCOUNT_LIMITS.swift) : ''
    case 'currency':
      if (!v) return ''
      if (v.length > BANK_ACCOUNT_LIMITS.currency) {
        return t('owners.edit.bankAccountValidation.currencyLength', { defaultValue: 'Currency must be 3 letters (e.g. XOF, USD)' })
      }
      if (!/^[A-Za-z]{1,3}$/.test(v)) {
        return t('owners.edit.bankAccountValidation.currencyFormat', { defaultValue: 'Use 3 letters only (e.g. XOF, USD)' })
      }
      return ''
    case 'notes':
      if (!v) return ''
      return v.length > BANK_ACCOUNT_LIMITS.notes ? maxMsg(BANK_ACCOUNT_LIMITS.notes) : ''
    default:
      return ''
  }
}

function validateAllBankAccountFields(): boolean {
  bankAccountErrors.account_holder_name = validateBankAccountField('account_holder_name', newBankAccountData.account_holder_name)
  bankAccountErrors.bank_name = validateBankAccountField('bank_name', newBankAccountData.bank_name)
  bankAccountErrors.account_number = validateBankAccountField('account_number', newBankAccountData.account_number)
  bankAccountErrors.bank_code = validateBankAccountField('bank_code', newBankAccountData.bank_code)
  bankAccountErrors.iban = validateBankAccountField('iban', newBankAccountData.iban)
  bankAccountErrors.swift = validateBankAccountField('swift', newBankAccountData.swift)
  bankAccountErrors.currency = validateBankAccountField('currency', newBankAccountData.currency)
  bankAccountErrors.notes = validateBankAccountField('notes', newBankAccountData.notes)
  return !Object.values(bankAccountErrors).some(Boolean)
}

const bankAccountFormValid = computed(() => {
  const d = newBankAccountData
  if (!d.account_holder_name?.trim() || !d.bank_name?.trim() || !d.account_number?.trim()) return false
  if (bankAccountErrors.account_holder_name || bankAccountErrors.bank_name || bankAccountErrors.account_number || bankAccountErrors.currency) return false
  if (bankAccountErrors.bank_code || bankAccountErrors.iban || bankAccountErrors.swift || bankAccountErrors.notes) return false
  const cur = (d.currency ?? '').trim()
  if (cur.length > 3 || (cur.length > 0 && !/^[A-Za-z]{1,3}$/.test(cur))) return false
  return true
})

// Computed
const ownerName = computed(() => {
  if (!owner.value) return ''
  // Company, trust, and partnership use company_name as primary display
  if (['company', 'trust', 'partnership'].includes(owner.value.owner_type) && owner.value.company_name) {
    return owner.value.company_name
  }
  return `${owner.value.first_name || ''} ${owner.value.last_name || ''}`.trim() || owner.value.company_name || ''
})

/** Sidebar basic info: same fields as edit/onboarding (legal name + manager), not empty first/last. */
const isLegalEntityOwner = computed(
  () => !!owner.value && ['company', 'trust', 'partnership'].includes(owner.value.owner_type),
)

/** Contact line for entities: manager field, or first/last if present (e.g. legacy imports). */
const legalEntityContactDisplay = computed(() => {
  if (!owner.value || !isLegalEntityOwner.value) return ''
  const mgr = owner.value.manager_name?.trim()
  if (mgr) return mgr
  return `${owner.value.first_name || ''} ${owner.value.last_name || ''}`.trim()
})

const breadcrumbItems = computed(() => [
  { label: t('owners.title'), path: '/owner-management' },
  { label: ownerName.value || t('owners.viewDetails') },
])

// Methods
const isVerifyingOwner = ref(false)
async function handleVerifyOwner(): Promise<void> {
  if (!owner.value || isVerifyingOwner.value) return
  isVerifyingOwner.value = true
  try {
    await ownerApi.verifyOwner(owner.value.id)
    await fetchOwner()
    toast.success({
      key: 'owners.verify.success',
      fallback: 'Owner profile verified.',
    })
  } catch (err) {
    console.error('Failed to verify owner:', err)
    toast.error({
      key: 'owners.verify.failed',
      fallback: 'Failed to verify owner.',
    })
  } finally {
    isVerifyingOwner.value = false
  }
}

async function handleRejectOwner(): Promise<void> {
  if (!owner.value || isVerifyingOwner.value) return
  const confirmed = await customConfirm(
    t(
      'owners.reject.confirm',
      'Reject this owner profile? They will not be able to receive payouts until re-verified.',
    ),
    {
      title: t('owners.reject.action', 'Reject'),
      type: 'danger',
      confirmText: t('owners.reject.action', 'Reject'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    },
  )
  if (!confirmed) return
  isVerifyingOwner.value = true
  try {
    await ownerApi.rejectOwner(owner.value.id)
    await fetchOwner()
    toast.success({
      key: 'owners.reject.success',
      fallback: 'Owner profile rejected.',
    })
  } catch (err) {
    console.error('Failed to reject owner:', err)
    toast.error({
      key: 'owners.reject.failed',
      fallback: 'Failed to reject owner.',
    })
  } finally {
    isVerifyingOwner.value = false
  }
}

const fetchOwner = async () => {
  isLoading.value = true
  try {
    const id = route.params.id as string
    owner.value = await ownerApi.getOwnerById(id)
    // Documents are loaded from a dedicated endpoint (Issue #259); fire-and-
    // forget so the page renders before the docs come back.
    void fetchOwnerDocuments()
  } catch (error) {
    console.error('Failed to fetch owner:', error)
    router.push('/owner-management')
  } finally {
    isLoading.value = false
  }
}

const fetchBankAccounts = async () => {
  if (!owner.value) return
  isLoadingBankAccounts.value = true
  try {
    bankAccounts.value = await ownerApi.getBankAccounts(owner.value.id)
  } catch (error) {
    console.error('Failed to fetch bank accounts:', error)
  } finally {
    isLoadingBankAccounts.value = false
  }
}

function openAddBankAccountModal() {
  newBankAccountData.account_holder_name = ''
  newBankAccountData.bank_name = ''
  newBankAccountData.account_number = ''
  newBankAccountData.bank_code = ''
  newBankAccountData.iban = ''
  newBankAccountData.swift = ''
  newBankAccountData.account_type = 'bank'
  newBankAccountData.currency = 'XOF'
  newBankAccountData.is_primary = true
  newBankAccountData.notes = ''
  bankAccountErrors.account_holder_name = ''
  bankAccountErrors.bank_name = ''
  bankAccountErrors.account_number = ''
  bankAccountErrors.bank_code = ''
  bankAccountErrors.iban = ''
  bankAccountErrors.swift = ''
  bankAccountErrors.currency = ''
  bankAccountErrors.notes = ''
  addBankAccountModalOpen.value = true
}

function closeAddBankAccountModal() {
  addBankAccountModalOpen.value = false
}

// Edit bank account modal
const editBankAccountModalOpen = ref(false)
const editingBankAccount = ref<BankAccount | null>(null)
const isUpdatingBank = ref(false)
const editBankAccountData = reactive<CreateBankAccountInput & { currency?: string }>({
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  bank_code: '',
  iban: '',
  swift: '',
  account_type: 'bank',
  currency: 'XOF',
  is_primary: true,
  notes: '',
})
const editBankAccountErrors = reactive<Record<string, string>>({
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  bank_code: '',
  iban: '',
  swift: '',
  currency: '',
  notes: '',
})

function openEditBankAccountModal(acc: BankAccount) {
  editingBankAccount.value = acc
  editBankAccountData.account_holder_name = acc.account_holder_name ?? ''
  editBankAccountData.bank_name = acc.bank_name ?? ''
  editBankAccountData.account_number = ''
  editBankAccountData.bank_code = ''
  editBankAccountData.iban = ''
  editBankAccountData.swift = ''
  editBankAccountData.account_type = acc.account_type ?? 'bank'
  editBankAccountData.currency = (acc.currency ?? 'XOF').trim().slice(0, 3)
  editBankAccountData.is_primary = acc.is_primary ?? false
  editBankAccountData.notes = acc.notes ?? ''
  Object.keys(editBankAccountErrors).forEach((k) => { editBankAccountErrors[k as keyof typeof editBankAccountErrors] = '' })
  editBankAccountModalOpen.value = true
}

function closeEditBankAccountModal() {
  editBankAccountModalOpen.value = false
  editingBankAccount.value = null
}

function validateEditBankAccountField(field: keyof typeof editBankAccountErrors, value: string | undefined): string {
  const v = (value ?? '').trim()
  const maxMsg = (max: number) =>
    t('owners.edit.bankAccountValidation.maxLength', { max, defaultValue: `Max ${max} characters` })
  switch (field) {
    case 'account_holder_name':
      return v.length > BANK_ACCOUNT_LIMITS.account_holder_name ? maxMsg(BANK_ACCOUNT_LIMITS.account_holder_name) : ''
    case 'bank_name':
      return v.length > BANK_ACCOUNT_LIMITS.bank_name ? maxMsg(BANK_ACCOUNT_LIMITS.bank_name) : ''
    case 'account_number':
      return v.length > BANK_ACCOUNT_LIMITS.account_number ? maxMsg(BANK_ACCOUNT_LIMITS.account_number) : ''
    case 'bank_code':
      return v.length > BANK_ACCOUNT_LIMITS.bank_code ? maxMsg(BANK_ACCOUNT_LIMITS.bank_code) : ''
    case 'iban':
      return v.length > BANK_ACCOUNT_LIMITS.iban ? maxMsg(BANK_ACCOUNT_LIMITS.iban) : ''
    case 'swift':
      return v.length > BANK_ACCOUNT_LIMITS.swift ? maxMsg(BANK_ACCOUNT_LIMITS.swift) : ''
    case 'currency':
      if (v.length > BANK_ACCOUNT_LIMITS.currency) return t('owners.edit.bankAccountValidation.currencyLength', { defaultValue: 'Currency must be 3 letters (e.g. XOF, USD)' })
      if (v && !/^[A-Za-z]{1,3}$/.test(v)) return t('owners.edit.bankAccountValidation.currencyFormat', { defaultValue: 'Use 3 letters only (e.g. XOF, USD)' })
      return ''
    case 'notes':
      return v.length > BANK_ACCOUNT_LIMITS.notes ? maxMsg(BANK_ACCOUNT_LIMITS.notes) : ''
    default:
      return ''
  }
}

function validateAllEditBankAccountFields(): boolean {
  editBankAccountErrors.account_holder_name = validateEditBankAccountField('account_holder_name', editBankAccountData.account_holder_name)
  editBankAccountErrors.bank_name = validateEditBankAccountField('bank_name', editBankAccountData.bank_name)
  editBankAccountErrors.account_number = validateEditBankAccountField('account_number', editBankAccountData.account_number)
  editBankAccountErrors.bank_code = validateEditBankAccountField('bank_code', editBankAccountData.bank_code)
  editBankAccountErrors.iban = validateEditBankAccountField('iban', editBankAccountData.iban)
  editBankAccountErrors.swift = validateEditBankAccountField('swift', editBankAccountData.swift)
  editBankAccountErrors.currency = validateEditBankAccountField('currency', editBankAccountData.currency)
  editBankAccountErrors.notes = validateEditBankAccountField('notes', editBankAccountData.notes)
  return !Object.values(editBankAccountErrors).some(Boolean)
}

const editBankAccountFormValid = computed(() => {
  const d = editBankAccountData
  if (!d.account_holder_name?.trim() || !d.bank_name?.trim()) return false
  if (Object.values(editBankAccountErrors).some(Boolean)) return false
  const cur = (d.currency ?? '').trim()
  if (cur.length > 3 || (cur.length > 0 && !/^[A-Za-z]{1,3}$/.test(cur))) return false
  return true
})

async function handleUpdateBankAccount() {
  if (!owner.value || !editingBankAccount.value?.id) return
  if (!validateAllEditBankAccountFields()) {
    toast.error(t('owners.edit.bankAccountValidation.fixErrors', 'Please fix the errors in the form'))
    return
  }
  const cur = (editBankAccountData.currency ?? '').trim().slice(0, 3).toUpperCase() || 'XOF'
  isUpdatingBank.value = true
  try {
    const payload: UpdateBankAccountInput = {
      account_holder_name: editBankAccountData.account_holder_name?.trim() || undefined,
      bank_name: editBankAccountData.bank_name?.trim() || undefined,
      account_type: editBankAccountData.account_type || undefined,
      currency: cur,
      is_primary: editBankAccountData.is_primary,
      notes: editBankAccountData.notes?.trim() || undefined,
    }
    if (editBankAccountData.account_number?.trim()) payload.account_number = editBankAccountData.account_number.trim()
    if (editBankAccountData.bank_code?.trim()) payload.bank_code = editBankAccountData.bank_code.trim()
    if (editBankAccountData.iban?.trim()) payload.iban = editBankAccountData.iban.trim()
    if (editBankAccountData.swift?.trim()) payload.swift = editBankAccountData.swift.trim()
    await ownerApi.updateBankAccount(owner.value.id, editingBankAccount.value.id, payload)
    toast.success(t('owners.edit.bankAccountUpdated', 'Bank account updated'))
    closeEditBankAccountModal()
    await fetchBankAccounts()
  } catch (err: unknown) {
    const e = err as { response?: { status?: number } }
    if (e?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to update bank account:', err)
      toast.error(t('owners.edit.bankAccountUpdateFailed', 'Failed to update bank account'))
    }
  } finally {
    isUpdatingBank.value = false
  }
}

// Delete bank account confirm
const deleteBankAccountModalOpen = ref(false)
const bankAccountToDelete = ref<BankAccount | null>(null)
const isDeletingBank = ref(false)

function openDeleteBankAccountConfirm(acc: BankAccount) {
  bankAccountToDelete.value = acc
  deleteBankAccountModalOpen.value = true
}

function closeDeleteBankAccountConfirm() {
  deleteBankAccountModalOpen.value = false
  bankAccountToDelete.value = null
}

async function handleDeleteBankAccount() {
  if (!owner.value || !bankAccountToDelete.value?.id) return
  isDeletingBank.value = true
  try {
    await ownerApi.deleteBankAccount(owner.value.id, bankAccountToDelete.value.id)
    toast.success(t('owners.edit.bankAccountDeleted', 'Bank account removed'))
    closeDeleteBankAccountConfirm()
    await fetchBankAccounts()
  } catch (err: unknown) {
    const e = err as { response?: { status?: number } }
    if (e?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to delete bank account:', err)
      toast.error(t('owners.edit.bankAccountDeleteFailed', 'Failed to remove bank account'))
    }
  } finally {
    isDeletingBank.value = false
  }
}

async function handleAddBankAccount() {
  if (!owner.value) return
  if (!validateAllBankAccountFields()) {
    toast.error(t('owners.edit.bankAccountValidation.fixErrors', 'Please fix the errors in the form'))
    return
  }
  const cur = (newBankAccountData.currency ?? '').trim().slice(0, 3).toUpperCase() || 'XOF'
  isAddingBank.value = true
  try {
    const validAccountTypes = ['bank', 'mobile_money', 'cash', 'other'] as const
    const accountType = validAccountTypes.includes(newBankAccountData.account_type as (typeof validAccountTypes)[number])
      ? newBankAccountData.account_type
      : 'bank'
    await ownerApi.createBankAccount(owner.value.id, {
      ...newBankAccountData,
      account_type: accountType,
      currency: cur,
    })
    toast.success(t('owners.edit.bankAccountAdded', 'Bank account added'))
    closeAddBankAccountModal()
    await fetchBankAccounts()
  } catch (err: unknown) {
    const e = err as { response?: { status?: number } }
    if (e?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to add bank account:', err)
      toast.error(t('owners.edit.bankAccountAddFailed', 'Failed to add bank account'))
    }
  } finally {
    isAddingBank.value = false
  }
}

const fetchProperties = async () => {
  if (!owner.value) return
  isLoadingProperties.value = true
  try {
      const response = await propertyApi.getPropertiesByOwner(
        owner.value.id,
        currentPage.value,
        pageSize.value,
      )
      properties.value = response.data.properties || []
      totalProperties.value = response.data.total || 0
  } catch (error) {
    console.error('Failed to fetch properties:', error)
    properties.value = []
    totalProperties.value = 0
  } finally {
    isLoadingProperties.value = false
  }
}

const fetchAvailableProperties = async () => {
  if (!owner.value) return
  isLoadingAvailable.value = true
  try {
    const response = await propertyApi.getProperties({ page: 1, page_size: 100 })
    const all = response.data?.properties ?? []
    availableProperties.value = all.filter((p: Property) => p.owner_id !== owner.value!.id)
  } catch (error) {
    console.error('Failed to fetch available properties:', error)
    availableProperties.value = []
  } finally {
    isLoadingAvailable.value = false
  }
}

const filteredAvailableProperties = computed(() => {
  const list = availableProperties.value
  const q = propertySearchQuery.value.trim().toLowerCase()
  const statusFilter = propertyFilterStatus.value
  let result = list
  if (statusFilter === 'available') {
    result = result.filter((p: Property) => (p.property_status || '').toLowerCase() === 'available')
  }
  if (q) {
    result = result.filter((p: Property) => {
      const searchStr = [p.neighborhood, p.city, p.country, p.title].filter(Boolean).join(' ').toLowerCase()
      return p.title?.toLowerCase().includes(q) || searchStr.includes(q)
    })
  }
  return result
})

const allFilterCount = computed(() => availableProperties.value.length)

const availableFilterCount = computed(() =>
  availableProperties.value.filter((p: Property) => (p.property_status || '').toLowerCase() === 'available').length,
)

const isEmptySearchResult = computed(
  () => filteredAvailableProperties.value.length === 0 && availableProperties.value.length > 0,
)

function clearPropertySearch() {
  propertySearchQuery.value = ''
  propertyFilterStatus.value = 'all'
}

function getPropertyThumbnailUrl(property: Property): string | undefined {
  const primary = property.images?.find((img) => img.is_primary) ?? property.images?.[0]
  return buildAuthenticatedFileUrl(primary?.thumbnail_url || primary?.image_url)
}

function translatePropertyStatus(status: string): string {
  if (!status) return ''
  const key = `features.properties.status.${(status || '').toLowerCase().replace(/-/g, '_')}`
  const translated = t(key)
  return typeof translated === 'string' && translated !== key ? translated : status
}

const openAddPropertyModal = () => {
  addPropertyModalOpen.value = true
  propertySearchQuery.value = ''
  propertyFilterStatus.value = 'all'
  fetchAvailableProperties()
}

async function linkOneProperty(propertyId: string) {
  if (!owner.value) return
  linkingPropertyId.value = propertyId
  try {
    await propertyApi.updatePropertyOwner(String(propertyId), owner.value.id)
    toast.success(t('owners.detail.propertyLinked', 'Property added to this owner.'), { timeout: 3000 })
    await fetchProperties()
    await fetchAvailableProperties()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('properties:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      toast.error(t('toasts.property.assignFailed', 'Failed to add property to owner.'))
    }
  } finally {
    linkingPropertyId.value = null
  }
}

const goToCreateProperty = () => {
  router.push(`/properties/create?owner_id=${owner.value?.id ?? ''}`)
}

// Remove property from owner flow
const removePropertyModalOpen = ref(false)
const propertyToRemove = ref<Property | null>(null)
const isRemovingProperty = ref(false)
const openRemovePropertyModal = (property: Property) => {
  propertyToRemove.value = property
  removePropertyModalOpen.value = true
}
const closeRemovePropertyModal = () => {
  if (!isRemovingProperty.value) {
    removePropertyModalOpen.value = false
    propertyToRemove.value = null
  }
}
async function confirmRemoveProperty() {
  const prop = propertyToRemove.value
  if (!prop || !owner.value) return
  isRemovingProperty.value = true
  try {
    await propertyApi.unassignPropertyOwner(prop.id)
    toast.success(t('owners.detail.propertyRemovedFromOwner', 'Property removed from this owner.'), { timeout: 3000 })
    await fetchProperties()
    closeRemovePropertyModal()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('properties:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      toast.error(t('owners.detail.removePropertyFailed', 'Failed to remove property from owner.'))
    }
  } finally {
    isRemovingProperty.value = false
  }
}

// Only fetch endpoints that work. payment-schedule, balance, financial-summary, listStatements are not used.
const fetchFinancialData = async () => {
  if (!owner.value) return
  isLoadingFinancial.value = true
  statements.value = []
  paymentSchedule.value = null
  balance.value = null
  financialSummary.value = null
  try {
    // Issue #254 — use the new analytics endpoint which sources monthly_revenue
    // from active leases. The deprecated /properties/stats endpoint returned
    // monthly_revenue=0 and has been retired in the UI.
    propertyStats.value = await ownerApi.getOwnerAnalytics(owner.value.id)
  } catch (error) {
    console.error('Failed to fetch owner analytics:', error)
    propertyStats.value = null
  } finally {
    isLoadingFinancial.value = false
  }
}

const editOwner = () => {
  router.push(`/owner-management/${route.params.id}/edit`)
}

const isDeactivating = ref(false)
const isActivating = ref(false)
const isSendingInvitation = ref(false)

const sendInvitation = async () => {
  if (!owner.value?.email?.trim()) {
    toast.error(t('owners.invitationNoEmail', 'Owner has no email. Add an email to send an invitation.'), { timeout: 4000 })
    return
  }
  isSendingInvitation.value = true
  try {
    if (isInvitationResend.value) {
      try {
        await ownerApi.resendOwnerInvitation(owner.value.id, owner.value.email)
        toast.success(t('owners.invitationResent', 'Invitation resent successfully'), { timeout: 3000 })
      } catch {
        // No pending invitation found — fall back to sending a new one
        await ownerApi.sendOwnerInvitation(owner.value.id, owner.value.email)
        toast.success(t('owners.detail.sendPortalInvitation', 'Invitation sent successfully'), { timeout: 3000 })
      }
    } else {
      await ownerApi.sendOwnerInvitation(owner.value.id, owner.value.email)
      toast.success(t('owners.detail.sendPortalInvitation', 'Invitation sent successfully'), { timeout: 3000 })
    }
    await fetchOwner()
  } catch (error: unknown) {
    console.error('Failed to send invitation:', error)
    toast.error(
      error instanceof Error ? error.message : t('owners.invitationFailed', t('renters.errors.sendInvitationFailed', 'Failed to send invitation')),
      { timeout: 5000 },
    )
  } finally {
    isSendingInvitation.value = false
  }
}

const deactivateOwner = async () => {
  if (!owner.value) return
  isDeactivating.value = true
  try {
    await ownerApi.deactivateOwner(owner.value.id)
    await fetchOwner()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to deactivate owner:', error)
      toast.error(t('owners.detail.deactivateFailed', 'Failed to deactivate owner.'))
    }
  } finally {
    isDeactivating.value = false
  }
}

const activateOwner = async () => {
  if (!owner.value) return
  isActivating.value = true
  try {
    await ownerApi.activateOwner(owner.value.id)
    await fetchOwner()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to activate owner:', error)
      toast.error(t('owners.detail.activateFailed', 'Failed to activate owner.'))
    }
  } finally {
    isActivating.value = false
  }
}

const emailOwner = () => {
  if (owner.value?.email && typeof window !== 'undefined') {
    window.location.href = `mailto:${owner.value.email}`
  }
}

const callOwner = () => {
  if (owner.value?.phone && typeof window !== 'undefined') {
    window.location.href = `tel:${owner.value.phone}`
  }
}

const openFullOwnerModal = async () => {
  if (!owner.value || !canViewFullData.value) return
  fullOwnerModalOpen.value = true
  fullOwnerData.value = null
  isLoadingFullOwner.value = true
  try {
    fullOwnerData.value = await ownerApi.getOwnerFull(owner.value.id)
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } } }
    const status = err?.response?.status
    if (status === 403) {
      toast.error(t('owners.detail.fullDetailsPermissionDenied', "You don't have permission to view full details"))
    } else {
      toast.error(err?.response?.data?.details ?? err?.response?.data?.message ?? 'Failed to load full details')
    }
    fullOwnerModalOpen.value = false
  } finally {
    isLoadingFullOwner.value = false
  }
}

const openFullBankModal = async () => {
  if (!owner.value || !canViewFullData.value) return
  fullBankModalOpen.value = true
  bankAccountsFull.value = []
  isLoadingBankFull.value = true
  try {
    bankAccountsFull.value = await ownerApi.getBankAccountsFull(owner.value.id)
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } } }
    const status = err?.response?.status
    if (status === 403) {
      toast.error(t('owners.detail.fullDetailsPermissionDenied', "You don't have permission to view full details"))
    } else {
      toast.error(t('common.errors.loadFailed', 'Failed to load bank data'))
    }
    fullBankModalOpen.value = false
  } finally {
    isLoadingBankFull.value = false
  }
}

const goToFinancial = () => {
  const id = (route.params.id || route.params.ownerId) as string | undefined
  if (!id) {
    console.warn('goToFinancial: no owner id on current route', route.params)
    return
  }
  // Named-route navigation surfaces typos / missing param names at compile
  // time and survives path renames. Was a string-interpolated URL before —
  // the route's param is `ownerId` (not `id`), which made the previous
  // string template still work but only because the URL pattern matched.
  router.push({ name: 'owner-management-financial', params: { ownerId: id } })
}

const fetchTaxData = async () => {
  if (!owner.value) return
  isLoadingTaxAccounts.value = true
  isLoadingTaxAssessments.value = true
  taxAccounts.value = []
  taxAssessments.value = []
  try {
    const [accountsRes, assessmentsRes] = await Promise.all([
      taxApi.listAccountsByOwner(owner.value.id),
      taxApi.listAssessmentsByOwner(owner.value.id, { limit: 20, offset: 0 }),
    ])
    taxAccounts.value = Array.isArray(accountsRes) ? accountsRes : []
    taxAssessments.value = assessmentsRes?.data ?? []
  } catch (error) {
    console.error('Failed to fetch property tax data', error)
    taxAccounts.value = []
    taxAssessments.value = []
  } finally {
    isLoadingTaxAccounts.value = false
    isLoadingTaxAssessments.value = false
  }
}

const formatTaxMoney = (amount: number, currency: string = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

const openAddTaxAccountModal = () => {
  taxAccountModalMode.value = 'create'
  editingTaxAccount.value = null
  taxAccountForm.value = {
    jurisdiction_code: 'CI',
    account_number: '',
    current_management_type: 'self',
    registration_date: '',
  }
  taxAccountModalOpen.value = true
}

const openEditTaxAccountModal = (acc: PropertyTaxAccount) => {
  taxAccountModalMode.value = 'edit'
  editingTaxAccount.value = acc
  taxAccountForm.value = {
    jurisdiction_code: acc.jurisdiction_code || 'CI',
    account_number: '',
    current_management_type: acc.current_management_type || 'self',
    registration_date: acc.registration_date ? acc.registration_date.slice(0, 10) : '',
  }
  taxAccountModalOpen.value = true
}

const closeTaxAccountModal = () => {
  taxAccountModalOpen.value = false
  editingTaxAccount.value = null
}

const openAddAssessmentModal = async () => {
  if (!owner.value) return
  const today = new Date().toISOString().slice(0, 10)
  const due = new Date()
  due.setDate(due.getDate() + 30)
  assessmentForm.value = {
    tax_account_id: '',
    property_id: '',
    assessment_number: '',
    tax_year: new Date().getFullYear(),
    tax_period: 'annual',
    assessed_value_amount: 0,
    assessed_value_currency: 'XOF',
    tax_rate: 0,
    tax_authority: '',
    assessment_date: today,
    issued_date: today,
    due_date: due.toISOString().slice(0, 10),
    notes: '',
  }
  assessmentModalOpen.value = true
  isLoadingOwnerPropertiesForAssessment.value = true
  ownerPropertiesForAssessment.value = []
  try {
    const response = await propertyApi.getPropertiesByOwner(owner.value.id, 1, 500)
    const list = response?.data?.properties ?? []
    ownerPropertiesForAssessment.value = Array.isArray(list) ? list : []
  } catch (e) {
    console.error('Failed to fetch owner properties for assessment', e)
    ownerPropertiesForAssessment.value = []
  } finally {
    isLoadingOwnerPropertiesForAssessment.value = false
  }
}

// When user selects a property, set tax_account_id from existing assessment for that property (if any).
watch(
  () => assessmentForm.value.property_id,
  (pid) => {
    if (!pid) {
      assessmentForm.value.tax_account_id = ''
      return
    }
    const a = taxAssessments.value.find((ax) => ax.property_id === pid)
    assessmentForm.value.tax_account_id = a?.tax_account_id ?? ''
  },
)

const closeAssessmentModal = () => {
  assessmentModalOpen.value = false
}

const saveAssessment = async () => {
  if (!owner.value) return
  const f = assessmentForm.value
  if (!f.property_id || !f.assessment_number.trim()) {
    toast.error(t('owners.detail.assessmentRequiredFieldsProperty', 'Please select a property and enter assessment number.'))
    return
  }
  if (!f.tax_account_id) {
    toast.error(t('owners.detail.taxMustBeEnabledForProperty', 'Tax must be enabled for this property first.'))
    return
  }
  if (f.assessed_value_amount <= 0 || f.tax_rate < 0 || f.tax_rate > 1) {
    toast.error(t('owners.detail.assessmentInvalidAmounts', 'Assessed value must be positive and tax rate between 0 and 1.'))
    return
  }
  isSavingAssessment.value = true
  try {
    const payload: CreatePropertyTaxAssessmentRequest = {
      tax_account_id: f.tax_account_id,
      property_id: f.property_id,
      assessment_number: f.assessment_number.trim(),
      tax_year: f.tax_year,
      tax_period: f.tax_period,
      assessed_value: { amount: f.assessed_value_amount, currency: f.assessed_value_currency },
      tax_rate: f.tax_rate,
      tax_authority: f.tax_authority.trim() || 'Tax Authority',
      assessment_date: `${f.assessment_date}T00:00:00Z`,
      issued_date: `${f.issued_date}T00:00:00Z`,
      due_date: `${f.due_date}T00:00:00Z`,
      owner_id: owner.value.id,
    }
    if (f.notes.trim()) payload.notes = f.notes.trim()
    await taxApi.createAssessment(payload)
    toast.success(t('owners.detail.assessmentCreated', 'Tax assessment created.'))
    await fetchTaxData()
    closeAssessmentModal()
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } } }
    toast.error(err?.response?.data?.details ?? err?.response?.data?.message ?? t('owners.detail.assessmentCreateFailed', 'Failed to create assessment.'))
  } finally {
    isSavingAssessment.value = false
  }
}

const saveTaxAccount = async () => {
  if (!owner.value) return
  if (taxAccountModalMode.value === 'create') {
    const jurisdiction = taxAccountForm.value.jurisdiction_code || 'CI'
    if (existingTaxAccountJurisdictions.value.includes(jurisdiction)) {
      toast.error(t('owners.detail.taxAccountAlreadyExistsForJurisdiction', 'You already have a tax account for this jurisdiction. One account per jurisdiction (e.g. CI, SN).'))
      return
    }
  }
  isSavingTaxAccount.value = true
  try {
    if (taxAccountModalMode.value === 'create') {
      const payload: Parameters<typeof taxApi.createAccount>[0] = {
        owner_id: owner.value.id,
        jurisdiction_code: taxAccountForm.value.jurisdiction_code || 'CI',
        current_management_type: taxAccountForm.value.current_management_type,
      }
      if (taxAccountForm.value.account_number.trim()) {
        payload.account_number = taxAccountForm.value.account_number.trim()
      }
      if (taxAccountForm.value.registration_date) {
        payload.registration_date = `${taxAccountForm.value.registration_date}T00:00:00Z`
      }
      await taxApi.createAccount(payload)
      toast.success(t('owners.detail.taxAccountCreated', 'Tax account created'))
    } else {
      const acc = editingTaxAccount.value
      if (!acc) return
      await taxApi.updateAccount(acc.id, {
        jurisdiction_code: taxAccountForm.value.jurisdiction_code || undefined,
        current_management_type: taxAccountForm.value.current_management_type,
        registration_date: taxAccountForm.value.registration_date ? `${taxAccountForm.value.registration_date}T00:00:00Z` : undefined,
      })
      if (taxAccountForm.value.account_number.trim()) {
        await taxApi.setAccountNumber(acc.id, taxAccountForm.value.account_number.trim())
      }
      toast.success(t('owners.detail.taxAccountUpdated', 'Tax account updated'))
    }
    await fetchTaxData()
    closeTaxAccountModal()
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } } }
    toast.error(err?.response?.data?.details ?? err?.response?.data?.message ?? t('owners.detail.taxAccountSaveFailed', 'Failed to save tax account'))
  } finally {
    isSavingTaxAccount.value = false
  }
}

const getOwnerActions = (): ActionItem[] => {
  const status = owner.value?.status || 'active'
  const items: ActionItem[] = [
    {
      id: 'financial',
      label: t('owners.detail.financial', 'Financial'),
      icon: 'mdi:credit-card-outline',
      onClick: goToFinancial,
    },
    {
      id: 'record-expense',
      label: t('owners.detail.recordExpense', 'Record expense'),
      icon: 'mdi:receipt-text-plus-outline',
      onClick: navigateToRecordExpense,
    },
  ]
  items.push({
    id: 'send-invitation',
    label: isInvitationResend.value
      ? t('owners.detail.resendPortalInvitation', 'Resend portal invitation')
      : t('owners.detail.sendPortalInvitation', 'Send portal invitation'),
    icon: 'mdi:email-outline',
    onClick: sendInvitation,
  })
  if (canViewFullData.value) {
    items.push({
      id: 'view-full-details',
      label: t('owners.detail.viewFullDetails', 'View full details'),
      icon: 'mdi:eye',
      onClick: openFullOwnerModal,
    })
  }
  // Always show Activate/Deactivate; API 403 is authoritative
  if (status === 'active') {
    items.push({
      id: 'deactivate',
      label: t('owners.detail.deactivateOwner', 'Deactivate'),
      icon: 'mdi:account-minus',
      onClick: deactivateOwner,
    })
  } else {
    items.push({
      id: 'activate',
      label: t('owners.detail.activateOwner', 'Activate'),
      icon: 'mdi:account-plus',
      onClick: activateOwner,
    })
  }
  return items
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    active: 'bg-zinc-50 text-primary border-primary/20',
    inactive: 'bg-zinc-50 text-zinc-500 border-zinc-200',
    suspended: 'bg-red-50 text-red-600 border-red-600/20',
  }
  return statusMap[status] || 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

const getInvitationStatusLabel = (o: Owner) => {
  const status = (o.invitation_status ?? 'none').toLowerCase()
  if (status === 'pending') return t('owners.invitationStatus.pending', 'Pending')
  if (status === 'accepted') return t('owners.invitationStatus.accepted', 'Accepted')
  if (status === 'expired') return t('owners.invitationStatus.expired', 'Expired')
  return t('owners.invitationStatus.none', 'Not sent')
}

const getInvitationStatusBadgeClass = (o: Owner) => {
  const status = (o.invitation_status ?? 'none').toLowerCase()
  if (status === 'accepted') return 'bg-zinc-50 text-primary border-primary/20'
  if (status === 'pending') return 'bg-amber-100 text-amber-700 border-amber-500/30'
  if (status === 'expired') return 'bg-red-50 text-red-600 border-red-600/20'
  return 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

const showSendInvitation = computed(() => {
  const status = (owner.value?.invitation_status ?? 'none').toLowerCase()
  return status !== 'accepted'
})

const isInvitationResend = computed(() => {
  const status = (owner.value?.invitation_status ?? 'none').toLowerCase()
  return status === 'pending' || status === 'expired'
})

const goBack = () => {
  router.push('/owner-management')
}

// Resolve country labels that may be stored as translation keys
const resolveCountryLabel = (country?: string | null) => {
  if (!country) return ''
  // If value looks like an i18n key (e.g. owners.onboarding.countries.ci), translate it
  if (country.includes('.') && !country.includes(' ')) {
    return t(country as any, country)
  }
  return country
}

// Format property address
const formatPropertyAddress = (property: Property) => {
  const parts = [property.neighborhood, property.city, resolveCountryLabel(property.country)].filter(Boolean)
  return parts.join(', ')
}

// Format property price
const formatPrice = (amount: number, currency: string = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

// Get owner initials
const getOwnerInitials = () => {
  if (!owner.value) return 'O'
  if (['company', 'trust', 'partnership'].includes(owner.value.owner_type) && owner.value.company_name) {
    const name = owner.value.company_name.trim()
    if (name.length >= 2) {
      return name.substring(0, 2).toUpperCase()
    }
    return name[0]?.toUpperCase() || 'C'
  }
  const firstName = owner.value.first_name?.trim() || ''
  const lastName = owner.value.last_name?.trim() || ''
  if (firstName && lastName) {
    return `${firstName[0]}${lastName[0]}`.toUpperCase()
  }
  if (firstName && firstName[0]) {
    return firstName[0].toUpperCase()
  }
  if (lastName && lastName[0]) {
    return lastName[0].toUpperCase()
  }
  return 'O'
}

// Avatar background by status (e.g. teal-50 for Active)
const avatarBgClass = computed(() => {
  const status = (owner.value?.status || 'active').toLowerCase()
  if (status === 'active') return 'bg-primary-50'
  if (status === 'inactive' || status === 'suspended') return 'bg-slate-100'
  return 'bg-primary-50'
})

const copyEmailToClipboard = async () => {
  if (!owner.value?.email) return
  try {
    await navigator.clipboard.writeText(owner.value.email)
    toast.success(t('owners.detail.emailCopied', 'Email copied to clipboard'))
  } catch {
    toast.error(t('owners.detail.copyFailed', 'Could not copy'))
  }
}
const emailCopyHover = ref(false)

// Get property image
const getPropertyImage = (property: Property) => {
  if (property.images && property.images.length > 0 && property.images[0]) {
    return buildAuthenticatedFileUrl(property.images[0].image_url || property.images[0].thumbnail_url) || null
  }
  return null
}

// Get properties with GPS coordinates for map markers
const propertiesWithCoordinates = computed(() => {
  return properties.value.filter((p) => p.gps && p.gps.latitude && p.gps.longitude)
})

// Calculate map center and zoom from properties
const updateMapCenter = () => {
  const propsWithCoords = propertiesWithCoordinates.value
  if (propsWithCoords.length === 0) {
    return
  }

  const lats = propsWithCoords.map((p) => p.gps!.latitude)
  const lngs = propsWithCoords.map((p) => p.gps!.longitude)
  const avgLat = lats.reduce((sum, lat) => sum + lat, 0) / lats.length
  const avgLng = lngs.reduce((sum, lng) => sum + lng, 0) / lngs.length

  mapCenter.value = [avgLat, avgLng]

  // Adjust zoom based on spread of properties
  const latRange = Math.max(...lats) - Math.min(...lats)
  const lngRange = Math.max(...lngs) - Math.min(...lngs)
  const maxRange = Math.max(latRange, lngRange)

  if (maxRange < 0.01) {
    mapZoom.value = 15
  } else if (maxRange < 0.05) {
    mapZoom.value = 13
  } else if (maxRange < 0.1) {
    mapZoom.value = 12
  } else {
    mapZoom.value = 11
  }
}

// Watch properties to update map center
watch(propertiesWithCoordinates, () => {
  updateMapCenter()
}, { immediate: true })

// Watch for page changes to refetch properties
watch(currentPage, () => {
  fetchProperties()
})

// Computed for pagination
const totalPages = computed(() => Math.ceil(totalProperties.value / pageSize.value))

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

// Pagination helper function to get page numbers
const getPageNumbers = () => {
  const pages = []
  const total = totalPages.value

  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    if (currentPage.value <= 4) {
      for (let i = 1; i <= 5; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    } else if (currentPage.value >= total - 3) {
      pages.push(1)
      pages.push('...')
      for (let i = total - 4; i <= total; i++) {
        pages.push(i)
      }
    } else {
      pages.push(1)
      pages.push('...')
      for (let i = currentPage.value - 1; i <= currentPage.value + 1; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    }
  }

  return pages
}

function handleGenerateDocumentDropdownClickOutside(event: MouseEvent) {
  if (generateDocumentDropdownRef.value && !generateDocumentDropdownRef.value.contains(event.target as Node)) {
    showGenerateDocumentDropdown.value = false
  }
}

function navigateToGenerateStatement() {
  showGenerateDocumentDropdown.value = false
  router.push({ path: '/documents/generate/statement', query: { ownerId: ownerId.value } })
}

function navigateToRecordExpense() {
  router.push({
    name: 'expense-create',
    query: { owner_id: ownerId.value },
  })
}

onMounted(async () => {
  document.addEventListener('click', handleGenerateDocumentDropdownClickOutside)

  await fetchOwner()
  if (owner.value) {
    await Promise.all([fetchBankAccounts(), fetchProperties(), fetchFinancialData(), fetchTaxData()])
  }
})

onUnmounted(() => {
  document.removeEventListener('click', handleGenerateDocumentDropdownClickOutside)
})

// Watch for route changes to refetch data
watch(
  () => route.params.id,
  async (newId, oldId) => {
    if (newId && newId !== oldId) {
      currentPage.value = 1 // Reset to first page when owner changes
      await fetchOwner()
      if (owner.value) {
        await Promise.all([fetchBankAccounts(), fetchProperties(), fetchFinancialData(), fetchTaxData()])
      }
    }
  },
  { immediate: false },
)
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
      <div v-else-if="owner">
        <!-- Page Header -->
        <PageHeader
          :title="t('', '')"
          :breadcrumbs="breadcrumbItems"
        />

        <!-- Consolidated Profile Header - Enterprise layout -->
        <div class="bg-white border border-zinc-100 rounded-xl p-4 sm:p-6 mb-6 shadow-sm">
          <div class="flex flex-col gap-4">
            <!-- Row 1: Avatar + Name + Badges -->
            <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
              <div class="flex items-start gap-3 sm:gap-4 flex-1 min-w-0">
                <!-- Avatar -->
                <div
                  :class="[avatarBgClass, 'w-14 h-14 sm:w-20 sm:h-20 rounded-full flex items-center justify-center shrink-0 text-primary-700']"
                >
                  <span class="text-lg sm:text-2xl font-semibold">{{ getOwnerInitials() }}</span>
                </div>
                <div class="flex-1 min-w-0">
                  <!-- Name + Status + Code -->
                  <div class="flex items-center gap-2 flex-wrap">
                    <h1 class="text-xl sm:text-2xl font-bold text-zinc-900">{{ ownerName }}</h1>
                    <span
                      :class="getStatusBadgeClass(owner.status || 'active')"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium border"
                    >
                      {{ t(`owners.status.${owner.status || 'active'}`) }}
                    </span>
                    <span
                      v-if="owner.owner_code"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-slate-50 text-slate-600 border border-slate-200"
                    >
                      {{ t('owners.detail.code', 'Code') }}: {{ owner.owner_code }}
                    </span>
                  </div>
                  <!-- Secondary row: Portal invitation, Account linked -->
                  <div class="flex flex-wrap items-center gap-3 mt-1 text-xs text-slate-500">
                    <span>
                      {{ t('owners.detail.portalInvitation', 'Portal invitation') }}:
                      <span :class="getInvitationStatusBadgeClass(owner)" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium border ml-0.5">
                        {{ getInvitationStatusLabel(owner) }}
                      </span>
                    </span>
                    <span>
                      {{ t('owners.detail.account', 'Account') }}:
                      <span class="font-medium" :class="owner.has_linked_user ? 'text-primary-700' : 'text-slate-500'">
                        {{ owner.has_linked_user ? t('owners.portalLinked', 'Linked') : t('owners.portalNotLinked', 'Not linked') }}
                      </span>
                    </span>
                  </div>
                  <!-- Joined + properties listed -->
                  <div class="flex flex-wrap items-center gap-4 sm:gap-6 mt-2 text-sm text-slate-500">
                    <div class="flex items-center gap-2">
                      <Icon icon="mdi:calendar" :size="16" class="text-slate-400" />
                      <span>
                        {{ t('owners.detail.joined') }}
                        {{ new Date(owner.created_at).toLocaleDateString('en-GB', { day: '2-digit', month: '2-digit', year: 'numeric' }) }}
                      </span>
                    </div>
                    <div class="flex items-center gap-2">
                      <Icon icon="mdi:home-outline" :size="16" class="text-slate-400" />
                      <span>
                        {{ propertyStats ? (propertyStats.total_properties as number) : (owner.properties_count ?? 0) }}
                        {{ t('owners.detail.propertiesListed') }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
              <!-- Action Bar -->
              <div class="flex items-center gap-2 flex-shrink-0 flex-wrap">
                <button
                  v-if="owner.email"
                  @click="emailOwner"
                  class="inline-flex items-center justify-center w-9 h-9 rounded-lg border border-slate-200 hover:bg-slate-50 text-slate-600 hover:text-slate-900 transition-colors"
                  :title="t('owners.detail.sendEmail')"
                >
                  <Icon icon="mdi:email-outline" :size="16" />
                </button>
                <button
                  v-if="owner.phone"
                  @click="callOwner"
                  class="inline-flex items-center justify-center w-9 h-9 rounded-lg border border-slate-200 hover:bg-slate-50 text-slate-600 hover:text-slate-900 transition-colors"
                  :title="t('owners.detail.call')"
                >
                  <Icon icon="mdi:phone-outline" :size="16" />
                </button>
                <button
                  v-if="showSendInvitation"
                  @click="sendInvitation"
                  :disabled="isSendingInvitation"
                  class="inline-flex items-center gap-2 h-9 px-3 rounded-lg border text-sm font-medium transition-colors"
                  :class="isInvitationResend
                    ? 'border-amber-200 bg-amber-50 text-amber-700 hover:bg-amber-100'
                    : 'border-primary-200 bg-primary-50 text-primary-700 hover:bg-primary-100'"
                >
                  <Icon icon="mdi:email-fast-outline" :size="16" />
                  {{ isSendingInvitation
                    ? t('common.labels.loading', 'Sending...')
                    : isInvitationResend
                      ? t('owners.detail.resendPortalInvitation', 'Resend invitation')
                      : t('owners.detail.sendPortalInvitation', 'Send portal invitation')
                  }}
                </button>
                <div ref="generateDocumentDropdownRef" class="relative inline-block">
                  <button
                    type="button"
                    @click.stop="showGenerateDocumentDropdown = !showGenerateDocumentDropdown"
                    class="inline-flex items-center gap-2 h-9 px-3 rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 text-sm font-medium transition-colors"
                  >
                    <Icon icon="mdi:chart-bar" :size="16" class="text-primary" />
                    {{ t('documents.generate.title', 'Generate Document') }}
                    <ChevronDown class="w-4 h-4" :class="{ 'rotate-180': showGenerateDocumentDropdown }" />
                  </button>
                  <Transition
                    enter-active-class="transition ease-out duration-100"
                    enter-from-class="transform opacity-0 scale-95"
                    enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75"
                    leave-from-class="transform opacity-100 scale-100"
                    leave-to-class="transform opacity-0 scale-95"
                  >
                    <div
                      v-if="showGenerateDocumentDropdown"
                      class="absolute right-0 mt-2 w-56 rounded-xl border border-slate-100 bg-white shadow-lg z-50 py-1"
                    >
                      <button
                        type="button"
                        class="w-full flex items-center gap-2 px-3 py-2 text-sm text-left text-slate-700 hover:bg-slate-50 transition-colors"
                        @click="navigateToGenerateStatement"
                      >
                        <Icon icon="mdi:chart-bar" :size="16" class="text-slate-400" />
                        {{ t('owners.documents.generateStatement', 'Statement') }}
                      </button>
                    </div>
                  </Transition>
                </div>
                <button
                  @click="navigateToRecordExpense"
                  class="inline-flex items-center gap-2 h-9 px-3 rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 text-sm font-medium transition-colors"
                  :title="t('owners.detail.recordExpense', 'Record expense')"
                >
                  <Icon icon="mdi:receipt-text-plus-outline" :size="16" class="text-primary" />
                  {{ t('owners.detail.recordExpense', 'Record expense') }}
                </button>
                <button
                  v-if="canEditOwner"
                  @click="editOwner"
                  class="inline-flex items-center gap-2 h-9 px-4 rounded-lg bg-primary-700 text-white hover:bg-primary-700 text-sm font-medium transition-colors"
                >
                  <Icon icon="mdi:pencil" :size="16" />
                  {{ t('owners.detail.editOwner') }}
                </button>
                <ActionsMenu :actions="getOwnerActions()" align="right" />
              </div>
            </div>

            <!-- Metrics Row: Stat Cards Grid -->
            <div
              v-if="propertyStats"
              class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-2 sm:gap-3 pt-4 border-t border-zinc-100"
            >
              <div v-if="propertyStats.active_properties != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.activeProperties', 'Active') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.active_properties }}</div>
              </div>
              <div v-if="propertyStats.occupied_properties != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.occupiedProperties', 'Occupied') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.occupied_properties }}</div>
              </div>
              <div v-if="propertyStats.total_units != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.totalUnits', 'Total units') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.total_units }}</div>
              </div>
              <div v-if="propertyStats.rented_units != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.rentedUnits', 'Rented') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.rented_units }}</div>
              </div>
              <div v-if="propertyStats.available_units != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.availableUnits', 'Available') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.available_units }}</div>
              </div>
              <div v-if="propertyStats.occupancy_rate != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.occupancyRate', 'Occupancy') }}</div>
                <div class="flex items-center gap-2 mt-1">
                  <div class="flex-1 h-2 bg-slate-200 rounded-full overflow-hidden">
                    <div
                      class="h-full rounded-full bg-primary-500 transition-all"
                      :style="{ width: `${Math.min(100, Number(propertyStats.occupancy_rate) || 0)}%` }"
                    />
                  </div>
                  <span class="text-sm font-semibold text-slate-900 tabular-nums">{{ Number(propertyStats.occupancy_rate).toFixed(0) }}%</span>
                </div>
              </div>
              <div v-if="propertyStats.for_rent_count != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.forRentCount', 'For rent') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.for_rent_count }}</div>
              </div>
              <div v-if="propertyStats.for_sale_count != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.forSaleCount', 'For sale') }}</div>
                <div class="text-lg font-semibold text-slate-900 mt-0.5">{{ propertyStats.for_sale_count }}</div>
              </div>
              <div v-if="propertyStats.total_value != null" class="rounded-xl border border-slate-100 bg-slate-50/50 px-4 py-3 sm:col-span-2">
                <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('owners.detail.totalValue', 'Total value') }}</div>
                <div class="mt-0.5 flex items-baseline gap-1">
                  <span class="text-slate-500 text-sm font-normal">{{ (propertyStats.currency as string) || 'F CFA' }}</span>
                  <span class="text-lg font-semibold text-slate-900">{{ Number(propertyStats.total_value).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }}</span>
                </div>
              </div>
              <!--
                Monthly revenue from /owners/:id/analytics (Issue #254). Was
                always 0 on the deprecated stats endpoint so the UI never
                rendered it; surface it now that revenue comes from active
                leases. Hidden when zero so leases-yet-to-bill don't show 0 F CFA.
              -->
              <div
                v-if="propertyStats.monthly_revenue != null && Number(propertyStats.monthly_revenue) > 0"
                class="rounded-xl border border-emerald-100 bg-emerald-50/50 px-4 py-3 sm:col-span-2"
              >

                <div class="text-[10px] font-semibold text-emerald-600 uppercase tracking-widest">{{ t('owners.detail.monthlyRevenue', 'Monthly revenue') }}</div>
                <div class="mt-0.5 flex items-baseline gap-1">
                  <span class="text-slate-500 text-sm font-normal">{{ (propertyStats.currency as string) || 'F CFA' }}</span>
                  <span class="text-lg font-semibold text-slate-900">{{ Number(propertyStats.monthly_revenue).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Main Content Grid - 12 columns: 8 main, 4 sidebar -->
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
          <!-- Left: Property Listings (8 cols) -->
          <div class="lg:col-span-8 space-y-6">
            <!-- Property Listings Card -->
            <div class="bg-white border border-slate-100 rounded-xl shadow-sm p-6">
              <div class="flex items-center justify-between mb-6">
                <h2 class="text-lg font-semibold text-slate-900">
                  {{ t('owners.detail.propertyListings') }}
                </h2>
                <div class="flex items-center gap-2">
                  <!-- View Toggle: border-slate-200, teal-600 active -->
                  <div class="flex items-center border border-slate-200 rounded-lg overflow-hidden">
                    <button
                      @click="propertyViewMode = 'grid'"
                      :class="[
                        'px-3 py-2 text-sm font-medium transition-colors',
                        propertyViewMode === 'grid'
                          ? 'bg-primary text-white'
                          : 'bg-white text-slate-600 hover:bg-slate-50 border-r border-slate-200',
                      ]"
                      :title="t('owners.detail.gridView') || 'Grid View'"
                    >
                      <Icon icon="mdi:view-grid-outline" :size="16" />
                    </button>
                    <button
                      @click="propertyViewMode = 'map'"
                      :class="[
                        'px-3 py-2 text-sm font-medium transition-colors',
                        propertyViewMode === 'map'
                          ? 'bg-primary text-white'
                          : 'bg-white text-slate-600 hover:bg-slate-50',
                      ]"
                      :title="t('owners.detail.mapView') || 'Map View'"
                    >
                      <Icon icon="mdi:map" :size="16" />
                    </button>
                  </div>
                  <button
                    @click="openAddPropertyModal"
                    class="inline-flex items-center px-3 py-2 rounded-lg text-sm font-medium bg-primary-700 text-white hover:bg-primary-700 transition-colors"
                  >
                    <Icon icon="mdi:plus" :size="16" class="mr-2" />
                    {{ t('owners.detail.addProperty') }}
                  </button>
                </div>
              </div>

              <!-- Loading Properties -->
              <div v-if="isLoadingProperties" class="flex justify-center py-8">
                <div class="animate-spin rounded-full h-8 w-8 border-4 border-slate-200 border-t-primary"></div>
              </div>

              <!-- Empty state: Ghost Grid + instructional caption -->
              <div v-else-if="properties.length === 0" class="py-12">
                <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-6">
                  <div class="rounded-xl border-2 border-dashed border-slate-200 bg-slate-50/50 aspect-[4/3]" />
                  <div class="rounded-xl border-2 border-dashed border-slate-200 bg-slate-50/50 aspect-[4/3]" />
                  <div class="rounded-xl border-2 border-dashed border-slate-200 bg-slate-50/50 aspect-[4/3]" />
                </div>
                <p class="text-sm text-slate-500 text-center mb-4 max-w-md mx-auto">
                  {{ t('owners.detail.emptyPropertiesCaption', 'Begin by adding a property to track occupancy and financials for this owner.') }}
                </p>
                <div class="text-center space-y-3">
                  <button
                    @click="openAddPropertyModal"
                    class="inline-flex items-center px-4 py-2 rounded-lg text-sm font-medium bg-primary-700 text-white hover:bg-primary-700 transition-colors"
                  >
                    <Icon icon="mdi:plus" :size="16" class="mr-2" />
                    {{ t('owners.detail.addProperty') }}
                  </button>
                  <div class="text-center">
                    <button
                      @click="goToCreateProperty"
                      class="text-sm text-slate-500 hover:text-slate-700 hover:underline transition-colors"
                    >
                      {{ t('owners.detail.createNewProperty', 'Create a new property') }}
                    </button>
                  </div>
                </div>
              </div>

              <!-- Properties Grid View -->
              <div v-else-if="propertyViewMode === 'grid'" class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div
                  v-for="property in properties"
                  :key="property.id"
                  @click="router.push(`/properties/${property.id}`)"
                  class="group cursor-pointer bg-white border border-slate-100 rounded-xl overflow-hidden transition-all"
                >
                  <!-- Property Image -->
                  <div class="relative h-48 bg-zinc-50 overflow-hidden">
                    <img
                      v-if="getPropertyImage(property)"
                      :src="getPropertyImage(property) || undefined"
                      :alt="property.title"
                      class="w-full h-full object-cover group-hover:scale-105 transition-transform"
                    />
                    <div v-else class="w-full h-full flex items-center justify-center">
                      <Icon icon="mdi:home-outline" :size="48" class="text-zinc-400" />
                    </div>
                    <!-- Status Badge - Top Left -->
                    <div class="absolute top-3 left-3">
                      <span
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-white/90 text-zinc-900 border border-zinc-200 backdrop-blur-sm"
                      >
                        {{ property.property_status === 'available' ? t('owners.detail.forRent') : translatePropertyStatus(property.property_status || '') }}
                      </span>
                    </div>
                    <!-- Remove from owner: icon on card -->
                    <button
                      type="button"
                      @click.stop="openRemovePropertyModal(property)"
                      class="absolute top-3 right-3 p-2 rounded-lg bg-white/90 hover:bg-white backdrop-blur-sm transition-colors text-zinc-500 hover:text-red-600"
                      :title="t('owners.detail.removeFromOwner', 'Remove from owner')"
                    >
                      <Icon icon="mdi:link-off" :size="16" />
                    </button>
                  </div>

                  <!-- Property Details -->
                  <div class="p-6">
                    <!-- Price - Better Typography -->
                    <div class="mb-2">
                      <p
                        v-if="property.current_value?.amount && property.current_value.amount > 0"
                        class="text-2xl font-bold text-zinc-900"
                      >
                        {{
                          formatPrice(
                            property.current_value.amount,
                            property.current_value.currency || 'XOF',
                          )
                        }}
                      </p>
                      <p
                        v-else
                        class="text-sm text-zinc-500 font-medium"
                      >
                        {{ t('owners.detail.priceNotSet', 'Price not set') }}
                      </p>
                    </div>
                    <h3 class="text-base font-semibold text-zinc-900 mb-1">{{ property.title }}</h3>
                    <p v-if="property.property_code" class="text-xs font-mono text-zinc-500 mb-0.5">
                      {{ property.property_code }}
                    </p>
                    <p class="text-sm text-zinc-500 mb-4">
                      {{ formatPropertyAddress(property) }}
                    </p>
                    <div class="flex items-center gap-4 text-sm text-zinc-500">
                      <span class="flex items-center gap-1">
                        <Icon icon="mdi:home-outline" :size="16" />
                        {{ property.characteristics?.bedrooms || '—' }}
                        {{ t('owners.detail.beds') }}
                      </span>
                      <span class="flex items-center gap-1">
                        <Icon icon="lucide:bath" :size="16" />
                        {{ property.characteristics?.bathrooms || '—' }}
                        {{ t('owners.detail.baths') }}
                      </span>
                    </div>
                    <!-- Remove from owner -->
                    <div class="mt-4 pt-4 border-t border-slate-100">
                      <button
                        type="button"
                        @click.stop="openRemovePropertyModal(property)"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 text-xs font-medium text-slate-600 hover:border-red-200 hover:text-red-600 hover:bg-red-50 transition-colors"
                      >
                        <Icon icon="mdi:link-off" :size="14" />
                        {{ t('owners.detail.removeFromOwner', 'Remove from owner') }}
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Pagination Controls (only show in grid view) -->
              <div
                v-if="propertyViewMode === 'grid' && totalPages > 1 && totalProperties > 0"
                class="mt-6 flex items-center justify-between border-t border-border pt-4"
              >
                <!-- Page Info -->
                <div class="text-sm text-muted-foreground">
                  {{ t('features.properties.pagination.showing') || 'Showing' }}
                  <span class="font-medium">
                    {{ (currentPage - 1) * pageSize + 1 }} -
                    {{ Math.min(currentPage * pageSize, totalProperties) }}
                  </span>
                  {{ t('features.properties.pagination.of') || 'of' }}
                  <span class="font-medium">{{ totalProperties }}</span>
                </div>

                <!-- Page Numbers -->
                <div class="flex items-center gap-1">
                  <!-- Previous Button -->
                  <button
                    @click="goToPage(currentPage - 1)"
                    :disabled="currentPage === 1"
                    class="px-3 py-1 text-sm border border-zinc-200/60 rounded-md hover:bg-accent disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    <ChevronLeft class="w-4 h-4" />
                  </button>

                  <!-- Page Numbers -->
                  <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
                    <button
                      v-if="typeof page === 'number'"
                      @click="goToPage(page)"
                      :class="[
                        'px-3 py-1 text-sm rounded-md transition-colors',
                        currentPage === page
                          ? 'bg-primary text-white'
                          : 'border border-zinc-200/60 hover:bg-accent',
                      ]"
                    >
                      {{ page }}
                    </button>
                    <span v-else class="px-2 text-muted-foreground" aria-hidden="true">…</span>
                  </template>

                  <!-- Next Button -->
                  <button
                    @click="goToPage(currentPage + 1)"
                    :disabled="currentPage === totalPages"
                    class="px-3 py-1 text-sm border border-zinc-200/60 rounded-md hover:bg-accent disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    <ChevronRight class="w-4 h-4" />
                  </button>
                </div>
              </div>

              <!-- Properties Map View -->
              <div v-else-if="propertyViewMode === 'map' && propertiesWithCoordinates.length > 0" class="w-full h-[600px] rounded-lg overflow-hidden border border-border">
                <LMap
                  :zoom="mapZoom"
                  :center="mapCenter as [number, number]"
                  :use-global-leaflet="false"
                  class="w-full h-full"
                >
                  <LTileLayer
                    url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
                    attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
                  />
                  <LMarker
                    v-for="property in propertiesWithCoordinates"
                    :key="property.id"
                    :lat-lng="[property.gps!.latitude, property.gps!.longitude]"
                  >
                    <LPopup>
                      <div class="p-2">
                        <h3 class="font-semibold text-sm mb-1">{{ property.title }}</h3>
                        <p class="text-xs text-muted-foreground mb-1">
                          {{ formatPropertyAddress(property) }}
                        </p>
                        <p class="text-xs font-medium text-primary">
                          {{
                            formatPrice(
                              property.current_value?.amount || 0,
                              property.current_value?.currency || 'XOF',
                            )
                          }}
                        </p>
                        <button
                          @click="router.push(`/properties/${property.id}`)"
                          class="mt-2 text-xs text-primary hover:underline"
                        >
                          {{ t('owners.detail.viewDetails') || 'View Details' }}
                        </button>
                      </div>
                    </LPopup>
                  </LMarker>
                </LMap>
              </div>

              <!-- No Map Available -->
              <div v-else-if="propertyViewMode === 'map' && propertiesWithCoordinates.length === 0" class="text-center py-12">
                <Icon icon="mdi:map-marker" :size="64" class="text-muted-foreground mx-auto mb-4 block" />
                <p class="text-muted-foreground mb-2">
                  {{ t('owners.detail.noMapData') || 'No map data available' }}
                </p>
                <p class="text-sm text-muted-foreground">
                  {{ t('owners.detail.noMapDataDescription') || 'Properties need GPS coordinates to display on the map' }}
                </p>
              </div>
            </div>
          </div>

          <!-- Right Column - Sidebar (4 cols) -->
          <div class="lg:col-span-4 space-y-6 lg:sticky lg:top-6 lg:self-start">
            <!-- Basic Information -->
            <div class="bg-white border border-slate-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-slate-100">
                <h3 class="text-base font-semibold text-slate-900 flex items-center gap-2">
                  <Icon icon="mdi:account-group" :size="16" class="text-slate-400" />
                  {{ t('owners.detail.basicInformation') }}
                </h3>
              </div>
              <div class="p-6 space-y-3">
                <template v-if="isLegalEntityOwner">
                  <div class="group hover:bg-slate-50/50 rounded-lg p-3 transition-all">
                    <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                      {{ t('owners.onboarding.basicInfo.companyName') }}
                    </div>
                    <div class="text-sm font-semibold text-slate-900">
                      {{ owner.company_name || '—' }}
                    </div>
                  </div>
                  <div class="group hover:bg-slate-50/50 rounded-lg p-3 transition-all">
                    <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                      {{ t('owners.onboarding.basicInfo.managerName') }}
                    </div>
                    <div class="text-sm font-semibold text-slate-900">
                      {{ legalEntityContactDisplay || '—' }}
                    </div>
                  </div>
                </template>
                <template v-else>
                  <div class="group hover:bg-slate-50/50 rounded-lg p-3 transition-all">
                    <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                      {{ t('owners.detail.firstName') }}
                    </div>
                    <div class="text-sm font-semibold text-slate-900">
                      {{ owner.first_name || '—' }}
                    </div>
                  </div>
                  <div class="group hover:bg-slate-50/50 rounded-lg p-3 transition-all">
                    <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                      {{ t('owners.detail.lastName') }}
                    </div>
                    <div class="text-sm font-semibold text-slate-900">
                      {{ owner.last_name || '—' }}
                    </div>
                  </div>
                </template>
                <div
                  class="group hover:bg-slate-50/50 rounded-lg p-3 transition-all relative"
                  @mouseenter="emailCopyHover = true"
                  @mouseleave="emailCopyHover = false"
                >
                  <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                    {{ t('owners.detail.emailAddress') }}
                  </div>
                  <div class="flex items-center gap-2">
                    <a
                      v-if="owner.email"
                      :href="`mailto:${owner.email}`"
                      class="text-sm font-semibold text-slate-900 break-all hover:text-primary-700 transition-colors"
                    >
                      {{ owner.email }}
                    </a>
                    <span v-else class="text-sm font-semibold text-slate-900">—</span>
                    <button
                      v-if="owner.email && emailCopyHover"
                      type="button"
                      @click.stop="copyEmailToClipboard"
                      class="shrink-0 p-1 rounded text-slate-400 hover:bg-slate-200 hover:text-slate-700 transition-colors"
                      :title="t('owners.detail.copyEmail', 'Copy email')"
                    >
                      <Icon icon="mdi:content-copy" :size="14" />
                    </button>
                  </div>
                </div>
                <div class="group hover:bg-slate-50/50 rounded-lg p-3 transition-all">
                  <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">
                    {{ t('owners.detail.phoneNumber') }}
                  </div>
                  <a
                    v-if="owner.phone"
                    :href="`tel:${owner.phone}`"
                    class="text-sm font-semibold text-slate-900 font-mono hover:text-primary-700 transition-colors"
                  >
                    {{ owner.phone }}
                  </a>
                  <span v-else class="text-sm font-semibold text-slate-900">—</span>
                </div>
              </div>
            </div>

            <!-- Bank Accounts -->
            <div class="bg-white border border-slate-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
                <h3 class="text-base font-semibold text-slate-900 flex items-center gap-2">
                  <Icon icon="mdi:credit-card-outline" :size="16" class="text-slate-400" />
                  {{ t('owners.detail.bankAccounts', 'Bank accounts') }}
                </h3>
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    @click="openAddBankAccountModal"
                    class="text-sm font-medium text-primary-700 hover:underline"
                  >
                    + {{ t('owners.detail.addBankAccount', 'Add bank account') }}
                  </button>
                  <button
                    v-if="canViewFullData"
                    type="button"
                    :disabled="isLoadingBankFull"
                    @click="openFullBankModal"
                    class="text-sm font-medium text-primary-700 hover:underline disabled:opacity-50"
                  >
                    {{ isLoadingBankFull ? '…' : (t('owners.detail.viewFullAccountNumbers', 'View full') || 'View full') }}
                  </button>
                </div>
              </div>
              <div class="p-6">
                <div v-if="isLoadingBankAccounts" class="flex justify-center py-4">
                  <div class="animate-spin rounded-full h-6 w-6 border-2 border-slate-200 border-t-primary"></div>
                </div>
                <button
                  v-else-if="!bankAccounts.length"
                  type="button"
                  @click="openAddBankAccountModal"
                  class="w-full rounded-xl border-2 border-dashed border-slate-200 bg-slate-50/30 py-6 px-4 text-sm font-medium text-slate-500 hover:border-primary-300 hover:bg-primary-50/30 hover:text-primary-700 transition-colors flex items-center justify-center gap-2"
                >
                  <Icon icon="mdi:plus" :size="16" />
                  {{ t('owners.detail.addBankAccount', 'Add bank account') }}
                </button>
                <div v-else class="space-y-3">
                  <div
                    v-for="acc in bankAccounts"
                    :key="acc.id"
                    class="p-3 rounded-xl border border-slate-100 bg-slate-50/50"
                  >
                    <div class="text-sm font-medium text-slate-900">{{ acc.bank_name }}</div>
                    <div class="text-xs text-slate-500 mt-1">
                      {{ acc.account_number || acc.iban || '****' }}
                      <span v-if="acc.account_holder_name" class="ml-2">· {{ acc.account_holder_name }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Payment Destinations -->
            <OwnerPaymentDestinations
              v-if="ownerId"
              :owner-id="ownerId"
              :owner-name="ownerName"
            />

            <!-- Expenses (bearer = owner) -->
            <OwnerExpensesSection
              v-if="ownerId"
              :owner-id="ownerId"
              :limit="5"
            />

            <!-- Property Tax -->
            <div class="bg-white border border-slate-100 rounded-xl shadow-sm overflow-hidden">
              <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
                <h3 class="text-base font-semibold text-slate-900 flex items-center gap-2">
                  <Icon icon="mdi:receipt" :size="16" class="text-slate-400" />
                  {{ t('owners.detail.propertyTax', 'Property tax') }}
                </h3>
                <button
                  type="button"
                  @click="openAddTaxAccountModal"
                  class="text-sm font-medium text-primary-700 hover:underline"
                >
                  + {{ t('owners.detail.addTaxAccount', 'Add tax account') }}
                </button>
              </div>
              <div class="p-6 space-y-4">
                <!-- Tax accounts -->
                <div>
                  <div class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-2">
                    {{ t('owners.detail.taxAccounts', 'Tax accounts') }}
                  </div>
                  <div v-if="isLoadingTaxAccounts" class="flex justify-center py-3">
                    <div class="animate-spin rounded-full h-5 w-5 border-2 border-zinc-200 border-t-primary"></div>
                  </div>
                  <div v-else-if="!taxAccounts.length" class="text-sm text-zinc-500 py-1">
                    {{ t('owners.detail.noTaxAccounts', 'No tax accounts') }}
                  </div>
                  <div v-else class="space-y-2">
                    <div
                      v-for="acc in taxAccounts"
                      :key="acc.id"
                      class="p-2.5 rounded-lg border border-zinc-200 bg-zinc-50 text-sm flex items-start justify-between gap-2"
                    >
                      <div class="min-w-0 flex-1">
                        <div class="font-medium text-zinc-900">{{ acc.jurisdiction_name || acc.jurisdiction_code }}</div>
                        <div class="text-xs text-zinc-500 mt-0.5 flex items-center gap-2">
                          <span>{{ t(`owners.detail.taxStatus.${acc.status}`, acc.status) }}</span>
                          <span v-if="acc.has_account_number">· ****{{ acc.account_number_last4 || '' }}</span>
                        </div>
                      </div>
                      <button
                        type="button"
                        @click.stop="openEditTaxAccountModal(acc)"
                        class="shrink-0 p-1.5 rounded-md text-zinc-500 hover:bg-zinc-200 hover:text-zinc-900 transition-colors"
                        :title="t('owners.detail.editTaxAccount', 'Edit tax account')"
                      >
                        <Icon icon="mdi:pencil" :size="14" />
                      </button>
                    </div>
                  </div>
                </div>
                <!-- Tax assessments -->
                <div>
                  <div class="flex items-center justify-between gap-2 mb-2 flex-wrap">
                    <div class="text-xs font-semibold text-zinc-500 uppercase tracking-wider">
                      {{ t('owners.detail.taxAssessments', 'Assessments') }}
                    </div>
                    <div class="flex items-center gap-1.5">
                      <button
                        type="button"
                        @click="openAddAssessmentModal"
                        class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-primary text-white hover:bg-primary/90 transition-colors"
                      >
                        <Icon icon="mdi:plus" :size="12" class="mr-1" />
                        {{ t('owners.detail.addAssessment', 'Add assessment') }}
                      </button>
                    </div>
                  </div>
                  <div v-if="isLoadingTaxAssessments" class="flex justify-center py-3">
                    <div class="animate-spin rounded-full h-5 w-5 border-2 border-zinc-200 border-t-primary"></div>
                  </div>
                  <div v-else-if="!taxAssessments.length" class="text-sm text-zinc-500 py-1 space-y-1">
                    <div>{{ t('owners.detail.noTaxAssessments', 'No assessments') }}</div>
                    <div class="text-xs text-zinc-400 max-w-xl">
                      {{ t('owners.detail.addAssessmentNoAccountMessage', 'To add an assessment from this page you need at least one existing assessment for this owner. Create the first assessment from the Tax Center or the property’s tax section (property-level tax account); then you can add more assessments here.') }}
                    </div>
                  </div>
                  <div v-else class="space-y-2 max-h-40 overflow-y-auto">
                    <div
                      v-for="a in taxAssessments"
                      :key="a.id"
                      class="p-2.5 rounded-lg border border-zinc-200 bg-zinc-50 text-sm"
                    >
                      <div class="font-medium text-zinc-900">{{ a.assessment_number }} · {{ a.tax_year }}</div>
                      <div class="text-xs text-zinc-500 mt-0.5">
                        {{ t('owners.detail.dueDate', 'Due') }} {{ a.due_date ? new Date(a.due_date).toLocaleDateString() : '—' }}
                        · {{ formatTaxMoney(a.balance_due?.amount ?? 0, a.balance_due?.currency) }}
                        <span class="ml-1 font-medium" :class="a.payment_status === 'paid' ? 'text-primary' : 'text-zinc-500'">
                          {{ t(`owners.detail.taxPaymentStatus.${a.payment_status}`, a.payment_status) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Documents & Verification (hidden until owner API returns documents/verification) -->
            <div
              v-if="showDocumentsVerification"
              class="bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden"
            >
              <div class="px-6 py-4 border-b border-zinc-100">
                <h3 class="text-base font-semibold text-zinc-900 flex items-center gap-2">
                  <Icon icon="mdi:file-document-outline" :size="16" class="text-zinc-500" />
                  {{ t('owners.detail.documentsVerification') }}
                </h3>
              </div>
              <div class="p-6 space-y-6">
                <!-- Verification Status -->
                <div
                  class="flex items-center justify-between gap-3 p-3 bg-zinc-50 rounded-lg border border-zinc-200"
                >
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('owners.detail.verificationStatus') }}
                  </div>
                  <div class="flex items-center gap-2 flex-wrap justify-end">
                    <span
                      v-if="owner.verification_status === 'verified'"
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-zinc-50 text-primary border border-primary/20"
                    >
                      <Icon icon="mdi:check-circle" :size="12" class="mr-1.5" />
                      {{ t('owners.verificationStatus.verified') }}
                    </span>
                    <span
                      v-else-if="owner.verification_status === 'pending'"
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-amber-50 text-amber-500 border border-amber-500/20"
                    >
                      {{ t('owners.detail.pending') }}
                    </span>
                    <span
                      v-else
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-zinc-50 text-zinc-500 border border-zinc-200"
                    >
                      {{ owner.verification_status }}
                    </span>

                    <!-- Approve / Reject CTAs — visible to agency admins when
                         the profile is not already verified. Backend remains
                         the authority via POST /owners/:id/{verify,reject}. -->
                    <template v-if="canVerifyOwner && owner.verification_status !== 'verified'">
                      <button
                        type="button"
                        :disabled="isVerifyingOwner"
                        class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium bg-primary-700 text-white hover:bg-primary-800 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                        @click="handleVerifyOwner"
                      >
                        {{ t('owners.verify.action', 'Approve') }}
                      </button>
                      <button
                        v-if="owner.verification_status !== 'rejected'"
                        type="button"
                        :disabled="isVerifyingOwner"
                        class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium border border-rose-200 text-rose-700 hover:bg-rose-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                        @click="handleRejectOwner"
                      >
                        {{ t('owners.reject.action', 'Reject') }}
                      </button>
                    </template>
                  </div>
                </div>

                <!-- Uploaded Documents -->
                <div>
                  <div
                    class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-3"
                  >
                    {{ t('owners.detail.uploadedDocuments') }}
                  </div>
                  <input
                    ref="docFileInput"
                    type="file"
                    class="hidden"
                    accept="image/*,application/pdf"
                    @change="handleOwnerDocFileChange"
                  />
                  <div class="space-y-2">
                    <div
                      v-for="docType in ['identity_card', 'title_deed', 'bank_statement']"
                      :key="docType"
                      class="flex items-center gap-3 py-2"
                    >
                      <Icon
                        v-if="hasOwnerDocument(docType)"
                        icon="mdi:check-circle"
                        :size="16"
                        class="text-primary shrink-0"
                      />
                      <span v-else class="w-4 h-4 flex-shrink-0" />
                      <div class="flex-1 min-w-0">
                        <div class="text-sm font-medium text-zinc-900">
                          {{
                            docType === 'identity_card' ? t('owners.detail.identityCard')
                            : docType === 'title_deed' ? t('owners.detail.titleDeed')
                            : t('owners.detail.bankStatement')
                          }}
                        </div>
                      </div>
                      <button
                        type="button"
                        :disabled="uploadingDocType === docType"
                        class="text-xs font-medium text-zinc-500 hover:text-primary disabled:opacity-50 disabled:cursor-wait inline-flex items-center gap-1"
                        @click="triggerOwnerDocUpload(docType)"
                      >
                        <Icon
                          :icon="uploadingDocType === docType ? 'mdi:loading' : (hasOwnerDocument(docType) ? 'mdi:upload-outline' : 'mdi:plus')"
                          :size="14"
                          :class="uploadingDocType === docType ? 'animate-spin' : ''"
                        />
                        {{
                          uploadingDocType === docType
                            ? t('common.uploading', 'Uploading…')
                            : (hasOwnerDocument(docType)
                                ? t('owners.detail.replace', 'Replace')
                                : t('owners.detail.upload', 'Upload'))
                        }}
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>

          </div>
        </div>
      </div>

      <!-- Not Found State -->
      <div v-else class="text-center py-12">
        <Icon icon="mdi:home-outline" :size="64" class="text-muted-foreground mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-foreground mb-2">
          {{ t('owners.detail.ownerNotFound') }}
        </h3>
        <button @click="goBack" class="mt-4 text-primary hover:text-primary/80 transition-colors">
          {{ t('common.buttons.back') }}
        </button>
      </div>
    </div>

    <!-- Add Property modal: multi-select grid with search, filters, thumbnails, bulk link -->
    <Dialog :open="addPropertyModalOpen" @update:open="addPropertyModalOpen = $event">
      <DialogContent class="w-[75vw] max-w-4xl min-h-[70vh] max-h-[90vh] h-[85vh] flex flex-col overflow-hidden">
        <DialogHeader>
          <DialogTitle>
            {{ t('owners.detail.addPropertyToOwner', 'Add a property to this owner') }}
          </DialogTitle>
          <DialogDescription>
            {{ t('owners.detail.selectPropertyBelow', 'Select a property below and click Add to assign it to this owner.') }}
          </DialogDescription>
        </DialogHeader>
        <div class="flex flex-1 flex-col min-h-0 overflow-hidden">
          <!-- Search bar: compact, slate-400 icon -->
          <div class="shrink-0 relative mb-3">
            <Icon icon="mdi:magnify" :size="16" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-slate-400 pointer-events-none" aria-hidden="true" />
            <input
              v-model="propertySearchQuery"
              type="search"
              :placeholder="t('owners.detail.searchPropertiesPlaceholder', 'Search by name or location…')"
              class="w-full rounded-md border border-slate-200 bg-slate-50 py-1.5 pl-8 pr-3 text-sm placeholder:text-slate-400 focus:border-primary focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary/20/20"
            />
          </div>
          <!-- Filter chips with counts -->
          <div class="shrink-0 flex flex-wrap gap-2 mb-3">
            <button
              type="button"
              :class="[
                'rounded-full px-3 py-1.5 text-xs font-medium transition-colors',
                propertyFilterStatus === 'all'
                  ? 'bg-primary text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200',
              ]"
              @click="propertyFilterStatus = 'all'"
            >
              {{ t('owners.detail.filterAll', 'All') }} ({{ allFilterCount }})
            </button>
            <button
              type="button"
              :class="[
                'rounded-full px-3 py-1.5 text-xs font-medium transition-colors',
                propertyFilterStatus === 'available'
                  ? 'bg-primary text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200',
              ]"
              @click="propertyFilterStatus = 'available'"
            >
              {{ t('owners.detail.filterAvailable', 'Available') }} ({{ availableFilterCount }})
            </button>
          </div>
          <!-- Scrollable list -->
          <div class="flex-1 min-h-0 overflow-y-auto -mx-1 px-1">
            <div v-if="isLoadingAvailable" class="flex flex-1 items-center justify-center py-12">
              <div class="animate-spin rounded-full h-8 w-8 border-2 border-slate-200 border-t-primary"></div>
            </div>
            <template v-else>
              <!-- Empty: no properties at all -->
              <div v-if="availableProperties.length === 0" class="py-8 text-center">
                <p class="text-sm text-slate-500">{{ t('owners.detail.noAvailableProperties', 'No other properties to add.') }}</p>
              </div>
              <!-- Empty search/filter result -->
              <div v-else-if="isEmptySearchResult" class="py-8 text-center">
                <p class="text-sm font-medium text-slate-700 mb-1">{{ t('owners.detail.noPropertiesFound', 'No properties found') }}</p>
                <p class="text-xs text-slate-500 mb-4">{{ t('owners.detail.noPropertiesFoundHint', 'Try clearing your search or add a new property.') }}</p>
                <div class="flex flex-wrap items-center justify-center gap-2">
                  <Button type="button" variant="outline" size="sm" @click="clearPropertySearch">
                    {{ t('owners.detail.clearSearch', 'Clear search') }}
                  </Button>
                  <a
                    href="#"
                    class="text-xs text-slate-400 hover:text-slate-600 hover:underline"
                    @click.prevent="addPropertyModalOpen = false; goToCreateProperty()"
                  >
                    {{ t('owners.detail.createNewProperty', 'Create a new property') }}
                  </a>
                </div>
              </div>
              <!-- Property list: one Add button per row -->
              <ul v-else class="divide-y divide-slate-100">
                <li
                  v-for="property in filteredAvailableProperties"
                  :key="property.id"
                  class="flex items-center gap-3 py-2.5 px-2 rounded-md hover:bg-slate-50/80 transition-colors"
                >
                  <div class="h-10 w-10 shrink-0 rounded-md overflow-hidden bg-slate-50 flex items-center justify-center">
                    <img
                      v-if="getPropertyThumbnailUrl(property)"
                      :src="getPropertyThumbnailUrl(property)"
                      :alt="property.title"
                      class="h-full w-full object-cover"
                    />
                    <div v-else class="h-full w-full bg-slate-50 rounded-md" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <span class="font-semibold text-slate-900 block truncate text-sm">{{ property.title }}</span>
                    <span v-if="property.property_code" class="text-[11px] font-mono text-slate-500 block truncate">{{ property.property_code }}</span>
                    <span class="text-xs text-slate-500 block truncate font-normal">{{ formatPropertyAddress(property) }}</span>
                  </div>
                  <button
                    type="button"
                    :disabled="linkingPropertyId === property.id"
                    class="shrink-0 inline-flex items-center justify-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium text-white bg-primary hover:bg-primary-700 disabled:opacity-50 disabled:pointer-events-none transition-colors"
                    @click="linkOneProperty(property.id)"
                  >
                    <Icon v-if="linkingPropertyId === property.id" icon="mdi:loading" :size="14" class="animate-spin" />
                    {{ linkingPropertyId === property.id ? t('common.labels.loading', 'Adding...') : t('owners.detail.add', 'Add') }}
                  </button>
                </li>
              </ul>
            </template>
          </div>
          <!-- Create new property link at bottom -->
          <div class="shrink-0 pt-2 pb-1 text-center">
            <a
              href="#"
              class="text-xs text-slate-400 hover:text-slate-600 hover:underline"
              @click.prevent="addPropertyModalOpen = false; goToCreateProperty()"
            >
              {{ t('owners.detail.createNewProperty', 'Create a new property') }}
            </a>
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Remove property from owner confirmation -->
    <Dialog :open="removePropertyModalOpen" @update:open="(v) => { if (!v) closeRemovePropertyModal() }">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>{{ t('owners.detail.removeFromOwnerTitle', 'Remove property from owner') }}</DialogTitle>
          <DialogDescription>
            {{ t('owners.detail.removeFromOwnerDescription', 'Remove this property from the current owner? You can assign it to another owner later from the property or owner page.') }}
          </DialogDescription>
        </DialogHeader>
        <div v-if="propertyToRemove" class="py-2">
          <p class="text-sm font-medium text-slate-800">{{ propertyToRemove.title }}</p>
          <p v-if="propertyToRemove.property_code" class="text-xs text-slate-500 mt-0.5">{{ propertyToRemove.property_code }}</p>
        </div>
        <div class="flex justify-end gap-2 pt-4">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg text-sm font-medium transition-all duration-200 h-10 px-5 py-2.5 bg-white border-2 border-zinc-300 text-zinc-900 hover:bg-zinc-50 hover:border-primary-500/50 shadow-sm active:scale-95 disabled:pointer-events-none disabled:opacity-50"
            :disabled="isRemovingProperty"
            @click="closeRemovePropertyModal"
          >
            {{ t('common.buttons.cancel') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg text-sm font-medium transition-all duration-200 h-10 px-5 py-2.5 bg-red-600 text-white hover:bg-red-700 shadow-md hover:shadow-lg active:scale-95 disabled:pointer-events-none disabled:opacity-50"
            :disabled="isRemovingProperty"
            @click="confirmRemoveProperty"
          >
            {{ isRemovingProperty ? t('common.labels.loading', 'Removing...') : t('owners.detail.removeFromOwnerConfirm', 'Remove from owner') }}
          </button>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Full owner details modal (elevated permission) -->
    <Dialog :open="fullOwnerModalOpen" @update:open="fullOwnerModalOpen = $event">
      <DialogContent class="max-w-lg max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ t('owners.detail.fullDetails', 'Full owner details') }}</DialogTitle>
          <!-- <DialogDescription>
            {{ t('owners.detail.fullDetailsDescription', 'Unmasked data. Requires elevated permission.') }}
          </DialogDescription> -->
        </DialogHeader>
        <div v-if="isLoadingFullOwner" class="flex justify-center py-8">
          <div class="animate-spin rounded-full h-8 w-8 border-2 border-zinc-200 border-t-primary"></div>
        </div>
        <div v-else-if="fullOwnerData" class="space-y-4 text-sm">
          <div><span class="text-zinc-500 font-medium">{{ t('owners.detail.emailAddress') }}</span>: {{ fullOwnerData.email || '—' }}</div>
          <div><span class="text-zinc-500 font-medium">{{ t('owners.detail.phoneNumber') }}</span>: {{ fullOwnerData.phone || '—' }}</div>
          <div v-if="fullOwnerData.address" class="pt-2 border-t border-zinc-200">
            <span class="text-zinc-500 font-medium">{{ t('owners.detail.address', 'Address') }}</span>:
            {{
              [
                fullOwnerData.address.street,
                fullOwnerData.address.city,
                fullOwnerData.address.region,
                fullOwnerData.address.postal_code,
                resolveCountryLabel(fullOwnerData.address.country),
              ]
                .filter(Boolean)
                .join(', ') || '—'
            }}
          </div>
          <div v-if="fullOwnerData.tax_info" class="pt-2 border-t border-zinc-200">
            <span class="text-zinc-500 font-medium">{{ t('owners.detail.taxInfo', 'Tax') }}</span>: {{ fullOwnerData.tax_info.tax_id || '—' }} ({{ fullOwnerData.tax_info.tax_type || '—' }})
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Add bank account modal -->
    <Dialog :open="addBankAccountModalOpen" @update:open="(v) => { if (!v) closeAddBankAccountModal() }">
      <DialogContent class="max-w-lg max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ t('owners.detail.addBankAccount', 'Add bank account') }}</DialogTitle>
          <DialogDescription>
            {{ t('owners.detail.addBankAccountDescription', 'Add a bank or mobile money account for payouts to this owner.') }}
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 mt-2">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountHolderName') }}</label>
              <input
                v-model="newBankAccountData.account_holder_name"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.account_holder_name"
                :aria-invalid="!!bankAccountErrors.account_holder_name"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm"
                :class="bankAccountErrors.account_holder_name ? 'border-red-500' : 'border-slate-200'"
                @blur="bankAccountErrors.account_holder_name = validateBankAccountField('account_holder_name', newBankAccountData.account_holder_name)"
                @input="bankAccountErrors.account_holder_name = validateBankAccountField('account_holder_name', newBankAccountData.account_holder_name)"
              />
              <p v-if="bankAccountErrors.account_holder_name" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.account_holder_name }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.bankName') }}</label>
              <input
                v-model="newBankAccountData.bank_name"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.bank_name"
                :aria-invalid="!!bankAccountErrors.bank_name"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm"
                :class="bankAccountErrors.bank_name ? 'border-red-500' : 'border-slate-200'"
                @blur="bankAccountErrors.bank_name = validateBankAccountField('bank_name', newBankAccountData.bank_name)"
                @input="bankAccountErrors.bank_name = validateBankAccountField('bank_name', newBankAccountData.bank_name)"
              />
              <p v-if="bankAccountErrors.bank_name" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.bank_name }}</p>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountNumber') }}</label>
              <input
                v-model="newBankAccountData.account_number"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.account_number"
                :aria-invalid="!!bankAccountErrors.account_number"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                :class="bankAccountErrors.account_number ? 'border-red-500' : 'border-slate-200'"
                @blur="bankAccountErrors.account_number = validateBankAccountField('account_number', newBankAccountData.account_number)"
                @input="bankAccountErrors.account_number = validateBankAccountField('account_number', newBankAccountData.account_number)"
              />
              <p v-if="bankAccountErrors.account_number" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.account_number }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountType') }}</label>
              <select
                v-model="newBankAccountData.account_type"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm"
              >
                <option value="bank">{{ t('owners.onboarding.bankAccount.accountTypeBank') }}</option>
                <option value="mobile_money">{{ t('owners.onboarding.bankAccount.accountTypeMobileMoney') }}</option>
                <option value="cash">{{ t('owners.onboarding.bankAccount.accountTypeCash') }}</option>
                <option value="other">{{ t('owners.onboarding.bankAccount.accountTypeOther') }}</option>
              </select>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.iban') }}</label>
              <input
                v-model="newBankAccountData.iban"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.iban"
                :aria-invalid="!!bankAccountErrors.iban"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                :class="bankAccountErrors.iban ? 'border-red-500' : 'border-slate-200'"
                @blur="bankAccountErrors.iban = validateBankAccountField('iban', newBankAccountData.iban)"
                @input="bankAccountErrors.iban = validateBankAccountField('iban', newBankAccountData.iban)"
              />
              <p v-if="bankAccountErrors.iban" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.iban }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.currency') }}</label>
              <input
                v-model="newBankAccountData.currency"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.currency"
                :aria-invalid="!!bankAccountErrors.currency"
                placeholder="XOF"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm uppercase"
                :class="bankAccountErrors.currency ? 'border-red-500' : 'border-slate-200'"
                @input="
                  newBankAccountData.currency = (newBankAccountData.currency ?? '').replace(/[^A-Za-z]/g, '').slice(0, 3).toUpperCase();
                  bankAccountErrors.currency = validateBankAccountField('currency', newBankAccountData.currency)
                "
                @blur="bankAccountErrors.currency = validateBankAccountField('currency', newBankAccountData.currency)"
              />
              <p v-if="bankAccountErrors.currency" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.currency }}</p>
              <p v-else class="mt-1 text-xs text-slate-400">{{ t('owners.edit.bankAccountValidation.currencyHint', '3 letters, e.g. XOF, USD') }}</p>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.bankCode') }}</label>
              <input
                v-model="newBankAccountData.bank_code"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.bank_code"
                :aria-invalid="!!bankAccountErrors.bank_code"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                :class="bankAccountErrors.bank_code ? 'border-red-500' : 'border-slate-200'"
                @blur="bankAccountErrors.bank_code = validateBankAccountField('bank_code', newBankAccountData.bank_code)"
                @input="bankAccountErrors.bank_code = validateBankAccountField('bank_code', newBankAccountData.bank_code)"
              />
              <p v-if="bankAccountErrors.bank_code" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.bank_code }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.swift') }}</label>
              <input
                v-model="newBankAccountData.swift"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.swift"
                :aria-invalid="!!bankAccountErrors.swift"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                :class="bankAccountErrors.swift ? 'border-red-500' : 'border-slate-200'"
                @blur="bankAccountErrors.swift = validateBankAccountField('swift', newBankAccountData.swift)"
                @input="bankAccountErrors.swift = validateBankAccountField('swift', newBankAccountData.swift)"
              />
              <p v-if="bankAccountErrors.swift" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.swift }}</p>
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.notes') }}</label>
            <textarea
              v-model="newBankAccountData.notes"
              rows="2"
              :maxlength="BANK_ACCOUNT_LIMITS.notes"
              :aria-invalid="!!bankAccountErrors.notes"
              class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm resize-y"
              :class="bankAccountErrors.notes ? 'border-red-500' : 'border-slate-200'"
              @blur="bankAccountErrors.notes = validateBankAccountField('notes', newBankAccountData.notes)"
              @input="bankAccountErrors.notes = validateBankAccountField('notes', newBankAccountData.notes)"
            />
            <p v-if="bankAccountErrors.notes" class="mt-1 text-xs text-red-600">{{ bankAccountErrors.notes }}</p>
          </div>
          <div class="flex items-center gap-2 pt-2">
            <button
              type="button"
              :disabled="isAddingBank || !bankAccountFormValid"
              class="inline-flex items-center justify-center gap-2 h-10 px-5 py-2.5 rounded-lg text-sm font-medium bg-primary-700 text-white hover:bg-primary-700 shadow-md hover:shadow-lg active:scale-95 disabled:pointer-events-none disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 transition-all"
              @click="handleAddBankAccount"
            >
              <Icon v-if="isAddingBank" icon="mdi:loading" :size="14" class="animate-spin shrink-0" />
              {{ isAddingBank ? t('common.buttons.creating', 'Adding…') : t('owners.edit.saveBankAccount', 'Save bank account') }}
            </button>
            <button
              type="button"
              :disabled="isAddingBank"
              class="inline-flex items-center justify-center gap-2 h-10 px-5 py-2.5 rounded-lg text-sm font-medium bg-white border-2 border-zinc-300 text-zinc-900 hover:bg-zinc-50 hover:border-primary-500/50 shadow-sm disabled:pointer-events-none disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 transition-all"
              @click="closeAddBankAccountModal"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Edit bank account modal -->
    <Dialog :open="editBankAccountModalOpen" @update:open="(v) => { if (!v) closeEditBankAccountModal() }">
      <DialogContent class="max-w-lg max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ t('owners.edit.editBankAccount', 'Edit bank account') }}</DialogTitle>
          <DialogDescription>
            {{ t('owners.edit.editBankAccountDescription', 'Update account details. Leave sensitive fields blank to keep current values.') }}
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 mt-2">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountHolderName') }}</label>
              <input
                v-model="editBankAccountData.account_holder_name"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.account_holder_name"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm"
                :class="editBankAccountErrors.account_holder_name ? 'border-red-500' : 'border-slate-200'"
                @blur="editBankAccountErrors.account_holder_name = validateEditBankAccountField('account_holder_name', editBankAccountData.account_holder_name)"
                @input="editBankAccountErrors.account_holder_name = validateEditBankAccountField('account_holder_name', editBankAccountData.account_holder_name)"
              />
              <p v-if="editBankAccountErrors.account_holder_name" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.account_holder_name }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.bankName') }}</label>
              <input
                v-model="editBankAccountData.bank_name"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.bank_name"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm"
                :class="editBankAccountErrors.bank_name ? 'border-red-500' : 'border-slate-200'"
                @blur="editBankAccountErrors.bank_name = validateEditBankAccountField('bank_name', editBankAccountData.bank_name)"
                @input="editBankAccountErrors.bank_name = validateEditBankAccountField('bank_name', editBankAccountData.bank_name)"
              />
              <p v-if="editBankAccountErrors.bank_name" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.bank_name }}</p>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountNumber') }}</label>
              <input
                v-model="editBankAccountData.account_number"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.account_number"
                :placeholder="t('owners.edit.leaveBlankToKeep', 'Leave blank to keep current')"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                @blur="editBankAccountErrors.account_number = validateEditBankAccountField('account_number', editBankAccountData.account_number)"
                @input="editBankAccountErrors.account_number = validateEditBankAccountField('account_number', editBankAccountData.account_number)"
              />
              <p v-if="editBankAccountErrors.account_number" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.account_number }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.accountType') }}</label>
              <select
                v-model="editBankAccountData.account_type"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm"
              >
                <option value="bank">{{ t('owners.onboarding.bankAccount.accountTypeBank') }}</option>
                <option value="mobile_money">{{ t('owners.onboarding.bankAccount.accountTypeMobileMoney') }}</option>
                <option value="cash">{{ t('owners.onboarding.bankAccount.accountTypeCash') }}</option>
                <option value="other">{{ t('owners.onboarding.bankAccount.accountTypeOther') }}</option>
              </select>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.iban') }}</label>
              <input
                v-model="editBankAccountData.iban"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.iban"
                :placeholder="t('owners.edit.leaveBlankToKeep', 'Leave blank to keep current')"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                @blur="editBankAccountErrors.iban = validateEditBankAccountField('iban', editBankAccountData.iban)"
                @input="editBankAccountErrors.iban = validateEditBankAccountField('iban', editBankAccountData.iban)"
              />
              <p v-if="editBankAccountErrors.iban" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.iban }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.currency') }}</label>
              <input
                v-model="editBankAccountData.currency"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.currency"
                class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm uppercase"
                :class="editBankAccountErrors.currency ? 'border-red-500' : 'border-slate-200'"
                @input="
                  editBankAccountData.currency = (editBankAccountData.currency ?? '').replace(/[^A-Za-z]/g, '').slice(0, 3).toUpperCase();
                  editBankAccountErrors.currency = validateEditBankAccountField('currency', editBankAccountData.currency)
                "
                @blur="editBankAccountErrors.currency = validateEditBankAccountField('currency', editBankAccountData.currency)"
              />
              <p v-if="editBankAccountErrors.currency" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.currency }}</p>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.bankCode') }}</label>
              <input
                v-model="editBankAccountData.bank_code"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.bank_code"
                :placeholder="t('owners.edit.leaveBlankToKeep', 'Leave blank to keep current')"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                @blur="editBankAccountErrors.bank_code = validateEditBankAccountField('bank_code', editBankAccountData.bank_code)"
                @input="editBankAccountErrors.bank_code = validateEditBankAccountField('bank_code', editBankAccountData.bank_code)"
              />
              <p v-if="editBankAccountErrors.bank_code" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.bank_code }}</p>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.swift') }}</label>
              <input
                v-model="editBankAccountData.swift"
                type="text"
                :maxlength="BANK_ACCOUNT_LIMITS.swift"
                :placeholder="t('owners.edit.leaveBlankToKeep', 'Leave blank to keep current')"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm font-mono"
                @blur="editBankAccountErrors.swift = validateEditBankAccountField('swift', editBankAccountData.swift)"
                @input="editBankAccountErrors.swift = validateEditBankAccountField('swift', editBankAccountData.swift)"
              />
              <p v-if="editBankAccountErrors.swift" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.swift }}</p>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="editBankAccountData.is_primary" type="checkbox" class="rounded border-slate-300 text-primary focus:ring-primary/20" />
              <span class="text-sm text-slate-700">{{ t('owners.onboarding.bankAccount.isPrimary', 'Set as primary account') }}</span>
            </label>
          </div>
          <div>
            <label class="block text-xs font-semibold uppercase tracking-wider text-slate-500 mb-1.5">{{ t('owners.onboarding.bankAccount.notes') }}</label>
            <textarea
              v-model="editBankAccountData.notes"
              rows="2"
              :maxlength="BANK_ACCOUNT_LIMITS.notes"
              class="w-full px-4 py-2.5 border rounded-lg focus:ring-2 focus:ring-primary/20/20 focus:border-primary bg-white text-sm resize-y"
              :class="editBankAccountErrors.notes ? 'border-red-500' : 'border-slate-200'"
              @blur="editBankAccountErrors.notes = validateEditBankAccountField('notes', editBankAccountData.notes)"
              @input="editBankAccountErrors.notes = validateEditBankAccountField('notes', editBankAccountData.notes)"
            />
            <p v-if="editBankAccountErrors.notes" class="mt-1 text-xs text-red-600">{{ editBankAccountErrors.notes }}</p>
          </div>
          <div class="flex items-center gap-2 pt-2">
            <button
              type="button"
              :disabled="isUpdatingBank || !editBankAccountFormValid"
              class="inline-flex items-center justify-center gap-2 h-10 px-5 py-2.5 rounded-lg text-sm font-medium bg-primary-700 text-white hover:bg-primary-700 shadow-md hover:shadow-lg active:scale-95 disabled:pointer-events-none disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 transition-all"
              @click="handleUpdateBankAccount"
            >
              <Icon v-if="isUpdatingBank" icon="mdi:loading" :size="14" class="animate-spin shrink-0" />
              {{ isUpdatingBank ? t('common.buttons.creating', 'Saving…') : t('owners.edit.saveChanges', 'Save changes') }}
            </button>
            <button
              type="button"
              :disabled="isUpdatingBank"
              class="inline-flex items-center justify-center gap-2 h-10 px-5 py-2.5 rounded-lg text-sm font-medium bg-white border-2 border-zinc-300 text-zinc-900 hover:bg-zinc-50 hover:border-primary-500/50 shadow-sm disabled:pointer-events-none disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 transition-all"
              @click="closeEditBankAccountModal"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Delete bank account confirm -->
    <Dialog :open="deleteBankAccountModalOpen" @update:open="(v) => { if (!v) closeDeleteBankAccountConfirm() }">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>{{ t('owners.edit.deleteBankAccount', 'Remove bank account') }}</DialogTitle>
          <DialogDescription>
            <div>
              <p>{{ t('owners.edit.deleteBankConfirm', 'Remove this bank account? This cannot be undone.') }}</p>
              <p v-if="bankAccountToDelete" class="mt-2 font-medium text-slate-700">{{ bankAccountToDelete.bank_name }}</p>
              <p v-if="bankAccountToDelete?.account_holder_name" class="text-sm text-slate-500">{{ bankAccountToDelete.account_holder_name }}</p>
            </div>
          </DialogDescription>
        </DialogHeader>
        <div class="flex items-center justify-end gap-2 pt-4">
          <button
            type="button"
            :disabled="isDeletingBank"
            class="inline-flex items-center justify-center gap-2 h-10 px-5 py-2.5 rounded-lg text-sm font-medium bg-white border-2 border-zinc-300 text-zinc-900 hover:bg-zinc-50 hover:border-primary-500/50 shadow-sm disabled:pointer-events-none disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 transition-all"
            @click="closeDeleteBankAccountConfirm"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            :disabled="isDeletingBank"
            class="inline-flex items-center justify-center gap-2 h-10 px-5 py-2.5 rounded-lg text-sm font-medium bg-red-600 text-white hover:bg-red-700 shadow-sm disabled:pointer-events-none disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-red-500 focus-visible:ring-offset-2 transition-all"
            @click="handleDeleteBankAccount"
          >
            <Icon v-if="isDeletingBank" icon="mdi:loading" :size="14" class="animate-spin shrink-0" />
            {{ isDeletingBank ? t('common.buttons.creating', 'Removing…') : t('owners.edit.deleteBankAccount', 'Remove bank account') }}
          </button>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Full bank accounts modal (elevated permission) -->
    <Dialog :open="fullBankModalOpen" @update:open="fullBankModalOpen = $event">
      <DialogContent class="max-w-lg max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ t('owners.detail.fullBankAccounts', 'Full bank account numbers') }}</DialogTitle>
          <DialogDescription>
            {{ t('owners.detail.fullBankDescription', 'Unmasked account data. Requires elevated permission.') }}
          </DialogDescription>
        </DialogHeader>
        <div v-if="isLoadingBankFull" class="flex justify-center py-8">
          <div class="animate-spin rounded-full h-8 w-8 border-2 border-zinc-200 border-t-primary"></div>
        </div>
        <div v-else-if="bankAccountsFull.length" class="space-y-4">
          <div
            v-for="acc in bankAccountsFull"
            :key="acc.id"
            class="p-4 rounded-lg border border-zinc-200 bg-zinc-50"
          >
            <div class="font-medium text-zinc-900">{{ acc.bank_name }}</div>
            <div class="text-sm text-zinc-500 mt-1">{{ acc.account_holder_name }}</div>
            <div class="text-sm font-mono mt-2 break-all">{{ acc.account_number || acc.iban || '—' }}</div>
            <div v-if="acc.iban" class="text-xs text-zinc-500 mt-1">IBAN: {{ acc.iban }}</div>
          </div>
        </div>
        <div v-else class="text-sm text-zinc-500 py-4">{{ t('owners.detail.noBankAccounts', 'No bank accounts') }}</div>
      </DialogContent>
    </Dialog>

    <!-- Add / Edit Tax Account modal -->
    <Dialog :open="taxAccountModalOpen" @update:open="(v) => { if (!v) closeTaxAccountModal() }">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>
            {{ taxAccountModalMode === 'create' ? t('owners.detail.addTaxAccount', 'Add tax account') : t('owners.detail.editTaxAccount', 'Edit tax account') }}
          </DialogTitle>
          <DialogDescription>
            {{ taxAccountModalMode === 'create' ? t('owners.detail.addTaxAccountDescription', 'Register a tax account (NCC) for this owner. One account per jurisdiction (e.g. CI, SN).') : t('owners.detail.editTaxAccountDescription', 'Update jurisdiction, management type, or account number.') }}
          </DialogDescription>
        </DialogHeader>
        <form @submit.prevent="saveTaxAccount" class="space-y-4 mt-2">
          <div v-if="taxAccountModalMode === 'create' && existingTaxAccountJurisdictions.length" class="text-xs text-zinc-500">
            {{ t('owners.detail.taxAccountJurisdictionsHint', 'You already have accounts for:') }} {{ existingTaxAccountJurisdictions.join(', ') }}
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxJurisdiction', 'Jurisdiction') }}</label>
            <select
              v-model="taxAccountForm.jurisdiction_code"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
              required
            >
              <option v-for="opt in JURISDICTION_OPTIONS" :key="opt.code" :value="opt.code">{{ opt.name }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxAccountNumber', 'Account number (NCC)') }}</label>
            <input
              v-model="taxAccountForm.account_number"
              type="text"
              maxlength="50"
              :placeholder="taxAccountModalMode === 'edit' && editingTaxAccount?.has_account_number ? t('owners.detail.leaveBlankToKeep', 'Leave blank to keep current') : ''"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxManagementType', 'Management type') }}</label>
            <select
              v-model="taxAccountForm.current_management_type"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
            >
              <option value="agency">{{ t('owners.detail.managementType.agency', 'Agency') }}</option>
              <option value="self">{{ t('owners.detail.managementType.self', 'Self') }}</option>
              <option value="other">{{ t('owners.detail.managementType.other', 'Other') }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxRegistrationDate', 'Registration date') }}</label>
            <DatePicker v-model="taxAccountForm.registration_date" />
          </div>
          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              @click="closeTaxAccountModal"
              class="px-4 py-2 rounded-md text-sm font-medium border border-zinc-200 text-zinc-500 hover:bg-zinc-50 transition-colors"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="submit"
              :disabled="isSavingTaxAccount"
              class="px-4 py-2 rounded-md text-sm font-medium bg-primary text-white hover:bg-primary/90 disabled:opacity-50 transition-colors"
            >
              {{ isSavingTaxAccount ? t('common.labels.saving', 'Saving...') : (taxAccountModalMode === 'create' ? t('owners.detail.addTaxAccount', 'Add tax account') : t('common.buttons.save', 'Save')) }}
            </button>
          </div>
        </form>
      </DialogContent>
    </Dialog>

    <!-- Add Tax Assessment modal -->
    <Dialog :open="assessmentModalOpen" @update:open="(v) => { if (!v) closeAssessmentModal() }">
      <DialogContent class="max-w-lg max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ t('owners.detail.addAssessment', 'Add assessment') }}</DialogTitle>
          <DialogDescription>
            {{ t('owners.detail.addAssessmentDescriptionProperty', 'Create a property tax assessment for this owner. Select a property, then enter assessment details. The backend will use the property’s tax account when available.') }}
          </DialogDescription>
        </DialogHeader>
        <form @submit.prevent="saveAssessment" class="space-y-4 mt-2">
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.property', 'Property') }}</label>
            <select
              v-model="assessmentForm.property_id"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
              :disabled="isLoadingOwnerPropertiesForAssessment"
              required
            >
              <option value="">{{ t('owners.detail.selectProperty', 'Select property') }}</option>
              <option v-for="p in ownerPropertiesForAssessment" :key="p.id" :value="p.id">
                {{ p.title || p.address || p.id }}
              </option>
            </select>
            <p v-if="isLoadingOwnerPropertiesForAssessment" class="text-xs text-zinc-500 mt-1">{{ t('common.loading', 'Loading...') }}</p>
          </div>
          <div v-if="!isLoadingOwnerPropertiesForAssessment && !ownerPropertiesForAssessment.length" class="p-3 rounded-lg bg-slate-50 border border-slate-200 text-sm text-slate-700">
            {{ t('owners.detail.addAssessmentNoProperties', 'No properties linked to this owner. Add a property first.') }}
          </div>
          <div v-else-if="assessmentForm.property_id && !selectedPropertyHasTaxEnabled" class="p-3 rounded-lg bg-amber-50 border border-amber-200 text-sm text-amber-800">
            {{ t('owners.detail.taxMustBeEnabledForProperty', 'Tax must be enabled for this property first.') }}
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.assessmentNumber', 'Assessment number') }}</label>
              <input
                v-model="assessmentForm.assessment_number"
                type="text"
                maxlength="100"
                placeholder="e.g. ASS-2025-001"
                class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
                required
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxYear', 'Tax year') }}</label>
              <input
                v-model.number="assessmentForm.tax_year"
                type="number"
                min="2020"
                max="2050"
                class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
                required
              />
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxPeriod', 'Tax period') }}</label>
            <select
              v-model="assessmentForm.tax_period"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
            >
              <option v-for="opt in TAX_PERIOD_OPTIONS" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
            </select>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.assessedValue', 'Assessed value') }}</label>
              <input
                v-model.number="assessmentForm.assessed_value_amount"
                type="number"
                min="0"
                step="1"
                class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
                required
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxRate', 'Tax rate (0–1)') }}</label>
              <input
                v-model.number="assessmentForm.tax_rate"
                type="number"
                min="0"
                max="1"
                step="0.01"
                placeholder="0.1"
                class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
                required
              />
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.taxAuthority', 'Tax authority') }}</label>
            <input
              v-model="assessmentForm.tax_authority"
              type="text"
              maxlength="255"
              placeholder="e.g. Centre des Impôts"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
            />
          </div>
          <div class="grid grid-cols-3 gap-3">
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.assessmentDate', 'Assessment date') }}</label>
              <DatePicker v-model="assessmentForm.assessment_date" required />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.issuedDate', 'Issued date') }}</label>
              <DatePicker v-model="assessmentForm.issued_date" required />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.dueDateLabel', 'Due date') }}</label>
              <DatePicker v-model="assessmentForm.due_date" required />
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('owners.detail.notes', 'Notes') }}</label>
            <textarea
              v-model="assessmentForm.notes"
              rows="2"
              class="w-full rounded-md border border-zinc-200 px-3 py-2 text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
            />
          </div>
          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              @click="closeAssessmentModal"
              class="px-4 py-2 rounded-md text-sm font-medium border border-zinc-200 text-zinc-500 hover:bg-zinc-50 transition-colors"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="submit"
              :disabled="isSavingAssessment || !selectedPropertyHasTaxEnabled"
              class="px-4 py-2 rounded-md text-sm font-medium bg-primary text-white hover:bg-primary/90 disabled:opacity-50 transition-colors"
            >
              {{ isSavingAssessment ? t('common.labels.saving', 'Saving...') : t('owners.detail.addAssessment', 'Add assessment') }}
            </button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>

<style scoped></style>

