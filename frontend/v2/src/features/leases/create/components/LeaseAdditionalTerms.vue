<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Card } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { NOTICE_DAYS, UTILITIES } from '../options'

/** Renewal, fees, utilities, pets, subletting, parking and storage: all optional. */
defineProps<{ currency: string }>()
const open = defineModel<boolean>('open', { default: false })
const { t } = useI18n()
const pets = useFieldValue<boolean>('pets_allowed')

const flags = ['auto_renewal', 'sublet_allowed', 'storage'] as const
const inputs = computed(() => ['rent_increase', 'late_fee_amount', 'parking_spaces'] as const)
</script>

<template>
  <Card class="py-0">
    <!-- Kept mounted when closed, so messages have somewhere to show. -->
    <Collapsible v-model:open="open" :unmount-on-hide="false">
      <CollapsibleTrigger
        type="button"
        class="flex w-full items-center justify-between gap-3 px-4 py-4 text-left sm:px-6"
        data-testid="lease-form-more-terms"
      >
        <span class="grid gap-0.5">
          <span class="font-medium">{{ t('leases.form.more.title') }}</span>
          <span class="text-sm text-muted-foreground">{{ t('leases.form.more.hint') }}</span>
        </span>
        <ChevronDown class="size-4 shrink-0" :class="open && 'rotate-180'" aria-hidden="true" />
      </CollapsibleTrigger>
      <CollapsibleContent class="grid gap-4 px-4 pb-5 sm:px-6">
        <div class="grid items-start gap-4 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="notice_days">
            <FormItem>
              <FormLabel>{{ t('leases.form.more.notice') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full">
                    <SelectValue :placeholder="t('leases.form.extra.default')" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="days in NOTICE_DAYS" :key="days" :value="days">
                    {{ t('leases.form.more.days', { n: days }) }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <FormDescription>{{ t('leases.form.hints.notice') }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-for="name in inputs" :key="name" v-slot="{ componentField }" :name="name">
            <FormItem>
              <FormLabel>{{ t(`leases.form.more.${name}`, { currency }) }}</FormLabel>
              <FormControl>
                <Input inputmode="decimal" autocomplete="off" v-bind="componentField" />
              </FormControl>
              <FormDescription>{{ t(`leases.form.hints.${name}`) }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ value, handleChange }" name="utilities">
          <FormItem>
            <FormLabel>{{ t('leases.form.more.utilities') }}</FormLabel>
            <FormDescription>{{ t('leases.form.hints.utilities') }}</FormDescription>
            <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
              <label v-for="u in UTILITIES" :key="u" class="flex items-center gap-2 text-sm">
                <Checkbox
                  :model-value="(value as string[]).includes(u)"
                  @update:model-value="
                    (on) =>
                      handleChange(
                        on === true
                          ? [...(value as string[]), u]
                          : (value as string[]).filter((x) => x !== u),
                      )
                  "
                />
                {{ t(`leases.form.more.utilityNames.${u}`) }}
              </label>
            </div>
          </FormItem>
        </FormField>

        <div class="flex flex-wrap gap-x-6 gap-y-3">
          <FormField
            v-for="name in ['pets_allowed', ...flags]"
            :key="name"
            v-slot="{ value, handleChange }"
            :name="name"
          >
            <FormItem class="flex items-center gap-2">
              <FormControl>
                <Checkbox :model-value="value" @update:model-value="handleChange" />
              </FormControl>
              <FormLabel class="font-normal">{{ t(`leases.form.more.${name}`) }}</FormLabel>
            </FormItem>
          </FormField>
        </div>

        <div v-if="pets" class="grid items-start gap-4 sm:grid-cols-3">
          <FormField
            v-for="name in ['pet_deposit', 'pet_fee', 'pet_types']"
            :key="name"
            v-slot="{ componentField }"
            :name="name"
          >
            <FormItem>
              <FormLabel>{{ t(`leases.form.more.${name}`, { currency }) }}</FormLabel>
              <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>
      </CollapsibleContent>
    </Collapsible>
  </Card>
</template>
