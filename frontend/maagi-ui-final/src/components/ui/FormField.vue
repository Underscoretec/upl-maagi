<script setup lang="ts">
import { computed } from 'vue'
import type { FieldContext } from 'vee-validate'

interface Props {
  label?: string
  required?: boolean
  error?: string
  helpText?: string
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  label: '',
  required: false,
  error: '',
  helpText: '',
  class: '',
})

const hasError = computed(() => !!props.error)
</script>

<template>
  <div :class="props.class">
    <label v-if="label" class="block text-sm font-medium text-zinc-700 mb-1.5">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>
    <slot :hasError="hasError" />
    <p v-if="error" class="text-sm text-red-500 mt-1">{{ error }}</p>
    <p v-else-if="helpText" class="text-xs text-muted-foreground mt-1">{{ helpText }}</p>
  </div>
</template>

