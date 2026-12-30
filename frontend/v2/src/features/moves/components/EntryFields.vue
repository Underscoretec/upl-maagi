<script setup lang="ts">
import { Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { CODE_MAX, UNIT_MAX } from '../configure'

/** One row of a checklist list: its code, a meter's unit, and the words to show. */
defineProps<{
  /** The row's path in the form: "meters[0]". */
  name: string
  /** What the row is, for screen readers: "Meter 1". */
  row: string
  unit?: boolean
}>()
const emit = defineEmits<{ remove: [] }>()

const { t } = useI18n()
</script>

<template>
  <div
    class="grid items-start gap-2"
    :class="
      unit
        ? 'grid-cols-[minmax(0,1fr)_4.5rem_auto] sm:grid-cols-[minmax(0,1fr)_4.5rem_minmax(0,1fr)_auto]'
        : 'grid-cols-[minmax(0,1fr)_minmax(0,1.5fr)_auto]'
    "
    data-testid="checklist-row"
  >
    <FormField v-slot="{ componentField }" :name="`${name}.code`">
      <FormItem>
        <FormControl>
          <Input
            v-bind="componentField"
            :maxlength="CODE_MAX"
            :placeholder="t('moves.configure.code')"
            :aria-label="t('moves.configure.codeOf', { row })"
            autocomplete="off"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-if="unit" v-slot="{ componentField }" :name="`${name}.unit`">
      <FormItem>
        <FormControl>
          <Input
            v-bind="componentField"
            :maxlength="UNIT_MAX"
            :placeholder="t('moves.records.unit')"
            :aria-label="t('moves.configure.unitOf', { row })"
            autocomplete="off"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-slot="{ componentField }" :name="`${name}.label`">
      <FormItem :class="unit && 'order-last col-span-2 sm:order-none sm:col-span-1'">
        <FormControl>
          <Input
            v-bind="componentField"
            :maxlength="CODE_MAX"
            :placeholder="t('moves.configure.label')"
            :aria-label="t('moves.configure.labelOf', { row })"
            autocomplete="off"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      class="mt-0.5 text-muted-foreground"
      :aria-label="t('moves.configure.remove', { row })"
      @click="emit('remove')"
    >
      <Trash2 aria-hidden="true" />
    </Button>
  </div>
</template>
