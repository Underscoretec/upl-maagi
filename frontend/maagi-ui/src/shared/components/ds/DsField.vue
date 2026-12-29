<script setup lang="ts">
/**
 * DsField: label + control + hint/error. Provides id / aria-describedby / invalid to a nested DsInput.
 * For controls that do not inject (e.g. SelectMenu) use the scoped slot: { id, describedBy, invalid }.
 */
import { computed, provide, useId } from 'vue'
import { DS_FIELD_KEY, type DsFieldContext } from './types'

const props = defineProps<{ label: string; hint?: string; error?: string; required?: boolean; id?: string }>()

const uid = useId()
const id = computed(() => props.id ?? `ds-field-${uid}`)
const hintId = computed(() => `${id.value}-hint`)
const errorId = computed(() => `${id.value}-error`)
const describedBy = computed(() => (props.error ? errorId.value : props.hint ? hintId.value : undefined))
const invalid = computed(() => !!props.error)

provide(DS_FIELD_KEY, {
  get id() { return id.value },
  get describedBy() { return describedBy.value },
  get invalid() { return invalid.value },
} satisfies DsFieldContext)
</script>

<template>
  <div class="min-w-0">
    <label :for="id" class="mb-1.5 block text-small font-medium text-secondary-700">
      {{ label }}<span v-if="required" class="ml-0.5 text-danger-600" aria-hidden="true">*</span>
    </label>
    <slot :id="id" :described-by="describedBy" :invalid="invalid" />
    <p v-if="error" :id="errorId" class="mt-1.5 text-caption font-normal text-danger-700" role="alert">{{ error }}</p>
    <p v-else-if="hint" :id="hintId" class="mt-1.5 text-caption font-normal text-secondary-500">{{ hint }}</p>
  </div>
</template>
