<script setup lang="ts">
import { ref } from 'vue'
import { ArrowLeft, CloudUpload, GripVertical, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from 'cn'
import {
  MAX_PHOTO_BYTES,
  MAX_PHOTOS,
  PHOTO_TYPES,
  releasePreview,
  screenPhotos,
  type PhotoRejection,
  type PickedPhoto,
} from '../photos'

/**
 * Pick up to MAX_PHOTOS photos (drop or browse), reorder them by dragging or
 * with the move button, remove them. The first one is the cover. Nothing is
 * uploaded here: the page sends them once the property exists.
 */
const photos = defineModel<PickedPhoto[]>({ required: true })

const { t } = useI18n()
const input = ref<HTMLInputElement | null>(null)
const dragOver = ref(false)
const dragging = ref<number | null>(null)
const rejected = ref<PhotoRejection[]>([])
let nextId = 0

function add(files: readonly File[]) {
  const result = screenPhotos(files, photos.value.length)
  rejected.value = result.rejected
  photos.value = [
    ...photos.value,
    ...result.accepted.map((file) => ({
      id: `photo-${nextId++}`,
      file,
      url: URL.createObjectURL(file),
    })),
  ]
}

function onBrowse(event: Event) {
  const target = event.target as HTMLInputElement
  add([...(target.files ?? [])])
  target.value = ''
}

function onDrop(event: DragEvent) {
  dragOver.value = false
  if (dragging.value !== null) return
  add([...(event.dataTransfer?.files ?? [])])
}

function remove(index: number) {
  const [gone] = photos.value.splice(index, 1)
  if (gone) releasePreview(gone)
  photos.value = [...photos.value]
}

function move(from: number, to: number) {
  if (to < 0 || to >= photos.value.length || from === to) return
  const next = [...photos.value]
  const [photo] = next.splice(from, 1)
  next.splice(to, 0, photo!)
  photos.value = next
}

function onTileDrop(index: number) {
  if (dragging.value !== null) move(dragging.value, index)
  dragging.value = null
}

const mb = MAX_PHOTO_BYTES / 1024 / 1024
const accept = PHOTO_TYPES.join(',')
</script>

<template>
  <div class="grid gap-4">
    <div
      :class="
        cn(
          'grid justify-items-center gap-2 rounded-xl border border-dashed p-6 text-center transition-colors',
          dragOver && 'border-primary bg-primary/5',
        )
      "
      data-testid="photo-drop"
      @dragover.prevent="dragOver = dragging === null"
      @dragleave="dragOver = false"
      @drop.prevent="onDrop"
    >
      <CloudUpload class="size-5 text-muted-foreground" aria-hidden="true" />
      <p class="text-sm font-medium">{{ t('properties.create.photos.drop') }}</p>
      <p class="text-xs text-muted-foreground">
        {{ t('properties.create.photos.limits', { max: MAX_PHOTOS, mb }) }}
      </p>
      <Button
        type="button"
        size="sm"
        class="mt-1 rounded-full"
        :disabled="photos.length >= MAX_PHOTOS"
        @click="input?.click()"
      >
        {{ t('properties.create.photos.browse') }}
      </Button>
      <input
        ref="input"
        type="file"
        class="sr-only"
        multiple
        :accept="accept"
        tabindex="-1"
        aria-hidden="true"
        data-testid="photo-input"
        @change="onBrowse"
      />
    </div>

    <ul v-if="rejected.length" class="grid gap-1 text-sm text-destructive" role="alert">
      <li v-for="item in rejected" :key="item.name + item.reason">
        {{
          t(`properties.create.photos.rejected.${item.reason}`, {
            name: item.name,
            max: MAX_PHOTOS,
            mb,
          })
        }}
      </li>
    </ul>

    <ol
      v-if="photos.length"
      class="grid grid-cols-3 gap-3 sm:grid-cols-5"
      :aria-label="t('properties.create.photos.listLabel')"
    >
      <li
        v-for="(photo, index) in photos"
        :key="photo.id"
        :class="
          cn(
            'group relative aspect-[4/3] overflow-hidden rounded-lg border bg-muted',
            dragging === index && 'opacity-50',
          )
        "
        draggable="true"
        data-testid="photo"
        @dragstart="dragging = index"
        @dragend="dragging = null"
        @dragover.prevent
        @drop.prevent.stop="onTileDrop(index)"
      >
        <img
          v-if="photo.url"
          :src="photo.url"
          :alt="t('properties.create.photos.alt', { n: index + 1 })"
          class="size-full object-cover"
        />
        <Skeleton v-else class="size-full rounded-none" />
        <span
          v-if="index === 0"
          class="absolute bottom-1 left-1 rounded bg-background/90 px-1.5 py-0.5 text-[11px] font-medium"
        >
          {{ t('properties.create.photos.cover') }}
        </span>
        <span
          class="absolute top-1 left-1 grid size-6 place-items-center rounded bg-background/90 text-muted-foreground"
          aria-hidden="true"
        >
          <GripVertical class="size-3.5" />
        </span>
        <div class="absolute top-1 right-1 flex gap-1">
          <Button
            v-if="index > 0"
            type="button"
            variant="secondary"
            size="icon-xs"
            class="opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
            :aria-label="t('properties.create.photos.moveEarlier', { n: index + 1 })"
            @click="move(index, index - 1)"
          >
            <ArrowLeft />
          </Button>
          <Button
            type="button"
            variant="secondary"
            size="icon-xs"
            :aria-label="t('properties.create.photos.remove', { n: index + 1 })"
            data-testid="photo-remove"
            @click="remove(index)"
          >
            <X />
          </Button>
        </div>
      </li>
    </ol>
  </div>
</template>
