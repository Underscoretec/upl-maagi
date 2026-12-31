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
 * One labelled form field (inside a parent's useForm): a text, email, phone or
 * date input, or with `options` a select, which also offers "Not set" unless
 * `required`.
 */
defineProps<{
  name: string
  /** data-testid of the input (default: field-<name>). */
  testid?: string
  label: string
  type?: 'text' | 'email' | 'tel' | 'date'
  options?: { value: string; label: string }[]
  required?: boolean
  placeholder?: string
  max?: string
  /** Shown but not changeable (a select only). */
  disabled?: boolean
  description?: string
}>()

const { t } = useI18n()
/** A select item cannot have an empty value: this one stands for "". */
const NONE = '__none__'
</script>

<template>
  <FormField v-slot="{ componentField }" :name="name">
    <!-- A long chosen option is cut off, it does not widen the form or dialog. -->
    <FormItem class="min-w-0 grid-cols-[minmax(0,1fr)] content-start">
      <FormLabel>{{ label }}</FormLabel>
      <Select
        v-if="options"
        :disabled="disabled"
        :model-value="componentField.modelValue || (required ? undefined : NONE)"
        @update:model-value="componentField['onUpdate:modelValue']?.($event === NONE ? '' : $event)"
      >
        <FormControl>
          <SelectTrigger class="w-full" :data-testid="testid ?? `field-${name}`">
            <SelectValue :placeholder="placeholder" />
          </SelectTrigger>
        </FormControl>
        <SelectContent>
          <SelectItem v-if="!required" :value="NONE">{{ t('common.notSet') }}</SelectItem>
          <SelectItem v-for="option in options" :key="option.value" :value="option.value">
            {{ option.label }}
          </SelectItem>
        </SelectContent>
      </Select>
      <FormControl v-else>
        <PhoneInput
          v-if="type === 'tel'"
          v-bind="componentField"
          :data-testid="testid ?? `field-${name}`"
        />
        <DatePicker
          v-else-if="type === 'date'"
          v-bind="componentField"
          :max="max"
          :data-testid="testid ?? `field-${name}`"
        />
        <Input
          v-else
          v-bind="componentField"
          :type="type ?? 'text'"
          :placeholder="placeholder"
          autocomplete="off"
          :aria-required="required || undefined"
          :data-testid="testid ?? `field-${name}`"
        />
      </FormControl>
      <FormDescription v-if="description">{{ description }}</FormDescription>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
