<script setup lang="ts">
import { Building2, Repeat2, UserRound, KeyRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { FINANCE_BEARER_TYPES } from '../types'

/** Who bears the expense, as four cards that say what each one means. */
const { t } = useI18n()
const icons = { owner: UserRound, renter: KeyRound, agency: Building2, passthrough: Repeat2 }
</script>

<template>
  <FormField v-slot="{ componentField }" name="bearer_type">
    <FormItem class="@lg:col-span-2">
      <FormLabel>{{ t('finance.create.fields.bearerType') }}</FormLabel>
      <FormControl>
        <RadioGroup
          v-bind="componentField"
          class="grid gap-2 @lg:grid-cols-2"
          data-testid="expense-bearer-type"
        >
          <Label
            v-for="value in FINANCE_BEARER_TYPES"
            :key="value"
            class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
          >
            <component
              :is="icons[value]"
              class="mt-0.5 size-4 shrink-0 text-muted-foreground"
              aria-hidden="true"
            />
            <span class="grid min-w-0 flex-1 gap-1">
              <span class="text-table font-medium">{{
                t(`owners.expenses.bearers.${value}`)
              }}</span>
              <span class="text-xs leading-relaxed text-muted-foreground">
                {{ t(`finance.create.bearerHints.${value}`) }}
              </span>
            </span>
            <RadioGroupItem :value="value" :data-testid="`expense-bearer-${value}`" />
          </Label>
        </RadioGroup>
      </FormControl>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
