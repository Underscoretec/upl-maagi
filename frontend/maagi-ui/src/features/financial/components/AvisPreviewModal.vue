<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon, ArrowDownTrayIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { loadPreparedDocument } from '@/utils/preparedDocument'

/**
 * Inline avis d'échéance (renter statement) PDF preview modal.
 *
 * Renders the PDF in an iframe from a blob URL — the same approach as the shared
 * document FilePreviewModal — so it previews in-app rather than opening a new
 * browser tab. The parent passes a `loader` that returns the PDF bytes (streamed
 * same-origin through the API), so this component stays agnostic of agency vs
 * renter-portal endpoints. A PDF rendered on first access may take a few
 * seconds: the modal keeps asking until it is ready.
 */
const props = defineProps<{
  visible: boolean
  title: string
  filename: string
  loader: (() => Promise<Blob>) | null
  /** The message when the PDF cannot be loaded (defaults to the rent notice one). */
  errorText?: string
}>()

const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()

const blobUrl = ref<string | null>(null)
const isLoading = ref(false)
const loadError = ref(false)
const preparing = ref(false)

function cleanup() {
  if (blobUrl.value) {
    URL.revokeObjectURL(blobUrl.value)
    blobUrl.value = null
  }
  loadError.value = false
  preparing.value = false
}

async function load() {
  if (!props.loader) return
  cleanup()
  isLoading.value = true
  try {
    const loader = props.loader
    const blob = await loadPreparedDocument(loader, { onPreparing: () => (preparing.value = true) })
    blobUrl.value = URL.createObjectURL(blob)
  } catch {
    loadError.value = true
  } finally {
    isLoading.value = false
    preparing.value = false
  }
}

function handleDownload() {
  if (!blobUrl.value) return
  const a = document.createElement('a')
  a.href = blobUrl.value
  a.download = `${props.filename || 'avis'}.pdf`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('close')
}

watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      load()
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
      :aria-label="title"
      @click.self="emit('close')"
    >
      <div class="relative mx-4 flex h-[90vh] w-full max-w-4xl flex-col rounded-lg bg-white shadow-xl">
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3">
          <h3 class="truncate text-lg font-medium text-gray-900">{{ title }}</h3>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="rounded p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700 disabled:opacity-40"
              :disabled="!blobUrl"
              :title="t('common.download')"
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
        <div class="relative flex-1 overflow-hidden bg-gray-50">
          <div v-if="isLoading" class="flex h-full items-center justify-center text-center text-gray-500">
            <div>
              <div class="mx-auto mb-2 h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-primary-600" />
              {{ preparing ? t('documents.rendering.preparing') : t('common.loading') }}
            </div>
          </div>

          <iframe
            v-else-if="blobUrl"
            :src="blobUrl"
            class="absolute inset-0 h-full w-full border-0"
            :title="title"
          />

          <div v-else-if="loadError" class="flex h-full items-center justify-center text-center text-gray-500">
            <div>
              <ExclamationTriangleIcon class="mx-auto mb-2 h-8 w-8 text-red-400" />
              <p class="text-sm">{{ errorText || t('financial.renterStatements.toasts.previewFailed') }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
