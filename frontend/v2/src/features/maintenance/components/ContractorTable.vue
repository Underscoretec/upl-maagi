<script setup lang="ts">
import { Ellipsis, Eye, Pencil } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatNumber } from '@/lib/format'
import { categoryLabel } from '../display'
import {
  contractorActions,
  contractorName,
  contractorStatus,
  contractorVariant,
  type ContractorAction,
} from '../requests/contractors'
import type { Contractor } from '../requests/types'

/** One page of contractors. Columns fold under the name as the card narrows. */
defineProps<{ rows: Contractor[] }>()
const emit = defineEmits<{
  open: [id: string]
  edit: [contractor: Contractor]
  change: [contractor: Contractor, action: ContractorAction]
}>()

const { t, te, locale } = useI18n()
const SHOWN = 3
const statusLabel = (status: string) => {
  const key = `maintenance.contractors.statuses.${contractorStatus(status)}`
  return te(key) ? t(key) : status || '—'
}
</script>

<template>
  <div class="@container">
    <Table class="text-table! table-fixed">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="pl-4 text-muted-foreground">
            {{ t('maintenance.contractors.columns.contractor') }}
          </TableHead>
          <TableHead class="hidden w-1/3 text-muted-foreground @3xl:table-cell">
            {{ t('maintenance.contractors.columns.specialties') }}
          </TableHead>
          <TableHead class="hidden w-28 text-muted-foreground @lg:table-cell">
            {{ t('maintenance.contractors.columns.status') }}
          </TableHead>
          <TableHead class="hidden w-20 text-muted-foreground @2xl:table-cell">
            {{ t('maintenance.contractors.columns.rating') }}
          </TableHead>
          <TableHead class="hidden w-36 text-muted-foreground @4xl:table-cell">
            {{ t('maintenance.contractors.columns.jobs') }}
          </TableHead>
          <TableHead class="w-32 pr-4 text-right text-muted-foreground">
            {{ t('maintenance.contractors.columns.action') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="item in rows" :key="item.id" data-testid="contractor-row">
          <TableCell class="pl-4 whitespace-normal">
            <div class="grid justify-items-start gap-0.5 wrap-anywhere">
              <span class="font-medium">{{ contractorName(item) || '—' }}</span>
              <span v-if="item.company && item.contact" class="text-xs text-muted-foreground">
                {{ item.contact }}
              </span>
              <Badge v-if="item.emergency" variant="tag-danger">
                {{ t('maintenance.contractors.emergencyBadge') }}
              </Badge>
              <Badge class="@lg:hidden" :variant="contractorVariant(item.status)">
                {{ statusLabel(item.status) }}
              </Badge>
            </div>
          </TableCell>
          <TableCell class="hidden whitespace-normal @3xl:table-cell">
            <div class="flex flex-wrap gap-1">
              <Badge v-for="name in item.specialties.slice(0, SHOWN)" :key="name" variant="muted">
                {{ categoryLabel(name, t) }}
              </Badge>
              <Badge
                v-if="item.specialties.length > SHOWN"
                variant="muted"
                :title="
                  item.specialties
                    .slice(SHOWN)
                    .map((name) => categoryLabel(name, t))
                    .join(', ')
                "
              >
                +{{ item.specialties.length - SHOWN }}
              </Badge>
              <span v-if="!item.specialties.length">—</span>
            </div>
          </TableCell>
          <TableCell class="hidden @lg:table-cell">
            <Badge :variant="contractorVariant(item.status)">{{ statusLabel(item.status) }}</Badge>
          </TableCell>
          <TableCell class="hidden tabular-nums @2xl:table-cell">
            {{
              item.rating ? item.rating.toLocaleString(locale, { maximumFractionDigits: 1 }) : '—'
            }}
          </TableCell>
          <TableCell class="hidden tabular-nums @4xl:table-cell">
            {{ formatNumber(item.completedJobs, locale) }}
          </TableCell>
          <TableCell class="pr-4">
            <div class="flex justify-end gap-1">
              <Button
                variant="outline"
                size="icon-sm"
                :aria-label="t('maintenance.contractors.viewOf', { name: contractorName(item) })"
                data-testid="contractor-view"
                @click="emit('open', item.id)"
              >
                <Eye aria-hidden="true" />
              </Button>
              <Button
                variant="outline"
                size="icon-sm"
                :aria-label="t('maintenance.contractors.editOf', { name: contractorName(item) })"
                data-testid="contractor-edit"
                @click="emit('edit', item)"
              >
                <Pencil aria-hidden="true" />
              </Button>
              <DropdownMenu v-if="contractorActions(item.status).length">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    :aria-label="
                      t('maintenance.contractors.moreOf', { name: contractorName(item) })
                    "
                    data-testid="contractor-more"
                  >
                    <Ellipsis aria-hidden="true" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    v-for="action in contractorActions(item.status)"
                    :key="action"
                    :data-testid="`contractor-${action}`"
                    @select="emit('change', item, action)"
                  >
                    {{ t(`maintenance.contractors.status.${action}.confirm`) }}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
