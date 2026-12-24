<script setup lang="ts">
import { ref, watch } from 'vue'
import { FileText, LoaderCircle, Upload, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'

/**
 * The file of an import: a drop zone that is also the file input's label, then
 * the chosen file with a way to take it back. It only says what was chosen:
 * the dialog checks it.
 */
const props = defineProps<{
  /** Prefix of the element ids and test ids. */
  name: string
  /** What the dialog accepted, or null to show the drop zone. */
  chosen: { name: string; detail: string } | null
  hint: string
  disabled?: boolean
  reading?: boolean
  invalid?: boolean
}>()
const emit = defineEmits<{ choose: [file: File | null]; several: []; remove: [] }>()

const { t } = useI18n()
const dragging = ref(false)
const input = ref<HTMLInputElement | null>(null)

// A removed file must be choosable again: the input forgets it.
watch(
  () => props.chosen,
  (chosen) => {
    if (!chosen && input.value) input.value.value = ''
  },
)

const onPick = (event: Event) =>
  emit('choose', (event.target as HTMLInputElement).files?.[0] ?? null)

function onDragOver(event: DragEvent) {
  if (props.disabled || !event.dataTransfer?.types.includes('Files')) return
  event.preventDefault()
  dragging.value = true
}
function onDragLeave(event: DragEvent) {
  // Moving over a child of the zone also fires "leave": stay highlighted then.
  if (!(event.currentTarget as Node).contains(event.relatedTarget as Node | null)) {
    dragging.value = false
  }
}
function onDrop(event: DragEvent) {
  event.preventDefault()
  dragging.value = false
  if (props.disabled) return
  const files = event.dataTransfer?.files
  if (!files || files.length === 0) return
  if (files.length > 1) emit('several')
  else emit('choose', files[0] ?? null)
}
</script>

<template>
  <div
    v-if="chosen"
    class="flex items-center gap-3 rounded-xl border bg-muted/30 p-3"
    :data-testid="`${name}-chosen`"
  >
    <span
      class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-success/10 text-success"
      aria-hidden="true"
    >
      <FileText class="size-5" />
    </span>
    <div class="grid min-w-0 flex-1 gap-0.5 text-sm">
      <p class="font-medium wrap-break-word" :data-testid="`${name}-filename`">{{ chosen.name }}</p>
      <p class="text-muted-foreground" :data-testid="`${name}-rowcount`">{{ chosen.detail }}</p>
    </div>
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      :disabled="disabled"
      :aria-label="t('imports.preview.removeFile')"
      :data-testid="`${name}-remove`"
      @click="emit('remove')"
    >
      <X aria-hidden="true" />
    </Button>
  </div>

  <label
    v-else
    :for="`${name}-file`"
    class="flex cursor-pointer flex-col items-center gap-2 rounded-xl border-2 border-dashed px-6 py-8 text-center transition-colors focus-within:border-primary focus-within:ring-3 focus-within:ring-ring/50 hover:bg-muted/40 motion-reduce:transition-none"
    :class="[
      dragging && 'border-primary bg-primary/5',
      invalid && !dragging && 'border-destructive/60',
      disabled && 'pointer-events-none opacity-60',
    ]"
    :data-testid="`${name}-dropzone`"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop"
  >
    <span
      class="flex size-11 items-center justify-center rounded-full bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <LoaderCircle v-if="reading" class="size-5 animate-spin" />
      <Upload v-else class="size-5" />
    </span>
    <span class="text-sm font-medium">
      {{ dragging ? t('imports.drop.release') : t('imports.drop.title') }}
    </span>
    <span class="text-sm text-muted-foreground">
      {{ t('imports.drop.or') }}
      <span class="font-medium text-primary underline underline-offset-4">{{
        t('imports.drop.browse')
      }}</span>
    </span>
    <span class="text-xs text-muted-foreground">{{ hint }}</span>
    <input
      :id="`${name}-file`"
      ref="input"
      type="file"
      accept=".csv,text/csv"
      class="sr-only"
      :disabled="disabled"
      :aria-label="t('imports.file')"
      :aria-invalid="!!invalid"
      :data-testid="`${name}-file`"
      @change="onPick"
    />
  </label>

  <p v-if="reading" class="text-sm text-muted-foreground" role="status">
    {{ t('imports.reading') }}
  </p>
</template>
