<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { Braces } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import type { FieldDef, FieldGroup } from '../../design/spec'

/** "Insert a field": the document's data, searchable, by group. */
const props = defineProps<{ fields: FieldDef[]; size?: 'sm' | 'xs'; buttonLabel?: string }>()
const emit = defineEmits<{ pick: [field: FieldDef] }>()

const { t, locale } = useI18n()
const open = shallowRef(false)

const ORDER: FieldGroup[] = [
  'document',
  'renter',
  'owner',
  'property',
  'lease',
  'amounts',
  'payment',
  'agency',
  'other',
]
const tokenOf = (field: FieldDef) => `{${field.key}}`
const fieldLabel = (field: FieldDef) =>
  locale.value.startsWith('fr') ? field.label.fr : field.label.en
const groups = computed(() =>
  ORDER.map((group) => ({ group, fields: props.fields.filter((f) => f.group === group) })).filter(
    (g) => g.fields.length,
  ),
)

function pick(field: FieldDef) {
  open.value = false
  emit('pick', field)
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        type="button"
        variant="outline"
        :size="size ?? 'sm'"
        shape="pill"
        data-testid="template-field-picker"
      >
        <Braces aria-hidden="true" />
        {{ buttonLabel ?? t('templates.fields.insert') }}
      </Button>
    </PopoverTrigger>
    <PopoverContent class="w-80 p-0" align="start">
      <Command>
        <CommandInput :placeholder="t('templates.fields.search')" />
        <CommandList class="max-h-72">
          <CommandEmpty>{{ t('templates.fields.none') }}</CommandEmpty>
          <CommandGroup
            v-for="g in groups"
            :key="g.group"
            :heading="t(`templates.fields.groups.${g.group}`)"
          >
            <CommandItem
              v-for="field in g.fields"
              :key="field.key"
              :value="`${fieldLabel(field)} ${field.key}`"
              :data-testid="`template-field-${field.key}`"
              @select="pick(field)"
            >
              <span class="min-w-0 flex-1 truncate">{{ fieldLabel(field) }}</span>
              <code class="text-xs text-muted-foreground">{{ tokenOf(field) }}</code>
            </CommandItem>
          </CommandGroup>
        </CommandList>
      </Command>
    </PopoverContent>
  </Popover>
</template>
