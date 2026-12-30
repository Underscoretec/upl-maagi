<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { CloudUpload, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { MAX_PHOTO_BYTES, MAX_PHOTOS, PHOTO_TYPES } from '../requests/create'

/** Up to five JPEG or PNG photos, chosen or dropped; sent after the request exists. */
const photos = defineModel<File[]>({ required: true })
const props = defineProps<{ disabled?: boolean }>()

const { t } = useI18n()
const input = ref<InstanceType<typeof Input> | null>(null)
const dragging = ref(false)
const refused = ref('')

const urls = new Map<File, string>()
function preview(file: File) {
  let url = urls.get(file)
  if (!url) urls.set(file, (url = URL.createObjectURL(file)))
  return url
}
function forget(file: File) {
  const url = urls.get(file)
  if (url) URL.revokeObjectURL(url)
  urls.delete(file)
}
onBeforeUnmount(() => [...urls.keys()].forEach(forget))

function add(files: ArrayLike<File> | null | undefined) {
  if (props.disabled || !files) return
  const next = [...photos.value]
  refused.value = ''
  for (const file of Array.from(files)) {
    if (!PHOTO_TYPES.includes(file.type)) refused.value = 'type'
    else if (file.size > MAX_PHOTO_BYTES) refused.value = 'size'
    else if (next.length >= MAX_PHOTOS) refused.value = 'count'
    else next.push(file)
  }
  photos.value = next
}
function remove(file: File) {
  forget(file)
  refused.value = ''
  photos.value = photos.value.filter((item) => item !== file)
}
function browse() {
  ;(input.value?.$el as HTMLInputElement | undefined)?.click()
}
function picked(event: Event) {
  const target = event.target as HTMLInputElement
  add(target.files)
  // So choosing the same file again is noticed.
  target.value = ''
}
function drop(event: DragEvent) {
  dragging.value = false
  add(event.dataTransfer?.files)
}
</script>

<template>
  <div class="grid gap-3">
    <div
      class="grid justify-items-center gap-2 rounded-lg border border-dashed p-6 text-center"
      :class="dragging && 'border-primary bg-primary/5'"
      data-testid="create-dropzone"
      @dragover.prevent="dragging = true"
      @dragleave="dragging = false"
      @drop.prevent="drop"
    >
      <CloudUpload class="size-5 text-muted-foreground" aria-hidden="true" />
      <p class="text-table font-medium">{{ t('maintenance.requests.create.drop') }}</p>
      <p class="text-xs text-muted-foreground">{{ t('maintenance.requests.create.photoRules') }}</p>
      <Button type="button" size="sm" shape="pill" :disabled="disabled" @click="browse">
        {{ t('maintenance.requests.create.browse') }}
      </Button>
      <Input
        ref="input"
        type="file"
        class="hidden"
        multiple
        :accept="PHOTO_TYPES.join(',')"
        :aria-label="t('maintenance.requests.create.browse')"
        data-testid="create-photo-input"
        @change="picked"
      />
    </div>
    <p
      v-if="refused"
      class="text-sm text-destructive"
      role="alert"
      data-testid="create-photo-error"
    >
      {{ t(`maintenance.requests.create.photoRefused.${refused}`) }}
    </p>
    <ul v-if="photos.length" class="grid grid-cols-3 gap-2 sm:grid-cols-5">
      <li v-for="file in photos" :key="preview(file)" class="relative" data-testid="create-photo">
        <img
          :src="preview(file)"
          :alt="file.name"
          class="aspect-square w-full rounded-md border object-cover"
        />
        <Button
          type="button"
          variant="secondary"
          size="icon-sm"
          class="absolute top-1 right-1 size-6 rounded-full"
          :disabled="disabled"
          :aria-label="t('maintenance.requests.create.removePhoto', { name: file.name })"
          @click="remove(file)"
        >
          <X />
        </Button>
      </li>
    </ul>
  </div>
</template>
