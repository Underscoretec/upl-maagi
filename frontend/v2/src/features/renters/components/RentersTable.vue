<script setup lang="ts">
import { computed } from 'vue'
import { Pencil, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import CopyChip from '@/components/CopyChip.vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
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
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatMoney } from '@/lib/format'
import { initialsOf } from '@/lib/initials'
import { formatPhone } from '@/lib/phone'
import { renterDisplayName, renterEnumLabel, renterStatusVariant } from '../display'
import { isPersonType, type ApiRenterListItem } from '../types'

const props = defineProps<{ renters: ApiRenterListItem[]; loading?: boolean }>()
const emit = defineEmits<{ delete: [renter: ApiRenterListItem] }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const canDelete = computed(() => auth.can('renters:delete'))
const canEdit = computed(() => auth.can('renters:write'))
const hasActions = computed(() => canEdit.value || canDelete.value)

const COLUMNS = ['renter', 'type', 'contact', 'property', 'dates', 'due', 'balance', 'status']
const RIGHT = new Set(['due', 'balance'])

const rows = computed(() =>
  props.renters.map((renter) => ({ renter, name: renterDisplayName(renter) })),
)
const frequency = (value: string) =>
  te(`renters.frequencies.${value}`) ? t(`renters.frequencies.${value}`) : value
</script>

<template>
  <div class="overflow-hidden rounded-xl border">
    <Table>
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead
            v-for="column in COLUMNS"
            :key="column"
            class="text-muted-foreground first:pl-4"
            :class="RIGHT.has(column) && 'text-right'"
          >
            {{ t(`renters.columns.${column}`) }}
          </TableHead>
          <TableHead v-if="hasActions" class="w-24">
            <span class="sr-only">{{ t('renters.columns.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="renter-row-skeleton">
          <TableCell v-for="column in COLUMNS" :key="column" class="first:pl-4">
            <Skeleton class="h-4 w-24" />
          </TableCell>
          <TableCell v-if="hasActions"><Skeleton class="h-7 w-7" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow v-for="{ renter, name } in rows" :key="renter.id" data-testid="renter-row">
          <TableCell class="pl-4">
            <div class="flex min-w-48 items-center gap-3">
              <Avatar class="size-9 rounded-md after:rounded-md" aria-hidden="true">
                <AvatarFallback class="rounded-md bg-muted text-xs font-semibold">{{
                  initialsOf(name)
                }}</AvatarFallback>
              </Avatar>
              <div class="grid min-w-0 justify-items-start">
                <RouterLink
                  :to="{ name: 'agency.renters.detail', params: { locale, id: renter.id } }"
                  class="max-w-52 truncate font-medium hover:underline"
                  :title="name"
                  data-testid="renter-link"
                  >{{ name }}</RouterLink
                >
                <CopyChip v-if="renter.renter_code" :value="renter.renter_code" />
                <span
                  v-if="!isPersonType(renter.renter_type) && renter.contact_person_name"
                  class="max-w-52 truncate text-xs text-muted-foreground"
                >
                  {{ t('renters.table.contactPerson', { name: renter.contact_person_name }) }}
                </span>
              </div>
            </div>
          </TableCell>
          <TableCell>
            <Badge variant="muted">{{ renterEnumLabel(t, te, 'types', renter.renter_type) }}</Badge>
          </TableCell>
          <TableCell>
            <div class="grid max-w-52">
              <span class="whitespace-nowrap tabular-nums">{{
                renter.phone ? formatPhone(renter.phone) : '—'
              }}</span>
              <span class="truncate text-xs text-muted-foreground" :title="renter.email">{{
                renter.email
              }}</span>
            </div>
          </TableCell>
          <TableCell>
            <div v-if="renter.active_lease" class="grid max-w-52">
              <span class="truncate" :title="renter.active_lease.property_name">{{
                renter.active_lease.property_name || '—'
              }}</span>
              <span class="truncate text-xs text-muted-foreground">{{
                renter.active_lease.unit_label
              }}</span>
            </div>
            <span v-else class="text-muted-foreground">{{ t('renters.table.noLease') }}</span>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">
            <div v-if="renter.active_lease" class="grid">
              <span>{{ formatDate(renter.active_lease.start_date, locale) }}</span>
              <span class="text-xs text-muted-foreground">{{
                t('renters.table.until', {
                  date: formatDate(renter.active_lease.end_date, locale),
                })
              }}</span>
            </div>
            <span v-else class="text-muted-foreground">—</span>
          </TableCell>
          <TableCell class="text-right whitespace-nowrap tabular-nums">
            <div v-if="renter.active_lease" class="grid">
              <span>{{
                formatMoney(
                  renter.active_lease.amount_due_next_cycle ?? renter.active_lease.monthly_rent,
                  locale,
                )
              }}</span>
              <span class="text-xs text-muted-foreground">{{
                frequency(renter.active_lease.payment_frequency || 'monthly')
              }}</span>
            </div>
            <span v-else class="text-muted-foreground">—</span>
          </TableCell>
          <TableCell
            class="text-right whitespace-nowrap tabular-nums"
            :class="(renter.outstanding_balance?.amount ?? 0) > 0 && 'font-medium text-destructive'"
          >
            {{ renter.outstanding_balance ? formatMoney(renter.outstanding_balance, locale) : '—' }}
          </TableCell>
          <TableCell>
            <Badge :variant="renterStatusVariant(renter.status)">
              {{ renterEnumLabel(t, te, 'statuses', renter.status) }}
            </Badge>
          </TableCell>
          <TableCell v-if="hasActions" class="pr-4 text-right whitespace-nowrap">
            <Button v-if="canEdit" as-child variant="outline" size="icon-sm" class="mr-1">
              <RouterLink
                :to="{ name: 'agency.renters.edit', params: { locale, id: renter.id } }"
                :aria-label="t('renters.actions.edit', { name })"
                data-testid="edit-renter"
              >
                <Pencil />
              </RouterLink>
            </Button>
            <Button
              v-if="canDelete"
              variant="outline"
              size="icon-sm"
              :aria-label="t('renters.actions.delete', { name })"
              data-testid="delete-renter"
              @click="emit('delete', renter)"
            >
              <Trash2 />
            </Button>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
