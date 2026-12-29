<script setup lang="ts">
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

/** A choice from a longer list (font, size, margin). Values may be numbers. */
const props = defineProps<{
  name: string
  label: string
  options: { value: string | number; label: string }[]
}>()

/** Select works on strings: numbers go back as numbers. */
const back = (raw: unknown) => {
  const option = props.options.find((o) => String(o.value) === String(raw))
  return option?.value ?? raw
}
</script>

<template>
  <FormField v-slot="{ value, handleChange }" :name="name">
    <FormItem class="gap-1.5">
      <FormLabel class="text-xs text-muted-foreground">{{ label }}</FormLabel>
      <Select
        :model-value="value === undefined ? undefined : String(value)"
        @update:model-value="(next) => handleChange(back(next))"
      >
        <FormControl>
          <SelectTrigger class="w-full" :data-testid="name"><SelectValue /></SelectTrigger>
        </FormControl>
        <SelectContent>
          <SelectItem v-for="option in options" :key="option.value" :value="String(option.value)">
            {{ option.label }}
          </SelectItem>
        </SelectContent>
      </Select>
    </FormItem>
  </FormField>
</template>
