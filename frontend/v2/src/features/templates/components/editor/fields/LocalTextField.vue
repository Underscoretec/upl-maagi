<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { LANGUAGES } from '../../../design/model'
import type { DocSpec } from '../../../design/spec'
import FieldTextarea from '../FieldTextarea.vue'

/**
 * A text the document prints, in each of its languages: the renter's language
 * decides which one is used. Left empty, the default wording is printed.
 */
defineProps<{
  name: string
  label: string
  /** Shown when empty: the default wording. */
  placeholder?: { en: string; fr: string }
  multiline?: boolean
  spec: DocSpec
}>()

const { t } = useI18n()
</script>

<template>
  <fieldset class="grid gap-2">
    <legend class="mb-1 text-xs text-muted-foreground">{{ label }}</legend>
    <FormField
      v-for="lang in LANGUAGES"
      :key="lang"
      v-slot="{ componentField }"
      :name="`${name}.${lang}`"
    >
      <FormItem class="gap-1">
        <FormLabel class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`templates.languages.${lang}`) }}
        </FormLabel>
        <FormControl>
          <FieldTextarea
            v-if="multiline"
            v-bind="componentField"
            :spec="spec"
            :placeholder="placeholder?.[lang]"
            :data-testid="`${name}.${lang}`"
          />
          <Input
            v-else
            v-bind="componentField"
            :placeholder="placeholder?.[lang]"
            autocomplete="off"
            :data-testid="`${name}.${lang}`"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
  </fieldset>
</template>
