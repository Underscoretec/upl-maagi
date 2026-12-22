<script setup lang="ts">
import { computed, ref } from 'vue'
import { Check } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { FEATURE_ICONS } from '../../create/featureIcons'
import { otherFeatures, propertyFeatureKeys } from '../../create/payload'
import { FEATURE_GROUPS } from '../../create/schema'
import type { ApiProperty } from '../../types'

/**
 * What the property has (the design's "Amenities"), in the form's groups:
 * interior, exterior & building, utilities, plus free-text extras. Only the
 * features it has; a tab per group, "All" first.
 */
const props = defineProps<{ property: ApiProperty }>()

const { t } = useI18n()

type GroupId = keyof typeof FEATURE_GROUPS | 'other'

const groups = computed(() => {
  const has = new Set<string>(propertyFeatureKeys(props.property))
  const known = (Object.entries(FEATURE_GROUPS) as [GroupId, readonly string[]][]).map(
    ([id, keys]) => ({
      id,
      items: keys
        .filter((key) => has.has(key))
        .map((key) => ({
          key,
          label: t(`properties.create.features.items.${key}`),
          icon: FEATURE_ICONS[key as keyof typeof FEATURE_ICONS],
        })),
    }),
  )
  const other = {
    id: 'other' as const,
    items: otherFeatures(props.property).map((feature) => ({
      key: feature,
      label: feature,
      icon: Check,
    })),
  }
  return [...known, other].filter((group) => group.items.length > 0)
})

const tab = ref<'all' | GroupId>('all')
const shown = computed(() =>
  tab.value === 'all' ? groups.value : groups.value.filter((group) => group.id === tab.value),
)

const groupTitle = (id: GroupId) =>
  id === 'other'
    ? t('properties.detail.features.other')
    : t(`properties.create.features.groups.${id}`)
</script>

<template>
  <section
    class="grid gap-4"
    aria-labelledby="property-features-title"
    data-testid="property-features"
  >
    <h2 id="property-features-title" class="text-lg font-semibold">
      {{ t('properties.detail.features.title') }}
    </h2>

    <template v-if="groups.length > 0">
      <Tabs v-model="tab">
        <!-- Scroll sideways only; the underline sits on the bottom border so it is not clipped. -->
        <TabsList
          variant="line"
          class="h-auto! w-full justify-start overflow-x-auto overflow-y-hidden border-b p-0 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
        >
          <TabsTrigger value="all" class="flex-none pb-2 text-xs after:bottom-0!">
            {{ t('common.filter.all') }}
          </TabsTrigger>
          <TabsTrigger
            v-for="group in groups"
            :key="group.id"
            :value="group.id"
            class="flex-none pb-2 text-xs after:bottom-0!"
          >
            {{ groupTitle(group.id) }}
          </TabsTrigger>
        </TabsList>
      </Tabs>

      <div v-for="group in shown" :key="group.id" class="grid gap-3">
        <h3 class="text-base font-semibold">{{ groupTitle(group.id) }}</h3>
        <ul class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
          <li v-for="item in group.items" :key="item.key" class="flex items-center gap-2.5 text-sm">
            <component
              :is="item.icon"
              class="size-4 shrink-0 text-muted-foreground"
              aria-hidden="true"
            />
            {{ item.label }}
          </li>
        </ul>
      </div>
    </template>
    <p v-else class="text-sm text-muted-foreground">{{ t('properties.detail.features.empty') }}</p>
  </section>
</template>
