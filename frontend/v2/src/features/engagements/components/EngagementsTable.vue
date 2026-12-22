<script setup lang="ts">
import { computed } from 'vue'
import {
  ArrowUpRight,
  CalendarClock,
  CalendarX2,
  Ellipsis,
  Eye,
  Pause,
  Pencil,
  Play,
  CircleX,
  type LucideIcon,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useRouter } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  allowedActions,
  commissionSummary,
  engagementLocation,
  engagementPeriod,
  engagementReference,
  enumLabel,
  isEditable,
  startsLater,
  statusVariant,
  typeVariant,
  type EngagementActionId,
} from '../display'
import type { ApiEngagement } from '../types'
import { Spinner } from '@/components/ui/spinner'

/** One row per engagement: reference and service, property, owner, period, commission, status. */
defineProps<{
  engagements: ApiEngagement[]
  /** First load: skeleton rows. */
  loading?: boolean
  /** The engagement whose status change is being sent. */
  busyId?: string | null
}>()
const emit = defineEmits<{ action: [engagement: ApiEngagement, action: EngagementActionId] }>()

const { t, te, locale } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()
const router = useRouter()

/**
 * A click anywhere on a row opens the engagement, like the reference link
 * does (the link stays the keyboard way in). Clicks on the row's own links
 * and buttons, and selecting text, do their own thing; Ctrl/Cmd+click opens
 * it in a new tab.
 */
function openRow(event: MouseEvent, e: ApiEngagement) {
  if ((event.target as Element).closest('a, button, input, [role="menuitem"]')) return
  if (window.getSelection()?.toString()) return
  const to = { name: 'agency.engagements.view', params: { id: e.id } }
  if (event.metaKey || event.ctrlKey) window.open(router.resolve(to).href, '_blank', 'noopener')
  else void router.push(to)
}

const COLUMNS = ['engagement', 'property', 'owner', 'period', 'commission', 'status'] as const

const ICONS: Record<EngagementActionId, LucideIcon> = {
  activate: Play,
  unschedule: CalendarX2,
  pause: Pause,
  close: CircleX,
}

/** The menu's status changes; activating a future start schedules it. */
const actionsOf = computed(
  () => (e: ApiEngagement) =>
    allowedActions(e.status).map((id) => ({
      id,
      icon: id === 'activate' && startsLater(e) ? CalendarClock : ICONS[id],
      label: t(`engagements.actions.${id === 'activate' && startsLater(e) ? 'schedule' : id}`),
    })),
)
</script>

<template>
  <div class="overflow-hidden rounded-xl border" data-testid="engagements-table">
    <Table>
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead
            v-for="column in COLUMNS"
            :key="column"
            class="whitespace-nowrap text-muted-foreground first:pl-4"
          >
            {{ t(`engagements.columns.${column}`) }}
          </TableHead>
          <TableHead class="w-24">
            <span class="sr-only">{{ t('engagements.table.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="engagement-row-skeleton">
          <TableCell class="pl-4">
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-24" /><Skeleton class="h-4 w-14" />
            </div>
          </TableCell>
          <TableCell>
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-40" /><Skeleton class="h-3 w-28" />
            </div>
          </TableCell>
          <TableCell v-for="m in 4" :key="m"><Skeleton class="h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-7 w-16" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow
          v-for="e in engagements"
          :key="e.id"
          class="cursor-pointer"
          data-testid="engagement-row"
          @click="openRow($event, e)"
        >
          <TableCell class="pl-4">
            <div class="grid justify-items-start gap-1">
              <RouterLink
                :to="{ name: 'agency.engagements.view', params: { id: e.id } }"
                class="rounded-sm font-mono text-xs font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                {{ engagementReference(e) }}
              </RouterLink>
              <Badge :variant="typeVariant(e.engagement_type)">
                {{ enumLabel(t, te, 'types', e.engagement_type) }}
              </Badge>
            </div>
          </TableCell>
          <TableCell>
            <div class="grid min-w-44 justify-items-start">
              <!-- Another page: secondary, with an arrow, so it is not taken for the row's own link. -->
              <RouterLink
                :to="{ name: 'agency.properties.view', params: { id: e.property_id } }"
                class="inline-flex max-w-60 items-center gap-1 rounded-sm text-muted-foreground hover:text-foreground hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                :title="t('engagements.table.openProperty', { name: e.property_title })"
                data-testid="engagement-property-link"
              >
                <span class="truncate">{{
                  e.property_title || t('engagements.table.untitledProperty')
                }}</span>
                <ArrowUpRight class="size-3.5 shrink-0" aria-hidden="true" />
              </RouterLink>
              <span class="max-w-60 truncate text-xs text-muted-foreground">
                {{ engagementLocation(e) }}
              </span>
            </div>
          </TableCell>
          <TableCell>
            <span class="block max-w-44 truncate" :title="e.owner_name">
              {{ e.owner_name || '—' }}
            </span>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">
            {{ engagementPeriod(e, t, locale) }}
          </TableCell>
          <TableCell class="min-w-44 text-muted-foreground">
            {{ commissionSummary(e, t, locale, agencyCurrency) }}
          </TableCell>
          <TableCell>
            <Badge :variant="statusVariant(e.status)" :data-testid="`engagement-status-${e.id}`">
              {{ enumLabel(t, te, 'statuses', e.status) }}
            </Badge>
          </TableCell>
          <TableCell>
            <div class="flex items-center justify-end gap-1.5 pr-2">
              <Button
                variant="outline"
                size="icon-sm"
                as-child
                :aria-label="
                  t(isEditable(e) ? 'engagements.table.edit' : 'engagements.table.view', {
                    reference: engagementReference(e),
                  })
                "
              >
                <!-- Edit; a closed one can only be looked at. -->
                <RouterLink
                  :to="{
                    name: isEditable(e) ? 'agency.engagements.edit' : 'agency.engagements.view',
                    params: { id: e.id },
                  }"
                  data-testid="edit-engagement"
                >
                  <Pencil v-if="isEditable(e)" />
                  <Eye v-else />
                </RouterLink>
              </Button>
              <DropdownMenu v-if="actionsOf(e).length > 0">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    :disabled="busyId === e.id"
                    :aria-label="
                      t('engagements.table.actionsOf', { reference: engagementReference(e) })
                    "
                    :data-testid="`engagement-actions-${e.id}`"
                  >
                    <Spinner v-if="busyId === e.id" />
                    <Ellipsis v-else />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="min-w-44">
                  <template v-for="action in actionsOf(e)" :key="action.id">
                    <DropdownMenuSeparator v-if="action.id === 'close'" />
                    <DropdownMenuItem
                      :variant="action.id === 'close' ? 'destructive' : 'default'"
                      :data-testid="`engagement-action-${action.id}`"
                      @select="emit('action', e, action.id)"
                    >
                      <component :is="action.icon" />
                      {{ action.label }}
                    </DropdownMenuItem>
                  </template>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
