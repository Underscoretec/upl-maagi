<template>
  <div class="fixed inset-0 z-[60] flex items-center justify-center p-4">
    <div class="absolute inset-0 bg-black/30" @click="$emit('close')"></div>
    <div class="relative w-full max-w-md rounded-lg bg-white p-5 shadow-xl">
      <div class="mb-3 flex items-center justify-between">
        <h3 class="text-sm font-semibold text-gray-900">{{ t('moveEvents.sign.title', { role: roleLabel }) }}</h3>
        <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100" @click="$emit('close')"><XMarkIcon class="h-5 w-5" /></button>
      </div>

      <!-- Method tabs -->
      <div class="mb-3 inline-flex rounded-md border border-gray-200 bg-white p-0.5 text-xs">
        <button v-for="m in methods" :key="m" type="button" class="rounded px-2.5 py-1 font-medium" :class="method === m ? 'bg-primary-600 text-white' : 'text-gray-600'" @click="method = m">{{ t(`moveEvents.sign.method.${m}`) }}</button>
      </div>

      <!-- Signatory name (always) -->
      <label class="mb-2 block">
        <span class="text-xs text-gray-500">{{ t('moveEvents.sign.name') }}</span>
        <input v-model="name" class="mt-0.5 w-full rounded border border-gray-300 px-2 py-1.5 text-sm" :placeholder="t('moveEvents.sign.namePh')" />
      </label>

      <!-- Draw -->
      <div v-if="method === 'drawn'" class="mb-2">
        <canvas ref="pad" width="380" height="140" class="w-full touch-none rounded border border-dashed border-gray-300 bg-gray-50"
          @pointerdown="startDraw" @pointermove="draw" @pointerup="endDraw" @pointerleave="endDraw"></canvas>
        <button type="button" class="mt-1 text-[11px] text-gray-500 hover:underline" @click="clearPad">{{ t('moveEvents.sign.clear') }}</button>
      </div>

      <!-- Upload -->
      <div v-else-if="method === 'uploaded_pdf'" class="mb-2">
        <input type="file" accept="image/*,application/pdf" class="block w-full text-xs text-gray-600 file:mr-2 file:rounded file:border file:border-gray-300 file:bg-white file:px-2 file:py-1 file:text-xs" @change="onFile" />
        <p v-if="uploadName" class="mt-1 text-[11px] text-gray-500">{{ uploadName }}</p>
      </div>

      <p v-if="error" class="mb-2 text-xs text-red-600">{{ error }}</p>

      <div class="flex items-center justify-end gap-2">
        <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy" @click="$emit('close')">{{ t('common.cancel') }}</button>
        <button type="button" class="btn-primary px-3 py-1.5 text-sm" :disabled="busy" @click="confirm">{{ t('moveEvents.sign.confirm') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { moveEventService } from '@/services/moveEventService'
import type { SignatureMethod } from '@/types/moveEvent'

const props = defineProps<{ moveEventId: string; role: 'renter' | 'agency'; defaultName?: string }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'signed', p: { method: SignatureMethod; signatory_name: string; signature_file_id?: string }): void }>()
const { t } = useI18n()

const methods: SignatureMethod[] = ['typed', 'drawn', 'uploaded_pdf']
const method = ref<SignatureMethod>('typed')
const name = ref(props.defaultName || '')
const busy = ref(false)
const error = ref('')

const roleLabel = computed(() => t(`moveEvents.signatureRole.${props.role}`))

// ── drawing pad ───────────────────────────────────────────────────────────────
const pad = ref<HTMLCanvasElement | null>(null)
let drawing = false
let hasInk = false
function ctx(): CanvasRenderingContext2D | null { return pad.value?.getContext('2d') ?? null }
function pos(e: PointerEvent): [number, number] {
  const r = pad.value!.getBoundingClientRect()
  return [(e.clientX - r.left) * (pad.value!.width / r.width), (e.clientY - r.top) * (pad.value!.height / r.height)]
}
function startDraw(e: PointerEvent): void { const c = ctx(); if (!c) return; drawing = true; const [x, y] = pos(e); c.beginPath(); c.moveTo(x, y); c.lineWidth = 2; c.lineCap = 'round'; c.strokeStyle = '#111827' }
function draw(e: PointerEvent): void { if (!drawing) return; const c = ctx(); if (!c) return; const [x, y] = pos(e); c.lineTo(x, y); c.stroke(); hasInk = true }
function endDraw(): void { drawing = false }
function clearPad(): void { const c = ctx(); if (c && pad.value) c.clearRect(0, 0, pad.value.width, pad.value.height); hasInk = false }

// ── upload ────────────────────────────────────────────────────────────────────
const uploadFile = ref<File | null>(null)
const uploadName = ref('')
function onFile(e: Event): void {
  const f = (e.target as HTMLInputElement).files?.[0] || null
  uploadFile.value = f
  uploadName.value = f?.name || ''
}

function canvasToFile(): Promise<File | null> {
  return new Promise((resolve) => {
    if (!pad.value) return resolve(null)
    pad.value.toBlob((blob) => resolve(blob ? new File([blob], 'signature.png', { type: 'image/png' }) : null), 'image/png')
  })
}

async function confirm(): Promise<void> {
  if (busy.value) return
  if (!name.value.trim()) { error.value = t('moveEvents.sign.nameRequired'); return }
  busy.value = true
  error.value = ''
  try {
    let fileID: string | undefined
    if (method.value === 'drawn') {
      if (!hasInk) { error.value = t('moveEvents.sign.drawRequired'); busy.value = false; return }
      const f = await canvasToFile()
      if (f) fileID = await moveEventService.uploadSignature(props.moveEventId, f)
    } else if (method.value === 'uploaded_pdf') {
      if (!uploadFile.value) { error.value = t('moveEvents.sign.fileRequired'); busy.value = false; return }
      fileID = await moveEventService.uploadSignature(props.moveEventId, uploadFile.value)
    }
    emit('signed', { method: method.value, signatory_name: name.value.trim(), signature_file_id: fileID })
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string } }; message?: string }
    error.value = e?.response?.data?.message || e?.message || t('moveEvents.sign.failed')
  } finally {
    busy.value = false
  }
}
</script>
