<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import PhoneInput from '@/components/PhoneInput.vue'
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

/**
 * One labelled field of the renter form. `options` makes it a select, which
 * also offers "Not set" unless `required`.
 */
defineProps<{
  name: string
  label: string
  type?: 'text' | 'email' | 'tel' | 'date'
  options?: { value: string; label: string }[]
  required?: boolean
  placeholder?: string
  max?: string
  /** Shown but not changeable (a select only). */
  disabled?: boolean
  description?: string
  /** What a select shows while the field is still empty. */
  defaultValue?: string
}>()

const { t } = useI18n()
/** A select item cannot have an empty value: this one stands for "". */
const NONE = '__none__'
</script>

<template>
  <FormField v-slot="{ componentField }" :name="name">
    <FormItem class="content-start">
      <FormLabel>{{ label }}</FormLabel>
      <Select
        v-if="options"
        :disabled="disabled"
        :model-value="componentField.modelValue || defaultValue || (required ? undefined : NONE)"
        @update:model-value="componentField['onUpdate:modelValue']?.($event === NONE ? '' : $event)"
      >
        <FormControl>
          <SelectTrigger class="w-full" :data-testid="`renter-select-${name}`">
            <SelectValue />
          </SelectTrigger>
        </FormControl>
        <SelectContent>
          <SelectItem v-if="!required" :value="NONE">{{ t('renters.edit.notSet') }}</SelectItem>
          <SelectItem v-for="option in options" :key="option.value" :value="option.value">
            {{ option.label }}
          </SelectItem>
        </SelectContent>
      </Select>
      <FormControl v-else>
        <PhoneInput v-if="type === 'tel'" v-bind="componentField" />
        <DatePicker v-else-if="type === 'date'" v-bind="componentField" :max="max" />
        <Input
          v-else
          v-bind="componentField"
          :type="type ?? 'text'"
          :placeholder="placeholder"
          autocomplete="off"
        />
      </FormControl>
      <FormDescription v-if="description">{{ description }}</FormDescription>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
