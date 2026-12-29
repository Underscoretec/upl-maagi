<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, ArrowUp, X } from '@lucide/vue'
import { useFieldArray } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import type { LocalText } from '../../../design/model'
import type { FieldDef } from '../../../design/spec'
import FieldPicker from '../FieldPicker.vue'

/**
 * Which fields (or columns) a section prints, and in which order: tick to show,
 * arrows to move, × to take a field out; "Insert a field" adds one when the
 * section may print any field of the document.
 */
const props = defineProps<{
  name: string
  label: string
  /** What can be listed: the document's fields, or a table's columns. */
  options: { key: string; label: LocalText }[]
  /** Fields the picker may add (details boxes); none keeps the list fixed. */
  addable?: FieldDef[]
}>()

const { t, locale } = useI18n()
const { fields, move, remove, push, update } = useFieldArray<{ key: string; visible: boolean }>(
  () => props.name,
)

const labelOf = (key: string) => {
  const option = props.options.find((o) => o.key === key)
  if (!option) return key
  return locale.value.startsWith('fr') ? option.label.fr : option.label.en
}

const remaining = computed(() =>
  (props.addable ?? []).filter((field) => !fields.value.some((f) => f.value.key === field.key)),
)

function add(field: FieldDef) {
  push({ key: field.key, visible: true })
}
</script>

<template>
  <div class="grid gap-2">
    <p class="text-xs text-muted-foreground">{{ label }}</p>
    <ul v-if="fields.length" class="divide-y rounded-md border">
      <li
        v-for="(field, index) in fields"
        :key="field.key"
        class="flex items-center gap-2 py-1 pr-1 pl-2.5"
      >
        <label class="flex min-h-8 min-w-0 flex-1 items-center gap-2.5 text-sm">
          <Checkbox
            :model-value="field.value.visible"
            :data-testid="`${name}-${field.value.key}`"
            @update:model-value="(v) => update(index, { ...field.value, visible: v === true })"
          />
          <span class="truncate" :class="!field.value.visible && 'text-muted-foreground'">
            {{ labelOf(field.value.key) }}
          </span>
        </label>
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          :disabled="index === 0"
          :aria-label="t('templates.editor.moveUp')"
          @click="move(index, index - 1)"
        >
          <ArrowUp aria-hidden="true" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          :disabled="index === fields.length - 1"
          :aria-label="t('templates.editor.moveDown')"
          @click="move(index, index + 1)"
        >
          <ArrowDown aria-hidden="true" />
        </Button>
        <Button
          v-if="addable"
          type="button"
          variant="ghost"
          size="icon-xs"
          :aria-label="t('templates.editor.removeField', { name: labelOf(field.value.key) })"
          @click="remove(index)"
        >
          <X aria-hidden="true" />
        </Button>
      </li>
    </ul>
    <p v-else class="text-sm text-muted-foreground">{{ t('templates.editor.noFields') }}</p>
    <FieldPicker v-if="addable && remaining.length" :fields="remaining" size="xs" @pick="add" />
  </div>
</template>
