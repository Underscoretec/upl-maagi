<script setup lang="ts">
/** DsInput: 44 px text input. Standalone (pass id / aria-label) or inside DsField (auto-wired). */
import { computed, inject } from 'vue'
import { DS_FIELD_KEY, type DsFieldContext } from './types'

defineOptions({ inheritAttrs: false })
const props = withDefaults(
  defineProps<{ modelValue?: string | number | null; type?: string; invalid?: boolean; size?: 'sm' | 'md'; id?: string }>(),
  { modelValue: '', type: 'text', invalid: false, size: 'md' },
)
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const field = inject<DsFieldContext | null>(DS_FIELD_KEY, null)
const inputId = computed(() => props.id ?? field?.id)
const isInvalid = computed(() => props.invalid || !!field?.invalid)
</script>

<template>
  <input
    :id="inputId"
    :type="type"
    :value="modelValue ?? ''"
    :aria-invalid="isInvalid || undefined"
    :aria-describedby="field?.describedBy"
    class="ds-input block w-full rounded-lg border bg-white px-3 text-body text-ink placeholder-secondary-400 transition-colors focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:bg-secondary-50 disabled:text-secondary-500"
    :class="[
      size === 'md' ? 'h-control' : 'h-control-sm',
      isInvalid
        ? 'border-danger-400 focus:border-danger-500 focus:ring-danger-500/30'
        : 'border-line focus:border-primary-500 focus:ring-primary-500/30',
    ]"
    v-bind="$attrs"
    @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
  />
</template>
