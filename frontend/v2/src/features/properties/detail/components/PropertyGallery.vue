<script setup lang="ts">
import { computed, ref } from 'vue'
import { ImageOff } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Skeleton } from '@/components/ui/skeleton'
import type { ShownPhoto } from '../usePropertyPhotos'

/**
 * One large photo (the cover first) and four thumbnails to switch it; the
 * fifth tile, "View All" over the next photo, opens every photo.
 */
const props = defineProps<{ photos: ShownPhoto[]; title: string }>()
const emit = defineEmits<{ viewAll: [] }>()

const { t } = useI18n()

/** Thumbnails beside "View All". */
const THUMBS = 4

const selected = ref(0)
const main = computed(() => props.photos[selected.value] ?? props.photos[0])
const thumbs = computed(() => props.photos.slice(0, THUMBS))
/** Behind "View All": the next photo, or the last one when there are few. */
const behind = computed(() => props.photos[THUMBS] ?? props.photos[props.photos.length - 1])
</script>

<template>
  <section
    class="grid gap-2.5"
    :aria-label="t('properties.detail.gallery.label')"
    data-testid="property-gallery"
  >
    <template v-if="main">
      <div class="aspect-[3/2] overflow-hidden rounded-xl bg-muted">
        <img
          v-if="main.fullUrl || main.url"
          :src="main.fullUrl || main.url"
          :alt="
            t('properties.detail.gallery.photo', {
              name: title,
              n: selected + 1,
              total: photos.length,
            })
          "
          width="660"
          height="440"
          class="size-full object-cover"
        />
        <Skeleton v-else class="size-full rounded-none" />
      </div>

      <ul class="grid grid-cols-5 gap-2.5">
        <li v-for="(photo, index) in thumbs" :key="photo.id">
          <button
            type="button"
            class="block aspect-square w-full overflow-hidden rounded-lg bg-muted ring-offset-2 ring-offset-background focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            :class="index === selected && 'ring-2 ring-primary'"
            :aria-label="
              t('properties.detail.gallery.show', { n: index + 1, total: photos.length })
            "
            :aria-pressed="index === selected"
            @click="selected = index"
          >
            <img
              v-if="photo.url"
              :src="photo.url"
              alt=""
              width="96"
              height="96"
              loading="lazy"
              class="size-full object-cover"
            />
          </button>
        </li>
        <li :class="thumbs.length < THUMBS && 'col-start-5'">
          <button
            type="button"
            class="relative flex aspect-square w-full items-center justify-center overflow-hidden rounded-lg bg-muted text-center text-sm leading-tight font-medium text-white focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            data-testid="gallery-view-all"
            @click="emit('viewAll')"
          >
            <img
              v-if="behind?.url"
              :src="behind.url"
              alt=""
              width="96"
              height="96"
              loading="lazy"
              class="absolute inset-0 size-full object-cover"
            />
            <!-- A dark scrim over a photo, the same in both themes (like the dialog overlay). -->
            <span class="absolute inset-0 bg-black/55" aria-hidden="true" />
            <span class="relative">{{ t('properties.detail.gallery.viewAll') }}</span>
          </button>
        </li>
      </ul>
    </template>

    <div
      v-else
      class="flex h-48 flex-col items-center justify-center gap-2 rounded-xl border border-dashed text-sm text-muted-foreground"
    >
      <ImageOff class="size-6" aria-hidden="true" />
      {{ t('properties.detail.gallery.empty') }}
    </div>
  </section>
</template>
