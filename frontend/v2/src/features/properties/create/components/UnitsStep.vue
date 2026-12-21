<script setup lang="ts">
import { computed } from 'vue'
import { Copy, Plus, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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
  UNIT_TYPES,
  type RowErrors,
  type UnitRow,
} from '../units'

/**
 * Step "Units" (multi-unit properties): the units in a table, added one by one
 * or duplicated from a row. Nothing is sent here: the form saves them after
 * the property.
 */
const rows = defineModel<UnitRow[]>({ required: true })
const props = defineProps<{
  /** Field errors per row key (validateUnits). */
  errors: Record<string, RowErrors>
  /** The unit type of a new row. */
  defaultType: string
  currency: string
}>()

const { t, locale } = useI18n()

// --- Table -----------------------------------------------------------------
function addRow() {
  rows.value = [
    ...rows.value,
    emptyRow({ unit_number: nextUnitNumber(rows.value), unit_type: props.defaultType }),
  ]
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
  const next = [...rows.value]
  next.splice(index + 1, 0, copy)
  rows.value = next
}

function remove(index: number) {
  rows.value = rows.value.filter((_, i) => i !== index)
}

const rented = (row: UnitRow) => row.status === 'rented'

const totalRent = computed(() =>
  rows.value.reduce((sum, row) => sum + (toMinorUnits(row.rent, props.currency) || 0), 0),
)
const types = computed(() => new Set(rows.value.map((row) => row.unit_type)).size)

const COLUMNS = [
  'unit_number',
  'unit_type',
  'floor',
  'bedrooms',
  'bathrooms',
  'area',
  'rent',
] as const
const err = (row: UnitRow, field: keyof RowErrors) => props.errors[row.key]?.[field]
const typeLabel = (type: string) => t(`properties.unitTypes.${type}`)
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5">
    <section
      class="grid grid-cols-1 gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10"
      data-testid="unit-table"
    >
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

      <p
        v-if="!rows.length"
        class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground"
      >
        {{ t('properties.units.list.empty') }}
      </p>

      <!-- relative: the selects' hidden native <select> is absolute and must stay in the scroll box. -->
      <div v-else class="relative overflow-x-auto">
        <table class="w-full min-w-[56rem] text-sm">
          <thead>
            <tr class="text-left text-xs text-muted-foreground">
              <th class="w-8 py-2 pr-2 font-normal">#</th>
              <th class="py-2 pr-2 font-normal">
                {{ t('properties.units.fields.number') }}<span class="text-destructive">*</span>
              </th>
              <th class="py-2 pr-2 font-normal">
                {{ t('properties.units.fields.type') }}<span class="text-destructive">*</span>
              </th>
              <th class="w-20 py-2 pr-2 font-normal">{{ t('properties.units.fields.floor') }}</th>
              <th class="w-20 py-2 pr-2 font-normal">
                {{ t('properties.units.fields.bedrooms') }}
              </th>
              <th class="w-20 py-2 pr-2 font-normal">
                {{ t('properties.units.fields.bathrooms') }}
              </th>
              <th class="w-24 py-2 pr-2 font-normal">{{ t('properties.units.fields.area') }}</th>
              <th class="w-32 py-2 pr-2 font-normal">
                {{ t('properties.units.fields.rent', { currency: props.currency }) }}
              </th>
              <th class="w-20 py-2 font-normal">
                <span class="sr-only">{{ t('properties.units.list.actions') }}</span>
              </th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(row, index) in rows" :key="row.key">
              <tr class="align-top" :data-testid="`unit-row-${index}`">
                <td class="py-1.5 pr-2 pt-3 text-xs text-muted-foreground tabular-nums">
                  {{ formatNumber(index + 1, locale) }}
                </td>
                <td v-for="field in COLUMNS" :key="field" class="py-1.5 pr-2">
                  <Select v-if="field === 'unit_type'" v-model="row.unit_type">
                    <SelectTrigger
                      class="h-8 w-full"
                      :aria-invalid="!!err(row, 'unit_type')"
                      :aria-label="
                        t('properties.units.cell', {
                          field: t('properties.units.fields.type'),
                          n: index + 1,
                        })
                      "
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="type in UNIT_TYPES" :key="type" :value="type">
                        {{ typeLabel(type) }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                  <Input
                    v-else
                    v-model="row[field]"
                    class="h-8"
                    autocomplete="off"
                    :inputmode="
                      field === 'unit_number'
                        ? 'text'
                        : field === 'area' || field === 'rent'
                          ? 'decimal'
                          : 'numeric'
                    "
                    :aria-invalid="!!err(row, field)"
                    :aria-label="
                      t('properties.units.cell', {
                        field: t(
                          `properties.units.fields.${field === 'unit_number' ? 'number' : field}`,
                          {
                            currency: props.currency,
                          },
                        ),
                        n: index + 1,
                      })
                    "
                    :data-testid="`unit-${field}-${index}`"
                  />
                  <p v-if="err(row, field)" class="mt-1 text-xs text-destructive">
                    {{ t(err(row, field)!) }}
                  </p>
                </td>
                <td class="py-1.5">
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
                </td>
              </tr>
              <tr v-if="row.error">
                <td />
                <td
                  colspan="8"
                  class="pb-2 text-xs text-destructive"
                  role="alert"
                  :data-testid="`unit-error-${index}`"
                >
                  {{ t('properties.units.list.serverError', { error: row.error }) }}
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
