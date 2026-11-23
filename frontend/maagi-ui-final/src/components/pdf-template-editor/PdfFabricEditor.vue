<script setup lang="ts">
/**
 * Canvas-based PDF field editor using Fabric.js.
 * Renders the current PDF page as background and field rectangles as Fabric objects
 * so users can drag, resize, and select with native canvas controls.
 */
import { ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
import type { PdfFieldDef } from '@/types/pdfTemplate'

const RENDER_SCALE = 2
const FIELD_ID_KEY = 'dataFieldId'

const props = withDefaults(
  defineProps<{
    pdfBuffer: ArrayBuffer | null
    pageNumber: number
    pageWidth: number
    pageHeight: number
    fields: PdfFieldDef[]
    selectedFieldId: string | null
  }>(),
  { selectedFieldId: null }
)

const emit = defineEmits<{
  'update:fields': [fields: PdfFieldDef[]]
  'update:selectedFieldId': [id: string | null]
  deleteField: [id: string]
}>()

const canvasEl = ref<HTMLCanvasElement | null>(null)
let fabricCanvas: import('fabric').Canvas | null = null
let backgroundImageObj: import('fabric').FabricImage | null = null
let keydownHandler: ((e: KeyboardEvent) => void) | null = null

function percentToPixel(f: PdfFieldDef) {
  const left = (f.x / 100) * props.pageWidth
  const top = (f.y / 100) * props.pageHeight
  const width = (f.width / 100) * props.pageWidth
  const height = (f.height / 100) * props.pageHeight
  return { left, top, width, height }
}

function pixelToPercent(left: number, top: number, width: number, height: number) {
  return {
    x: (left / props.pageWidth) * 100,
    y: (top / props.pageHeight) * 100,
    width: (width / props.pageWidth) * 100,
    height: (height / props.pageHeight) * 100,
  }
}

async function renderPdfPageToDataUrl(buffer: ArrayBuffer, pageNum: number): Promise<string> {
  const { getDocument } = await import('pdfjs-dist')
  const doc = await getDocument({ data: buffer }).promise
  const page = await doc.getPage(pageNum)
  const viewport = page.getViewport({ scale: RENDER_SCALE })
  const w = Math.round(viewport.width)
  const h = Math.round(viewport.height)
  const canvas = document.createElement('canvas')
  canvas.width = w
  canvas.height = h
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Canvas 2d not available')
  const renderTask = page.render({
    canvasContext: ctx,
    viewport,
  })
  await (renderTask as { promise: Promise<void> }).promise
  return canvas.toDataURL('image/png')
}

let fabricModule: typeof import('fabric') | null = null

function syncFieldsToCanvas() {
  if (!fabricCanvas || props.pageWidth <= 0 || props.pageHeight <= 0 || !fabricModule) return
  const { Rect } = fabricModule
  const canvas = fabricCanvas

  // Remove existing field objects (keep background)
  const toRemove = canvas.getObjects().filter((obj: any) => obj[FIELD_ID_KEY])
  toRemove.forEach((obj: any) => canvas.remove(obj))

  props.fields.forEach((f) => {
    const { left, top, width, height } = percentToPixel(f)
    const rect = new Rect({
      left,
      top,
      width: Math.max(20, width),
      height: Math.max(14, height),
      fill: 'rgba(255,255,255,0.9)',
      stroke: '#94A3B8',
      strokeWidth: 2,
      selectable: true,
      hasControls: true,
      hasBorders: true,
      lockRotation: true,
      evented: true,
    }) as any
    rect[FIELD_ID_KEY] = f.id
    rect.set('data', { fieldId: f.id })
    canvas.add(rect)
  })

  canvas.renderAll()
}

function emitFieldUpdate(obj: any) {
  const id = obj[FIELD_ID_KEY] ?? obj.get?.('data')?.fieldId
  if (!id) return
  const left = obj.left ?? 0
  const top = obj.top ?? 0
  const w = (obj.width ?? 50) * (obj.scaleX ?? 1)
  const h = (obj.height ?? 20) * (obj.scaleY ?? 1)
  const { x, y, width, height } = pixelToPercent(left, top, w, h)
  const next = props.fields.map((f) =>
    f.id === id ? { ...f, x, y, width, height } : f
  )
  emit('update:fields', next)
}

async function initCanvas() {
  if (!canvasEl.value || props.pageWidth <= 0 || props.pageHeight <= 0) return
  fabricModule = await import('fabric')
  const { Canvas, Rect, FabricImage } = fabricModule

  fabricCanvas = new Canvas(canvasEl.value, {
    width: props.pageWidth,
    height: props.pageHeight,
    selection: true,
  })

  if (props.pdfBuffer) {
    try {
      const dataUrl = await renderPdfPageToDataUrl(props.pdfBuffer, props.pageNumber)
      backgroundImageObj = await FabricImage.fromURL(dataUrl)
      if (backgroundImageObj && fabricCanvas) {
        const img = backgroundImageObj as any
        img.set({
          scaleX: props.pageWidth / (img.width ?? 1),
          scaleY: props.pageHeight / (img.height ?? 1),
          selectable: false,
          evented: false,
        })
        fabricCanvas.backgroundImage = img
      }
    } catch (e) {
      console.warn('PDF background load failed', e)
    }
  }

  syncFieldsToCanvas()

  fabricCanvas.on('object:modified', (e: any) => {
    if (e.target) emitFieldUpdate(e.target)
  })

  fabricCanvas.on('selection:created', (e: any) => {
    const obj = e.selected?.[0] ?? e.target
    if (obj) {
      const id = obj[FIELD_ID_KEY] ?? obj.get?.('data')?.fieldId
      if (id) emit('update:selectedFieldId', id)
    }
  })

  fabricCanvas.on('selection:updated', (e: any) => {
    const obj = e.selected?.[0] ?? e.target
    if (obj) {
      const id = obj[FIELD_ID_KEY] ?? obj.get?.('data')?.fieldId
      if (id) emit('update:selectedFieldId', id)
    }
  })

  fabricCanvas.on('selection:cleared', () => {
    emit('update:selectedFieldId', null)
  })

  keydownHandler = (e: KeyboardEvent) => {
    if (!fabricCanvas) return
    const active = fabricCanvas.getActiveObject()
    if ((e.key === 'Delete' || e.key === 'Backspace') && active) {
      e.preventDefault()
      const id = (active as any)[FIELD_ID_KEY] ?? (active as any).get?.('data')?.fieldId
      if (id) {
        fabricCanvas.remove(active)
        fabricCanvas.discardActiveObject()
        fabricCanvas.renderAll()
        emit('deleteField', id)
        emit('update:selectedFieldId', null)
      }
    }
  }
  window.addEventListener('keydown', keydownHandler)
}

function disposeCanvas() {
  if (keydownHandler) {
    window.removeEventListener('keydown', keydownHandler)
    keydownHandler = null
  }
  if (fabricCanvas) {
    fabricCanvas.dispose()
    fabricCanvas = null
  }
  backgroundImageObj = null
}

onMounted(() => {
  nextTick(() => initCanvas())
})

onUnmounted(() => {
  disposeCanvas()
})

watch(
  () => [props.pageWidth, props.pageHeight, props.pageNumber, props.pdfBuffer],
  () => {
    disposeCanvas()
    nextTick(() => initCanvas())
  }
)

watch(
  () => props.fields,
  () => {
    if (fabricCanvas) syncFieldsToCanvas()
  },
  { deep: true }
)

watch(
  () => props.selectedFieldId,
  (id) => {
    if (!fabricCanvas) return
    const objs = fabricCanvas.getObjects().filter((o: any) => (o[FIELD_ID_KEY] ?? o.get?.('data')?.fieldId) === id)
    const target = objs[0]
    if (target) {
      fabricCanvas.setActiveObject(target)
      fabricCanvas.renderAll()
    } else {
      fabricCanvas.discardActiveObject()
      fabricCanvas.renderAll()
    }
  }
)
</script>

<template>
  <div
    v-if="pageWidth > 0 && pageHeight > 0"
    class="absolute inset-0 flex items-center justify-center"
    :style="{ width: `${pageWidth}px`, height: `${pageHeight}px`, margin: '0 auto' }"
  >
    <canvas ref="canvasEl" :width="pageWidth" :height="pageHeight" class="border border-border shadow-sm" />
  </div>
</template>
