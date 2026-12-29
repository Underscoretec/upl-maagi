<script setup lang="ts">
import { FormControl, FormDescription, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Switch } from '@/components/ui/switch'

/** An on/off option of a section. */
defineProps<{ name: string; label: string; description?: string }>()
</script>

<template>
  <FormField v-slot="{ value, handleChange }" :name="name" type="checkbox">
    <FormItem class="flex min-h-9 flex-row items-center justify-between gap-3">
      <div class="grid gap-0.5">
        <FormLabel class="text-sm font-normal">{{ label }}</FormLabel>
        <FormDescription v-if="description" class="text-xs">{{ description }}</FormDescription>
      </div>
      <FormControl>
        <Switch :model-value="!!value" :data-testid="name" @update:model-value="handleChange" />
      </FormControl>
    </FormItem>
  </FormField>
</template>
