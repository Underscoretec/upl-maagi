<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Plus, Trash2 } from '@lucide/vue'
import { useFieldArray, useFormValues } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { CODE_MAX, type ChecklistValues, type Entry } from '../configure'
import EntryFields from './EntryFields.vue'

/** One room, folding to its name; its items stay in the form while folded. */
const props = defineProps<{ index: number; open: boolean }>()
const emit = defineEmits<{ toggle: []; remove: [] }>()

const { t, te } = useI18n()
const values = useFormValues<ChecklistValues>()
const { fields, push, remove } = useFieldArray<Entry>(() => `rooms[${props.index}].items`)

const room = computed(() => values.value.rooms?.[props.index])
const name = computed(() => {
  const code = room.value?.code.trim() ?? ''
  if (room.value?.label.trim()) return room.value.label.trim()
  if (code && te(`moves.condition.areas.${code}`)) return t(`moves.condition.areas.${code}`)
  return code || t('moves.configure.newRoom')
})
</script>

<template>
  <div class="min-w-0 rounded-xl border" data-testid="checklist-room">
    <div class="flex items-center gap-2 bg-muted/50 p-2">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="min-w-0 flex-1 justify-start text-sm font-semibold"
        :aria-expanded="open"
        data-testid="room-toggle"
        @click="emit('toggle')"
      >
        <ChevronDown
          class="motion-safe:transition-transform"
          :class="!open && '-rotate-90'"
          aria-hidden="true"
        />
        <span class="truncate">{{ name }}</span>
        <Badge variant="outline" class="bg-background">{{
          t('moves.configure.items', fields.length)
        }}</Badge>
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        class="text-muted-foreground"
        :aria-label="t('moves.configure.remove', { row: name })"
        @click="emit('remove')"
      >
        <Trash2 aria-hidden="true" />
      </Button>
    </div>
    <div v-show="open" class="grid grid-cols-1 gap-2 p-3">
      <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.5fr)] gap-2">
        <FormField v-slot="{ componentField }" :name="`rooms[${index}].code`">
          <FormItem>
            <FormControl>
              <Input
                v-bind="componentField"
                :maxlength="CODE_MAX"
                :placeholder="t('moves.configure.roomCode')"
                :aria-label="t('moves.configure.codeOf', { row: name })"
                autocomplete="off"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`rooms[${index}].label`">
          <FormItem>
            <FormControl>
              <Input
                v-bind="componentField"
                :maxlength="CODE_MAX"
                :placeholder="t('moves.configure.label')"
                :aria-label="t('moves.configure.labelOf', { row: name })"
                autocomplete="off"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
      <div class="grid grid-cols-1 gap-2 sm:pl-4">
        <EntryFields
          v-for="(field, at) in fields"
          :key="field.key"
          :name="`rooms[${index}].items[${at}]`"
          :row="`${name} · ${t('moves.configure.item', { number: at + 1 })}`"
          @remove="remove(at)"
        />
        <p v-if="!fields.length" class="text-xs text-destructive" role="alert">
          {{ t('moves.configure.validation.noItems') }}
        </p>
        <Button
          type="button"
          variant="link"
          size="sm"
          class="h-auto justify-self-start p-0"
          data-testid="room-add-item"
          @click="push({ code: '', label: '' })"
        >
          <Plus aria-hidden="true" />{{ t('moves.configure.addItem') }}
        </Button>
      </div>
    </div>
  </div>
</template>
