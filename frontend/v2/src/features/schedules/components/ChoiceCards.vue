<script setup lang="ts">
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

/** A radio group drawn as cards: a title and one line on what it does. */
defineProps<{
  modelValue: string
  label: string
  options: { value: string; title: string; hint: string; testid?: string }[]
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <RadioGroup
    :model-value="modelValue"
    :aria-label="label"
    class="grid gap-2 sm:grid-cols-2"
    @update:model-value="emit('update:modelValue', String($event))"
  >
    <label
      v-for="option in options"
      :key="option.value"
      class="flex cursor-pointer items-start justify-between gap-3 rounded-lg border p-3 has-focus-visible:ring-3 has-focus-visible:ring-ring/50 has-data-checked:border-primary has-data-checked:bg-primary/5 sm:last:odd:col-span-2"
    >
      <span class="grid gap-0.5">
        <span class="text-sm font-medium">{{ option.title }}</span>
        <span class="text-xs text-muted-foreground">{{ option.hint }}</span>
      </span>
      <RadioGroupItem :value="option.value" :data-testid="option.testid" />
    </label>
  </RadioGroup>
</template>
