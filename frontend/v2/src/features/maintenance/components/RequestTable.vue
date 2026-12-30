<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Check, ChevronDown, Eye } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDateTime, formatNumber } from '@/lib/format'
import { useOpenRequest } from '../composables/useOpenRequest'
import { categoryLabel } from '../display'
import { priorityVariant, statusVariant } from '../requests/display'
import type { RequestGroup, RequestRow } from '../requests/types'

/**
 * One page of requests. On narrow screens the columns fold under the title, so
 * nothing scrolls sideways.
 * Grouping arranges this page's rows, in the order the server sent them; a group's
 * heading folds it.
 */
const props = defineProps<{ rows: RequestRow[]; groupBy: RequestGroup }>()
const emit = defineEmits<{ approve: [row: RequestRow] }>()

const { t, te, locale } = useI18n()

const { detail, open } = useOpenRequest()

const groups = computed(() => {
  const by = props.groupBy
  if (by === 'none') return [{ name: '', rows: props.rows }]
  const named = new Map<string, RequestRow[]>()
  for (const row of props.rows) {
    const name = by === 'property' ? row.property : row.requester
    const group = named.get(name)
    if (group) group.push(row)
    else named.set(name, [row])
  }
  return [...named].map(([name, rows]) => ({ name, rows }))
})

/** The names of the folded groups; another grouping starts with all open. */
const folded = ref(new Set<string>())
watch(
  () => props.groupBy,
  () => folded.value.clear(),
)
function toggle(name: string) {
  if (!folded.value.delete(name)) folded.value.add(name)
}

/** A value the app does not know is shown as sent. */
const label = (group: 'statuses' | 'priorities', value: string) =>
  te(`maintenance.requests.${group}.${value}`) ? t(`maintenance.requests.${group}.${value}`) : value
</script>

<template>
  <div class="@container">
    <Table class="text-table! table-fixed">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="hidden w-1/5 pl-4 text-muted-foreground @2xl:table-cell">
            {{ t('maintenance.requests.columns.property') }}
          </TableHead>
          <TableHead class="pl-4 text-muted-foreground @2xl:pl-2">
            {{ t('maintenance.requests.columns.title') }}
          </TableHead>
          <TableHead class="hidden w-28 text-muted-foreground @4xl:table-cell">
            {{ t('maintenance.requests.columns.category') }}
          </TableHead>
          <TableHead class="hidden w-24 text-muted-foreground @3xl:table-cell">
            {{ t('maintenance.requests.columns.priority') }}
          </TableHead>
          <TableHead class="w-32 text-muted-foreground">
            {{ t('maintenance.requests.columns.status') }}
          </TableHead>
          <TableHead class="hidden w-40 text-muted-foreground @5xl:table-cell">
            {{ t('maintenance.requests.columns.reported') }}
          </TableHead>
          <TableHead class="w-20 pr-2 text-right text-muted-foreground @2xl:pr-4">
            {{ t('maintenance.requests.columns.actions') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <template v-for="group in groups" :key="group.name">
          <!-- One filler per foldable column: a wider colspan would add columns. -->
          <TableRow
            v-if="groupBy !== 'none'"
            class="bg-muted/30 hover:bg-muted/30"
            data-testid="request-group"
          >
            <TableHead scope="rowgroup" colspan="3" class="pl-2 whitespace-normal">
              <Button
                variant="ghost"
                size="sm"
                class="h-auto min-h-7 max-w-full justify-start text-left whitespace-normal"
                :aria-expanded="!folded.has(group.name)"
                @click="toggle(group.name)"
              >
                <ChevronDown
                  class="motion-safe:transition-transform"
                  :class="folded.has(group.name) && '-rotate-90'"
                  aria-hidden="true"
                />
                <span class="wrap-anywhere">
                  {{
                    group.name ||
                    t(
                      `maintenance.requests.groups.${groupBy === 'property' ? 'noProperty' : 'noRenter'}`,
                    )
                  }}
                </span>
                <Badge variant="muted">{{ formatNumber(group.rows.length, locale) }}</Badge>
              </Button>
            </TableHead>
            <TableCell class="hidden @2xl:table-cell" />
            <TableCell class="hidden @4xl:table-cell" />
            <TableCell class="hidden @3xl:table-cell" />
            <TableCell class="hidden @5xl:table-cell" />
          </TableRow>
          <TableRow
            v-for="row in folded.has(group.name) ? [] : group.rows"
            :key="row.id"
            class="cursor-pointer"
            data-testid="request-row"
            @click="open(row.id, $event)"
          >
            <TableCell class="hidden pl-4 whitespace-normal @2xl:table-cell">
              <div class="grid gap-0.5 wrap-anywhere">
                <span class="font-medium">{{ row.property || '—' }}</span>
                <span v-if="row.unit" class="text-xs text-muted-foreground">
                  {{ t('maintenance.requests.unit', { unit: row.unit }) }}
                </span>
              </div>
            </TableCell>
            <TableCell class="pl-4 whitespace-normal @2xl:pl-2">
              <div class="grid gap-0.5 wrap-anywhere">
                <RouterLink
                  :to="detail(row.id)"
                  class="font-medium hover:underline focus-visible:underline"
                >
                  {{ row.title || '—' }}
                </RouterLink>
                <span v-if="row.requester" class="text-xs text-muted-foreground">
                  {{ row.requester }}
                </span>
                <span v-if="row.property" class="text-xs text-muted-foreground @2xl:hidden">
                  {{ row.property }}
                </span>
                <span class="flex flex-wrap gap-1 @3xl:hidden">
                  <Badge v-if="row.priority" :variant="priorityVariant(row.priority)">
                    {{ label('priorities', row.priority) }}
                  </Badge>
                  <Badge v-if="row.category" variant="muted" class="@4xl:hidden">
                    {{ categoryLabel(row.category, t) }}
                  </Badge>
                </span>
                <span class="text-xs text-muted-foreground @5xl:hidden">
                  {{ formatDateTime(row.reportedAt, locale) }}
                </span>
              </div>
            </TableCell>
            <TableCell class="hidden whitespace-normal @4xl:table-cell">
              <Badge v-if="row.category" variant="muted">{{
                categoryLabel(row.category, t)
              }}</Badge>
            </TableCell>
            <TableCell class="hidden @3xl:table-cell">
              <Badge v-if="row.priority" :variant="priorityVariant(row.priority)">
                {{ label('priorities', row.priority) }}
              </Badge>
            </TableCell>
            <TableCell class="whitespace-normal">
              <!-- A long status ("En cours d'examen") wraps in the narrow column, not clipped. -->
              <Badge
                v-if="row.status"
                :variant="statusVariant(row.status)"
                class="h-auto max-w-full text-center whitespace-normal"
              >
                {{ label('statuses', row.status) }}
              </Badge>
            </TableCell>
            <TableCell class="hidden whitespace-nowrap @5xl:table-cell">
              {{ formatDateTime(row.reportedAt, locale) || '—' }}
            </TableCell>
            <TableCell class="pr-2 @2xl:pr-4">
              <div class="flex justify-end gap-1">
                <!-- The server approves only a request whose assessment has started. -->
                <Button
                  v-if="row.status === 'assessing'"
                  variant="ghost"
                  size="icon-sm"
                  :aria-label="t('maintenance.requests.approve.open', { title: row.title })"
                  :title="t('maintenance.requests.approve.confirm')"
                  data-testid="request-approve"
                  @click="emit('approve', row)"
                >
                  <Check class="text-success" aria-hidden="true" />
                </Button>
                <Button variant="ghost" size="icon-sm" as-child>
                  <RouterLink
                    :to="detail(row.id)"
                    :aria-label="t('maintenance.requests.view', { title: row.title })"
                    data-testid="request-view"
                  >
                    <Eye aria-hidden="true" />
                  </RouterLink>
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </template>
      </TableBody>
    </Table>
  </div>
</template>
