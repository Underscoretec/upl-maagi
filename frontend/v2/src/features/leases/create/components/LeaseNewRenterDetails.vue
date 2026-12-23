<script setup lang="ts">
import { useFieldValue } from 'vee-validate'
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
import { isPersonType } from '@/features/renters/types'
import { ID_KINDS, TITLES } from '../options'

/** A new renter's optional details: title, identity, and an organisation's registration. */
const { t } = useI18n()
const kind = useFieldValue<string>('new_renter.renter_type')
</script>

<template>
  <div class="grid items-start gap-4 sm:grid-cols-2">
    <FormField v-slot="{ componentField }" name="new_renter.salutation">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.title') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full">
              <SelectValue :placeholder="t('leases.form.newRenter.none')" />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem v-for="value in TITLES" :key="value" :value="value">
              {{ t(`leases.form.newRenter.titles.${value}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </FormItem>
    </FormField>
    <template v-if="!isPersonType(kind)">
      <FormField v-slot="{ componentField }" name="new_renter.registration_number">
        <FormItem>
          <FormLabel>{{ t('leases.form.newRenter.registration') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="new_renter.contact_person_name">
        <FormItem>
          <FormLabel>{{ t('leases.form.newRenter.contact') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </template>
    <FormField v-slot="{ componentField }" name="new_renter.id_type">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.idType') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full">
              <SelectValue :placeholder="t('leases.form.newRenter.none')" />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem v-for="value in ID_KINDS" :key="value" :value="value">
              {{ t(`leases.form.newRenter.idTypes.${value}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </FormItem>
    </FormField>
    <FormField v-slot="{ componentField }" name="new_renter.id_number">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.idNumber') }}</FormLabel>
        <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
  </div>
</template>
