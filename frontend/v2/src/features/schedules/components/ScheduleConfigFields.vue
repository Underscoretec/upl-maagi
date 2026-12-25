<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import {
  TagsInput,
  TagsInputInput,
  TagsInputItem,
  TagsInputItemDelete,
  TagsInputItemText,
} from '@/components/ui/tags-input'
import type { ConfigInput } from '../config'
import { label } from '../display'

/** The settings of the chosen schedule type, one field per entry of its config_schema. */
defineProps<{ inputs: ConfigInput[]; descriptions: Record<string, string> }>()

const { t, te } = useI18n()
const name = (input: ConfigInput) => label(t, te, 'config', input.name)
const option = (value: string) => label(t, te, 'options', value, value)

const toggle = (selected: unknown, value: string, on: boolean) => {
  const list = Array.isArray(selected) ? (selected as string[]) : []
  return on ? [...list, value] : list.filter((v) => v !== value)
}
</script>

<template>
  <FormField
    v-for="input in inputs"
    :key="input.name"
    v-slot="{ value, handleChange, componentField }"
    :name="`config.${input.name}`"
  >
    <FormItem :data-testid="`config-${input.name}`">
      <div v-if="input.kind === 'boolean'" class="flex items-center justify-between gap-3">
        <FormLabel>{{ name(input) }}</FormLabel>
        <FormControl>
          <Switch :model-value="value === true" @update:model-value="handleChange" />
        </FormControl>
      </div>
      <template v-else>
        <FormLabel>
          {{ name(input) }}
          <span v-if="input.required" class="text-destructive" aria-hidden="true">*</span>
        </FormLabel>

        <FormControl v-if="input.kind === 'multi'">
          <div role="group" :aria-label="name(input)" class="flex flex-wrap gap-x-4 gap-y-2">
            <label
              v-for="choice in input.options"
              :key="choice"
              class="flex min-h-6 items-center gap-2"
            >
              <Checkbox
                :model-value="(value as string[] | undefined)?.includes(choice) ?? false"
                @update:model-value="handleChange(toggle(value, choice, $event === true))"
              />
              <span>{{ option(choice) }}</span>
            </label>
          </div>
        </FormControl>

        <FormControl v-else-if="input.kind === 'list'">
          <TagsInput
            :model-value="(value as string[] | undefined) ?? []"
            :delimiter="/[\s,;]+/"
            add-on-paste
            add-on-blur
            add-on-tab
            @update:model-value="handleChange($event.map(String))"
          >
            <TagsInputItem
              v-for="item in (value as string[] | undefined) ?? []"
              :key="item"
              :value="item"
              class="h-7 max-w-full gap-1 pl-2"
            >
              <TagsInputItemText class="truncate px-0" />
              <TagsInputItemDelete
                class="rounded-sm p-0.5 hover:bg-foreground/10"
                :aria-label="t('schedules.form.removeValue', { value: item })"
              />
            </TagsInputItem>
            <TagsInputInput class="h-7 min-w-32" :placeholder="t('schedules.form.addValue')" />
          </TagsInput>
        </FormControl>

        <FormControl v-else-if="input.kind === 'select'">
          <NativeSelect
            class="w-full"
            :model-value="value"
            @update:model-value="handleChange($event)"
          >
            <NativeSelectOption v-if="!input.required" value="">
              {{ t('schedules.form.default') }}
            </NativeSelectOption>
            <NativeSelectOption v-for="choice in input.options" :key="choice" :value="choice">
              {{ option(choice) }}
            </NativeSelectOption>
          </NativeSelect>
        </FormControl>

        <FormControl v-else-if="input.kind === 'date'">
          <DatePicker :model-value="value as string" @update:model-value="handleChange" />
        </FormControl>

        <FormControl v-else>
          <Input
            v-bind="componentField"
            :inputmode="input.kind === 'integer' ? 'numeric' : undefined"
          />
        </FormControl>
      </template>
      <FormDescription v-if="descriptions[input.name]">
        {{ descriptions[input.name] }}
      </FormDescription>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
