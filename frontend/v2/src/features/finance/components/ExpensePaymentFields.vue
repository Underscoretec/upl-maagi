<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { listPaymentMethods, paymentKeys } from '@/features/payments/api'
import { financeKeys, searchVendors } from '../api'
import { useExpenseNames } from '../composables/useExpenseNames'
import { useServerSearch } from '@/composables/useServerSearch'
import { RECIPIENT_TYPES } from '../types'
import SearchPicker from '@/components/SearchPicker.vue'

/**
 * Who was paid and how, all optional. Picking a vendor names them as the
 * recipient, unless someone else was already chosen.
 */
const { t, locale } = useI18n()

const vendorId = useFieldValue<string>('vendor_id')
const recipientType = useFieldValue<string>('recipient_type')
const setVendor = useSetFieldValue<string>('vendor_id')
const setRecipientType = useSetFieldValue<string>('recipient_type')
const setRecipientName = useSetFieldValue<string>('recipient_name')

const { term, open, query, items } = useServerSearch(financeKeys.vendorOptions, searchVendors)
const options = computed(() => items.value.map((v) => ({ id: v.id, label: v.display_name })))
const names = useExpenseNames()
const selected = computed(() => names[vendorId.value ?? ''] ?? '')

function choose(id: string) {
  const name = items.value.find((v) => v.id === id)?.display_name ?? ''
  if (name) names[id] = name
  setVendor(id)
  if (!recipientType.value || recipientType.value === 'vendor') {
    setRecipientType(id ? 'vendor' : '')
    setRecipientName(name)
  }
}

const methods = useQuery({
  queryKey: paymentKeys.methods,
  queryFn: ({ signal }) => listPaymentMethods(signal),
  staleTime: 5 * 60_000,
})
</script>

<template>
  <div class="grid items-start gap-4 @lg:grid-cols-2">
    <FormField name="vendor_id">
      <FormItem class="@lg:col-span-2">
        <FormLabel>{{ t('finance.create.fields.vendor') }}</FormLabel>
        <FormControl>
          <SearchPicker
            v-model:term="term"
            v-model:open="open"
            :selected="selected"
            :label="t('finance.create.fields.vendor')"
            :placeholder="t('finance.create.picker.vendorPlaceholder')"
            :options="options"
            :loading="query.isPending.value"
            :failed="query.isError.value"
            data-testid="expense-vendor"
            @choose="choose"
            @clear="choose('')"
            @retry="query.refetch()"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <FormField v-slot="{ value, handleChange }" name="channel">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.channel') }}</FormLabel>
        <Select
          :model-value="value || 'none'"
          @update:model-value="handleChange($event === 'none' ? '' : $event)"
        >
          <FormControl>
            <SelectTrigger class="w-full" data-testid="expense-channel">
              <SelectValue />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem value="none">{{ t('finance.create.none') }}</SelectItem>
            <SelectItem v-for="m in methods.data.value ?? []" :key="m.code" :value="m.code">
              {{ (locale.startsWith('fr') ? m.label_fr : m.label_en) || m.code }}
            </SelectItem>
          </SelectContent>
        </Select>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-slot="{ componentField }" name="channel_detail">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.channelDetail') }}</FormLabel>
        <FormControl
          ><Input autocomplete="off" maxlength="100" v-bind="componentField"
        /></FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-slot="{ componentField }" name="payment_reference">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.paymentReference') }}</FormLabel>
        <FormControl
          ><Input autocomplete="off" maxlength="120" v-bind="componentField"
        /></FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <FormField v-slot="{ value, handleChange }" name="recipient_type">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.recipientType') }}</FormLabel>
        <Select
          :model-value="value || 'none'"
          @update:model-value="handleChange($event === 'none' ? '' : $event)"
        >
          <FormControl>
            <SelectTrigger class="w-full" data-testid="expense-recipient-type">
              <SelectValue />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem value="none">{{ t('finance.create.none') }}</SelectItem>
            <SelectItem v-for="r in RECIPIENT_TYPES" :key="r" :value="r">
              {{ t(`finance.create.recipients.${r}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-if="recipientType" v-slot="{ componentField }" name="recipient_name">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.recipientName') }}</FormLabel>
        <FormControl
          ><Input
            autocomplete="off"
            maxlength="200"
            data-testid="expense-recipient-name"
            v-bind="componentField"
        /></FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
  </div>
</template>
