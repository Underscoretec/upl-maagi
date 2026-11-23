<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import {
  ArrowLeft,
  Send,
  Archive,
  RefreshCw,
  FileText,
  Calendar,
  User,
  Building,
  Receipt,
  MapPin,
  Home,
  ExternalLink,
  Users,
  Download,
  Loader2,
  Copy,
  Check,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'
import { apiClient } from '@/services/apiClient'
import TemplatePreview from '@/components/templates/TemplatePreview.vue'
import { isRenter } from '@/utils/userRole'
import { formatDocumentNumber } from '@/utils/documentNumber'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { renterApi } from '@/services/renterApi'
import type { Renter } from '@/types/renter'
import { ownerApi } from '@/services/ownerApi'
import type { Owner } from '@/types/owner'
import { customConfirm } from '@/utils/confirm'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const authStore = useAuthStore()

const document = ref<GeneratedDocument | null>(null)
const isLoading = ref(true)
const error = ref<string | null>(null)
const isDownloading = ref(false)
const generatedByUser = ref<{ name: string; email?: string } | null>(null)
const userIsRenter = computed(() => isRenter())
const relatedProperty = ref<Property | null>(null)
const relatedLease = ref<Lease | null>(null)
const relatedRenter = ref<Renter | null>(null)
const relatedOwner = ref<Owner | null>(null)
const isLoadingRelatedEntity = ref(false)


const documentId = computed(() => route.params.id as string)

/** Parsed related_entity for fallback display when fetch failed (e.g. owner:uuid → friendly label + link). */
const parsedRelatedEntity = computed(() => {
  const re = document.value?.related_entity
  if (!re || typeof re !== 'string') return null
  const [entityType, entityId] = re.split(':')
  if (!entityType || !entityId) return null
  const typeLabels: Record<string, string> = {
    owner: t('owners.single', 'Property Owner'),
    property: t('documents.detail.property', 'Property'),
    lease: t('documents.types.lease', 'Lease Agreement'),
    renter: t('common.labels.renter', 'Renter'),
    invoice: t('documents.types.invoice', 'Invoice'),
  }
  const linkPaths: Record<string, (id: string) => string> = {
    owner: (id) => `/owner-management/${id}`,
    property: (id) => `/properties/${id}`,
    lease: (id) => `/lease-management/${id}`,
    renter: (id) => `/renter-management/${id}`,
  }
  const label = typeLabels[entityType] || entityType.charAt(0).toUpperCase() + entityType.slice(1)
  const linkPath = linkPaths[entityType]?.(entityId)
  return { label, linkPath, id: entityId }
})

const breadcrumbItems = computed(() => {
  const typeLabel = document.value ? getDocumentTypeLabel(document.value.document_type) : t('documents.detail.document', 'Document')
  return [
    { label: t('documents.title', 'Documents'), path: '/documents' },
    { label: typeLabel, path: '/documents' },
    { label: displayDocumentNumber.value || t('documents.detail.title', 'Document Details') },
  ]
})

const getDocumentTypeLabel = (type: string) => {
  return t(`documents.types.${type}`, type)
}

// Intercept legacy English titles like "Statement Document" and return the localized form.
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
 * Display-only reshape of document_number into the POC scalable form
 * (PREFIX-ENTITY-MM-YYYY-SEQ). Falls back to the raw backend value when
 * the shape cannot be parsed. The underlying document_number on the
 * backend is never mutated — this is a cosmetic reformat for the UI.
 */
const displayDocumentNumber = computed(() => {
  const raw = document.value?.document_number || document.value?.number || ''
  return formatDocumentNumber(raw, {
    generatedAt: document.value?.generated_at || document.value?.created_at,
    relatedEntity: document.value?.related_entity,
  })
})

// Format a date+time string using the current i18next locale.
const formatDateTimeLocale = (dateString?: string | null): string => {
  if (!dateString) return ''
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-GB'
  return new Date(dateString).toLocaleString(locale, {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const getDocumentTypeBadge = (type: string) => {
  const typeMap: Record<string, { variant: 'default' | 'secondary' | 'outline'; bgColor: string; textColor: string }> = {
    invoice: { variant: 'default', bgColor: 'bg-primary-100', textColor: 'text-primary-700' },
    lease: { variant: 'default', bgColor: 'bg-primary-100', textColor: 'text-primary-700' },
    receipt: { variant: 'secondary', bgColor: 'bg-green-100', textColor: 'text-green-700' },
    contract: { variant: 'default', bgColor: 'bg-purple-100', textColor: 'text-purple-700' },
    inspection: { variant: 'secondary', bgColor: 'bg-amber-100', textColor: 'text-amber-700' },
    letter: { variant: 'outline', bgColor: 'bg-indigo-100', textColor: 'text-indigo-700' },
    notice: { variant: 'outline', bgColor: 'bg-orange-100', textColor: 'text-orange-700' },
    statement: { variant: 'secondary', bgColor: 'bg-cyan-100', textColor: 'text-cyan-700' },
    proposal_invoice: { variant: 'default', bgColor: 'bg-pink-100', textColor: 'text-pink-700' },
    report: { variant: 'secondary', bgColor: 'bg-slate-100', textColor: 'text-slate-700' },
    work_order: { variant: 'outline', bgColor: 'bg-yellow-100', textColor: 'text-yellow-700' },
    termination: { variant: 'outline', bgColor: 'bg-red-100', textColor: 'text-red-700' },
    renewal: { variant: 'default', bgColor: 'bg-primary-100', textColor: 'text-primary-700' },
  }
  const config = typeMap[type] || { variant: 'outline' as const, bgColor: 'bg-zinc-100', textColor: 'text-zinc-700' }
  return {
    ...config,
    label: t(`documents.types.${type}`, type),
  }
}

const getStatusBadge = (status: string) => {
  const statusMap: Record<string, { variant: 'default' | 'secondary' | 'outline' }> = {
    generated: { variant: 'default' },
    sent: { variant: 'secondary' },
    archived: { variant: 'outline' },
    draft: { variant: 'outline' },
  }
  const config = statusMap[status] || { variant: 'outline' as const }
  return {
    ...config,
    label: t(`documents.management.${status}`, status),
  }
}

const formatDateTime = (dateString: string | undefined) => {
  if (!dateString) return t('common.notAvailable', 'N/A')
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-GB'
  return new Date(dateString).toLocaleString(locale, {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const fetchUserInfo = async (userId: string) => {
  if (!userId) return null

  try {
    // Try to get user info from API
    const response = await apiClient.get(`/users/${userId}`)
    const userData = response.data?.data || response.data

    if (userData) {
      const firstName = userData.first_name || userData.firstName || ''
      const lastName = userData.last_name || userData.lastName || ''
      const email = userData.email || ''

      if (firstName || lastName) {
        return {
          name: `${firstName} ${lastName}`.trim() || email || t('common.unknownUser', 'Unknown User'),
          email: email,
        }
      }

      if (email) {
        return {
          name: email,
          email: email,
        }
      }
    }
  } catch (error: unknown) {
    // If user endpoint doesn't exist or fails, check if it's the current user
    if (authStore.user?.id === userId) {
      const user = authStore.user
      const firstName = user.firstName || ''
      const lastName = user.lastName || ''
      const email = user.email || ''

      if (firstName || lastName) {
        return {
          name: `${firstName} ${lastName}`.trim() || email || t('common.unknownUser', 'Unknown User'),
          email: email,
        }
      }

      if (email) {
        return {
          name: email,
          email: email,
        }
      }
    }

    console.warn('Failed to fetch user info:', error)
  }

  return null
}

const loadDocument = async () => {
  // Wait for authentication to be ready
  if (!authStore.isInitialized) {
    let waitCount = 0
    while (!authStore.isInitialized && waitCount < 50) {
      await new Promise(resolve => setTimeout(resolve, 100))
      waitCount++
    }
  }

  // Only make API calls if authenticated
  if (!authStore.isAuthenticated) {
    console.warn('Not authenticated, skipping document load')
    error.value = t('common.errors.notAuthenticated', 'Not authenticated')
    isLoading.value = false
    return
  }

  isLoading.value = true
  error.value = null
  generatedByUser.value = null

  try {
    if (!documentId.value) {
      error.value = t('documents.detail.documentIdRequired', 'Document ID is required')
      return
    }

    const documentData = await documentApi.getDocument(documentId.value)
    document.value = documentData

    // Fetch user info if generated_by is available
    if (documentData.generated_by) {
      const userInfo = await fetchUserInfo(documentData.generated_by)
      generatedByUser.value = userInfo
    }

    // Fetch related entity (property or lease) if available
    if (documentData.related_entity) {
      await fetchRelatedEntity(documentData.related_entity)
    }
  } catch (err: any) {
    console.error('Failed to load document:', err)
    error.value = err?.response?.data?.message || err?.message || t('documents.errors.loadFailed', 'Failed to load document')
    if (err?.response?.status !== 401) {
      toast.error({
        key: 'documents.detail.loadError',
        fallback: t('documents.errors.loadFailed', 'Failed to load document'),
      })
    }
  } finally {
    isLoading.value = false
  }
}

const getPdfUrl = () => {
  if (!document.value) return ''

  // Try different URL formats (wrap with auth token for inline file endpoints)
  if (document.value.pdf_url) return buildAuthenticatedFileUrl(document.value.pdf_url)
  if (document.value.file_url) return buildAuthenticatedFileUrl(document.value.file_url)

  // If we have a PDF path, try to construct the URL
  if (document.value.pdf_path) {
    return buildAuthenticatedFileUrl(`/api/v1/${document.value.pdf_path}`)
  }

  return ''
}

const canDownloadPdf = computed(() => {
  const doc = document.value
  return (
    doc &&
    (doc.download_url ||
      doc.pdf_path ||
      doc.pdf_url ||
      doc.file_url ||
      doc.status === 'generated')
  )
})

const handleDownloadPdf = async () => {
  const doc = document.value
  const id = doc?.id || doc?.document_id
  if (!id || !canDownloadPdf.value) return
  isDownloading.value = true
  try {
    // Use download_url from document when present and not expired; otherwise get presigned URL.
    const downloadUrl = await documentApi.getDocumentDownloadUrl(id, doc)
    if (!downloadUrl) {
      throw new Error('No download URL returned')
    }
    // Open in new tab so the browser handles the file with proper headers (avoids SPA fetch/popup blocking).
    window.open(downloadUrl, '_blank', 'noopener,noreferrer')
    toast.success({
      key: 'documents.detail.downloadSuccess',
      fallback: 'Download started',
    })
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to download PDF'
    toast.error({
      key: 'documents.detail.downloadError',
      fallback: message,
    })
  } finally {
    isDownloading.value = false
  }
}

const fetchRelatedEntity = async (relatedEntity: string) => {
  if (!relatedEntity) return

  isLoadingRelatedEntity.value = true
  relatedProperty.value = null
  relatedLease.value = null
  relatedRenter.value = null
  relatedOwner.value = null

  try {
    // Parse the related_entity string (format: "property:uuid", "lease:uuid", "owner:uuid", "renter:uuid")
    const [entityType, entityId] = relatedEntity.split(':')

    if (!entityType || !entityId) {
      console.warn('Invalid related_entity format:', relatedEntity)
      return
    }

    if (entityType === 'property') {
      try {
        const property = await propertyApi.getPropertyById(entityId)
        relatedProperty.value = property
      } catch (err: unknown) {
        console.warn('Failed to fetch property:', err)
      }
    } else if (entityType === 'lease') {
      try {
        const lease = await leaseApi.getLeaseById(entityId)
        relatedLease.value = lease
      } catch (err: unknown) {
        console.warn('Failed to fetch lease:', err)
      }
    } else if (entityType === 'renter') {
      try {
        const renter = await renterApi.getRenterById(entityId)
        relatedRenter.value = renter
      } catch (err: unknown) {
        console.warn('Failed to fetch renter:', err)
      }
    } else if (entityType === 'owner') {
      try {
        const owner = await ownerApi.getOwnerById(entityId)
        relatedOwner.value = owner
      } catch (err: unknown) {
        console.warn('Failed to fetch owner:', err)
      }
    }
  } catch (err: unknown) {
    console.warn('Failed to parse related_entity:', err)
  } finally {
    isLoadingRelatedEntity.value = false
  }
}

const formatPropertyAddress = (property: Property): string => {
  if (!property.address) return property.title || ''

  const parts: string[] = []
  if (property.address.street) parts.push(property.address.street)
  if (property.address.city) parts.push(property.address.city)
  if (property.address.district) parts.push(property.address.district)
  if (property.address.country) parts.push(property.address.country)

  return parts.length > 0 ? parts.join(', ') : property.title || ''
}

const formatLeaseInfo = (lease: Lease): string => {
  const parts: string[] = []
  if (lease.start_date) {
    const startDate = new Date(lease.start_date).toLocaleDateString()
    const endDate = lease.end_date ? new Date(lease.end_date).toLocaleDateString() : ''
    if (endDate) {
      parts.push(`${startDate} - ${endDate}`)
    } else {
      parts.push(`${t('common.from', 'From')} ${startDate}`)
    }
  }
  if (lease.monthly_rent?.amount) {
    parts.push(`${lease.monthly_rent.amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')} ${lease.monthly_rent.currency || 'XOF'}/month`)
  }
  return parts.length > 0 ? parts.join(' • ') : t('documents.detail.leaseInfo', 'Lease Information')
}

const copiedField = ref<string | null>(null)
const copyToClipboard = async (value: string, field: string) => {
  if (!value) return
  try {
    await navigator.clipboard.writeText(value)
    copiedField.value = field
    toast.success({
      key: 'documents.detail.copiedToClipboard',
      fallback: 'Copied to clipboard',
    })
    setTimeout(() => {
      copiedField.value = null
    }, 2000)
  } catch {
    toast.error({
      key: 'documents.detail.copyFailed',
      fallback: 'Failed to copy',
    })
  }
}

const handleRegenerate = async () => {
  if (!document.value) return

  try {
    await documentApi.regenerateDocument(document.value.id || document.value.document_id || '')
    toast.success({
      key: 'documents.regenerateSuccess',
      fallback: 'Document regenerated successfully',
    })
    await loadDocument()
  } catch (err: unknown) {
    if (err instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(err, { toast, router, t })
      return
    }
    toast.error({
      key: 'documents.messages.regenerateError',
      fallback: 'Failed to regenerate document',
    })
  }
}

const handleSend = async () => {
  if (!document.value) return

  // Check if document is in the correct status
  if (document.value.status !== 'generated') {
    toast.error({
      key: 'documents.send.wrongStatus',
      fallback: `Document must be in "generated" status to be sent. Current status: ${document.value.status}`,
    })
    return
  }

  // Prompt for recipient email
  const recipient = prompt(t('documents.detail.enterRecipientEmail', 'Enter recipient email address:'))
  if (!recipient || !recipient.trim()) {
    toast.error({
      key: 'documents.send.noRecipient',
      fallback: 'Recipient email is required',
    })
    return
  }

  // Basic email validation
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(recipient.trim())) {
    toast.error({
      key: 'documents.send.invalidEmail',
      fallback: 'Please enter a valid email address',
    })
    return
  }

  try {
    await documentApi.sendDocument(
      document.value.id || document.value.document_id || '',
      recipient.trim(),
    )
    toast.success({
      key: 'documents.send.success',
      fallback: 'Document sent successfully',
    })
    await loadDocument()
  } catch (err: any) {
    const errorMessage = err?.response?.data?.message || err?.response?.data?.details || err?.message || t('documents.errors.sendFailed', 'Failed to send document')
    toast.error({
      key: 'documents.send.error',
      fallback: errorMessage,
    })
  }
}

const handleArchive = async () => {
  if (!document.value) return

  const confirmed = await customConfirm(
    t('documents.detail.confirmArchive', 'Are you sure you want to archive this document?'),
    {
      title: t('documents.archive.title', 'Archive Document'),
      type: 'warning',
      confirmText: t('documents.archive.button', 'Archive'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) return

  try {
    await documentApi.archiveDocument(document.value.id || document.value.document_id || '')
    toast.success({
      key: 'documents.archive.success',
      fallback: 'Document archived successfully',
    })
    await loadDocument()
  } catch (err: any) {
    toast.error({
      key: 'documents.archive.error',
      fallback: 'Failed to archive document',
    })
  }
}

onMounted(() => {
  loadDocument()
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <!-- Page Header -->
    <PageHeader
      :title="document ? (formatDocumentTitle(document.title, document.document_type) || displayDocumentNumber || t('documents.detail.document', 'Document')) : t('documents.detail.document', 'Document')"
      :breadcrumbs="breadcrumbItems"
    />

    <!-- Error State -->
    <div v-if="error && !isLoading" class="mb-6 p-4 border border-red-200 rounded-lg bg-red-50">
      <p class="text-red-800">{{ error }}</p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      <p class="mt-2 text-zinc-600 font-sans">{{ t('documents.detail.loadingDocument', 'Loading document...') }}</p>
    </div>

    <!-- Document Details: Document Passport layout -->
    <div v-if="document && !isLoading" class="space-y-4">
      <!-- Sticky action bar: ID as title, badges below; Send primary, others ghost -->
      <div class="sticky -top-6 z-10 -mx-4 px-4 sm:-mx-6 sm:px-6 lg:-mx-8 lg:px-8 pt-6 pb-3 bg-white/95 backdrop-blur border-b border-border flex flex-wrap items-center justify-between gap-4">
        <div class="flex flex-col gap-1">
          <!-- Title already rendered in PageHeader above; only show badges here to avoid duplication. -->
          <div class="flex items-center gap-2">
            <Badge
              :variant="getDocumentTypeBadge(document.document_type).variant"
              :class="[getDocumentTypeBadge(document.document_type).bgColor, getDocumentTypeBadge(document.document_type).textColor, 'border-0']"
            >
              {{ getDocumentTypeBadge(document.document_type).label }}
            </Badge>
            <Badge :variant="getStatusBadge(document.status || 'generated').variant">
              {{ getStatusBadge(document.status || 'generated').label }}
            </Badge>
          </div>
        </div>
        <div class="flex items-center gap-2 flex-wrap">
          <Button
            v-if="canDownloadPdf"
            variant="ghost"
            size="sm"
            class="gap-2 text-muted-foreground hover:text-foreground"
            :disabled="isDownloading"
            @click="handleDownloadPdf"
          >
            <Loader2 v-if="isDownloading" class="h-4 w-4 animate-spin" />
            <Download v-else class="h-4 w-4" />
            {{ isDownloading ? t('documents.detail.downloading', 'Downloading…') : t('documents.detail.downloadPdf', 'Download PDF') }}
          </Button>
          <template v-if="!userIsRenter">
            <Button variant="ghost" size="sm" class="text-muted-foreground hover:text-foreground" @click="handleRegenerate">
              <RefreshCw class="h-4 w-4" />
              {{ t('documents.detail.regenerate', 'Regenerate') }}
            </Button>
            <Button
              v-if="document.status === 'generated'"
              size="sm"
              class="gap-2 bg-primary hover:bg-primary-700 text-white border-0"
              @click="handleSend"
            >
              <Send class="h-4 w-4" />
              {{ t('documents.detail.send', 'Send') }}
            </Button>
            <Button
              v-else-if="document.status === 'sent'"
              variant="ghost"
              size="sm"
              disabled
              class="text-muted-foreground"
              :title="t('documents.detail.alreadySent', 'Document already sent')"
            >
              <Send class="h-4 w-4" />
              {{ t('documents.management.alreadySent', 'Already Sent') }}
            </Button>
            <Button
              v-if="document.status !== 'archived' && !document.archived_at"
              variant="ghost"
              size="sm"
              class="text-muted-foreground hover:text-foreground"
              @click="handleArchive"
            >
              <Archive class="h-4 w-4" />
              {{ t('documents.detail.archive', 'Archive') }}
            </Button>
            <Button
              v-else-if="document.status === 'archived' || document.archived_at"
              variant="ghost"
              size="sm"
              disabled
              class="text-muted-foreground"
              :title="t('documents.detail.alreadyArchived', 'Document already archived')"
            >
              <Archive class="h-4 w-4" />
              {{ t('documents.management.archived', 'Archived') }}
            </Button>
          </template>
          <template v-else-if="document.document_type === 'invoice'">
            <Button variant="default" size="sm" class="gap-2" @click="router.push({ path: `/payment/${document.id}` })">
              <Receipt class="h-4 w-4" />
              {{ t('common.buttons.pay', 'Pay') }}
            </Button>
          </template>
        </div>
      </div>

      <!-- Document Passport: main canvas (left) + sidebar (right) -->
      <div class="flex flex-col lg:flex-row gap-6">
        <!-- Main: full-width document preview -->
        <main class="flex-1 min-w-0 order-2 lg:order-1">
          <Card v-if="document.html_content || document.pdf_url || document.file_url || document.pdf_path" class="border-border">
            <CardContent class="p-0">
              <div v-if="document.html_content">
                <TemplatePreview
                  :template-html="document.html_content"
                  :template-data="{}"
                  :is-rendered="true"
                  :is-loading="isLoading"
                  :show-refresh="false"
                  class="border-0 rounded-lg min-h-[480px]"
                />
              </div>
              <div v-else-if="document.pdf_url || document.file_url || document.pdf_path" class="flex items-center justify-center min-h-[400px]">
                <iframe :src="getPdfUrl()" class="w-full min-h-[600px] border-0 rounded-b-lg" frameborder="0"></iframe>
              </div>
              <div v-else class="text-center text-muted-foreground py-12">
                <FileText class="h-12 w-12 mx-auto mb-2 opacity-50" />
                <p>{{ t('documents.detail.noPreview', 'No preview available') }}</p>
              </div>
            </CardContent>
          </Card>
        </main>

        <!-- Sidebar: metadata (bg-slate-50, left border) -->
        <aside class="w-full lg:w-80 xl:w-96 shrink-0 order-1 lg:order-2 space-y-4 lg:border-l lg:pl-6 lg:bg-slate-50 lg:py-4 lg:rounded-r-lg lg:border-slate-200">
          <!-- Document Information: tight labels (uppercase, muted), mono for system strings -->
          <div class="space-y-3">
            <h3 class="text-[10px] uppercase tracking-wider text-slate-400 font-bold flex items-center gap-2">
              <FileText class="h-3.5 w-3.5" />
              {{ t('documents.detail.documentInformation', 'Document Information') }}
            </h3>
            <dl class="space-y-2.5 text-sm">
              <div>
                <dt class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ t('documents.detail.documentType', 'Document Type') }}</dt>
                <dd class="font-medium text-foreground mt-0.5">{{ getDocumentTypeLabel(document.document_type) }}</dd>
              </div>
              <div>
                <dt class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ t('documents.detail.documentNumber', 'Document Number') }}</dt>
                <dd class="flex items-center gap-1.5 mt-0.5">
                  <span class="font-mono text-sm text-foreground break-all">{{ displayDocumentNumber || t('common.notAvailable', 'N/A') }}</span>
                  <button
                    v-if="document.document_number || document.number"
                    type="button"
                    class="shrink-0 p-1 rounded text-muted-foreground hover:text-foreground hover:bg-slate-200/80 dark:hover:bg-slate-600/50 transition-colors"
                    :aria-label="t('documents.detail.copyDocumentNumber', 'Copy document number')"
                    @click="copyToClipboard(displayDocumentNumber, 'documentNumber')"
                  >
                    <Check v-if="copiedField === 'documentNumber'" class="h-3.5 w-3.5 text-primary" />
                    <Copy v-else class="h-3.5 w-3.5" />
                  </button>
                </dd>
              </div>
              <div v-if="document.title">
                <dt class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ t('documents.detail.title', 'Title') }}</dt>
                <dd class="font-medium text-foreground mt-0.5">{{ formatDocumentTitle(document.title, document.document_type) }}</dd>
              </div>
              <div>
                <dt class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ t('documents.detail.language', 'Language') }}</dt>
                <dd class="font-medium text-foreground mt-0.5">{{ document.language || 'en' }}</dd>
              </div>
              <div v-if="document.template_id">
                <dt class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ t('documents.detail.templateId', 'Template ID') }}</dt>
                <dd class="flex items-center gap-1.5 mt-0.5">
                  <span
                    class="font-mono text-xs text-foreground"
                    :title="document.template_id"
                  >{{ (document.template_id || '').slice(0, 8) }}…</span>
                  <button
                    type="button"
                    class="shrink-0 p-1 rounded text-muted-foreground hover:text-foreground hover:bg-slate-200/80 dark:hover:bg-slate-600/50 transition-colors"
                    :aria-label="t('documents.detail.copyTemplateId', 'Copy template ID')"
                    @click="copyToClipboard(document.template_id || '', 'templateId')"
                  >
                    <Check v-if="copiedField === 'templateId'" class="h-3.5 w-3.5 text-primary" />
                    <Copy v-else class="h-3.5 w-3.5" />
                  </button>
                </dd>
              </div>
            </dl>
          </div>

          <!-- Status & Timeline: vertical stepper (solid emerald = completed, hollow gray = pending) -->
          <div class="pt-3 border-t border-slate-200">
            <h3 class="text-[10px] uppercase tracking-wider text-slate-400 font-bold flex items-center gap-2 mb-3">
              <Calendar class="h-3.5 w-3.5" />
              {{ t('documents.detail.statusTimeline', 'Status & Timeline') }}
            </h3>
            <ul class="border-l-2 border-slate-200 dark:border-slate-600 pl-4 space-y-0 list-none">
              <li class="relative pb-4">

                <p class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ $t('documents.timeline.generated', { defaultValue: 'Generated' }) }}</p>
                <p class="text-sm font-medium text-foreground mt-0.5">{{ formatDateTime(document.generated_at || document.created_at) }}</p>
              </li>
              <li class="relative pb-4">

                <p class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ $t('documents.timeline.sent', { defaultValue: 'Sent' }) }}</p>
                <p class="text-sm mt-0.5" :class="document.sent_at ? 'font-medium text-foreground' : 'text-muted-foreground'">{{ document.sent_at ? formatDateTime(document.sent_at) : '—' }}</p>
              </li>
              <li class="relative pb-1">

                <p class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ $t('documents.timeline.archived', { defaultValue: 'Archived' }) }}</p>
                <p class="text-sm mt-0.5" :class="document.archived_at ? 'font-medium text-foreground' : 'text-muted-foreground'">{{ document.archived_at ? formatDateTime(document.archived_at) : '—' }}</p>
              </li>
            </ul>
            <div v-if="document.file_size" class="mt-3 pt-3 border-t border-slate-100">
              <dt class="text-[10px] uppercase tracking-wider text-slate-400 font-bold">{{ $t('documents.fileSize') }}</dt>
              <dd class="font-mono text-sm text-foreground tabular-nums mt-0.5">{{ (document.file_size / 1024).toFixed(2) }} KB</dd>
            </div>
          </div>

          <!-- Related Information: linked-association cards (dashed border, rich link + meta) -->
          <div v-if="document.related_entity" class="pt-3 border-t border-slate-200 space-y-3">
            <h3 class="text-[10px] uppercase tracking-wider text-slate-400 font-bold flex items-center gap-2">
              <Building class="h-3.5 w-3.5" />
              {{ t('documents.detail.relatedInformation', 'Related Information') }}
            </h3>
            <div v-if="isLoadingRelatedEntity" class="flex items-center gap-2 text-sm text-muted-foreground">
              <RefreshCw class="h-4 w-4 animate-spin" />
              <span>{{ t('common.loading', 'Loading...') }}</span>
            </div>
            <template v-else>
              <!-- Property: rich link (emerald) + contextual meta (Property ID / Unit) -->
              <div v-if="relatedProperty" class="rounded-lg border border-dashed border-slate-300 dark:border-slate-600 bg-white dark:bg-slate-800/50 p-3">
                <div class="flex items-start gap-3">
                  <div class="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-700/30 flex items-center justify-center shrink-0">
                    <Home class="h-4 w-4 text-primary dark:text-primary-400" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <a
                      href="#"
                      class="inline-flex items-center gap-1.5 text-sm font-semibold text-primary-700 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300 hover:underline focus:outline-none focus:ring-0"
                      @click.prevent="router.push(`/properties/${relatedProperty.id}`)"
                    >
                      {{ relatedProperty.title || t('documents.detail.property', 'Property') }}
                      <ExternalLink class="h-3.5 w-3.5 shrink-0" />
                    </a>
                    <p v-if="formatPropertyAddress(relatedProperty)" class="text-xs text-muted-foreground mt-0.5 flex items-center gap-1">
                      <MapPin class="h-3 shrink-0" />
                      {{ formatPropertyAddress(relatedProperty) }}
                    </p>
                    <p class="text-[11px] text-muted-foreground mt-1">{{ t('documents.detail.propertyId', 'Property ID') }} {{ relatedProperty.id }}</p>
                  </div>
                </div>
              </div>
              <!-- Lease: dashed card + text link -->
              <div v-else-if="relatedLease" class="rounded-lg border border-dashed border-slate-300 bg-white p-3">
                <div class="flex items-start gap-3">
                  <div class="w-9 h-9 rounded-lg bg-primary-50 flex items-center justify-center shrink-0">
                    <FileText class="h-4 w-4 text-primary-600" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-semibold text-foreground">{{ t('documents.types.lease', 'Lease Agreement') }}</p>
                    <p class="text-xs text-muted-foreground mt-0.5">{{ formatLeaseInfo(relatedLease) }}</p>
                    <p v-if="relatedLease.status" class="text-xs text-muted-foreground">{{ t(`leases.status.${relatedLease.status}`, relatedLease.status) }}</p>
                    <a href="#" class="inline-flex items-center gap-1 mt-2 text-sm text-primary hover:underline focus:outline-none focus:ring-0" @click.prevent="router.push({ name: 'lease-detail', params: { id: relatedLease.id } })">
                      {{ t('documents.detail.openLease', 'Open Lease') }}
                      <ExternalLink class="h-3.5 w-3.5 shrink-0" />
                    </a>
                  </div>
                </div>
              </div>
              <!-- Renter: dashed card + text link -->
              <div v-else-if="relatedRenter" class="rounded-lg border border-dashed border-slate-300 bg-white p-3">
                <div class="flex items-start gap-3">
                  <div class="w-9 h-9 rounded-lg bg-primary-50 flex items-center justify-center shrink-0">
                    <Users class="h-4 w-4 text-primary" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-semibold text-foreground">{{ t('common.labels.renter', 'Renter') }}</p>
                    <p class="text-sm text-foreground">{{ relatedRenter.first_name }} {{ relatedRenter.last_name }}</p>
                    <p v-if="relatedRenter.email" class="text-xs text-muted-foreground">{{ relatedRenter.email }}</p>
                    <a v-if="!userIsRenter" href="#" class="inline-flex items-center gap-1 mt-2 text-sm text-primary hover:underline focus:outline-none focus:ring-0" @click.prevent="router.push(`/renter-management/${relatedRenter.id}`)">
                      {{ t('documents.detail.openRenter', 'Open Renter') }}
                      <ExternalLink class="h-3.5 w-3.5 shrink-0" />
                    </a>
                  </div>
                </div>
              </div>
              <!-- Owner: dashed card + text link -->
              <div v-else-if="relatedOwner" class="rounded-lg border border-dashed border-slate-300 bg-white p-3">
                <div class="flex items-start gap-3">
                  <div class="w-9 h-9 rounded-lg bg-primary-50 flex items-center justify-center shrink-0">
                    <User class="h-4 w-4 text-primary-600" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-semibold text-foreground">{{ t('owners.single', 'Property Owner') }}</p>
                    <p class="text-sm text-foreground">{{ relatedOwner.company_name || `${relatedOwner.first_name} ${relatedOwner.last_name}`.trim() || t('common.notAvailable', 'N/A') }}</p>
                    <p v-if="relatedOwner.email" class="text-xs text-muted-foreground">{{ relatedOwner.email }}</p>
                    <a href="#" class="inline-flex items-center gap-1 mt-2 text-sm text-primary hover:underline focus:outline-none focus:ring-0" @click.prevent="router.push(`/owner-management/${relatedOwner.id}`)">
                      {{ t('documents.detail.openOwner', 'Open Owner') }}
                      <ExternalLink class="h-3.5 w-3.5 shrink-0" />
                    </a>
                  </div>
                </div>
              </div>
              <!-- Fallback -->
              <div v-else-if="parsedRelatedEntity" class="rounded-lg border border-dashed border-slate-300 bg-white p-3">
                <p class="text-sm font-medium text-foreground">{{ parsedRelatedEntity.label }}</p>
                <a v-if="parsedRelatedEntity.linkPath" href="#" class="inline-flex items-center gap-1 mt-2 text-sm text-primary hover:underline" @click.prevent="router.push(parsedRelatedEntity.linkPath)">
                  {{ t('common.buttons.view', 'View') }}
                  <ExternalLink class="h-3.5 w-3.5 shrink-0" />
                </a>
              </div>
              <p v-else class="text-sm text-muted-foreground">{{ document.related_entity }}</p>
            </template>
          </div>

          <!-- Generated By -->
          <div v-if="document.generated_by" class="pt-3 border-t border-slate-200">
            <h3 class="text-[10px] uppercase tracking-wider text-slate-400 font-bold flex items-center gap-2 mb-2">
              <User class="h-3.5 w-3.5" />
              {{ t('documents.detail.generatedBy', 'Generated By') }}
            </h3>
            <div v-if="generatedByUser" class="text-sm">
              <p class="font-medium text-foreground">{{ generatedByUser.name }}</p>
              <p v-if="generatedByUser.email" class="text-xs text-muted-foreground">{{ generatedByUser.email }}</p>
            </div>
          </div>
        </aside>
      </div>
    </div>

    <!-- Empty State -->
    <div v-if="!document && !isLoading && !error" class="text-center py-12">
      <FileText class="h-12 w-12 text-zinc-400 mx-auto mb-4" />
      <p class="text-zinc-600 font-sans">{{ t('documents.detail.documentNotFound', 'Document not found') }}</p>
    </div>
    </div>
  </div>
</template>

<style scoped></style>

