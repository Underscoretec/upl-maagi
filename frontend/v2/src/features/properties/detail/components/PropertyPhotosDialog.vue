<script setup lang="ts">
import { Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import type { ShownPhoto } from '../usePropertyPhotos'

/**
 * Every photo of the property, from the gallery's "View All". Adding,
 * removing and the cover are managed in the edit form.
 */
const open = defineModel<boolean>('open', { required: true })
defineProps<{ photos: ShownPhoto[]; propertyId: string; title: string; canEdit: boolean }>()

const { t } = useI18n()
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-4xl" data-testid="property-photos">
      <DialogHeader>
        <DialogTitle>{{ t('properties.detail.photos.title', { name: title }) }}</DialogTitle>
        <DialogDescription>
          {{ t('properties.detail.photos.count', photos.length) }}
        </DialogDescription>
      </DialogHeader>

      <ul class="grid grid-cols-2 gap-3 sm:grid-cols-3">
        <li
          v-for="(photo, index) in photos"
          :key="photo.id"
          class="relative aspect-[3/2] overflow-hidden rounded-lg bg-muted"
        >
          <img
            v-if="photo.url"
            :src="photo.fullUrl || photo.url"
            :alt="
              t('properties.detail.gallery.photo', {
                name: title,
                n: index + 1,
                total: photos.length,
              })
            "
            width="360"
            height="240"
            loading="lazy"
            class="size-full object-cover"
          />
          <Skeleton v-else class="size-full rounded-none" />
          <Badge v-if="photo.isPrimary" class="absolute top-2 left-2">
            {{ t('properties.detail.photos.cover') }}
          </Badge>
        </li>
      </ul>

      <Button v-if="canEdit" variant="outline" class="w-fit rounded-full" as-child>
        <RouterLink :to="{ name: 'agency.properties.edit', params: { id: propertyId } }">
          <Pencil />
          {{ t('properties.detail.photos.manage') }}
        </RouterLink>
      </Button>
    </DialogContent>
  </Dialog>
</template>
