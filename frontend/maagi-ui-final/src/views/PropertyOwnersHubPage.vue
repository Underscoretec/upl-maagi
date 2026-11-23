<script setup lang="ts">
import { useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { RouterLink, RouterView } from 'vue-router'

const route = useRoute()
const { t } = useTranslation()

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

const tabs = [
  { name: 'property-owners', label: getLabel('features.navigation.propertyOwners', 'Property Owners'), to: { name: 'property-owners' } },
]
</script>

<template>
  <div class="flex flex-col min-h-0">
    <div
      v-if="tabs.length > 1"
      class="border-b border-zinc-200 bg-white px-4 sm:px-6 lg:px-8"
    >
      <nav class="flex gap-6" aria-label="Property owners sections">
        <RouterLink
          v-for="tab in tabs"
          :key="tab.name"
          :to="tab.to"
          class="border-b-2 py-4 text-sm font-medium transition-colors -mb-px"
          :class="route.name === tab.name
            ? 'border-primary text-primary'
            : 'border-transparent text-zinc-500 hover:text-zinc-900 hover:border-zinc-200'"
        >
          {{ tab.label }}
        </RouterLink>
      </nav>
    </div>
    <div class="flex-1 min-h-0">
      <RouterView />
    </div>
  </div>
</template>
