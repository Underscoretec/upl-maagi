<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import type { Money } from '@/lib/format'
import type { ApiOwner } from '@/features/owners/types'
import type { ApiProperty, ApiUnit } from '../../types'
import type { ApiEngagement } from '../api'
import type { ShownPhoto } from '../usePropertyPhotos'
import EngagementBanner from './EngagementBanner.vue'
import PropertyAbout from './PropertyAbout.vue'
import PropertyFeatureList from './PropertyFeatureList.vue'
import PropertyGallery from './PropertyGallery.vue'
import PropertyKpiRow from './PropertyKpiRow.vue'
import PropertyOwnerCard from './PropertyOwnerCard.vue'
import PropertyStatsStrip from './PropertyStatsStrip.vue'

/**
 * The design's Overview: figures, engagements, owner, characteristics and the
 * description on the left; photos and features on the right (below on phones).
 */
const props = defineProps<{
  property: ApiProperty
  units?: ApiUnit[]
  engagements?: ApiEngagement[]
  owner: ApiOwner | null
  ownerLoading: boolean
  managerName: string | null
  photos: ShownPhoto[]
  /** Undefined while loading, null when not available (see PropertyKpiRow). */
  maintenance?: Money | null
}>()
const emit = defineEmits<{ viewAllPhotos: [] }>()

const { t, te } = useI18n()
const typeLabel = computed(() => {
  const key = `properties.types.${props.property.property_type}`
  return te(key) ? t(key) : props.property.property_type
})
</script>

<template>
  <div class="grid gap-6 lg:grid-cols-[minmax(0,1.9fr)_minmax(0,1fr)] lg:items-start">
    <div class="grid min-w-0 grid-cols-1 gap-4">
      <PropertyKpiRow :property="property" :units="units" :maintenance="maintenance" />
      <EngagementBanner v-if="engagements" :engagements="engagements" />
      <PropertyOwnerCard :owner="owner" :loading="ownerLoading" :manager-name="managerName" />
      <PropertyStatsStrip :property="property" />
      <PropertyAbout :description="property.description" :type-label="typeLabel" />
    </div>

    <div class="grid min-w-0 grid-cols-1 gap-6">
      <PropertyGallery :photos="photos" :title="property.title" @view-all="emit('viewAllPhotos')" />
      <PropertyFeatureList :property="property" />
    </div>
  </div>
</template>
