<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { formatDocumentNumber } from '@/utils/documentNumber'
import {
  FileText,
  Plus,
  Send,
  Archive,
  RefreshCw,
  Eye,
  Search,
  ChevronLeft,
  ChevronRight,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { useRouter, useRoute } from 'vue-router'
import { customConfirm } from '@/utils/confirm'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { isRenter } from '@/utils/userRole'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import SearchInput from '@/components/ui/SearchInput.vue'

const router = useRouter()
const route = useRoute()
const { record403Permission } = useRolePermissions()
const { t } = useTranslation()
const toast = useToast()
const authStore = useAuthStore()

const documents = ref<GeneratedDocument[]>([])
const isLoading = ref(false)
const selectedDocumentType = ref<string>('all')
const documentStatusFilter = ref<string>('all')
const searchDocumentNumber = ref<string>('')

// Pagination
const PAGE_SIZE_OPTIONS = [10, 20, 50] as const
const pageSize = ref(20)
const currentPage = ref(1)
const totalCount = ref(0)
const totalPages = ref(0)
const hasNext = ref(false)
const hasPrevious = ref(false)
const listContainerRef = ref<HTMLElement | null>(null)

// Renter: resolved profile id from leases so we only request documents for this renter (related_entity=renter:id).
const renterProfileIdForDocuments = ref<string | null>(null)

const DOCUMENT_TYPE_TABS = [
  { value: 'all', labelKey: 'documents.management.allTypes' },
  { value: 'invoice', labelKey: 'documents.types.invoice' },
  { value: 'lease', labelKey: 'documents.types.lease' },
  { value: 'receipt', labelKey: 'documents.types.receipt' },
  { value: 'statement', labelKey: 'documents.types.statement' },
  { value: 'notice', labelKey: 'documents.types.notice' },
  { value: 'letter', labelKey: 'documents.types.letter' },
  { value: 'contract', labelKey: 'documents.types.contract' },
  { value: 'inspection', labelKey: 'documents.types.inspection' },
  { value: 'termination', labelKey: 'documents.types.termination' },
  { value: 'renewal', labelKey: 'documents.types.renewal' },
  { value: 'report', labelKey: 'documents.types.report' },
  { value: 'work_order', labelKey: 'documents.types.work_order' },
  { value: 'proposal_invoice', labelKey: 'documents.types.proposal_invoice' },
]

const breadcrumbItems = computed(() => [{ label: t('documents.title', 'Documents') }])

const filteredDocuments = computed(() => documents.value)

const paginationRangeText = computed(() => {
  if (totalCount.value === 0) return null
  const start = (currentPage.value - 1) * pageSize.value + 1
  const end = Math.min(currentPage.value * pageSize.value, totalCount.value)
  return { start, end }
})

const showingRangeLabel = computed(() => {
  const range = paginationRangeText.value
  if (!range) return ''
  return t('documents.management.showingRange', 'Showing {{start}}–{{end}} of {{total}}', {
    start: range.start,
    end: range.end,
    total: totalCount.value,
  })
})

const pageOfLabel = computed(() =>
  t('documents.management.pageOf', 'Page {{current}} of {{total}}', {
    current: currentPage.value,
    total: totalPages.value || 1,
  }),
)


// Raw API document may use different casing (id/ID, document_id, etc.)
type RawDoc = Record<string, unknown>
const normalizeDocument = (document: RawDoc): GeneratedDocument => {
  const d = document as Record<string, unknown>
  return {
    id: (d.id ?? d.ID ?? d.document_id) as string,
    document_id: (d.document_id ?? d.ID ?? d.id) as string,
    document_number: String(d.document_number ?? d.DocumentNumber ?? d.number ?? d.Number ?? ''),
    number: String(d.number ?? d.Number ?? d.document_number ?? d.DocumentNumber ?? ''),
    document_type: String(d.document_type ?? d.DocumentType ?? ''),
    template_id: d.template_id != null || d.TemplateID != null ? String(d.template_id ?? d.TemplateID) : undefined,
    template_version: Number(d.template_version ?? d.TemplateVersion ?? 1),
    title: String(d.title ?? d.Title ?? ''),
    description: String(d.description ?? d.Description ?? ''),
    language: String(d.language ?? d.Language ?? 'en'),
    html_content: String(d.html_content ?? d.HTMLContent ?? ''),
    pdf_path: String(d.pdf_path ?? d.PDFPath ?? ''),
    pdf_url: String(d.pdf_url ?? d.PDFUrl ?? d.pdf_path ?? d.PDFPath ?? ''),
    file_url: String(d.file_url ?? d.FileUrl ?? d.pdf_url ?? d.PDFUrl ?? d.pdf_path ?? d.PDFPath ?? ''),
    file_size: Number(d.file_size ?? d.FileSize ?? 0),
    status: String(d.status ?? d.Status ?? 'generated'),
    generated_at: String(d.generated_at ?? d.GeneratedAt ?? ''),
    sent_at: (d.sent_at ?? d.SentAt) as string | null,
    archived_at: (d.archived_at ?? d.ArchivedAt) as string | null,
    related_entity: String(d.related_entity ?? d.RelatedEntity ?? ''),
    generated_by: String(d.generated_by ?? d.GeneratedBy ?? ''),
    created_at: String(d.created_at ?? d.CreatedAt ?? ''),
    updated_at: String(d.updated_at ?? d.UpdatedAt ?? ''),
  }
}

// Resolve renter profile id from leases (same as RenterInvoicePage). Used when user is renter to scope documents.
const resolveRenterProfileId = async (): Promise<string | null> => {
  if (renterProfileIdForDocuments.value) return renterProfileIdForDocuments.value
  if (!authStore.user?.email || !isRenter()) return null
  try {
    const allLeases = await leaseApi.getLeases()
    const userEmail = (authStore.user.email || '').toLowerCase()
    const myLeases = allLeases.filter(
      (l: Lease) => (l.renter_email || '').toLowerCase() === userEmail,
    )
    const firstLease = myLeases[0]
    if (firstLease?.renter_id) {
      renterProfileIdForDocuments.value = firstLease.renter_id
      return firstLease.renter_id
    }
  } catch (e) {
    console.error('Failed to resolve renter profile for documents:', e)
  }
  return null
}

const fetchDocuments = async () => {
  // Wait for authentication to be ready
  if (!authStore.isInitialized) {
    let waitCount = 0
    while (!authStore.isInitialized && waitCount < 50) {
      await new Promise(resolve => setTimeout(resolve, 100))
      waitCount++
    }
  }

  if (!authStore.isAuthenticated) {
    console.warn('Not authenticated, skipping documents load')
    isLoading.value = false
    return
  }

  isLoading.value = true
  try {
    const params: Record<string, string | number | undefined> = {
      limit: pageSize.value,
      offset: (currentPage.value - 1) * pageSize.value,
    }
    if (selectedDocumentType.value !== 'all') {
      params.document_type = selectedDocumentType.value
    }
    if (documentStatusFilter.value !== 'all') {
      params.status = documentStatusFilter.value
    }

    // Renter must only see their own documents: scope by related_entity=renter:{profile_id}.
    if (isRenter()) {
      const renterId = await resolveRenterProfileId()
      if (renterId) {
        params.related_entity = `renter:${renterId}`
      } else {
        // Renter but no lease match: show empty (do not request unscoped list).
        documents.value = []
        totalCount.value = 0
        totalPages.value = 0
        hasNext.value = false
        hasPrevious.value = false
        isLoading.value = false
        return
      }
    }

    const response = await documentApi.listDocuments(params)
    const rawDocuments = (response.documents ?? response.Documents ?? []) as unknown as RawDoc[]
    documents.value = rawDocuments.map(normalizeDocument)
    totalCount.value = response.total ?? 0
    totalPages.value = response.total_pages ?? (Math.ceil((response.total ?? 0) / pageSize.value) || 1)
    hasNext.value = response.has_next ?? false
    hasPrevious.value = response.has_previous ?? false
    // Clamp current page if it exceeds total (e.g. after changing page size)
    if (currentPage.value > totalPages.value && totalPages.value > 0) {
      currentPage.value = totalPages.value
    }
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('documents:read')
    else {
      if (err?.response?.status !== 401) {
        toast.error({
          key: 'documents.list.fetchError',
          fallback: 'Failed to load documents',
        })
      }
      console.error('Failed to fetch documents:', error)
    }
  } finally {
    isLoading.value = false
  }
}

const handleDocumentTypeTab = (value: string) => {
  selectedDocumentType.value = value
  currentPage.value = 1
  fetchDocuments()
}

const handleSearchByNumber = async () => {
  if (!searchDocumentNumber.value.trim()) {
    toast.error({
      key: 'documents.search.empty',
      fallback: 'Please enter a document number',
    })
    return
  }

  try {
    const document = await documentApi.getDocumentByNumber(searchDocumentNumber.value.trim())
    router.push(`/documents/${document.id || document.document_id}`)
  } catch {
    toast.error({
      key: 'documents.search.notFound',
      fallback: `Document not found: ${searchDocumentNumber.value}`,
    })
  }
}

const handleSendDocument = async (documentId: string) => {
  const doc = documents.value.find(
    (d) => (d.id || d.document_id) === documentId,
  )

  if (doc && doc.status !== 'generated') {
    toast.error({
      key: 'documents.send.wrongStatus',
      fallback: `Document must be in "generated" status to be sent. Current status: ${doc.status}`,
    })
    return
  }

  const recipient = prompt('Enter recipient email address:')
  if (!recipient || !recipient.trim()) {
    toast.error({
      key: 'documents.send.noRecipient',
      fallback: 'Recipient email is required',
    })
    return
  }

  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(recipient.trim())) {
    toast.error({
      key: 'documents.send.invalidEmail',
      fallback: 'Please enter a valid email address',
    })
    return
  }

  try {
    await documentApi.sendDocument(documentId, recipient.trim())
    toast.success({
      key: 'documents.send.success',
      fallback: 'Document sent successfully',
    })
    await fetchDocuments()
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string; details?: string } }; message?: string }
    const errorMessage = e?.response?.data?.message || e?.response?.data?.details || e?.message || t('documents.errors.sendFailed', 'Failed to send document')
    toast.error({
      key: 'documents.send.error',
      fallback: errorMessage,
    })
  }
}

const handleArchiveDocument = async (documentId: string) => {
  const confirmed = await customConfirm(
    t('documents.archive.confirm', 'Are you sure you want to archive this document?'),
    {
      title: t('documents.archive.title', 'Archive Document'),
      type: 'warning',
      confirmText: t('documents.archive.button', 'Archive'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) return

  try {
    await documentApi.archiveDocument(documentId)
    toast.success({
      key: 'documents.archive.success',
      fallback: 'Document archived successfully',
    })
    await fetchDocuments()
  } catch {
    toast.error({
      key: 'documents.archive.error',
      fallback: 'Failed to archive document',
    })
  }
}

const handleRegenerateDocument = async (documentId: string) => {
  try {
    await documentApi.regenerateDocument(documentId)
    toast.success({
      key: 'documents.regenerateSuccess',
      fallback: 'Document regenerated successfully',
    })
    await fetchDocuments()
  } catch (error: unknown) {
    if (error instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(error, { toast, router, t })
      return
    }
    toast.error({
      key: 'documents.messages.regenerateError',
      fallback: 'Failed to regenerate document',
    })
  }
}


// Format a date string using the current i18next locale (day-month-year).
const formatDate = (dateString?: string | null): string => {
  if (!dateString) return ''
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-GB'
  return new Date(dateString).toLocaleDateString(locale, { day: '2-digit', month: '2-digit', year: 'numeric' })
}

// Translate raw backend type value (e.g. "statement") via i18n. Falls back to humanized value.
const getDocumentTypeLabel = (type: string): string => {
  if (!type) return ''
  const key = `documents.types.${type}`
  const translated = t(key, '')
  if (translated && translated !== key) return translated
  return type.charAt(0).toUpperCase() + type.slice(1).replace(/_/g, ' ')
}

// Intercept legacy English titles like "Statement Document", "Invoice Document" and return the localized form.
// If the title doesn't match the pattern, return it unchanged.
const formatDocumentTitle = (title: string | undefined | null, documentType?: string): string => {
  if (!title) return ''
  const match = title.match(/^([A-Za-z_]+)\s+Document$/i)
  if (match) {
    const rawType = (documentType || match[1] || '').toLowerCase()
    const typeLabel = getDocumentTypeLabel(rawType)
    return t('documents.titlePattern', '{{type}} Document', { type: typeLabel })
  }
  return title
}

/**
 * Per-row wrapper that reshapes backend document_number into the POC
 * display form (PREFIX-ENTITY-MM-YYYY-SEQ). Display-only.
 */
const displayDocumentNumber = (doc: { document_number?: string; number?: string; generated_at?: string; created_at?: string; related_entity?: string }): string => {
  return formatDocumentNumber(doc.document_number || doc.number || '', {
    generatedAt: doc.generated_at || doc.created_at,
    relatedEntity: doc.related_entity,
  })
}

const getDocumentTypeBadge = (type: string) => {
  const typeMap: Record<string, { variant: 'default' | 'secondary' | 'outline'; labelKey: string; bgColor: string; textColor: string }> = {
    invoice: { variant: 'default', labelKey: 'documents.types.invoice', bgColor: 'bg-primary-100', textColor: 'text-primary-700' },
    lease: { variant: 'default', labelKey: 'documents.types.lease', bgColor: 'bg-primary-100', textColor: 'text-primary-700' },
    receipt: { variant: 'secondary', labelKey: 'documents.types.receipt', bgColor: 'bg-green-100', textColor: 'text-green-700' },
    contract: { variant: 'default', labelKey: 'documents.types.contract', bgColor: 'bg-purple-100', textColor: 'text-purple-700' },
    inspection: { variant: 'secondary', labelKey: 'documents.types.inspection', bgColor: 'bg-amber-100', textColor: 'text-amber-700' },
    letter: { variant: 'outline', labelKey: 'documents.types.letter', bgColor: 'bg-indigo-100', textColor: 'text-indigo-700' },
    notice: { variant: 'outline', labelKey: 'documents.types.notice', bgColor: 'bg-orange-100', textColor: 'text-orange-700' },
    statement: { variant: 'secondary', labelKey: 'documents.types.statement', bgColor: 'bg-cyan-100', textColor: 'text-cyan-700' },
    proposal_invoice: { variant: 'default', labelKey: 'documents.types.proposal_invoice', bgColor: 'bg-pink-100', textColor: 'text-pink-700' },
    report: { variant: 'secondary', labelKey: 'documents.types.report', bgColor: 'bg-slate-100', textColor: 'text-slate-700' },
    work_order: { variant: 'outline', labelKey: 'documents.types.work_order', bgColor: 'bg-yellow-100', textColor: 'text-yellow-700' },
    termination: { variant: 'outline', labelKey: 'documents.types.termination', bgColor: 'bg-red-100', textColor: 'text-red-700' },
    renewal: { variant: 'default', labelKey: 'documents.types.renewal', bgColor: 'bg-primary-100', textColor: 'text-primary-700' },
  }
  const badgeConfig = typeMap[type] || { variant: 'outline' as const, labelKey: '', bgColor: 'bg-zinc-100', textColor: 'text-zinc-700' }
  return {
    ...badgeConfig,
    label: badgeConfig.labelKey ? t(badgeConfig.labelKey, type) : type,
  }
}

onMounted(() => {
  const queryType = String(route.query?.document_type || '').toLowerCase()
  if (queryType && DOCUMENT_TYPE_TABS.some((t) => t.value === queryType)) {
    selectedDocumentType.value = queryType
  }
  fetchDocuments()
})
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="documents:read" />
    <PageHeader
      :title="t('documents.management.generatedDocumentsTitle', 'Generated Documents')"
      :description="t('documents.management.generatedDocumentsDescription', 'View and manage generated documents')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button variant="default" @click="$router.push('/documents/generate')">
          <Plus class="h-4 w-4" />
          {{ t('documents.management.generateDocument', 'Generate Document') }}
        </Button>
      </template>
    </PageHeader>

    <!-- Search and filters -->
    <div class="mb-4 space-y-3">
      <!-- Search -->
      <SearchInput
        v-model="searchDocumentNumber"
        :placeholder="t('documents.management.searchByDocumentNumber', 'Search by document number...')"
        @search="handleSearchByNumber"
      />
      <!-- Filters row -->
      <div class="flex items-center gap-3 flex-wrap">
        <select
          v-model="documentStatusFilter"
          @change="currentPage = 1; fetchDocuments()"
          class="h-9 px-3 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary text-zinc-700 bg-white text-sm"
        >
          <option value="all">{{ t('documents.management.allDocuments', 'All Documents') }}</option>
          <option value="generated">{{ t('documents.management.generated', 'Generated') }}</option>
          <option value="sent">{{ t('documents.management.sent', 'Sent') }}</option>
          <option value="archived">{{ t('documents.management.archived', 'Archived') }}</option>
        </select>
        <select
          v-model.number="pageSize"
          @change="currentPage = 1; fetchDocuments()"
          class="h-9 px-3 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 text-zinc-700 bg-white text-sm w-20"
        >
          <option v-for="n in PAGE_SIZE_OPTIONS" :key="n" :value="n">{{ n }}</option>
        </select>
      </div>
    </div>

    <!-- Document type tabs (like template selection) -->
    <div class="sticky -top-6 z-10 bg-white -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 border-b border-zinc-200 mb-6 overflow-x-auto scrollbar-hide">
      <nav class="flex gap-0 min-w-max" role="tablist">
        <button
          v-for="tab in DOCUMENT_TYPE_TABS"
          :key="tab.value"
          type="button"
          role="tab"
          :aria-selected="selectedDocumentType === tab.value"
          :class="[
            'px-4 py-3 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
            selectedDocumentType === tab.value
              ? 'border-primary-500 dark:border-primary text-primary dark:text-primary'
              : 'border-transparent text-zinc-500 dark:text-muted-foreground hover:text-zinc-700 dark:hover:text-foreground hover:border-zinc-300 dark:hover:border-border',
          ]"
          @click="handleDocumentTypeTab(tab.value)"
        >
          {{ tab.value === 'all' ? t('documents.management.allTypes', 'All Types') : t(tab.labelKey, tab.value) }}
        </button>
      </nav>
    </div>

    <!-- Generated documents list -->
    <div ref="listContainerRef">
      <div class="flex flex-wrap items-center justify-between gap-4 mb-4">
        <h2 class="text-xl font-semibold tracking-tight text-foreground">
          {{ t('documents.management.generatedDocuments', 'Generated Documents') }}
          <span v-if="!isLoading" class="text-muted-foreground font-normal text-base">({{ totalCount }})</span>
        </h2>
      </div>

      <div v-if="isLoading" class="text-center py-12">
        <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
        <p class="mt-2 text-zinc-600 font-sans">{{ t('documents.management.loadingDocuments', 'Loading documents...') }}</p>
      </div>

      <div v-else-if="filteredDocuments.length === 0" class="text-center py-12">
        <FileText class="h-12 w-12 text-zinc-400 mx-auto mb-4" />
        <p class="text-zinc-600 font-sans">{{ t('documents.management.noDocuments', 'No documents found') }}</p>
      </div>

      <div v-else class="space-y-4">
        <Card
          v-for="document in filteredDocuments"
          :key="document.id || document.document_id"
          class="hover:shadow-md transition-shadow"
        >
          <CardContent class="p-4 sm:p-6">
            <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
              <div class="flex-1">
                <div class="flex items-center gap-3 mb-2">
                  <!--
                    Primary label is the formatted document_number (e.g.
                    INV-0001-02026) — matches the Lease Detail convention so
                    invoices/receipts look the same wherever they appear.
                    A friendlier title (when backend supplies one) is shown
                    as a secondary line; generic backend fallbacks like
                    "Invoice Document" are suppressed by formatDocumentTitle.
                  -->
                  <CardTitle class="text-lg font-mono">
                    {{ displayDocumentNumber(document) || t('documents.detail.document', 'Document') }}
                  </CardTitle>
                  <Badge
                    :variant="getDocumentTypeBadge(document.document_type).variant"
                    :class="[
                      getDocumentTypeBadge(document.document_type).bgColor,
                      getDocumentTypeBadge(document.document_type).textColor,
                      'border-0'
                    ]"
                  >
                    {{ getDocumentTypeBadge(document.document_type).label }}
                  </Badge>
                </div>
                <!-- Optional friendly title (only when backend supplied a
                     meaningful one — generic "Invoice Document" strings get
                     filtered out by formatDocumentTitle returning the type
                     label, which we then skip if it equals the badge). -->
                <p
                  v-if="document.title && formatDocumentTitle(document.title, document.document_type) && !/^[A-Za-z_]+\s+Document$/i.test(document.title)"
                  class="text-sm text-foreground font-medium mb-1"
                >
                  {{ formatDocumentTitle(document.title, document.document_type) }}
                </p>
                <p class="text-sm text-zinc-600 font-sans mb-2">
                  {{ t('documents.management.typeLabel', 'Type:') }} {{ getDocumentTypeLabel(document.document_type) }}
                </p>
                <p v-if="document.generated_at || document.created_at" class="text-xs text-zinc-500 font-sans">
                  {{ t('documents.management.generatedLabel', 'Generated:') }} {{ formatDate(document.generated_at || document.created_at) }}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  @click="$router.push(`/documents/${document.id || document.document_id}`)"
                >
                  <Eye class="h-4 w-4" />
                  {{ t('common.buttons.view', 'View') }}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  @click="handleRegenerateDocument(document.id || document.document_id || '')"
                >
                  <RefreshCw class="h-4 w-4" />
                  {{ t('documents.management.regenerateDocument', 'Regenerate') }}
                </Button>
                <Button
                  v-if="document.status === 'generated'"
                  variant="outline"
                  size="sm"
                  @click="handleSendDocument(document.id || document.document_id || '')"
                >
                  <Send class="h-4 w-4" />
                  {{ t('documents.management.sendDocument', 'Send') }}
                </Button>
                <Button
                  v-else-if="document.status === 'sent'"
                  variant="outline"
                  size="sm"
                  disabled
                  :title="t('documents.management.alreadySent', 'Already Sent')"
                >
                  <Send class="h-4 w-4" />
                  {{ t('documents.management.sent', 'Sent') }}
                </Button>
                <Button
                  v-if="document.status !== 'archived' && !document.archived_at"
                  variant="outline"
                  size="sm"
                  @click="handleArchiveDocument(document.id || document.document_id || '')"
                >
                  <Archive class="h-4 w-4" />
                  {{ t('documents.management.archiveDocument', 'Archive') }}
                </Button>
                <Button
                  v-else-if="document.status === 'archived' || document.archived_at"
                  variant="outline"
                  size="sm"
                  disabled
                  :title="t('documents.management.alreadyArchived', 'Archived')"
                >
                  <Archive class="h-4 w-4" />
                  {{ t('documents.management.archived', 'Archived') }}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      <!-- Pagination -->
      <div
        v-if="!isLoading && totalCount > 0"
        class="mt-6 flex flex-col sm:flex-row items-center justify-between gap-4 border-t border-zinc-200 dark:border-border pt-6"
      >
        <p class="text-sm text-zinc-600 dark:text-muted-foreground font-sans">
          <span class="hidden sm:inline">{{ showingRangeLabel }}</span>
          <span class="sm:hidden">{{ pageOfLabel }}</span>
        </p>
        <div class="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            :disabled="!hasPrevious"
            @click="currentPage--; fetchDocuments(); $nextTick(() => listContainerRef?.scrollIntoView({ behavior: 'smooth', block: 'start' }))"
            :aria-label="t('documents.management.previousPage', 'Previous page')"
          >
            <ChevronLeft class="h-4 w-4" />
          </Button>
          <span class="text-sm font-medium text-zinc-700 dark:text-foreground font-sans px-2">
            {{ pageOfLabel }}
          </span>
          <Button
            variant="outline"
            size="sm"
            :disabled="!hasNext"
            @click="currentPage++; fetchDocuments(); $nextTick(() => listContainerRef?.scrollIntoView({ behavior: 'smooth', block: 'start' }))"
            :aria-label="t('documents.management.nextPage', 'Next page')"
          >
            <ChevronRight class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>

