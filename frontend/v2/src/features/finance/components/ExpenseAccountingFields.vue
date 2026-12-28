<script setup lang="ts">
import { computed } from 'vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { AUTO } from '../schemas'
import { AGENCY_PURPOSES, FUNDING_SOURCES, OWNER_SHARE_PURPOSES, isOwnerShare } from '../types'

/** Purpose and funding source: only what fits the bearer; automatic unless needed. */
const { t } = useI18n()
const bearer = useFieldValue<string>('bearer_type')
const share = computed(() => isOwnerShare(bearer.value ?? 'owner'))
const purposes = computed(() => (share.value ? OWNER_SHARE_PURPOSES : AGENCY_PURPOSES))
</script>

<template>
  <div class="grid items-start gap-4 @lg:grid-cols-2">
    <FormField v-slot="{ componentField }" name="purpose">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.purpose') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full" data-testid="expense-purpose">
              <SelectValue />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem :value="AUTO">{{ t('finance.create.automatic') }}</SelectItem>
            <SelectItem v-for="p in purposes" :key="p" :value="p">
              {{ t(`owners.expenses.purposes.${p}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-if="share" v-slot="{ componentField }" name="funded_by">
      <FormItem>
        <FormLabel>{{ t('finance.create.fields.fundedBy') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full" data-testid="expense-funded-by">
              <SelectValue />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem :value="AUTO">{{ t('finance.create.automatic') }}</SelectItem>
            <SelectItem v-for="f in FUNDING_SOURCES" :key="f" :value="f">
              {{ t(`owners.expenses.funding.${f}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
        <FormMessage />
      </FormItem>
    </FormField>
  </div>
</template>
