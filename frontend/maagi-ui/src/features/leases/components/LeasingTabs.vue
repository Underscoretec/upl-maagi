<!--
  LeasingTabs — the shared sub-navigation for the consolidated Leasing work area.

  Renders directly ABOVE the list/table on each leasing screen (below that
  screen's title + KPIs), matching the consolidation proposal: Renters · Leases ·
  Calendar. The active tab is derived from the current route and shows an optional
  count (e.g. "Renters (604)"). Prospects stays independent (its own sidebar item),
  so it is deliberately not a tab here.
-->
<template>
  <div class="border-b border-gray-200 mb-6">
    <nav class="-mb-px flex gap-6 overflow-x-auto" role="tablist" aria-label="Leasing">
      <router-link
        v-for="tab in tabs"
        :key="tab.key"
        :to="{ name: tab.name }"
        role="tab"
        :aria-selected="isActive(tab)"
        :data-testid="`leasing-tab-${tab.key}`"
        class="group inline-flex items-center gap-2 whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium transition-colors"
        :class="isActive(tab)
          ? 'border-primary-600 text-primary-700'
          : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'"
      >
        <component :is="tab.icon" class="h-5 w-5" aria-hidden="true" />
        {{ t(tab.label) }}
        <span v-if="isActive(tab) && activeCount != null" class="text-gray-400 tabular-nums">
          ({{ activeCount }})
        </span>
      </router-link>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { UsersIcon, DocumentTextIcon, CalendarDaysIcon } from '@heroicons/vue/24/outline'
import type { FunctionalComponent } from 'vue'

interface Props {
  // Count shown next to the currently-active tab (e.g. total renters/leases).
  activeCount?: number | null
}
withDefaults(defineProps<Props>(), { activeCount: null })

const { t } = useI18n()
const route = useRoute()

interface LeasingTab {
  key: string
  name: string
  label: string
  icon: FunctionalComponent
}

const tabs: LeasingTab[] = [
  { key: 'renters', name: 'leasing-renters', label: 'leasing.workspace.tabs.renters', icon: UsersIcon },
  { key: 'leases', name: 'leasing-leases', label: 'leasing.workspace.tabs.leases', icon: DocumentTextIcon },
  { key: 'calendar', name: 'leasing-calendar', label: 'leasing.workspace.tabs.calendar', icon: CalendarDaysIcon }
]

const isActive = (tab: LeasingTab): boolean => route.name === tab.name
</script>
