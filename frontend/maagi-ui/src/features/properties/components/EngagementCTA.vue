<template>
  <div v-if="availableTypes.length > 0 && !dismissed" class="bg-gradient-to-r from-blue-50 to-indigo-50 border-2 border-blue-200 rounded-lg p-6">
    <div class="flex items-start justify-between">
      <div class="flex items-start gap-4">
        <div class="flex-shrink-0 w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center">
          <RocketLaunchIcon v-if="engagements.length === 0" class="h-5 w-5 text-blue-600" />
          <PlusCircleIcon v-else class="h-5 w-5 text-blue-600" />
        </div>
        <div>
          <h4 class="text-lg font-semibold text-blue-900 mb-1">
            {{ engagements.length === 0
              ? t('properties.detail.engagementCTA.title')
              : t('properties.detail.engagementCTA.addMore')
            }}
          </h4>
          <p class="text-sm text-blue-700 mb-4">
            {{ engagements.length === 0
              ? t('properties.detail.engagementCTA.description')
              : t('properties.detail.engagementCTA.addMoreDescription')
            }}
          </p>

          <div class="flex flex-wrap gap-3">
            <router-link
              v-for="engType in availableTypes"
              :key="engType.id"
              :to="{ name: 'engagements-create', query: { propertyId: property.id, type: engType.id } }"
              class="inline-flex items-center gap-2 px-4 py-2 bg-white border border-blue-300 rounded-lg text-sm font-medium text-blue-700 hover:bg-blue-50 hover:border-blue-400 transition-colors shadow-sm"
            >
              <component :is="engType.icon" class="h-4 w-4" />
              {{ t(`engagements.types.${engType.id}`) }}
            </router-link>
          </div>
        </div>
      </div>

      <button
        type="button"
        @click="dismissed = true"
        class="flex-shrink-0 text-blue-400 hover:text-blue-600 p-1"
        :aria-label="t('common.close')"
      >
        <XMarkIcon class="h-5 w-5" />
      </button>
    </div>

    <p class="mt-3 ml-14 text-xs text-blue-500">
      {{ t('properties.detail.engagementCTA.later') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  RocketLaunchIcon,
  PlusCircleIcon,
  HomeIcon,
  TagIcon,
  BuildingLibraryIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import type { Property } from '@/types/property'
import type { Engagement, EngagementType } from '@/types/engagement'

const props = defineProps<{
  property: Property
  engagements: Engagement[]
}>()

const { t } = useI18n()
const dismissed = ref(false)

const allTypes = [
  { id: 'rental' as EngagementType, icon: HomeIcon },
  { id: 'sales' as EngagementType, icon: TagIcon },
  { id: 'tax' as EngagementType, icon: BuildingLibraryIcon },
]

const availableTypes = computed(() => {
  const existingTypes = new Set(props.engagements.map(e => e.engagement_type))
  return allTypes.filter(t => !existingTypes.has(t.id))
})
</script>
