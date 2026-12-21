<script setup lang="ts">
import { computed } from 'vue'
import { Copy, Plus, Trash2 } from '@lucide/vue'
import { useFieldArray } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { formatMoney, formatNumber } from '@/lib/format'
import {
  emptyRow,
  MAX_UNITS,
  nextUnitNumber,
  toMinorUnits,
  UNIT_FIELDS,
  UNIT_TYPES,
  type UnitRow,
} from '../units'
import { Card } from '@/components/ui/card'
import { Empty, EmptyDescription } from '@/components/ui/empty'

/**
 * Step "Units" (multi-unit properties): the units in a table, added one by one
 * or duplicated from a row. Nothing is sent here: the form saves them after
 * the property.
 */
// The rows are the parent form's `units` field; each cell is checked by its schema.
const { fields, push, insert, remove: removeRow } = useFieldArray<UnitRow>('units')
const rows = computed(() => fields.value.map((field) => field.value))
const props = defineProps<{
  /** The unit type of a new row. */
  defaultType: string
  currency: string
}>()

const { t, locale } = useI18n()

// --- Table -----------------------------------------------------------------
function addRow() {
  push(emptyRow({ unit_number: nextUnitNumber(rows.value), unit_type: props.defaultType }))
}

function duplicate(index: number) {
  const source = rows.value[index]!
  const copy = emptyRow({
    unit_type: source.unit_type,
    floor: source.floor,
    bedrooms: source.bedrooms,
    bathrooms: source.bathrooms,
    area: source.area,
    rent: source.rent,
    unit_number: nextUnitNumber(rows.value),
  })
  insert(index + 1, copy)
}

function remove(index: number) {
  removeRow(index)
}

const rented = (row: UnitRow) => row.status === 'rented'

const totalRent = computed(() =>
  rows.value.reduce((sum, row) => sum + (toMinorUnits(row.rent, props.currency) || 0), 0),
)
const types = computed(() => new Set(rows.value.map((row) => row.unit_type)).size)

const COLUMNS = UNIT_FIELDS
const typeLabel = (type: string) => t(`properties.unitTypes.${type}`)
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5">
    <Card class="grid grid-cols-1 gap-4 p-4 sm:p-6" data-testid="unit-table">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid gap-1">
          <h2 class="text-base font-medium">{{ t('properties.units.list.title') }}</h2>
          <p class="text-sm text-muted-foreground" data-testid="unit-summary">
            {{ t('properties.units.list.count', rows.length) }}
            <template v-if="rows.length">
              · {{ t('properties.units.list.types', types) }}
              <template v-if="totalRent">
                ·
                {{
                  t('properties.units.list.totalRent', {
                    amount: formatMoney({ amount: totalRent, currency: props.currency }, locale),
                  })
                }}
              </template>
            </template>
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="rounded-full"
          :disabled="rows.length >= MAX_UNITS"
          data-testid="unit-add"
          @click="addRow"
        >
          <Plus />
          {{ t('properties.units.list.add') }}
        </Button>
      </header>

      <Empty v-if="!rows.length" class="rounded-lg border"
        ><EmptyDescription>{{ t('properties.units.list.empty') }}</EmptyDescription></Empty
      >

      <!-- Table's own box is relative and scrolls: the selects' hidden native <select> is absolute and stays in it. -->
      <div v-else>
        <Table class="min-w-[56rem]">
          <TableHeader>
            <TableRow class="border-0 hover:bg-transparent">
              <TableHead class="h-auto px-0 w-8 py-2 pr-2 text-xs font-normal text-muted-foreground"
                >#</TableHead
              >
              <TableHead class="h-auto px-0 py-2 pr-2 text-xs font-normal text-muted-foreground">
                {{ t('properties.units.fields.number') }}<span class="text-destructive">*</span>
              </TableHead>
              <TableHead class="h-auto px-0 py-2 pr-2 text-xs font-normal text-muted-foreground">
                {{ t('properties.units.fields.type') }}<span class="text-destructive">*</span>
              </TableHead>
              <TableHead
                class="h-auto px-0 w-20 py-2 pr-2 text-xs font-normal text-muted-foreground"
                >{{ t('properties.units.fields.floor') }}</TableHead
              >
              <TableHead
                class="h-auto px-0 w-20 py-2 pr-2 text-xs font-normal text-muted-foreground"
              >
                {{ t('properties.units.fields.bedrooms') }}
              </TableHead>
              <TableHead
                class="h-auto px-0 w-20 py-2 pr-2 text-xs font-normal text-muted-foreground"
              >
                {{ t('properties.units.fields.bathrooms') }}
              </TableHead>
              <TableHead
                class="h-auto px-0 w-24 py-2 pr-2 text-xs font-normal text-muted-foreground"
                >{{ t('properties.units.fields.area') }}</TableHead
              >
              <TableHead
                class="h-auto px-0 w-32 py-2 pr-2 text-xs font-normal text-muted-foreground"
              >
                {{ t('properties.units.fields.rent', { currency: props.currency }) }}
              </TableHead>
              <TableHead class="h-auto px-0 w-20 py-2 text-xs font-normal text-muted-foreground">
                <span class="sr-only">{{ t('properties.units.list.actions') }}</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <template v-for="(row, index) in rows" :key="row.key">
              <TableRow
                class="border-0 align-top hover:bg-transparent"
                :data-testid="`unit-row-${index}`"
              >
                <TableCell
                  class="px-0 py-1.5 pt-3 pr-2 align-top text-xs text-muted-foreground tabular-nums"
                >
                  {{ formatNumber(index + 1, locale) }}
                </TableCell>
                <TableCell
                  v-for="field in COLUMNS"
                  :key="field"
                  class="px-0 py-1.5 pr-2 align-top whitespace-normal"
                >
                  <FormField v-slot="{ componentField }" :name="`units[${index}].${field}`">
                    <FormItem class="gap-1">
                      <Select v-if="field === 'unit_type'" v-bind="componentField">
                        <FormControl>
                          <SelectTrigger
                            class="h-8 w-full"
                            :aria-label="
                              t('properties.units.cell', {
                                field: t('properties.units.fields.type'),
                                n: index + 1,
                              })
                            "
                          >
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem v-for="type in UNIT_TYPES" :key="type" :value="type">
                            {{ typeLabel(type) }}
                          </SelectItem>
                        </SelectContent>
                      </Select>
                      <FormControl v-else>
                        <Input
                          class="h-8"
                          autocomplete="off"
                          :inputmode="
                            field === 'unit_number'
                              ? 'text'
                              : field === 'area' || field === 'rent'
                                ? 'decimal'
                                : 'numeric'
                          "
                          :aria-label="
                            t('properties.units.cell', {
                              field: t(
                                `properties.units.fields.${field === 'unit_number' ? 'number' : field}`,
                                { currency: props.currency },
                              ),
                              n: index + 1,
                            })
                          "
                          :data-testid="`unit-${field}-${index}`"
                          v-bind="componentField"
                        />
                      </FormControl>
                      <FormMessage class="text-xs" />
                    </FormItem>
                  </FormField>
                </TableCell>
                <TableCell class="px-0 py-1.5 align-top">
                  <div class="flex gap-1">
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      :disabled="rows.length >= MAX_UNITS"
                      :aria-label="
                        t('properties.units.list.duplicate', {
                          number: row.unit_number || index + 1,
                        })
                      "
                      @click="duplicate(index)"
                    >
                      <Copy />
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      :disabled="rented(row)"
                      :title="rented(row) ? t('properties.units.list.rentedHint') : undefined"
                      :aria-label="
                        t('properties.units.list.remove', { number: row.unit_number || index + 1 })
                      "
                      :data-testid="`unit-remove-${index}`"
                      @click="remove(index)"
                    >
                      <Trash2 />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-if="row.error" class="border-0 hover:bg-transparent">
                <TableCell class="p-0" />
                <TableCell
                  colspan="8"
                  class="px-0 pt-0 pb-2 text-xs whitespace-normal text-destructive"
                  role="alert"
                  :data-testid="`unit-error-${index}`"
                >
                  {{ t('properties.units.list.serverError', { error: row.error }) }}
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>
    </Card>
  </div>
</template>
