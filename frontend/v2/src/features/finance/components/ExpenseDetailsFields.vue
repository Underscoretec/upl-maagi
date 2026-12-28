<script setup lang="ts">
import { computed } from 'vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Textarea } from '@/components/ui/textarea'

/** What it was, how much and when. */
const { t, locale } = useI18n()

const incurred = useFieldValue<string>('incurred_date')
const amount = useFieldValue<string>('amount')
const tax = useFieldValue<string>('tax_amount')
const code = useFieldValue<string>('currency')
const currency = computed(() => (code.value ?? '').trim().toUpperCase())

/** What will be recorded, once there is an amount to add up. */
const total = computed(() => {
  const number = (value?: string) => Number((value ?? '').replace(',', '.')) || 0
  const sum = number(amount.value) + number(tax.value)
  if (sum <= 0) return ''
  try {
    const format = new Intl.NumberFormat(locale.value, {
      style: 'currency',
      currency: currency.value,
    })
    return format.format(sum)
  } catch {
    return ''
  }
})

/** Tomorrow: the backend refuses an incurred date further ahead. */
const latest = (() => {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 10)
})()
</script>

<template>
  <div class="grid gap-5">
    <FormField v-slot="{ componentField }" name="description">
      <FormItem>
        <FormLabel
          >{{ t('finance.create.fields.description')
          }}<span class="text-destructive">*</span></FormLabel
        >
        <FormControl>
          <Textarea
            rows="3"
            maxlength="2000"
            aria-required="true"
            :placeholder="t('finance.create.descriptionPlaceholder')"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <div class="grid items-start gap-4 @lg:grid-cols-[2fr_1fr_5rem]">
      <FormField v-slot="{ componentField }" name="amount">
        <FormItem>
          <FormLabel
            >{{ t('finance.create.fields.amount')
            }}<span class="text-destructive">*</span></FormLabel
          >
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="decimal"
                autocomplete="off"
                placeholder="0"
                aria-required="true"
                class="text-base font-semibold tabular-nums"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">{{ currency }}</InputGroupAddon>
          </InputGroup>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="tax_amount">
        <FormItem>
          <FormLabel>{{ t('finance.create.fields.tax') }}</FormLabel>
          <FormControl>
            <Input inputmode="decimal" autocomplete="off" placeholder="0" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="currency">
        <FormItem>
          <FormLabel>{{ t('finance.create.fields.currency') }}</FormLabel>
          <FormControl>
            <Input autocomplete="off" maxlength="3" class="uppercase" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <p
      v-if="total"
      class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 rounded-lg bg-primary/5 px-4 py-3"
      data-testid="expense-total-preview"
    >
      <span class="text-table text-muted-foreground">{{ t('finance.create.totalPreview') }}</span>
      <span class="min-w-0 text-base font-semibold wrap-anywhere tabular-nums">{{ total }}</span>
    </p>

    <div class="grid items-start gap-4 @2xl:grid-cols-3">
      <FormField v-slot="{ componentField }" name="incurred_date">
        <FormItem>
          <FormLabel
            >{{ t('finance.create.fields.incurredDate')
            }}<span class="text-destructive">*</span></FormLabel
          >
          <FormControl>
            <DatePicker
              :max="latest"
              class="w-full"
              data-testid="expense-incurred-date"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="due_date">
        <FormItem>
          <FormLabel>{{ t('finance.create.fields.dueDate') }}</FormLabel>
          <FormControl>
            <DatePicker
              :min="incurred || undefined"
              class="w-full"
              data-testid="expense-due-date"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="reference">
        <FormItem>
          <FormLabel>{{ t('finance.create.fields.reference') }}</FormLabel>
          <FormControl>
            <Input autocomplete="off" maxlength="100" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </div>
</template>
