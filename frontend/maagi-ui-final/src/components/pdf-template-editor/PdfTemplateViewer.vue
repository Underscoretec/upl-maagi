<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import VuePdfEmbed from 'vue-pdf-embed'
import 'vue-pdf-embed/dist/styles/annotationLayer.css'
import 'vue-pdf-embed/dist/styles/textLayer.css'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    /** PDF as ArrayBuffer or URL string */
    pdfSource: ArrayBuffer | string | null
    /** Display width in pixels (height follows aspect ratio) */
    width?: number
  }>(),
  { width: 600 }
)

const emit = defineEmits<{
  loaded: [payload: { totalPages: number }]
  pageDimensions: [payload: { pageNumber: number; width: number; height: number }]
}>()

const currentPage = defineModel<number>('currentPage', { default: 1 })
const pdfDoc = ref<import('pdfjs-dist').PDFDocumentProxy | null>(null)
const totalPages = ref(0)

const sourceComputed = computed(() => {
  if (!props.pdfSource) return null
  if (typeof props.pdfSource === 'string') return props.pdfSource
  return { data: props.pdfSource }
})

async function onLoaded(doc: import('pdfjs-dist').PDFDocumentProxy) {
  pdfDoc.value = doc
  const num = doc.numPages
  totalPages.value = num
  emit('loaded', { totalPages: num })
  await updatePageDimensions(currentPage.value)
}

async function updatePageDimensions(pageNum: number) {
  const doc = pdfDoc.value
  if (!doc || pageNum < 1 || pageNum > totalPages.value) return
  const page = await doc.getPage(pageNum)
  const viewport = page.getViewport({ scale: 1 })
  const scale = props.width / viewport.width
  const scaledHeight = viewport.height * scale
  emit('pageDimensions', {
    pageNumber: pageNum,
    width: props.width,
    height: Math.round(scaledHeight),
  })
}

watch(
  () => currentPage.value,
  (page) => {
    updatePageDimensions(page)
  }
)

watch(
  () => props.pdfSource,
  () => {
    pdfDoc.value = null
    totalPages.value = 0
    currentPage.value = 1
  }
)

const canPrev = computed(() => currentPage.value > 1)
const canNext = computed(() => currentPage.value < totalPages.value && totalPages.value > 0)

function prev() {
  if (canPrev.value) currentPage.value--
}

function next() {
  if (canNext.value) currentPage.value++
}
</script>

<template>
  <div class="flex flex-col items-center">
    <div
      v-if="sourceComputed"
      class="bg-[#F1F5F9] rounded-lg overflow-hidden shadow-inner"
      :style="{ width: `${props.width}px` }"
    >
      <VuePdfEmbed
        :source="sourceComputed"
        :page="currentPage"
        :width="props.width"
        @loaded="onLoaded"
      />
    </div>
    <div
      v-else
      class="flex items-center justify-center rounded-lg bg-[#F8FAFC] border border-[#E2E8F0] text-[#64748B]"
      :style="{ width: `${props.width}px`, height: '400px' }"
    >
      No PDF loaded
    </div>
    <div
      v-if="totalPages > 0"
      class="mt-3 flex items-center gap-2"
    >
      <button
        type="button"
        class="p-2 rounded-lg border border-[#E2E8F0] bg-white hover:bg-[#F8FAFC] disabled:opacity-50 disabled:cursor-not-allowed"
        :disabled="!canPrev"
        aria-label="Previous page"
        @click="prev"
      >
        <ChevronLeft class="h-4 w-4 text-[#475569]" />
      </button>
      <span class="text-sm text-[#475569] min-w-[80px] text-center">
        Page {{ currentPage }} of {{ totalPages }}
      </span>
      <button
        type="button"
        class="p-2 rounded-lg border border-[#E2E8F0] bg-white hover:bg-[#F8FAFC] disabled:opacity-50 disabled:cursor-not-allowed"
        :disabled="!canNext"
        aria-label="Next page"
        @click="next"
      >
        <ChevronRight class="h-4 w-4 text-[#475569]" />
      </button>
    </div>
  </div>
</template>
