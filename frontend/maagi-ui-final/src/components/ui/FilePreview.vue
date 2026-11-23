<script setup lang="ts">
/**
 * FilePreview — thumbnail + lightbox for a file stored in the documents
 * module. Works for expense receipts and ledger-adjustment supporting docs.
 *
 * Strategy:
 *   1. Fetch file metadata (GET /files/:id) to learn MIME type + filename
 *   2. If image: render <img> with authed blob URL
 *   3. If PDF: show a file chip, open signed URL in new tab on click
 *   4. Click on thumbnail opens a simple lightbox (image only)
 *
 * We fetch via axios (authed) and use URL.createObjectURL(blob) so private
 * files work without needing public-URL wiring.
 */
import { ref, computed, onBeforeUnmount, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { apiClient } from '@/services/apiClient'
import { FileText, Download, ExternalLink, Loader2, X, AlertCircle } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    fileId: string
    /** Size of the thumbnail: 'sm' = 40, 'md' = 64, 'lg' = 96 (px) */
    size?: 'sm' | 'md' | 'lg'
    /** Optional display filename (used while metadata is loading) */
    hint?: string
  }>(),
  { size: 'md', hint: '' },
)

const { t } = useTranslation()

interface FileMeta {
  id: string
  original_name?: string
  file_name?: string
  mime_type?: string
  size?: number
}

const meta = ref<FileMeta | null>(null)
const blobUrl = ref<string | null>(null)
const loading = ref(false)
const errorLoading = ref(false)
const lightboxOpen = ref(false)

const thumbBoxClass = computed(() => {
  if (props.size === 'sm') return 'h-10 w-10'
  if (props.size === 'lg') return 'h-24 w-24'
  return 'h-16 w-16'
})

const isImage = computed(() => !!meta.value?.mime_type?.startsWith('image/'))
const isPdf = computed(() => meta.value?.mime_type === 'application/pdf')
const filename = computed(
  () => meta.value?.original_name || meta.value?.file_name || props.hint || props.fileId.slice(0, 8),
)

async function loadMeta() {
  loading.value = true
  errorLoading.value = false
  try {
    const resp = await apiClient.get(`/files/${props.fileId}`)
    // Backend wraps: { success, data: {...file} }
    const raw = (resp.data?.data ?? resp.data) as FileMeta
    meta.value = raw
    if (raw?.mime_type?.startsWith('image/')) {
      await loadBlob()
    }
  } catch {
    errorLoading.value = true
  } finally {
    loading.value = false
  }
}

async function loadBlob() {
  try {
    const resp = await apiClient.get(`/files/${props.fileId}`, {
      responseType: 'blob',
      // Note: the same path serves the binary when Accept isn't application/json;
      // the file_serving_routes handler streams content with Content-Type header.
      // If backend requires an explicit 'Accept: image/*', switch to
      // /files/{id}/signed-url first, but blob of /files/:id works today.
      headers: { Accept: '*/*' },
    })
    if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
    blobUrl.value = URL.createObjectURL(resp.data)
  } catch {
    errorLoading.value = true
  }
}

async function openFile() {
  // For PDF (or when thumb failed), ask for a signed URL so browser handles it.
  try {
    const resp = await apiClient.get(`/files/${props.fileId}/signed-url`, {
      params: { expires_in: 3600 },
    })
    const payload = resp.data?.data ?? resp.data
    const url = payload?.url ?? payload?.signed_url ?? payload?.signedURL
    if (url) window.open(url, '_blank', 'noopener,noreferrer')
  } catch {
    // Fallback: open raw authed endpoint in a new tab. It will fail without
    // cookies if token is localStorage-only, but at least we tried.
    window.open(`/api/v1/files/${props.fileId}`, '_blank', 'noopener,noreferrer')
  }
}

function openLightbox() {
  if (isImage.value && blobUrl.value) {
    lightboxOpen.value = true
  } else {
    openFile()
  }
}
function closeLightbox() {
  lightboxOpen.value = false
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') closeLightbox()
}

watch(() => props.fileId, () => loadMeta(), { immediate: true })

onBeforeUnmount(() => {
  if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
})
</script>

<template>
  <div class="inline-flex items-center gap-2">
    <!-- Loading -->
    <div
      v-if="loading"
      :class="[
        'flex shrink-0 items-center justify-center rounded-md border border-border bg-muted',
        thumbBoxClass,
      ]"
    >
      <Loader2 class="h-4 w-4 animate-spin text-muted-foreground" />
    </div>
    <!-- Error -->
    <div
      v-else-if="errorLoading"
      :class="[
        'flex shrink-0 items-center justify-center rounded-md border border-destructive/40 bg-destructive/5 text-destructive',
        thumbBoxClass,
      ]"
      :title="t('filePreview.error', 'Could not load file')"
    >
      <AlertCircle class="h-4 w-4" />
    </div>
    <!-- Image thumbnail -->
    <button
      v-else-if="isImage && blobUrl"
      type="button"
      :class="[
        'group relative shrink-0 overflow-hidden rounded-md border border-border bg-muted transition hover:ring-2 hover:ring-primary',
        thumbBoxClass,
      ]"
      :title="filename"
      @click="openLightbox"
    >
      <img :src="blobUrl" :alt="filename" class="h-full w-full object-cover" />
    </button>
    <!-- PDF / other -->
    <button
      v-else
      type="button"
      :class="[
        'flex shrink-0 items-center justify-center rounded-md border border-border bg-muted text-muted-foreground transition hover:bg-muted/80 hover:text-foreground',
        thumbBoxClass,
      ]"
      :title="filename"
      @click="openFile"
    >
      <FileText class="h-5 w-5" />
    </button>

    <!-- Filename + open external -->
    <div class="min-w-0 text-sm">
      <div class="flex items-center gap-1.5 truncate font-medium text-foreground">
        {{ filename }}
        <span
          v-if="isPdf"
          class="rounded bg-muted px-1.5 py-0.5 text-[10px] font-semibold uppercase text-muted-foreground"
        >PDF</span>
      </div>
      <div class="flex items-center gap-2 text-xs text-muted-foreground">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded transition hover:text-foreground"
          @click="openFile"
        >
          <ExternalLink class="h-3 w-3" />
          {{ t('filePreview.open', 'Open') }}
        </button>
        <a
          :href="blobUrl || `/api/v1/files/${fileId}`"
          :download="filename"
          class="inline-flex items-center gap-1 rounded transition hover:text-foreground"
        >
          <Download class="h-3 w-3" />
          {{ t('filePreview.download', 'Download') }}
        </a>
      </div>
    </div>

    <!-- Lightbox -->
    <teleport to="body">
      <div
        v-if="lightboxOpen && isImage && blobUrl"
        class="fixed inset-0 z-[60] flex items-center justify-center bg-black/80 p-4"
        role="dialog"
        aria-modal="true"
        @click.self="closeLightbox"
        @keydown="onKeydown"
        tabindex="-1"
      >
        <button
          type="button"
          class="absolute right-4 top-4 rounded-full bg-white/10 p-2 text-white backdrop-blur transition hover:bg-white/20"
          :aria-label="t('common.buttons.close', 'Close')"
          @click="closeLightbox"
        >
          <X class="h-5 w-5" />
        </button>
        <img
          :src="blobUrl"
          :alt="filename"
          class="max-h-[90vh] max-w-[90vw] rounded-lg object-contain shadow-2xl"
        />
      </div>
    </teleport>
  </div>
</template>
