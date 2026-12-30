<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'

/** Draw a signature; gives it as a PNG, or null once cleared. */
const emit = defineEmits<{ change: [file: File | null] }>()
const { t } = useI18n()

const canvas = useTemplateRef<HTMLCanvasElement>('canvas')
const drawing = ref(false)

const context = () => canvas.value?.getContext('2d') ?? null

/** Ink on paper, whatever the app's theme: these are the picture's own colours. */
function paper() {
  const c = context()
  if (!c || !canvas.value) return
  c.fillStyle = 'white'
  c.fillRect(0, 0, canvas.value.width, canvas.value.height)
  c.strokeStyle = 'black'
  c.lineWidth = 2
  c.lineCap = 'round'
}
onMounted(paper)

function point(event: PointerEvent): [number, number] {
  const box = canvas.value!.getBoundingClientRect()
  return [
    (event.clientX - box.left) * (canvas.value!.width / box.width),
    (event.clientY - box.top) * (canvas.value!.height / box.height),
  ]
}
function start(event: PointerEvent) {
  const c = context()
  if (!c) return
  drawing.value = true
  canvas.value!.setPointerCapture(event.pointerId)
  c.beginPath()
  c.moveTo(...point(event))
}
function move(event: PointerEvent) {
  const c = context()
  if (!c || !drawing.value) return
  c.lineTo(...point(event))
  c.stroke()
}
function end() {
  if (!drawing.value) return
  drawing.value = false
  canvas.value?.toBlob((blob) => {
    emit('change', blob ? new File([blob], 'signature.png', { type: 'image/png' }) : null)
  }, 'image/png')
}
function clear() {
  paper()
  emit('change', null)
}
</script>

<template>
  <div class="grid justify-items-start gap-2">
    <canvas
      ref="canvas"
      width="400"
      height="160"
      class="w-full touch-none rounded-sm border border-input"
      role="img"
      :aria-label="t('moves.condition.sign.pad')"
      @pointerdown="start"
      @pointermove="move"
      @pointerup="end"
      @pointercancel="end"
    />
    <Button type="button" variant="outline" size="sm" @click="clear">
      {{ t('moves.condition.sign.clear') }}
    </Button>
  </div>
</template>
