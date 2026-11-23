<script setup lang="ts">
import { ref } from 'vue'
import { X, Download, ZoomIn, ZoomOut } from 'lucide-vue-next'

interface Props {
  pdfUrl: string
  title?: string
  showDownload?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  showDownload: true,
})

const emit = defineEmits<{
  close: []
}>()

const zoomLevel = ref(100)

const handleZoomIn = () => {
  if (zoomLevel.value < 200) {
    zoomLevel.value += 10
  }
}

const handleZoomOut = () => {
  if (zoomLevel.value > 50) {
    zoomLevel.value -= 10
  }
}

const handleDownload = () => {
  const link = document.createElement('a')
  link.href = props.pdfUrl
  link.download = props.pdfUrl.split('/').pop() || 'document.pdf'
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}
</script>

<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" @click.self="emit('close')">
    <div class="bg-white rounded-lg shadow-xl w-full max-w-6xl max-h-[90vh] flex flex-col">
      <!-- Header -->
      <div class="flex items-center justify-between p-4 border-b border-zinc-200">
        <div class="flex items-center gap-3">
          <h3 class="text-lg font-semibold text-zinc-900 font-sans">
            {{ title || 'PDF Viewer' }}
          </h3>
          <div class="flex items-center gap-2">
            <button
              @click="handleZoomOut"
              :disabled="zoomLevel <= 50"
              class="p-1.5 rounded hover:bg-zinc-100 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              :title="$t('documents.zoomOut')"
            >
              <ZoomOut class="h-4 w-4 text-zinc-600" />
            </button>
            <span class="text-sm text-zinc-600 font-sans min-w-[3rem] text-center">{{ zoomLevel }}%</span>
            <button
              @click="handleZoomIn"
              :disabled="zoomLevel >= 200"
              class="p-1.5 rounded hover:bg-zinc-100 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              :title="$t('documents.zoomIn')"
            >
              <ZoomIn class="h-4 w-4 text-zinc-600" />
            </button>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <button
            v-if="showDownload"
            @click="handleDownload"
            class="p-2 rounded hover:bg-zinc-100 transition-colors"
            :title="$t('documents.downloadPdf')"
          >
            <Download class="h-4 w-4 text-zinc-600" />
          </button>
          <button
            @click="emit('close')"
            class="p-2 rounded hover:bg-zinc-100 transition-colors"
            :title="$t('common.close')"
          >
            <X class="h-4 w-4 text-zinc-600" />
          </button>
        </div>
      </div>

      <!-- PDF Content -->
      <div class="flex-1 overflow-auto bg-zinc-100 p-4">
        <div class="bg-white shadow-lg mx-auto" :style="{ width: `${zoomLevel}%`, maxWidth: '100%' }">
          <iframe
            :src="`${pdfUrl}#toolbar=0&navpanes=0&scrollbar=0`"
            class="w-full border-0"
            :style="{ height: 'calc(90vh - 80px)', minHeight: '600px' }"
            frameborder="0"
          ></iframe>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
iframe {
  display: block;
}
</style>
