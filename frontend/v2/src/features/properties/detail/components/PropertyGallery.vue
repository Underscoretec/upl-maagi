<script setup lang="ts">
import { computed, ref } from 'vue'
import { ImageOff } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Skeleton } from '@/components/ui/skeleton'
import type { ShownPhoto } from '../usePropertyPhotos'
import { Empty, EmptyDescription, EmptyMedia } from '@/components/ui/empty'
import { Button } from '@/components/ui/button'

/**
 * One large photo (the cover first) and four thumbnails to switch it; the
 * fifth tile, "View All" over the next photo, opens every photo. With fewer
 * photos the row is centred under the large one.
 */
const props = defineProps<{ photos: ShownPhoto[]; title: string }>()
const emit = defineEmits<{ viewAll: [] }>()

const { t } = useI18n()

/** Thumbnails beside "View All". */
const THUMBS = 4
/** A fifth of the row, less the gaps (gap-2.5 = 0.625rem). */
const TILE = 'w-[calc((100%-2.5rem)/5)] shrink-0'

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

      <!-- Five tiles fill the row; with fewer photos the tiles keep their size and sit centred. -->
      <ul class="flex justify-center gap-2.5">
        <li v-for="(photo, index) in thumbs" :key="photo.id" :class="TILE">
          <Button
            variant="ghost"
            class="block aspect-square h-auto w-full overflow-hidden rounded-lg bg-muted p-0 ring-offset-2 ring-offset-background hover:bg-muted"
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
          </Button>
        </li>
        <li :class="TILE">
          <Button
            variant="ghost"
            class="relative aspect-square h-auto w-full overflow-hidden rounded-lg bg-muted p-0 text-center text-sm leading-tight whitespace-normal text-white hover:bg-muted hover:text-white"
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
          </Button>
        </li>
      </ul>
    </template>

    <Empty v-else class="h-48 border"
      ><EmptyMedia><ImageOff class="size-6" aria-hidden="true" /></EmptyMedia
      ><EmptyDescription>{{ t('properties.detail.gallery.empty') }}</EmptyDescription></Empty
    >
  </section>
</template>
