<script setup lang="ts">
import { computed, nextTick, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { Textarea } from '@/components/ui/textarea'
import { fieldOf, type DocSpec, type FieldDef } from '../../design/spec'
import FieldPicker from './FieldPicker.vue'

/**
 * A text of the document with {fields} in it: the picker inserts a field where
 * the cursor is; the preview shows its value. Unknown {names} are listed, as
 * they would print as typed.
 */
defineOptions({ inheritAttrs: false })
const props = defineProps<{ modelValue?: string; spec: DocSpec; rows?: number }>()
const emit = defineEmits<{ 'update:modelValue': [value: string]; blur: [event: FocusEvent] }>()

const { t } = useI18n()
const box = useTemplateRef<InstanceType<typeof Textarea>>('box')
const element = () => (box.value?.$el as HTMLTextAreaElement | undefined) ?? null

const unknown = computed(() => {
  const names = [...(props.modelValue ?? '').matchAll(/\{([a-zA-Z][\w.]*)\}/g)].map((m) => m[1]!)
  return [...new Set(names.filter((name) => !fieldOf(props.spec, name)))]
})
const unknownList = computed(() => unknown.value.map((name) => `{${name}}`).join(', '))

async function insert(field: FieldDef) {
  const value = props.modelValue ?? ''
  const el = element()
  const token = `{${field.key}}`
  const start = el?.selectionStart ?? value.length
  const end = el?.selectionEnd ?? value.length
  emit('update:modelValue', value.slice(0, start) + token + value.slice(end))
  await nextTick()
  if (el) {
    el.focus()
    el.setSelectionRange(start + token.length, start + token.length)
  }
}
</script>

<template>
  <div class="grid gap-1.5">
    <Textarea
      ref="box"
      v-bind="$attrs"
      :model-value="modelValue"
      :rows="rows ?? 3"
      class="font-normal"
      @update:model-value="(value) => emit('update:modelValue', String(value))"
      @blur="(event: FocusEvent) => emit('blur', event)"
    />
    <div class="flex flex-wrap items-center justify-between gap-2">
      <FieldPicker :fields="spec.fields" size="xs" @pick="insert" />
      <p v-if="unknown.length" class="text-xs text-warning" role="status">
        {{ t('templates.fields.unknown', { names: unknownList }) }}
      </p>
    </div>
  </div>
</template>
