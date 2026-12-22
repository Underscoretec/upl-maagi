<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate } from '@/lib/format'
import { prospectBudget, prospectEnumLabel, prospectName, prospectStatusVariant } from '../display'
import type { ApiProspect } from '../types'

/** One row per prospect: who, how to reach them, where they came from, their budget and stage. */
defineProps<{
  prospects: ApiProspect[]
  /** First load: skeleton rows. */
  loading?: boolean
}>()

const { t, te, locale } = useI18n()
const router = useRouter()

const COLUMNS = ['prospect', 'phone', 'source', 'moveIn', 'budget', 'status', 'added'] as const

/** A click anywhere on a row opens the prospect, like the name does; Ctrl/Cmd+click, a new tab. */
function openRow(event: MouseEvent, prospect: ApiProspect) {
  if ((event.target as Element).closest('a, button')) return
  if (window.getSelection()?.toString()) return
  const to = { name: 'agency.prospects.view', params: { id: prospect.id } }
  if (event.metaKey || event.ctrlKey) window.open(router.resolve(to).href, '_blank', 'noopener')
  else void router.push(to)
}

const date = (iso?: string | null) => (iso ? formatDate(iso, locale.value) : '—')
</script>

<template>
  <div class="overflow-hidden rounded-xl border" data-testid="prospects-table">
    <Table>
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead
            v-for="column in COLUMNS"
            :key="column"
            scope="col"
            class="whitespace-nowrap text-muted-foreground first:pl-4"
            :class="column === 'budget' && 'text-right'"
          >
            {{ t(`prospects.columns.${column}`) }}
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="prospect-row-skeleton">
          <TableCell class="pl-4">
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-36" /><Skeleton class="h-3 w-44" />
            </div>
          </TableCell>
          <TableCell v-for="m in 4" :key="m"><Skeleton class="h-4 w-20" /></TableCell>
          <TableCell><Skeleton class="h-5 w-16" /></TableCell>
          <TableCell><Skeleton class="h-4 w-20" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow
          v-for="prospect in prospects"
          :key="prospect.id"
          class="cursor-pointer"
          data-testid="prospect-row"
          @click="openRow($event, prospect)"
        >
          <TableCell class="pl-4">
            <div class="grid w-max max-w-60 min-w-44 justify-items-start">
              <RouterLink
                :to="{ name: 'agency.prospects.view', params: { id: prospect.id } }"
                class="max-w-full truncate rounded-sm font-medium hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                data-testid="prospect-link"
              >
                {{ prospectName(t, te, prospect) }}
              </RouterLink>
              <span class="max-w-full truncate text-xs text-muted-foreground">{{
                prospect.email
              }}</span>
            </div>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">{{
            prospect.phone_number || '—'
          }}</TableCell>
          <TableCell class="whitespace-nowrap">
            {{ prospect.source ? prospectEnumLabel(t, te, 'sources', prospect.source) : '—' }}
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">{{
            date(prospect.desired_move_date)
          }}</TableCell>
          <TableCell class="text-right whitespace-nowrap tabular-nums">{{
            prospectBudget(t, locale, prospect)
          }}</TableCell>
          <TableCell>
            <Badge
              :variant="prospectStatusVariant(prospect.status)"
              :data-testid="`prospect-status-${prospect.id}`"
            >
              {{ prospectEnumLabel(t, te, 'statuses', prospect.status) }}
            </Badge>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums text-muted-foreground">
            {{ date(prospect.created_at) }}
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
