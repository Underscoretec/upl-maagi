<script setup lang="ts">
import { computed } from 'vue'
import { ClipboardCheck, Clock, Plus, TriangleAlert, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import ComingSoonButton from '@/components/ComingSoonButton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatNumber } from '@/lib/format'

/**
 * The quick actions bar: the old dashboard's four shortcuts with their counts,
 * and create at the right end. The list has no "overdue" filter and there is no contractors
 * page, so those two are coming soon.
 */
const props = defineProps<{
  emergency?: number
  overdue?: number
  pendingApproval?: number | null
}>()

const { t, locale } = useI18n()

const requests = (query: Record<string, string>): RouteLocationRaw => ({
  name: 'agency.maintenanceRequests',
  query,
})

const actions = computed(() => [
  {
    id: 'emergencies',
    icon: TriangleAlert,
    count: props.emergency,
    badge: 'tag-danger' as const,
    to: requests({ priority: 'emergency' }),
  },
  {
    id: 'overdue',
    icon: Clock,
    count: props.overdue,
    badge: 'tag-warning' as const,
    to: undefined,
  },
  {
    id: 'approvals',
    icon: ClipboardCheck,
    count: props.pendingApproval,
    badge: 'tag-info' as const,
    to: requests({ status: 'submitted,reviewing,assessing' }),
  },
  {
    id: 'contractors',
    icon: Users,
    count: undefined,
    badge: 'tag-info' as const,
    to: undefined,
  },
])
</script>

<template>
  <section
    class="flex flex-wrap items-center gap-2 rounded-xl border bg-card p-3"
    aria-labelledby="maintenance-quick-title"
    data-testid="maintenance-quick-actions"
  >
    <h2
      id="maintenance-quick-title"
      class="w-full px-1 text-[10px] font-medium tracking-wide text-muted-foreground uppercase @3xl:w-auto @3xl:pr-2"
    >
      {{ t('maintenance.quickActions.title') }}
    </h2>
    <span
      v-for="action in actions"
      :key="action.id"
      class="inline-flex max-w-full"
      :data-testid="`maintenance-action-${action.id}`"
    >
      <Button v-if="action.to" variant="outline" shape="pill" size="sm" as-child>
        <RouterLink :to="action.to">
          <component :is="action.icon" class="text-muted-foreground" aria-hidden="true" />
          {{ t(`maintenance.quickActions.${action.id}`) }}
          <Badge v-if="action.count" :variant="action.badge">
            {{ formatNumber(action.count, locale) }}
          </Badge>
        </RouterLink>
      </Button>
      <ComingSoonButton v-else>
        <component :is="action.icon" aria-hidden="true" />
        {{ t(`maintenance.quickActions.${action.id}`) }}
        <Badge v-if="action.count" :variant="action.badge">
          {{ formatNumber(action.count, locale) }}
        </Badge>
      </ComingSoonButton>
    </span>
    <Button class="ml-auto" shape="pill" size="sm" as-child>
      <RouterLink :to="{ name: 'agency.maintenanceRequests.new' }" data-testid="maintenance-create">
        <Plus aria-hidden="true" />{{ t('maintenance.create') }}
      </RouterLink>
    </Button>
  </section>
</template>
