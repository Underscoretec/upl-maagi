<script setup lang="ts">
import { ref } from 'vue'
import { Upload, X, FileText } from 'lucide-vue-next'

const emit = defineEmits<{
  uploaded: [payload: { buffer: ArrayBuffer; name: string }]
  clear: []
}>()

const inputRef = ref<HTMLInputElement | null>(null)
const fileName = ref('')
const isDragging = ref(false)

const MAX_SIZE_MB = 20
const MAX_SIZE_BYTES = MAX_SIZE_MB * 1024 * 1024

function handleFile(file: File | null) {
  if (!file) return
  if (file.type !== 'application/pdf') {
    return
  }
  if (file.size > MAX_SIZE_BYTES) {
    return
  }
  const reader = new FileReader()
  reader.onload = () => {
    const buffer = reader.result as ArrayBuffer
    fileName.value = file.name
    emit('uploaded', { buffer, name: file.name })
  }
  reader.readAsArrayBuffer(file)
}

function onInputChange(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  handleFile(file ?? null)
  input.value = ''
}

function onDrop(e: DragEvent) {
  isDragging.value = false
  e.preventDefault()
  const file = e.dataTransfer?.files?.[0]
  handleFile(file ?? null)
}

function onDragOver(e: DragEvent) {
  e.preventDefault()
  isDragging.value = true
}

function onDragLeave() {
  isDragging.value = false
}

function clear() {
  fileName.value = ''
  if (inputRef.value) inputRef.value.value = ''
  emit('clear')
}

function triggerInput() {
  inputRef.value?.click()
}
</script>

<template>
  <div class="space-y-2">
    <input
      ref="inputRef"
      type="file"
      accept="application/pdf"
      class="hidden"
      @change="onInputChange"
    />
    <div
      v-if="!fileName"
      class="flex flex-col items-center justify-center rounded-xl border-2 border-dashed border-[#E2E8F0] bg-[#F8FAFC] p-8 transition-colors"
      :class="{ 'border-primary bg-[#F0FDFA]': isDragging }"
      @drop="onDrop"
      @dragover="onDragOver"
      @dragleave="onDragLeave"
    >
      <Upload class="h-10 w-10 text-[#94A3B8] mb-3" />
      <p class="text-sm font-medium text-[#475569] mb-1">
        Drop your PDF here or click to browse
      </p>
      <p class="text-xs text-[#64748B] mb-4">
        Max {{ MAX_SIZE_MB }} MB. Multi-page PDFs supported.
      </p>
      <button
        type="button"
        class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary/90"
        @click="triggerInput"
      >
        Choose PDF
      </button>
    </div>
    <div
      v-else
      class="flex items-center justify-between rounded-lg border border-[#E2E8F0] bg-white px-4 py-3"
    >
      <div class="flex items-center gap-3">
        <FileText class="h-8 w-8 text-[#B91C1C]" />
        <span class="text-sm font-medium text-[#0F172A] truncate max-w-[240px]">{{ fileName }}</span>
      </div>
      <button
        type="button"
        class="p-1.5 rounded hover:bg-[#F1F5F9] text-[#64748B] hover:text-[#0F172A]"
        aria-label="Remove PDF"
        @click="clear"
      >
        <X class="h-4 w-4" />
      </button>
    </div>
  </div>
</template>
