<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
import interact from 'interactjs'
import type { PdfFieldDef } from '@/types/pdfTemplate'
import { Trash2 } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    fields: PdfFieldDef[]
    pageWidth: number
    pageHeight: number
    pageNumber: number
    selectedFieldId: string | null
  }>(),
  { selectedFieldId: null }
)

const emit = defineEmits<{
  'update:fields': [fields: PdfFieldDef[]]
  'update:selectedFieldId': [id: string | null]
  deleteField: [id: string]
}>()

const containerRef = ref<HTMLElement | null>(null)
let interactCleanup: (() => void) | null = null

function pixelToPercent(xPx: number, yPx: number, wPx: number, hPx: number) {
  const x = (xPx / props.pageWidth) * 100
  const y = (yPx / props.pageHeight) * 100
  const w = (wPx / props.pageWidth) * 100
  const h = (hPx / props.pageHeight) * 100
  return { x, y, width: w, height: h }
}

function percentToPixel(f: PdfFieldDef) {
  const left = (f.x / 100) * props.pageWidth
  const top = (f.y / 100) * props.pageHeight
  const width = (f.width / 100) * props.pageWidth
  const height = (f.height / 100) * props.pageHeight
  return { left, top, width, height }
}

function updateFieldPosition(id: string, x: number, y: number, width: number, height: number) {
  const { x: px, y: py, width: pw, height: ph } = pixelToPercent(x, y, width, height)
  const next = props.fields.map((f) =>
    f.id === id ? { ...f, x: px, y: py, width: pw, height: ph } : f
  )
  emit('update:fields', next)
}

function setupInteract() {
  if (!containerRef.value || props.pageWidth <= 0 || props.pageHeight <= 0) return
  interactCleanup?.()
  interactCleanup = null

  interact('.pdf-overlay-field')
    .draggable({
      listeners: {
        move(event) {
          const target = event.target as HTMLElement
          const id = target.dataset.fieldId
          if (!id) return
          const x = parseFloat(target.style.left || '0') + event.dx
          const y = parseFloat(target.style.top || '0') + event.dy
          const w = parseFloat(target.style.width || '100')
          const h = parseFloat(target.style.height || '20')
          target.style.left = `${x}px`
          target.style.top = `${y}px`
          updateFieldPosition(id, x, y, w, h)
        },
      },
      modifiers: [
        interact.modifiers.restrict({
          restriction: 'parent',
          elementRect: { top: 0, left: 0, bottom: 1, right: 1 },
        }),
      ],
    })
    .resizable({
      edges: { left: true, right: true, top: true, bottom: true },
      listeners: {
        move(event) {
          const target = event.target as HTMLElement
          const id = target.dataset.fieldId
          if (!id) return
          const w = Math.max(20, event.rect.width)
          const h = Math.max(14, event.rect.height)
          target.style.width = `${w}px`
          target.style.height = `${h}px`
          target.style.left = `${event.rect.left}px`
          target.style.top = `${event.rect.top}px`
          updateFieldPosition(id, event.rect.left, event.rect.top, w, h)
        },
      },
      modifiers: [
        interact.modifiers.restrictSize({
          min: { width: 20, height: 14 },
          max: { width: props.pageWidth, height: props.pageHeight },
        }),
      ],
    })

  interactCleanup = () => {
    interact('.pdf-overlay-field').unset()
  }
}

onMounted(() => {
  if (props.pageWidth > 0 && props.pageHeight > 0) setupInteract()
})

onUnmounted(() => {
  interactCleanup?.()
})

watch(
  () => [props.pageWidth, props.pageHeight],
  () => {
    interactCleanup?.()
    nextTick(() => {
      if (props.pageWidth > 0 && props.pageHeight > 0) setupInteract()
    })
  }
)

// Re-bind when fields change so newly added fields get drag/resize (interact with selector on container)
watch(
  () => props.fields.length,
  () => {
    nextTick(() => {
      if (props.pageWidth > 0 && props.pageHeight > 0) setupInteract()
    })
  }
)

function selectField(id: string) {
  emit('update:selectedFieldId', id)
}

function onContainerClick(e: MouseEvent) {
  if ((e.target as HTMLElement).closest('.pdf-overlay-field')) return
  emit('update:selectedFieldId', null)
}

function deleteSelected(e: Event) {
  e.stopPropagation()
  if (props.selectedFieldId) emit('deleteField', props.selectedFieldId)
}

</script>

<template>
  <div
    v-if="pageWidth > 0 && pageHeight > 0"
    ref="containerRef"
    class="absolute inset-0 cursor-crosshair overflow-hidden"
    :style="{ width: `${pageWidth}px`, height: `${pageHeight}px` }"
    @click="onContainerClick"
  >
    <div
      v-for="f in fields"
      :key="f.id"
      class="pdf-overlay-field absolute border-2 rounded bg-white/90 text-[#0F172A] text-xs flex items-center justify-center cursor-move select-none"
      :class="selectedFieldId === f.id ? 'border-primary ring-2 ring-primary/30' : 'border-[#94A3B8]'"
      :data-field-id="f.id"
      :style="{
        left: `${percentToPixel(f).left}px`,
        top: `${percentToPixel(f).top}px`,
        width: `${percentToPixel(f).width}px`,
        height: `${percentToPixel(f).height}px`,
      }"
      @click.stop="selectField(f.id)"
    >
      <span class="truncate px-1">{{ f.name || f.type }}</span>
      <button
        v-if="selectedFieldId === f.id"
        type="button"
        class="absolute -top-2 -right-2 p-0.5 rounded bg-[#B91C1C] text-white hover:bg-[#991B1B]"
        aria-label="Delete field"
        @click="deleteSelected"
      >
        <Trash2 class="h-3 w-3" />
      </button>
    </div>
  </div>
</template>
