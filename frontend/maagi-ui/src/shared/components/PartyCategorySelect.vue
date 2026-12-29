<template>
  <select
    :value="modelValue"
    class="input"
    :disabled="loading && options.length === 0"
    @change="onChange"
  >
    <option v-for="opt in options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
  </select>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import { usePartyCategories, type PartyRole } from '@/composables/usePartyCategories'

defineOptions({ inheritAttrs: true })

const props = defineProps<{
  role: PartyRole
  modelValue: string
}>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

// A stored legacy value stays selectable so editing never drops it.
const current = computed(() => props.modelValue)
const { options, loading } = usePartyCategories(props.role, toRef(() => current.value))

function onChange(e: Event) {
  emit('update:modelValue', (e.target as HTMLSelectElement).value)
}
</script>
