<script setup lang="ts">
import { ArrowDown, ArrowUp, Columns3 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { moveColumn, type OptionalOwnerColumn, type OwnerColumnPrefs } from '../columns'

/** "Columns": show, hide and reorder the table's columns (maagi-ui's columns drawer). */
const props = defineProps<{ prefs: OwnerColumnPrefs }>()
const emit = defineEmits<{ save: [prefs: OwnerColumnPrefs]; reset: [] }>()
const { t } = useI18n()

function toggle(column: OptionalOwnerColumn, on: boolean | 'indeterminate') {
  const visible = props.prefs.visible.filter((c) => c !== column)
  emit('save', { ...props.prefs, visible: on === true ? [...visible, column] : visible })
}
function move(column: OptionalOwnerColumn, delta: -1 | 1) {
  emit('save', { ...props.prefs, order: moveColumn(props.prefs.order, column, delta) })
}
</script>

<template>
  <Popover>
    <PopoverTrigger as-child>
      <ToolbarButton data-testid="owner-columns">
        <Columns3 />
        {{ t('owners.columnsMenu.title') }}
      </ToolbarButton>
    </PopoverTrigger>
    <PopoverContent align="end" class="w-72 p-2" data-testid="owner-columns-menu">
      <p class="px-2 pt-1 pb-2 text-xs text-muted-foreground">{{ t('owners.columnsMenu.hint') }}</p>
      <ul class="grid gap-0.5">
        <li class="flex h-9 items-center gap-2 px-2 text-sm text-muted-foreground">
          <Checkbox :model-value="true" disabled :aria-label="t('owners.columns.name')" />
          {{ t('owners.columns.name') }}
        </li>
        <li
          v-for="(column, index) in prefs.order"
          :key="column"
          class="flex h-9 items-center gap-2 rounded-md px-2 hover:bg-muted/50"
          :data-testid="`owner-column-${column}`"
        >
          <Checkbox
            :id="`owner-column-${column}-toggle`"
            :model-value="prefs.visible.includes(column)"
            @update:model-value="toggle(column, $event)"
          />
          <Label :for="`owner-column-${column}-toggle`" class="flex-1 font-normal">
            {{ t(`owners.columns.${column}`) }}
          </Label>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            :disabled="index === 0"
            :aria-label="t('owners.columnsMenu.up', { column: t(`owners.columns.${column}`) })"
            @click="move(column, -1)"
          >
            <ArrowUp />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            :disabled="index === prefs.order.length - 1"
            :aria-label="t('owners.columnsMenu.down', { column: t(`owners.columns.${column}`) })"
            @click="move(column, 1)"
          >
            <ArrowDown />
          </Button>
        </li>
      </ul>
      <div class="mt-1 border-t px-1 pt-2">
        <Button type="button" variant="ghost" size="sm" data-testid="owner-columns-reset" @click="emit('reset')">
          {{ t('owners.columnsMenu.reset') }}
        </Button>
      </div>
    </PopoverContent>
  </Popover>
</template>
