<script setup lang="ts">
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'

/** One choice among a few, shown side by side (layout, style, alignment). */
defineProps<{
  name: string
  label: string
  options: { value: string | number; label: string }[]
}>()
</script>

<template>
  <FormField v-slot="{ value, handleChange }" :name="name">
    <FormItem class="gap-1.5">
      <FormLabel class="text-xs text-muted-foreground">{{ label }}</FormLabel>
      <FormControl>
        <ToggleGroup
          type="single"
          :spacing="1"
          class="flex-wrap justify-start rounded-(--radius-button) bg-tab-bar p-1"
          :model-value="value"
          :aria-label="label"
          @update:model-value="(next) => next !== undefined && next !== '' && handleChange(next)"
        >
          <ToggleGroupItem
            v-for="option in options"
            :key="option.value"
            :value="option.value"
            class="h-7 rounded-(--radius-button) px-2.5 text-xs text-muted-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm"
            :data-testid="`${name}-${option.value}`"
          >
            {{ option.label }}
          </ToggleGroupItem>
        </ToggleGroup>
      </FormControl>
    </FormItem>
  </FormField>
</template>
