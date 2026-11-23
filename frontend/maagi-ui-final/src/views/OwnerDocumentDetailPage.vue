<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { useToast } from '@/composables/useToast'
import { FileText, Printer, Calendar, Download, ExternalLink, ArrowLeft } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'
import TemplatePreview from '@/components/templates/TemplatePreview.vue'
import html2pdf from 'html2pdf.js'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const toast = useToast()

const document = ref<GeneratedDocument | null>(null)
const isLoading = ref(true)
const error = ref<string | null>(null)
const isDownloading = ref(false)
const isPrinting = ref(false)
const documentHtmlRef = ref<HTMLElement | null>(null)
const pdfIframeRef = ref<HTMLIFrameElement | null>(null)

const documentId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('owner.dashboard.title', 'My Dashboard'), path: '/owner-dashboard' },
  { label: t('owner.financial.title', 'Financial'), path: '/owner-financial' },
  { label: document.value?.document_number || document.value?.number || t('documents.detail.document', 'Document') },
])

const getDocumentTypeLabel = (type: string) => t(`documents.types.${type}`, type)

const formatDateTime = (dateString: string | undefined) => {
  if (!dateString) return t('common.notAvailable', 'N/A')
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const getPdfUrl = () => {
  if (!document.value) return ''
  if (document.value.pdf_url) return buildAuthenticatedFileUrl(document.value.pdf_url)
  if (document.value.file_url) return buildAuthenticatedFileUrl(document.value.file_url)
  if (document.value.pdf_path) return buildAuthenticatedFileUrl(`/api/v1/${document.value.pdf_path}`)
  return ''
}

const hasPdf = computed(() => Boolean(getPdfUrl()))
const hasHtmlContent = computed(() => Boolean(document.value?.html_content))

const loadDocument = async () => {
  if (!authStore.isInitialized) {
    let waitCount = 0
    while (!authStore.isInitialized && waitCount < 50) {
      await new Promise(resolve => setTimeout(resolve, 100))
      waitCount++
    }
  }
  if (!authStore.isAuthenticated) {
    error.value = t('common.errors.notAuthenticated', 'Not authenticated')
    isLoading.value = false
    return
  }

  isLoading.value = true
  error.value = null
  try {
    if (!documentId.value) {
      error.value = t('documents.detail.documentIdRequired', 'Document ID is required')
      return
    }
    const data = await documentApi.getDocument(documentId.value)
    document.value = data
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : t('documents.errors.loadFailed', 'Failed to load document')
    error.value = msg
  } finally {
    isLoading.value = false
  }
}

const downloadFilename = computed(() =>
  (document.value?.document_number || document.value?.number || 'document').replace(/\s+/g, '-') + '.pdf',
)

/** Print only the document (frontend only). PDF: print iframe content if same-origin, else open in new tab. HTML: print only #owner-document-print-content via CSS. */
const handlePrint = () => {
  const pdfUrl = getPdfUrl()
  if (pdfUrl) {
    isPrinting.value = true
    try {
      const iframe = pdfIframeRef.value
      if (iframe?.contentWindow) {
        iframe.contentWindow.print()
      } else {
        window.print()
      }
    } catch {
      window.open(pdfUrl, '_blank', 'noopener,noreferrer')
      toast.info({ key: 'documents.print.useBrowser', fallback: 'Use Ctrl+P / Cmd+P in the new tab to print.' })
    }
    isPrinting.value = false
  } else {
    isPrinting.value = true
    requestAnimationFrame(() => {
      window.print()
      isPrinting.value = false
    })
  }
}

/** Download: open the document in a new browser tab for preview. User can then save/print from there. */
const handleDownload = async () => {
  if (!document.value) return
  isDownloading.value = true
  try {
    // If we have rendered HTML, open it in a new tab as a full document
    if (document.value.html_content) {
      const newTab = window.open('', '_blank')
      if (newTab) {
        newTab.document.write(`<!DOCTYPE html>
<html><head>
<meta charset="utf-8">
<title>${document.value.title || document.value.document_number || 'Document'}</title>
<style>
  @media print { body { margin: 0; } }
  body { margin: 0; padding: 0; background: #f5f5f5; }
  .doc-wrapper {
    max-width: 210mm; margin: 20px auto; background: #fff;
    box-shadow: 0 2px 12px rgba(0,0,0,.1); padding: 0;
  }
  .toolbar {
    position: sticky; top: 0; z-index: 10;
    background: #1a1a2e; color: #fff; padding: 10px 20px;
    display: flex; align-items: center; justify-content: space-between;
    font-family: system-ui, sans-serif; font-size: 14px;
  }
  .toolbar button {
    background: #fff; color: #1a1a2e; border: none; padding: 8px 16px;
    border-radius: 6px; font-weight: 600; cursor: pointer; font-size: 13px;
    margin-left: 8px;
  }
  .toolbar button:hover { background: #e0e0e0; }
  @media print { .toolbar { display: none !important; } }
</style>
</head><body>
<div class="toolbar">
  <span>${document.value.document_number || document.value.title || 'Document Preview'}</span>
  <div>
    <button onclick="window.print()">Print / Save as PDF</button>
  </div>
</div>
<div class="doc-wrapper">${document.value.html_content}</div>
</body></html>`)
        newTab.document.close()
      } else {
        toast.error({ key: 'documents.download.popupBlocked', fallback: 'Pop-up blocked. Please allow pop-ups for this site.' })
      }
      return
    }

    // No HTML content — try stored PDF via presigned URL
    try {
      const presignedUrl = await documentApi.getDocumentPresignedURL(documentId.value)
      if (presignedUrl) {
        const resp = await fetch(presignedUrl)
        if (resp.ok) {
          const blob = await resp.blob()
          if (blob.size > 0 && (blob.type === 'application/pdf' || blob.size > 1024)) {
            const pdfBlob = new Blob([blob], { type: 'application/pdf' })
            const blobUrl = URL.createObjectURL(pdfBlob)
            window.open(blobUrl, '_blank', 'noopener,noreferrer')
            return
          }
        }
      }
    } catch {
      // No stored PDF available
    }

    toast.info({ key: 'documents.download.noContent', fallback: 'No content available to preview.' })
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to open document'
    toast.error({ key: 'documents.download.error', fallback: msg })
  } finally {
    isDownloading.value = false
  }
}

/** Open in new tab: prefer HTML (no backend URL). PDF URL is not used — backend has no download endpoint and it 404s. */
const handleOpenInNewTab = () => {
  if (document.value?.html_content) {
    const w = window.open('', '_blank', 'noopener,noreferrer')
    if (w) {
      w.document.write(`
        <!DOCTYPE html><html><head><meta charset="utf-8"><title>${document.value?.title || downloadFilename.value}</title></head>
        <body>${document.value.html_content}</body></html>
      `)
      w.document.close()
      toast.info({ key: 'documents.open.printOrSave', fallback: 'Use the browser Print or Save to save as PDF.' })
    }
  } else {
    toast.info({ key: 'documents.open.htmlOnly', fallback: 'Open in new tab is available when the document has viewable content. Use Print to print the current view.' })
  }
}

onMounted(() => {
  loadDocument()
})
</script>

<template>
  <div class="bg-zinc-50 text-foreground print:">
    <div class="max-w-[1920px] mx-auto space-y-8 print:max-w-none">
      <div class="print:hidden">
        <!-- Page header -->
        <PageHeader
          :title="document ? (document.document_number || document.number || document.title || t('documents.detail.document', 'Document')) : t('documents.detail.document', 'Document')"
          :description="document ? `${getDocumentTypeLabel(document.document_type)} · ${formatDateTime(document.generated_at || document.created_at)}` : undefined"
          :breadcrumbs="breadcrumbItems"
        >
          <template #actions>
            <button
              type="button"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
              @click="router.push('/owner-financial')"
            >
              <ArrowLeft class="w-4 h-4" />
              {{ t('owner.financial.title', 'Financial Statements') }}
            </button>
          </template>
        </PageHeader>

        <div v-if="error && !isLoading" class="p-4 border border-destructive/30 rounded-xl bg-destructive/5">
          <p class="text-destructive">{{ error }}</p>
        </div>

        <div v-if="isLoading" class="text-center py-12">
          <div class="inline-block h-12 w-12 animate-spin rounded-full border-4 border-border border-t-primary" />
          <p class="mt-2 text-muted-foreground text-sm">{{ t('documents.detail.loadingDocument', 'Loading document...') }}</p>
        </div>

        <template v-if="document && !isLoading">
          <!-- Action bar -->
          <div class="sticky top-0 z-10 py-3 bg-background/95 backdrop-blur border-b border-slate-100 flex flex-wrap items-center justify-between gap-4 mb-6">
            <div class="flex items-center gap-3 flex-wrap">
              <span class="text-sm font-bold text-slate-500 uppercase tracking-wider">{{ getDocumentTypeLabel(document.document_type) }}</span>
              <span class="flex items-center gap-1 text-xs text-muted-foreground">
                <Calendar class="h-3.5 w-3.5" />
                {{ formatDateTime(document.generated_at || document.created_at) }}
              </span>
            </div>
            <div class="flex items-center gap-2 flex-wrap">
              <Button variant="outline" size="sm" class="border-border bg-card text-foreground hover:bg-muted/50" :disabled="isPrinting" @click="handlePrint">
              <Printer class="h-4 w-4" />
              {{ isPrinting ? t('common.loading', 'Loading...') : t('common.buttons.print', 'Print') }}
            </Button>
            <Button variant="outline" size="sm" class="border-border bg-card text-foreground hover:bg-muted/50" :disabled="isDownloading" @click="handleDownload">
              <Download class="h-4 w-4" />
              {{ isDownloading ? t('common.loading', 'Loading...') : t('common.buttons.download', 'Download') }}
            </Button>
            <Button v-if="hasHtmlContent" variant="outline" size="sm" class="border-border bg-card text-foreground hover:bg-muted/50" @click="handleOpenInNewTab">
              <ExternalLink class="h-4 w-4" />
              {{ t('documents.detail.openInNewTab', 'Open in new tab') }}
            </Button>
          </div>
        </div>

        <!-- Document Passport: main canvas (left) + sidebar (right) -->
        <div class="flex flex-col lg:flex-row gap-6">
          <main class="flex-1 min-w-0 order-2 lg:order-1">
            <Card id="owner-document-print-content" class="border border-slate-100 rounded-xl overflow-hidden shadow-sm">
              <CardContent class="p-0">
                <div v-if="document.html_content" ref="documentHtmlRef" class="min-h-[400px]">
                  <TemplatePreview
                    :template-html="document.html_content"
                    :template-data="{}"
                    :is-rendered="true"
                    :is-loading="false"
                    :show-refresh="false"
                    class="min-h-[400px]"
                  />
                </div>
                <div v-else-if="getPdfUrl()" class="flex items-center justify-center min-h-[400px]">
                  <iframe ref="pdfIframeRef" :src="getPdfUrl()" class="w-full min-h-[600px] border-0" frameborder="0" :title="$t('documents.pdfViewer')" />
                </div>
                <div v-else class="text-center text-muted-foreground py-12 px-4">
                  <FileText class="h-12 w-12 mx-auto mb-2 opacity-50" />
                  <p class="text-sm">{{ t('documents.detail.noPreview', 'No preview available') }}</p>
                </div>
              </CardContent>
            </Card>
          </main>

          <aside class="w-full lg:w-80 xl:w-96 shrink-0 order-1 lg:order-2 space-y-4 lg:border-l lg:pl-6 lg:bg-slate-50/50 lg:py-4 lg:rounded-r-xl lg:border-slate-100">
            <div class="space-y-3">
              <h3 class="text-sm font-semibold text-foreground flex items-center gap-2">
                <FileText class="h-4 w-4 text-muted-foreground" />
                {{ t('documents.detail.documentInformation', 'Document Information') }}
              </h3>
              <dl class="space-y-2 text-sm">
                <div>
                  <dt class="text-muted-foreground">{{ t('documents.detail.documentType', 'Document Type') }}</dt>
                  <dd class="font-medium">{{ getDocumentTypeLabel(document.document_type) }}</dd>
                </div>
                <div>
                  <dt class="text-muted-foreground">{{ t('documents.detail.documentNumber', 'Document Number') }}</dt>
                  <dd class="font-medium">{{ document.document_number || document.number || t('common.notAvailable', 'N/A') }}</dd>
                </div>
                <div>
                  <dt class="text-muted-foreground">{{ t('documents.detail.language', 'Language') }}</dt>
                  <dd class="font-medium">{{ document.language || 'en' }}</dd>
                </div>
                <div v-if="document.template_id">
                  <dt class="text-muted-foreground">{{ t('documents.detail.templateId', 'Template ID') }}</dt>
                  <dd
                    class="font-mono font-medium text-xs"
                    :title="document.template_id"
                  >{{ (document.template_id || '').slice(0, 8) }}…</dd>
                </div>
              </dl>
            </div>
            <div class="space-y-3 pt-3 border-t border-slate-100">
              <h3 class="text-sm font-semibold text-foreground flex items-center gap-2">
                <Calendar class="h-4 w-4 text-muted-foreground" />
                {{ t('documents.detail.statusTimeline', 'Status & Timeline') }}
              </h3>
              <dl class="space-y-2 text-sm">
                <div>
                  <dt class="text-muted-foreground">{{ t('documents.detail.generatedAt', 'Generated At') }}</dt>
                  <dd class="font-medium">{{ formatDateTime(document.generated_at || document.created_at) }}</dd>
                </div>
                <div v-if="document.file_size">
                  <dt class="text-muted-foreground">{{ t('documents.detail.fileSize', 'File Size') }}</dt>
                  <dd class="font-medium tabular-nums">{{ (document.file_size / 1024).toFixed(2) }} KB</dd>
                </div>
              </dl>
            </div>
          </aside>
        </div>
      </template>
    </div>

        <div v-if="!document && !isLoading && !error" class="print:hidden text-center py-12">
          <FileText class="h-12 w-12 text-muted-foreground mx-auto mb-4" />
          <p class="text-muted-foreground text-sm">{{ t('documents.detail.documentNotFound', 'Document not found') }}</p>
        </div>
      </div>
    </div>
</template>

<style scoped>
@media print {
  .print\:hidden {
    display: none !important;
  }
  .print\:p-0 {
    padding: 0 !important;
  }
  .print\:mb-4 {
    margin-bottom: 1rem !important;
  }
}
</style>

<!-- Global: when printing, show only the document and allow full height so all pages print. -->
<style>
@media print {
  body * {
    visibility: hidden;
  }
  #owner-document-print-content,
  #owner-document-print-content * {
    visibility: visible;
  }
  #owner-document-print-content {
    position: absolute;
    left: 0;
    top: 0;
    width: 100%;
    padding: 0;
  }
  /* Allow full content height so multi-page documents print entirely (no clipping). */
  #owner-document-print-content {
    max-height: none !important;
    overflow: visible !important;
    height: auto !important;
  }
  #owner-document-print-content .preview-content-wrapper,
  #owner-document-print-content .shadow-preview-wrapper,
  #owner-document-print-content [class*="preview-content-wrapper"],
  #owner-document-print-content [class*="shadow-preview-wrapper"] {
    max-height: none !important;
    overflow: visible !important;
    height: auto !important;
  }
}
</style>
