<script setup lang="ts">
import { ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Carousel,
  CarouselContent,
  CarouselItem,
  CarouselNext,
  CarouselPrevious,
  type CarouselApi,
} from '@/components/ui/carousel'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import type { ShownPhoto } from '../usePropertyPhotos'

/**
 * Every photo of the property, from the gallery's "View All": one at a time,
 * slid with the arrows, the arrow keys or a swipe, going round from the last
 * to the first (as the old app's viewer did). Adding, removing and the cover
 * are managed in the edit form.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  photos: ShownPhoto[]
  propertyId: string
  title: string
  canEdit: boolean
}>()

const { t } = useI18n()

const current = ref(0)
function track(api: CarouselApi) {
  if (!api) return
  current.value = api.selectedScrollSnap()
  api.on('select', () => (current.value = api.selectedScrollSnap()))
}
watch(open, (isOpen) => {
  if (isOpen) current.value = 0
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-4xl" data-testid="property-photos">
      <DialogHeader>
        <DialogTitle>{{ t('properties.detail.photos.title', { name: title }) }}</DialogTitle>
        <DialogDescription data-testid="property-photos-position">
          {{
            props.photos.length > 1
              ? t('properties.detail.photos.position', {
                  n: current + 1,
                  total: props.photos.length,
                })
              : t('properties.detail.photos.count', props.photos.length)
          }}
        </DialogDescription>
      </DialogHeader>

      <Carousel
        :opts="{ loop: true }"
        class="rounded-lg focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        :aria-label="t('properties.detail.photos.title', { name: title })"
        @init-api="track"
      >
        <CarouselContent>
          <CarouselItem v-for="(photo, index) in photos" :key="photo.id" data-testid="photo-slide">
            <div class="relative aspect-[3/2] overflow-hidden rounded-lg bg-muted">
              <img
                v-if="photo.fullUrl || photo.url"
                :src="photo.fullUrl || photo.url"
                :alt="
                  t('properties.detail.gallery.photo', {
                    name: title,
                    n: index + 1,
                    total: photos.length,
                  })
                "
                width="840"
                height="560"
                class="size-full object-contain"
              />
              <Skeleton v-else class="size-full rounded-none" />
              <Badge v-if="photo.isPrimary" class="absolute top-3 left-3">
                {{ t('properties.detail.photos.cover') }}
              </Badge>
            </div>
          </CarouselItem>
        </CarouselContent>
        <template v-if="photos.length > 1">
          <CarouselPrevious class="left-3 bg-background/90" data-testid="photo-previous">
            <ChevronLeft aria-hidden="true" />
            <span class="sr-only">{{ t('properties.detail.photos.previous') }}</span>
          </CarouselPrevious>
          <CarouselNext class="right-3 bg-background/90" data-testid="photo-next">
            <ChevronRight aria-hidden="true" />
            <span class="sr-only">{{ t('properties.detail.photos.next') }}</span>
          </CarouselNext>
        </template>
      </Carousel>

      <DialogFooter v-if="canEdit">
        <Button variant="outline" as-child>
          <RouterLink :to="{ name: 'agency.properties.edit', params: { id: propertyId } }">
            <Pencil />
            {{ t('properties.detail.photos.manage') }}
          </RouterLink>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
