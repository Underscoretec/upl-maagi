<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { entityFileApi } from '@/services/entityFileApi'
import { XMarkIcon, ArrowDownTrayIcon } from '@heroicons/vue/24/outline'

const props = defineProps<{
  fileId: string
  fileName: string
  originalName?: string
  mimeType: string
  visible: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()

const previewUrl = ref<string | null>(null)
const downloadUrl = ref<string | null>(null)
const isLoadingUrl = ref(false)
const loadError = ref(false)

const isImage = (mime: string) => mime.startsWith('image/')
const isPdf = (mime: string) => mime === 'application/pdf'
const canPreview = (mime: string) => isImage(mime) || isPdf(mime)

const displayName = () => props.originalName || props.fileName

/**
 * Build a direct URL to the inline file serving endpoint with auth token.
 * The browser's PDF viewer fetches this URL directly inside the iframe.
 * Auth token is passed as a query parameter since iframes cannot set custom headers.
 */
function buildInlineUrl(fileId: string): string {
  const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
  // Use the same base URL as the API client (goes through Vite proxy in dev)
  const baseUrl = import.meta.env.VITE_API_URL || '/api/v1'
  return `${baseUrl}/files/${fileId}/inline?token=${encodeURIComponent(token || '')}`
}

async function loadPreviewUrl() {
  if (!props.fileId) return
  isLoadingUrl.value = true
  loadError.value = false
  try {
    // Get pre-signed URL for download button
    downloadUrl.value = await entityFileApi.getDownloadUrl(props.fileId, 60)

    if (isPdf(props.mimeType) || isImage(props.mimeType)) {
      // Use direct API URL with query param token for both PDFs and images.
      // Pre-signed storage URLs may not be browser-accessible (internal S3/MinIO),
      // so we stream through the API inline endpoint which always works.
      previewUrl.value = buildInlineUrl(props.fileId)
    } else {
      previewUrl.value = downloadUrl.value
    }
  } catch {
    loadError.value = true
    previewUrl.value = null
  } finally {
    isLoadingUrl.value = false
  }
}

function cleanup() {
  previewUrl.value = null
  downloadUrl.value = null
  loadError.value = false
}

function handleDownload() {
  const url = downloadUrl.value || previewUrl.value
  if (url) {
    window.open(url, '_blank')
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    emit('close')
  }
}

watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      loadPreviewUrl()
      document.addEventListener('keydown', handleKeydown)
    } else {
      document.removeEventListener('keydown', handleKeydown)
      cleanup()
    }
  },
  { immediate: true },
)

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeydown)
  cleanup()
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      role="dialog"
      :aria-label="t('documents.browser.preview.title')"
      @click.self="emit('close')"
    >
      <div class="relative mx-4 flex h-[90vh] w-full max-w-4xl flex-col rounded-lg bg-white shadow-xl">
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3">
          <h3 class="truncate text-lg font-medium text-gray-900">
            {{ displayName() }}
          </h3>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
              :aria-label="t('documents.browser.actions.download')"
              @click="handleDownload"
            >
              <ArrowDownTrayIcon class="h-5 w-5" />
            </button>
            <button
              type="button"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
              aria-label="Close"
              @click="emit('close')"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Content -->
        <div
          :class="[
            'relative flex-1 overflow-hidden bg-gray-50',
            previewUrl && isPdf(mimeType) ? '' : 'flex items-center justify-center p-4',
          ]"
        >
          <!-- Loading -->
          <div v-if="isLoadingUrl" class="flex h-full items-center justify-center text-center text-gray-500">
            <div>
              <div class="mx-auto mb-2 h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-primary-600" />
              {{ t('documents.browser.loading') }}
            </div>
          </div>

          <!-- PDF Preview -->
          <iframe
            v-else-if="previewUrl && isPdf(mimeType)"
            :src="previewUrl"
            class="absolute inset-0 h-full w-full border-0"
            :title="displayName()"
          />

          <!-- Image Preview -->
          <img
            v-else-if="previewUrl && isImage(mimeType)"
            :src="previewUrl"
            :alt="displayName()"
            class="max-h-full max-w-full object-contain"
          />

          <!-- Load Error -->
          <div v-else-if="loadError" class="text-center text-gray-500">
            <p class="mb-3 text-sm">{{ t('documents.browser.preview.loadError', 'Unable to load file preview.') }}</p>
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
              @click="handleDownload"
            >
              <ArrowDownTrayIcon class="h-4 w-4" />
              {{ t('documents.browser.preview.downloadInstead', 'Download file') }}
            </button>
          </div>

          <!-- Unsupported Type -->
          <div v-else-if="!canPreview(mimeType)" class="text-center text-gray-500">
            <p class="mb-3 text-sm">{{ t('documents.browser.preview.unsupported', 'Preview not available for this file type.') }}</p>
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
              @click="handleDownload"
            >
              <ArrowDownTrayIcon class="h-4 w-4" />
              {{ t('documents.browser.preview.downloadInstead', 'Download file') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
