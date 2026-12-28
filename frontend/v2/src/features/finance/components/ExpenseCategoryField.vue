<script setup lang="ts">
import {
  Banknote,
  Building,
  Building2,
  Calculator,
  Check,
  Ellipsis,
  Flower2,
  Hammer,
  Landmark,
  Map as MapIcon,
  Megaphone,
  MonitorSmartphone,
  Paperclip,
  Plane,
  Plug,
  Scale,
  ShieldCheck,
  ShieldPlus,
  SprayCan,
  TimerReset,
  TriangleAlert,
  Wrench,
} from '@lucide/vue'
import type { Component } from 'vue'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import type { ExpenseCategory } from '@/features/owners/types'

/** The category, as tiles in four groups: quicker to scan than one long list. */
const { t } = useI18n()

const GROUPS: { id: string; items: [ExpenseCategory, Component][] }[] = [
  {
    id: 'property',
    items: [
      ['maintenance', Wrench],
      ['repair', Hammer],
      ['cleaning', SprayCan],
      ['security', ShieldCheck],
      ['gardening', Flower2],
      ['utilities', Plug],
      ['hoa_fees', Building2],
      ['insurance', ShieldPlus],
      ['damage', TriangleAlert],
    ],
  },
  {
    id: 'taxes',
    items: [
      ['property_tax', Landmark],
      ['land_tax', MapIcon],
    ],
  },
  {
    id: 'office',
    items: [
      ['office_rent', Building],
      ['office_supplies', Paperclip],
      ['software_subscription', MonitorSmartphone],
      ['marketing', Megaphone],
      ['travel', Plane],
    ],
  },
  {
    id: 'fees',
    items: [
      ['professional_legal', Scale],
      ['professional_accounting', Calculator],
      ['bank_fees', Banknote],
      ['late_penalty', TimerReset],
      ['other', Ellipsis],
    ],
  },
]
</script>

<template>
  <FormField v-slot="{ componentField }" name="category">
    <FormItem class="gap-3">
      <FormLabel class="sr-only">{{ t('finance.create.fields.category') }}</FormLabel>
      <FormControl>
        <RadioGroup
          v-bind="componentField"
          class="@container grid gap-5"
          data-testid="expense-category"
        >
          <div v-for="group in GROUPS" :key="group.id" class="grid gap-2">
            <p class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
              {{ t(`finance.create.categoryGroups.${group.id}`) }}
            </p>
            <div class="grid grid-cols-2 gap-2 @lg:grid-cols-3 @3xl:grid-cols-4">
              <Label
                v-for="[value, icon] in group.items"
                :key="value"
                class="group/tile flex min-h-12 cursor-pointer items-center gap-2.5 rounded-lg border p-2.5 font-normal transition-colors hover:border-primary/40 hover:bg-muted/50 has-focus-visible:ring-3 has-focus-visible:ring-ring/50 has-data-checked:border-primary has-data-checked:bg-primary/5 has-data-checked:font-medium"
              >
                <!-- The whole tile is the radio's label; the dot itself is not shown. -->
                <span class="sr-only">
                  <RadioGroupItem :value="value" :data-testid="`expense-category-${value}`" />
                </span>
                <span
                  class="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground transition-colors group-has-data-checked/tile:bg-primary group-has-data-checked/tile:text-primary-foreground"
                  aria-hidden="true"
                >
                  <component :is="icon" class="size-4" />
                </span>
                <span class="min-w-0 text-table leading-tight">
                  {{ t(`owners.expenses.categories.${value}`) }}
                </span>
                <Check
                  class="ml-auto hidden size-4 shrink-0 text-primary-accent group-has-data-checked/tile:block"
                  aria-hidden="true"
                />
              </Label>
            </div>
          </div>
        </RadioGroup>
      </FormControl>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
