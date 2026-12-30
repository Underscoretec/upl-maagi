<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatDate } from '@/lib/format'
import { Eye } from '@lucide/vue'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { vendorStatusVariant } from '../display'
import type { VendorListItem } from '../types'

/**
 * One page of vendors. On narrow screens the type and contact move under the
 * name, so nothing scrolls sideways. Bank details are never shown here.
 */
defineProps<{ rows: VendorListItem[] }>()

const { t, te, locale } = useI18n()

/** A value the app does not know is shown as sent. */
const label = (group: 'kinds' | 'statuses', value: string) =>
  te(`vendors.${group}.${value}`) ? t(`vendors.${group}.${value}`) : value
</script>

<template>
  <!-- Columns fold under the name as the card narrows, so nothing scrolls sideways. -->
  <div class="@container">
    <Table class="text-table! table-fixed">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="pl-4 text-muted-foreground">
            {{ t('vendors.list.columns.name') }}
          </TableHead>
          <TableHead class="hidden w-1/6 text-muted-foreground @2xl:table-cell">
            {{ t('vendors.list.columns.kind') }}
          </TableHead>
          <TableHead class="w-28 text-muted-foreground">
            {{ t('vendors.list.columns.status') }}
          </TableHead>
          <TableHead class="hidden w-1/4 text-muted-foreground @3xl:table-cell">
            {{ t('vendors.list.columns.contact') }}
          </TableHead>
          <TableHead class="hidden w-32 text-muted-foreground @4xl:table-cell">
            {{ t('vendors.list.columns.created') }}
          </TableHead>
          <TableHead class="w-20 pr-4 text-right text-muted-foreground">
            {{ t('vendors.list.columns.action') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="vendor in rows" :key="vendor.id" data-testid="vendor-row">
          <TableCell class="pl-4 whitespace-normal">
            <div class="grid gap-0.5 wrap-anywhere">
              <RouterLink
                :to="{ name: 'agency.vendors.view', params: { id: vendor.id } }"
                class="rounded-sm font-medium underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                {{ vendor.display_name }}
              </RouterLink>
              <span
                v-if="vendor.legal_name && vendor.legal_name !== vendor.display_name"
                class="text-xs text-muted-foreground"
              >
                {{ vendor.legal_name }}
              </span>
              <span class="text-xs text-muted-foreground @2xl:hidden">
                {{ label('kinds', vendor.vendor_kind) }}
              </span>
              <span
                v-if="vendor.email || vendor.phone"
                class="text-xs text-muted-foreground @3xl:hidden"
              >
                {{ [vendor.email, vendor.phone].filter(Boolean).join(' · ') }}
              </span>
            </div>
          </TableCell>
          <TableCell class="hidden whitespace-normal @2xl:table-cell">
            {{ label('kinds', vendor.vendor_kind) }}
          </TableCell>
          <TableCell>
            <Badge :variant="vendorStatusVariant(vendor.status)">
              {{ label('statuses', vendor.status) }}
            </Badge>
          </TableCell>
          <TableCell class="hidden whitespace-normal @3xl:table-cell">
            <div class="grid gap-0.5 wrap-anywhere">
              <span v-if="vendor.email">{{ vendor.email }}</span>
              <span v-if="vendor.phone" class="text-muted-foreground">{{ vendor.phone }}</span>
              <span v-if="!vendor.email && !vendor.phone" class="text-muted-foreground">—</span>
            </div>
          </TableCell>
          <TableCell class="hidden whitespace-nowrap @4xl:table-cell">
            {{ formatDate(vendor.created_at ?? '', locale) || '—' }}
          </TableCell>
          <TableCell class="pr-4">
            <div class="flex justify-end">
              <Button variant="outline" size="icon-sm" as-child>
                <RouterLink
                  :to="{ name: 'agency.vendors.view', params: { id: vendor.id } }"
                  :aria-label="t('vendors.list.view', { name: vendor.display_name })"
                  data-testid="vendor-view"
                >
                  <Eye aria-hidden="true" />
                </RouterLink>
              </Button>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
