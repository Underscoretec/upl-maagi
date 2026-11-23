<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { X, FileText, Download, ExternalLink, Check } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { useTranslation } from 'i18next-vue'
import { documentApi, type GeneratedDocument } from '@/services/documentApi'

interface Props {
  isOpen: boolean
  /** When `true`, render the "generating…" stepper instead of the doc preview. */
  isLoading?: boolean
  /** Documents the backend produced (typically one — proposal_invoice or invoice). */
  documents?: GeneratedDocument[]
  /** Title override; falls back to context-specific defaults. */
  title?: string
  /** Subtitle override. */
  subtitle?: string
  /** Drives the stepper copy: `approval` = "approved → proforma";
   *  `lease_created` = "lease draft → first invoice". Default `approval`. */
  context?: 'approval' | 'lease_created'
}

const props = withDefaults(defineProps<Props>(), {
  isLoading: false,
  documents: () => [],
  title: undefined,
  subtitle: undefined,
  context: 'approval',
})

const emit = defineEmits<{ close: [] }>()

const { t } = useTranslation()

const previewUrl = ref<string | null>(null)
const isLoadingPreview = ref(false)

const primaryDoc = computed<GeneratedDocument | null>(() => props.documents[0] ?? null)

const headerTitle = computed(() => {
  if (props.title) return props.title
  if (props.isLoading) return t('prospects.documentReady.titleGenerating', 'Generating document…')
  return t('prospects.documentReady.titleReady', 'Document ready')
})

const headerSubtitle = computed(() => {
  if (props.subtitle) return props.subtitle
  if (props.isLoading) return t('prospects.documentReady.subtitleGenerating', 'The backend is preparing your document. This usually takes a few seconds.')
  return t('prospects.documentReady.subtitleReady', 'Review the document below or open it in a new tab.')
})

async function loadPreview(doc: GeneratedDocument) {
  // Prefer the inline download_url returned by generate/get when present.
  if (doc.download_url) {
    previewUrl.value = doc.download_url
    return
  }
  isLoadingPreview.value = true
  try {
    const url = await documentApi.getDocumentPresignedURL(doc.id)
    if (url) previewUrl.value = url
  } catch (e) {
    console.error('Failed to load document preview:', e)
  } finally {
    isLoadingPreview.value = false
  }
}

watch(
  () => [props.isOpen, primaryDoc.value?.id],
  async ([open, _id]) => {
    if (!open || !primaryDoc.value) {
      previewUrl.value = null
      return
    }
    await loadPreview(primaryDoc.value)
  },
  { immediate: true },
)

function handleOpenInNewTab() {
  if (previewUrl.value) window.open(previewUrl.value, '_blank', 'noopener')
}

async function handleDownload() {
  if (!primaryDoc.value) return
  try {
    await documentApi.downloadDocument(primaryDoc.value.id, { document: primaryDoc.value })
  } catch (e) {
    console.error('Failed to download document:', e)
  }
}

function close() {
  emit('close')
}

/**
 * Animated step indicator while the backend prepares the document. The
 * first step is already done by the time we open this modal (the prospect
 * transitioned). The middle step pulses while we wait. The last step
 * ticks green when we have a document.
 */
const loadingSteps = computed(() => {
  if (props.context === 'lease_created') {
    return [
      t('prospects.documentReady.steps.lease.committed', 'Lease draft created'),
      t('prospects.documentReady.steps.lease.generating', 'Generating first invoice…'),
      t('prospects.documentReady.steps.lease.preparing', 'Preparing PDF'),
    ]
  }
  return [
    t('prospects.documentReady.steps.approval.committed', 'Application approved'),
    t('prospects.documentReady.steps.approval.generating', 'Generating proforma invoice…'),
    t('prospects.documentReady.steps.approval.preparing', 'Preparing PDF'),
  ]
})

const activeStepIndex = computed(() => {
  // Step 0 is always done; step 1 is the long one; step 2 lights up briefly
  // before we swap to the preview. Backend takes ~3-15s for the doc itself.
  // We don't have step-level signals from backend, so we estimate based on
  // whether documents have arrived yet.
  if (primaryDoc.value) return 2
  return 1
})
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-[80] flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
    @click.self="close"
  >
    <div class="relative w-full max-w-3xl bg-card rounded-2xl shadow-2xl border border-border overflow-hidden flex flex-col max-h-[90vh]">
      <!-- Header -->
      <div class="flex items-center justify-between px-6 py-4 border-b border-border bg-primary/5">
        <div class="flex items-center gap-3 min-w-0">
          <div class="w-10 h-10 rounded-2xl bg-primary/10 text-primary flex items-center justify-center shrink-0">
            <FileText class="w-5 h-5" />
          </div>
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-foreground truncate">{{ headerTitle }}</h2>
            <p class="text-sm text-muted-foreground truncate">{{ headerSubtitle }}</p>
          </div>
        </div>
        <button
          type="button"
          class="p-2 rounded-md hover:bg-muted transition-colors shrink-0"
          @click="close"
        >
          <X class="w-5 h-5 text-muted-foreground" />
        </button>
      </div>

      <!-- Body -->
      <div class="flex-1 overflow-y-auto px-6 py-5">
        <!-- Loading: backend is still generating — stepper UX so the
             operator knows what's happening, not just a bare spinner. -->
        <div v-if="isLoading" class="py-8 flex flex-col items-center">
          <!-- Animated icon: outer pulse ring + filled inner circle -->
          <div class="relative w-16 h-16 mb-6">
            <span class="absolute inset-0 rounded-full bg-primary/20 animate-ping" aria-hidden="true" />
            <span class="absolute inset-2 rounded-full bg-primary/10 flex items-center justify-center">
              <FileText class="w-7 h-7 text-primary" />
            </span>
          </div>

          <!-- Stepper: 3 phases, current pulses, completed tick green -->
          <ol class="w-full max-w-sm space-y-3 mb-6">
            <li
              v-for="(label, i) in loadingSteps"
              :key="i"
              class="flex items-center gap-3"
            >
              <span
                :class="[
                  'shrink-0 flex items-center justify-center w-6 h-6 rounded-full text-[10px] font-semibold transition-all duration-200',
                  i < activeStepIndex
                    ? 'bg-emerald-500 text-white'
                    : i === activeStepIndex
                      ? 'bg-primary text-white animate-pulse ring-4 ring-primary/20'
                      : 'bg-muted text-muted-foreground',
                ]"
              >
                <Check v-if="i < activeStepIndex" class="w-3.5 h-3.5" />
                <template v-else>{{ i + 1 }}</template>
              </span>
              <span
                :class="[
                  'text-sm transition-colors',
                  i < activeStepIndex
                    ? 'text-foreground line-through decoration-emerald-500/50'
                    : i === activeStepIndex
                      ? 'text-foreground font-medium'
                      : 'text-muted-foreground',
                ]"
              >
                {{ label }}
              </span>
            </li>
          </ol>

          <p class="text-xs text-muted-foreground max-w-md text-center">
            {{ t('prospects.documentReady.generatingHint', 'You can close this window — the document will be available in the Documents tab once ready.') }}
          </p>
        </div>

        <!-- No doc found after the wait window -->
        <div v-else-if="!primaryDoc" class="flex flex-col items-center justify-center py-16 gap-3 text-center">
          <Icon icon="mdi:file-question-outline" :size="48" class="text-muted-foreground" />
          <p class="text-sm font-medium text-foreground">{{ t('prospects.documentReady.notFound', 'No document was generated.') }}</p>
          <p class="text-xs text-muted-foreground max-w-md">
            {{ t('prospects.documentReady.notFoundHint', 'The transition succeeded but no document was returned. Check the Documents tab in a moment, or contact support if it doesn\'t appear.') }}
          </p>
        </div>

        <!-- Document preview -->
        <div v-else class="space-y-4">
          <!-- Metadata strip -->
          <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <span class="inline-flex items-center gap-1 rounded-full bg-muted px-2.5 py-1 font-medium text-foreground">
              <Icon icon="mdi:file-document-outline" :size="14" />
              {{ t(`common.settings.workflows.documentTypes.${primaryDoc.document_type}`, { defaultValue: primaryDoc.document_type }) }}
            </span>
            <span v-if="primaryDoc.document_number || primaryDoc.number" class="inline-flex items-center gap-1 font-medium text-foreground">
              {{ primaryDoc.document_number || primaryDoc.number }}
            </span>
            <span v-if="primaryDoc.language" class="uppercase">{{ primaryDoc.language }}</span>
          </div>

          <!-- PDF iframe preview -->
          <div class="relative rounded-xl border border-border overflow-hidden bg-muted/30 aspect-[3/4] sm:aspect-[4/3]">
            <iframe
              v-if="previewUrl"
              :src="previewUrl"
              class="absolute inset-0 w-full h-full"
              :title="primaryDoc.title || primaryDoc.document_type"
            />
            <div v-else class="absolute inset-0 flex items-center justify-center">
              <span v-if="isLoadingPreview" class="animate-spin rounded-full h-8 w-8 border-[3px] border-primary border-t-transparent" />
              <p v-else class="text-sm text-muted-foreground">{{ t('prospects.documentReady.previewUnavailable', 'Preview unavailable — use Open or Download.') }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-end gap-2 px-6 py-3 border-t border-border bg-muted/30">
        <button
          type="button"
          class="px-4 py-2 rounded-lg border border-border bg-card hover:bg-muted text-sm font-medium transition-colors"
          @click="close"
        >
          {{ t('common.buttons.close', 'Close') }}
        </button>
        <button
          v-if="primaryDoc && previewUrl"
          type="button"
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg border border-border bg-card hover:bg-muted text-sm font-medium transition-colors"
          @click="handleOpenInNewTab"
        >
          <ExternalLink class="w-4 h-4" />
          {{ t('prospects.documentReady.openInNewTab', 'Open in new tab') }}
        </button>
        <button
          v-if="primaryDoc"
          type="button"
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-primary text-white hover:bg-primary/90 text-sm font-semibold transition-colors"
          @click="handleDownload"
        >
          <Download class="w-4 h-4" />
          {{ t('prospects.documentReady.download', 'Download PDF') }}
        </button>
      </div>
    </div>
  </div>
</template>
