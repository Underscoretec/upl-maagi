<script setup lang="ts">
import { Eye, LogIn, LogOut } from '@lucide/vue'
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
import { formatDate } from '@/lib/format'
import { moveLabel, renterName, statusVariant } from '../display'
import type { MoveRow } from '../types'

/**
 * One page of handovers. On narrow screens the columns fold under the renter,
 * so nothing scrolls sideways. A row opens the
 * handover.
 */
defineProps<{ rows: MoveRow[] }>()
const emit = defineEmits<{ open: [id: string] }>()

const { t, te, locale } = useI18n()

const label = (group: 'directions' | 'statuses', value: string) => moveLabel(t, te, group, value)
const renter = (row: MoveRow) => renterName(t, row)

const tone = (direction: string) =>
  direction === 'move_in' ? 'text-success' : direction === 'move_out' ? 'text-warning' : ''
</script>

<template>
  <div class="@container">
    <Table class="text-table! table-fixed">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="w-32 pl-4 text-muted-foreground">
            {{ t('moves.columns.direction') }}
          </TableHead>
          <TableHead class="text-muted-foreground">{{ t('moves.columns.renter') }}</TableHead>
          <TableHead class="hidden text-muted-foreground @2xl:table-cell">
            {{ t('moves.columns.property') }}
          </TableHead>
          <TableHead class="hidden w-36 text-muted-foreground @xl:table-cell">
            {{ t('moves.columns.scheduled') }}
          </TableHead>
          <TableHead class="hidden w-40 text-muted-foreground @lg:table-cell">
            {{ t('moves.columns.status') }}
          </TableHead>
          <TableHead class="w-20 pr-4 text-right text-muted-foreground">
            {{ t('moves.columns.actions') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="row in rows"
          :key="row.id"
          class="cursor-pointer"
          data-testid="move-row"
          @click="emit('open', row.id)"
        >
          <TableCell class="pl-4 whitespace-normal">
            <span class="inline-flex items-center gap-1.5 font-medium" :class="tone(row.direction)">
              <component
                :is="row.direction === 'move_out' ? LogOut : LogIn"
                class="size-4 shrink-0"
                aria-hidden="true"
              />
              {{ label('directions', row.direction) || '—' }}
            </span>
          </TableCell>
          <TableCell class="whitespace-normal">
            <div class="grid justify-items-start gap-0.5 wrap-anywhere">
              <span class="font-medium">{{ renter(row) }}</span>
              <span v-if="row.property" class="text-xs text-muted-foreground @2xl:hidden">
                {{ row.property }}
              </span>
              <span class="text-xs text-muted-foreground @xl:hidden">
                {{ formatDate(row.scheduledAt, locale) }}
              </span>
              <Badge v-if="row.status" :variant="statusVariant(row.status)" class="@lg:hidden">
                {{ label('statuses', row.status) }}
              </Badge>
            </div>
          </TableCell>
          <TableCell class="hidden whitespace-normal wrap-anywhere @2xl:table-cell">
            {{ row.property || '—' }}
          </TableCell>
          <TableCell class="hidden whitespace-nowrap @xl:table-cell">
            {{ formatDate(row.scheduledAt, locale) || '—' }}
          </TableCell>
          <TableCell class="hidden @lg:table-cell">
            <Badge v-if="row.status" :variant="statusVariant(row.status)">
              {{ label('statuses', row.status) }}
            </Badge>
          </TableCell>
          <TableCell class="pr-4 text-right">
            <Button
              variant="ghost"
              size="icon-sm"
              :aria-label="t('moves.detail.open', { name: renter(row) })"
              data-testid="move-view"
              @click.stop="emit('open', row.id)"
            >
              <Eye aria-hidden="true" />
            </Button>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
