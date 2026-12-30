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

const same = (a: File, b: File) =>
  a.name === b.name && a.size === b.size && a.lastModified === b.lastModified
function add(files: ArrayLike<File> | null | undefined) {
  if (props.disabled || !files) return
  const next = [...photos.value]
  refused.value = ''
  for (const file of Array.from(files)) {
    if (!PHOTO_TYPES.includes(file.type)) refused.value = 'type'
    else if (!file.size) refused.value = 'empty'
    else if (next.some((other) => same(other, file))) refused.value = 'duplicate'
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
/** Moving over the box's own text is not leaving it. */
function leave(event: DragEvent) {
  const box = event.currentTarget as HTMLElement
  if (!box.contains(event.relatedTarget as Node | null)) dragging.value = false
}
function drop(event: DragEvent) {
  dragging.value = false
  add(event.dataTransfer?.files)
}
</script>

<template>
  <div class="flex flex-1 flex-col gap-2">
    <ul v-if="photos.length" class="grid grid-cols-5 gap-2">
      <li v-for="file in photos" :key="preview(file)" class="relative" data-testid="create-photo">
        <img
          :src="preview(file)"
          :alt="file.name"
          class="h-16 w-full rounded-md border object-cover short:h-11"
        />
        <Button
          type="button"
          variant="secondary"
          size="icon-sm"
          class="absolute top-0.5 right-0.5 size-5 rounded-full"
          :disabled="disabled"
          :aria-label="t('maintenance.requests.create.removePhoto', { name: file.name })"
          @click="remove(file)"
        >
          <X />
        </Button>
      </li>
    </ul>
    <div
      class="grid flex-1 content-center justify-items-center gap-1 rounded-lg border border-dashed p-2 text-center"
      :class="[
        dragging && 'border-primary bg-primary/5',
        // With previews above it, a short screen has no room for the stacked design.
        photos.length
          ? 'short:flex short:items-center short:gap-2 short:text-left'
          : 'short:gap-0.5 short:py-1',
      ]"
      data-testid="create-dropzone"
      @dragover.prevent="dragging = true"
      @dragleave="leave"
      @drop.prevent="drop"
    >
      <span
        class="grid size-8 place-content-center rounded-full bg-muted short:size-7"
        :class="{ 'short:hidden': photos.length }"
        aria-hidden="true"
      >
        <CloudUpload class="size-4 text-muted-foreground" />
      </span>
      <div class="grid gap-0.5" :class="{ 'short:min-w-0 short:flex-1': photos.length }">
        <p class="text-xs font-medium">{{ t('maintenance.requests.create.drop') }}</p>
        <p class="text-xs text-muted-foreground">
          {{ t('maintenance.requests.create.photoRules') }}
        </p>
      </div>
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
      class="text-xs text-destructive"
      role="alert"
      data-testid="create-photo-error"
    >
      {{ t(`maintenance.requests.create.photoRefused.${refused}`) }}
    </p>
  </div>
</template>
