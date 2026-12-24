<script setup lang="ts">
import { computed, shallowRef, useTemplateRef, watch } from 'vue'
import { ImageUp, Trash2, Undo2, Upload } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { LIGHT_PAGE, toHex } from '@/lib/brand'
import { cn } from '@/lib/utils'
import { IMAGE_ACCEPT, readImage, type ImageChange, type ImageName } from './image'

/** One image of the brand: choose or drop a file, see it, replace or remove it. */
const props = defineProps<{
  name: ImageName
  value: ImageChange
  /** The signed link of the saved image; empty when there is none. */
  savedSrc: string
  disabled?: boolean
}>()
const emit = defineEmits<{ change: [value: ImageChange]; broken: []; loaded: [] }>()

const { t } = useI18n()
const input = useTemplateRef<HTMLInputElement>('input')

const src = computed(() => props.value ?? props.savedSrc)
const title = computed(() => t(`settings.brand.images.${props.name}`))
const paper = toHex(LIGHT_PAGE)

const error = shallowRef('')
const reading = shallowRef(false)
const dragging = shallowRef(false)
/** The saved image could not be shown, even after asking for a new link. */
const failed = shallowRef(false)
watch(src, () => (failed.value = false))
// Discarding the form also clears what was refused.
watch(
  () => props.value,
  (value, old) => {
    if (value === null && old !== null && error.value !== 'unreadable') error.value = ''
  },
)

let latest = 0
async function take(file: File | undefined) {
  if (!file || props.disabled) return
  const turn = ++latest
  error.value = ''
  reading.value = true
  const result = await readImage(file)
  // Another file was chosen meanwhile.
  if (turn !== latest) return
  reading.value = false
  if (result.error) error.value = result.error
  else emit('change', result.dataUrl)
}

function onPick(event: Event) {
  const field = event.target as HTMLInputElement
  void take(field.files?.[0])
  // The same file can be chosen again.
  field.value = ''
}

function onDrop(event: DragEvent) {
  dragging.value = false
  void take(event.dataTransfer?.files[0])
}

function onImageError() {
  // A new file with a valid start that is not really an image.
  if (props.value) {
    error.value = 'unreadable'
    emit('change', null)
    return
  }
  failed.value = true
  emit('broken')
}

function remove() {
  error.value = ''
  emit('change', props.savedSrc ? '' : null)
}
</script>

<template>
  <div class="grid content-start gap-2" :data-testid="`brand-${name}`">
    <p :id="`brand-${name}-title`" class="text-sm font-medium">{{ title }}</p>
    <p class="text-sm text-muted-foreground">{{ t(`settings.brand.images.${name}Use`) }}</p>

    <div
      :class="
        cn(
          'flex h-36 items-center justify-center rounded-lg border p-3 transition-colors',
          !src && 'border-dashed bg-muted/40',
          dragging && !disabled && 'border-primary bg-muted',
        )
      "
      :style="src && !failed ? { backgroundColor: paper } : undefined"
      :data-testid="`brand-${name}-drop`"
      @dragover.prevent="dragging = true"
      @dragleave="dragging = false"
      @drop.prevent="onDrop"
    >
      <Spinner v-if="reading" />
      <img
        v-else-if="src && !failed"
        :src="src"
        :alt="title"
        class="max-h-full max-w-full object-contain"
        @error="onImageError"
        @load="emit('loaded')"
      />
      <p v-else class="grid justify-items-center gap-2 text-center text-sm text-muted-foreground">
        <ImageUp class="size-6" aria-hidden="true" />
        {{ failed ? t('settings.brand.images.broken') : t('settings.brand.images.drop') }}
      </p>
    </div>

    <input
      ref="input"
      type="file"
      class="hidden"
      :accept="IMAGE_ACCEPT"
      :disabled="disabled"
      :data-testid="`brand-${name}-file`"
      @change="onPick"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="button"
        variant="outline"
        size="sm"
        :disabled="disabled"
        :aria-describedby="`brand-${name}-title`"
        :data-testid="`brand-${name}-choose`"
        @click="input?.click()"
      >
        <Upload aria-hidden="true" />
        {{ t(src ? 'settings.brand.images.replace' : 'settings.brand.images.choose') }}
      </Button>
      <Button
        v-if="value !== null"
        type="button"
        variant="ghost"
        size="sm"
        :disabled="disabled"
        :aria-describedby="`brand-${name}-title`"
        :data-testid="`brand-${name}-undo`"
        @click="emit('change', null)"
      >
        <Undo2 aria-hidden="true" />{{ t('settings.brand.images.undo') }}
      </Button>
      <Button
        v-else-if="savedSrc"
        type="button"
        variant="ghost"
        size="sm"
        :disabled="disabled"
        :aria-describedby="`brand-${name}-title`"
        :data-testid="`brand-${name}-remove`"
        @click="remove"
      >
        <Trash2 aria-hidden="true" />{{ t('settings.brand.images.remove') }}
      </Button>
    </div>

    <p
      v-if="error"
      role="alert"
      class="text-sm text-destructive"
      :data-testid="`brand-${name}-error`"
    >
      {{ t(`settings.brand.images.errors.${error}`) }}
    </p>
    <p v-else-if="value !== null" class="text-sm text-muted-foreground" aria-live="polite">
      {{ t(value ? 'settings.brand.images.pending' : 'settings.brand.images.removed') }}
    </p>
  </div>
</template>
