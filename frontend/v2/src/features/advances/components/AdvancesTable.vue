<script setup lang="ts">
import { Eye } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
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
  advanceReason,
  advanceRecovery,
  advanceStatusVariant,
  type ApiAdvance,
} from '@/features/owners'
import { formatDateTime, formatMoney } from '@/lib/format'
import { advanceOwner } from '../display'

/**
 * The agency's advances, newest first as the server sends them. No sort arrows
 * and no checkboxes: the API can neither sort nor act on several advances.
 */
defineProps<{ rows: ApiAdvance[]; loading: boolean; selected: string | null }>()
const emit = defineEmits<{ open: [advance: ApiAdvance] }>()

const { t, te, locale } = useI18n()

const label = (group: string, value: string) =>
  te(`owners.advances.${group}.${value}`) ? t(`owners.advances.${group}.${value}`) : value
const money = (m: { amount: number; currency: string }) =>
  formatMoney({ amount: m.amount, currency: m.currency }, locale.value)
</script>

<template>
  <Table class="text-table!" data-testid="advances-table">
    <TableHeader class="bg-muted/50">
      <TableRow class="hover:bg-transparent">
        <TableHead class="pl-4">{{ t('advances.columns.date') }}</TableHead>
        <TableHead class="text-muted-foreground">{{ t('advances.columns.owner') }}</TableHead>
        <TableHead class="text-muted-foreground">{{ t('advances.columns.reason') }}</TableHead>
        <TableHead class="text-muted-foreground">{{ t('advances.columns.source') }}</TableHead>
        <TableHead class="text-right text-muted-foreground">
          {{ t('advances.columns.amount') }}
        </TableHead>
        <TableHead class="text-right text-muted-foreground">
          {{ t('advances.columns.outstanding') }}
        </TableHead>
        <TableHead class="text-muted-foreground">{{ t('advances.columns.status') }}</TableHead>
        <TableHead class="text-muted-foreground">{{ t('advances.columns.recovery') }}</TableHead>
        <TableHead class="pr-4 text-right text-muted-foreground">
          {{ t('advances.columns.actions') }}
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody v-if="loading" data-testid="advances-loading">
      <TableRow v-for="n in 8" :key="n" class="hover:bg-transparent">
        <TableCell colspan="9" class="px-4"><Skeleton class="h-7 w-full" /></TableCell>
      </TableRow>
    </TableBody>
    <TableBody v-else>
      <TableRow
        v-for="advance in rows"
        :key="advance.id"
        :data-state="selected === advance.id ? 'selected' : undefined"
        data-testid="advance-row"
      >
        <TableCell class="pl-4 font-medium whitespace-nowrap">
          {{ formatDateTime(advance.requested_at, locale) || '—' }}
        </TableCell>
        <TableCell class="max-w-44 truncate" :title="advanceOwner(t, advance)">
          {{ advanceOwner(t, advance) }}
        </TableCell>
        <TableCell class="max-w-56 truncate" :title="advanceReason(t, advance)">
          {{ advanceReason(t, advance) }}
        </TableCell>
        <TableCell class="whitespace-nowrap">
          {{ label('sources', advance.funding_source || 'agency_funds') }}
        </TableCell>
        <TableCell class="text-right whitespace-nowrap tabular-nums">
          {{ money(advance.principal_amount) }}
        </TableCell>
        <TableCell class="text-right whitespace-nowrap tabular-nums">
          {{ money(advance.outstanding_amount) }}
        </TableCell>
        <TableCell>
          <Badge :variant="advanceStatusVariant(advance.status)">
            {{ label('statuses', advance.status) }}
          </Badge>
        </TableCell>
        <TableCell class="whitespace-nowrap">{{ advanceRecovery(t, locale, advance) }}</TableCell>
        <TableCell class="pr-4 text-right">
          <Button
            variant="outline"
            size="icon-sm"
            :aria-label="t('advances.view', { owner: advanceOwner(t, advance) })"
            :title="t('advances.view', { owner: advanceOwner(t, advance) })"
            data-testid="advance-view"
            @click="emit('open', advance)"
          >
            <Eye />
          </Button>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
