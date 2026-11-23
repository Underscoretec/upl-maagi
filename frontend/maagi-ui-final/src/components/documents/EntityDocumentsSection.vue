<script setup lang="ts">
/**
 * EntityDocumentsSection — list of generated documents tied to an entity
 * (prospect, lease, renter, property, invoice). Used on detail pages so
 * users see auto-generated documents in context, with View / Download / Send
 * actions per row.
 *
 * Backend lists by related_entity in the format "<type>:<uuid>" (e.g.
 * "prospect:3cf1e54e-…"). The component refetches via `refresh()` exposed on
 * the instance — call it after a workflow transition that may have produced
 * new documents.
 */
import { computed, onMounted, ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'
import { toast } from '@/utils/toast'
import { Icon } from '@iconify/vue'

interface Props {
  /** Entity type prefix used in `related_entity` — e.g. "prospect", "lease". */
  entityType: string
  /** Entity UUID. */
  entityId: string
  /** Optional default recipient for the Send action. */
  defaultRecipientEmail?: string
  /** Compact title — leave empty to hide the header. */
  title?: string
}

const props = withDefaults(defineProps<Props>(), {
  defaultRecipientEmail: '',
  title: '',
})

const { t } = useTranslation()

const documents = ref<GeneratedDocument[]>([])
const isLoading = ref(false)
const error = ref<string | null>(null)

/** Send dialog state. Kept local — no separate modal component needed. */
const sendDialogOpen = ref(false)
const sendDialogDocId = ref<string>('')
const sendDialogRecipient = ref<string>('')
const isSending = ref(false)

/** PDF preview modal — uses an iframe pointing at the presigned URL.
 *  Top-level GET, no CORS, so Garage's missing Access-Control-Allow-Origin
 *  doesn't matter (browsers don't enforce CORS on iframe navigation). */
const previewOpen = ref(false)
const previewUrl = ref<string>('')
const previewDoc = ref<GeneratedDocument | null>(null)
const isLoadingPreview = ref(false)

const relatedEntity = computed(() => `${props.entityType}:${props.entityId}`)

async function refresh() {
  isLoading.value = true
  error.value = null
  try {
    // Backend listing has a known issue where high limits return 0 rows even
    // when count > 0 (likely a limit/offset bug). Stick to limit=20 which is
    // plenty for an entity's document history and works reliably.
    const res = await documentApi.listDocuments({
      related_entity: relatedEntity.value,
      limit: 20,
      sort_by: 'created_at',
      sort_order: 'desc',
    })
    documents.value = res.documents || []
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    isLoading.value = false
  }
}

defineExpose({ refresh })

onMounted(() => { void refresh() })

async function viewDocument(doc: GeneratedDocument) {
  isLoadingPreview.value = true
  previewDoc.value = doc
  previewOpen.value = true
  previewUrl.value = ''
  try {
    const url = await documentApi.getDocumentDownloadUrl(doc.id, doc)
    previewUrl.value = url
  } catch (err) {
    previewOpen.value = false
    toast.error(err instanceof Error ? err.message : t('documents.previewFailed', 'Preview failed'))
  } finally {
    isLoadingPreview.value = false
  }
}

/** Trigger a download via top-level navigation rather than fetch+blob. The
 *  presigned S3 URL is signed for GET, but Garage doesn't return CORS headers
 *  so a fetch from the SPA origin gets blocked. An anchor click navigates the
 *  browser directly to the URL — no CORS check, browser handles the save. */
async function downloadDocument(doc: GeneratedDocument) {
  try {
    const url = await documentApi.getDocumentDownloadUrl(doc.id, doc)
    const a = document.createElement('a')
    a.href = url
    a.download = `${doc.document_number || doc.id}.pdf`
    a.target = '_blank'
    a.rel = 'noopener'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('documents.downloadFailed', 'Download failed'))
  }
}

function openSendDialog(docId: string) {
  sendDialogDocId.value = docId
  sendDialogRecipient.value = props.defaultRecipientEmail
  sendDialogOpen.value = true
}

async function confirmSend() {
  if (!sendDialogRecipient.value.trim()) {
    toast.error(t('documents.send.recipientRequired', 'Recipient email is required'))
    return
  }
  isSending.value = true
  try {
    await documentApi.sendDocument(sendDialogDocId.value, sendDialogRecipient.value)
    toast.success(t('documents.send.success', 'Document sent'))
    sendDialogOpen.value = false
    await refresh()
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('documents.send.failed', 'Failed to send document'))
  } finally {
    isSending.value = false
  }
}

function formatDate(value?: string) {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: '2-digit' })
}

function documentTypeLabel(type: string): string {
  const key = `common.settings.workflows.documentTypes.${type}`
  const out = t(key, { defaultValue: type })
  return typeof out === 'string' && out ? out : type
}

function statusBadgeClass(status?: string): string {
  switch (status) {
    case 'sent':
      return 'bg-emerald-50 text-emerald-700 border-emerald-200'
    case 'generated':
      return 'bg-primary-50 text-primary-700 border-primary-200'
    case 'failed':
      return 'bg-red-50 text-red-600 border-red-200'
    case 'archived':
      return 'bg-zinc-50 text-zinc-500 border-zinc-200'
    default:
      return 'bg-zinc-50 text-zinc-600 border-zinc-200'
  }
}
</script>

<template>
  <div>
    <div v-if="title" class="flex items-center justify-between mb-3">
      <h3 class="text-sm font-semibold text-zinc-900 flex items-center gap-2">
        <Icon icon="mdi:file-document-multiple-outline" :size="16" class="text-primary" />
        {{ title }}
      </h3>
      <button
        type="button"
        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium border border-zinc-200 hover:bg-zinc-50 transition-colors"
        :disabled="isLoading"
        @click="refresh"
      >
        <Icon icon="mdi:refresh" :size="12" :class="isLoading ? 'animate-spin' : ''" />
        {{ t('common.refresh', 'Refresh') }}
      </button>
    </div>

    <div v-if="isLoading && documents.length === 0" class="py-8 text-center text-sm text-zinc-500">
      <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary mx-auto mb-2"></div>
      {{ t('common.labels.loading', 'Loading…') }}
    </div>

    <div v-else-if="error" class="py-6 px-4 rounded-lg bg-red-50 border border-red-200 text-sm text-red-800">
      {{ error }}
    </div>

    <div v-else-if="documents.length === 0" class="py-10 text-center border border-dashed border-zinc-200 rounded-lg">
      <Icon icon="mdi:file-document-outline" :size="40" class="text-zinc-300 mx-auto mb-3" />
      <p class="text-sm text-zinc-700 font-medium mb-1">
        {{ t('documents.entitySection.emptyTitle', 'No documents yet') }}
      </p>
      <p class="text-xs text-zinc-500 max-w-md mx-auto mb-4">
        {{ t('documents.entitySection.empty', 'No documents yet. Documents auto-generate on workflow transitions.') }}
      </p>
      <slot name="empty-action" />
    </div>

    <ul v-else class="space-y-2">
      <li
        v-for="doc in documents"
        :key="doc.id"
        class="flex flex-wrap items-center gap-3 rounded-lg border border-zinc-200 bg-white px-3 py-2.5 hover:border-primary/40 transition-colors"
      >
        <Icon icon="mdi:file-document-outline" :size="20" class="text-zinc-400 shrink-0" />
        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="text-sm font-semibold text-zinc-900 truncate">
              {{ doc.title || doc.document_number || doc.id }}
            </span>
            <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border bg-zinc-50 text-zinc-600 border-zinc-200">
              {{ documentTypeLabel(doc.document_type) }}
            </span>
            <span
              v-if="doc.status"
              class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border capitalize"
              :class="statusBadgeClass(doc.status)"
            >
              {{ t(`documents.status.${doc.status}`, doc.status) }}
            </span>
          </div>
          <p class="text-xs text-zinc-500 mt-0.5">
            <span v-if="doc.document_number" class="font-mono mr-2">{{ doc.document_number }}</span>
            {{ formatDate(doc.generated_at || doc.created_at) }}
          </p>
        </div>
        <div class="flex items-center gap-1 shrink-0">
          <button
            type="button"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-medium text-foreground hover:bg-zinc-100 transition-colors"
            @click="viewDocument(doc)"
          >
            <Icon icon="mdi:eye-outline" :size="14" />
            {{ t('common.buttons.view', 'View') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-medium text-foreground hover:bg-zinc-100 transition-colors"
            @click="downloadDocument(doc)"
          >
            <Icon icon="mdi:download-outline" :size="14" />
            {{ t('common.buttons.download', 'Download') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md text-xs font-medium text-primary hover:bg-primary/10 transition-colors"
            @click="openSendDialog(doc.id)"
          >
            <Icon icon="mdi:send-outline" :size="14" />
            {{ t('common.buttons.send', 'Send') }}
          </button>
        </div>
      </li>
    </ul>

    <!-- Preview modal (Teleported to body). Iframe loads the presigned PDF
         directly — no CORS issues because it's a top-level navigation. -->
    <Teleport to="body">
      <div
        v-if="previewOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/60"
        @click.self="previewOpen = false"
      >
        <div class="bg-white border border-border rounded-xl shadow-2xl w-full max-w-5xl h-[90vh] flex flex-col" @click.stop>
          <div class="flex items-center justify-between px-5 py-3 border-b border-zinc-200 shrink-0">
            <div class="min-w-0">
              <h4 class="text-sm font-semibold text-zinc-900 truncate">
                {{ previewDoc?.title || previewDoc?.document_number || t('documents.preview.title', 'Document preview') }}
              </h4>
              <p v-if="previewDoc?.document_number" class="text-xs text-zinc-500 font-mono truncate">
                {{ previewDoc?.document_number }}
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                v-if="previewDoc"
                type="button"
                class="inline-flex items-center gap-1 px-3 py-1.5 rounded-md text-xs font-medium text-foreground hover:bg-zinc-100 transition-colors"
                @click="downloadDocument(previewDoc)"
              >
                <Icon icon="mdi:download-outline" :size="14" />
                {{ t('common.buttons.download', 'Download') }}
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center w-8 h-8 rounded-md hover:bg-zinc-100 transition-colors"
                :aria-label="t('common.buttons.close', 'Close')"
                @click="previewOpen = false"
              >
                <Icon icon="mdi:close" :size="18" />
              </button>
            </div>
          </div>
          <div class="flex-1 min-h-0 bg-zinc-100">
            <div v-if="isLoadingPreview || !previewUrl" class="h-full flex items-center justify-center">
              <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-primary"></div>
            </div>
            <iframe
              v-else
              :src="previewUrl"
              class="w-full h-full border-0"
              :title="previewDoc?.title || 'document'"
            />
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Send dialog (Teleported to body for proper stacking) -->
    <Teleport to="body">
      <div
        v-if="sendDialogOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="sendDialogOpen = false"
      >
        <div class="bg-white border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
          <div class="p-5 border-b border-zinc-200">
            <h4 class="text-lg font-semibold text-zinc-900">
              {{ t('documents.send.title', 'Send document') }}
            </h4>
            <p class="text-sm text-zinc-500 mt-1">
              {{ t('documents.send.hint', 'The document will be emailed to this recipient.') }}
            </p>
          </div>
          <div class="p-5">
            <label class="block text-sm font-medium text-zinc-900 mb-1.5">
              {{ t('documents.send.recipient', 'Recipient email') }}
            </label>
            <input
              v-model="sendDialogRecipient"
              type="email"
              class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
              placeholder="user@example.com"
            />
          </div>
          <div class="p-5 border-t border-zinc-200 flex justify-end gap-2">
            <button
              type="button"
              class="px-4 py-2 rounded-lg border border-zinc-200 text-sm font-medium hover:bg-zinc-50"
              @click="sendDialogOpen = false"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="button"
              class="px-4 py-2 rounded-lg bg-primary text-white text-sm font-semibold hover:bg-primary/90 disabled:opacity-50"
              :disabled="isSending"
              @click="confirmSend"
            >
              {{ isSending ? t('documents.send.sending', 'Sending…') : t('common.buttons.send', 'Send') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
