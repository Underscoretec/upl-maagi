<script setup lang="ts">
import { computed } from 'vue'
import { CalendarDays, FileText, Users } from '@lucide/vue'
import { cn } from 'cn'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

import { Button } from '@/components/ui/button'
import { tabsListVariants } from '@/components/ui/tabs'
import { formatNumber } from '@/lib/format'

/** Renters · Leases · Calendar: the Leasing tabs, as in the old app. Each is a page. */
const props = defineProps<{
  /** How many the open tab lists; left out while unknown or filtered. */
  count?: number
}>()

const { t, locale } = useI18n()
const route = useRoute()

const TABS = [
  { key: 'renters', name: 'agency.renters', icon: Users },
  { key: 'leases', name: 'agency.leases', icon: FileText },
  { key: 'calendar', name: 'agency.leasing.calendar', icon: CalendarDays },
] as const

const shown = computed(() =>
  props.count === undefined ? '' : formatNumber(props.count, locale.value),
)
</script>

<template>
  <!-- The pill tabs of Settings, as links: each tab is a page, not a panel. -->
  <nav :aria-label="t('calendar.tabs.label')" class="min-w-0">
    <ul :class="cn(tabsListVariants({ variant: 'pill' }), 'flex max-sm:w-full')">
      <li v-for="tab in TABS" :key="tab.key" class="shrink-0 max-sm:flex-1">
        <!-- 44px high on touch screens. -->
        <Button
          variant="ghost"
          class="min-h-11 w-full gap-1.5 rounded-(--radius-button) border border-transparent px-4 text-foreground/60 hover:bg-transparent hover:text-foreground aria-[current=page]:bg-background aria-[current=page]:text-foreground aria-[current=page]:shadow-sm sm:min-h-9 dark:text-muted-foreground dark:hover:bg-transparent dark:aria-[current=page]:border-input dark:aria-[current=page]:bg-input/30 dark:aria-[current=page]:text-foreground"
          as-child
        >
          <RouterLink
            :to="{ name: tab.name }"
            :aria-current="route.name === tab.name ? 'page' : undefined"
            :data-testid="`leasing-tab-${tab.key}`"
          >
            <component :is="tab.icon" aria-hidden="true" />
            {{ t(`calendar.tabs.${tab.key}`) }}
            <span
              v-if="route.name === tab.name && shown"
              class="rounded-full bg-muted px-1.5 text-xs tabular-nums"
            >
              {{ shown }}
            </span>
          </RouterLink>
        </Button>
      </li>
    </ul>
  </nav>
</template>
