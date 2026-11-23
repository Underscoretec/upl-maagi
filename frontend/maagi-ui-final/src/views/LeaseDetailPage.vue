<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import {
  ArrowLeft,
  ScrollText as FileText,
  CalendarDays as Calendar,
  ReceiptText as Receipt,
  CircleAlert as AlertCircle,
  UserRoundPlus as UserPlus,
  UsersRound as Users,
  SquarePen as Pencil,
  UserRoundMinus as UserMinus,
  CirclePlay as PlayCircle,
  CircleX as XCircle,
  RefreshCw as RotateCw,
  Plus,
  Copy,
  FileDown as Download,
  SquareArrowOutUpRight as ExternalLink,
  ArrowLeftRight as ArrowRightLeft,
  Hourglass as Clock3,
  CircleCheck as CheckCircle2,
  Eye,
  Trash2,
  Circle,
} from 'lucide-vue-next'
import { localizeChargeDescription } from '@/utils/localizeChargeDescription'
import Icon from '@/components/ui/Icon.vue'
import {
  leaseApi,
  type Lease,
  type LeaseAmendment,
  type AmendmentType,
  type LeaseTransfer,
  type TransferType,
  type DepositAction,
  type UpdateLeaseAmendmentRequest,
  type UpdateLeaseTransferRequest,
  type LeaseParty,
  type PartyRole,
  type AddLeasePartyRequest,
  type LeaseValidationResponse,
  type LeaseInvoicePreview,
  type LeaseInvoicePreviewItem,
  type RentalFee,
} from '@/services/leaseApi'
import { rentalPaymentApi, type RentPayment, type PaymentMethod } from '@/services/rentalPaymentApi'
import ChequePaymentFields from '@/components/payments/ChequePaymentFields.vue'
import ClearPaymentDialog from '@/components/payments/ClearPaymentDialog.vue'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'
import { apiClient } from '@/services/apiClient'
import { renterApi } from '@/services/renterApi'
import { propertyApi } from '@/services/propertyApi'
import type { Renter } from '@/types/renter'
import GenerateRenterInvoiceModal from '@/components/invoices/GenerateRenterInvoiceModal.vue'
import LeasePaymentSummaryCard from '@/components/leases/LeasePaymentSummaryCard.vue'
import BulkImportWizard from '@/components/import/BulkImportWizard.vue'
import { paymentMethodApi } from '@/services/paymentMethodApi'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Sheet from '@/components/ui/sheet/Sheet.vue'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
useRolePermissions()
const authStore = useAuthStore()

const lease = ref<Lease | null>(null)
const isLoading = ref(true)
const error = ref<string | null>(null)
const activeLeaseTab = ref<'overview' | 'payments' | 'documents' | 'amendments' | 'transfers' | 'history'>('overview')
const leaseDetailTabs = computed(() => [
  { id: 'overview' as const, label: t('leases.detail.overview', 'Overview') },
  { id: 'payments' as const, label: t('leases.detail.payments', 'Payments') },
  { id: 'documents' as const, label: t('leases.detail.documents', 'Documents') },
  { id: 'amendments' as const, label: t('leases.amendments.title', 'Amendments') },
  { id: 'transfers' as const, label: t('leases.transfers.title', 'Transfers') },
  { id: 'history' as const, label: t('leases.detail.timeline', 'History') },
])

// Payments state for this lease
const allPayments = ref<RentPayment[]>([])
const payments = ref<RentPayment[]>([])
const isLoadingPayments = ref(false)
const paymentsError = ref<string | null>(null)
const leaseDocuments = ref<GeneratedDocument[]>([])
const isLoadingLeaseDocuments = ref(false)
const leaseDocumentsError = ref<string | null>(null)
const downloadingDocumentId = ref<string | null>(null)
const isTogglingAutoRenewal = ref(false)
const showCreatePaymentModal = ref(false)
// Legacy payments import wizard (PoC parity) — opens BulkImportWizard
// preselected to `renter_payments`.
const showLegacyImportWizard = ref(false)

// Lease-list CSV export was previously triggered from here too; removed in
// favor of having it live only on the Lease Dashboard (it exports ALL
// agency leases, not the single lease in view). See leaseExportApi.

// Unified flow: by default "Add rent payment" both creates AND records the
// payment in one step (Serge: "create then record" is just extra steps).
// When `scheduleForLater` is true, we revert to the legacy create-only flow
// so agencies can still register a pending invoice without recording money.
const scheduleForLater = ref(false)
const newPaymentMethod = ref<PaymentMethod>('wave')
const newPaymentChequeFields = ref<{ cheque_bank: string; cheque_number: string; cheque_scan_id?: string }>({
  cheque_bank: '',
  cheque_number: '',
  cheque_scan_id: undefined,
})
const newPaymentNotes = ref<string>('')
const showGenerateInvoiceModal = ref(false)
const newPaymentAmount = ref<string>('') // human amount in XOF (e.g. 500000) — what the renter actually paid
// Full period amount (rent + recurring fees) loaded from the invoice preview
// when the modal opens. Used as `amount_due` so a partial payment leaves a
// remaining balance instead of being silently treated as full payment of a
// smaller invoice.
const expectedPeriodAmount = ref<number>(0)
const newPaymentDueDate = ref<string>('') // YYYY-MM-DD

// Client-side pagination for payments
const paymentsPage = ref(1)
const paymentsPageSize = ref(10)
const paymentsTotalCount = ref(0)
const paymentsTotalPages = computed(() =>
  paymentsTotalCount.value > 0 ? Math.ceil(paymentsTotalCount.value / paymentsPageSize.value) : 0,
)
const paymentsFrom = computed(() =>
  paymentsTotalCount.value === 0 ? 0 : (paymentsPage.value - 1) * paymentsPageSize.value + 1,
)
const paymentsTo = computed(() =>
  Math.min(paymentsPage.value * paymentsPageSize.value, paymentsTotalCount.value),
)

const applyPaymentsPagination = () => {
  const start = (paymentsPage.value - 1) * paymentsPageSize.value
  const end = start + paymentsPageSize.value
  payments.value = allPayments.value.slice(start, end)
  paymentsTotalCount.value = allPayments.value.length
}

const isReceiptDocument = (doc: GeneratedDocument) => {
  const type = String(doc.document_type || '').toLowerCase()
  const number = String(doc.document_number || doc.number || '').toUpperCase()
  const title = String(doc.title || '').toUpperCase()
  return type === 'receipt' || number.startsWith('REC-') || title.startsWith('REC-')
}

const receiptDocuments = computed(() =>
  leaseDocuments.value
    .filter((doc) => isReceiptDocument(doc))
    .filter((doc) => {
      const paymentId = String(doc.related_entity || '').startsWith('payment:')
        ? String(doc.related_entity).slice('payment:'.length)
        : ''
      if (!paymentId) return true
      const payment = allPayments.value.find((p) => p.id === paymentId)
      // Hide receipt rows once the backing payment is refunded.
      return payment?.status !== 'refunded'
    }),
)

const otherLeaseDocuments = computed(() =>
  leaseDocuments.value.filter((doc) => !isReceiptDocument(doc)),
)

const syntheticReceiptDocuments = computed<GeneratedDocument[]>(() => {
  return allPayments.value
    .filter((payment) => ['paid', 'partial', 'overpaid'].includes(payment.status))
    .map((payment) => {
      const paymentDate = payment.paid_date || payment.updated_at || payment.due_date || ''
      const txRef = payment.external_transaction_id || payment.id.slice(-8).toUpperCase()
      return {
        id: `synthetic-receipt-${payment.id}`,
        document_id: `synthetic-receipt-${payment.id}`,
        document_number: `REC-${txRef}`,
        number: `REC-${txRef}`,
        document_type: 'receipt',
        title: t('leases.documents.receiptFromPayment', 'Receipt from payment record'),
        status: 'generated',
        generated_at: paymentDate,
        created_at: paymentDate,
        updated_at: paymentDate,
        related_entity: `payment:${payment.id}`,
      } as GeneratedDocument
    })
})

const combinedReceiptDocuments = computed<GeneratedDocument[]>(() => {
  // Only show real receipt documents from the backend — no synthetic fallbacks
  return receiptDocuments.value
})

const getDocumentDisplayNumber = (doc: GeneratedDocument) =>
  doc.document_number || doc.number || `DOC-${doc.id.slice(-8).toUpperCase()}`

const getDocumentDisplayDate = (doc: GeneratedDocument) =>
  doc.generated_at || doc.created_at || doc.updated_at || ''

const isSyntheticDocument = (doc: GeneratedDocument) =>
  String(doc.id || '').startsWith('synthetic-receipt-')

const isFileSourcedDocument = (doc: GeneratedDocument): boolean => {
  const flaggedAsFile = (doc as unknown as { _isFile?: boolean })._isFile === true
  return flaggedAsFile || String(doc.document_type || '').toLowerCase() === 'file'
}

const getPaymentForSyntheticDocument = (doc: GeneratedDocument): RentPayment | null => {
  if (!isSyntheticDocument(doc)) return null
  const prefix = 'synthetic-receipt-'
  const syntheticId = String(doc.id || '')
  const paymentId = syntheticId.startsWith(prefix) ? syntheticId.slice(prefix.length) : ''
  if (!paymentId) return null
  return allPayments.value.find((payment) => payment.id === paymentId) || null
}

const resolveGeneratedDocumentForPayment = (payment: RentPayment | null): GeneratedDocument | null => {
  if (!payment) return null
  const paymentRef = `payment:${payment.id}`
  const paidAt = new Date(payment.paid_date || payment.updated_at || payment.due_date || 0).getTime()
  const candidates = leaseDocuments.value.filter((doc) => !isSyntheticDocument(doc))
  if (candidates.length === 0) return null

  const byPaymentReceipt = candidates.find(
    (doc) => String(doc.related_entity || '') === paymentRef && isReceiptDocument(doc),
  )
  if (byPaymentReceipt) return byPaymentReceipt

  const byPaymentAny = candidates.find((doc) => String(doc.related_entity || '') === paymentRef)
  if (byPaymentAny) return byPaymentAny

  const receiptCandidates = candidates.filter((doc) => isReceiptDocument(doc))
  const sortedReceipts = [...receiptCandidates].sort((a, b) => {
    const aTime = new Date(getDocumentDisplayDate(a) || 0).getTime()
    const bTime = new Date(getDocumentDisplayDate(b) || 0).getTime()
    return bTime - aTime
  })
  const nearReceipt = sortedReceipts.find((doc) => {
    const t = new Date(getDocumentDisplayDate(doc) || 0).getTime()
    return Number.isFinite(t) && t >= paidAt - 5 * 60 * 1000
  })
  if (nearReceipt) return nearReceipt

  const sortedByTime = [...candidates].sort((a, b) => {
    const aTime = new Date(getDocumentDisplayDate(a) || 0).getTime()
    const bTime = new Date(getDocumentDisplayDate(b) || 0).getTime()
    return bTime - aTime
  })
  const near = sortedByTime.find((doc) => {
    const t = new Date(getDocumentDisplayDate(doc) || 0).getTime()
    return Number.isFinite(t) && t >= paidAt - 5 * 60 * 1000
  })
  return near || sortedReceipts[0] || sortedByTime[0] || null
}

const syntheticReceiptModalPayment = ref<RentPayment | null>(null)
const showSyntheticReceiptModal = ref(false)
const showPdfPreviewModal = ref(false)
const pdfPreviewUrl = ref('')
const pdfPreviewTitle = ref('')

const openSyntheticReceiptModal = (payment: RentPayment | null) => {
  syntheticReceiptModalPayment.value = payment
  showSyntheticReceiptModal.value = true
}

const openPdfPreviewModal = async (doc: GeneratedDocument) => {
  if (!doc.id) return
  let previewUrl = ''
  if (isFileSourcedDocument(doc)) {
    const fileResponse = await apiClient.get(`/files/${doc.id}/url`, {
      params: { expiry: 60 },
    })
    const fileData = fileResponse.data?.data || fileResponse.data
    previewUrl = String(fileData?.url || '')
  } else {
    previewUrl = await documentApi.getDocumentDownloadUrl(doc.id, doc)
  }
  if (!previewUrl) {
    throw new Error(t('documents.detail.noPreview', 'No preview available'))
  }
  pdfPreviewTitle.value = doc.title || getDocumentDisplayNumber(doc)
  pdfPreviewUrl.value = previewUrl
  showPdfPreviewModal.value = true
}

const getDocumentTypeLabel = (doc: GeneratedDocument) => {
  const type = String(doc.document_type || '').toLowerCase()
  if (type === 'receipt') return t('leases.documents.receipt', 'Receipt')
  if (type === 'invoice') return t('leases.documents.invoice', 'Invoice')
  if (type === 'lease') return t('leases.documents.lease', 'Lease')
  return type
    ? `${type.charAt(0).toUpperCase()}${type.slice(1)}`
    : t('common.notAvailable', 'N/A')
}

const toggleAutoRenewal = async () => {
  if (!lease.value?.id) return
  const currentVal = lease.value.lease_terms?.auto_renewal ?? false
  isTogglingAutoRenewal.value = true
  try {
    const updatedTerms = { ...(lease.value.lease_terms || {}), auto_renewal: !currentVal }
    await leaseApi.updateLease(lease.value.id, { lease_terms: updatedTerms })
    if (lease.value.lease_terms) {
      lease.value.lease_terms.auto_renewal = !currentVal
    } else {
      lease.value.lease_terms = { auto_renewal: !currentVal }
    }
    toast.success(
      !currentVal
        ? t('leases.detail.autoRenewalEnabled', 'Auto-renewal enabled')
        : t('leases.detail.autoRenewalDisabled', 'Auto-renewal disabled — lease will not auto-renew'),
    )
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.detail.autoRenewalFailed', 'Failed to update auto-renewal'))
  } finally {
    isTogglingAutoRenewal.value = false
  }
}

/** Strip a trailing file extension (e.g. ".pdf") for display so receipts
 *  don't render as "REC-012-2026.pdf" when the same row from /files has the
 *  extension and the /documents row doesn't. */
function stripDocExt(value: string | undefined | null): string {
  return String(value ?? '').replace(/\.[a-z0-9]+$/i, '')
}

const fetchLeaseDocuments = async (paymentIds: string[] = []) => {
  if (!leaseId.value || leaseId.value.length < 36) return
  isLoadingLeaseDocuments.value = true
  leaseDocumentsError.value = null
  try {
    // Only query documents by lease entity — receipts come from /files/ endpoint below
    let merged: GeneratedDocument[] = []
    try {
      const response = await documentApi.listDocuments({
        related_entity: `lease:${leaseId.value}`,
        limit: 100,
        sort_by: 'generated_at',
        sort_order: 'desc',
      })
      merged = response.documents || []
    } catch {
      // ignore
    }

    // Fallback/source parity with maagi-ui: include files attached to lease entity.
    // In some environments backend-generated receipts are surfaced via /files/entity/lease/:id.
    try {
      const filesResponse = await apiClient.get(`/files/entity/lease/${leaseId.value}`)
      const filesData = filesResponse.data?.data || filesResponse.data
      const files = filesData?.files || filesData || []
      for (const file of files) {
        const originalName = String(file.original_name || file.file_name || '')
        const upperName = originalName.toUpperCase()
        // Tag by filename prefix so the dedup fingerprint matches the document
        // returned by /documents (otherwise an invoice file from /files arrives
        // as document_type='file' and dedup keeps both, showing duplicate rows).
        const isReceipt = upperName.startsWith('REC-')
        const isInvoice = upperName.startsWith('INV-')
        const inferredType = isReceipt ? 'receipt' : isInvoice ? 'invoice' : 'file'
        merged.push({
          id: String(file.id || ''),
          document_id: String(file.id || ''),
          document_number: originalName,
          number: originalName,
          document_type: inferredType,
          title: originalName || t('leases.documents.file', 'Lease file'),
          status: 'generated',
          generated_at: String(file.created_at || ''),
          created_at: String(file.created_at || ''),
          updated_at: String(file.updated_at || ''),
          related_entity: `lease:${leaseId.value}`,
          _isFile: true, // Flag: this came from /files/ endpoint, use /files/:id/url for preview
          file_url: '',
        } as GeneratedDocument)
      }
    } catch {
      // Keep document endpoint results even if files endpoint is unavailable.
    }

    // Backend exposes the same receipt via /documents (document_number =
    // "REC-012-2026") AND /files (file_name = "REC-012-2026.pdf"). Strip
    // the ".pdf" suffix so they collapse into one entry. Date is rounded
    // to the minute to tolerate small drift between the two sources.
    const stripExt = (s: string) => s.replace(/\.[a-z0-9]+$/i, '')
    const seen = new Set<string>()
    const seenFingerprints = new Set<string>()
    const deduped: GeneratedDocument[] = []
    // Prefer real /documents entries (richer data) over /files entries —
    // they appear first because we appended files after the documents pass.
    for (const doc of merged) {
      const key = doc.id || doc.document_id
      const numberRaw = String(doc.document_number || doc.number || '').trim().toLowerCase()
      const titleRaw = String(doc.title || '').trim().toLowerCase()
      const number = stripExt(numberRaw)
      const title = stripExt(titleRaw)
      const when = String(getDocumentDisplayDate(doc) || '').slice(0, 16) // YYYY-MM-DDTHH:MM
      const type = String(doc.document_type || '').trim().toLowerCase()
      const fingerprint = `${type}|${number || title}|${when}`

      if (key && seen.has(key)) continue
      if (seenFingerprints.has(fingerprint)) continue

      if (key) seen.add(key)
      seenFingerprints.add(fingerprint)
      deduped.push(doc)
    }

    leaseDocuments.value = deduped.sort((a, b) => {
      const aTime = new Date(getDocumentDisplayDate(a) || 0).getTime()
      const bTime = new Date(getDocumentDisplayDate(b) || 0).getTime()
      return bTime - aTime
    })
  } catch (err: unknown) {
    const e = err as { message?: string }
    leaseDocumentsError.value =
      e?.message || t('leases.documents.loadFailed', 'Failed to load lease documents')
  } finally {
    isLoadingLeaseDocuments.value = false
  }
}

const openDocumentDetail = async (doc: GeneratedDocument) => {
  if (!doc.id) return
  if (isSyntheticDocument(doc)) {
    const payment = getPaymentForSyntheticDocument(doc)
    const resolved = resolveGeneratedDocumentForPayment(payment)
    if (resolved) {
      try {
        await openPdfPreviewModal(resolved)
        return
      } catch {
        // Fall through to metadata modal if preview fails.
      }
    }
    openSyntheticReceiptModal(payment)
    return
  }
  // File-sourced documents (from /files/ endpoint) or regular files
  if (isFileSourcedDocument(doc)) {
    try {
      await openPdfPreviewModal(doc)
    } catch (err: unknown) {
      const e = err as { message?: string }
      toast.error(e?.message || t('documents.detail.noPreview', 'No preview available'))
    }
    return
  }
  try {
    await openPdfPreviewModal(doc)
  } catch {
    await router.push({ name: 'document-detail', params: { id: doc.id } })
  }
}

const downloadDocument = async (doc: GeneratedDocument) => {
  if (!doc.id) return
  if (isSyntheticDocument(doc)) {
    toast.info(
      t(
        'leases.documents.syntheticHint',
        'Receipt metadata is available, but the generated document file is not yet linked by backend.',
      ),
    )
    return
  }
  downloadingDocumentId.value = doc.id
  try {
    let downloadUrl = ''
    if (isFileSourcedDocument(doc)) {
      const fileResponse = await apiClient.get(`/files/${doc.id}/url`, {
        params: { expiry: 60 },
      })
      const fileData = fileResponse.data?.data || fileResponse.data
      downloadUrl = String(fileData?.url || '')
    } else {
      downloadUrl = await documentApi.getDocumentDownloadUrl(doc.id, doc)
    }
    window.open(downloadUrl, '_blank', 'noopener')
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('documents.detail.downloadPdf', 'Failed to download PDF'))
  } finally {
    downloadingDocumentId.value = null
  }
}

const openGenerateReceiptFromSynthetic = async () => {
  const payment = syntheticReceiptModalPayment.value
  await router.push({
    name: 'generate-receipt',
    query: {
      leaseId: lease.value?.id || '',
      paymentId: payment?.id || '',
      amount: String(payment?.amount_paid?.amount || payment?.amount_due?.amount || 0),
      method: payment?.payment_method || '',
      date: payment?.paid_date || payment?.updated_at || new Date().toISOString(),
      transactionId: payment?.external_transaction_id || '',
    },
  })
}

// Record payment (process) and Refund
const paymentToProcess = ref<RentPayment | null>(null)
// Template ref for the payment summary card so we can refresh its KPIs
// (outstanding, arrears, collection rate) right after a payment / refund / cancel
// instead of leaving stale figures until the page reloads.
const paymentSummaryCardRef = ref<{ refresh: () => Promise<void> } | null>(null)
const paymentToRefund = ref<RentPayment | null>(null)

// Cheque clearance workflow (PoC parity). Until an operator clears the cheque,
// the amount is held in `payment.pending_amount` server-side; the FE surfaces
// a "Pending clearance" badge and gates the actions menu to Clear / Reverse.
const clearanceDialog = ref<{ payment: RentPayment; mode: 'clear' | 'reverse' } | null>(null)
const isSubmittingClearance = ref(false)

const processAmount = ref('')
const processMethod = ref<PaymentMethod>('wave')
const processChequeFields = ref<{ cheque_bank: string; cheque_number: string; cheque_scan_id?: string }>({
  cheque_bank: '',
  cheque_number: '',
  cheque_scan_id: undefined,
})
const processNotes = ref('')
const refundAmount = ref('')
const refundReason = ref('')
const isProcessingPayment = ref(false)
const isRefundingPayment = ref(false)

/** Effective paid amount for the refund modal (falls back to amount_due for paid payments when amount_paid is 0). */
const refundEffectivePaid = computed(() => {
  const p = paymentToRefund.value
  if (!p) return { amount: 0, currency: 'XOF' }
  const paidAmt = p.amount_paid?.amount ?? 0
  const currency = p.amount_paid?.currency ?? p.amount_due?.currency ?? 'XOF'
  if (paidAmt > 0) return { amount: paidAmt, currency }
  // Backend may not populate amount_paid on list; fall back to amount_due for paid/partial
  if (['paid', 'partial', 'overpaid'].includes(p.status)) return { amount: p.amount_due?.amount ?? 0, currency }
  return { amount: 0, currency }
})

// Lease parties state
const parties = ref<LeaseParty[]>([])
const isLoadingParties = ref(false)
const partiesError = ref<string | null>(null)
const showAddPartyModal = ref(false)
const showEditPartyModal = ref(false)
const editingParty = ref<LeaseParty | null>(null)
const addPartyForm = ref<AddLeasePartyRequest>({
  renter_id: '',
  role: 'co_renter',
  responsible_share: undefined,
  notes: '',
})
const editPartyRole = ref<PartyRole>('co_renter')
const editPartyShare = ref<number | ''>('')
const editPartyNotes = ref('')
const editPartyHasSigned = ref(false)
const renterSearchQuery = ref('')
const renterSearchResults = ref<Renter[]>([])
const isLoadingRenters = ref(false)

// Party detail side sheet
const showPartyDetail = ref(false)
const selectedParty = ref<LeaseParty | null>(null)

const openPartyDetail = (party: LeaseParty) => {
  selectedParty.value = party
  showPartyDetail.value = true
}

// Resolved display data when API only returns IDs
const leaseProperty = ref<{ id: string; title: string } | null>(null)
const partyRenterDetails = ref<Record<string, { first_name?: string; last_name?: string; email?: string }>>({})

const leaseId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => {
  if (!lease.value) {
    return [
      { label: t('leases.title', 'Lease Management'), path: '/lease-management' },
      { label: t('leases.detail.title', 'Lease Details') },
    ]
  }
  const leaseLabel = lease.value.lease_number?.trim()
    ? `${t('leases.detail.lease', 'Lease')} ${lease.value.lease_number}`
    : `${t('leases.detail.lease', 'Lease')} #${lease.value.id.slice(-8)}`
  return [
    { label: t('leases.title', 'Lease Management'), path: '/lease-management' },
    { label: getPropertyDisplayName(lease.value) },
    { label: leaseLabel },
  ]
})

// Header title: show a human-readable lease identifier instead of generic "Lease Details"
const primaryRenterName = computed(() => {
  const l = lease.value
  if (!l) return ''
  const primary = displayParties.value[0]
  if (primary) return getPartyDisplayName(primary)
  const name = (l.renter_name || '').trim()
  return name || ''
})

const leaseHeaderTitle = computed(() => {
  const l = lease.value
  if (!l) return t('leases.detail.title', 'Lease Details')

  const pieces: string[] = []
  const propertyName = getPropertyDisplayName(l)
  if (propertyName) pieces.push(propertyName)
  if (primaryRenterName.value) pieces.push(primaryRenterName.value)

  if (!pieces.length) {
    const leaseNumber = l.lease_number?.trim()
    return leaseNumber
      ? `${t('leases.detail.lease', 'Lease')} ${leaseNumber}`
      : `${t('leases.detail.lease', 'Lease')} #${l.id.slice(-8)}`
  }

  return pieces.join(' • ')
})

let receiptWs: WebSocket | null = null
let receiptWsReconnectTimer: ReturnType<typeof setTimeout> | null = null
let receiptRefreshTimer: ReturnType<typeof setTimeout> | null = null
const receiptWsReconnectAttempts = ref(0)
const receiptWsMaxReconnectAttempts = 5
const receiptWsReconnectDelay = 3000

const scheduleLeaseDocumentsRefresh = () => {
  if (receiptRefreshTimer) return
  receiptRefreshTimer = setTimeout(async () => {
    receiptRefreshTimer = null
    await fetchLeaseDocuments(allPayments.value.map((p) => p.id))
  }, 250)
}

const handleReceiptWsMessage = (rawData: string) => {
  const lines = rawData
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
  for (const line of lines) {
    try {
      const message = JSON.parse(line) as {
        type?: string
        topic?: string
        data?: { payload?: { related_entity?: string } | Record<string, unknown> } | Record<string, unknown>
      }
      if (message.type !== 'event' || message.topic !== 'document.generated') continue

      const payload = ((message.data as { payload?: Record<string, unknown> })?.payload ||
        message.data ||
        {}) as { related_entity?: string }
      const relatedEntity = String(payload.related_entity || '')
      if (!leaseId.value || !relatedEntity.includes(leaseId.value)) continue
      scheduleLeaseDocumentsRefresh()
    } catch {
      // Ignore malformed ws event lines.
    }
  }
}

const connectReceiptRealtime = () => {
  const token = authStore.accessToken
  if (!token || receiptWs) return

  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = import.meta.env.DEV
    ? `ws://localhost:8080/ws?token=${encodeURIComponent(token)}`
    : `${protocol}//${window.location.host}/ws?token=${encodeURIComponent(token)}`

  try {
    receiptWs = new WebSocket(wsUrl)
    receiptWs.onopen = () => {
      receiptWsReconnectAttempts.value = 0
      receiptWs?.send(JSON.stringify({ type: 'subscribe', topic: 'document.generated' }))
    }
    receiptWs.onmessage = (event) => handleReceiptWsMessage(String(event.data || ''))
    receiptWs.onclose = () => {
      receiptWs = null
      if (receiptWsReconnectAttempts.value < receiptWsMaxReconnectAttempts) {
        receiptWsReconnectAttempts.value++
        receiptWsReconnectTimer = setTimeout(connectReceiptRealtime, receiptWsReconnectDelay)
      }
    }
    receiptWs.onerror = () => {
      // onclose handles reconnect strategy.
    }
  } catch {
    receiptWs = null
  }
}

onMounted(async () => {
  connectReceiptRealtime()
  loadPaymentMethods() // non-blocking, populates picker from backend catalog
  await fetchLease()
  await fetchPayments()
  await fetchParties()
  await fetchAmendments()
  await fetchTransfers()
})

onUnmounted(() => {
  if (receiptWsReconnectTimer) {
    clearTimeout(receiptWsReconnectTimer)
    receiptWsReconnectTimer = null
  }
  if (receiptRefreshTimer) {
    clearTimeout(receiptRefreshTimer)
    receiptRefreshTimer = null
  }
  if (receiptWs) {
    receiptWs.close()
    receiptWs = null
  }
})

const fetchAmendments = async () => {
  if (!leaseId.value || leaseId.value.length < 36) return
  isLoadingAmendments.value = true
  amendmentsError.value = null
  try {
    leaseAmendments.value = await leaseApi.listAmendments(leaseId.value)
  } catch (err: unknown) {
    const e = err as { message?: string }
    amendmentsError.value = e?.message || t('leases.amendments.fetchFailed', 'Failed to load amendments')
    leaseAmendments.value = []
  } finally {
    isLoadingAmendments.value = false
  }
}

const openCreateAmendmentModal = () => {
  amendmentForm.value = {
    amendmentType: '',
    effectiveDate: new Date().toISOString().slice(0, 10),
    description: '',
    newRentAmount: '',
    newEndDate: '',
  }
  showCreateAmendmentModal.value = true
}

const canSubmitAmendment = computed(() => {
  if (!amendmentForm.value.amendmentType) return false
  if (!amendmentForm.value.effectiveDate) return false
  if (!amendmentForm.value.description.trim()) return false
  if (
    amendmentForm.value.amendmentType === 'rent_change' &&
    (!Number(amendmentForm.value.newRentAmount) || Number(amendmentForm.value.newRentAmount) <= 0)
  ) {
    return false
  }
  if (amendmentForm.value.amendmentType === 'term_extension' && !amendmentForm.value.newEndDate) {
    return false
  }
  return true
})

const submitCreateAmendment = async () => {
  if (!canSubmitAmendment.value || !lease.value) return
  isSubmittingAmendment.value = true
  try {
    await leaseApi.createAmendment(lease.value.id, {
      amendment_type: amendmentForm.value.amendmentType as AmendmentType,
      effective_date: amendmentForm.value.effectiveDate,
      description: amendmentForm.value.description.trim(),
      new_rent:
        amendmentForm.value.amendmentType === 'rent_change'
          ? {
              amount: Number(amendmentForm.value.newRentAmount),
              currency: lease.value.monthly_rent?.currency || 'XOF',
            }
          : undefined,
      new_end_date:
        amendmentForm.value.amendmentType === 'term_extension'
          ? amendmentForm.value.newEndDate
          : undefined,
    })
    toast.success(t('leases.amendments.createSuccess', 'Amendment created successfully'))
    showCreateAmendmentModal.value = false
    await fetchAmendments()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.amendments.createFailed', 'Failed to create amendment'))
  } finally {
    isSubmittingAmendment.value = false
  }
}

const viewAmendment = async (amendment: LeaseAmendment) => {
  if (!lease.value) return
  try {
    selectedAmendment.value = await leaseApi.getAmendment(lease.value.id, amendment.id)
  } catch {
    selectedAmendment.value = amendment
  }
  showAmendmentDetailsModal.value = true
}

const openEditAmendmentModal = (amendment: LeaseAmendment) => {
  selectedAmendment.value = amendment
  editAmendmentForm.value = {
    amendmentType: amendment.amendment_type,
    effectiveDate: amendment.effective_date ? String(amendment.effective_date).slice(0, 10) : '',
    description: amendment.description || '',
    newRentAmount: amendment.new_rent?.amount ? String(amendment.new_rent.amount) : '',
    newEndDate: amendment.new_end_date ? String(amendment.new_end_date).slice(0, 10) : '',
  }
  showEditAmendmentModal.value = true
}

const canSubmitEditAmendment = computed(() => {
  if (!editAmendmentForm.value.amendmentType) return false
  if (!editAmendmentForm.value.effectiveDate) return false
  if (!editAmendmentForm.value.description.trim()) return false
  if (
    editAmendmentForm.value.amendmentType === 'rent_change' &&
    (!Number(editAmendmentForm.value.newRentAmount) || Number(editAmendmentForm.value.newRentAmount) <= 0)
  ) {
    return false
  }
  if (
    editAmendmentForm.value.amendmentType === 'term_extension' &&
    !editAmendmentForm.value.newEndDate
  ) {
    return false
  }
  return true
})

const submitEditAmendment = async () => {
  if (!lease.value || !selectedAmendment.value || !canSubmitEditAmendment.value) return
  isUpdatingAmendment.value = true
  try {
    const payload: UpdateLeaseAmendmentRequest = {
      effective_date: editAmendmentForm.value.effectiveDate,
      description: editAmendmentForm.value.description.trim(),
      new_rent:
        editAmendmentForm.value.amendmentType === 'rent_change'
          ? {
              amount: Number(editAmendmentForm.value.newRentAmount),
              currency: lease.value.monthly_rent?.currency || 'XOF',
            }
          : undefined,
      new_end_date:
        editAmendmentForm.value.amendmentType === 'term_extension'
          ? editAmendmentForm.value.newEndDate
          : undefined,
    }
    await leaseApi.updateAmendment(lease.value.id, selectedAmendment.value.id, payload)
    toast.success(t('leases.amendments.updateSuccess', 'Amendment updated successfully'))
    showEditAmendmentModal.value = false
    await fetchAmendments()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.amendments.updateFailed', 'Failed to update amendment'))
  } finally {
    isUpdatingAmendment.value = false
  }
}

const deleteAmendment = async (amendment: LeaseAmendment) => {
  if (!lease.value) return
  const confirmed = await customConfirm(
    t(
      'leases.amendments.deleteMessage',
      'This action cannot be undone. The amendment record will be permanently removed.',
    ),
    {
      title: t('leases.amendments.deleteTitle', 'Delete amendment?'),
      confirmText: t('common.buttons.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
      type: 'danger',
    },
  )
  if (!confirmed) return

  isDeletingAmendment.value = true
  try {
    await leaseApi.deleteAmendment(lease.value.id, amendment.id)
    toast.success(t('leases.amendments.deleteSuccess', 'Amendment deleted successfully'))
    if (selectedAmendment.value?.id === amendment.id) {
      showAmendmentDetailsModal.value = false
      selectedAmendment.value = null
    }
    await fetchAmendments()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(
      e?.message ||
        t(
          'leases.amendments.deleteFailed',
          'Failed to delete amendment (backend may not expose DELETE endpoint yet)',
        ),
    )
  } finally {
    isDeletingAmendment.value = false
  }
}

const leaseTransfers = ref<LeaseTransfer[]>([])
const isLoadingTransfers = ref(false)
const transfersError = ref<string | null>(null)
const showCreateTransferModal = ref(false)
const isSubmittingTransfer = ref(false)
const showTransferDetailsModal = ref(false)
const showEditTransferModal = ref(false)
const selectedTransfer = ref<LeaseTransfer | null>(null)
const isUpdatingTransfer = ref(false)
const isTransferActionLoading = ref(false)
const showRejectTransferModal = ref(false)
const rejectTransferReason = ref('')
const transferRenterQuery = ref('')
const transferRenterResults = ref<Renter[]>([])
const isSearchingTransferRenter = ref(false)
const selectedTransferRenter = ref<Renter | null>(null)
const transferForm = ref<{
  toRenterId: string
  transferType: TransferType | ''
  effectiveDate: string
  description: string
  depositAction: DepositAction | ''
  newMonthlyRentAmount: string
  transferFeeAmount: string
}>({
  toRenterId: '',
  transferType: '',
  effectiveDate: '',
  description: '',
  depositAction: '',
  newMonthlyRentAmount: '',
  transferFeeAmount: '',
})
const editTransferForm = ref<{
  effectiveDate: string
  description: string
  depositAction: DepositAction | ''
  newMonthlyRentAmount: string
  transferFeeAmount: string
}>({
  effectiveDate: '',
  description: '',
  depositAction: '',
  newMonthlyRentAmount: '',
  transferFeeAmount: '',
})

const fetchTransfers = async () => {
  if (!leaseId.value || leaseId.value.length < 36) return
  isLoadingTransfers.value = true
  transfersError.value = null
  try {
    leaseTransfers.value = await leaseApi.listTransfers(leaseId.value)
  } catch (err: unknown) {
    const e = err as { message?: string }
    transfersError.value = e?.message || t('leases.transfers.fetchFailed', 'Failed to load transfers')
    leaseTransfers.value = []
  } finally {
    isLoadingTransfers.value = false
  }
}

const openCreateTransferModal = () => {
  transferForm.value = {
    toRenterId: '',
    transferType: '',
    effectiveDate: new Date().toISOString().slice(0, 10),
    description: '',
    depositAction: '',
    newMonthlyRentAmount: '',
    transferFeeAmount: '',
  }
  transferRenterQuery.value = ''
  transferRenterResults.value = []
  selectedTransferRenter.value = null
  showCreateTransferModal.value = true
}

const canSubmitTransfer = computed(() =>
  Boolean(
    selectedTransferRenter.value?.id &&
      transferForm.value.transferType &&
      transferForm.value.effectiveDate &&
      transferForm.value.description.trim(),
  ),
)

const currentLeaseRenterIds = computed(() => {
  const ids = new Set<string>()
  if (lease.value?.renter_id) ids.add(lease.value.renter_id)
  for (const party of displayParties.value) {
    if (party.renter_id) ids.add(party.renter_id)
  }
  return ids
})

const isCurrentLeaseRenter = (renterId?: string) =>
  Boolean(renterId && currentLeaseRenterIds.value.has(renterId))

const searchTransferRenters = async (query: string) => {
  const q = query.trim()
  if (q.length < 2) {
    transferRenterResults.value = []
    return
  }
  isSearchingTransferRenter.value = true
  try {
    const response = await renterApi.searchRenters({
      search_text: q,
      limit: 8,
      offset: 0,
      sort_by: 'created_at',
      sort_order: 'desc',
    })
    transferRenterResults.value = (response.data?.renters || []).filter(
      (r) => !isCurrentLeaseRenter(r.id),
    )
  } catch {
    transferRenterResults.value = []
  } finally {
    isSearchingTransferRenter.value = false
  }
}

const selectTransferRenter = (renter: Renter) => {
  if (isCurrentLeaseRenter(renter.id)) {
    toast.error(
      t(
        'leases.transfers.sameRenterError',
        'You cannot transfer to the current renter on this lease.',
      ),
    )
    return
  }
  selectedTransferRenter.value = renter
  transferForm.value.toRenterId = renter.id
  transferRenterQuery.value = `${renter.first_name || ''} ${renter.last_name || ''}`.trim() || renter.email || renter.id
  transferRenterResults.value = []
}

const clearSelectedTransferRenter = () => {
  selectedTransferRenter.value = null
  transferForm.value.toRenterId = ''
  transferRenterQuery.value = ''
  transferRenterResults.value = []
}

watch(
  () => transferRenterQuery.value,
  (value) => {
    if (selectedTransferRenter.value && value !== `${selectedTransferRenter.value.first_name || ''} ${selectedTransferRenter.value.last_name || ''}`.trim() && value !== selectedTransferRenter.value.email) {
      selectedTransferRenter.value = null
      transferForm.value.toRenterId = ''
    }
    void searchTransferRenters(value)
  },
)

const submitCreateTransfer = async () => {
  if (!canSubmitTransfer.value || !lease.value) return
  if (isCurrentLeaseRenter(transferForm.value.toRenterId.trim())) {
    toast.error(
      t(
        'leases.transfers.sameRenterError',
        'You cannot transfer to the current renter on this lease.',
      ),
    )
    return
  }
  isSubmittingTransfer.value = true
  try {
    await leaseApi.createTransfer(lease.value.id, {
      to_renter_id: transferForm.value.toRenterId.trim(),
      transfer_type: transferForm.value.transferType as TransferType,
      effective_date: transferForm.value.effectiveDate,
      description: transferForm.value.description.trim(),
      deposit_action: transferForm.value.depositAction
        ? (transferForm.value.depositAction as DepositAction)
        : undefined,
      new_monthly_rent:
        Number(transferForm.value.newMonthlyRentAmount) > 0
          ? {
              amount: Number(transferForm.value.newMonthlyRentAmount),
              currency: lease.value.monthly_rent?.currency || 'XOF',
            }
          : undefined,
      transfer_fee:
        Number(transferForm.value.transferFeeAmount) > 0
          ? {
              amount: Number(transferForm.value.transferFeeAmount),
              currency: lease.value.monthly_rent?.currency || 'XOF',
            }
          : undefined,
    })
    toast.success(t('leases.transfers.createSuccess', 'Transfer created successfully'))
    showCreateTransferModal.value = false
    await fetchTransfers()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.transfers.createFailed', 'Failed to create transfer'))
  } finally {
    isSubmittingTransfer.value = false
  }
}

const getTransferRenterLabel = (renterId?: string) => {
  if (!renterId) return '—'
  if (lease.value?.renter_id === renterId && primaryRenterName.value) return primaryRenterName.value
  const party = displayParties.value.find((p) => p.renter_id === renterId)
  if (party) return getPartyDisplayName(party)
  const details = partyRenterDetails.value[renterId]
  if (details) {
    const full = [details.first_name, details.last_name].filter(Boolean).join(' ').trim()
    return full || details.email || renterId.slice(0, 8)
  }
  return renterId.slice(0, 8)
}

const formatTransferType = (type?: string) =>
  t(`leases.transfers.types.${type || 'full_transfer'}`, (type || 'full_transfer').replace('_', ' '))

const viewTransfer = async (transfer: LeaseTransfer) => {
  if (!lease.value) return
  try {
    selectedTransfer.value = await leaseApi.getTransfer(lease.value.id, transfer.id)
  } catch {
    selectedTransfer.value = transfer
  }
  showTransferDetailsModal.value = true
}

const openEditTransferModal = (transfer: LeaseTransfer) => {
  selectedTransfer.value = transfer
  editTransferForm.value = {
    effectiveDate: transfer.effective_date ? String(transfer.effective_date).slice(0, 10) : '',
    description: transfer.description || '',
    depositAction: transfer.deposit_action || '',
    newMonthlyRentAmount: transfer.new_monthly_rent?.amount ? String(transfer.new_monthly_rent.amount) : '',
    transferFeeAmount: transfer.transfer_fee?.amount ? String(transfer.transfer_fee.amount) : '',
  }
  showEditTransferModal.value = true
}

const canSubmitEditTransfer = computed(() =>
  Boolean(editTransferForm.value.effectiveDate && editTransferForm.value.description.trim()),
)

const submitEditTransfer = async () => {
  if (!lease.value || !selectedTransfer.value || !canSubmitEditTransfer.value) return
  isUpdatingTransfer.value = true
  try {
    const payload: UpdateLeaseTransferRequest = {
      effective_date: editTransferForm.value.effectiveDate,
      description: editTransferForm.value.description.trim(),
      deposit_action: editTransferForm.value.depositAction || undefined,
      new_monthly_rent:
        Number(editTransferForm.value.newMonthlyRentAmount) > 0
          ? {
              amount: Number(editTransferForm.value.newMonthlyRentAmount),
              currency: lease.value.monthly_rent?.currency || 'XOF',
            }
          : undefined,
      transfer_fee:
        Number(editTransferForm.value.transferFeeAmount) > 0
          ? {
              amount: Number(editTransferForm.value.transferFeeAmount),
              currency: lease.value.monthly_rent?.currency || 'XOF',
            }
          : undefined,
    }
    await leaseApi.updateTransfer(lease.value.id, selectedTransfer.value.id, payload)
    toast.success(t('leases.transfers.updateSuccess', 'Transfer updated successfully'))
    showEditTransferModal.value = false
    await fetchTransfers()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.transfers.updateFailed', 'Failed to update transfer'))
  } finally {
    isUpdatingTransfer.value = false
  }
}

const approveTransfer = async (transfer: LeaseTransfer) => {
  if (!lease.value) return
  isTransferActionLoading.value = true
  try {
    await leaseApi.approveTransfer(lease.value.id, transfer.id)
    toast.success(t('leases.transfers.approveSuccess', 'Transfer approved'))
    await fetchTransfers()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.transfers.approveFailed', 'Failed to approve transfer'))
  } finally {
    isTransferActionLoading.value = false
  }
}

const startRejectTransfer = (transfer: LeaseTransfer) => {
  selectedTransfer.value = transfer
  rejectTransferReason.value = ''
  showRejectTransferModal.value = true
}

const submitRejectTransfer = async () => {
  if (!lease.value || !selectedTransfer.value || !rejectTransferReason.value.trim()) return
  isTransferActionLoading.value = true
  try {
    await leaseApi.rejectTransfer(lease.value.id, selectedTransfer.value.id, rejectTransferReason.value.trim())
    toast.success(t('leases.transfers.rejectSuccess', 'Transfer rejected'))
    showRejectTransferModal.value = false
    await fetchTransfers()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.transfers.rejectFailed', 'Failed to reject transfer'))
  } finally {
    isTransferActionLoading.value = false
  }
}

const cancelTransfer = async (transfer: LeaseTransfer) => {
  if (!lease.value) return
  const ok = await customConfirm(
    t('leases.transfers.cancelConfirm', 'Cancel this transfer request?'),
    {
      title: t('leases.transfers.cancel', 'Cancel transfer'),
      type: 'warning',
      confirmText: t('leases.transfers.cancel', 'Cancel transfer'),
      cancelText: t('common.buttons.keep', 'Keep'),
    },
  )
  if (!ok) return

  isTransferActionLoading.value = true
  try {
    await leaseApi.cancelTransfer(lease.value.id, transfer.id)
    toast.success(t('leases.transfers.cancelSuccess', 'Transfer cancelled'))
    await fetchTransfers()
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message || t('leases.transfers.cancelFailed', 'Failed to cancel transfer'))
  } finally {
    isTransferActionLoading.value = false
  }
}

const fetchLease = async () => {
  isLoading.value = true
  error.value = null

  // Validate lease ID format (should be a UUID)
  if (!leaseId.value || leaseId.value.length < 36) {
    error.value = t('leases.detail.invalidLeaseId', 'Invalid lease ID format')
    isLoading.value = false
    return
  }

  try {
    const raw = await leaseApi.getLeaseById(leaseId.value)
    // Normalize lease so status is always a string (API may omit or use different casing)
    const rawStatus = raw?.status != null ? String(raw.status).trim().toLowerCase() : ''
    const status = rawStatus || 'draft'
    lease.value = { ...raw, status } as Lease
  } catch (err: unknown) {
    console.error('Failed to fetch lease:', err)
    const e = err as { response?: { status?: number; data?: { message?: string; details?: string } }; message?: string }
    const errorMessage =
      e?.response?.data?.details || e?.response?.data?.message || e?.message || t('leases.detail.fetchError', 'Failed to load lease')
    error.value = errorMessage

    // If it's a 404 or invalid ID error, show a more user-friendly message
    if (e?.response?.status === 404 || errorMessage.toLowerCase().includes('invalid') || errorMessage.toLowerCase().includes('not found')) {
      error.value = t('leases.detail.leaseNotFound', 'Lease not found. The lease may have been deleted or you may not have permission to view it.')
    }
  } finally {
    isLoading.value = false
  }
  // Resolve property name when API only returned property_id
  if (lease.value?.property_id && !lease.value.property_name && !lease.value.property?.title?.trim() && !lease.value.property_code?.trim() && !lease.value.unit_number?.trim()) {
    try {
      const p = await propertyApi.getPropertyById(lease.value.property_id)
      leaseProperty.value = { id: p.id, title: p.title }
    } catch {
      leaseProperty.value = null
    }
  } else {
    leaseProperty.value = null
  }
}

/** Receipt PDF is generated asynchronously after POST /rental/payments/:id/process. maagi-ui remounts documents on `document.generated` WS; we poll until a new receipt row appears or timeout. */
const REFETCH_RECEIPT_MAX_ATTEMPTS = 3
const REFETCH_RECEIPT_DELAY_MS = 2000

async function refreshLeaseDocumentsUntilNewReceipt(previousReceiptCount: number): Promise<void> {
  let after = receiptDocuments.value.length
  let attempts = 0
  while (after <= previousReceiptCount && attempts < REFETCH_RECEIPT_MAX_ATTEMPTS) {
    await new Promise((r) => setTimeout(r, REFETCH_RECEIPT_DELAY_MS))
    await fetchLeaseDocuments(allPayments.value.map((p) => p.id))
    after = receiptDocuments.value.length
    attempts++
  }
}

// Payments table ordering (Serge: ascending by default with a toggle).
const paymentsSortOrder = ref<'asc' | 'desc'>('asc')
function sortAllPayments() {
  const dir = paymentsSortOrder.value === 'asc' ? 1 : -1
  allPayments.value = [...allPayments.value].sort((a, b) => {
    const byDue = (a.due_date || '').localeCompare(b.due_date || '') * dir
    if (byDue !== 0) return byDue
    return (a.created_at || '').localeCompare(b.created_at || '') * dir
  })
}
function togglePaymentsSortOrder() {
  paymentsSortOrder.value = paymentsSortOrder.value === 'asc' ? 'desc' : 'asc'
  sortAllPayments()
  paymentsPage.value = 1
  applyPaymentsPagination()
}

const fetchPayments = async () => {
  if (!leaseId.value || leaseId.value.length < 36) return
  isLoadingPayments.value = true
  paymentsError.value = null
  try {
    const response = await rentalPaymentApi.listPayments({
      lease_id: leaseId.value,
      page: 1,
      limit: 20,
    })
    allPayments.value = response.payments || []
    // Sort by due_date — ascending by default per Serge (issue #512 comment:
    // "make payments list ascending by previously discussed; add an option to
    // toggle but show asc by default"). The toggle below flips the order.
    // Tie-break on created_at so two payments with the same due_date keep a
    // stable chronological ordering.
    sortAllPayments()
    paymentsPage.value = 1
    applyPaymentsPagination()
    await fetchLeaseDocuments(allPayments.value.map((payment) => payment.id))
  } catch (err: unknown) {
    console.error('Failed to load lease payments:', err)
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    paymentsError.value =
      e?.message ||
      e?.response?.data?.details || e?.response?.data?.message || t('leases.payments.loadError', 'Failed to load payments for this lease')
    await fetchLeaseDocuments([])
  } finally {
    isLoadingPayments.value = false
  }
}

watch([paymentsPage, paymentsPageSize], () => {
  applyPaymentsPagination()
})

// Invoice preview: charge breakdown per payment month.
// Items + the backend-supplied total are stored alongside each other.
// Frontend never re-sums items into a total — the backend is the source
// of truth so when its preview math changes (e.g. fix to the
// recurring-fee double-count) the UI reflects it without any frontend
// change.
const chargeBreakdowns = ref<Record<string, LeaseInvoicePreviewItem[]>>({})
const chargeBreakdownTotals = ref<Record<string, { amount: number; currency: string }>>({})
const expandedPaymentId = ref<string | null>(null)
const isLoadingBreakdown = ref<Record<string, boolean>>({})

function getPaymentMonth(payment: RentPayment): string {
  if (!payment.due_date) return ''
  const d = new Date(payment.due_date)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

async function loadChargeBreakdown(payment: RentPayment) {
  if (expandedPaymentId.value === payment.id) {
    expandedPaymentId.value = null
    return
  }
  expandedPaymentId.value = payment.id
  const month = getPaymentMonth(payment)
  if (!month || chargeBreakdowns.value[payment.id]) return
  isLoadingBreakdown.value[payment.id] = true
  try {
    const preview = await leaseApi.getLeaseInvoicePreview(leaseId.value, month)
    if (preview?.items?.length) {
      chargeBreakdowns.value[payment.id] = preview.items
      // Cache the backend-supplied total so renderers don't sum items.
      if (preview.total_amount) {
        chargeBreakdownTotals.value[payment.id] = preview.total_amount
      }
    }
  } catch (err) {
    console.warn('Failed to load charge breakdown:', err)
  } finally {
    isLoadingBreakdown.value[payment.id] = false
  }
}

/** Preview's total_amount for a payment's period — used purely as a fallback when
 *  amount_due isn't on the row yet. Don't anchor "what the renter owes" on this:
 *  the backend preview currently double-counts recurring fees, so this number is
 *  inflated for any lease that has monthly fees. Use `paymentExpectedTotal` instead. */
function breakdownBackendTotal(paymentId: string): number {
  return chargeBreakdownTotals.value[paymentId]?.amount ?? 0
}

/** Source of truth for "what's owed on this row". Always prefer the payment's own
 *  `amount_due` (set when the row was created); fall back to the preview only when
 *  amount_due is missing/zero. This decouples the row's outstanding/total display
 *  from the preview's known double-count. */
function paymentExpectedTotal(payment: RentPayment): number {
  const dueAmount = payment.amount_due?.amount ?? 0
  if (dueAmount > 0) return dueAmount
  return breakdownBackendTotal(payment.id)
}

function getBreakdownItems(paymentId: string): LeaseInvoicePreviewItem[] {
  return chargeBreakdowns.value[paymentId] || []
}

/** Line amount = quantity × unit_price. Backend ships the unit price so the
 *  per-row display has to multiply by quantity to match the line total used
 *  in the invoice — otherwise prorated rent and any qty>1 line is wrong. */
function breakdownLineAmount(item: LeaseInvoicePreviewItem): number {
  const qty = Number(item.quantity ?? 1) || 1
  const unit = Number(item.unit_price?.amount ?? 0) || 0
  return qty * unit
}

/** True when the payment has covered less than what's actually owed on the row.
 *  Anchors on the row's own amount_due (true monthly obligation) — not the preview,
 *  which is currently inflated by the backend double-count bug. */
function isUnderpaid(payment: RentPayment): boolean {
  const expected = paymentExpectedTotal(payment)
  if (!expected) return false
  const paid = payment.amount_paid?.amount ?? 0
  return paid > 0 && paid < expected
}

/** Effective status string used for the badge — overrides backend 'paid' to
 *  'partial' when the breakdown shows the payment didn't cover everything. */
function effectivePaymentStatus(payment: RentPayment): RentPayment['status'] {
  if (payment.status === 'paid' && isUnderpaid(payment)) return 'partial'
  return payment.status
}

/** Outstanding balance after payment, against the row's actual amount_due. */
function outstandingAmount(payment: RentPayment): number {
  const total = paymentExpectedTotal(payment)
  if (!total) return 0
  return Math.max(0, total - (payment.amount_paid?.amount ?? 0))
}

/** "× 1.5" suffix shown only when quantity isn't a plain 1. Hides noise on
 *  whole-month rent lines but surfaces it for prorated months. */
function breakdownQtyLabel(item: LeaseInvoicePreviewItem): string {
  const qty = Number(item.quantity ?? 1)
  if (!Number.isFinite(qty) || qty === 1) return ''
  // Trim trailing zeros for cleaner formatting (1.50 → 1.5).
  const formatted = Number.isInteger(qty) ? String(qty) : qty.toString().replace(/\.?0+$/, '')
  return `× ${formatted}`
}

function localizedBreakdownDescription(
  item: LeaseInvoicePreviewItem,
  payment: RentPayment,
): string {
  return localizeChargeDescription({
    description: item.description,
    category: item.category,
    referenceDate: payment.due_date,
  })
}

const fetchParties = async () => {
  if (!leaseId.value || leaseId.value.length < 36) return
  isLoadingParties.value = true
  partiesError.value = null
  try {
    const response = await leaseApi.getLeaseParties(leaseId.value)
    parties.value = response.parties
    // Resolve renter names when API did not expand party.renter
    const details: Record<string, { first_name?: string; last_name?: string; email?: string }> = {}
    for (const party of response.parties) {
      const r = party.renter
      const hasName = r && (r.first_name || r.last_name || r.email)
      if (!hasName && party.renter_id) {
        try {
          const renter = await renterApi.getRenterById(party.renter_id)
          details[party.renter_id] = {
            first_name: renter.first_name,
            last_name: renter.last_name,
            email: renter.email,
          }
        } catch {
          // keep empty so we show "View renter" link
        }
      }
    }
    partyRenterDetails.value = details
  } catch (err: unknown) {
    console.error('Failed to load lease parties:', err)
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    partiesError.value =
      e?.message ||
      e?.response?.data?.details || e?.response?.data?.message || t('leases.parties.loadError', 'Failed to load parties for this lease')
  } finally {
    isLoadingParties.value = false
  }
}

const PARTY_ROLES = computed<{ value: PartyRole; label: string }[]>(() => [
  { value: 'primary_renter', label: t('leases.parties.roles.primary_renter', 'Primary Renter') },
  { value: 'co_renter', label: t('leases.parties.roles.co_renter', 'Co-Renter') },
  { value: 'occupant', label: t('leases.parties.roles.occupant', 'Occupant') },
  { value: 'guarantor', label: t('leases.parties.roles.guarantor', 'Guarantor') },
  { value: 'cosigner', label: t('leases.parties.roles.cosigner', 'Co-signer') },
  { value: 'authorized_agent', label: t('leases.parties.roles.authorized_agent', 'Authorized Agent') },
])

const getPartyRoleLabel = (role: string) => {
  const found = PARTY_ROLES.value.find((r) => r.value === role)
  return found ? found.label : role
}

const getPartyRoleBadgeClass = (role: string) => {
  const map: Record<string, string> = {
    primary_renter: 'bg-primary/20 text-primary',
    co_renter: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300',
    occupant: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300',
    guarantor: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300',
    cosigner: 'bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-300',
    authorized_agent: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300',
  }
  return map[role] ?? 'bg-muted text-muted-foreground'
}

const getPartyDisplayName = (party: LeaseParty): string => {
  if (party.renter_name) return party.renter_name
  const r = party.renter
  if (r && (r.first_name || r.last_name)) {
    return [r.first_name, r.last_name].filter(Boolean).join(' ')
  }
  if (r?.email) return r.email
  const resolved = partyRenterDetails.value[party.renter_id]
  if (resolved && (resolved.first_name || resolved.last_name)) {
    return [resolved.first_name, resolved.last_name].filter(Boolean).join(' ')
  }
  if (resolved?.email) return resolved.email
  return t('leases.parties.renter', 'Renter')
}

/** Build a synthetic primary-renter row from lease (used when primary is not in API parties). */
function buildPrimaryRenterFromLease(l: Lease): LeaseParty {
  const name = (l.renter_name || '').trim() || undefined
  return {
    id: `primary-${l.renter_id}`,
    lease_id: l.id,
    renter_id: l.renter_id,
    role: 'primary_renter' as const,
    renter: {
      id: l.renter_id,
      first_name: name ?? undefined,
      last_name: undefined,
      email: (l.renter_email || '').trim() || undefined,
    },
    has_signed: true,
    is_active: true,
    joined_at: l.start_date || l.created_at || '',
    created_at: l.created_at || '',
    updated_at: l.updated_at || '',
  } as LeaseParty
}

/** Parties to show: always include primary renter (from lease or API), then other parties. Backend may not return primary in GET /parties. */
const displayParties = computed(() => {
  const l = lease.value
  const apiParties = parties.value

  // Primary: from lease (synthetic) when lease has renter_id
  const primaryFromLease = l?.renter_id ? buildPrimaryRenterFromLease(l) : null

  if (apiParties.length === 0) {
    return primaryFromLease ? [primaryFromLease] : []
  }

  // See if API already includes the primary renter (by renter_id)
  const primaryInApi = apiParties.find((p) => p.renter_id === l?.renter_id)
  const primaryRow = primaryInApi ?? primaryFromLease
  const others = apiParties.filter((p) => p.renter_id !== l?.renter_id)

  return primaryRow ? [primaryRow, ...others] : others
})

const isPrimaryFromLease = (party: LeaseParty) => String(party.id).startsWith('primary-')

const openAddPartyModal = () => {
  addPartyForm.value = { renter_id: '', role: 'co_renter', responsible_share: undefined, notes: '' }
  renterSearchQuery.value = ''
  renterSearchResults.value = []
  showAddPartyModal.value = true
}

const searchRenters = async () => {
  const q = renterSearchQuery.value.trim()
  if (!q || q.length < 2) {
    renterSearchResults.value = []
    return
  }
  isLoadingRenters.value = true
  try {
    const response = await renterApi.getRenters({ search: q, page_size: 20 })
    renterSearchResults.value = response.data.renters ?? []
  } catch {
    renterSearchResults.value = []
  } finally {
    isLoadingRenters.value = false
  }
}

const selectRenterForParty = (renter: Renter) => {
  addPartyForm.value.renter_id = renter.id
  renterSearchQuery.value = `${renter.first_name ?? ''} ${renter.last_name ?? ''}`.trim() || renter.email
  renterSearchResults.value = []
}

const handleAddParty = async () => {
  if (!lease.value || !addPartyForm.value.renter_id) {
    toast.error(t('leases.parties.selectRenter', 'Please select a renter'))
    return
  }
  try {
    isLoadingParties.value = true
    await leaseApi.addLeaseParty(leaseId.value, {
      renter_id: addPartyForm.value.renter_id,
      role: addPartyForm.value.role,
      responsible_share: addPartyForm.value.responsible_share ?? undefined,
      notes: addPartyForm.value.notes || undefined,
    })
    toast.success(t('leases.parties.added', 'Party added to lease'))
    showAddPartyModal.value = false
    await fetchParties()
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error(e?.response?.data?.details ?? e?.response?.data?.message ?? e?.message ?? t('leases.parties.addFailed', 'Failed to add party'))
  } finally {
    isLoadingParties.value = false
  }
}

const openEditPartyModal = (party: LeaseParty) => {
  editingParty.value = party
  editPartyRole.value = party.role
  editPartyShare.value = party.responsible_share ?? ''
  editPartyNotes.value = party.notes ?? ''
  editPartyHasSigned.value = party.has_signed
  showEditPartyModal.value = true
}

const handleEditParty = async () => {
  if (!lease.value || !editingParty.value) return
  try {
    isLoadingParties.value = true
    await leaseApi.updateLeaseParty(leaseId.value, editingParty.value.id, {
      role: editPartyRole.value,
      responsible_share: editPartyShare.value === '' ? undefined : Number(editPartyShare.value),
      notes: editPartyNotes.value || undefined,
      has_signed: editPartyHasSigned.value,
    })
    toast.success(t('leases.parties.updated', 'Party updated'))
    showEditPartyModal.value = false
    editingParty.value = null
    await fetchParties()
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error(e?.response?.data?.details ?? e?.response?.data?.message ?? e?.message ?? t('leases.parties.updateFailed', 'Failed to update party'))
  } finally {
    isLoadingParties.value = false
  }
}

const handleRemoveParty = async (party: LeaseParty) => {
  if (!lease.value) return
  const confirmed = await customConfirm(
    t('leases.parties.removeConfirm', 'Remove this party from the lease? They will be marked as inactive.'),
    {
      title: t('leases.parties.removeTitle', 'Remove Party'),
      type: 'danger',
      confirmText: t('common.buttons.remove', 'Remove'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    },
  )
  if (!confirmed) return
  try {
    isLoadingParties.value = true
    await leaseApi.removeLeaseParty(leaseId.value, party.id)
    toast.success(t('leases.parties.removed', 'Party removed from lease'))
    await fetchParties()
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error(e?.response?.data?.details ?? e?.response?.data?.message ?? e?.message ?? t('leases.parties.removeFailed', 'Failed to remove party'))
  } finally {
    isLoadingParties.value = false
  }
}

const handleBack = () => {
  router.push('/lease-management')
}

const handleEdit = () => {
  router.push(`/lease-management/${leaseId.value}/edit`)
}

// Lease lifecycle state
const showSignModal = ref(false)
const signContractUrl = ref('')
const showTerminateModal = ref(false)
const terminateReason = ref('')
const terminateDate = ref('')
const showCancelModal = ref(false)
const cancelReason = ref('')
const showRenewModal = ref(false)
const renewEndDate = ref('')
const renewRentAmount = ref<string>('')
/** Dismissible banner shown after redirect from renew action (query renewal=1). */
const showRenewalDraftBanner = ref(true)
const showValidateModal = ref(false)
const validationResult = ref<LeaseValidationResponse | null>(null)
const isLifecycleSubmitting = ref(false)
/** Shown when activation fails (e.g. start date in future); lets user go to Edit and retry. */
const showActivateErrorModal = ref(false)
const activateErrorMessage = ref('')

// Normalize status for lifecycle checks (API may return different casing or omit; treat missing as draft)
const leaseStatus = computed(() => {
  const s = String(lease.value?.status ?? '').toLowerCase().trim()
  return s || 'draft'
})

const canSign = computed(() => {
  const s = leaseStatus.value
  return s === 'draft' || s === 'pending'
})
const canActivate = computed(() => leaseStatus.value === 'pending')
const canTerminate = computed(() => leaseStatus.value === 'active')
const canCancel = computed(() => {
  const s = leaseStatus.value
  return s === 'draft' || s === 'pending'
})
const canRenew = computed(() => {
  const s = leaseStatus.value
  return s === 'active' || s === 'expired'
})

const openSignModal = () => {
  signContractUrl.value = lease.value?.signed_contract_url || lease.value?.contract_url || ''
  showSignModal.value = true
}
const submitSign = async () => {
  if (!lease.value?.id || !signContractUrl.value.trim()) {
    toast.error(t('leases.lifecycle.signUrlRequired', 'Contract URL is required'))
    return
  }
  isLifecycleSubmitting.value = true
  try {
    await leaseApi.signLease(lease.value.id, { signed_contract_url: signContractUrl.value.trim() })
    showSignModal.value = false
    signContractUrl.value = ''
    await fetchLease()
  } catch {
    // toast handled in leaseApi
  } finally {
    isLifecycleSubmitting.value = false
  }
}

const handleActivate = async () => {
  if (!lease.value?.id) return
  const confirmed = await customConfirm(
    t(
      'leases.lifecycle.activateConfirm',
      'Activate this lease? It will become active, the unit will be marked as rented, and the renter will see it on their portal.'
    ),
    {
      title: t('leases.lifecycle.activateTitle', 'Activate Lease'),
      type: 'default',
      confirmText: t('common.buttons.activate', 'Activate'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) return
  isLifecycleSubmitting.value = true
  showActivateErrorModal.value = false
  activateErrorMessage.value = ''
  try {
    await leaseApi.activateLease(lease.value.id, { skipErrorToast: true })
    await fetchLease()
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string; details?: string } } }
    const data = e?.response?.data
    const message = data?.message ?? ''
    const details = data?.details != null ? String(data.details) : ''
    const full = details ? `${message}: ${details}` : message
    const isStartDateError =
      /before start date|cannot activate lease before|activate.*start date/i.test(full)
    activateErrorMessage.value = isStartDateError
      ? t('leases.lifecycle.activateFailedStartDateBody', 'The lease start date is in the future. Set the start date to today or earlier, then try activating again.')
      : full || t('leases.lifecycle.activateFailedGeneric', 'Activation failed. Check lease details and try again.')
    showActivateErrorModal.value = true
  } finally {
    isLifecycleSubmitting.value = false
  }
}

const closeActivateErrorModalAndEdit = () => {
  showActivateErrorModal.value = false
  activateErrorMessage.value = ''
  handleEdit()
}

const openTerminateModal = () => {
  const end = lease.value?.end_date ? new Date(lease.value.end_date) : new Date()
  terminateDate.value = end.toISOString().slice(0, 10)
  terminateReason.value = ''
  showTerminateModal.value = true
}
const submitTerminate = async () => {
  if (!lease.value?.id || !terminateReason.value.trim()) {
    toast.error(t('leases.lifecycle.terminateReasonRequired', 'Termination reason is required'))
    return
  }
  if (!terminateDate.value) {
    toast.error(t('leases.lifecycle.terminateDateRequired', 'Termination date is required'))
    return
  }
  isLifecycleSubmitting.value = true
  try {
    const termDate = terminateDate.value.includes('T') ? terminateDate.value : `${terminateDate.value}T00:00:00Z`
    await leaseApi.terminateLease(lease.value.id, {
      reason: terminateReason.value.trim(),
      termination_date: termDate,
    })
    showTerminateModal.value = false
    terminateReason.value = ''
    terminateDate.value = ''
    await fetchLease()
  } catch {
    //
  } finally {
    isLifecycleSubmitting.value = false
  }
}

const openCancelModal = () => {
  cancelReason.value = ''
  showCancelModal.value = true
}
const submitCancel = async () => {
  if (!lease.value?.id || !cancelReason.value.trim()) {
    toast.error(t('leases.lifecycle.cancelReasonRequired', 'Cancellation reason is required'))
    return
  }
  isLifecycleSubmitting.value = true
  try {
    await leaseApi.cancelLease(lease.value.id, { reason: cancelReason.value.trim() })
    showCancelModal.value = false
    cancelReason.value = ''
    await fetchLease()
  } catch {
    //
  } finally {
    isLifecycleSubmitting.value = false
  }
}

const openRenewModal = () => {
  const currentEnd = lease.value?.end_date ? new Date(lease.value.end_date) : new Date()
  renewEndDate.value = new Date(currentEnd.getTime() + 365 * 24 * 60 * 60 * 1000).toISOString().slice(0, 10)
  renewRentAmount.value = lease.value?.monthly_rent?.amount ? String(lease.value.monthly_rent.amount) : ''
  showRenewModal.value = true
}
const submitRenew = async () => {
  if (!lease.value?.id || !renewEndDate.value) {
    toast.error(t('leases.lifecycle.renewEndDateRequired', 'New end date is required'))
    return
  }
  const currentLeaseId = lease.value.id
  isLifecycleSubmitting.value = true
  try {
    const endRfc = renewEndDate.value.includes('T') ? renewEndDate.value : `${renewEndDate.value}T23:59:59Z`

    // Capture the source lease's rental_conditions BEFORE the renewal call,
    // so we can carry them forward on the new lease afterwards. Backend's
    // RenewLease endpoint currently does NOT copy rental_conditions to the
    // renewed lease — see Serge's gap noted in lease_service.go RenewLease.
    // This frontend workaround issues a follow-up UpdateLease with the
    // preserved fees so recurring charges (maintenance, utilities, etc.)
    // are not silently dropped on renewal.
    const sourceRentalConditions = lease.value.rental_conditions as
      | { fees?: { recurring_fees?: Array<{ frequency?: string; [k: string]: unknown }> } }
      | undefined
    const sourceRecurringFees = (sourceRentalConditions?.fees?.recurring_fees ?? []) as Array<{
      frequency?: string
      [k: string]: unknown
    }>
    const hasRecurringFeesToCarry = sourceRecurringFees.length > 0

    const renewedLease = await leaseApi.renewLease(lease.value.id, {
      new_end_date: endRfc,
      new_monthly_rent:
        renewRentAmount.value && Number(renewRentAmount.value) > 0
          ? { amount: Number(renewRentAmount.value), currency: lease.value.monthly_rent?.currency || 'XOF' }
          : undefined,
    })

    // Carry-forward step. Best-effort: if it fails the renewal still
    // succeeded, we just surface a non-blocking warning so the user can
    // re-enter the charges manually on the new lease.
    if (hasRecurringFeesToCarry && renewedLease?.id) {
      try {
        await leaseApi.updateLease(renewedLease.id, {
          rental_conditions: {
            ...(sourceRentalConditions ?? {}),
            fees: {
              ...(sourceRentalConditions?.fees ?? {}),
              // Cast: source comes from backend Lease.rental_conditions which
              // is loosely typed as Record<string, unknown>; we trust shape.
              recurring_fees: sourceRecurringFees as unknown as RentalFee[],
            },
          },
        })
        toast.success(
          t(
            'leases.lifecycle.renewalChargesCarried',
            'Recurring charges carried over to the renewed lease.',
          ),
        )
      } catch {
        toast.error(
          t(
            'leases.lifecycle.renewalChargesCarryFailed',
            'Renewal succeeded, but recurring charges could not be carried over. Add them manually on the new lease.',
          ),
        )
      }
    }

    // If backend created a new lease record for the renewal, redirect to it so user sees the draft.
    if (renewedLease.id && renewedLease.id !== currentLeaseId) {
      await router.push({
        name: 'lease-detail',
        params: { id: renewedLease.id },
        query: { renewal: '1' },
      })
    } else {
      // Otherwise, just update the current lease state in-place.
      lease.value = renewedLease
    }
    showRenewModal.value = false
    renewEndDate.value = ''
    renewRentAmount.value = ''
  } catch {
    //
  } finally {
    isLifecycleSubmitting.value = false
  }
}

// Validate button hidden (API may not support or not applicable for terminated leases)
const _handleValidate = async () => {
  if (!lease.value?.id) return
  try {
    validationResult.value = await leaseApi.validateLease(lease.value.id)
    showValidateModal.value = true
  } catch (err) {
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    toast.error(e?.response?.data?.details || e?.response?.data?.message || e?.message || t('leases.lifecycle.validateFailed', 'Validation failed'))
  }
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  const cur = currency || 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

const formatAmount = (amount: number) => {
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** Returns { prefix, value } so the template can style currency unit lighter and value semibold with tabular-nums */
const formatCurrencyParts = (amount: number, currency: string = 'XOF') => {
  const formatted = formatCurrency(amount, currency)
  const match = formatted.match(/^([^\d]+)([\d\s,]+)$/)
  if (match && match[1] != null && match[2] != null) return { prefix: match[1].trim(), value: match[2].trim() }
  return { prefix: '', value: formatted }
}

const monthlyRentParts = computed(() =>
  formatCurrencyParts(lease.value?.monthly_rent?.amount ?? 0, lease.value?.monthly_rent?.currency ?? 'XOF')
)
const securityDepositParts = computed(() =>
  formatCurrencyParts(lease.value?.security_deposit?.amount ?? 0, lease.value?.security_deposit?.currency ?? 'XOF')
)

/**
 * Recurring monthly fees pulled from `rental_conditions.fees.recurring_fees`
 * (e.g. maintenance, utilities). Backend serializes these via the lease's
 * RentalConditions.Fees structure. Filter to monthly frequency so we display
 * the per-month amount the renter actually pays alongside base rent.
 */
const recurringCharges = computed(() => {
  const rc = lease.value?.rental_conditions as
    | { fees?: { recurring_fees?: Array<{ name?: string; amount?: { amount?: number; currency?: string }; frequency?: string }> } }
    | undefined
  const fees = rc?.fees?.recurring_fees ?? []
  return fees.filter((f) => (f?.frequency ?? 'monthly') === 'monthly' && f?.amount?.amount)
})

const recurringChargesTotal = computed(() => {
  return recurringCharges.value.reduce((sum, f) => sum + (f.amount?.amount ?? 0), 0)
})

const totalMonthlyChargesParts = computed(() => {
  const currency = lease.value?.monthly_rent?.currency ?? 'XOF'
  // Prefer backend-computed total when present; otherwise derive from rent + recurring fees.
  const backendTotal = lease.value?.total_monthly_charges?.amount
  const rent = lease.value?.monthly_rent?.amount ?? 0
  const total = backendTotal ?? rent + recurringChargesTotal.value
  return formatCurrencyParts(total, currency)
})

// Backend's total_monthly_charges sums rent + ALL extras (recurring_fees,
// amenity fees, parking, pet, storage). Trigger the "Total Monthly" header
// whenever that total exceeds bare monthly_rent — covers every flavour of
// extra charge, not just the structured recurring_fees array. Falls back to
// the array length when total_monthly_charges isn't sent.
const hasExtraMonthlyCharges = computed(() => {
  const rent = lease.value?.monthly_rent?.amount ?? 0
  const total = lease.value?.total_monthly_charges?.amount ?? 0
  if (total > rent) return true
  return recurringCharges.value.length > 0 && recurringChargesTotal.value > 0
})

/** Total of every extra monthly charge (rent vs total_monthly_charges).
 *  Prefer the backend total — covers all the legacy surcharge fields
 *  (parking, pet, storage, amenity) plus structured recurring_fees. */
const extraMonthlyChargesTotal = computed(() => {
  const rent = lease.value?.monthly_rent?.amount ?? 0
  const total = lease.value?.total_monthly_charges?.amount ?? 0
  if (total > rent) return total - rent
  return recurringChargesTotal.value
})

/** Subtitle shown under the "Total Monthly" hero metric — e.g.
 *  "Rent 6 700 + 400 in fees". Built here to keep the template simple
 *  and dodge i18next-vue + vue-tsc's interpolation type quirks. */
const monthlyMetricSubtitle = computed(() => {
  const rent = formatAmount(lease.value?.monthly_rent?.amount ?? 0)
  const fees = formatAmount(extraMonthlyChargesTotal.value)
  return t('leases.detail.rentPlusFees', {
    rent,
    fees,
    defaultValue: 'Rent {{rent}} + {{fees}} in fees',
  } as { rent: string; fees: string; defaultValue: string })
})

/**
 * Display label for `lease_terms.payment_frequency`. Backend often returns
 * an empty string for legacy leases — fall back to the conventional
 * "Monthly" since rent is configured as a monthly amount.
 */
const paymentFrequencyLabel = computed(() => {
  const raw = (lease.value?.lease_terms?.payment_frequency || '').toString().trim().toLowerCase()
  const map: Record<string, string> = {
    monthly: t('common.monthly', 'Monthly'),
    quarterly: t('common.quarterly', 'Quarterly'),
    annually: t('common.annually', 'Annually'),
    weekly: t('common.weekly', 'Weekly'),
    biweekly: t('common.biweekly', 'Bi-weekly'),
  }
  return map[raw] ?? t('common.monthly', 'Monthly')
})

/**
 * Renders the lease's payment_day as e.g. "1 of each month". Falls back to
 * day 1 when the field is missing/zero so we never display "0 of each month".
 */
const dueDateLabel = computed(() => {
  const day = Number(lease.value?.lease_terms?.payment_day ?? 1) || 1
  return t('leases.detail.dueDateValue', { day, defaultValue: `${day} of each month` })
})
// --- Lease duration computations ---
const leaseDuration = computed(() => {
  const l = lease.value
  if (!l?.start_date || !l?.end_date) return null
  const start = new Date(l.start_date)
  const end = new Date(l.end_date)
  if (isNaN(start.getTime()) || isNaN(end.getTime())) return null
  const now = new Date()

  // Total duration
  const totalMs = end.getTime() - start.getTime()
  const totalDays = Math.max(0, Math.round(totalMs / (1000 * 60 * 60 * 24)))
  const totalMonths = Math.round(totalDays / 30.44)
  const totalYears = Math.floor(totalMonths / 12)
  const remainderMonths = totalMonths % 12

  // Elapsed
  const elapsedMs = Math.min(now.getTime(), end.getTime()) - start.getTime()
  const elapsedDays = Math.max(0, Math.round(elapsedMs / (1000 * 60 * 60 * 24)))

  // Remaining
  const remainingMs = Math.max(0, end.getTime() - now.getTime())
  const remainingDays = Math.round(remainingMs / (1000 * 60 * 60 * 24))
  const remainingMonths = Math.round(remainingDays / 30.44)

  // Progress percentage (clamped 0-100)
  const progress = totalMs > 0 ? Math.min(100, Math.max(0, Math.round((elapsedMs / totalMs) * 100))) : 0

  // Human-readable total duration string
  let durationLabel = ''
  if (totalYears > 0 && remainderMonths > 0) {
    durationLabel = `${totalYears}y ${remainderMonths}m`
  } else if (totalYears > 0) {
    durationLabel = `${totalYears}y`
  } else if (totalMonths > 0) {
    durationLabel = `${totalMonths}m`
  } else {
    durationLabel = `${totalDays}d`
  }

  // Status-aware label
  const isExpired = now > end
  const hasNotStarted = now < start

  return {
    totalDays,
    totalMonths,
    totalYears,
    remainderMonths,
    elapsedDays,
    remainingDays,
    remainingMonths,
    progress,
    durationLabel,
    isExpired,
    hasNotStarted,
  }
})

const leaseIdShort = computed(() => lease.value?.id.slice(-8) ?? '')
const leaseDisplayLabel = computed(() =>
  lease.value?.lease_number?.trim() ? `Lease ${lease.value.lease_number}` : `#${leaseIdShort.value}`,
)
const copyLeaseId = async () => {
  if (!lease.value?.id) return
  try {
    await navigator.clipboard.writeText(lease.value.id)
    toast.success(t('leases.detail.idCopied', 'Lease ID copied to clipboard'))
  } catch {
    toast.error(t('leases.detail.copyFailed', 'Failed to copy'))
  }
}

/** Primary property label: name from lease, resolved property, code/unit, or fallback for link */
const getPropertyDisplayName = (lease: Lease): string => {
  if (lease.property_name?.trim()) {
    return lease.property_name.trim()
  }
  if (lease.property?.title?.trim()) {
    return lease.property.title.trim()
  }
  if (leaseProperty.value && lease.property_id === leaseProperty.value.id && leaseProperty.value.title?.trim()) {
    return leaseProperty.value.title.trim()
  }
  if (lease.property_code?.trim()) {
    return lease.property_code.trim()
  }
  if (lease.unit_number?.trim()) {
    return `${t('leases.table.unit', 'Unit')} ${lease.unit_number.trim()}`
  }
  if (lease.property_id) {
    return t('leases.detail.propertyView', 'Property')
  }
  return '—'
}

/** Secondary line: code + unit, or address hint */
const getPropertySubline = (lease: Lease): string => {
  const code = lease.property_code?.trim()
  const unit = lease.unit_number?.trim()
  if (code && unit) {
    return `${code} · ${t('leases.table.unit', 'Unit')} ${unit}`
  }
  if (code) {
    return code
  }
  if (unit) {
    return `${t('leases.table.unit', 'Unit')} ${unit}`
  }
  return ''
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-700',
    pending: 'bg-yellow-100 text-yellow-700',
    active: 'bg-green-100 text-green-700',
    expired: 'bg-red-100 text-red-700',
    terminated: 'bg-red-100 text-red-800',
    cancelled: 'bg-zinc-100 text-zinc-600',
  }
  return statusMap[status.toLowerCase()] || 'bg-zinc-100 text-zinc-700'
}

/**
 * PoC parity: cheques in clearance_status='pending' shouldn't render as Paid
 * even when the backend reports `paid` on the legacy `status` field — they
 * supersede the legacy status pill so the row carries ONE clear signal.
 * Reversed payments get a separate pill too.
 */
function isPendingClearance(payment: RentPayment): boolean {
  return payment.clearance_status === 'pending'
}
function isReversed(payment: RentPayment): boolean {
  return payment.clearance_status === 'reversed'
}
function clearancePillLabel(payment: RentPayment): string | null {
  if (isPendingClearance(payment)) return t('leases.payments.clearance.badgePending', 'Pending clearance')
  if (isReversed(payment)) return t('leases.payments.clearance.badgeReversed', 'Reversed')
  return null
}
function clearancePillClass(payment: RentPayment): string {
  if (isPendingClearance(payment)) return 'bg-amber-50 text-amber-800 ring-1 ring-amber-200 dark:bg-amber-900/20 dark:text-amber-300 dark:ring-amber-800/60'
  if (isReversed(payment)) return 'bg-rose-50 text-rose-700 ring-1 ring-rose-200 dark:bg-rose-900/20 dark:text-rose-300 dark:ring-rose-800/60'
  return ''
}
/** Amount staged for clearance but not yet credited to amount_paid. */
function pendingClearanceAmount(payment: RentPayment): number {
  if (!isPendingClearance(payment)) return 0
  // Backend writes the staged cheque amount to pending_amount; fall back to
  // amount_due when the field is absent on older records.
  if (typeof payment.pending_amount === 'number' && payment.pending_amount > 0) return payment.pending_amount
  return payment.amount_due?.amount ?? 0
}

const getPaymentStatusBadgeClass = (status: RentPayment['status']) => {
  const statusMap: Record<RentPayment['status'], string> = {
    pending: 'bg-yellow-100 text-yellow-700',
    partial: 'bg-primary-100 text-primary-700',
    paid: 'bg-green-100 text-green-700',
    overpaid: 'bg-sky-100 text-sky-700',
    overdue: 'bg-red-100 text-red-700',
    cancelled: 'bg-zinc-100 text-zinc-600',
    refunded: 'bg-purple-100 text-purple-700',
    failed: 'bg-red-100 text-red-800',
  }
  return statusMap[status] || 'bg-zinc-100 text-zinc-700'
}

const leaseAmendments = ref<LeaseAmendment[]>([])
const isLoadingAmendments = ref(false)
const amendmentsError = ref<string | null>(null)
const showCreateAmendmentModal = ref(false)
const isSubmittingAmendment = ref(false)
const showAmendmentDetailsModal = ref(false)
const showEditAmendmentModal = ref(false)
const selectedAmendment = ref<LeaseAmendment | null>(null)
const isUpdatingAmendment = ref(false)
const isDeletingAmendment = ref(false)
const amendmentForm = ref<{
  amendmentType: AmendmentType | ''
  effectiveDate: string
  description: string
  newRentAmount: string
  newEndDate: string
}>({
  amendmentType: '',
  effectiveDate: '',
  description: '',
  newRentAmount: '',
  newEndDate: '',
})
const editAmendmentForm = ref<{
  amendmentType: AmendmentType | ''
  effectiveDate: string
  description: string
  newRentAmount: string
  newEndDate: string
}>({
  amendmentType: '',
  effectiveDate: '',
  description: '',
  newRentAmount: '',
  newEndDate: '',
})

type LeaseTimelineEvent = {
  id: string
  title: string
  description?: string
  date: string
  tone: 'default' | 'success' | 'warning' | 'danger'
}

const leaseTimelineEvents = computed<LeaseTimelineEvent[]>(() => {
  if (!lease.value) return []
  const rows: LeaseTimelineEvent[] = []
  const l = lease.value

  if (l.created_at) {
    rows.push({
      id: `lease-created-${l.id}`,
      title: t('leases.detail.timelineEvents.leaseCreated', 'Lease created'),
      description: l.lease_number || `#${l.id.slice(-8).toUpperCase()}`,
      date: l.created_at,
      tone: 'default',
    })
  }
  if (l.start_date) {
    rows.push({
      id: `lease-start-${l.id}`,
      title: t('leases.detail.timelineEvents.leaseStarted', 'Lease started'),
      date: l.start_date,
      tone: 'success',
    })
  }
  if (l.status === 'terminated' && l.end_date) {
    rows.push({
      id: `lease-term-${l.id}`,
      title: t('leases.detail.timelineEvents.leaseTerminated', 'Lease terminated'),
      date: l.end_date,
      tone: 'danger',
    })
  } else if (l.status === 'expired' && l.end_date) {
    rows.push({
      id: `lease-expired-${l.id}`,
      title: t('leases.detail.timelineEvents.leaseExpired', 'Lease expired'),
      date: l.end_date,
      tone: 'warning',
    })
  }
  if (l.status === 'renewed') {
    rows.push({
      id: `lease-renewed-${l.id}`,
      title: t('leases.detail.timelineEvents.leaseRenewed', 'Lease renewed'),
      date: l.updated_at || l.end_date || l.start_date,
      tone: 'default',
    })
  }

  for (const payment of allPayments.value) {
    if (payment.status === 'paid' || payment.status === 'partial' || payment.status === 'overpaid') {
      rows.push({
        id: `payment-paid-${payment.id}`,
        title: t('leases.detail.timelineEvents.paymentReceived', 'Payment received'),
        description: formatCurrency(payment.amount_paid?.amount ?? 0, payment.amount_paid?.currency ?? 'XOF'),
        date: payment.paid_date || payment.updated_at || payment.due_date,
        tone: 'success',
      })
    } else if (payment.status === 'overdue') {
      rows.push({
        id: `payment-overdue-${payment.id}`,
        title: t('leases.detail.timelineEvents.paymentOverdue', 'Payment overdue'),
        description: formatCurrency(payment.amount_due?.amount ?? 0, payment.amount_due?.currency ?? 'XOF'),
        date: payment.due_date,
        tone: 'danger',
      })
    } else if (payment.status === 'pending') {
      rows.push({
        id: `payment-pending-${payment.id}`,
        title: t('leases.detail.timelineEvents.paymentDue', 'Payment due'),
        description: formatCurrency(payment.amount_due?.amount ?? 0, payment.amount_due?.currency ?? 'XOF'),
        date: payment.due_date,
        tone: 'warning',
      })
    }
  }

  return rows.sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime())
})

const relativeTime = (dateValue: string) => {
  const d = new Date(dateValue)
  const now = new Date()
  const diffMs = now.getTime() - d.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)
  if (diffMs < 0) return t('common.future', 'Upcoming')
  if (diffMins < 1) return t('common.justNow', 'Just now')
  if (diffMins < 60) return `${diffMins}m`
  if (diffHours < 24) return `${diffHours}h`
  return `${diffDays}d`
}

const openCreatePaymentModal = async () => {
  // Default to the lease's true monthly obligation. We use `lease.total_monthly_charges`
  // (rent + monthly recurring fees, counted once) as the source of truth — it matches
  // the lease detail header and what the renter actually owes for a clean period.
  //
  // Note: we previously overlaid this with `invoice-preview.total_amount`, but the
  // backend preview currently double-counts recurring fees (each one is included in
  // the rent line AND appended as its own line). That produced inflated prefills like
  // 370 000 for a lease whose real monthly is 360 000. Once the backend bug is fixed
  // we can reintroduce the preview overlay to capture period-specific carryovers.
  const iso = new Date().toISOString()
  const datePart = iso.split('T')[0] || ''
  newPaymentDueDate.value = datePart
  scheduleForLater.value = false
  newPaymentMethod.value = 'wave'
  newPaymentChequeFields.value = { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined }
  newPaymentNotes.value = ''
  const periodAmount = lease.value?.total_monthly_charges?.amount
    ?? lease.value?.monthly_rent?.amount
    ?? 0
  expectedPeriodAmount.value = periodAmount
  newPaymentAmount.value = periodAmount ? String(periodAmount) : ''
  showCreatePaymentModal.value = true
}

// Payment method picker is now driven by the backend's payment-method
// catalog (GET /payments/methods, PR #474). Falls back to a static list
// when the endpoint isn't reachable so the form stays usable.
const STATIC_PAYMENT_METHODS_FALLBACK: { value: PaymentMethod; label: string }[] = [
  { value: 'cash', label: t('leases.detail.paymentMethods.cash', 'Cash') },
  { value: 'bank_transfer', label: t('leases.detail.paymentMethods.bank_transfer', 'Bank transfer') },
  { value: 'bank_deposit', label: t('leases.detail.paymentMethods.bank_deposit', 'Bank Deposit') },
  { value: 'orange_money', label: t('leases.detail.paymentMethods.orange_money', 'Orange Money') },
  { value: 'moov_money', label: t('leases.detail.paymentMethods.moov_money', 'Moov Money') },
  { value: 'wave', label: t('leases.detail.paymentMethods.wave', 'Wave') },
  { value: 'mtn_momo', label: t('leases.detail.paymentMethods.mtn_momo', 'MTN Mobile Money') },
  { value: 'check', label: t('leases.detail.paymentMethods.check', 'Cheque') },
  { value: 'card', label: t('leases.detail.paymentMethods.card', 'Card') },
  { value: 'other', label: t('leases.detail.paymentMethods.other', 'Other') },
]

const PAYMENT_METHODS = ref<{ value: PaymentMethod; label: string }[]>(STATIC_PAYMENT_METHODS_FALLBACK)

async function loadPaymentMethods() {
  try {
    const items = await paymentMethodApi.listPaymentMethods()
    if (items.length === 0) return
    const isFr = (i18next.language || 'en').toLowerCase().startsWith('fr')
    PAYMENT_METHODS.value = items.map((m) => ({
      value: m.code,
      // Prefer the backend's localized label; fall back to existing i18n key
      // so older translation work stays effective.
      label: (isFr ? m.label_fr : m.label_en) ||
        t(`leases.detail.paymentMethods.${m.code}`, isFr ? m.label_fr : m.label_en),
    }))
  } catch (err) {
    console.warn('Payment methods endpoint unavailable, using static fallback:', err)
  }
}

/**
 * OCR returned data from a cheque scan. Auto-fill the Amount Received field
 * if it's still at the default (or empty) so the user can confirm rather than
 * retype. Notes get a tiny breadcrumb if a payer name was extracted.
 */
function onChequeOcrExtracted(payload: { amount?: number; date?: string; payer?: string }) {
  const dueAmount = paymentToProcess.value?.amount_due?.amount ?? 0
  const currentAmount = Number(processAmount.value)
  if (payload.amount && (currentAmount === 0 || currentAmount === dueAmount)) {
    processAmount.value = String(Math.round(payload.amount))
  }
  if (payload.payer && !processNotes.value.trim()) {
    processNotes.value = payload.payer
  }
}

// Per product decision (Serge, May 2026): the Record Payment modal does not
// fetch or display the invoice-preview breakdown. The renter owes a single
// `amount_due` — itemized lines belong on the formal invoice document, not
// on the recording flow. Anchoring on payment.amount_due also sidesteps any
// preview-side double-counting from older backend versions.
const openProcessPaymentModal = (payment: RentPayment) => {
  paymentToProcess.value = payment
  const due = payment.amount_due
  processAmount.value = String(due?.amount ?? 0)
  processMethod.value = 'wave'
  processChequeFields.value = { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined }
  processNotes.value = ''
}

const openRefundModal = (payment: RentPayment) => {
  paymentToRefund.value = payment
  // Backend may not populate amount_paid on list; fall back to amount_due for paid/partial payments
  const paidAmt = payment.amount_paid?.amount
  const effectivePaid = (paidAmt && paidAmt > 0)
    ? paidAmt
    : (['paid', 'partial', 'overpaid'].includes(payment.status) ? (payment.amount_due?.amount ?? 0) : 0)
  refundAmount.value = String(effectivePaid)
  refundReason.value = ''
}

/** Open the clearance dialog in either Clear or Reverse mode. */
function openClearancePending(payment: RentPayment, mode: 'clear' | 'reverse') {
  clearanceDialog.value = { payment, mode }
}
function closeClearanceDialog() {
  clearanceDialog.value = null
  isSubmittingClearance.value = false
}

/** Submit handler for ClearPaymentDialog — calls backend, refreshes payments + summary. */
async function handleClearanceSubmit(payload: { reference?: string; reason?: string; notes?: string }) {
  if (!clearanceDialog.value) return
  const { payment, mode } = clearanceDialog.value
  isSubmittingClearance.value = true
  try {
    if (mode === 'clear') {
      if (!payload.reference) return
      await rentalPaymentApi.clearPayment(payment.id, payload.reference, payload.notes)
      toast.success(
        t('leases.payments.clearance.clearSuccess', 'Cheque marked as cleared. The amount now counts as paid.'),
        { timeout: 4000 },
      )
    } else {
      if (!payload.reason) return
      await rentalPaymentApi.reversePayment(payment.id, payload.reason, payload.notes)
      toast.success(
        t('leases.payments.clearance.reverseSuccess', 'Payment reversed.'),
        { timeout: 4000 },
      )
    }
    closeClearanceDialog()
    await fetchPayments()
    await paymentSummaryCardRef.value?.refresh?.()
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : t('leases.payments.clearance.failed', 'Action failed. Please try again.')
    toast.error(msg, { timeout: 6000 })
  } finally {
    isSubmittingClearance.value = false
  }
}

const handleProcessPayment = async () => {
  const payment = paymentToProcess.value
  if (!payment) return
  const amount = Number(processAmount.value)
  const currency = payment.amount_due?.currency ?? 'XOF'
  if (!amount || amount <= 0) {
    toast.error(t('leases.payments.processAmountRequired', 'Please enter a valid amount received.'))
    return
  }
  // Cheque payments require bank + number.
  if (processMethod.value === 'check') {
    if (!processChequeFields.value.cheque_bank.trim() || !processChequeFields.value.cheque_number.trim()) {
      toast.error(t('features.payments.cheque.fieldsRequired', 'Please fill in the cheque bank and number.'))
      return
    }
  }
  // Transaction ID is now auto-generated as `${METHOD}-${epoch}` to match
  // the OG POC. Backend requires the field; frontend no longer asks the
  // user for it.
  const txnId = `${processMethod.value.toUpperCase()}-${Date.now()}`
  const receiptCountBefore = receiptDocuments.value.length
  isProcessingPayment.value = true
  try {
    await rentalPaymentApi.processPayment(payment.id, {
      amount_paid: { amount, currency },
      payment_method: processMethod.value,
      transaction_id: txnId,
      payment_notes: processNotes.value.trim() || undefined,
      ...(processMethod.value === 'check'
        ? {
            cheque_bank: processChequeFields.value.cheque_bank.trim() || undefined,
            cheque_number: processChequeFields.value.cheque_number.trim() || undefined,
            cheque_scan_id: processChequeFields.value.cheque_scan_id,
          }
        : {}),
    })
    toast.success(t('leases.payments.processSuccess', 'Payment recorded successfully.'))

    // Auto-generate rent receipt for this payment (best-effort)
    let newReceiptId: string | null = null
    try {
      const receiptRes = await apiClient.post(`/rental/documents/rent-receipt/${payment.id}`)
      const receiptData = receiptRes.data?.data || receiptRes.data
      const receiptId = receiptData?.document_id || receiptData?.id
      if (receiptId) {
        newReceiptId = String(receiptId)
        toast.success(t('leases.payments.receiptGenerated', 'Receipt generated successfully.'))
      }
    } catch (receiptErr) {
      console.warn('Auto receipt generation failed (can be generated manually):', receiptErr)
    }

    paymentToProcess.value = null
    await fetchPayments()
    paymentSummaryCardRef.value?.refresh()

    // Receipt generation completes server-side, but the documents list is
    // eventually consistent — the new receipt may not be indexed when
    // fetchPayments() ran above. Reported by client: "I have to refresh
    // before the doc shows after recording payment." Retry the document
    // fetch a few times until the new receipt appears (or we run out of
    // attempts), so the user sees it without manually reloading.
    if (newReceiptId) {
      const targetId = newReceiptId
      const baseline = receiptCountBefore
      for (let i = 0; i < 4; i++) {
        await new Promise((r) => setTimeout(r, 500 + i * 250))
        await fetchLeaseDocuments(allPayments.value.map((p) => p.id))
        const seen =
          leaseDocuments.value.some((d) => String(d.id) === targetId || String(d.document_id) === targetId) ||
          receiptDocuments.value.length > baseline
        if (seen) break
      }
    }
  } catch (err: unknown) {
    const e = err as { message?: string }
    toast.error(e?.message ?? t('leases.payments.processFailed', 'Failed to record payment.'))
  } finally {
    isProcessingPayment.value = false
  }
}

const handleRefund = async () => {
  const payment = paymentToRefund.value
  if (!payment) return
  const amount = Number(refundAmount.value)
  const currency = refundEffectivePaid.value.currency
  if (!amount || amount <= 0) {
    toast.error(t('leases.payments.refundAmountRequired', 'Please enter a valid refund amount.'))
    return
  }
  if (!refundReason.value.trim()) {
    toast.error(t('leases.payments.refundReasonRequired', 'Please provide a reason for the refund.'))
    return
  }
  const paidAmount = refundEffectivePaid.value.amount
  if (amount > paidAmount) {
    toast.error(t('leases.payments.refundExceedsPaid', 'Refund amount cannot exceed amount paid.'))
    return
  }
  isRefundingPayment.value = true
  try {
    await rentalPaymentApi.refundPayment(payment.id, {
      refund_amount: { amount, currency },
      reason: refundReason.value.trim(),
    })
    toast.success(t('leases.payments.refundSuccess', 'Refund processed successfully.'))
    paymentToRefund.value = null
    await fetchPayments()
    await fetchLeaseDocuments(allPayments.value.map((p) => p.id))
    paymentSummaryCardRef.value?.refresh()
  } catch (err: unknown) {
    const e = err as { message?: string }
    // Show user-friendly hint (backend may return 500 until refund handler is fixed)
    toast.error(
      e?.message?.trim()
        ? `${e.message} ${t('leases.payments.refundTryLater', 'Please try again later or contact support.')}`
        : t('leases.payments.refundUnavailableHint', 'Refund is temporarily unavailable. Please try again later or contact support.'),
    )
  } finally {
    isRefundingPayment.value = false
  }
}

const handleCreatePayment = async () => {
  if (!lease.value) return
  const amountNumber = Number(newPaymentAmount.value)
  if (!amountNumber || amountNumber <= 0) {
    toast.error(t('leases.payments.invalidAmount', 'Please enter a valid amount for the payment.'))
    return
  }
  if (!newPaymentDueDate.value) {
    toast.error(t('leases.payments.missingDueDate', 'Please select a due date for the payment.'))
    return
  }

  try {
    isLoadingPayments.value = true
    // API expects minor units (cents) – Rental docs say \"amount\" in minor units
    const cents = Math.round(amountNumber)
    // API expects RFC3339 datetime; convert YYYY-MM-DD to midnight UTC
    const dueDateRfc3339 =
      newPaymentDueDate.value.includes('T')
        ? newPaymentDueDate.value
        : `${newPaymentDueDate.value}T00:00:00Z`
    const currency = lease.value.monthly_rent?.currency || 'XOF'
    // Recording: amount_due = full period (rent + fees), amount_paid =
    // what the user typed. This way a 200k payment against a 690k period
    // is correctly stored as partial (paid < due), not as a fully paid
    // 200k invoice.
    // Scheduling: amount_due = what the user typed (drafting an expected
    // payment for that exact amount).
    const amountDue = !scheduleForLater.value && expectedPeriodAmount.value > 0
      ? expectedPeriodAmount.value
      : cents

    const created = await rentalPaymentApi.createPayment({
      lease_id: lease.value.id,
      amount_due: {
        amount: amountDue,
        currency,
      },
      due_date: dueDateRfc3339,
    })

    // Default path: also record the payment as received in the same submit
    // so agents don't have to do a second click. "Schedule for later" leaves
    // it as pending (the legacy create-only behaviour).
    if (!scheduleForLater.value) {
      // Cheque payments require bank + number — same validation as the
      // standalone process modal.
      if (newPaymentMethod.value === 'check') {
        if (!newPaymentChequeFields.value.cheque_bank.trim() || !newPaymentChequeFields.value.cheque_number.trim()) {
          toast.error(t('features.payments.cheque.fieldsRequired', 'Please fill in the cheque bank and number.'))
          return
        }
      }
      const txnId = `${newPaymentMethod.value.toUpperCase()}-${Date.now()}`
      await rentalPaymentApi.processPayment(created.id, {
        amount_paid: { amount: cents, currency },
        payment_method: newPaymentMethod.value,
        transaction_id: txnId,
        payment_notes: newPaymentNotes.value.trim() || undefined,
        ...(newPaymentMethod.value === 'check'
          ? {
              cheque_bank: newPaymentChequeFields.value.cheque_bank.trim() || undefined,
              cheque_number: newPaymentChequeFields.value.cheque_number.trim() || undefined,
              cheque_scan_id: newPaymentChequeFields.value.cheque_scan_id,
            }
          : {}),
      })
      toast.success(t('leases.payments.processSuccess', 'Payment recorded successfully.'))
    } else {
      toast.success(t('leases.payments.created', 'Payment created successfully.'))
    }

    showCreatePaymentModal.value = false
    await fetchPayments()
    paymentSummaryCardRef.value?.refresh()
  } catch (err: unknown) {
    console.error('Failed to create payment:', err)
    const e = err as { response?: { data?: { details?: string; message?: string } }; message?: string }
    toast.error(e?.response?.data?.details || e?.response?.data?.message || e?.message || t('leases.payments.createFailed', 'Failed to create payment'))
  } finally {
    isLoadingPayments.value = false
  }
}
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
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

    <!-- Error State -->
    <div v-else-if="error" class="text-center py-12">
      <div class="max-w-md mx-auto">
        <AlertCircle class="w-16 h-16 text-red-600 dark:text-red-400 mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-foreground mb-2">
          {{ t('leases.detail.errorTitle', 'Error Loading Lease') }}
        </h3>
        <p class="text-red-600 dark:text-red-400 mb-6">{{ error }}</p>
        <button
          @click="handleBack"
          class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-foreground bg-background border border-border rounded-lg hover:bg-accent transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('common.buttons.back', 'Back') }}
        </button>
      </div>
    </div>

    <!-- Lease Detail -->
    <div v-else-if="lease" class="max-w-7xl mx-auto">
      <!-- Renewal draft banner: shown when user was just redirected here after creating a renewal -->
      <div
        v-if="route.query.renewal === '1' && showRenewalDraftBanner"
        class="mb-6 flex items-start gap-3 rounded-xl border border-primary-200 bg-primary-50/80 p-4 dark:border-primary-800 dark:bg-primary-700/20"
      >
        <Icon icon="mdi:file-document-check" class="mt-0.5 h-5 w-5 shrink-0 text-primary dark:text-primary-400" />
        <div class="min-w-0 flex-1">
          <p class="text-sm font-medium text-primary-700 dark:text-primary-200">
            {{ t('leases.renewal.draftBannerTitle', 'Renewal draft created') }}
          </p>
          <p class="mt-0.5 text-sm text-primary-700 dark:text-primary-300">
            {{ t('leases.renewal.draftBannerBody', 'You are editing the new lease. Complete and activate it when ready.') }}
          </p>
        </div>
        <RouterLink
          v-if="lease.renewed_from_lease_id"
          :to="{ name: 'lease-detail', params: { id: lease.renewed_from_lease_id } }"
          class="shrink-0 inline-flex items-center gap-1.5 rounded-lg border border-primary-300 bg-white px-3 py-2 text-sm font-medium text-primary-700 hover:bg-primary-100 dark:border-primary-700 dark:bg-slate-800 dark:text-primary-200 dark:hover:bg-primary-900/40"
        >
          {{ t('leases.renewal.viewPreviousLease', 'View previous lease') }}
          <Icon icon="mdi:open-in-new" :size="14" />
        </RouterLink>
        <button
          type="button"
          :aria-label="t('common.close', 'Close')"
          class="shrink-0 rounded p-1 text-primary hover:bg-primary-200/50 dark:text-primary-400 dark:hover:bg-primary-700/50"
          @click="showRenewalDraftBanner = false"
        >
          <Icon icon="mdi:close" class="h-4 w-4" />
        </button>
      </div>
      <!-- Renewed lease banner: old lease is closed; direct user to find the new lease -->
      <div
        v-else-if="leaseStatus === 'renewed'"
        class="mb-6 flex items-center gap-3 rounded-xl border border-slate-200 bg-slate-50/80 p-4 dark:border-slate-700 dark:bg-slate-800/40"
      >
        <Icon icon="mdi:information-outline" class="h-5 w-5 shrink-0 text-slate-500 dark:text-slate-400" />
        <div class="min-w-0 flex-1">
          <p class="text-sm font-medium text-foreground">
            {{ t('leases.renewal.renewedBannerTitle', 'This lease was renewed') }}
          </p>
          <p class="mt-0.5 text-sm text-muted-foreground">
            {{
              lease.renewed_to_lease_id
                ? t('leases.renewal.renewedBannerBodyWithLink', 'Open the new lease to continue.')
                : t('leases.renewal.renewedBannerBody', 'The new lease is in the lease list. You can view it there.')
            }}
          </p>
        </div>
        <RouterLink
          v-if="lease.renewed_to_lease_id"
          :to="{ name: 'lease-detail', params: { id: lease.renewed_to_lease_id } }"
          class="shrink-0 inline-flex items-center gap-1.5 rounded-lg border border-primary-300 bg-primary-50 px-3 py-2 text-sm font-medium text-primary-700 hover:bg-primary-100 dark:border-primary-700 dark:bg-primary-900/30 dark:text-primary-200 dark:hover:bg-primary-900/50"
        >
          {{ t('leases.renewal.openNewLease', 'Open new lease') }}
          <Icon icon="mdi:open-in-new" :size="14" />
        </RouterLink>
        <RouterLink
          v-else
          :to="{ name: 'lease-management' }"
          class="shrink-0 inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
        >
          {{ t('leases.renewal.viewLeaseList', 'View lease list') }}
          <Icon icon="mdi:open-in-new" :size="14" />
        </RouterLink>
      </div>
      <!-- Renewed-from link: this draft is a renewal of a previous lease -->
      <div
        v-else-if="lease.renewed_from_lease_id"
        class="mb-6 flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50/50 py-2.5 pl-4 pr-3 dark:border-slate-700 dark:bg-slate-800/30"
      >
        <Icon icon="mdi:history" class="h-4 w-4 shrink-0 text-slate-500" />
        <span class="text-sm text-muted-foreground">{{ t('leases.renewal.renewedFrom', 'Renewal of') }}</span>
        <RouterLink
          :to="{ name: 'lease-detail', params: { id: lease.renewed_from_lease_id } }"
          class="text-sm font-medium text-primary hover:underline"
        >
          {{ t('leases.renewal.previousLease', 'previous lease') }}
        </RouterLink>
      </div>

      <!-- Consolidated Profile Header — Enterprise layout (mirrors OwnerDetailPage) -->
      <div class="bg-white dark:bg-card border border-slate-100 dark:border-slate-700 rounded-xl p-4 sm:p-6 mb-6 shadow-sm">
        <div class="flex flex-col gap-4">
          <!-- Row 1: Icon, Title + Badges, Action Bar -->
          <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
            <div class="flex items-start gap-3 sm:gap-4 flex-1 min-w-0">
              <!-- Lease icon -->
              <div class="w-14 h-14 rounded-full bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center shrink-0 text-primary-700 dark:text-primary-400">
                <FileText class="w-7 h-7" />
              </div>
              <div class="flex-1 min-w-0">
                <!-- Name + Status + ID -->
                <div class="flex flex-col gap-1">
                  <h1 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-slate-100 break-words">
                    {{ leaseHeaderTitle }}
                  </h1>
                  <div class="flex flex-wrap items-center gap-2">
                  <span
                    :class="[
                      'px-3 py-1 rounded-full text-xs font-medium',
                      getStatusBadgeClass(leaseStatus),
                    ]"
                  >
                    {{ t(`leases.status.${leaseStatus}`, leaseStatus) }}
                  </span>
                  <button
                    type="button"
                    :title="t('leases.detail.copyId', 'Copy Lease ID')"
                      class="group inline-flex items-center gap-1.5 font-mono text-xs sm:text-sm text-slate-400 bg-slate-50 dark:bg-slate-800/60 hover:bg-slate-100 dark:hover:bg-slate-800 px-2.5 py-1 rounded-md border border-slate-200/60 dark:border-slate-700/60 transition-colors tabular-nums"
                    @click="copyLeaseId"
                  >
                    <span>{{ leaseDisplayLabel }}</span>
                    <Copy class="w-3.5 h-3.5 opacity-0 group-hover:opacity-100 transition-opacity shrink-0" />
                  </button>
                  </div>
                </div>
                <!-- Secondary row: Property + Renter info -->
                <div class="flex flex-wrap items-center gap-4 mt-2 text-sm text-slate-500 dark:text-slate-400">
                  <div class="flex items-center gap-2">
                    <Icon icon="mdi:home-outline" :size="16" class="text-slate-400" />
                    <span>{{ getPropertyDisplayName(lease) }}</span>
                  </div>
                  <div v-if="getPropertySubline(lease)" class="flex items-center gap-2">
                    <Icon icon="mdi:map-marker-outline" :size="16" class="text-slate-400" />
                    <span>{{ getPropertySubline(lease) }}</span>
                  </div>
                  <div class="flex items-center gap-2">
                    <!-- <Calendar class="w-4 h-4 text-slate-400" /> -->
                    <!-- <span>
                      <DateTimeDisplay :value="lease.start_date" date-only class="inline" /> — <DateTimeDisplay :value="lease.end_date" date-only class="inline" />
                      <span v-if="leaseDuration" class="text-slate-400 ml-1">({{ leaseDuration.durationLabel }})</span>
                    </span> -->
                  </div>
                </div>
              </div>
            </div>
            <!-- Action Bar -->
            <div class="flex flex-wrap gap-2 justify-stretch md:justify-end md:flex-shrink-0">
              <button
                @click="handleBack"
                class="inline-flex items-center justify-center w-9 h-9 rounded-lg border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 transition-colors"
                :title="t('common.buttons.back', 'Back')"
              >
                <ArrowLeft class="w-4 h-4" />
              </button>
              <button
                v-if="canSign"
                type="button"
                @click="openSignModal"
                :disabled="isLifecycleSubmitting"
                class="inline-flex items-center gap-2 h-9 px-3 rounded-lg bg-slate-900 text-white hover:bg-slate-800 disabled:opacity-60 text-xs sm:text-sm font-medium transition-colors dark:bg-slate-100 dark:text-slate-900 dark:hover:bg-slate-200 w-full sm:w-auto"
              >
                <FileText class="w-4 h-4" />
                {{ t('leases.lifecycle.sign', 'Sign lease') }}
              </button>
              <button
                v-if="canActivate"
                type="button"
                @click="handleActivate"
                :disabled="isLifecycleSubmitting"
                class="inline-flex items-center gap-2 h-9 px-3 rounded-lg bg-primary text-white hover:bg-primary-700 disabled:opacity-60 text-xs sm:text-sm font-medium transition-colors dark:bg-primary-500 dark:hover:bg-primary-400 w-full sm:w-auto"
              >
                <PlayCircle class="w-4 h-4" />
                {{ t('leases.lifecycle.activate', 'Activate') }}
              </button>
              <button
                v-if="canCancel"
                type="button"
                @click="openCancelModal"
                :disabled="isLifecycleSubmitting"
                class="inline-flex items-center gap-2 h-9 px-3 rounded-lg bg-slate-200 text-slate-800 hover:bg-slate-300 disabled:opacity-60 text-xs sm:text-sm font-medium transition-colors dark:bg-slate-700 dark:text-slate-100 dark:hover:bg-slate-600 w-full sm:w-auto"
              >
                <XCircle class="w-4 h-4" />
                {{ t('leases.lifecycle.cancel', 'Cancel lease') }}
              </button>
              <button
                v-if="canTerminate"
                type="button"
                @click="openTerminateModal"
                :disabled="isLifecycleSubmitting"
                class="inline-flex items-center gap-2 h-9 px-3 rounded-lg bg-red-600 text-white hover:bg-red-700 disabled:opacity-60 text-xs sm:text-sm font-medium transition-colors dark:bg-red-500 dark:hover:bg-red-400 w-full sm:w-auto"
              >
                <XCircle class="w-4 h-4" />
                {{ t('leases.lifecycle.terminate', 'Terminate') }}
              </button>
              <button
                v-if="canRenew"
                type="button"
                @click="openRenewModal"
                :disabled="isLifecycleSubmitting"
                class="inline-flex items-center gap-2 h-9 px-3 rounded-lg bg-primary text-white hover:bg-primary-700 disabled:opacity-60 text-xs sm:text-sm font-medium transition-colors dark:bg-primary-500 dark:hover:bg-primary-400 w-full sm:w-auto"
              >
                <RotateCw class="w-4 h-4" />
                {{ t('leases.lifecycle.renew', 'Renew') }}
              </button>
              <button
                v-if="leaseStatus !== 'renewed'"
                type="button"
                @click="handleEdit"
                class="inline-flex items-center gap-2 h-9 px-3 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-card hover:bg-slate-50 dark:hover:bg-slate-800 text-xs sm:text-sm font-medium transition-colors w-full sm:w-auto"
              >
                <Pencil class="w-4 h-4" />
                {{ t('leases.actions.edit', 'Edit') }}
              </button>
            </div>
          </div>

          <!-- Metrics Row: Key lease stats at a glance -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-4 border-t border-slate-100 dark:border-slate-700/60">
            <div class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <!-- Switch label + value depending on whether the lease has
                   recurring fees. With fees: "Total Monthly" (rent + fees)
                   plus a small subtitle showing the rent + fees split.
                   Without fees: plain "Monthly Rent". Both values come
                   straight from the backend (no frontend math). -->
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">
                {{ hasExtraMonthlyCharges
                  ? t('leases.detail.totalMonthly', 'Total Monthly')
                  : t('leases.detail.monthlyRent', 'Monthly Rent') }}
              </div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5 tabular-nums">
                <template v-if="hasExtraMonthlyCharges">
                  <template v-if="totalMonthlyChargesParts.prefix">
                    <span class="text-slate-500 text-xs font-normal">{{ totalMonthlyChargesParts.prefix }}</span>
                    {{ totalMonthlyChargesParts.value }}
                  </template>
                  <span v-else>{{ totalMonthlyChargesParts.value }}</span>
                </template>
                <template v-else>
                  <template v-if="monthlyRentParts.prefix">
                    <span class="text-slate-500 text-xs font-normal">{{ monthlyRentParts.prefix }}</span>
                    {{ monthlyRentParts.value }}
                  </template>
                  <span v-else>{{ monthlyRentParts.value }}</span>
                </template>
              </div>
              <div
                v-if="hasExtraMonthlyCharges"
                class="text-[11px] text-slate-500 dark:text-slate-400 mt-1 tabular-nums"
              >
                {{ monthlyMetricSubtitle }}
              </div>
            </div>
            <div class="rounded-xl border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">{{ t('leases.detail.securityDeposit', 'Security Deposit') }}</div>
              <div class="text-lg font-semibold text-slate-900 dark:text-slate-100 mt-0.5 tabular-nums">
                <template v-if="securityDepositParts.prefix">
                  <span class="text-slate-500 text-xs font-normal">{{ securityDepositParts.prefix }}</span>
                  {{ securityDepositParts.value }}
                </template>
                <span v-else>{{ securityDepositParts.value }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Section tabs -->
      <div class="mb-6 border-b border-border">
        <nav class="flex -mb-px overflow-x-auto">
          <button
            v-for="tab in leaseDetailTabs"
            :key="tab.id"
            type="button"
            class="px-4 py-3 text-sm font-medium whitespace-nowrap border-b-2 transition-colors"
            :class="activeLeaseTab === tab.id
              ? 'border-primary text-primary'
              : 'border-transparent text-muted-foreground hover:text-foreground hover:border-border'"
            @click="activeLeaseTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </nav>
      </div>

      <div v-if="activeLeaseTab === 'overview'">
      <!-- Detail Sections: Property, Financial, Dates, Terms -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        <!-- Property & Tenant Information -->
        <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm p-6">
          <div class="flex items-center justify-between mb-5">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
                <Icon icon="mdi:home-outline" :size="18" />
              </div>
              <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('leases.detail.propertyInfo', 'Property Information') }}</h3>
            </div>
            <RouterLink
              v-if="lease.property_id"
              :to="`/properties/${lease.property_id}`"
              class="inline-flex items-center gap-1.5 text-xs font-medium text-primary hover:underline"
            >
              {{ t('leases.detail.viewProperty', 'View property') }}
              <Icon icon="mdi:open-in-new" :size="12" />
            </RouterLink>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <!-- Property Name -->
            <div class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.property', 'Property') }}</p>
              <p class="text-sm font-medium text-foreground truncate">{{ getPropertyDisplayName(lease) }}</p>
              <p v-if="getPropertySubline(lease)" class="text-xs text-slate-500 mt-0.5 truncate">{{ getPropertySubline(lease) }}</p>
            </div>
            <!-- Address -->
            <!-- <div class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.address', 'Address') }}</p>
              <p v-if="lease.property?.address" class="text-sm font-medium text-foreground truncate">
                {{ lease.property.address.street }}<template v-if="lease.property.address.city">, {{ lease.property.address.city }}</template>
              </p>
              <p v-else class="text-sm text-slate-400">—</p>
            </div> -->
            <!-- Renter info is shown in the Parties section below -->
            <!-- Contact -->
            <!-- <div class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.contact', 'Contact') }}</p>
              <p v-if="lease.tenant?.email || lease.renter_email" class="text-sm text-foreground truncate">
                {{ lease.tenant?.email || lease.renter_email }}
              </p>
              <p v-if="lease.tenant?.phone || lease.renter_phone" class="text-xs text-slate-500 mt-0.5 truncate">
                {{ lease.tenant?.phone || lease.renter_phone }}
              </p>
              <p v-if="!lease.tenant?.email && !lease.renter_email && !lease.tenant?.phone && !lease.renter_phone" class="text-sm text-slate-400">—</p>
            </div> -->
          </div>
        </div>

        <!-- Financial Information -->
        <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm p-6">
          <div class="flex items-center gap-3 mb-5">
            <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
              <Receipt class="w-4 h-4" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('leases.detail.financialInfo', 'Financial Information') }}</h3>
          </div>
          <!--
            Flat list layout matching the POC's "Financial Details" panel.
            Order:
              Monthly Rent
              Each recurring monthly fee (maintenance, utilities, etc.)
              ─────  separator (only when extra charges exist)
              Total Monthly (bold, only when extra charges exist)
              Security Deposit
              Payment Frequency
              Due Date
          -->
          <dl class="space-y-3">
            <div class="flex items-center justify-between">
              <dt class="text-sm text-slate-500">{{ t('leases.detail.monthlyRent', 'Monthly Rent') }}</dt>
              <dd class="text-sm font-medium text-slate-900 dark:text-slate-100 tabular-nums">
                {{ formatCurrency(lease.monthly_rent?.amount ?? 0, lease.monthly_rent?.currency ?? 'XOF') }}
              </dd>
            </div>
            <!-- Recurring fees (one row per fee, peer of Monthly Rent). -->
            <div
              v-for="(fee, idx) in recurringCharges"
              :key="`fee-${idx}`"
              class="flex items-center justify-between"
            >
              <dt class="text-sm text-slate-500 capitalize">{{ fee.name || t('leases.detail.recurringCharges', 'Recurring Charges') }}</dt>
              <dd class="text-sm font-medium text-slate-900 dark:text-slate-100 tabular-nums">
                {{ formatCurrency(fee.amount?.amount ?? 0, fee.amount?.currency ?? lease.monthly_rent?.currency ?? 'XOF') }}
              </dd>
            </div>
            <!-- Separator + Total Monthly (only when there are recurring fees). -->
            <div
              v-if="hasExtraMonthlyCharges"
              class="flex items-center justify-between border-t border-slate-200 dark:border-slate-700 pt-3"
            >
              <dt class="text-sm font-semibold text-slate-700 dark:text-slate-200">{{ t('leases.detail.totalMonthly', 'Total Monthly') }}</dt>
              <dd class="text-sm font-bold text-slate-900 dark:text-slate-100 tabular-nums">
                {{ formatCurrency((lease.total_monthly_charges?.amount ?? ((lease.monthly_rent?.amount ?? 0) + recurringChargesTotal)), lease.monthly_rent?.currency ?? 'XOF') }}
              </dd>
            </div>
            <div class="flex items-center justify-between">
              <dt class="text-sm text-slate-500">{{ t('leases.detail.securityDeposit', 'Security Deposit') }}</dt>
              <dd class="text-sm font-medium text-slate-900 dark:text-slate-100 tabular-nums">
                {{ formatCurrency(lease.security_deposit?.amount ?? 0, lease.security_deposit?.currency ?? 'XOF') }}
              </dd>
            </div>
            <div class="flex items-center justify-between">
              <dt class="text-sm text-slate-500">{{ t('leases.detail.paymentFrequency', 'Payment Frequency') }}</dt>
              <dd class="text-sm font-medium text-slate-900 dark:text-slate-100">
                {{ paymentFrequencyLabel }}
              </dd>
            </div>
            <div class="flex items-center justify-between">
              <dt class="text-sm text-slate-500">{{ t('leases.detail.dueDate', 'Due Date') }}</dt>
              <dd class="text-sm font-medium text-slate-900 dark:text-slate-100">
                {{ dueDateLabel }}
              </dd>
            </div>
          </dl>
        </div>

        <!-- Lease Duration & Dates -->
        <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm p-6">
          <div class="flex items-center justify-between mb-5">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center text-primary dark:text-primary-400">
                <Calendar class="w-4 h-4" />
              </div>
              <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('leases.detail.durationAndDates', 'Duration & Dates') }}</h3>
            </div>
            <span v-if="leaseDuration" class="text-xs font-bold text-slate-500 dark:text-slate-400 tabular-nums">{{ leaseDuration.durationLabel }}</span>
          </div>

          <!-- Visual timeline bar -->
          <div v-if="leaseDuration" class="mb-5">
            <div class="flex items-center justify-between mb-2">
              <span class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">
                <DateTimeDisplay :value="lease.start_date" date-only class="inline text-[10px]" />
              </span>
              <span class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest">
                <DateTimeDisplay :value="lease.end_date" date-only class="inline text-[10px]" />
              </span>
            </div>
            <div class="relative h-3 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
              <div
                class="absolute inset-y-0 left-0 rounded-full transition-all duration-700 ease-out"
                :class="[
                  leaseDuration.isExpired ? 'bg-rose-500/80' : leaseDuration.hasNotStarted ? 'bg-slate-300 dark:bg-slate-600' : 'bg-primary-500'
                ]"
                :style="{ width: `${leaseDuration.progress}%` }"
              />
              <!-- Today marker -->
              <div
                v-if="!leaseDuration.isExpired && !leaseDuration.hasNotStarted"
                class="absolute top-1/2 -translate-y-1/2 w-3.5 h-3.5 rounded-full bg-white dark:bg-slate-900 border-[2.5px] border-primary-500 shadow-sm z-10"
                :style="{ left: `calc(${leaseDuration.progress}% - 7px)` }"
              />
            </div>
            <div class="flex items-center justify-between mt-2">
              <span class="text-[10px] font-medium" :class="[
                leaseDuration.hasNotStarted ? 'text-slate-400' : 'text-primary dark:text-primary-400'
              ]">
                {{ leaseDuration.elapsedDays }} {{ t('leases.detail.daysElapsed', 'days elapsed') }}
              </span>
              <span class="text-[10px] font-medium" :class="[
                leaseDuration.isExpired ? 'text-rose-500' : 'text-slate-400'
              ]">
                <template v-if="leaseDuration.isExpired">{{ t('leases.detail.expired', 'Expired') }}</template>
                <template v-else-if="leaseDuration.hasNotStarted">{{ t('leases.detail.notStarted', 'Not started') }}</template>
                <template v-else>{{ leaseDuration.remainingDays }} {{ t('leases.detail.daysRemaining', 'days remaining') }}</template>
              </span>
            </div>
          </div>

          <!-- Key dates grid -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.startDate', 'Start Date') }}</p>
              <DateTimeDisplay :value="lease.start_date" date-only class="text-sm font-medium text-foreground" />
            </div>
            <div class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.endDate', 'End Date') }}</p>
              <DateTimeDisplay :value="lease.end_date" date-only class="text-sm font-medium text-foreground" />
            </div>
            <div v-if="lease.signed_date" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.signedDate', 'Signed Date') }}</p>
              <DateTimeDisplay :value="lease.signed_date" date-only class="text-sm font-medium text-foreground" />
            </div>
            <div v-if="lease.move_in_date" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.moveInDate', 'Move-in Date') }}</p>
              <DateTimeDisplay :value="lease.move_in_date" date-only class="text-sm font-medium text-foreground" />
            </div>
            <div v-if="lease.move_out_date" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.moveOutDate', 'Move-out Date') }}</p>
              <DateTimeDisplay :value="lease.move_out_date" date-only class="text-sm font-medium text-foreground" />
            </div>
            <!-- Total duration stat -->
            <div v-if="leaseDuration" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.totalDuration', 'Total Duration') }}</p>
              <p class="text-sm font-medium text-foreground tabular-nums">{{ leaseDuration.totalDays }} {{ t('common.days', 'days') }} <span class="text-slate-400 text-xs">({{ leaseDuration.durationLabel }})</span></p>
            </div>
          </div>
        </div>

        <!-- Lease Terms -->
        <div class="bg-white dark:bg-card rounded-xl border border-slate-100 dark:border-slate-700 shadow-sm p-6">
          <div class="flex items-center gap-3 mb-5">
            <div class="w-9 h-9 rounded-lg bg-violet-50 dark:bg-violet-900/20 flex items-center justify-center text-violet-600 dark:text-violet-400">
              <FileText class="w-4 h-4" />
            </div>
            <h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ t('leases.detail.leaseTerms', 'Lease Terms') }}</h3>
          </div>
          <div v-if="lease.lease_terms && (lease.lease_terms.max_occupants != null || lease.lease_terms.auto_renewal !== undefined || lease.lease_terms.payment_day != null || lease.lease_terms.grace_period_days != null || lease.lease_terms.late_fee_percentage != null || lease.lease_terms.termination_notice_days != null || lease.lease_terms.pets_allowed !== undefined)" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div v-if="lease.lease_terms.payment_day != null" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.paymentDay', 'Payment Day') }}</p>
              <p class="text-sm font-medium text-foreground tabular-nums">{{ lease.lease_terms.payment_day }}<span class="text-slate-400 font-normal text-xs ml-1">{{ t('leases.detail.ofMonth', 'of month') }}</span></p>
            </div>
            <div v-if="lease.lease_terms.grace_period_days != null" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.gracePeriod', 'Grace Period') }}</p>
              <p class="text-sm font-medium text-foreground tabular-nums">{{ lease.lease_terms.grace_period_days }} {{ t('common.days', 'days') }}</p>
            </div>
            <div v-if="lease.lease_terms.late_fee_percentage != null" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.lateFee', 'Late Fee') }}</p>
              <p class="text-sm font-medium text-foreground tabular-nums">{{ lease.lease_terms.late_fee_percentage }}%</p>
            </div>
            <div v-if="lease.lease_terms.termination_notice_days != null" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.noticePeriod', 'Notice Period') }}</p>
              <p class="text-sm font-medium text-foreground tabular-nums">{{ lease.lease_terms.termination_notice_days }} {{ t('common.days', 'days') }}</p>
            </div>
            <div v-if="lease.lease_terms.max_occupants" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.maxOccupants', 'Max Occupants') }}</p>
              <p class="text-sm font-medium text-foreground tabular-nums">{{ lease.lease_terms.max_occupants }}</p>
            </div>
            <div class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.autoRenewal', 'Auto Renewal') }}</p>
              <div class="flex items-center justify-between gap-3">
                <p class="text-sm font-medium" :class="lease.lease_terms.auto_renewal ? 'text-primary dark:text-primary-400' : 'text-slate-500'">
                  {{ lease.lease_terms.auto_renewal ? t('common.enabled', 'Enabled') : t('common.disabled', 'Disabled') }}
                </p>
                <button
                  v-if="lease.status === 'active' || lease.status === 'pending'"
                  type="button"
                  class="relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
                  :class="lease.lease_terms.auto_renewal ? 'bg-primary-500' : 'bg-slate-300 dark:bg-slate-600'"
                  :disabled="isTogglingAutoRenewal"
                  :title="lease.lease_terms.auto_renewal ? t('leases.detail.optOutAutoRenewal', 'Opt out of auto-renewal') : t('leases.detail.optInAutoRenewal', 'Enable auto-renewal')"
                  @click="toggleAutoRenewal"
                >
                  <span
                    class="pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                    :class="lease.lease_terms.auto_renewal ? 'translate-x-4' : 'translate-x-0'"
                  />
                </button>
              </div>
            </div>
            <div v-if="lease.lease_terms.pets_allowed !== undefined" class="rounded-lg border border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30 px-4 py-3">
              <p class="text-[10px] font-semibold text-slate-400 uppercase tracking-widest mb-1">{{ t('leases.detail.petsAllowed', 'Pets Allowed') }}</p>
              <p class="text-sm font-medium text-foreground">{{ lease.lease_terms.pets_allowed ? t('common.yes', 'Yes') : t('common.no', 'No') }}</p>
            </div>
          </div>
          <div v-else class="text-sm text-slate-400 py-2">
            {{ t('leases.detail.noTerms', 'No terms specified') }}
          </div>
        </div>
      </div>

      <!-- Lease Parties: matching card (border, shadow-sm, rounded-xl); structured table header + empty state illustration -->
      <div class="bg-white dark:bg-card shadow-sm rounded-xl border border-slate-200 dark:border-slate-700 overflow-hidden mb-6 p-6">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
          <h3 class="text-sm font-semibold text-foreground flex items-center gap-2">
            <UserPlus class="w-4 h-4 text-slate-500" />
            {{ t('leases.parties.title', 'Lease Parties') }}
          </h3>
          <button
            v-if="  displayParties.length > 0"
            type="button"
            @click="openAddPartyModal"
            class="inline-flex items-center justify-center gap-2 px-3 py-2 rounded-lg border border-slate-200 bg-background hover:bg-slate-50 text-sm font-medium transition-colors dark:border-slate-700 dark:hover:bg-slate-800 w-full sm:w-auto"
          >
            <UserPlus class="w-4 h-4" />
            {{ t('leases.parties.addParty', 'Add Party') }}
          </button>
        </div>

        <div v-if="partiesError" class="p-4 mb-4 rounded-lg bg-red-50 dark:bg-red-900/20 text-sm text-red-700 dark:text-red-400 flex items-start gap-2">
          <AlertCircle class="w-4 h-4 mt-0.5 shrink-0" />
          <span>{{ partiesError }}</span>
        </div>

        <div v-else-if="isLoadingParties" class="py-8 text-center text-sm text-slate-500">
          {{ t('leases.parties.loading', 'Loading parties...') }}
        </div>
        <div v-else class="overflow-x-auto">
          <!-- Ghost table: always show header (Name, Role, Email, Status) -->
          <table class="min-w-full divide-y divide-slate-200 dark:divide-slate-700 text-sm">
            <thead class="bg-slate-50 dark:bg-slate-800/50 text-left">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide">
                  {{ t('leases.parties.table.name', 'Name') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide">
                  {{ t('leases.parties.table.role', 'Role') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide hidden sm:table-cell">
                  {{ t('leases.parties.table.email', 'Email') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide hidden sm:table-cell">
                  {{ t('leases.parties.table.status', 'Status') }}
                </th>
                <th v-if="displayParties.some(p => !isPrimaryFromLease(p))" class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide">
                  {{ t('leases.parties.table.actions', 'Actions') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-200 dark:divide-slate-700 bg-background">
              <template v-if="displayParties.length === 0">
                <tr>
                  <td :colspan="displayParties.length > 0 && displayParties.some(p => !isPrimaryFromLease(p)) ? 5 : 4" class="px-4 py-12 text-center">
                    <div class="flex flex-col items-center justify-center">
                      <Users class="w-14 h-14 text-slate-300 dark:text-slate-600 mb-4 shrink-0" aria-hidden="true" />
                      <p class="text-slate-500 text-sm mb-4">{{ t('leases.parties.empty', 'No parties have been added to this lease yet.') }}</p>
                      <button
                      type="button"
                      @click="openAddPartyModal"
                      class="inline-flex items-center gap-2 px-5 py-3 rounded-lg bg-primary-700 text-white hover:bg-primary-700 text-sm font-semibold transition-colors dark:bg-primary-700 dark:hover:bg-primary-700"
                    >
                      <UserPlus class="w-5 h-5" />
                      {{ t('leases.parties.inviteTenant', 'Invite Tenant') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </template>
              <tr v-for="party in displayParties" :key="party.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/50 cursor-pointer" @click="openPartyDetail(party)">
                <td class="px-4 py-3 whitespace-nowrap">
                  <div class="font-medium text-foreground">{{ getPartyDisplayName(party) }}</div>
                  <div v-if="party.renter_code" class="text-xs text-muted-foreground mt-0.5">{{ party.renter_code }}</div>
                </td>
                <td class="px-4 py-3 whitespace-nowrap">
                  <span
                    :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', getPartyRoleBadgeClass(party.role)]"
                    :title="getPartyRoleLabel(party.role)"
                  >
                    {{ getPartyRoleLabel(party.role) }}
                  </span>
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-slate-500 hidden sm:table-cell">
                  {{ party.renter?.email ?? partyRenterDetails[party.renter_id]?.email ?? '—' }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap hidden sm:table-cell">
                  <span
                    :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                      party.has_signed ? 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300' : 'bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-400',
                    ]"
                  >
                    {{ party.has_signed ? t('common.yes', 'Yes') : t('common.no', 'No') }}
                  </span>
                  <span v-if="isPrimaryFromLease(party)" class="ml-1.5 text-xs text-muted-foreground">
                    ({{ t('leases.parties.fromLease', 'from lease') }})
                  </span>
                </td>
                <td v-if="displayParties.some(p => !isPrimaryFromLease(p))" class="px-4 py-3 whitespace-nowrap" @click.stop>
                  <div v-if=" !isPrimaryFromLease(party)" class="flex items-center gap-2">
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded border border-slate-200 text-xs text-foreground hover:bg-slate-100 transition-colors dark:border-slate-700 dark:hover:bg-slate-800"
                      :title="t('leases.parties.edit', 'Edit party')"
                      @click="openEditPartyModal(party)"
                    >
                      <Pencil class="w-3 h-3" />
                      {{ t('leases.actions.edit', 'Edit') }}
                    </button>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded border border-red-200 text-xs text-red-600 hover:bg-red-50 transition-colors dark:border-red-800 dark:hover:bg-red-900/20"
                      :title="t('leases.parties.remove', 'Remove party')"
                      @click="handleRemoveParty(party)"
                    >
                      <UserMinus class="w-3 h-3" />
                      {{ t('leases.parties.removeAction', 'Remove') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      </div>

      <!-- Lease amendments (parity section with maagi-ui tabs) -->
      <div v-else-if="activeLeaseTab === 'amendments'" class="bg-card shadow-sm rounded-xl border border-slate-200/60 dark:border-slate-700/60 p-6 mb-6">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
          <h3 class="text-base font-semibold text-foreground flex items-center gap-2">
            <FileText class="w-4 h-4 text-muted-foreground" />
            {{ t('leases.amendments.title', 'Amendments') }}
          </h3>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-2 px-4 py-2 rounded-md border border-border text-xs font-medium hover:bg-accent w-full sm:w-auto"
            @click="openCreateAmendmentModal"
          >
            <Plus class="w-4 h-4" />
            {{ t('leases.amendments.create', 'Create amendment') }}
          </button>
        </div>

        <div v-if="isLoadingAmendments" class="rounded-lg border border-dashed border-slate-300/70 dark:border-slate-700 p-6 text-center">
          <p class="text-sm text-muted-foreground">
            {{ t('common.loading', 'Loading...') }}
          </p>
        </div>
        <div v-else-if="amendmentsError" class="rounded-lg border border-rose-300/60 dark:border-rose-700/60 p-6 text-center">
          <p class="text-sm font-medium text-rose-700 dark:text-rose-300">
            {{ amendmentsError }}
          </p>
        </div>
        <div v-else-if="leaseAmendments.length === 0" class="rounded-lg border border-dashed border-slate-300/70 dark:border-slate-700 p-6 text-center">
          <p class="text-sm font-medium text-foreground mb-1">
            {{ t('leases.amendments.emptyTitle', 'No amendments yet') }}
          </p>
          <p class="text-xs text-muted-foreground">
            {{ t('leases.amendments.emptyBody', 'This lease has no amendment records in this environment yet.') }}
          </p>
        </div>
        <div v-else class="space-y-2">
          <div
            v-for="amendment in leaseAmendments"
            :key="amendment.id"
            class="rounded-lg border border-border px-4 py-3 flex items-center justify-between gap-3"
          >
            <div class="min-w-0">
              <p class="text-sm font-semibold text-foreground truncate">
                {{ amendment.amendment_number || t('leases.amendments.item', 'Amendment') }}
              </p>
              <p class="text-xs text-muted-foreground truncate">
                {{ t(`leases.amendments.types.${amendment.amendment_type}`, amendment.amendment_type) }}
                •
                {{ amendment.description }}
              </p>
              <p class="text-xs text-muted-foreground">
                <DateTimeDisplay v-if="amendment.effective_date" :value="amendment.effective_date" />
              </p>
              <p
                v-if="amendment.previous_rent || amendment.new_rent"
                class="text-[11px] text-muted-foreground"
              >
                <span v-if="amendment.previous_rent">
                  {{ t('leases.amendments.previousRent', 'Previous') }}:
                  {{ formatCurrency(amendment.previous_rent.amount, amendment.previous_rent.currency) }}
                </span>
                <span v-if="amendment.previous_rent && amendment.new_rent"> • </span>
                <span v-if="amendment.new_rent">
                  {{ t('leases.amendments.newRent', 'New') }}:
                  {{ formatCurrency(amendment.new_rent.amount, amendment.new_rent.currency) }}
                </span>
              </p>
            </div>
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-200">
              {{ t(`leases.status.${amendment.status}`, amendment.status) }}
            </span>
            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-border p-2 hover:bg-accent"
                :title="t('common.buttons.view', 'View')"
                @click="viewAmendment(amendment)"
              >
                <Eye class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-border p-2 hover:bg-accent disabled:opacity-50"
                :title="t('common.buttons.edit', 'Edit')"
                :disabled="amendment.status !== 'draft'"
                @click="openEditAmendmentModal(amendment)"
              >
                <Pencil class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-rose-200 text-rose-700 p-2 hover:bg-rose-50 dark:border-rose-800/70 dark:text-rose-300 dark:hover:bg-rose-950/30 disabled:opacity-50"
                :title="t('common.buttons.delete', 'Delete')"
                :disabled="amendment.status !== 'draft' || isDeletingAmendment"
                @click="deleteAmendment(amendment)"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Lease transfers -->
      <div v-else-if="activeLeaseTab === 'transfers'" class="bg-card shadow-sm rounded-xl border border-slate-200/60 dark:border-slate-700/60 p-6 mb-6">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
          <h3 class="text-base font-semibold text-foreground flex items-center gap-2">
            <ArrowRightLeft class="w-4 h-4 text-muted-foreground" />
            {{ t('leases.transfers.title', 'Transfers') }}
          </h3>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-2 px-4 py-2 rounded-md border border-border text-xs font-medium hover:bg-accent w-full sm:w-auto"
            @click="openCreateTransferModal"
          >
            <Plus class="w-4 h-4" />
            {{ t('leases.transfers.create', 'Create transfer') }}
          </button>
        </div>

        <div v-if="isLoadingTransfers" class="rounded-lg border border-dashed border-slate-300/70 dark:border-slate-700 p-6 text-center">
          <p class="text-sm text-muted-foreground">
            {{ t('common.loading', 'Loading...') }}
          </p>
        </div>
        <div v-else-if="transfersError" class="rounded-lg border border-rose-300/60 dark:border-rose-700/60 p-6 text-center">
          <p class="text-sm font-medium text-rose-700 dark:text-rose-300">
            {{ transfersError }}
          </p>
        </div>
        <div v-else-if="leaseTransfers.length === 0" class="rounded-lg border border-dashed border-slate-300/70 dark:border-slate-700 p-6 text-center">
          <p class="text-sm font-medium text-foreground mb-1">
            {{ t('leases.transfers.emptyTitle', 'No transfers yet') }}
          </p>
          <p class="text-xs text-muted-foreground">
            {{ t('leases.transfers.emptyBody', 'This lease has no transfer records in this environment yet.') }}
          </p>
        </div>
        <div v-else class="space-y-2">
          <div
            v-for="transfer in leaseTransfers"
            :key="transfer.id"
            class="rounded-lg border border-border px-4 py-3 flex items-center justify-between gap-3"
          >
            <div class="min-w-0">
              <p class="text-sm font-semibold text-foreground truncate">
                {{ transfer.transfer_number ? `TRF-${transfer.transfer_number}` : t('leases.transfers.item', 'Transfer') }}
              </p>
              <p class="text-xs text-muted-foreground truncate">
                {{ formatTransferType(transfer.transfer_type) }} • {{ transfer.description }}
              </p>
              <p class="text-xs text-muted-foreground">
                <DateTimeDisplay v-if="transfer.effective_date" :value="transfer.effective_date" />
              </p>
              <p class="text-[11px] text-muted-foreground">
                {{ t('leases.transfers.from', 'From') }}: {{ getTransferRenterLabel(transfer.from_renter_id) }}
                •
                {{ t('leases.transfers.to', 'To') }}: {{ getTransferRenterLabel(transfer.to_renter_id) }}
              </p>
              <p
                v-if="transfer.new_monthly_rent || transfer.transfer_fee"
                class="text-[11px] text-muted-foreground"
              >
                <span v-if="transfer.new_monthly_rent">
                  {{ t('leases.transfers.newMonthlyRent', 'New rent') }}:
                  {{ formatCurrency(transfer.new_monthly_rent.amount, transfer.new_monthly_rent.currency) }}
                </span>
                <span v-if="transfer.new_monthly_rent && transfer.transfer_fee"> • </span>
                <span v-if="transfer.transfer_fee">
                  {{ t('leases.transfers.transferFee', 'Fee') }}:
                  {{ formatCurrency(transfer.transfer_fee.amount, transfer.transfer_fee.currency) }}
                </span>
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-200">
                {{ t(`leases.status.${transfer.status}`, transfer.status) }}
              </span>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-border p-2 hover:bg-accent"
                :title="t('common.buttons.view', 'View')"
                @click="viewTransfer(transfer)"
              >
                <Eye class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-border p-2 hover:bg-accent disabled:opacity-50"
                :title="t('common.buttons.edit', 'Edit')"
                :disabled="transfer.status !== 'draft'"
                @click="openEditTransferModal(transfer)"
              >
                <Pencil class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-primary-200 text-primary-700 p-2 hover:bg-primary-50 dark:border-primary-800/70 dark:text-primary-300 disabled:opacity-50"
                :title="t('leases.transfers.approve', 'Approve')"
                :disabled="!(transfer.status === 'draft' || transfer.status === 'pending_approval') || isTransferActionLoading"
                @click="approveTransfer(transfer)"
              >
                <CheckCircle2 class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-amber-200 text-amber-700 p-2 hover:bg-amber-50 dark:border-amber-800/70 dark:text-amber-300 disabled:opacity-50"
                :title="t('leases.transfers.reject', 'Reject')"
                :disabled="!(transfer.status === 'draft' || transfer.status === 'pending_approval') || isTransferActionLoading"
                @click="startRejectTransfer(transfer)"
              >
                <XCircle class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center rounded-md border border-rose-200 text-rose-700 p-2 hover:bg-rose-50 dark:border-rose-800/70 dark:text-rose-300 disabled:opacity-50"
                :title="t('leases.transfers.cancel', 'Cancel transfer')"
                :disabled="transfer.status === 'cancelled' || transfer.status === 'completed' || isTransferActionLoading"
                @click="cancelTransfer(transfer)"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Lease timeline/history -->
      <div v-else-if="activeLeaseTab === 'history'" class="bg-card shadow-sm rounded-xl border border-slate-200/60 dark:border-slate-700/60 p-6 mb-6">
        <div class="flex items-center justify-between gap-3 mb-4">
          <h3 class="text-base font-semibold text-foreground flex items-center gap-2">
            <Clock3 class="w-4 h-4 text-muted-foreground" />
            {{ t('leases.detail.timeline', 'History') }}
          </h3>
        </div>
        <div v-if="leaseTimelineEvents.length === 0" class="rounded-lg border border-dashed border-slate-300/70 dark:border-slate-700 p-6 text-center">
          <p class="text-sm text-muted-foreground">
            {{ t('leases.detail.noTimelineEvents', 'No timeline events yet.') }}
          </p>
        </div>
        <div v-else class="flow-root">
          <ul class="-mb-1">
            <li v-for="(item, index) in leaseTimelineEvents.slice(0, 20)" :key="item.id">
              <div class="relative pb-6">
                <span
                  v-if="index !== leaseTimelineEvents.slice(0, 20).length - 1"
                  class="absolute top-5 left-5 h-full w-0.5 bg-border"
                />
                <div class="relative flex items-start gap-3">
                  <span
                    class="h-10 w-10 rounded-full ring-4 ring-background flex items-center justify-center shrink-0"
                    :class="item.tone === 'success'
                      ? 'bg-primary-100 text-primary-700 dark:bg-primary-700/40 dark:text-primary-300'
                      : item.tone === 'danger'
                      ? 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
                      : item.tone === 'warning'
                      ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
                      : 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300'"
                  >
                    <CheckCircle2 v-if="item.tone === 'success'" class="w-4 h-4" />
                    <AlertCircle v-else-if="item.tone === 'warning' || item.tone === 'danger'" class="w-4 h-4" />
                    <Circle v-else class="w-3.5 h-3.5 fill-current" />
                  </span>
                  <div class="min-w-0 flex-1 rounded-lg border border-border bg-card/50 px-4 py-3">
                    <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-2">
                      <div class="min-w-0">
                        <p class="text-sm font-semibold text-foreground truncate">{{ item.title }}</p>
                        <p v-if="item.description" class="text-xs text-muted-foreground mt-0.5 break-words">
                          {{ item.description }}
                        </p>
                      </div>
                      <div class="text-[11px] text-muted-foreground sm:text-right shrink-0">
                        <p>{{ relativeTime(item.date) }}</p>
                        <p><DateTimeDisplay date-only :value="item.date" /></p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </div>
      </div>

      <!-- Payments tab: balance summary card + payment list -->
      <template v-else-if="activeLeaseTab === 'payments'">
        <LeasePaymentSummaryCard
          v-if="lease?.id"
          ref="paymentSummaryCardRef"
          :lease-id="lease.id"
          :lease-start-date="lease.start_date"
          :lease-end-date="lease.end_date"
        />
      <div class="bg-card shadow-sm rounded-2xl border border-slate-200/70 dark:border-slate-700/60 overflow-hidden">
        <div class="px-6 py-5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 border-b border-slate-100 dark:border-slate-800">
          <h3 class="text-base sm:text-lg font-semibold text-foreground flex items-center gap-3">
            <span class="p-2 bg-slate-50 dark:bg-slate-800 rounded-lg border border-slate-200 dark:border-slate-700">
              <Receipt class="w-4 h-4 text-slate-600 dark:text-slate-300" />
            </span>
            {{ t('leases.payments.title', 'Rent payments for this lease') }}
          </h3>
          <div class="flex flex-col sm:flex-row gap-2 w-full sm:w-auto">
            <!--
              "Download lease list (CSV)" intentionally removed from this row.
              It exports ALL agency leases — not per-lease — so it belongs on
              the Lease Dashboard header, where it already lives.
            -->
            <!-- Sort order toggle (Serge: asc default, optional flip) -->
            <button
              type="button"
              @click="togglePaymentsSortOrder"
              :title="paymentsSortOrder === 'asc'
                ? t('leases.payments.sortAscTitle', 'Sorted by due date — oldest first. Click to flip.')
                : t('leases.payments.sortDescTitle', 'Sorted by due date — newest first. Click to flip.')"
              class="inline-flex items-center justify-center gap-1.5 px-3 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-transparent hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 transition-colors text-xs sm:text-sm font-semibold w-full sm:w-auto"
            >
              <Icon :icon="paymentsSortOrder === 'asc' ? 'mdi:sort-calendar-ascending' : 'mdi:sort-calendar-descending'" :size="16" />
              <span>
                {{ paymentsSortOrder === 'asc'
                  ? t('leases.payments.sortAsc', 'Oldest first')
                  : t('leases.payments.sortDesc', 'Newest first') }}
              </span>
            </button>
            <button
              type="button"
              @click="showLegacyImportWizard = true"
              class="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-transparent hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 transition-colors text-xs sm:text-sm font-semibold w-full sm:w-auto"
            >
              <Download class="w-4 h-4" />
              {{ t('leases.payments.importLegacy', 'Import legacy payments') }}
            </button>
            <button
              type="button"
              @click="openCreatePaymentModal"
              class="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg bg-slate-900 hover:bg-slate-800 text-white transition-colors text-xs sm:text-sm font-semibold w-full sm:w-auto"
            >
              <Plus class="w-4 h-4" />
              {{ t('leases.payments.recordPayment', 'Record payment') }}
            </button>
          </div>
        </div>

        <div v-if="paymentsError" class="mx-6 p-4 mb-4 rounded-md bg-red-50 text-sm text-red-700 flex items-start gap-2">
          <AlertCircle class="w-4 h-4 mt-0.5" />
          <span>{{ paymentsError }}</span>
        </div>

        <div v-if="isLoadingPayments" class="px-6 py-8 text-center text-sm text-muted-foreground">
          {{ t('leases.payments.loading', 'Loading payments...') }}
        </div>
        <div v-else-if="payments.length === 0" class="px-6 py-8 text-center text-sm text-muted-foreground">
          {{ t('leases.payments.empty', 'No payments have been recorded for this lease yet.') }}
        </div>
        <div v-else class="px-6">
          <div class="md:hidden space-y-3 pb-5">
            <div
              v-for="payment in payments"
              :key="`mobile-${payment.id}`"
              class="rounded-xl border border-slate-200/70 dark:border-slate-700 p-3.5 bg-background"
            >
              <div class="flex items-start justify-between gap-3">
                <div>
                  <p class="text-xs text-muted-foreground">{{ t('leases.payments.table.dueDate', 'Due Date') }}</p>
                  <p class="text-sm font-medium text-foreground"><DateTimeDisplay date-only :value="payment.due_date" /></p>
                </div>
                <!-- Single status pill — clearance state SUPERSEDES legacy -->
                <span
                  v-if="clearancePillLabel(payment)"
                  :class="['inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium', clearancePillClass(payment)]"
                >
                  <Icon :icon="isPendingClearance(payment) ? 'mdi:clock-outline' : 'mdi:undo-variant'" :size="12" />
                  {{ clearancePillLabel(payment) }}
                </span>
                <span
                  v-else
                  :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', getPaymentStatusBadgeClass(effectivePaymentStatus(payment))]"
                >
                  {{ t(`features.payments.states.${effectivePaymentStatus(payment)}`, effectivePaymentStatus(payment)) }}
                </span>
              </div>
              <!-- Cheque clearance actions: only on pending cheques. Subtle
                   segmented control matching the desktop row's UX. -->
              <div
                v-if="isPendingClearance(payment)"
                class="mt-3 inline-flex items-stretch rounded-lg border border-amber-200 dark:border-amber-800/60 overflow-hidden shadow-sm"
              >
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300 bg-white dark:bg-transparent hover:bg-emerald-50 dark:hover:bg-emerald-900/20 transition-colors"
                  @click="openClearancePending(payment, 'clear')"
                >
                  <Icon icon="mdi:check-circle-outline" :size="14" />
                  {{ t('leases.payments.clearance.clearAction', 'Mark cleared') }}
                </button>
                <div class="w-px bg-amber-200 dark:bg-amber-800/60" aria-hidden="true" />
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold text-rose-700 dark:text-rose-300 bg-white dark:bg-transparent hover:bg-rose-50 dark:hover:bg-rose-900/20 transition-colors"
                  @click="openClearancePending(payment, 'reverse')"
                >
                  <Icon icon="mdi:undo-variant" :size="14" />
                  {{ t('leases.payments.clearance.reverseAction', 'Reverse') }}
                </button>
              </div>
              <div class="mt-3 grid grid-cols-1 sm:grid-cols-2 gap-2">
                <div>
                  <p class="text-[11px] text-muted-foreground">{{ t('leases.payments.table.amountDue', 'Amount Due') }}</p>
                  <button
                    type="button"
                    class="text-sm font-semibold text-foreground tabular-nums inline-flex items-center gap-1 hover:text-primary transition-colors"
                    @click="loadChargeBreakdown(payment)"
                  >
                    {{ formatAmount(payment.amount_due.amount) }}
                    <Icon icon="mdi:chevron-down" :size="12" :class="expandedPaymentId === payment.id ? 'rotate-180' : ''" class="transition-transform" />
                  </button>
                </div>
                <div>
                  <p class="text-[11px] text-muted-foreground">{{ t('leases.payments.table.amountPaid', 'Amount Paid') }}</p>
                  <p class="text-sm font-semibold text-foreground tabular-nums">{{ formatAmount(payment.amount_paid.amount) }}</p>
                </div>
              </div>
              <!-- Mobile charge breakdown -->
              <div v-if="expandedPaymentId === payment.id" class="mt-2 pt-2 border-t border-slate-100 dark:border-slate-700/40">
                <div v-if="isLoadingBreakdown[payment.id]" class="text-xs text-muted-foreground">{{ t('leases.payments.loadingBreakdown', 'Loading breakdown...') }}</div>
                <div v-else-if="getBreakdownItems(payment.id).length > 0" class="space-y-1">
                  <div v-for="(item, idx) in getBreakdownItems(payment.id)" :key="idx" class="flex justify-between text-xs">
                    <span class="text-muted-foreground flex items-center gap-1.5">
                      <span class="w-1.5 h-1.5 rounded-full shrink-0" :class="item.category === 'rent' ? 'bg-primary' : item.category === 'fee' ? 'bg-amber-500' : 'bg-slate-400'" />
                      {{ localizedBreakdownDescription(item, payment) }}
                      <span v-if="breakdownQtyLabel(item)" class="text-[10px] text-slate-400">{{ breakdownQtyLabel(item) }}</span>
                    </span>
                    <span class="tabular-nums font-medium">{{ formatAmount(breakdownLineAmount(item)) }}</span>
                  </div>
                  <div class="flex justify-between pt-1.5 mt-1 border-t border-slate-200 dark:border-slate-600 text-xs font-bold">
                    <span>{{ t('common.total', 'Total') }}</span>
                    <span class="tabular-nums">{{ formatAmount(paymentExpectedTotal(payment)) }}</span>
                  </div>
                  <div v-if="(payment.amount_paid?.amount ?? 0) > 0" class="flex justify-between mt-0.5 text-xs">
                    <span class="text-muted-foreground">{{ t('leases.payments.paid', 'Paid') }}</span>
                    <span class="tabular-nums font-medium text-emerald-600">−{{ formatAmount(payment.amount_paid?.amount ?? 0) }}</span>
                  </div>
                  <div v-if="outstandingAmount(payment) > 0" class="flex justify-between mt-0.5 text-xs font-bold">
                    <span class="text-amber-700">{{ t('leases.payments.outstanding', 'Outstanding') }}</span>
                    <span class="tabular-nums text-amber-700">{{ formatAmount(outstandingAmount(payment)) }}</span>
                  </div>
                  <div v-else-if="payment.status === 'overpaid' || ((payment.amount_paid?.amount ?? 0) > paymentExpectedTotal(payment) && paymentExpectedTotal(payment) > 0)" class="flex justify-between mt-0.5 text-xs font-bold">
                    <span class="text-sky-700">{{ t('leases.payments.credit', 'Credit') }}</span>
                    <span class="tabular-nums text-sky-700">+{{ formatAmount((payment.amount_paid?.amount ?? 0) - paymentExpectedTotal(payment)) }}</span>
                  </div>
                  <div v-else-if="(payment.amount_paid?.amount ?? 0) >= paymentExpectedTotal(payment) && paymentExpectedTotal(payment) > 0" class="flex justify-between mt-0.5 text-xs font-bold">
                    <span class="text-emerald-700">{{ t('leases.payments.fullyPaid', 'Fully paid') }}</span>
                    <span class="tabular-nums text-emerald-700">0</span>
                  </div>
                </div>
                <div v-else class="text-xs text-muted-foreground">{{ t('leases.payments.noBreakdown', 'No additional charges for this period.') }}</div>
              </div>
              <p class="mt-2 text-xs text-muted-foreground">
                {{ t('leases.payments.table.method', 'Method') }}: {{ payment.payment_method || '—' }}
              </p>
              <div class="mt-3 flex flex-wrap gap-2">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-medium text-slate-500 hover:text-primary hover:bg-slate-100 border border-slate-200"
                  @click="loadChargeBreakdown(payment)"
                >
                  <Icon icon="mdi:receipt-text-outline" :size="14" />
                  {{ t('leases.payments.breakdown', 'Breakdown') }}
                </button>
                <button
                  v-if="payment.status === 'pending' || payment.status === 'overdue'"
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-semibold bg-slate-100 text-slate-700 hover:bg-slate-200 border border-slate-200"
                  @click="openProcessPaymentModal(payment)"
                >
                  <Receipt class="w-3.5 h-3.5" />
                  {{ t('leases.payments.recordPayment', 'Record payment') }}
                </button>
                <template v-else-if="payment.status === 'paid' || payment.status === 'partial' || payment.status === 'overpaid'">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-semibold border border-amber-300 bg-white text-amber-700 hover:bg-amber-50 dark:bg-transparent dark:text-amber-300 dark:border-amber-700/60 dark:hover:bg-amber-900/20 transition-colors shadow-sm"
                    @click="openRefundModal(payment)"
                  >
                    <Icon icon="mdi:undo-variant" :size="14" />
                    {{ t('leases.payments.refund', 'Refund') }}
                  </button>
                </template>
              </div>
            </div>
          </div>
          <!-- Desktop: premium payment list -->
          <div class="hidden md:block space-y-2 pb-4">
            <template v-for="payment in payments" :key="payment.id">
              <div
                class="group relative rounded-xl border bg-background transition-all duration-200"
                :class="[
                  expandedPaymentId === payment.id ? 'ring-1 ring-primary/20 border-primary/30' : 'border-slate-200/60 dark:border-slate-700/50 hover:border-slate-300 dark:hover:border-slate-600',
                  isPendingClearance(payment) ? 'border-l-2 border-l-amber-400 dark:border-l-amber-500' : '',
                  isReversed(payment) ? 'opacity-75' : '',
                ]"
              >
                <!-- Main row -->
                <div class="flex items-center gap-4 px-5 py-4">
                  <!-- Status indicator dot -->
                  <div
                    class="w-2.5 h-2.5 rounded-full shrink-0"
                    :class="{
                      'bg-amber-500': isPendingClearance(payment) || payment.status === 'partial',
                      'bg-rose-500 ring-2 ring-rose-200 dark:ring-rose-900/50': isReversed(payment),
                      'bg-emerald-500': !isPendingClearance(payment) && !isReversed(payment) && payment.status === 'paid',
                      'bg-sky-500': !isPendingClearance(payment) && !isReversed(payment) && payment.status === 'overpaid',
                      'bg-slate-300 dark:bg-slate-600': !isPendingClearance(payment) && !isReversed(payment) && payment.status === 'pending',
                      'bg-rose-500': !isPendingClearance(payment) && !isReversed(payment) && payment.status === 'overdue',
                      'bg-purple-500': !isPendingClearance(payment) && !isReversed(payment) && payment.status === 'refunded',
                      'bg-slate-400': !isPendingClearance(payment) && !isReversed(payment) && (payment.status === 'cancelled' || payment.status === 'failed'),
                    }"
                  />

                  <!-- Date + period -->
                  <div class="min-w-[110px]">
                    <p class="text-sm font-semibold text-foreground"><DateTimeDisplay date-only :value="payment.due_date" /></p>
                    <p class="text-[10px] text-muted-foreground mt-0.5">{{ payment.payment_method || t('leases.payments.table.notPaid', 'Not paid') }}</p>
                  </div>

                  <!-- Amount due -->
                  <div class="flex-1 text-right">
                    <p class="text-[10px] text-muted-foreground uppercase tracking-wider">{{ t('leases.payments.table.due', 'Due') }}</p>
                    <p class="text-sm font-bold text-foreground tabular-nums">{{ formatAmount(payment.amount_due.amount) }}</p>
                  </div>

                  <!-- Amount paid (+ pending-clearance subline) -->
                  <div class="min-w-[120px] text-right">
                    <p class="text-[10px] text-muted-foreground uppercase tracking-wider">{{ t('leases.payments.table.paid', 'Paid') }}</p>
                    <p class="text-sm font-semibold tabular-nums" :class="payment.amount_paid.amount > 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground'">
                      {{ formatAmount(payment.amount_paid.amount) }}
                    </p>
                    <p v-if="isPendingClearance(payment)" class="text-[10px] font-medium text-amber-700 dark:text-amber-300 tabular-nums mt-0.5 whitespace-nowrap">
                      +{{ formatAmount(pendingClearanceAmount(payment)) }} {{ t('leases.payments.clearance.awaitingSuffix', 'awaiting') }}
                    </p>
                  </div>

                  <!-- Status badge: clearance state SUPERSEDES legacy status -->
                  <div class="min-w-[120px] text-center">
                    <span
                      v-if="clearancePillLabel(payment)"
                      :class="['inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-semibold whitespace-nowrap', clearancePillClass(payment)]"
                    >
                      <Icon
                        :icon="isPendingClearance(payment) ? 'mdi:clock-outline' : 'mdi:undo-variant'"
                        :size="12"
                      />
                      {{ clearancePillLabel(payment) }}
                    </span>
                    <span
                      v-else
                      :class="['inline-flex items-center px-2.5 py-1 rounded-lg text-[11px] font-semibold', getPaymentStatusBadgeClass(payment.status)]"
                    >
                      {{ t(`features.payments.states.${payment.status}`, payment.status) }}
                    </span>
                  </div>

                  <!-- Actions -->
                  <div class="flex items-center gap-1.5 min-w-[180px] justify-end">
                    <!-- Pending-clearance actions: subtle, grouped, no filled CTA -->
                    <template v-if="isPendingClearance(payment)">
                      <div class="inline-flex items-stretch rounded-lg border border-amber-200 dark:border-amber-800/60 overflow-hidden shadow-sm">
                        <button
                          type="button"
                          class="inline-flex items-center gap-1.5 px-2.5 py-1.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300 bg-white dark:bg-transparent hover:bg-emerald-50 dark:hover:bg-emerald-900/20 transition-colors"
                          :title="t('leases.payments.clearance.clearAction', 'Mark cleared')"
                          @click="openClearancePending(payment, 'clear')"
                        >
                          <Icon icon="mdi:check-circle-outline" :size="14" />
                          <span class="hidden lg:inline">{{ t('leases.payments.clearance.clearAction', 'Mark cleared') }}</span>
                        </button>
                        <div class="w-px bg-amber-200 dark:bg-amber-800/60" aria-hidden="true" />
                        <button
                          type="button"
                          class="inline-flex items-center gap-1.5 px-2.5 py-1.5 text-[11px] font-semibold text-rose-700 dark:text-rose-300 bg-white dark:bg-transparent hover:bg-rose-50 dark:hover:bg-rose-900/20 transition-colors"
                          :title="t('leases.payments.clearance.reverseAction', 'Reverse')"
                          @click="openClearancePending(payment, 'reverse')"
                        >
                          <Icon icon="mdi:undo-variant" :size="14" />
                          <span class="hidden lg:inline">{{ t('leases.payments.clearance.reverseAction', 'Reverse') }}</span>
                        </button>
                      </div>
                    </template>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-[11px] font-medium text-muted-foreground hover:text-foreground hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                      @click="loadChargeBreakdown(payment)"
                    >
                      <Icon icon="mdi:receipt-text-outline" :size="14" />
                      <span class="hidden lg:inline">{{ t('leases.payments.breakdown', 'Details') }}</span>
                      <Icon icon="mdi:chevron-down" :size="12" class="transition-transform" :class="expandedPaymentId === payment.id ? 'rotate-180' : ''" />
                    </button>
                    <!-- Record: hide while pending clearance — there's already an amount staged -->
                    <template v-if="!isPendingClearance(payment) && (payment.status === 'pending' || payment.status === 'overdue')">
                      <button
                        type="button"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-[11px] font-semibold bg-primary text-white hover:bg-primary/90 shadow-xs transition-colors"
                        @click="openProcessPaymentModal(payment)"
                      >
                        <Receipt class="w-3.5 h-3.5" />
                        {{ t('leases.payments.record', 'Record') }}
                      </button>
                    </template>
                    <template v-else-if="!isPendingClearance(payment) && (payment.status === 'paid' || payment.status === 'partial' || payment.status === 'overpaid')">
                      <button
                        type="button"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-[11px] font-semibold border border-amber-300 bg-white text-amber-700 hover:bg-amber-50 dark:bg-transparent dark:text-amber-300 dark:border-amber-700/60 dark:hover:bg-amber-900/20 transition-colors shadow-sm"
                        @click="openRefundModal(payment)"
                      >
                        <Icon icon="mdi:undo-variant" :size="13" />
                        {{ t('leases.payments.refund', 'Refund') }}
                      </button>
                    </template>
                  </div>
                </div>

                <!-- Expandable breakdown -->
                <div v-if="expandedPaymentId === payment.id" class="px-5 pb-4 pt-0">
                  <div class="rounded-lg bg-slate-50/80 dark:bg-slate-800/40 border border-slate-100 dark:border-slate-700/40 p-4">
                    <div v-if="isLoadingBreakdown[payment.id]" class="text-xs text-muted-foreground py-1">
                      {{ t('leases.payments.loadingBreakdown', 'Loading breakdown...') }}
                    </div>
                    <template v-else-if="getBreakdownItems(payment.id).length > 0">
                      <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest mb-3">{{ t('leases.payments.chargeBreakdown', 'Charge Breakdown') }}</p>
                      <div class="space-y-2">
                        <div
                          v-for="(item, idx) in getBreakdownItems(payment.id)"
                          :key="idx"
                          class="flex items-center justify-between"
                        >
                          <span class="text-xs text-slate-600 dark:text-slate-300 flex items-center gap-2">
                            <span
                              class="w-2 h-2 rounded-full shrink-0"
                              :class="item.category === 'rent' ? 'bg-primary' : item.category === 'fee' ? 'bg-amber-400' : 'bg-slate-400'"
                            />
                            {{ localizedBreakdownDescription(item, payment) }}
                            <span v-if="breakdownQtyLabel(item)" class="text-[10px] text-slate-400">{{ breakdownQtyLabel(item) }}</span>
                            <span v-if="item.category" class="text-[9px] text-slate-400 uppercase">{{ t(`leases.payments.category.${item.category}`, item.category) }}</span>
                          </span>
                          <span class="text-xs tabular-nums font-semibold text-foreground">
                            {{ formatAmount(breakdownLineAmount(item)) }}
                          </span>
                        </div>
                      </div>
                      <div class="flex justify-between mt-3 pt-2 border-t border-slate-200 dark:border-slate-600">
                        <span class="text-xs font-bold text-foreground">{{ t('common.total', 'Total') }}</span>
                        <span class="text-xs tabular-nums font-bold text-foreground">{{ formatAmount(paymentExpectedTotal(payment)) }}</span>
                      </div>
                      <div v-if="(payment.amount_paid?.amount ?? 0) > 0" class="flex justify-between mt-1 text-xs">
                        <span class="text-muted-foreground">{{ t('leases.payments.paid', 'Paid') }}</span>
                        <span class="tabular-nums font-medium text-emerald-600">−{{ formatAmount(payment.amount_paid?.amount ?? 0) }}</span>
                      </div>
                      <div v-if="outstandingAmount(payment) > 0" class="flex justify-between mt-1 pt-1 border-t border-slate-100 dark:border-slate-700/50 text-xs font-bold">
                        <span class="text-amber-700">{{ t('leases.payments.outstanding', 'Outstanding') }}</span>
                        <span class="tabular-nums text-amber-700">{{ formatAmount(outstandingAmount(payment)) }}</span>
                      </div>
                      <div v-else-if="payment.status === 'overpaid' || ((payment.amount_paid?.amount ?? 0) > paymentExpectedTotal(payment) && paymentExpectedTotal(payment) > 0)" class="flex justify-between mt-1 pt-1 border-t border-slate-100 dark:border-slate-700/50 text-xs font-bold">
                        <span class="text-sky-700">{{ t('leases.payments.credit', 'Credit') }}</span>
                        <span class="tabular-nums text-sky-700">+{{ formatAmount((payment.amount_paid?.amount ?? 0) - paymentExpectedTotal(payment)) }}</span>
                      </div>
                      <div v-else-if="(payment.amount_paid?.amount ?? 0) >= paymentExpectedTotal(payment) && paymentExpectedTotal(payment) > 0" class="flex justify-between mt-1 pt-1 border-t border-slate-100 dark:border-slate-700/50 text-xs font-bold">
                        <span class="text-emerald-700">{{ t('leases.payments.fullyPaid', 'Fully paid') }}</span>
                        <span class="tabular-nums text-emerald-700">0</span>
                      </div>
                    </template>
                    <div v-else class="text-xs text-muted-foreground">
                      {{ t('leases.payments.noBreakdown', 'No additional charges for this period.') }}
                    </div>

                    <!-- Refund details (Issue #379) — show whenever the
                         payment is refunded, even if the list endpoint omits
                         refund_amount / refunded_at. Originally paid stays
                         visible alongside so the user sees the full picture. -->
                    <div
                      v-if="payment.status === 'refunded' || payment.refund_amount?.amount || payment.refunded_at"
                      class="mt-3 pt-3 border-t border-slate-200 dark:border-slate-600"
                    >
                      <p class="text-[10px] font-bold text-amber-600 uppercase tracking-widest mb-2">
                        {{ t('leases.payments.refundDetails', 'Refund Details') }}
                      </p>
                      <div class="space-y-1.5">
                        <div v-if="payment.amount_paid?.amount" class="flex items-center justify-between">
                          <span class="text-xs text-slate-600 dark:text-slate-300">
                            {{ t('leases.payments.originallyPaid', 'Originally paid') }}
                          </span>
                          <span class="text-xs tabular-nums text-slate-700 dark:text-slate-200">
                            {{ formatCurrency(payment.amount_paid.amount, payment.amount_paid.currency) }}
                          </span>
                        </div>
                        <div v-if="payment.refund_amount?.amount" class="flex items-center justify-between">
                          <span class="text-xs text-amber-700 dark:text-amber-300">
                            {{ t('leases.payments.refundedAmount', 'Refunded') }}
                          </span>
                          <span class="text-xs tabular-nums font-bold text-amber-700 dark:text-amber-300">
                            -{{ formatCurrency(payment.refund_amount.amount, payment.refund_amount.currency) }}
                          </span>
                        </div>
                        <div v-if="payment.refunded_at" class="flex items-center justify-between">
                          <span class="text-xs text-slate-500 dark:text-slate-400">
                            {{ t('leases.payments.refundedOn', 'Refunded on') }}
                          </span>
                          <span class="text-xs tabular-nums text-slate-700 dark:text-slate-200">
                            {{ new Date(payment.refunded_at).toLocaleDateString() }}
                          </span>
                        </div>
                        <div v-if="payment.refund_reason" class="pt-1">
                          <span class="text-xs text-slate-500 dark:text-slate-400">
                            {{ t('leases.payments.refundReason', 'Reason') }}:
                          </span>
                          <span class="text-xs text-slate-700 dark:text-slate-200 ml-1">
                            {{ payment.refund_reason }}
                          </span>
                        </div>
                        <p
                          v-if="payment.status === 'refunded' && !payment.refund_amount?.amount && !payment.refunded_at"
                          class="text-xs text-slate-500 dark:text-slate-400 italic"
                        >
                          {{ t('leases.payments.refundDetailsUnavailable', 'Refund details not available on this list — open the payment to see the full record.') }}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- Payments pagination (client-side) -->
        <div
          v-if="paymentsTotalCount > 0"
          class="mx-6 mb-5 px-4 py-3 border border-slate-100 dark:border-slate-800 rounded-xl bg-slate-50/60 dark:bg-slate-900/20 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3"
        >
          <div class="text-xs text-slate-500 dark:text-slate-400 font-medium">
            {{ t('common.pagination.showing', 'Showing') }} {{ paymentsFrom }}–{{ paymentsTo }}
            {{ t('common.pagination.of', 'of') }} {{ paymentsTotalCount }}
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <label class="text-xs font-medium text-muted-foreground">
              {{ t('common.pagination.pageSize', 'Rows') }}
            </label>
            <select
              v-model.number="paymentsPageSize"
              class="rounded-md border border-slate-200 dark:border-slate-700 bg-background px-2.5 py-1.5 text-xs"
            >
              <option :value="10">10</option>
              <option :value="20">20</option>
              <option :value="50">50</option>
            </select>
            <button
              type="button"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs font-medium disabled:opacity-50"
              :disabled="paymentsPage <= 1"
              @click="paymentsPage = Math.max(1, paymentsPage - 1)"
            >
              {{ t('common.pagination.prev', 'Previous') }}
            </button>
            <div class="text-xs text-slate-500 dark:text-slate-400 tabular-nums px-1">
              {{ t('common.pagination.page', 'Page') }} {{ paymentsPage }}
              <span v-if="paymentsTotalPages">/ {{ paymentsTotalPages }}</span>
            </div>
            <button
              type="button"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs font-medium disabled:opacity-50"
              :disabled="paymentsTotalPages === 0 || paymentsPage >= paymentsTotalPages"
              @click="paymentsPage = Math.min(paymentsTotalPages || paymentsPage + 1, paymentsPage + 1)"
            >
              {{ t('common.pagination.next', 'Next') }}
            </button>
          </div>
        </div>
      </div>
      </template>

      <!-- Lease documents (receipts + other docs) -->
      <div v-else-if="activeLeaseTab === 'documents'" class="bg-card shadow-sm rounded-xl border border-slate-200/60 dark:border-slate-700/60 p-6 mt-6">
        <div class="flex flex-wrap items-center justify-between gap-3 mb-4">
          <h3 class="text-base font-semibold text-foreground flex items-center gap-2">
            <FileText class="w-4 h-4 text-muted-foreground" />
            {{ t('leases.documents.title', 'Lease documents') }}
          </h3>
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-primary-700 text-white hover:bg-primary-700/90 text-xs font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="!lease?.renter_id"
              :title="!lease?.renter_id ? t('leases.invoice.noRenterHint', 'Assign a renter to this lease to generate invoices') : undefined"
              @click="showGenerateInvoiceModal = true"
            >
              <Receipt class="w-3.5 h-3.5" />
              {{ t('leases.invoice.generateButton', 'Generate invoice') }}
            </button>
            <RouterLink
              :to="{ name: 'documents', query: { related_entity: `lease:${lease.id}` } }"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-border text-xs font-medium hover:bg-accent"
            >
              <ExternalLink class="w-3.5 h-3.5" />
              {{ t('leases.documents.openAll', 'Open documents center') }}
            </RouterLink>
          </div>
        </div>

        <div
          v-if="leaseDocumentsError"
          class="p-4 mb-4 rounded-md bg-red-50 dark:bg-red-900/20 text-sm text-red-700 dark:text-red-300 flex items-start gap-2"
        >
          <AlertCircle class="w-4 h-4 mt-0.5" />
          <span>{{ leaseDocumentsError }}</span>
        </div>

        <div v-if="isLoadingLeaseDocuments" class="py-6 text-center text-sm text-muted-foreground">
          {{ t('leases.documents.loading', 'Loading lease documents...') }}
        </div>
        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <div class="rounded-lg border border-border/80 p-4">
            <div class="flex items-center justify-between mb-3">
              <h4 class="text-sm font-semibold text-foreground">
                {{ t('leases.documents.receipts', 'Receipts') }}
              </h4>
              <span class="text-xs text-muted-foreground">{{ combinedReceiptDocuments.length }}</span>
            </div>
            <div v-if="combinedReceiptDocuments.length === 0" class="text-xs text-muted-foreground py-2">
              {{ t('leases.documents.noReceipts', 'No receipts yet for this lease.') }}
            </div>
            <div v-else class="space-y-2">
              <div
                v-for="doc in combinedReceiptDocuments.slice(0, 6)"
                :key="doc.id"
                class="flex items-center gap-3 rounded-lg border border-border/70 hover:border-primary/40 hover:bg-primary/5 transition-colors px-3 py-2.5"
              >
                <span class="w-8 h-8 rounded-md bg-emerald-50 dark:bg-emerald-900/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0">
                  <Receipt class="w-4 h-4" />
                </span>
                <div class="min-w-0 flex-1">
                  <p class="text-sm font-semibold text-foreground truncate">
                    {{ stripDocExt(getDocumentDisplayNumber(doc)) }}
                  </p>
                  <p class="text-[11px] text-muted-foreground">
                    <DateTimeDisplay :value="getDocumentDisplayDate(doc)" />
                  </p>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    class="inline-flex items-center justify-center w-7 h-7 rounded-md hover:bg-zinc-100 dark:hover:bg-slate-700 text-muted-foreground hover:text-foreground transition-colors"
                    :title="t('common.view', 'View')"
                    @click="openDocumentDetail(doc)"
                  >
                    <ExternalLink class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center justify-center w-7 h-7 rounded-md hover:bg-zinc-100 dark:hover:bg-slate-700 text-muted-foreground hover:text-foreground transition-colors disabled:opacity-50"
                    :disabled="downloadingDocumentId === doc.id || isSyntheticDocument(doc)"
                    :title="t('documents.detail.downloadPdf', 'Download PDF')"
                    @click="downloadDocument(doc)"
                  >
                    <Download class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <div class="rounded-lg border border-border/80 p-4">
            <div class="flex items-center justify-between mb-3">
              <h4 class="text-sm font-semibold text-foreground">
                {{ t('leases.documents.otherDocuments', 'Other documents') }}
              </h4>
              <span class="text-xs text-muted-foreground">{{ otherLeaseDocuments.length }}</span>
            </div>
            <div v-if="otherLeaseDocuments.length === 0" class="text-xs text-muted-foreground py-2">
              {{ t('leases.documents.noOtherDocuments', 'No other documents linked to this lease yet.') }}
            </div>
            <div v-else class="space-y-2">
              <div
                v-for="doc in otherLeaseDocuments.slice(0, 6)"
                :key="doc.id"
                class="flex items-center gap-3 rounded-lg border border-border/70 hover:border-primary/40 hover:bg-primary/5 transition-colors px-3 py-2.5"
              >
                <span class="w-8 h-8 rounded-md bg-primary-50 dark:bg-primary-900/20 text-primary flex items-center justify-center shrink-0">
                  <FileText class="w-4 h-4" />
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <p class="text-sm font-semibold text-foreground truncate">
                      {{ stripDocExt(getDocumentDisplayNumber(doc)) }}
                    </p>
                    <span class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium bg-zinc-50 dark:bg-slate-800/50 text-zinc-600 dark:text-zinc-400 border border-zinc-200/70 dark:border-slate-700/70 capitalize">
                      {{ getDocumentTypeLabel(doc) }}
                    </span>
                  </div>
                  <p class="text-[11px] text-muted-foreground">
                    <DateTimeDisplay :value="getDocumentDisplayDate(doc)" />
                  </p>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    class="inline-flex items-center justify-center w-7 h-7 rounded-md hover:bg-zinc-100 dark:hover:bg-slate-700 text-muted-foreground hover:text-foreground transition-colors"
                    :title="t('common.view', 'View')"
                    @click="openDocumentDetail(doc)"
                  >
                    <ExternalLink class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center justify-center w-7 h-7 rounded-md hover:bg-zinc-100 dark:hover:bg-slate-700 text-muted-foreground hover:text-foreground transition-colors disabled:opacity-50"
                    :disabled="downloadingDocumentId === doc.id"
                    :title="t('documents.detail.downloadPdf', 'Download PDF')"
                    @click="downloadDocument(doc)"
                  >
                    <Download class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Generate invoice modal (same UX as Renter detail: renter fixed, pick lease-scoped details → generate → refresh) -->
      <GenerateRenterInvoiceModal
        v-if="lease"
        :is-open="showGenerateInvoiceModal"
        :renter-id="lease.renter_id ?? ''"
        :renter-name="primaryRenterName || lease.renter_name || ''"
        :renter-email="lease.tenant?.email ?? lease.renter_email ?? ''"
        :renter-phone="lease.tenant?.phone ?? lease.renter_phone ?? ''"
        :renter-code="''"
        :leases="[lease]"
        @close="showGenerateInvoiceModal = false"
        @success="fetchLeaseDocuments()"
      />

      <!-- Synthetic receipt view modal -->
      <div
        v-if="showSyntheticReceiptModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showSyntheticReceiptModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-3">
            {{ t('leases.documents.receiptPreviewTitle', 'Receipt preview') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ t('leases.documents.syntheticHint', 'Receipt metadata is available, but the generated document file is not yet linked by backend.') }}
          </p>
          <div class="rounded-lg border border-border/70 p-3 space-y-1.5 text-sm">
            <p><span class="text-muted-foreground">{{ t('leases.payments.table.status', 'Status') }}:</span> <span class="font-medium">{{ syntheticReceiptModalPayment?.status || '—' }}</span></p>
            <p><span class="text-muted-foreground">{{ t('leases.payments.fields.amountReceived', 'Amount received') }}:</span> <span class="font-medium">{{ formatCurrency(syntheticReceiptModalPayment?.amount_paid?.amount ?? syntheticReceiptModalPayment?.amount_due?.amount ?? 0, syntheticReceiptModalPayment?.amount_paid?.currency ?? syntheticReceiptModalPayment?.amount_due?.currency ?? 'XOF') }}</span></p>
            <p><span class="text-muted-foreground">{{ t('leases.payments.fields.paymentMethod', 'Payment method') }}:</span> <span class="font-medium">{{ syntheticReceiptModalPayment?.payment_method || '—' }}</span></p>
            <p><span class="text-muted-foreground">{{ t('leases.payments.fields.transactionId', 'Transaction ID') }}:</span> <span class="font-medium">{{ syntheticReceiptModalPayment?.external_transaction_id || '—' }}</span></p>
            <p><span class="text-muted-foreground">{{ t('leases.payments.table.dueDate', 'Due Date') }}:</span> <span class="font-medium"><DateTimeDisplay :value="syntheticReceiptModalPayment?.paid_date || syntheticReceiptModalPayment?.updated_at || syntheticReceiptModalPayment?.due_date || ''" /></span></p>
          </div>
          <div class="mt-5 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
              @click="showSyntheticReceiptModal = false"
            >
              {{ t('common.buttons.close', 'Close') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors"
              @click="openGenerateReceiptFromSynthetic"
            >
              {{ t('leases.actions.generateReceipt', 'Generate receipt') }}
            </button>
          </div>
        </div>
      </div>

      <!-- PDF preview modal -->
      <div
        v-if="showPdfPreviewModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-3 sm:p-6"
        @click.self="showPdfPreviewModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl w-full max-w-5xl h-[85vh] flex flex-col">
          <div class="px-4 py-3 border-b border-border flex items-center justify-between gap-3">
            <h3 class="text-sm sm:text-base font-semibold text-foreground truncate">
              {{ pdfPreviewTitle || t('documents.detail.documentPreview', 'Document Preview') }}
            </h3>
            <div class="flex items-center gap-2">
              <a
                :href="pdfPreviewUrl"
                target="_blank"
                rel="noopener"
                class="px-3 py-1.5 rounded-md border border-border text-xs font-medium hover:bg-accent"
              >
                {{ t('documents.detail.openInNewTab', 'Open in new tab') }}
              </a>
              <button
                type="button"
                class="px-3 py-1.5 rounded-md border border-border text-xs font-medium hover:bg-accent"
                @click="showPdfPreviewModal = false"
              >
                {{ t('common.buttons.close', 'Close') }}
              </button>
            </div>
          </div>
          <div class="flex-1 bg-muted/20">
            <iframe
              v-if="pdfPreviewUrl"
              :src="pdfPreviewUrl"
              class="w-full h-full"
              :title="pdfPreviewTitle || t('documents.detail.documentPreview', 'Document Preview')"
            />
          </div>
        </div>
      </div>

      <!-- Create Payment Sheet -->
      <Sheet :open="showCreatePaymentModal" direction="right" @update:open="showCreatePaymentModal = $event">
        <div class="flex flex-col h-full overflow-y-auto p-6">
          <h3 class="text-lg font-semibold text-foreground mb-1">
            {{ scheduleForLater
              ? t('leases.payments.scheduleTitle', 'Schedule a payment')
              : t('leases.payments.recordTitle', 'Record payment') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ scheduleForLater
              ? t('leases.payments.scheduleDesc', 'Register a pending payment without recording money received yet.')
              : t('leases.payments.recordDesc', 'Enter the amount received and how it was paid. The receipt is generated automatically.') }}
          </p>

          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.payments.fields.amount', 'Amount (XOF)') }}
              </label>
              <input
                v-model="newPaymentAmount"
                type="number"
                min="1"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ scheduleForLater
                  ? t('leases.payments.fields.dueDate', 'Due Date')
                  : t('leases.payments.fields.paidDate', 'Paid date') }}
              </label>
              <DatePicker
                v-model="newPaymentDueDate"
                :placeholder="t('leases.payments.fields.dueDate', 'Due Date')"
                size="md"
              />
            </div>

            <!-- Method + cheque + notes only relevant when actually recording.
                 Hidden when "Schedule for later" is on so the modal stays
                 minimal for the drafting case. -->
            <template v-if="!scheduleForLater">
              <div>
                <label class="block text-sm font-medium text-muted-foreground mb-1">
                  {{ t('leases.payments.fields.method', 'Payment method') }}
                </label>
                <select
                  v-model="newPaymentMethod"
                  class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
                >
                  <option v-for="m in PAYMENT_METHODS" :key="m.value" :value="m.value">{{ m.label }}</option>
                </select>
              </div>

              <ChequePaymentFields
                v-if="newPaymentMethod === 'check'"
                v-model="newPaymentChequeFields"
              />

              <div>
                <label class="block text-sm font-medium text-muted-foreground mb-1">
                  {{ t('leases.payments.fields.notes', 'Notes') }}
                  <span class="text-xs text-zinc-400 ml-1">({{ t('common.optional', 'Optional') }})</span>
                </label>
                <textarea
                  v-model="newPaymentNotes"
                  rows="2"
                  class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
                  :placeholder="t('leases.payments.fields.notesPlaceholder', 'Reference, comment…')"
                />
              </div>
            </template>

            <label class="flex items-center gap-2 cursor-pointer pt-1">
              <input
                v-model="scheduleForLater"
                type="checkbox"
                class="h-4 w-4 rounded border-zinc-300 text-primary focus:ring-primary"
              />
              <span class="text-xs text-muted-foreground">
                {{ t('leases.payments.scheduleForLater', 'Schedule for later (don\'t record receipt yet)') }}
              </span>
            </label>
          </div>

          <p class="mt-4 text-xs text-muted-foreground leading-relaxed rounded-md border border-primary-200/60 bg-primary-50/50 dark:border-primary-900/40 dark:bg-primary-700/20 px-3 py-2">
            {{
              t(
                'leases.payments.financialLedgerHintModal',
                'For a full rent ledger, open a renter financial account for this lease in Accounts.',
              )
            }}
            <RouterLink :to="{ name: 'accounts' }" class="font-semibold text-primary hover:underline ml-1">
              {{ t('leases.payments.openAccounts', 'Open Accounts') }}
            </RouterLink>
          </p>

          <div class="mt-6 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
              @click="showCreatePaymentModal = false"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
              :disabled="isLoadingPayments"
              @click="handleCreatePayment"
            >
              <template v-if="isLoadingPayments">{{ t('common.labels.loading', 'Loading...') }}</template>
              <template v-else>
                {{ scheduleForLater
                  ? t('leases.payments.scheduleSubmit', 'Schedule payment')
                  : t('leases.payments.recordSubmit', 'Record payment') }}
              </template>
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Record payment (process) sheet -->
      <Sheet :open="!!paymentToProcess" direction="right" @update:open="(v) => { if (!v) paymentToProcess = null }">
        <div class="flex flex-col h-full overflow-y-auto p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">
            {{ t('leases.payments.recordPaymentTitle', 'Record payment received') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ t('leases.payments.recordPaymentDesc', 'Enter the amount received and payment method.') }}
          </p>

          <!--
            Flat amount-due summary. Itemized breakdown intentionally not shown
            here — that belongs on the formal invoice document, not the payment
            recording flow. (See openProcessPaymentModal comment.)
          -->
          <div v-if="paymentToProcess?.amount_due" class="mb-4 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50/60 dark:bg-slate-800/30 px-4 py-3 flex items-center justify-between">
            <span class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">{{ t('leases.payments.amountDue', 'Amount due') }}</span>
            <span class="tabular-nums text-base font-semibold text-slate-900 dark:text-slate-100">
              {{ formatAmount(paymentToProcess.amount_due.amount) }} {{ paymentToProcess.amount_due.currency }}
            </span>
          </div>

          <p class="text-xs text-muted-foreground leading-relaxed mb-4 rounded-md border border-primary-200/60 bg-primary-50/50 dark:border-primary-900/40 dark:bg-primary-700/20 px-3 py-2">
            {{
              t(
                'leases.payments.financialLedgerHintModal',
                'For a full rent ledger, open a renter financial account for this lease in Accounts.',
              )
            }}
            <RouterLink :to="{ name: 'accounts' }" class="font-semibold text-primary hover:underline ml-1">
              {{ t('leases.payments.openAccounts', 'Open Accounts') }}
            </RouterLink>
          </p>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.payments.fields.amountReceived', 'Amount received') }} ({{ paymentToProcess?.amount_due?.currency ?? 'XOF' }})
              </label>
              <input
                v-model="processAmount"
                type="number"
                min="1"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.payments.fields.paymentMethod', 'Payment method') }}
              </label>
              <select
                v-model="processMethod"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              >
                <option v-for="opt in PAYMENT_METHODS" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
              </select>
            </div>
            <!-- Cheque-only fields (Bank, Number, optional cheque scan with OCR).
                 When OCR succeeds, also populate the amount/notes from extracted data. -->
            <ChequePaymentFields
              v-if="processMethod === 'check'"
              v-model="processChequeFields"
              @ocr-extracted="onChequeOcrExtracted"
            />
            <!--
              Transaction ID input intentionally omitted. It is auto-generated
              at submit time as `${METHOD}-${epoch}`, matching the OG POC.
              The user has no reason to type it.
            -->
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.payments.fields.notes', 'Notes') }} ({{ t('common.optional', 'optional') }})
              </label>
              <input
                v-model="processNotes"
                type="text"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
              @click="paymentToProcess = null"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
              :disabled="isProcessingPayment || !Number(processAmount) || (processMethod === 'check' && (!processChequeFields.cheque_bank.trim() || !processChequeFields.cheque_number.trim()))"
              @click="handleProcessPayment"
            >
              {{ isProcessingPayment ? t('common.labels.loading', 'Loading...') : t('leases.payments.recordPayment', 'Record payment') }}
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Refund modal -->
      <div
        v-if="paymentToRefund"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="paymentToRefund = null"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-1">
            {{ t('leases.payments.refundTitle', 'Refund payment') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ t('leases.payments.refundDesc2', 'Refund all or part of what the renter has paid.') }}
          </p>

          <!-- Live breakdown: paid · refund · remaining -->
          <div class="rounded-lg border border-border bg-muted/30 px-4 py-3 mb-4 space-y-1.5 text-xs">
            <div class="flex justify-between">
              <span class="text-muted-foreground">{{ t('leases.payments.paid', 'Paid') }}</span>
              <span class="tabular-nums font-medium">{{ formatCurrency(refundEffectivePaid.amount, refundEffectivePaid.currency) }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-muted-foreground">{{ t('leases.payments.refundAmountLabel', 'Refunding') }}</span>
              <span class="tabular-nums font-medium text-amber-700">−{{ formatCurrency(Math.min(Number(refundAmount) || 0, refundEffectivePaid.amount), refundEffectivePaid.currency) }}</span>
            </div>
            <div class="flex justify-between pt-1.5 border-t border-border font-bold">
              <span>{{ t('leases.payments.remaining', 'Remaining paid') }}</span>
              <span class="tabular-nums">{{ formatCurrency(Math.max(0, refundEffectivePaid.amount - (Number(refundAmount) || 0)), refundEffectivePaid.currency) }}</span>
            </div>
          </div>

          <p class="text-xs text-muted-foreground mb-4 rounded-md bg-muted/60 px-3 py-2">
            {{ t('leases.payments.refundHint', 'If refund fails, the feature may be temporarily unavailable. Please try again later or contact support.') }}
          </p>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.payments.fields.refundAmount', 'Refund amount') }} ({{ refundEffectivePaid.currency }})
              </label>
              <input
                v-model="refundAmount"
                type="number"
                min="0"
                :max="refundEffectivePaid.amount"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.payments.fields.reason', 'Reason') }} *
              </label>
              <input
                v-model="refundReason"
                type="text"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
                :placeholder="t('leases.payments.fields.reasonPlaceholder', 'e.g. Overpayment correction')"
              />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
              @click="paymentToRefund = null"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-amber-600 text-white text-sm font-medium hover:bg-amber-700 transition-colors disabled:opacity-50"
              :disabled="isRefundingPayment"
              @click="handleRefund"
            >
              {{ isRefundingPayment ? t('common.labels.loading', 'Loading...') : t('leases.payments.refund', 'Refund') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Add Party Modal -->
      <div
        v-if="showAddPartyModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showAddPartyModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">
            {{ t('leases.parties.addPartyTitle', 'Add Party to Lease') }}
          </h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.renter', 'Renter') }}
              </label>
              <input
                v-model="renterSearchQuery"
                type="text"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
                :placeholder="t('leases.parties.fields.searchRenter', 'Search by name or email...')"
                @input="searchRenters"
              />
              <!-- Loading indicator -->
              <div v-if="isLoadingRenters" class="mt-1 px-3 py-3 border border-border rounded-md text-sm text-muted-foreground text-center">
                {{ t('common.labels.searching', 'Searching...') }}
              </div>
              <!-- Search results -->
              <div v-else-if="renterSearchResults.length > 0" class="mt-1 max-h-40 overflow-auto border border-border rounded-md divide-y divide-border">
                <button
                  v-for="r in renterSearchResults"
                  :key="r.id"
                  type="button"
                  class="w-full px-3 py-2 text-left text-sm hover:bg-muted transition-colors"
                  @click="selectRenterForParty(r)"
                >
                  {{ r.first_name }} {{ r.last_name }} – {{ r.email }}
                </button>
              </div>
              <!-- No results -->
              <div v-else-if="renterSearchQuery.trim().length >= 2 && !addPartyForm.renter_id" class="mt-1 px-3 py-3 border border-border rounded-md text-sm text-muted-foreground text-center">
                {{ t('leases.parties.noRentersFound', 'No renters found for "{query}"', { query: renterSearchQuery.trim() }) }}
              </div>
              <p v-if="addPartyForm.renter_id" class="mt-1 text-xs text-muted-foreground">
                {{ t('leases.parties.selected', 'Selected') }}: {{ renterSearchQuery }}
              </p>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.role', 'Role') }}
              </label>
              <select
                v-model="addPartyForm.role"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary bg-background"
              >
                <option v-for="opt in PARTY_ROLES" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.responsibility', 'Responsibility %') }}
              </label>
              <input
                v-model.number="addPartyForm.responsible_share"
                type="number"
                min="0"
                max="100"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
                :placeholder="t('leases.parties.fields.responsibilityPlaceholder', '0-100')"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.notes', 'Notes') }}
              </label>
              <textarea
                v-model="addPartyForm.notes"
                rows="2"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
              @click="showAddPartyModal = false"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
              :disabled="isLoadingParties"
              @click="handleAddParty"
            >
              {{ isLoadingParties ? t('common.labels.loading', 'Loading...') : t('leases.parties.addParty', 'Add Party') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Edit Party Modal -->
      <div
        v-if="showEditPartyModal && editingParty"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showEditPartyModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">
            {{ t('leases.parties.editPartyTitle', 'Edit Party') }} – {{ getPartyDisplayName(editingParty) }}
          </h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.role', 'Role') }}
              </label>
              <select
                v-model="editPartyRole"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary bg-background"
              >
                <option v-for="opt in PARTY_ROLES" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.responsibility', 'Responsibility %') }}
              </label>
              <input
                v-model="editPartyShare"
                type="number"
                min="0"
                max="100"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.parties.fields.notes', 'Notes') }}
              </label>
              <textarea
                v-model="editPartyNotes"
                rows="2"
                class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary"
              />
            </div>
            <div class="flex items-center gap-2">
              <input
                id="edit-party-signed"
                v-model="editPartyHasSigned"
                type="checkbox"
                class="rounded border-border"
              />
              <label for="edit-party-signed" class="text-sm text-foreground">
                {{ t('leases.parties.fields.hasSigned', 'Has signed') }}
              </label>
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
              @click="showEditPartyModal = false; editingParty = null"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
              :disabled="isLoadingParties"
              @click="handleEditParty"
            >
              {{ isLoadingParties ? t('common.labels.loading', 'Loading...') : t('common.buttons.save', 'Save') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Party Detail Side Sheet -->
      <Sheet v-model:open="showPartyDetail" direction="right">
        <div v-if="selectedParty" class="flex flex-col h-full">
          <!-- Header -->
          <div class="px-6 py-5 border-b border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-foreground">{{ getPartyDisplayName(selectedParty) }}</h3>
                <p v-if="selectedParty.renter_code" class="text-sm text-muted-foreground mt-0.5">{{ selectedParty.renter_code }}</p>
              </div>
              <button
                type="button"
                class="p-2 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors"
                @click="showPartyDetail = false"
              >
                <XCircle class="w-5 h-5 text-muted-foreground" />
              </button>
            </div>
          </div>

          <!-- Body -->
          <div class="flex-1 overflow-y-auto px-6 py-5 space-y-6">
            <!-- Role & Status -->
            <div>
              <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.parties.detail.roleStatus', 'Role & Status') }}</h4>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.table.role', 'Role') }}</p>
                  <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', getPartyRoleBadgeClass(selectedParty.role)]">
                    {{ getPartyRoleLabel(selectedParty.role) }}
                  </span>
                </div>
                <div>
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.active', 'Active') }}</p>
                  <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', selectedParty.is_active ? 'bg-primary-100 text-primary-700' : 'bg-red-100 text-red-700']">
                    {{ selectedParty.is_active ? t('common.yes', 'Yes') : t('common.no', 'No') }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Signature -->
            <div>
              <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.parties.detail.signature', 'Signature') }}</h4>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.fields.hasSigned', 'Has signed') }}</p>
                  <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', selectedParty.has_signed ? 'bg-primary-100 text-primary-700' : 'bg-amber-100 text-amber-700']">
                    {{ selectedParty.has_signed ? t('common.yes', 'Yes') : t('common.no', 'No') }}
                  </span>
                </div>
                <div v-if="selectedParty.signed_at">
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.signedAt', 'Signed at') }}</p>
                  <DateTimeDisplay :value="selectedParty.signed_at" class="text-sm text-foreground" />
                </div>
              </div>
            </div>

            <!-- Responsibility -->
            <div v-if="selectedParty.responsible_share !== undefined && selectedParty.responsible_share !== null">
              <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.parties.detail.responsibility', 'Responsibility') }}</h4>
              <div class="flex items-center gap-2">
                <div class="flex-1 bg-slate-100 dark:bg-slate-800 rounded-full h-2.5 overflow-hidden">
                  <div class="bg-primary h-full rounded-full" :style="{ width: `${selectedParty.responsible_share}%` }"></div>
                </div>
                <span class="text-sm font-medium text-foreground">{{ selectedParty.responsible_share }}%</span>
              </div>
            </div>

            <!-- Contact Info -->
            <div v-if="selectedParty.renter?.email || selectedParty.renter?.phone || partyRenterDetails[selectedParty.renter_id]?.email">
              <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.parties.detail.contact', 'Contact') }}</h4>
              <div class="space-y-3">
                <div v-if="selectedParty.renter?.email || partyRenterDetails[selectedParty.renter_id]?.email">
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.table.email', 'Email') }}</p>
                  <p class="text-sm text-foreground">{{ selectedParty.renter?.email ?? partyRenterDetails[selectedParty.renter_id]?.email }}</p>
                </div>
                <div v-if="selectedParty.renter?.phone">
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.phone', 'Phone') }}</p>
                  <p class="text-sm text-foreground">{{ selectedParty.renter.phone }}</p>
                </div>
              </div>
            </div>

            <!-- Dates -->
            <div>
              <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.parties.detail.dates', 'Dates') }}</h4>
              <div class="space-y-3">
                <div>
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.joinedAt', 'Joined') }}</p>
                  <DateTimeDisplay :value="selectedParty.joined_at" class="text-sm text-foreground" />
                </div>
                <div v-if="selectedParty.left_at">
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.leftAt', 'Left') }}</p>
                  <DateTimeDisplay :value="selectedParty.left_at" class="text-sm text-foreground" />
                </div>
                <div v-if="selectedParty.leave_reason">
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.leaveReason', 'Leave reason') }}</p>
                  <p class="text-sm text-foreground">{{ selectedParty.leave_reason }}</p>
                </div>
                <div>
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.createdAt', 'Created') }}</p>
                  <DateTimeDisplay :value="selectedParty.created_at" class="text-sm text-foreground" />
                </div>
                <div>
                  <p class="text-xs text-muted-foreground mb-1">{{ t('leases.parties.detail.updatedAt', 'Last updated') }}</p>
                  <DateTimeDisplay :value="selectedParty.updated_at" class="text-sm text-foreground" />
                </div>
              </div>
            </div>

            <!-- Notes -->
            <div v-if="selectedParty.notes">
              <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.parties.fields.notes', 'Notes') }}</h4>
              <div class="bg-slate-50 dark:bg-slate-800 rounded-lg p-3 border border-slate-200 dark:border-slate-700">
                <p class="text-sm text-foreground whitespace-pre-wrap">{{ selectedParty.notes }}</p>
              </div>
            </div>
          </div>

          <!-- Footer Actions -->
          <div class="px-6 py-4 border-t border-slate-200 dark:border-slate-700 flex items-center gap-3">
            <RouterLink
              v-if="selectedParty.renter_id"
              :to="`/renter-management/${selectedParty.renter_id}`"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-white hover:bg-primary/90 text-sm font-medium transition-colors"
            >
              <Icon icon="mdi:account" :size="16" />
              {{ t('leases.parties.viewRenter', 'View renter') }}
            </RouterLink>
            <button
              v-if="!isPrimaryFromLease(selectedParty)"
              type="button"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-slate-200 text-sm font-medium text-foreground hover:bg-slate-50 transition-colors dark:border-slate-700 dark:hover:bg-slate-800"
              @click="showPartyDetail = false; openEditPartyModal(selectedParty)"
            >
              <Pencil class="w-4 h-4" />
              {{ t('leases.actions.edit', 'Edit') }}
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Sign lease modal -->
      <div
        v-if="showSignModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showSignModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('leases.lifecycle.signTitle', 'Sign lease') }}</h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">{{ t('leases.lifecycle.signedContractUrl', 'Signed contract URL') }}</label>
              <input
                v-model="signContractUrl"
                type="url"
                class="w-full px-3 py-2 border border-border rounded-md text-sm"
                :placeholder="'https://...'"
              />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showSignModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</button>
            <button type="button" class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50" :disabled="isLifecycleSubmitting" @click="submitSign">{{ t('leases.lifecycle.sign', 'Sign lease') }}</button>
          </div>
        </div>
      </div>

      <!-- Activate failed modal: explain error and offer Edit lease to fix (e.g. start date) -->
      <div
        v-if="showActivateErrorModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showActivateErrorModal = false"
      >
        <div class="bg-card border border-border rounded-xl shadow-xl max-w-md w-full mx-4 p-6">
          <div class="flex items-start gap-3 mb-4">
            <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-amber-100 dark:bg-amber-900/30">
              <Icon icon="mdi:calendar-alert" class="h-5 w-5 text-amber-600 dark:text-amber-400" />
            </div>
            <div class="min-w-0 flex-1">
              <h3 class="text-lg font-semibold text-foreground">
                {{ t('leases.lifecycle.activateFailedTitle', "Can't activate yet") }}
              </h3>
              <p class="mt-2 text-sm text-muted-foreground">
                {{ activateErrorMessage }}
              </p>
            </div>
          </div>
          <div class="flex flex-col-reverse sm:flex-row justify-end gap-2 mt-6">
            <button
              type="button"
              class="px-4 py-2 rounded-lg border border-border text-sm font-medium text-foreground hover:bg-accent transition-colors"
              @click="showActivateErrorModal = false; activateErrorMessage = ''"
            >
              {{ t('common.buttons.close', 'Close') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-lg bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors"
              @click="closeActivateErrorModalAndEdit"
            >
              {{ t('leases.lifecycle.activateFailedEditCta', 'Edit lease') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Terminate lease modal -->
      <div
        v-if="showTerminateModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showTerminateModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('leases.lifecycle.terminateTitle', 'Terminate lease') }}</h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">{{ t('leases.lifecycle.terminateReason', 'Reason') }} (required)</label>
              <textarea v-model="terminateReason" rows="3" class="w-full px-3 py-2 border border-border rounded-md text-sm" :placeholder="t('leases.lifecycle.terminateReasonPlaceholder', 'e.g. Tenant moved out...')" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">{{ t('leases.lifecycle.terminateDate', 'Termination date') }}</label>
              <DatePicker
                v-model="terminateDate"
                :placeholder="t('leases.lifecycle.terminateDate', 'Termination date')"
                size="md"
              />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showTerminateModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</button>
            <button type="button" class="px-4 py-2 rounded-md bg-red-600 text-white text-sm font-medium disabled:opacity-50" :disabled="isLifecycleSubmitting" @click="submitTerminate">{{ t('leases.lifecycle.terminate', 'Terminate') }}</button>
          </div>
        </div>
      </div>

      <!-- Cancel lease modal -->
      <div
        v-if="showCancelModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showCancelModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('leases.lifecycle.cancelTitle', 'Cancel lease') }}</h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">{{ t('leases.lifecycle.cancelReason', 'Reason') }} (required)</label>
              <textarea v-model="cancelReason" rows="3" class="w-full px-3 py-2 border border-border rounded-md text-sm" :placeholder="t('leases.lifecycle.cancelReasonPlaceholder', 'e.g. Application withdrawn...')" />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showCancelModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</button>
            <button type="button" class="px-4 py-2 rounded-md bg-zinc-600 text-white text-sm font-medium disabled:opacity-50" :disabled="!cancelReason.trim() || isLifecycleSubmitting" @click="submitCancel">{{ t('leases.lifecycle.cancel', 'Cancel lease') }}</button>
          </div>
        </div>
      </div>

      <!-- Renew lease modal -->
      <div
        v-if="showRenewModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showRenewModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('leases.lifecycle.renewTitle', 'Renew lease') }}</h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">{{ t('leases.lifecycle.newEndDate', 'New end date') }}</label>
              <DatePicker
                v-model="renewEndDate"
                :placeholder="t('leases.lifecycle.newEndDate', 'New end date')"
                :disable-past="true"
                size="md"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">{{ t('leases.lifecycle.newRent', 'New monthly rent (optional)') }}</label>
              <input v-model="renewRentAmount" type="number" min="0" step="1" class="w-full px-3 py-2 border border-border rounded-md text-sm" :placeholder="lease?.monthly_rent?.amount?.toString()" />
            </div>
          </div>
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showRenewModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</button>
            <button type="button" class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50" :disabled="!renewEndDate || isLifecycleSubmitting" @click="submitRenew">{{ t('leases.lifecycle.renew', 'Renew') }}</button>
          </div>
        </div>
      </div>

      <!-- Validate lease result modal -->
      <div
        v-if="showValidateModal && validationResult"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm"
        @click.self="showValidateModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6 max-h-[90vh] overflow-auto">
          <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('leases.lifecycle.validateTitle', 'Lease validation') }}</h3>
          <div class="space-y-3 text-sm">
            <p>
              <span class="font-medium">{{ t('leases.lifecycle.isValid', 'Valid') }}:</span>
              <span :class="validationResult.is_valid ? 'text-green-600' : 'text-red-600'">{{ validationResult.is_valid ? t('common.yes', 'Yes') : t('common.no', 'No') }}</span>
            </p>
            <p>
              <span class="font-medium">{{ t('leases.lifecycle.canActivate', 'Can activate') }}:</span>
              <span :class="validationResult.can_activate ? 'text-green-600' : 'text-muted-foreground'">{{ validationResult.can_activate ? t('common.yes', 'Yes') : t('common.no', 'No') }}</span>
            </p>
            <div v-if="validationResult.errors?.length">
              <p class="font-medium text-red-600">{{ t('leases.lifecycle.errors', 'Errors') }}</p>
              <ul class="list-disc list-inside text-red-600 space-y-1 mt-1">
                <li v-for="(e, i) in validationResult.errors" :key="i">{{ e.message }}</li>
              </ul>
            </div>
            <div v-if="validationResult.warnings?.length">
              <p class="font-medium text-amber-600">{{ t('leases.lifecycle.warnings', 'Warnings') }}</p>
              <ul class="list-disc list-inside text-amber-600 space-y-1 mt-1">
                <li v-for="(w, i) in validationResult.warnings" :key="i">{{ w.message }}</li>
              </ul>
            </div>
          </div>
          <div class="mt-6 flex justify-end">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showValidateModal = false">{{ t('common.buttons.close', 'Close') }}</button>
          </div>
        </div>
      </div>

      <!-- Create amendment side sheet -->
      <Sheet v-model:open="showCreateAmendmentModal" direction="right">
        <div class="flex flex-col h-full">
          <div class="px-6 py-5 border-b border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold text-foreground">{{ t('leases.amendments.create', 'Create amendment') }}</h3>
              <button type="button" class="p-2 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors" @click="showCreateAmendmentModal = false">
                <XCircle class="w-5 h-5 text-muted-foreground" />
              </button>
            </div>
          </div>
          <div class="flex-1 overflow-y-auto px-6 py-5 space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.type', 'Type') }} *
              </label>
              <select v-model="amendmentForm.amendmentType" class="w-full px-3 py-2 border border-border rounded-md text-sm">
                <option value="" disabled>{{ t('leases.amendments.selectType', 'Select type') }}</option>
                <option value="rent_change">{{ t('leases.amendments.types.rent_change', 'Rent change') }}</option>
                <option value="term_extension">{{ t('leases.amendments.types.term_extension', 'Term extension') }}</option>
                <option value="term_modification">{{ t('leases.amendments.types.term_modification', 'Term modification') }}</option>
                <option value="party_change">{{ t('leases.amendments.types.party_change', 'Party change') }}</option>
                <option value="other">{{ t('leases.amendments.types.other', 'Other') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.effectiveDate', 'Effective date') }} *
              </label>
              <DatePicker v-model="amendmentForm.effectiveDate" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.description', 'Description') }} *
              </label>
              <textarea
                v-model="amendmentForm.description"
                rows="3"
                class="w-full px-3 py-2 border border-border rounded-md text-sm"
                :placeholder="t('leases.amendments.descriptionPlaceholder', 'Describe this amendment')"
              />
            </div>
            <div v-if="amendmentForm.amendmentType === 'rent_change'">
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.newRent', 'New rent') }} *
              </label>
              <input v-model="amendmentForm.newRentAmount" type="number" min="0" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
            <div v-if="amendmentForm.amendmentType === 'term_extension'">
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.newEndDate', 'New end date') }} *
              </label>
              <DatePicker v-model="amendmentForm.newEndDate" />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-slate-200 dark:border-slate-700 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showCreateAmendmentModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50"
              :disabled="!canSubmitAmendment || isSubmittingAmendment"
              @click="submitCreateAmendment"
            >
              {{ t('leases.amendments.create', 'Create amendment') }}
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Amendment details modal -->
      <div
        v-if="showAmendmentDetailsModal && selectedAmendment"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-3 sm:p-6"
        @click.self="showAmendmentDetailsModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-lg w-full p-6">
          <div class="flex items-start justify-between gap-3 mb-4">
            <h3 class="text-lg font-semibold text-foreground">
              {{ selectedAmendment.amendment_number || t('leases.amendments.item', 'Amendment') }}
            </h3>
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-200">
              {{ selectedAmendment.status }}
            </span>
          </div>
          <dl class="space-y-3 text-sm">
            <div>
              <dt class="text-muted-foreground">{{ t('leases.amendments.type', 'Type') }}</dt>
              <dd class="text-foreground font-medium">{{ t(`leases.amendments.types.${selectedAmendment.amendment_type}`, selectedAmendment.amendment_type) }}</dd>
            </div>
            <div>
              <dt class="text-muted-foreground">{{ t('leases.amendments.effectiveDate', 'Effective date') }}</dt>
              <dd class="text-foreground"><DateTimeDisplay :value="selectedAmendment.effective_date" /></dd>
            </div>
            <div>
              <dt class="text-muted-foreground">{{ t('leases.amendments.description', 'Description') }}</dt>
              <dd class="text-foreground whitespace-pre-wrap">{{ selectedAmendment.description || '-' }}</dd>
            </div>
            <div v-if="selectedAmendment.new_rent">
              <dt class="text-muted-foreground">{{ t('leases.amendments.newRent', 'New rent') }}</dt>
              <dd class="text-foreground">{{ formatCurrency(selectedAmendment.new_rent.amount, selectedAmendment.new_rent.currency) }}</dd>
            </div>
            <div v-if="selectedAmendment.new_end_date">
              <dt class="text-muted-foreground">{{ t('leases.amendments.newEndDate', 'New end date') }}</dt>
              <dd class="text-foreground"><DateTimeDisplay :value="selectedAmendment.new_end_date" /></dd>
            </div>
          </dl>
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showAmendmentDetailsModal = false">
              {{ t('common.buttons.close', 'Close') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50"
              :disabled="selectedAmendment.status !== 'draft'"
              @click="showAmendmentDetailsModal = false; openEditAmendmentModal(selectedAmendment)"
            >
              {{ t('common.buttons.edit', 'Edit') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Edit amendment side sheet -->
      <Sheet v-model:open="showEditAmendmentModal" direction="right">
        <div v-if="selectedAmendment" class="flex flex-col h-full">
          <div class="px-6 py-5 border-b border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold text-foreground">{{ t('leases.amendments.edit', 'Edit amendment') }}</h3>
              <button type="button" class="p-2 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors" @click="showEditAmendmentModal = false">
                <XCircle class="w-5 h-5 text-muted-foreground" />
              </button>
            </div>
          </div>
          <div class="flex-1 overflow-y-auto px-6 py-5 space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.type', 'Type') }}
              </label>
              <input
                :value="t(`leases.amendments.types.${editAmendmentForm.amendmentType}`, editAmendmentForm.amendmentType || '-')"
                type="text"
                readonly
                class="w-full px-3 py-2 border border-border rounded-md text-sm bg-muted/40"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.effectiveDate', 'Effective date') }} *
              </label>
              <DatePicker v-model="editAmendmentForm.effectiveDate" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.description', 'Description') }} *
              </label>
              <textarea
                v-model="editAmendmentForm.description"
                rows="3"
                class="w-full px-3 py-2 border border-border rounded-md text-sm"
              />
            </div>
            <div v-if="editAmendmentForm.amendmentType === 'rent_change'">
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.newRent', 'New rent') }} *
              </label>
              <input v-model="editAmendmentForm.newRentAmount" type="number" min="0" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
            <div v-if="editAmendmentForm.amendmentType === 'term_extension'">
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.amendments.newEndDate', 'New end date') }} *
              </label>
              <DatePicker v-model="editAmendmentForm.newEndDate" />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-slate-200 dark:border-slate-700 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showEditAmendmentModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50"
              :disabled="!canSubmitEditAmendment || isUpdatingAmendment"
              @click="submitEditAmendment"
            >
              {{ t('common.buttons.save', 'Save') }}
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Create transfer side sheet -->
      <Sheet v-model:open="showCreateTransferModal" direction="right">
        <div class="flex flex-col h-full">
          <div class="px-6 py-5 border-b border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold text-foreground">{{ t('leases.transfers.create', 'Create transfer') }}</h3>
              <button type="button" class="p-2 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors" @click="showCreateTransferModal = false">
                <XCircle class="w-5 h-5 text-muted-foreground" />
              </button>
            </div>
          </div>
          <div class="flex-1 overflow-y-auto px-6 py-5 space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.toRenter', 'To renter') }} *
              </label>
              <div class="relative">
                <input
                  v-model="transferRenterQuery"
                  type="text"
                  class="w-full px-3 py-2 border border-border rounded-md text-sm"
                  :placeholder="t('leases.transfers.toRenterPlaceholder', 'Search renter by name, email, or code')"
                />
                <div
                  v-if="transferRenterResults.length > 0"
                  class="absolute z-20 mt-1 w-full rounded-md border border-border bg-card shadow-lg max-h-56 overflow-auto"
                >
                  <button
                    v-for="r in transferRenterResults"
                    :key="r.id"
                    type="button"
                    class="w-full text-left px-3 py-2 hover:bg-accent border-b border-border last:border-b-0"
                    @click="selectTransferRenter(r)"
                  >
                    <p class="text-sm font-medium text-foreground">
                      {{ `${r.first_name || ''} ${r.last_name || ''}`.trim() || r.email || r.id }}
                    </p>
                    <p class="text-xs text-muted-foreground">
                      {{ r.renter_code || r.email || r.id }}
                    </p>
                  </button>
                </div>
              </div>
              <p v-if="isSearchingTransferRenter" class="text-xs text-muted-foreground mt-1">
                {{ t('common.loading', 'Loading...') }}
              </p>
              <p class="text-xs text-muted-foreground mt-1">
                {{ t('leases.transfers.searchHint', 'Current lease renter(s) are automatically excluded.') }}
              </p>
              <div
                v-if="selectedTransferRenter"
                class="mt-2 inline-flex items-center gap-2 rounded-md border border-primary-300/60 bg-primary-50 dark:bg-primary-700/20 dark:border-primary-800/70 px-2.5 py-1.5"
              >
                <span class="text-xs text-primary-700 dark:text-primary-300">
                  {{ t('leases.transfers.selectedRenter', 'Selected') }}:
                  {{ `${selectedTransferRenter.first_name || ''} ${selectedTransferRenter.last_name || ''}`.trim() || selectedTransferRenter.email || selectedTransferRenter.id }}
                </span>
                <button
                  type="button"
                  class="text-xs text-primary-700 dark:text-primary-300 underline"
                  @click="clearSelectedTransferRenter"
                >
                  {{ t('common.buttons.clear', 'Clear') }}
                </button>
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.type', 'Type') }} *
              </label>
              <select v-model="transferForm.transferType" class="w-full px-3 py-2 border border-border rounded-md text-sm">
                <option value="" disabled>{{ t('leases.transfers.selectType', 'Select type') }}</option>
                <option value="full_transfer">{{ t('leases.transfers.types.full_transfer', 'Full transfer') }}</option>
                <option value="sublease">{{ t('leases.transfers.types.sublease', 'Sublease') }}</option>
                <option value="assignment">{{ t('leases.transfers.types.assignment', 'Assignment') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.effectiveDate', 'Effective date') }} *
              </label>
              <DatePicker v-model="transferForm.effectiveDate" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.description', 'Description') }} *
              </label>
              <textarea
                v-model="transferForm.description"
                rows="3"
                class="w-full px-3 py-2 border border-border rounded-md text-sm"
                :placeholder="t('leases.transfers.descriptionPlaceholder', 'Describe this transfer')"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.depositAction', 'Deposit action') }}
              </label>
              <select v-model="transferForm.depositAction" class="w-full px-3 py-2 border border-border rounded-md text-sm">
                <option value="">{{ t('leases.transfers.selectDepositAction', 'Select deposit action') }}</option>
                <option value="transfer">{{ t('leases.transfers.depositActions.transfer', 'Transfer deposit') }}</option>
                <option value="refund_and_collect">{{ t('leases.transfers.depositActions.refund_and_collect', 'Refund and collect') }}</option>
                <option value="retain">{{ t('leases.transfers.depositActions.retain', 'Retain') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.newMonthlyRent', 'New monthly rent') }}
              </label>
              <input v-model="transferForm.newMonthlyRentAmount" type="number" min="0" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.transferFee', 'Transfer fee') }}
              </label>
              <input v-model="transferForm.transferFeeAmount" type="number" min="0" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-slate-200 dark:border-slate-700 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showCreateTransferModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50"
              :disabled="!canSubmitTransfer || isSubmittingTransfer"
              @click="submitCreateTransfer"
            >
              {{ t('leases.transfers.create', 'Create transfer') }}
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Transfer details modal -->
      <div
        v-if="showTransferDetailsModal && selectedTransfer"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-3 sm:p-6"
        @click.self="showTransferDetailsModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-xl w-full p-6">
          <div class="flex items-start justify-between gap-3 mb-4">
            <h3 class="text-lg font-semibold text-foreground">
              {{ selectedTransfer.transfer_number ? `TRF-${selectedTransfer.transfer_number}` : t('leases.transfers.item', 'Transfer') }}
            </h3>
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-200">
              {{ selectedTransfer.status }}
            </span>
          </div>
          <dl class="space-y-3 text-sm">
            <div>
              <dt class="text-muted-foreground">{{ t('leases.transfers.type', 'Type') }}</dt>
              <dd class="text-foreground font-medium">{{ formatTransferType(selectedTransfer.transfer_type) }}</dd>
            </div>
            <div>
              <dt class="text-muted-foreground">{{ t('leases.transfers.effectiveDate', 'Effective date') }}</dt>
              <dd class="text-foreground"><DateTimeDisplay :value="selectedTransfer.effective_date" /></dd>
            </div>
            <div>
              <dt class="text-muted-foreground">{{ t('leases.transfers.from', 'From') }}</dt>
              <dd class="text-foreground">{{ getTransferRenterLabel(selectedTransfer.from_renter_id) }}</dd>
            </div>
            <div>
              <dt class="text-muted-foreground">{{ t('leases.transfers.to', 'To') }}</dt>
              <dd class="text-foreground">{{ getTransferRenterLabel(selectedTransfer.to_renter_id) }}</dd>
            </div>
            <div>
              <dt class="text-muted-foreground">{{ t('leases.transfers.description', 'Description') }}</dt>
              <dd class="text-foreground whitespace-pre-wrap">{{ selectedTransfer.description || '-' }}</dd>
            </div>
            <div v-if="selectedTransfer.new_monthly_rent">
              <dt class="text-muted-foreground">{{ t('leases.transfers.newMonthlyRent', 'New monthly rent') }}</dt>
              <dd class="text-foreground">{{ formatCurrency(selectedTransfer.new_monthly_rent.amount, selectedTransfer.new_monthly_rent.currency) }}</dd>
            </div>
            <div v-if="selectedTransfer.transfer_fee">
              <dt class="text-muted-foreground">{{ t('leases.transfers.transferFee', 'Transfer fee') }}</dt>
              <dd class="text-foreground">{{ formatCurrency(selectedTransfer.transfer_fee.amount, selectedTransfer.transfer_fee.currency) }}</dd>
            </div>
          </dl>
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showTransferDetailsModal = false">
              {{ t('common.buttons.close', 'Close') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50"
              :disabled="selectedTransfer.status !== 'draft'"
              @click="showTransferDetailsModal = false; openEditTransferModal(selectedTransfer)"
            >
              {{ t('common.buttons.edit', 'Edit') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Edit transfer side sheet -->
      <Sheet v-model:open="showEditTransferModal" direction="right">
        <div v-if="selectedTransfer" class="flex flex-col h-full">
          <div class="px-6 py-5 border-b border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold text-foreground">{{ t('leases.transfers.edit', 'Edit transfer') }}</h3>
              <button type="button" class="p-2 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors" @click="showEditTransferModal = false">
                <XCircle class="w-5 h-5 text-muted-foreground" />
              </button>
            </div>
          </div>
          <div class="flex-1 overflow-y-auto px-6 py-5 space-y-4">
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.effectiveDate', 'Effective date') }} *
              </label>
              <DatePicker v-model="editTransferForm.effectiveDate" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.description', 'Description') }} *
              </label>
              <textarea v-model="editTransferForm.description" rows="3" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.depositAction', 'Deposit action') }}
              </label>
              <select v-model="editTransferForm.depositAction" class="w-full px-3 py-2 border border-border rounded-md text-sm">
                <option value="">{{ t('leases.transfers.selectDepositAction', 'Select deposit action') }}</option>
                <option value="transfer">{{ t('leases.transfers.depositActions.transfer', 'Transfer deposit') }}</option>
                <option value="refund_and_collect">{{ t('leases.transfers.depositActions.refund_and_collect', 'Refund and collect') }}</option>
                <option value="retain">{{ t('leases.transfers.depositActions.retain', 'Retain') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.newMonthlyRent', 'New monthly rent') }}
              </label>
              <input v-model="editTransferForm.newMonthlyRentAmount" type="number" min="0" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
            <div>
              <label class="block text-sm font-medium text-muted-foreground mb-1">
                {{ t('leases.transfers.transferFee', 'Transfer fee') }}
              </label>
              <input v-model="editTransferForm.transferFeeAmount" type="number" min="0" class="w-full px-3 py-2 border border-border rounded-md text-sm" />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-slate-200 dark:border-slate-700 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showEditTransferModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium disabled:opacity-50"
              :disabled="!canSubmitEditTransfer || isUpdatingTransfer"
              @click="submitEditTransfer"
            >
              {{ t('common.buttons.save', 'Save') }}
            </button>
          </div>
        </div>
      </Sheet>

      <!-- Reject transfer modal -->
      <div
        v-if="showRejectTransferModal && selectedTransfer"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-3 sm:p-6"
        @click.self="showRejectTransferModal = false"
      >
        <div class="bg-card border border-border rounded-lg shadow-xl max-w-md w-full p-6">
          <h3 class="text-lg font-semibold text-foreground mb-4">{{ t('leases.transfers.reject', 'Reject transfer') }}</h3>
          <label class="block text-sm font-medium text-muted-foreground mb-1">
            {{ t('leases.transfers.rejectReason', 'Reason') }} *
          </label>
          <textarea
            v-model="rejectTransferReason"
            rows="3"
            class="w-full px-3 py-2 border border-border rounded-md text-sm"
            :placeholder="t('leases.transfers.rejectReasonPlaceholder', 'Add rejection reason')"
          />
          <div class="mt-6 flex justify-end gap-2">
            <button type="button" class="px-4 py-2 rounded-md border border-border text-sm hover:bg-accent" @click="showRejectTransferModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-md bg-rose-600 text-white text-sm font-medium disabled:opacity-50"
              :disabled="!rejectTransferReason.trim() || isTransferActionLoading"
              @click="submitRejectTransfer"
            >
              {{ t('leases.transfers.reject', 'Reject') }}
            </button>
          </div>
        </div>
      </div>
    </div>
    </div>

    <!-- Legacy Payments Import Wizard (PoC parity) -->
    <BulkImportWizard
      v-model:is-open="showLegacyImportWizard"
      :initial-type="'renter_payments'"
      :allowed-types="['renter_payments']"
      @import-completed="fetchPayments"
    />

    <!-- Cheque clearance dialog (PoC parity wave 4) -->
    <ClearPaymentDialog
      :is-open="!!clearanceDialog"
      :mode="clearanceDialog?.mode ?? 'clear'"
      :is-submitting="isSubmittingClearance"
      @close="closeClearanceDialog"
      @submit="handleClearanceSubmit"
    />
  </div>
</template>

