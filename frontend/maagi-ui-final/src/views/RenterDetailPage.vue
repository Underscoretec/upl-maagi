<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import Icon from '@/components/ui/Icon.vue'
import { renterApi, type RenterIdentityMasked, type RenterIdentityFull, type UpdateRenterIdentityRequest } from '@/services/renterApi'
import { leaseApi, getLeaseDisplayLabel, type Lease } from '@/services/leaseApi'
import { invoiceApi } from '@/services/invoiceApi'
import { useRolePermissions, DOMAINS } from '@/composables/useRolePermissions'
import type { Renter, RentalHistoryEntry } from '@/types/renter'
import type { Property } from '@/types/property'
import type { RentalInvoice } from '@/types/invoice'
import PageHeader from '@/components/ui/PageHeader.vue'
import GenerateRenterInvoiceModal from '@/components/invoices/GenerateRenterInvoiceModal.vue'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'
import DatePicker from '@/components/ui/DatePicker.vue'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const { can } = useRolePermissions()
const canAccessRentersFull = computed(() => can('renters:*') || can('renters:write'))
const canAddDocument = computed(() => true)
// Financial gate removed (issue #477) — trust backend access control.
const canGenerateInvoice = computed(() => true)

const renter = ref<Renter | null>(null)
const leases = ref<Lease[]>([])
const renterInvoices = ref<RentalInvoice[]>([])
const isLoading = ref(true)
const isLoadingLeases = ref(false)
const isLoadingInvoices = ref(false)

// Invoice filters & pagination
const invoiceStatusFilter = ref<string>('')
const invoicePage = ref(1)
const invoicePageSize = 10
const invoiceTotal = ref(0)
const invoiceTotalPages = computed(() => Math.max(1, Math.ceil(invoiceTotal.value / invoicePageSize)))

// Lease filter (client-side)
const leaseStatusFilter = ref<string>('')
const filteredLeases = computed(() => {
  if (!leaseStatusFilter.value) return leases.value
  return leases.value.filter((l) => l.status === leaseStatusFilter.value)
})

const identityMasked = ref<RenterIdentityMasked | null>(null)
const identityFull = ref<RenterIdentityFull | null>(null)
const isLoadingIdentity = ref(false)
const isLoadingFull = ref(false)
const showFullIdentityModal = ref(false)
const showRejectModal = ref(false)
const rejectReason = ref('')
const isSubmittingReject = ref(false)
const isSubmittingVerify = ref(false)
const showEditIdentityModal = ref(false)
const isSubmittingEditIdentity = ref(false)
const editIdentityForm = ref<UpdateRenterIdentityRequest>({
  id_type: '',
  passport_number: '',
  national_id: '',
  id_expiry_date: '',
  id_issue_date: '',
  id_issuing_country: '',
})
const showRejectProfileModal = ref(false)
const rejectProfileReason = ref('')
const isSubmittingRejectProfile = ref(false)

const showAddDocumentModal = ref(false)
const addDocumentType = ref('identity')
const addDocumentUrl = ref('')
const isSubmittingDocument = ref(false)

const showAddRentalHistoryModal = ref(false)
const showHistoryDetailModal = ref(false)
const selectedHistoryEntry = ref<RentalHistoryEntry | null>(null)
const showActionsDropdown = ref(false)
const actionsDropdownRef = ref<HTMLElement | null>(null)

interface RenterActionItem {
  id: string
  label: string
  icon: string
  onClick: () => void
  disabled?: boolean
  variant?: 'default' | 'destructive' | 'warning'
}

const renterActions = computed((): RenterActionItem[] => {
  const actions: RenterActionItem[] = []
  actions.push({
    id: 'generate-invoice',
    label: t('renters.documents.generateInvoice', 'Invoice'),
    icon: 'mdi:receipt',
    onClick: () => runRenterAction(() => navigateToGenerate('invoice')),
  })
  actions.push({
    id: 'generate-termination',
    label: t('renters.documents.generateTerminationNotice', 'Termination Notice'),
    icon: 'mdi:file-document-outline',
    onClick: () => runRenterAction(() => navigateToGenerate('termination')),
  })
  actions.push({
    id: 'generate-renewal',
    label: t('renters.documents.generateRenewalOffer', 'Renewal Offer'),
    icon: 'mdi:file-document-edit-outline',
    onClick: () => runRenterAction(() => navigateToGenerate('renewal')),
  })
  if (showSendInvitation.value) {
    const invitationLabel = !canSendInvitation.value
      ? t('renters.detail.sendPortalInvitationEmailRequired', 'Send portal invitation (add email in Edit)')
      : isSendingInvitation.value
        ? t('common.labels.loading', 'Sending...')
        : isInvitationResend.value
          ? t('renters.detail.resendPortalInvitation', 'Resend portal invitation')
          : t('renters.detail.sendPortalInvitation', 'Send portal invitation')
    actions.push({
      id: 'send-invitation',
      label: invitationLabel,
      icon: 'mdi:email-outline',
      onClick: () => runRenterAction(sendRenterInvitation),
      disabled: isSendingInvitation.value || !canSendInvitation.value,
    })
  }
  if (showCancelInvitation.value) {
    actions.push({
      id: 'cancel-invitation',
      label: isCancellingInvitation.value ? t('common.labels.loading', 'Cancelling...') : t('renters.detail.cancelPortalInvitation', 'Cancel invitation'),
      icon: 'mdi:email-off-outline',
      onClick: () => runRenterAction(cancelRenterInvitation),
      disabled: isCancellingInvitation.value,
      variant: 'warning',
    })
  }
  actions.push({
    id: 'edit',
    label: t('renters.editRenter', 'Edit Renter'),
    icon: 'mdi:pencil',
    onClick: () => runRenterAction(handleEdit),
  })
  actions.push({
    id: 'delete',
    label: t('renters.deleteRenter', 'Delete Renter'),
    icon: 'mdi:trash-can-outline',
    onClick: () => runRenterAction(handleDelete),
    variant: 'destructive',
  })
  return actions
})

function runRenterAction(fn: () => void) {
  showActionsDropdown.value = false
  fn()
}
const showGenerateInvoiceModal = ref(false)
const addHistoryForm = ref({
  property_address: '',
  landlord_name: '',
  landlord_contact: '',
  start_date: '',
  end_date: '',
  monthly_rent: '',
  currency: 'XOF',
  reason_for_leaving: '',
  can_contact: false,
})
const isSubmittingHistory = ref(false)

const documentTypeOptions = computed(() => [
  { value: 'identity', label: t('renters.documentTypes.identity', 'Identity document') },
  { value: 'income_proof', label: t('renters.documentTypes.income_proof', 'Income proof') },
  { value: 'employment_letter', label: t('renters.documentTypes.employment_letter', 'Employment letter') },
  { value: 'bank_statement', label: t('renters.documentTypes.bank_statement', 'Bank statement') },
  { value: 'rental_history', label: t('renters.documentTypes.rental_history', 'Rental history') },
  { value: 'other', label: t('renters.documentTypes.other', 'Other') },
])

const renterId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('renters.title', 'Renter Management'), path: '/renter-management' },
  { label: renter.value ? `${renter.value?.first_name || ''} ${renter.value?.last_name || ''}` : t('renters.detail.title', 'Renter Details') },
])

const getRenterInitials = () => {
  if (!renter.value) return 'R'
  const firstName = renter.value?.first_name?.trim() || ''
  const lastName = renter.value?.last_name?.trim() || ''
  if (firstName && lastName) {
    return `${firstName[0]}${lastName[0]}`.toUpperCase()
  }
  if (firstName) {
    return firstName[0]?.toUpperCase() || 'R'
  }
  if (lastName) {
    return lastName[0]?.toUpperCase() || 'R'
  }
  return 'R'
}

onMounted(async () => {
  await fetchRenter()
  document.addEventListener('click', handleActionsDropdownClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleActionsDropdownClickOutside)
})

const fetchRenter = async () => {
  isLoading.value = true
  try {
    renter.value = await renterApi.getRenterById(renterId.value)
    // Fetch leases for this renter
    if (renter.value?.id) {
      await fetchLeases()
      await fetchRenterInvoices()
      await fetchRenterIdentity()
    }
  } catch (error) {
    console.error('Failed to fetch renter:', error)
  } finally {
    isLoading.value = false
  }
}

const fetchRenterIdentity = async () => {
  if (!renter.value?.id) return
  isLoadingIdentity.value = true
  try {
    identityMasked.value = await renterApi.getRenterIdentity(renter.value.id)
  } catch (error) {
    console.error('Failed to fetch renter identity:', error)
    identityMasked.value = null
  } finally {
    isLoadingIdentity.value = false
  }
}

const fetchLeases = async () => {
  if (!renter.value?.id) {
    return
  }
  isLoadingLeases.value = true
  try {
    leases.value = await leaseApi.getLeasesForRenterIncludingAsParty(renter.value.id)
  } catch (error) {
    console.error('Failed to fetch leases:', error)
  } finally {
    isLoadingLeases.value = false
  }
}

const fetchRenterInvoices = async () => {
  if (!renter.value?.id) {
    return
  }

  isLoadingInvoices.value = true
  try {
    // Build property lookup by lease_id from the already-fetched leases
    const propByLeaseId = new Map<string, { title: string; code: string; propertyId: string }>()
    for (const lease of leases.value) {
      const title = lease.property?.title || lease.property_name || ''
      const code = lease.property_code || ''
      propByLeaseId.set(lease.id, { title, code, propertyId: lease.property_id })
    }

    // Fetch invoices per-lease so we can tag each invoice with its lease's property info
    const page = invoicePage.value
    const pageSize = invoicePageSize
    const status = invoiceStatusFilter.value || undefined

    if (leases.value.length === 0) {
      renterInvoices.value = []
      invoiceTotal.value = 0
      return
    }

    const perLeaseResults = await Promise.all(
      leases.value.map(async (lease) => {
        const resp = await invoiceApi.getInvoices({
          lease_id: lease.id,
          ...(status && { status }),
        } as any)
        return { leaseId: lease.id, invoices: resp.data.invoices ?? [] }
      }),
    )

    // Merge all invoices and enrich with property info
    const allInvoices: typeof renterInvoices.value = []
    for (const { leaseId, invoices } of perLeaseResults) {
      const prop = propByLeaseId.get(leaseId)
      for (const inv of invoices) {
        if (prop && (!inv.property_title || inv.property_title === 'N/A')) {
          inv.property_title = prop.title
          inv.property_code = prop.code
          if (!inv.property_id) inv.property_id = prop.propertyId
        }
        allInvoices.push(inv)
      }
    }

    // Sort by date descending
    allInvoices.sort((a, b) => new Date(b.generated_at || b.invoice_date).getTime() - new Date(a.generated_at || a.invoice_date).getTime())

    // Client-side pagination over the merged set
    const total = allInvoices.length
    const start = (page - 1) * pageSize
    renterInvoices.value = allInvoices.slice(start, start + pageSize)
    invoiceTotal.value = total
  } catch (error) {
    console.error('Failed to fetch renter invoices:', error)
  } finally {
    isLoadingInvoices.value = false
  }
}

const onInvoiceStatusChange = (status: string) => {
  invoiceStatusFilter.value = status
  invoicePage.value = 1
  fetchRenterInvoices()
}
const goToInvoicePage = (page: number) => {
  if (page < 1 || page > invoiceTotalPages.value) return
  invoicePage.value = page
  fetchRenterInvoices()
}

const handleViewInvoiceDocument = (invoiceId: string) => {
  router.push(`/documents/${invoiceId}`)
}

const openFullIdentity = async () => {
  if (!renterId.value) return
  isLoadingFull.value = true
  identityFull.value = null
  showFullIdentityModal.value = true
  try {
    identityFull.value = await renterApi.getRenterIdentityFull(renterId.value)
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } }; message?: string }
    toast.error({
      key: 'renters.identity.fullAccessError',
      fallback: err?.response?.status === 403
        ? 'You do not have permission to view full identity data.'
        : err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.loadIdentityFailed', 'Failed to load full identity'),
    }, { timeout: 5000 })
    showFullIdentityModal.value = false
  } finally {
    isLoadingFull.value = false
  }
}

const closeFullIdentityModal = () => {
  showFullIdentityModal.value = false
  identityFull.value = null
}

/** Display identity for main section: use masked API when present, else fallback from renter so we show at least verification status */
const displayIdentity = computed<RenterIdentityMasked | null>(() => {
  if (identityMasked.value) return identityMasked.value
  const r = renter.value
  const status = r?.id_verification_status ?? r?.verification_status
  if (status) return { id_verification_status: status } as RenterIdentityMasked
  return null
})

const canVerifyOrRejectIdentity = computed(() => {
  const status = identityMasked.value?.id_verification_status ?? renter.value?.id_verification_status ?? renter.value?.verification_status
  return status === 'pending' || status === 'rejected' || status === 'expired'
})

const handleVerifyIdentity = async () => {
  if (!renterId.value) return
  const confirmed = await customConfirm(
    t('renters.identity.verifyConfirm', 'Mark this identity document as verified?'),
    {
      title: t('renters.identity.verifyTitle', 'Verify Identity'),
      type: 'default',
      confirmText: t('common.buttons.verify', 'Verify'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    },
  )
  if (!confirmed) return
  isSubmittingVerify.value = true
  try {
    identityMasked.value = await renterApi.verifyRenterIdentity(renterId.value)
    await fetchRenter()
    toast.success({ key: 'renters.identity.verified', fallback: 'Identity verified successfully' }, { timeout: 3000 })
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error({
      key: 'renters.identity.verifyFailed',
      fallback: err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.verifyIdentityFailed', 'Failed to verify identity'),
    }, { timeout: 5000 })
  } finally {
    isSubmittingVerify.value = false
  }
}

const openRejectModal = () => {
  rejectReason.value = ''
  showRejectModal.value = true
}

const closeRejectModal = () => {
  showRejectModal.value = false
  rejectReason.value = ''
}

const openEditIdentityModal = () => {
  const full = identityFull.value
  const masked = identityMasked.value
  editIdentityForm.value = {
    id_type: full?.id_type ?? masked?.id_type ?? '',
    passport_number: full?.passport_number ?? '',
    national_id: full?.national_id ?? '',
    id_expiry_date: full?.id_expiry_date ?? masked?.id_expiry_date ?? '',
    id_issue_date: full?.id_issue_date ?? '',
    id_issuing_country: full?.id_issuing_country ?? masked?.id_issuing_country ?? '',
  }
  showEditIdentityModal.value = true
}

const closeEditIdentityModal = () => {
  showEditIdentityModal.value = false
}

/** Normalize date from HTML input (YYYY-MM-DD) to RFC3339 for backend time.Time parsing */
const toRFC3339Date = (dateStr: string | undefined): string | undefined => {
  if (!dateStr?.trim()) return undefined
  const s = dateStr.trim()
  if (/^\d{4}-\d{2}-\d{2}$/.test(s)) return `${s}T00:00:00Z`
  return s
}

const submitEditIdentity = async () => {
  if (!renterId.value) return
  const countryRaw = editIdentityForm.value.id_issuing_country?.trim()
  if (countryRaw && countryRaw.length > 3) {
    toast.error({
      key: 'renters.identity.countryMaxLength',
      fallback: 'Issuing country must be a 3-letter ISO code (e.g. USA, CIV).',
    }, { timeout: 5000 })
    return
  }
  isSubmittingEditIdentity.value = true
  try {
    const payload: UpdateRenterIdentityRequest = {}
    if (editIdentityForm.value.id_type?.trim()) payload.id_type = editIdentityForm.value.id_type.trim()
    if (editIdentityForm.value.passport_number?.trim()) payload.passport_number = editIdentityForm.value.passport_number.trim()
    if (editIdentityForm.value.national_id?.trim()) payload.national_id = editIdentityForm.value.national_id.trim()
    const expiry = toRFC3339Date(editIdentityForm.value.id_expiry_date)
    if (expiry) payload.id_expiry_date = expiry
    const issue = toRFC3339Date(editIdentityForm.value.id_issue_date)
    if (issue) payload.id_issue_date = issue
    if (countryRaw) payload.id_issuing_country = countryRaw.slice(0, 3).toUpperCase()
    identityMasked.value = await renterApi.updateRenterIdentity(renterId.value, payload)
    await fetchRenter()
    closeEditIdentityModal()
    toast.success({ key: 'renters.identity.updated', fallback: 'Identity updated successfully' }, { timeout: 3000 })
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error({
      key: 'renters.identity.updateFailed',
      fallback: err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.updateIdentityFailed', 'Failed to update identity'),
    }, { timeout: 5000 })
  } finally {
    isSubmittingEditIdentity.value = false
  }
}

const submitRejectIdentity = async () => {
  const reason = rejectReason.value?.trim()
  if (!reason) {
    toast.error({ key: 'renters.identity.reasonRequired', fallback: 'Rejection reason is required.' }, { timeout: 3000 })
    return
  }
  if (!renterId.value) return
  isSubmittingReject.value = true
  try {
    identityMasked.value = await renterApi.rejectRenterIdentity(renterId.value, { reason })
    await fetchRenter()
    closeRejectModal()
    toast.success({ key: 'renters.identity.rejected', fallback: 'Identity rejected.' }, { timeout: 3000 })
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error({
      key: 'renters.identity.rejectFailed',
      fallback: err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.rejectIdentityFailed', 'Failed to reject identity'),
    }, { timeout: 5000 })
  } finally {
    isSubmittingReject.value = false
  }
}

const openRejectProfileModal = () => {
  rejectProfileReason.value = ''
  showRejectProfileModal.value = true
}

const closeRejectProfileModal = () => {
  showRejectProfileModal.value = false
  rejectProfileReason.value = ''
}

const submitRejectProfile = async () => {
  const reason = rejectProfileReason.value?.trim()
  if (!reason) {
    toast.error({ key: 'renters.profile.rejectReasonRequired', fallback: 'Rejection reason is required.' }, { timeout: 3000 })
    return
  }
  if (!renterId.value) return
  isSubmittingRejectProfile.value = true
  try {
    await renterApi.rejectRenterProfile(renterId.value, reason)
    await fetchRenter()
    closeRejectProfileModal()
    toast.success({ key: 'renters.profile.rejected', fallback: 'Renter profile rejected.' }, { timeout: 3000 })
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error({
      key: 'renters.profile.rejectFailed',
      fallback: err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.rejectProfileFailed', 'Failed to reject profile'),
    }, { timeout: 5000 })
  } finally {
    isSubmittingRejectProfile.value = false
  }
}

const canRejectProfile = computed(() => renter.value?.verification_status === 'pending')
const canVerifyProfile = computed(() => renter.value?.verification_status === 'pending')
const isVerifyingProfile = ref(false)

const verifyRenterProfile = async () => {
  if (!renterId.value) return
  isVerifyingProfile.value = true
  try {
    await renterApi.verifyRenter(renterId.value)
    await fetchRenter()
    toast.success({ key: 'renters.messages.verifySuccess', fallback: 'Renter verified successfully.' }, { timeout: 3000 })
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string; details?: string }; status?: number }; message?: string }
    const msg = err?.response?.data?.details || err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.verifyRenterFailed', 'Failed to verify renter')
    toast.error(msg, { timeout: 6000 })
  } finally {
    isVerifyingProfile.value = false
  }
}

const handleCreateLease = () => {
  router.push({
    path: '/lease-management/create',
    query: { renter_id: renter.value?.id },
  })
}


const handleBack = () => {
  router.push('/renter-management')
}

const handleEdit = () => {
  router.push(`/renter-management/${renterId.value}/edit`)
}

const handleDelete = async () => {
  const confirmed = await customConfirm(
    t('renters.messages.deleteConfirm', 'Are you sure you want to delete this renter?'),
    {
      title: t('renters.messages.deleteTitle', 'Delete Renter'),
      type: 'danger',
      confirmText: t('common.buttons.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (confirmed) {
    try {
      await renterApi.deleteRenter(renterId.value)
      router.push('/renter-management')
    } catch (error) {
      console.error('Failed to delete renter:', error)
    }
  }
}

function handleActionsDropdownClickOutside(event: MouseEvent) {
  if (actionsDropdownRef.value && !actionsDropdownRef.value.contains(event.target as Node)) {
    showActionsDropdown.value = false
  }
}

function navigateToGenerate(type: 'invoice' | 'termination' | 'renewal') {
  showActionsDropdown.value = false
  const query: Record<string, string> = { renterId: renterId.value }
  if (leases.value.length === 1 && leases.value[0]?.id) {
    query.leaseId = leases.value[0].id
  }
  const path =
    type === 'invoice'
      ? '/documents/generate/invoice'
      : type === 'termination'
        ? '/documents/generate/termination'
        : '/documents/generate/renewal'
  router.push({ path, query })
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    active: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    inactive: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300',
    pending: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    former: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300',
    suspended: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
    blacklisted: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-300',
  }
  return statusMap[status.toLowerCase()] || 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300'
}

const getLeaseStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    active: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    draft: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300',
    pending: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    expired: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
    terminated: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-300',
    cancelled: 'bg-zinc-100 text-zinc-600 dark:bg-zinc-900 dark:text-zinc-400',
  }
  return statusMap[status.toLowerCase()] || 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300'
}

const hasLinkedUser = computed(() => {
  const r = renter.value
  return r?.has_linked_user ?? !!(r as { user_id?: string } | undefined)?.user_id
})

// After sending invitation via team-invitation API, renter.invitation_status is not updated by backend; show Pending optimistically.
const invitationJustSent = ref(false)

const getInvitationStatusLabel = () => {
  if (invitationJustSent.value) return t('renters.invitationStatus.pending', 'Pending')
  const status = (renter.value?.invitation_status ?? 'none').toLowerCase()
  if (status === 'pending') return t('renters.invitationStatus.pending', 'Pending')
  if (status === 'accepted') return t('renters.invitationStatus.accepted', 'Accepted')
  if (status === 'expired') return t('renters.invitationStatus.expired', 'Expired')
  if (status === 'cancelled') return t('renters.invitationStatus.cancelled', 'Cancelled')
  return t('renters.invitationStatus.none', 'Not sent')
}

const getInvitationStatusBadgeClass = () => {
  if (invitationJustSent.value) return 'bg-amber-100 text-amber-700 border-amber-500/30'
  const status = (renter.value?.invitation_status ?? 'none').toLowerCase()
  if (status === 'accepted') return 'bg-zinc-50 text-primary border-primary/20'
  if (status === 'pending') return 'bg-amber-100 text-amber-700 border-amber-500/30'
  if (status === 'expired' || status === 'cancelled') return 'bg-red-50 text-red-600 border-red-600/20'
  return 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

// Always show Send/Resend portal invitation so the action is visible (resend when pending/expired/accepted).
const showSendInvitation = computed(() => true)
const canSendInvitation = computed(() => Boolean(renter.value?.email?.trim()))

const showCancelInvitation = computed(() => {
  const status = (renter.value?.invitation_status ?? 'none').toLowerCase()
  return status === 'pending' || invitationJustSent.value
})

// Resend when already sent (pending, expired) or already accepted (send again).
const isInvitationResend = computed(() => {
  if (invitationJustSent.value) return true
  const status = (renter.value?.invitation_status ?? 'none').toLowerCase()
  return status === 'pending' || status === 'expired' || status === 'accepted'
})

const isSendingInvitation = ref(false)
const isCancellingInvitation = ref(false)
const sendRenterInvitation = async () => {
  if (!renterId.value || !renter.value?.email?.trim()) {
    toast.error(t('renters.invitationNoEmail', 'Renter has no email. Add an email to send an invitation.'), { timeout: 4000 })
    return
  }
  isSendingInvitation.value = true
  try {
    if (isInvitationResend.value) {
      try {
        await renterApi.resendRenterInvitation(renterId.value, renter.value.email)
        toast.success(t('renters.invitationResent', 'Invitation resent successfully'), { timeout: 3000 })
      } catch {
        // No pending invitation found — fall back to sending a new one
        await renterApi.sendRenterInvitation(renterId.value, renter.value.email)
        invitationJustSent.value = true
        toast.success({ key: 'renters.detail.sendPortalInvitation', fallback: 'Invitation sent successfully' }, { timeout: 3000 })
      }
    } else {
      await renterApi.sendRenterInvitation(renterId.value, renter.value.email)
      invitationJustSent.value = true
      toast.success({ key: 'renters.detail.sendPortalInvitation', fallback: 'Invitation sent successfully' }, { timeout: 3000 })
    }
    await fetchRenter()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } }; message?: string }
    const msg = err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.errors.sendInvitationFailed', 'Failed to send invitation')
    if (err?.response?.status === 404) {
      toast.warning({ key: 'renters.invitationNotConfigured', fallback: 'Team invitation endpoint is not available. Contact your administrator.' }, { timeout: 5000 })
    } else {
      toast.error({ key: 'renters.invitationSendFailed', fallback: msg }, { timeout: 5000 })
    }
  } finally {
    isSendingInvitation.value = false
  }
}
const cancelRenterInvitation = async () => {
  if (!renterId.value) return
  isCancellingInvitation.value = true
  try {
    await renterApi.cancelRenterInvitation(renterId.value)
    await fetchRenter()
    toast.success(t('renters.invitationCancelled', 'Invitation cancelled'), { timeout: 3000 })
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } }; message?: string }
    toast.error(err?.response?.data?.details || err?.response?.data?.message || (error as Error)?.message || t('renters.errors.cancelInvitationFailed', 'Failed to cancel invitation'), { timeout: 5000 })
  } finally {
    isCancellingInvitation.value = false
  }
}

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  const c = currency || 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (c === 'XOF' || c === 'XAF') ? `${f} FCFA` : `${f} ${c}`
}

/**
 * Render the rent amount shown in the invoices table. We intentionally do
 * NOT use invoice.total_amount here — the backend occasionally returns an
 * inflated value. Instead resolve the matching lease by lease_id and show
 * its monthly_rent, which is authoritative. Returns em-dash when no lease
 * match is available so we never display a misleading number.
 */
const invoiceRentDisplay = (invoice: RentalInvoice): string => {
  const leaseId = (invoice as { lease_id?: string }).lease_id
  if (!leaseId) return '—'
  const lease = leases.value.find((l) => l.id === leaseId)
  const rent = lease?.monthly_rent
  if (!rent || typeof rent.amount !== 'number') return '—'
  return formatCurrency(rent.amount, rent.currency)
}

const renterIdShort = computed(() => renter.value?.id?.slice(-8) ?? '')
const copyRenterId = async () => {
  if (!renter.value?.id) return
  try {
    await navigator.clipboard.writeText(renter.value.id)
    toast.success(t('renters.detail.idCopied', 'Renter ID copied to clipboard'))
  } catch {
    toast.error(t('renters.detail.copyFailed', 'Failed to copy'))
  }
}

const formatPropertyAddress = (property: Property) => {
  const parts = [property.neighborhood, property.city, property.country].filter(Boolean)
  return parts.join(', ')
}

/** Secondary line for lease card: address when available, else Unit X or property code, else — */
const leaseLocationLine = (lease: Lease): string => {
  const prop = lease.property as Property | undefined
  if (prop && (prop.neighborhood || prop.city || prop.country || (prop as { address?: { street?: string } }).address?.street)) {
    return formatPropertyAddress(prop)
  }
  if (lease.unit_number && String(lease.unit_number).trim()) {
    return `${t('leases.table.unit', 'Unit')} ${String(lease.unit_number).trim()}`
  }
  if (lease.property_code && String(lease.property_code).trim()) {
    return String(lease.property_code).trim()
  }
  if (lease.property_name && String(lease.property_name).trim()) {
    return String(lease.property_name).trim()
  }
  return '—'
}

const openAddDocumentModal = () => {
  addDocumentType.value = 'identity'
  addDocumentUrl.value = ''
  showAddDocumentModal.value = true
}

const submitAddDocument = async () => {
  if (!renterId.value || !addDocumentUrl.value.trim()) {
    toast.error(t('renters.documents.urlRequired', 'Document URL is required'))
    return
  }
  isSubmittingDocument.value = true
  try {
    await renterApi.addRenterDocument(renterId.value, {
      document_type: addDocumentType.value,
      document_url: addDocumentUrl.value.trim(),
    })
    toast.success(t('renters.documents.added', 'Document added'))
    showAddDocumentModal.value = false
    await fetchRenter()
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error(err?.response?.data?.details ?? err?.response?.data?.message ?? err?.message ?? t('renters.documents.addFailed', 'Failed to add document'))
  } finally {
    isSubmittingDocument.value = false
  }
}

const openHistoryDetailModal = (entry: RentalHistoryEntry) => {
  selectedHistoryEntry.value = entry
  showHistoryDetailModal.value = true
}
const closeHistoryDetailModal = () => {
  showHistoryDetailModal.value = false
  selectedHistoryEntry.value = null
}

const openAddRentalHistoryModal = () => {
  addHistoryForm.value = {
    property_address: '',
    landlord_name: '',
    landlord_contact: '',
    start_date: '',
    end_date: '',
    monthly_rent: '',
    currency: 'XOF',
    reason_for_leaving: '',
    can_contact: false,
  }
  showAddRentalHistoryModal.value = true
}

const submitAddRentalHistory = async () => {
  const f = addHistoryForm.value
  if (!renterId.value || !f.property_address.trim() || !f.landlord_name.trim() || !f.landlord_contact.trim() || !f.start_date || !f.end_date || !f.reason_for_leaving.trim()) {
    toast.error(t('renters.rentalHistory.requiredFields', 'Please fill required fields'))
    return
  }
  const monthlyRent = Number(f.monthly_rent)
  if (isNaN(monthlyRent) || monthlyRent < 0) {
    toast.error(t('renters.rentalHistory.invalidRent', 'Monthly rent must be a positive number'))
    return
  }
  isSubmittingHistory.value = true
  try {
    await renterApi.addRentalHistory(renterId.value, {
      property_address: f.property_address.trim(),
      landlord_name: f.landlord_name.trim(),
      landlord_contact: f.landlord_contact.trim(),
      start_date: f.start_date,
      end_date: f.end_date,
      monthly_rent: monthlyRent,
      currency: f.currency || 'XOF',
      reason_for_leaving: f.reason_for_leaving.trim(),
      can_contact: f.can_contact,
    })
    toast.success(t('renters.rentalHistory.added', 'Rental history added'))
    showAddRentalHistoryModal.value = false
    await fetchRenter()
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error(err?.response?.data?.details ?? err?.response?.data?.message ?? err?.message ?? t('renters.rentalHistory.addFailed', 'Failed to add rental history'))
  } finally {
    isSubmittingHistory.value = false
  }
}
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <!-- Page Header -->
    <PageHeader
      :title="t('', '')"
      :breadcrumbs="breadcrumbItems"
    />

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div
        class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
      ></div>
    </div>

    <!-- Renter Detail -->
    <div v-else-if="renter" class="max-w-7xl mx-auto">
      <!-- Consolidated Profile Header — Enterprise layout (mirrors Owner/Lease detail) -->
      <div class="bg-white dark:bg-card border border-slate-100 dark:border-slate-700 rounded-xl p-6 mb-6 shadow-sm">
        <div class="flex flex-col gap-4">
          <!-- Row 1: Avatar, Name + Badges, Action Bar -->
          <div class="flex items-start justify-between gap-4">
            <div class="flex items-start gap-4 flex-1 min-w-0">
              <!-- Avatar -->
              <div class="w-14 h-14 rounded-full bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center shrink-0 text-primary-700 dark:text-primary-400">
                <span class="text-xl font-semibold">{{ getRenterInitials() }}</span>
              </div>
              <div class="flex-1 min-w-0">
                <!-- Name + Status + ID pill on one line -->
                <div class="flex items-center gap-2 flex-wrap">
                  <h1 class="text-2xl font-bold text-slate-900 dark:text-slate-100">
                    {{ renter.first_name }} {{ renter.last_name }}
                  </h1>
                  <span
                    :class="['px-3 py-1 rounded-full text-xs font-medium', getStatusBadgeClass(renter.status)]"
                  >
                    {{ t(`renters.status.${renter.status}`, renter.status) }}
                  </span>
                  <!-- <span class="px-3 py-1 rounded-full text-xs font-medium bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300">
                    {{ t(`renters.verificationStatus.${renter.id_verification_status ?? renter.verification_status}`, renter.id_verification_status ?? renter.verification_status) }}
                  </span> -->
                  <span class="px-3 py-1 rounded-full text-xs font-medium bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300">
                    {{ t(`renters.renterType.${renter.renter_type}`, renter.renter_type) }}
                  </span>
                  <button
                    type="button"
                    :title="t('renters.detail.copyId', 'Copy Renter ID')"
                    class="group inline-flex items-center gap-1.5 font-mono text-sm text-slate-400 bg-slate-50 dark:bg-slate-800/60 hover:bg-slate-100 dark:hover:bg-slate-800 px-2.5 py-1 rounded-md border border-slate-200/60 dark:border-slate-700/60 transition-colors tabular-nums"
                    @click="copyRenterId"
                  >
                    <span>{{ renter?.renter_code || renterIdShort }}</span>
                    <Icon icon="mdi:content-copy" :size="14" class="sm:opacity-0 sm:group-hover:opacity-100 transition-opacity shrink-0" />
                  </button>
                </div>
                <!-- Secondary row: Contact + Portal status -->
                <div class="flex flex-wrap items-center gap-4 mt-2 text-sm text-slate-500 dark:text-slate-400">
                  <div v-if="renter.email" class="flex items-center gap-2">
                    <Icon icon="mdi:email-outline" :size="16" class="text-slate-400" />
                    <span>{{ renter.email }}</span>
                  </div>
                  <div v-if="renter.phone" class="flex items-center gap-2">
                    <Icon icon="mdi:phone-outline" :size="16" class="text-slate-400" />
                    <span>{{ renter.phone }}</span>
                  </div>
                  <div class="flex items-center gap-2">
                    <Icon icon="mdi:shield-check-outline" :size="16" class="text-slate-400" />
                    <span>
                      {{ t('renters.detail.portalInvitation', 'Portal') }}:
                      <span :class="[getInvitationStatusBadgeClass(), 'inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium border ml-0.5']">
                        {{ getInvitationStatusLabel() }}
                      </span>
                    </span>
                  </div>
                  <div class="flex items-center gap-2">
                    <Icon icon="mdi:account-outline" :size="16" class="text-slate-400" />
                    <span class="font-medium" :class="hasLinkedUser ? 'text-primary dark:text-primary-400' : 'text-slate-500'">
                      {{ hasLinkedUser ? t('renters.portalLinked', 'Account linked') : t('renters.portalNotLinked', 'Not linked') }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
            <!-- Action Bar -->
            <div class="flex items-center gap-2 flex-shrink-0 flex-wrap justify-end">
              <button
                @click="handleBack"
                class="inline-flex items-center justify-center w-9 h-9 rounded-lg border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 transition-colors"
                :title="t('common.buttons.back', 'Back')"
              >
                <Icon icon="mdi:arrow-left" :size="16" />
              </button>
              <button
                type="button"
                @click="handleEdit"
                class="inline-flex items-center gap-2 h-9 px-4 rounded-lg bg-primary-700 text-white hover:bg-primary-700 text-sm font-medium transition-colors dark:bg-primary-700 dark:hover:bg-primary-700"
              >
                <Icon icon="mdi:pencil" :size="16" />
                {{ t('renters.editRenter', 'Edit') }}
              </button>
              <div ref="actionsDropdownRef" class="relative inline-block">
                <button
                  type="button"
                  class="inline-flex items-center justify-center w-9 h-9 rounded-lg border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-400 transition-colors"
                  @click.stop="showActionsDropdown = !showActionsDropdown"
                  :title="t('renters.detail.actions', 'Actions')"
                >
                  <Icon icon="mdi:dots-vertical" :size="18" />
                </button>
                <Transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="opacity-0 scale-95"
                  enter-to-class="opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="opacity-100 scale-100"
                  leave-to-class="opacity-0 scale-95"
                >
                  <div
                    v-show="showActionsDropdown"
                    class="absolute right-0 mt-2 w-56 rounded-xl border border-slate-100 dark:border-slate-700 bg-white dark:bg-card shadow-lg z-50 py-1 max-h-[70vh] overflow-y-auto"
                  >
                    <button
                      v-for="action in renterActions"
                      :key="action.id"
                      type="button"
                      :disabled="action.disabled"
                      class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm text-left transition-colors"
                      :class="[
                        action.variant === 'destructive' ? 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20' : action.variant === 'warning' ? 'text-amber-700 hover:bg-amber-50 dark:text-amber-400 dark:hover:bg-amber-900/20' : 'text-foreground hover:bg-accent',
                        action.disabled ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer',
                      ]"
                      @click="action.onClick()"
                    >
                      <Icon :icon="action.icon" :size="16" class="shrink-0" />
                      <span class="flex-1">{{ action.label }}</span>
                    </button>
                  </div>
                </Transition>
              </div>
            </div>
          </div>

          <!-- Metrics Row: Key renter stats at a glance -->
          <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-3 pt-4 border-t border-slate-100 dark:border-slate-700/60">
            <div v-if="renter.date_of_birth" class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.personalInfo.dateOfBirth', 'Date of Birth') }}</div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5">{{ formatDate(renter.date_of_birth) }}</div>
            </div>
            <div v-else class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('renters.detail.renterCode', 'Renter Code') }}</div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5">{{ renter.renter_code || '—' }}</div>
            </div>
            <div class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('renters.detail.leases', 'Leases') }}</div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5">{{ leases.length }}</div>
            </div>
            <div class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('renters.detail.invoices', 'Invoices') }}</div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5">{{ renterInvoices.length }}</div>
            </div>
            <div v-if="renter.employment_status" class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.employment.employmentStatus', 'Employment') }}</div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5">{{ t(`renters.employmentStatus.${renter.employment_status}`, renter.employment_status) }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Personal & contact details -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        <!-- Personal & Contact -->
        <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm p-6">
          <div class="flex items-center gap-3 mb-5">
            <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
              <Icon icon="mdi:account-outline" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.details.personalInfo', 'Personal Information') }}</h3>
          </div>
          <div class="grid grid-cols-2 gap-x-6 gap-y-4 text-sm">
            <div>
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.table.email', 'Email') }}</p>
              <p class="font-medium text-foreground mt-0.5 truncate">{{ renter.email || '—' }}</p>
            </div>
            <div>
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.table.phone', 'Phone') }}</p>
              <p class="text-foreground mt-0.5">{{ renter.phone || '—' }}</p>
            </div>
            <div v-if="renter.date_of_birth">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.personalInfo.dateOfBirth', 'Date of Birth') }}</p>
              <p class="text-foreground mt-0.5">{{ formatDate(renter.date_of_birth) }}</p>
            </div>
            <div v-else>
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.detail.renterCode', 'Renter Code') }}</p>
              <p class="text-foreground mt-0.5">{{ renter.renter_code || '—' }}</p>
            </div>
            <div v-if="renter.company_name" class="col-span-2">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.personalInfo.companyName', 'Company') }}</p>
              <p class="text-foreground mt-0.5">{{ renter.company_name }}</p>
            </div>
            <div v-if="renter.address" class="col-span-2">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.details.contactInfo', 'Address') }}</p>
              <p class="text-foreground mt-0.5 text-xs">
                {{ [renter.address.street, renter.address.city, renter.address.region, renter.address.country, renter.address.postal_code].filter(Boolean).join(', ') || '—' }}
              </p>
            </div>
          </div>
        </div>

        <!-- Employment & Emergency -->
        <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm p-6">
          <div class="flex items-center gap-3 mb-5">
            <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
              <Icon icon="mdi:briefcase-outline" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.details.employmentInfo', 'Employment & Emergency') }}</h3>
          </div>
          <div class="grid grid-cols-2 gap-x-6 gap-y-4 text-sm">
            <template v-if="renter.employment_status || renter.employer_name">
              <div v-if="renter.employment_status">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.employment.employmentStatus', 'Employment') }}</p>
                <p class="text-foreground mt-0.5">{{ t(`renters.employmentStatus.${renter.employment_status}`, renter.employment_status) }}</p>
              </div>
              <div v-if="renter.employer_name">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.employment.employerName', 'Employer') }}</p>
                <p class="text-foreground mt-0.5">{{ renter.employer_name }}</p>
              </div>
              <div v-if="renter.employer_phone">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.employment.employerPhone', 'Employer Phone') }}</p>
                <p class="text-foreground mt-0.5">{{ renter.employer_phone }}</p>
              </div>
            </template>
            <div v-if="renter.monthly_income && typeof renter.monthly_income === 'number' && renter.monthly_income > 0">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.employment.monthlyIncome', 'Monthly Income') }}</p>
              <p class="text-foreground mt-0.5 font-medium tabular-nums">{{ formatCurrency(renter.monthly_income, renter.income_currency || 'XOF') }}</p>
            </div>
            <div v-if="!renter.employment_status && !renter.employer_name && !(renter.monthly_income && typeof renter.monthly_income === 'number' && renter.monthly_income > 0) && !(renter.emergency_contact && (renter.emergency_contact.name || renter.emergency_contact.phone))" class="col-span-2 text-muted-foreground py-4">
              {{ t('renters.details.noEmploymentEmergency', 'No employment or emergency contact information on file.') }}
            </div>
            <template v-if="renter.emergency_contact && (renter.emergency_contact.name || renter.emergency_contact.phone)">
              <div class="col-span-2 pt-3 border-t border-slate-100 dark:border-slate-700/60">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest mb-2">{{ t('renters.details.emergencyContact', 'Emergency Contact') }}</p>
              </div>
              <div v-if="renter.emergency_contact.name">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.emergencyContact.name', 'Name') }}</p>
                <p class="text-foreground mt-0.5">{{ renter.emergency_contact.name }}<span v-if="renter.emergency_contact.relationship"> ({{ renter.emergency_contact.relationship }})</span></p>
              </div>
              <div v-if="renter.emergency_contact.phone">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.emergencyContact.phone', 'Phone') }}</p>
                <p class="text-foreground mt-0.5">{{ renter.emergency_contact.phone }}</p>
                <p v-if="renter.emergency_contact.email" class="text-muted-foreground mt-0.5 text-xs">{{ renter.emergency_contact.email }}</p>
              </div>
            </template>
          <!-- Preferences -->
          <template v-if="renter.preferences">
            <div class="col-span-2 pt-3 border-t border-slate-100 dark:border-slate-700/60">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest mb-2">{{ t('renters.details.preferences', 'Preferences') }}</p>
            </div>
            <div v-if="renter.preferences.max_budget">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.preferences.maxBudget', 'Max Budget') }}</p>
              <p class="text-foreground mt-0.5 font-medium tabular-nums">{{ formatCurrency(renter.preferences.max_budget, renter.preferences.budget_currency || 'XOF') }}</p>
            </div>
            <div v-if="renter.preferences.move_in_date">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.preferences.moveInDate', 'Move-in') }}</p>
              <p class="text-foreground mt-0.5">{{ formatDate(renter.preferences.move_in_date) }}</p>
            </div>
            <div v-if="renter.preferences.lease_duration">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.preferences.leaseDuration', 'Lease Duration') }}</p>
              <p class="text-foreground mt-0.5">{{ renter.preferences.lease_duration }} {{ t('common.months', 'months') }}</p>
            </div>
            <div>
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('renters.onboarding.preferences.hasPets', 'Has Pets') }}</p>
              <p class="text-foreground mt-0.5">{{ renter.preferences.has_pets ? t('common.yes', 'Yes') : t('common.no', 'No') }}</p>
            </div>
          </template>
          </div>
        </div>
      </div>

      <!-- Leases Section -->
      <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm overflow-hidden mb-6 p-6">
        <div class="flex items-center justify-between mb-4">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
              <Icon icon="mdi:file-document-edit-outline" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.detail.leases', 'Leases') }}</h3>
          </div>
          <div class="flex items-center gap-3">
            <select
              :value="leaseStatusFilter"
              @change="leaseStatusFilter = ($event.target as HTMLSelectElement).value"
              class="h-9 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm px-3 text-foreground focus:outline-none focus:ring-2 focus:ring-primary/20"
            >
              <option value="">{{ t('common.allStatuses', 'All statuses') }}</option>
              <option value="active">{{ t('leases.status.active', 'Active') }}</option>
              <option value="pending">{{ t('leases.status.pending', 'Pending') }}</option>
              <option value="expired">{{ t('leases.status.expired', 'Expired') }}</option>
              <option value="terminated">{{ t('leases.status.terminated', 'Terminated') }}</option>
            </select>
            <button
              type="button"
              @click="handleCreateLease"
              class="inline-flex items-center gap-2 px-3 py-2 rounded-lg bg-primary-700 text-white hover:bg-primary-700 text-sm font-semibold transition-colors dark:bg-primary-700 dark:hover:bg-primary-700"
            >
              <Icon icon="mdi:plus" :size="16" />
              {{ t('renters.detail.createLease', 'Create Lease') }}
            </button>
          </div>
        </div>

        <!-- Leases List -->
        <div v-if="isLoadingLeases" class="text-center py-8">
          <div class="animate-spin rounded-full h-8 w-8 border-2 border-border border-t-primary mx-auto"></div>
        </div>
        <!-- No leases yet — surface a prominent CTA so users coming from
             Promote-to-Renter immediately see "Create Lease" instead of
             having to dig into a filter row. -->
        <div
          v-else-if="filteredLeases.length === 0 && !leaseStatusFilter"
          class="text-center py-12 px-6 border border-dashed border-zinc-200 dark:border-slate-700 rounded-xl bg-zinc-50/50 dark:bg-slate-800/40"
        >
          <Icon icon="mdi:file-document-outline" :size="40" class="text-zinc-300 mx-auto mb-3" />
          <p class="text-base font-semibold text-foreground mb-1">
            {{ t('renters.detail.noLeasesTitle', 'No lease yet') }}
          </p>
          <p class="text-sm text-muted-foreground max-w-md mx-auto mb-4">
            {{ t('renters.detail.noLeasesHint', 'Create the first lease for this renter to start tracking rent, payments, and documents.') }}
          </p>
          <button
            type="button"
            @click="handleCreateLease"
            class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary text-white text-sm font-semibold hover:bg-primary/90 transition-colors"
          >
            <Icon icon="mdi:plus" :size="16" />
            {{ t('renters.detail.createLease', 'Create Lease') }}
          </button>
        </div>
        <div v-else-if="filteredLeases.length === 0" class="text-center py-8 text-muted-foreground">
          {{ t('renters.detail.noLeasesFiltered', 'No leases match the selected filter') }}
        </div>
        <div v-else class="space-y-4">
          <div
            v-for="lease in filteredLeases"
            :key="lease.id"
            role="button"
            tabindex="0"
            class="p-4 border border-slate-200 dark:border-slate-700 rounded-xl hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors cursor-pointer focus:outline-none focus:ring-2 focus:ring-primary/20 focus:ring-offset-2"
            @click="router.push(`/lease-management/${lease.id}`)"
            @keydown.enter="router.push(`/lease-management/${lease.id}`)"
            @keydown.space.prevent="router.push(`/lease-management/${lease.id}`)"
          >
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <div class="flex items-center gap-3 mb-2">
                  <h4 class="font-semibold text-foreground">
                    {{ getLeaseDisplayLabel(lease) }}
                  </h4>
                  <span
                    :class="[
                      'px-2 py-1 rounded-full text-xs font-medium',
                      getLeaseStatusBadgeClass(lease.status),
                    ]"
                  >
                    {{ lease.status }}
                  </span>
                </div>
                <p class="text-sm text-muted-foreground mb-2">
                  {{ leaseLocationLine(lease) }}
                </p>
                <div class="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
                  <div>
                    <span class="text-muted-foreground">{{ t('renters.detail.monthlyRent', 'Monthly Rent') }}:</span>
                    <span class="ml-2 text-foreground font-medium">{{
                      formatCurrency(lease.monthly_rent.amount, lease.monthly_rent.currency)
                    }}</span>
                  </div>
                  <div>
                    <span class="text-muted-foreground">{{ t('renters.detail.startDate', 'Start Date') }}:</span>
                    <span class="ml-2 text-foreground">{{ formatDate(lease.start_date) }}</span>
                  </div>
                  <div>
                    <span class="text-muted-foreground">{{ t('renters.detail.endDate', 'End Date') }}:</span>
                    <span class="ml-2 text-foreground">{{ formatDate(lease.end_date) }}</span>
                  </div>
                  <div>
                    <span class="text-muted-foreground">{{ t('renters.detail.securityDeposit', 'Security Deposit') }}:</span>
                    <span class="ml-2 text-foreground">{{
                      formatCurrency(lease.security_deposit.amount, lease.security_deposit.currency)
                    }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Invoices Section -->
      <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm overflow-hidden mb-6 p-6">
        <div class="flex flex-wrap items-center justify-between gap-3 mb-4">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-amber-50 dark:bg-amber-900/20 flex items-center justify-center text-amber-600 dark:text-amber-400">
              <Icon icon="mdi:receipt" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.detail.invoices', 'Invoices') }}</h3>
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <select
              :value="invoiceStatusFilter"
              @change="onInvoiceStatusChange(($event.target as HTMLSelectElement).value)"
              class="h-9 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm px-3 text-foreground focus:outline-none focus:ring-2 focus:ring-primary/20"
            >
              <option value="">{{ t('common.allStatuses', 'All statuses') }}</option>
              <option value="draft">{{ t('invoices.status.draft', 'Draft') }}</option>
              <option value="sent">{{ t('invoices.status.sent', 'Sent') }}</option>
              <option value="paid">{{ t('invoices.status.paid', 'Paid') }}</option>
              <option value="overdue">{{ t('invoices.status.overdue', 'Overdue') }}</option>
              <option value="cancelled">{{ t('invoices.status.cancelled', 'Cancelled') }}</option>
            </select>
            <button
              type="button"
              class="inline-flex items-center gap-2 px-3 py-2 rounded-lg bg-primary-700 text-white hover:bg-primary-700 text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed dark:bg-primary-700 dark:hover:bg-primary-700"
              :disabled="leases.length === 0"
              :title="leases.length === 0 ? t('renters.invoice.noLeaseHint', 'Add a lease first to generate invoices') : undefined"
              @click="showGenerateInvoiceModal = true"
            >
              <Icon icon="mdi:receipt" :size="16" />
              {{ t('renters.invoice.generateButton', 'Generate invoice') }}
            </button>
          </div>
        </div>

        <div v-if="isLoadingInvoices" class="text-center py-8">
          <div class="animate-spin rounded-full h-8 w-8 border-2 border-border border-t-primary mx-auto"></div>
        </div>
        <div v-else-if="renterInvoices.length === 0" class="text-center py-8 text-muted-foreground">
          {{ t('invoices.list.noInvoices', 'No invoices found') }}
        </div>
        <div v-else class="-mx-6 -mb-6 overflow-x-auto">
          <table class="min-w-full divide-y divide-slate-200 dark:divide-slate-700 text-sm">
            <thead class="bg-slate-50 dark:bg-slate-800/50 text-left">
              <tr>
                <th
                  scope="col"
                  class="px-6 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"
                >
                  {{ t('invoices.list.columns.invoiceNumber', 'Invoice #') }}
                </th>
                <th
                  scope="col"
                  class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider hidden md:table-cell"
                >
                  {{ t('invoices.list.columns.property', 'Property') }}
                </th>
                <th
                  scope="col"
                  class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
                >
                  {{ t('invoices.list.columns.amount', 'Amount') }}
                </th>
                <th
                  scope="col"
                  class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
                >
                  {{ t('invoices.list.columns.status', 'Status') }}
                </th>
                <th
                  scope="col"
                  class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider hidden sm:table-cell"
                >
                  {{ t('invoices.list.columns.dueDate', 'Due Date') }}
                </th>
                <th
                  scope="col"
                  class="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider"
                >
                  {{ t('invoices.list.columns.actions', 'Actions') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-200 dark:divide-slate-700 bg-background">
              <tr
                v-for="invoice in renterInvoices"
                :key="invoice.id"
                class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors"
              >
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-foreground">
                  {{ invoice.invoice_number }}
                </td>
                <td class="px-6 py-4 text-sm text-foreground min-w-0 max-w-[200px] hidden md:table-cell">
                  <div class="min-w-0 space-y-0.5">
                    <p class="font-medium truncate block" :title="invoice.property_title || 'N/A'">{{ invoice.property_title || 'N/A' }}</p>
                    <p class="text-xs text-muted-foreground truncate block" :title="invoice.property_code">{{ invoice.property_code }}</p>
                  </div>
                </td>
                <!--
                  The invoice.total_amount returned here is sometimes computed
                  incorrectly (e.g. inflated to the ~2M range). Until the
                  backend amount is reliable, show the underlying lease's
                  monthly rent as the source of truth, falling back to em-dash
                  when the lease cannot be resolved. DO NOT display
                  invoice.total_amount on this page.
                -->
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-foreground">
                  {{ invoiceRentDisplay(invoice) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted text-muted-foreground"
                  >
                    {{ t(`invoices.status.${invoice.status}`, invoice.status) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground hidden sm:table-cell">
                  {{ formatDate(invoice.due_date) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-muted-foreground">
                  <button
                    class="inline-flex items-center gap-1 px-3 py-1 rounded-md border border-input hover:bg-accent hover:text-foreground transition-colors"
                    type="button"
                    @click="handleViewInvoiceDocument(invoice.id)"
                  >
                    <Icon icon="mdi:eye" :size="16" />
                    <span>{{ t('invoices.list.actions.view', 'View') }}</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
          <!-- Pagination -->
          <div v-if="invoiceTotalPages > 1" class="flex items-center justify-between px-6 py-3 border-t border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
            <span class="text-xs text-muted-foreground">
              {{ t('common.pageOf', 'Page {page} of {total}').replace('{page}', String(invoicePage)).replace('{total}', String(invoiceTotalPages)) }}
            </span>
            <div class="flex items-center gap-1">
              <button
                type="button"
                :disabled="invoicePage <= 1"
                class="px-3 py-1.5 text-xs rounded-md border border-slate-200 dark:border-slate-700 hover:bg-accent disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
                @click="goToInvoicePage(invoicePage - 1)"
              >
                {{ t('common.previous', 'Previous') }}
              </button>
              <button
                type="button"
                :disabled="invoicePage >= invoiceTotalPages"
                class="px-3 py-1.5 text-xs rounded-md border border-slate-200 dark:border-slate-700 hover:bg-accent disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
                @click="goToInvoicePage(invoicePage + 1)"
              >
                {{ t('common.next', 'Next') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Generate invoice modal (simplified: renter fixed, enter details → generate → list) -->
      <GenerateRenterInvoiceModal
        :is-open="showGenerateInvoiceModal"
        :renter-id="renter?.id ?? ''"
        :renter-name="[renter?.first_name, renter?.last_name].filter(Boolean).join(' ').trim() || ''"
        :renter-email="renter?.email ?? ''"
        :renter-phone="renter?.phone ?? ''"
        :renter-code="renter?.renter_code ?? ''"
        :leases="leases"
        @close="showGenerateInvoiceModal = false"
        @success="fetchRenterInvoices()"
      />

      <!-- Documents Section -->
      <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm overflow-hidden mb-6 p-6">
        <div class="flex items-center justify-between mb-4">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-sky-50 dark:bg-sky-900/20 flex items-center justify-center text-sky-600 dark:text-sky-400">
              <Icon icon="mdi:file-document-outline" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.detail.documents', 'Documents') }}</h3>
          </div>
          <button
            v-if="canAddDocument"
            type="button"
            @click="openAddDocumentModal"
            class="inline-flex items-center gap-2 px-3 py-2 rounded-lg border border-slate-200 bg-background hover:bg-slate-50 text-sm font-medium transition-colors dark:border-slate-700 dark:hover:bg-slate-800"
          >
            <Icon icon="mdi:upload" :size="16" />
            {{ t('renters.documents.addDocument', 'Add document') }}
          </button>
        </div>
        <p class="text-sm text-muted-foreground mb-3">
          {{ t('renters.documents.hint', 'Add a document by providing its type and URL (e.g. after uploading to storage).') }}
        </p>
        <div v-if="renter.documents && renter.documents.length > 0" class="space-y-2">
          <div
            v-for="(doc, idx) in renter.documents"
            :key="doc.id || idx"
            class="flex items-center justify-between py-2 border-b border-border last:border-0"
          >
            <span class="text-sm font-medium">{{ doc.type }}</span>
            <a v-if="doc.url" :href="doc.url" target="_blank" rel="noopener" class="text-sm text-primary hover:underline truncate max-w-xs">{{ doc.url }}</a>
          </div>
        </div>
        <div v-else class="text-sm text-muted-foreground py-4">
          {{ t('renters.documents.noDocuments', 'No documents added yet.') }}
        </div>
      </div>

      <!-- Rental History Section -->
      <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm overflow-hidden mb-6 p-6">
        <div class="flex items-center justify-between mb-4">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-violet-50 dark:bg-violet-900/20 flex items-center justify-center text-violet-600 dark:text-violet-400">
              <Icon icon="mdi:history" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.detail.rentalHistory', 'Rental history') }}</h3>
          </div>
          <button
            type="button"
            @click="openAddRentalHistoryModal"
            class="inline-flex items-center gap-2 px-3 py-2 rounded-lg border border-slate-200 bg-background hover:bg-slate-50 text-sm font-medium transition-colors dark:border-slate-700 dark:hover:bg-slate-800"
          >
            <Icon icon="mdi:plus" :size="16" />
            {{ t('renters.rentalHistory.add', 'Add rental history') }}
          </button>
        </div>
        <div v-if="renter.rental_history && renter.rental_history.length > 0" class="space-y-4">
          <div
            v-for="(entry, idx) in renter.rental_history"
            :key="idx"
            class="p-4 border border-slate-200 dark:border-slate-700 rounded-xl text-sm flex items-start justify-between gap-3"
          >
            <div class="min-w-0 flex-1">
              <p class="font-medium text-foreground">{{ entry.property_address }}</p>
              <p class="text-muted-foreground mt-1">{{ t('renters.rentalHistory.landlord', 'Landlord') }}: {{ entry.landlord_name }} · {{ entry.landlord_contact }}</p>
              <p class="text-muted-foreground">{{ formatDate(entry.start_date) }} – {{ formatDate(entry.end_date) }} · {{ formatCurrency(entry.monthly_rent, entry.currency) }}</p>
              <p class="text-muted-foreground mt-1">{{ t('renters.rentalHistory.reasonForLeaving', 'Reason for leaving') }}: {{ entry.reason_for_leaving }}</p>
            </div>
            <button
              type="button"
              @click="openHistoryDetailModal(entry)"
              class="shrink-0 inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md border border-input hover:bg-accent text-xs font-medium"
            >
              <Icon icon="mdi:eye" :size="14" />
              {{ t('renters.rentalHistory.viewDetails', 'View details') }}
            </button>
          </div>
        </div>
        <div v-else class="text-sm text-muted-foreground py-4">
          {{ t('renters.rentalHistory.noHistory', 'No rental history added yet.') }}
          <p class="mt-2 text-xs text-muted-foreground/80">{{ t('renters.rentalHistory.notPersistedNote', 'Rental history is not yet stored or retrieved; this feature is coming later.') }}</p>
        </div>
      </div>

      <!-- Identity Section -->
      <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm overflow-hidden mb-6 p-6">
        <div class="flex items-center justify-between mb-4">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
              <Icon icon="mdi:shield-check-outline" :size="18" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('renters.detail.identity', 'Identity') }}</h3>
          </div>
          <div v-if="canAccessRentersFull" class="flex items-center gap-2 flex-wrap">
            <button
              type="button"
              @click="openEditIdentityModal"
              class="inline-flex items-center gap-2 px-3 py-2 rounded-lg border border-slate-200 bg-background hover:bg-slate-50 text-sm font-medium transition-colors dark:border-slate-700 dark:hover:bg-slate-800"
            >
              <Icon icon="mdi:pencil" :size="16" />
              {{ t('renters.identity.edit', 'Edit identity') }}
            </button>
            <button
              v-if="displayIdentity"
              type="button"
              @click="openFullIdentity"
              :disabled="isLoadingFull"
              class="inline-flex items-center gap-2 px-3 py-1.5 rounded-md border border-input hover:bg-accent hover:text-foreground transition-colors text-sm"
            >
              <Icon icon="mdi:eye" :size="16" />
              {{ t('renters.identity.viewFull', 'View full identity') }}
            </button>
            <template v-if="displayIdentity && canVerifyOrRejectIdentity">
              <button
                type="button"
                @click="handleVerifyIdentity"
                :disabled="isSubmittingVerify"
                class="inline-flex items-center gap-2 px-3 py-1.5 rounded-md border border-green-300 bg-white text-zinc-900 hover:bg-green-50 transition-colors text-sm font-medium"
              >
                <Icon icon="mdi:shield-check-outline" :size="16" class="text-green-600" />
                {{ t('renters.identity.verify', 'Verify identity') }}
              </button>
              <button
                type="button"
                @click="openRejectModal"
                :disabled="isSubmittingReject"
                class="inline-flex items-center gap-2 px-3 py-1.5 rounded-md border border-red-300 bg-white text-zinc-900 hover:bg-red-50 transition-colors text-sm font-medium"
              >
                <Icon icon="mdi:shield-off-outline" :size="16" class="text-red-600" />
                {{ t('renters.identity.reject', 'Reject identity') }}
              </button>
            </template>
          </div>
        </div>

        <div v-if="isLoadingIdentity" class="text-center py-8">
          <div class="animate-spin rounded-full h-8 w-8 border-2 border-border border-t-primary mx-auto"></div>
        </div>
        <div v-else-if="!displayIdentity" class="text-center py-8 text-muted-foreground">
          <Icon icon="mdi:shield-alert-outline" :size="40" class="mx-auto mb-2 opacity-60" />
          <p>{{ t('renters.identity.noData', 'No identity data on file for this renter.') }}</p>
          <p class="text-sm mt-1">{{ t('renters.identity.noDataHint', 'Identity may be configured after document upload or by an administrator.') }}</p>
        </div>
        <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
          <div>
            <span class="text-muted-foreground">{{ t('renters.identity.idType', 'ID type') }}:</span>
            <span class="ml-2 text-foreground capitalize">{{ displayIdentity.id_type || '—' }}</span>
          </div>
          <div>
            <span class="text-muted-foreground">{{ t('renters.identity.idNumberMasked', 'ID number') }}:</span>
            <span class="ml-2 font-mono text-foreground">{{ displayIdentity.id_number_masked || '—' }}</span>
          </div>
          <div>
            <span class="text-muted-foreground">{{ t('renters.identity.expiryDate', 'Expiry date') }}:</span>
            <span class="ml-2 text-foreground">{{ displayIdentity.id_expiry_date ? formatDate(displayIdentity.id_expiry_date) : '—' }}</span>
          </div>
          <div>
            <span class="text-muted-foreground">{{ t('renters.identity.issuingCountry', 'Issuing country') }}:</span>
            <span class="ml-2 text-foreground">{{ displayIdentity.id_issuing_country || '—' }}</span>
          </div>
          <div>
            <span class="text-muted-foreground">{{ t('renters.identity.verificationStatus', 'Verification status') }}:</span>
            <span
              :class="[
                'ml-2 px-2 py-0.5 rounded-full text-xs font-medium',
                displayIdentity.id_verification_status === 'verified' ? 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300' : '',
                displayIdentity.id_verification_status === 'pending' ? 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300' : '',
                displayIdentity.id_verification_status === 'rejected' ? 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300' : '',
                displayIdentity.id_verification_status === 'expired' ? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300' : '',
                displayIdentity.id_verification_status === 'incomplete' ? 'bg-amber-100 text-amber-700 dark:bg-amber-900 dark:text-amber-300' : '',
              ]"
            >
              {{ t(`renters.identity.status.${displayIdentity.id_verification_status}`, displayIdentity.id_verification_status || '—') }}
            </span>
          </div>
          <div v-if="displayIdentity.is_expired" class="md:col-span-2">
            <span class="text-amber-600 dark:text-amber-400 text-sm font-medium">{{ t('renters.identity.expired', 'This document has expired.') }}</span>
          </div>
          <div v-else-if="displayIdentity.is_expiring_soon" class="md:col-span-2">
            <span class="text-amber-600 dark:text-amber-400 text-sm">{{ t('renters.identity.expiringSoon', 'This document is expiring within 90 days.') }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Full identity modal -->
    <div
      v-if="showFullIdentityModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
      role="dialog"
      aria-modal="true"
      aria-labelledby="full-identity-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-lg w-full max-h-[90vh] overflow-auto">
        <div class="p-4 border-b border-border flex items-center justify-between">
          <h2 id="full-identity-title" class="font-semibold text-foreground">
            {{ t('renters.identity.fullTitle', 'Full identity (audited)') }}
          </h2>
          <button
            type="button"
            @click="closeFullIdentityModal"
            class="p-2 rounded-md hover:bg-muted text-muted-foreground text-xl leading-none"
            :aria-label="t('common.buttons.close', 'Close')"
          >
            ×
          </button>
        </div>
        <div class="p-4">
          <p class="text-sm text-amber-600 dark:text-amber-400 mb-4">
            {{ t('renters.identity.auditNote', 'Full identity access is logged for compliance.') }}
          </p>
          <div v-if="isLoadingFull" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-2 border-border border-t-primary mx-auto"></div>
          </div>
          <div v-else-if="identityFull" class="grid grid-cols-1 gap-3 text-sm">
            <!-- Verification / audit fields (often the only data returned by backend) -->
            <div><span class="text-muted-foreground">{{ t('renters.identity.verificationStatus', 'Verification status') }}:</span> <span class="ml-2 font-medium">{{ identityFull.id_verification_status || '—' }}</span></div>
            <div v-if="identityFull.id_verified_at"><span class="text-muted-foreground">{{ t('renters.identity.verifiedAt', 'Verified at') }}:</span> <span class="ml-2">{{ formatDate(identityFull.id_verified_at) }}</span></div>
            <div v-if="identityFull.id_verified_by"><span class="text-muted-foreground">{{ t('renters.identity.verifiedBy', 'Verified by') }}:</span> <span class="ml-2 font-mono text-xs">{{ identityFull.id_verified_by }}</span></div>
            <div v-if="identityFull.is_expired !== undefined"><span class="text-muted-foreground">{{ t('renters.identity.isExpired', 'Document expired') }}:</span> <span class="ml-2">{{ identityFull.is_expired ? t('common.yes', 'Yes') : t('common.no', 'No') }}</span></div>
            <div v-if="identityFull.data_encryption_status"><span class="text-muted-foreground">{{ t('renters.identity.encryptionStatus', 'Encryption') }}:</span> <span class="ml-2">{{ identityFull.data_encryption_status }}</span></div>
            <!-- Document details (optional; backend may not return these) -->
            <div><span class="text-muted-foreground">{{ t('renters.identity.idType', 'ID type') }}:</span> <span class="ml-2 font-mono">{{ identityFull.id_type || '—' }}</span></div>
            <div v-if="identityFull.passport_number"><span class="text-muted-foreground">{{ t('renters.identity.passportNumber', 'Passport number') }}:</span> <span class="ml-2 font-mono">{{ identityFull.passport_number }}</span></div>
            <div v-if="identityFull.national_id"><span class="text-muted-foreground">{{ t('renters.identity.nationalId', 'National ID') }}:</span> <span class="ml-2 font-mono">{{ identityFull.national_id }}</span></div>
            <div v-if="identityFull.id_number && !identityFull.passport_number && !identityFull.national_id"><span class="text-muted-foreground">{{ t('renters.identity.idNumber', 'ID number') }}:</span> <span class="ml-2 font-mono">{{ identityFull.id_number }}</span></div>
            <div><span class="text-muted-foreground">{{ t('renters.identity.expiryDate', 'Expiry date') }}:</span> <span class="ml-2">{{ identityFull.id_expiry_date ? formatDate(identityFull.id_expiry_date) : '—' }}</span></div>
            <div><span class="text-muted-foreground">{{ t('renters.identity.issueDate', 'Issue date') }}:</span> <span class="ml-2">{{ identityFull.id_issue_date ? formatDate(identityFull.id_issue_date) : '—' }}</span></div>
            <div><span class="text-muted-foreground">{{ t('renters.identity.issuingCountry', 'Issuing country') }}:</span> <span class="ml-2">{{ identityFull.id_issuing_country || '—' }}</span></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Reject identity modal -->
    <div
      v-if="showRejectModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
      role="dialog"
      aria-modal="true"
      aria-labelledby="reject-identity-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full">
        <div class="p-4 border-b border-border">
          <h2 id="reject-identity-title" class="font-semibold text-foreground">
            {{ t('renters.identity.rejectTitle', 'Reject identity') }}
          </h2>
        </div>
        <div class="p-4 space-y-4">
          <p class="text-sm text-muted-foreground">
            {{ t('renters.identity.rejectDescription', 'Provide a reason for rejecting this identity document. This may be shown to the renter or used for compliance.') }}
          </p>
          <div>
            <label for="reject-reason" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.rejectReason', 'Reason') }} (required)</label>
            <textarea
              id="reject-reason"
              v-model="rejectReason"
              rows="3"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              :placeholder="t('renters.identity.rejectReasonPlaceholder', 'e.g. Document expired, photo mismatch...')"
            />
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end gap-2">
          <button
            type="button"
            @click="closeRejectModal"
            class="px-4 py-2 rounded-md border border-input hover:bg-muted"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            @click="submitRejectIdentity"
            :disabled="!rejectReason.trim() || isSubmittingReject"
            class="px-4 py-2 rounded-md bg-red-600 text-white hover:bg-red-700 disabled:opacity-50"
          >
            {{ isSubmittingReject ? t('common.loading', 'Saving...') : t('renters.identity.rejectSubmit', 'Reject') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Edit identity modal -->
    <div
      v-if="showEditIdentityModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
      role="dialog"
      aria-modal="true"
      aria-labelledby="edit-identity-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full max-h-[90vh] overflow-auto">
        <div class="p-4 border-b border-border">
          <h2 id="edit-identity-title" class="font-semibold text-foreground">
            {{ t('renters.identity.editTitle', 'Edit identity') }}
          </h2>
        </div>
        <div class="p-4 space-y-4">
          <div>
            <label for="edit-id-type" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.idType', 'ID type') }}</label>
            <input
              id="edit-id-type"
              v-model="editIdentityForm.id_type"
              type="text"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              :placeholder="t('renters.identity.idTypePlaceholder', 'e.g. passport, national_id')"
            />
          </div>
          <div>
            <label for="edit-passport" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.passportNumber', 'Passport number') }}</label>
            <input
              id="edit-passport"
              v-model="editIdentityForm.passport_number"
              type="text"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm font-mono"
              :placeholder="t('renters.identity.passportPlaceholder', 'Optional')"
            />
          </div>
          <div>
            <label for="edit-national-id" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.nationalId', 'National ID') }}</label>
            <input
              id="edit-national-id"
              v-model="editIdentityForm.national_id"
              type="text"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm font-mono"
              :placeholder="t('renters.identity.nationalIdPlaceholder', 'Optional')"
            />
          </div>
          <div>
            <label for="edit-expiry" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.expiryDate', 'Expiry date') }}</label>
            <DatePicker :model-value="editIdentityForm.id_expiry_date ?? ''" @update:model-value="editIdentityForm.id_expiry_date = $event" />
          </div>
          <div>
            <label for="edit-issue" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.issueDate', 'Issue date') }}</label>
            <DatePicker :model-value="editIdentityForm.id_issue_date ?? ''" @update:model-value="editIdentityForm.id_issue_date = $event" />
          </div>
          <div>
            <label for="edit-country" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.identity.issuingCountry', 'Issuing country') }}</label>
            <input
              id="edit-country"
              v-model="editIdentityForm.id_issuing_country"
              type="text"
              maxlength="3"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm font-mono uppercase"
              :placeholder="t('renters.identity.countryPlaceholder', 'e.g. USA, CIV (3 letters)')"
              :aria-describedby="'edit-country-hint'"
            />
            <p id="edit-country-hint" class="mt-1 text-xs text-muted-foreground">{{ t('renters.identity.countryHint', 'ISO 3166-1 alpha-3 code (3 letters max)') }}</p>
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end gap-2">
          <button
            type="button"
            @click="closeEditIdentityModal"
            class="px-4 py-2 rounded-md border border-input hover:bg-muted"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            @click="submitEditIdentity"
            :disabled="isSubmittingEditIdentity"
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50"
          >
            {{ isSubmittingEditIdentity ? t('common.loading', 'Saving...') : t('common.buttons.save', 'Save') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Reject profile modal -->
    <div
      v-if="showRejectProfileModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
      role="dialog"
      aria-modal="true"
      aria-labelledby="reject-profile-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full">
        <div class="p-4 border-b border-border">
          <h2 id="reject-profile-title" class="font-semibold text-foreground">
            {{ t('renters.profile.rejectTitle', 'Reject renter profile') }}
          </h2>
        </div>
        <div class="p-4 space-y-4">
          <p class="text-sm text-muted-foreground">
            {{ t('renters.profile.rejectDescription', 'Provide a reason for rejecting this renter profile. The profile verification status will be set to rejected.') }}
          </p>
          <div>
            <label for="reject-profile-reason" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.profile.rejectReason', 'Reason') }} (required)</label>
            <textarea
              id="reject-profile-reason"
              v-model="rejectProfileReason"
              rows="3"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              :placeholder="t('renters.profile.rejectReasonPlaceholder', 'e.g. Incomplete documentation, failed background check...')"
            />
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end gap-2">
          <button
            type="button"
            @click="closeRejectProfileModal"
            class="px-4 py-2 rounded-md border border-input hover:bg-muted"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            @click="submitRejectProfile"
            :disabled="!rejectProfileReason.trim() || isSubmittingRejectProfile"
            class="px-4 py-2 rounded-md bg-red-600 text-white hover:bg-red-700 disabled:opacity-50"
          >
            {{ isSubmittingRejectProfile ? t('common.loading', 'Saving...') : t('renters.profile.rejectSubmit', 'Reject profile') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Add document modal -->
    <div
      v-if="showAddDocumentModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
      role="dialog"
      aria-modal="true"
      aria-labelledby="add-document-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full">
        <div class="p-4 border-b border-border">
          <h2 id="add-document-title" class="font-semibold text-foreground">
            {{ t('renters.documents.addDocument', 'Add document') }}
          </h2>
        </div>
        <div class="p-4 space-y-4">
          <p class="text-sm text-muted-foreground">
            {{ t('renters.documents.addDocumentNote', 'Upload the file to your storage first, then paste the document URL here.') }}
          </p>
          <div>
            <label for="doc-type" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.documents.type', 'Document type') }}</label>
            <select id="doc-type" v-model="addDocumentType" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm">
              <option v-for="opt in documentTypeOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
            </select>
          </div>
          <div>
            <label for="doc-url" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.documents.url', 'Document URL') }}</label>
            <input
              id="doc-url"
              v-model="addDocumentUrl"
              type="url"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm font-mono"
              :placeholder="t('renters.documents.urlPlaceholder', 'https://...')"
              :aria-describedby="'doc-url-hint'"
            />
            <p id="doc-url-hint" class="mt-1 text-xs text-muted-foreground">{{ t('renters.documents.urlHint', 'Link to the stored file (e.g. from Documents or S3).') }}</p>
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end gap-2">
          <button type="button" @click="showAddDocumentModal = false" class="px-4 py-2 rounded-md border border-input hover:bg-muted">
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            @click="submitAddDocument"
            :disabled="!addDocumentUrl.trim() || isSubmittingDocument"
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50"
          >
            {{ isSubmittingDocument ? t('common.loading', 'Saving...') : t('common.buttons.save', 'Save') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Add rental history modal -->
    <div
      v-if="showAddRentalHistoryModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30 overflow-y-auto"
      role="dialog"
      aria-modal="true"
      aria-labelledby="add-history-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-lg w-full my-8">
        <div class="p-4 border-b border-border">
          <h2 id="add-history-title" class="font-semibold text-foreground">
            {{ t('renters.rentalHistory.add', 'Add rental history') }}
          </h2>
        </div>
        <div class="p-4 space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.propertyAddress', 'Property address') }} *</label>
            <input v-model="addHistoryForm.property_address" type="text" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm" />
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.landlordName', 'Landlord name') }} *</label>
              <input v-model="addHistoryForm.landlord_name" type="text" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm" />
            </div>
            <div>
              <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.landlordContact', 'Landlord contact') }} *</label>
              <input v-model="addHistoryForm.landlord_contact" type="text" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.startDate', 'Start date') }} *</label>
              <DatePicker v-model="addHistoryForm.start_date" />
            </div>
            <div>
              <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.endDate', 'End date') }} *</label>
              <DatePicker v-model="addHistoryForm.end_date" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.monthlyRent', 'Monthly rent') }} *</label>
              <input v-model="addHistoryForm.monthly_rent" type="number" min="0" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm" />
            </div>
            <div>
              <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.currency', 'Currency') }}</label>
              <input v-model="addHistoryForm.currency" type="text" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm" />
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-1">{{ t('renters.rentalHistory.reasonForLeaving', 'Reason for leaving') }} *</label>
            <textarea v-model="addHistoryForm.reason_for_leaving" rows="2" class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm" />
          </div>
          <div class="flex items-center gap-2">
            <input id="history-can-contact" v-model="addHistoryForm.can_contact" type="checkbox" class="rounded border-input" />
            <label for="history-can-contact" class="text-sm text-foreground">{{ t('renters.rentalHistory.canContact', 'Landlord can be contacted for reference') }}</label>
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end gap-2">
          <button type="button" @click="showAddRentalHistoryModal = false" class="px-4 py-2 rounded-md border border-input hover:bg-muted">
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            @click="submitAddRentalHistory"
            :disabled="isSubmittingHistory"
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50"
          >
            {{ isSubmittingHistory ? t('common.loading', 'Saving...') : t('common.buttons.save', 'Save') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Rental history detail modal -->
    <div
      v-if="showHistoryDetailModal && selectedHistoryEntry"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30 overflow-y-auto"
      role="dialog"
      aria-modal="true"
      aria-labelledby="history-detail-title"
    >
      <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full my-8">
        <div class="p-4 border-b border-border flex items-center justify-between">
          <h2 id="history-detail-title" class="font-semibold text-foreground">
            {{ t('renters.rentalHistory.detailTitle', 'Rental history details') }}
          </h2>
            <button
            type="button"
            @click="closeHistoryDetailModal"
            class="p-1.5 rounded-md hover:bg-muted text-muted-foreground hover:text-foreground"
            :aria-label="$t('common.close')"
          >
            <Icon icon="mdi:close" :size="20" />
          </button>
        </div>
        <div class="p-4 space-y-4 text-sm">
          <div>
            <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.propertyAddress', 'Property address') }}</p>
            <p class="text-foreground">{{ selectedHistoryEntry.property_address || '—' }}</p>
          </div>
          <div class="grid grid-cols-1 gap-3">
            <div>
              <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.landlordName', 'Landlord name') }}</p>
              <p class="text-foreground">{{ selectedHistoryEntry.landlord_name || '—' }}</p>
            </div>
            <div>
              <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.landlordContact', 'Landlord contact') }}</p>
              <p class="text-foreground">{{ selectedHistoryEntry.landlord_contact || '—' }}</p>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.startDate', 'Start date') }}</p>
              <p class="text-foreground">{{ formatDate(selectedHistoryEntry.start_date) }}</p>
            </div>
            <div>
              <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.endDate', 'End date') }}</p>
              <p class="text-foreground">{{ formatDate(selectedHistoryEntry.end_date) }}</p>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.monthlyRent', 'Monthly rent') }}</p>
              <p class="text-foreground">{{ formatCurrency(selectedHistoryEntry.monthly_rent, selectedHistoryEntry.currency) }}</p>
            </div>
            <div>
              <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.currency', 'Currency') }}</p>
              <p class="text-foreground">{{ selectedHistoryEntry.currency || '—' }}</p>
            </div>
          </div>
          <div>
            <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.reasonForLeaving', 'Reason for leaving') }}</p>
            <p class="text-foreground">{{ selectedHistoryEntry.reason_for_leaving || '—' }}</p>
          </div>
          <div>
            <p class="text-muted-foreground text-xs font-medium uppercase tracking-wider mb-0.5">{{ t('renters.rentalHistory.canContact', 'Landlord can be contacted for reference') }}</p>
            <p class="text-foreground">{{ selectedHistoryEntry.can_contact ? t('common.yes', 'Yes') : t('common.no', 'No') }}</p>
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end">
          <button type="button" @click="closeHistoryDetailModal" class="px-4 py-2 rounded-md border border-input hover:bg-muted font-medium">
            {{ t('common.buttons.close', 'Close') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Error State (renter not found or failed to load). Use explicit condition so this does not pair with modal v-if. -->
    <div v-if="!isLoading && !renter" class="flex items-center justify-center min-h-[60vh]">
      <div class="text-center max-w-sm">
        <p class="text-muted-foreground mb-2">{{ t('renters.detail.notFound', 'This renter could not be found.') }}</p>
        <p class="text-sm text-muted-foreground/80 mb-6">{{ t('renters.detail.notFoundHint', 'The link may be invalid or you may not have access.') }}</p>
        <button
          @click="handleBack"
          class="px-6 py-2 rounded-md border border-zinc-200/60 bg-background text-foreground hover:bg-accent transition-colors"
        >
          {{ t('renters.detail.backToList', 'Back to Renter List') }}
        </button>
      </div>
    </div>
    </div>
  </div>
</template>
