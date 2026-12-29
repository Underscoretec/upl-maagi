<script setup lang="ts">
/**
 * Generic "pick or drop a document" zone. It only collects files (drag & drop, click, Enter/Space)
 * and validates them against `accept` and `maxSizeMb`; it never uploads. Uploading is up to the
 * caller (see `@/services/fileUploadService` and `@/composables/useUploadQueue`).
 *
 * Attributes such as `data-testid` land on the zone; `inputTestId` lands on the inner file input.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpTrayIcon } from '@heroicons/vue/24/outline'
import { filterFilesByAccept } from './fileDropAccept'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  accept?: string
  multiple?: boolean
  /** Largest file accepted, in megabytes. Larger files are rejected with a message. */
  maxSizeMb?: number
  disabled?: boolean
  /** One-line variant, for a form field. */
  compact?: boolean
  /** Main text; defaults to a generic prompt. */
  label?: string
  /** Hint under the label (full variant) or beside it (compact). */
  hint?: string
  /** Accessible name of the zone and of the input. */
  ariaLabel?: string
  /** Name of the file currently chosen (compact variant shows it instead of the prompt). */
  fileName?: string
  inputTestId?: string
}>(), {
  accept: '',
  multiple: false,
  maxSizeMb: 0,
  disabled: false,
  compact: false,
  label: '',
  hint: '',
  ariaLabel: '',
  fileName: '',
  inputTestId: '',
})

const emit = defineEmits<{
  (e: 'files', files: File[]): void
  (e: 'rejected', reasons: { file: File; reason: 'type' | 'size' }[]): void
}>()

const { t } = useI18n()
const input = ref<HTMLInputElement | null>(null)
const dragging = ref(false)
const error = ref('')

const name = computed(() => props.ariaLabel || props.label || t('common.fileDrop.label'))
const prompt = computed(() => props.label || (props.multiple ? t('common.fileDrop.labelMany') : t('common.fileDrop.label')))

function open(): void {
  if (!props.disabled) input.value?.click()
}

function onKey(e: KeyboardEvent): void {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    open()
  }
}

function handle(list: File[]): void {
  error.value = ''
  if (props.disabled || list.length === 0) return
  const rejected: { file: File; reason: 'type' | 'size' }[] = []
  let ok = filterFilesByAccept(list, props.accept)
  for (const f of list) if (!ok.includes(f)) rejected.push({ file: f, reason: 'type' })
  if (props.maxSizeMb > 0) {
    const limit = props.maxSizeMb * 1024 * 1024
    for (const f of ok.filter((x) => x.size > limit)) rejected.push({ file: f, reason: 'size' })
    ok = ok.filter((x) => x.size <= limit)
  }
  if (rejected.length > 0) {
    const first = rejected[0]
    error.value = first.reason === 'size'
      ? t('common.fileDrop.tooLarge', { name: first.file.name, max: props.maxSizeMb })
      : t('common.fileDrop.wrongType', { name: first.file.name })
    emit('rejected', rejected)
  }
  if (!props.multiple) ok = ok.slice(0, 1)
  if (ok.length > 0) emit('files', ok)
}

function onChange(e: Event): void {
  const el = e.target as HTMLInputElement
  const list = Array.from(el.files ?? [])
  el.value = '' // lets the same file be chosen again
  handle(list)
}

function onDrop(e: DragEvent): void {
  dragging.value = false
  handle(Array.from(e.dataTransfer?.files ?? []))
}
</script>

<template>
  <div>
    <div
      v-bind="$attrs"
      role="button"
      :tabindex="disabled ? -1 : 0"
      :aria-label="name"
      :aria-disabled="disabled || undefined"
      class="border-line text-secondary-700 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2"
      :class="[
        compact
          ? 'flex min-h-control flex-wrap items-center gap-2 rounded-md border border-dashed bg-white px-3 py-1.5 text-sm'
          : 'flex flex-col items-center gap-2 rounded-lg border-2 border-dashed px-4 py-6 text-center',
        dragging ? 'border-primary-500 bg-primary-50' : 'bg-white',
        disabled ? 'cursor-not-allowed opacity-60' : 'cursor-pointer hover:border-primary-400',
      ]"
      @click="open"
      @keydown="onKey"
      @dragover.prevent="!disabled && (dragging = true)"
      @dragleave.prevent="dragging = false"
      @drop.prevent="onDrop"
    >
      <ArrowUpTrayIcon :class="compact ? 'h-4 w-4 shrink-0 text-secondary-400' : 'h-7 w-7 text-secondary-400'" aria-hidden="true" />
      <template v-if="compact">
        <span class="min-w-0 truncate font-medium text-ink">{{ fileName || prompt }}</span>
        <span v-if="hint && !fileName" class="text-xs text-secondary-500">{{ hint }}</span>
      </template>
      <template v-else>
        <p class="text-sm font-medium text-ink">{{ prompt }}</p>
        <p v-if="hint" class="max-w-xl text-xs text-secondary-600">{{ hint }}</p>
        <slot />
      </template>
      <input
        ref="input"
        type="file"
        class="sr-only"
        tabindex="-1"
        :accept="accept || undefined"
        :multiple="multiple"
        :disabled="disabled"
        :aria-label="name"
        :data-testid="inputTestId || undefined"
        @click.stop
        @change="onChange"
      />
    </div>
    <p v-if="error" class="mt-1 text-xs text-danger-700" role="alert" data-testid="file-drop-error">{{ error }}</p>
  </div>
</template>
