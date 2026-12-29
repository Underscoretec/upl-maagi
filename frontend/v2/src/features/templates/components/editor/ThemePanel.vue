<script setup lang="ts">
import { useFormValues } from 'vee-validate'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  COLOUR_SOURCES,
  CORNERS,
  DATE_FORMATS,
  DENSITIES,
  FONTS,
  type TemplateDesign,
} from '../../design/model'
import { PRESET_THEMES } from '../../design/presets'
import type { DocSpec } from '../../design/spec'
import ChoiceField from './fields/ChoiceField.vue'
import LocalTextField from './fields/LocalTextField.vue'
import SelectField from './fields/SelectField.vue'
import SwitchField from './fields/SwitchField.vue'

/** The look of the whole document: type, colour, spacing, page, dates, watermark. */
defineProps<{
  spec: DocSpec
  brandColours: Partial<Record<'primary' | 'secondary' | 'accent', string>>
}>()

const { t } = useI18n()
const values = useFormValues<TemplateDesign>()
const theme = computed(() => values.value.theme ?? PRESET_THEMES.modern)

const choices = (group: string, list: readonly (string | number)[]) =>
  list.map((value) => ({ value, label: t(`templates.options.${group}.${value}`) }))
const SIZES = [8.5, 9, 9.5, 10, 10.5, 11, 12]
const MARGINS = [8, 10, 12, 15, 18, 20, 25]
const OPACITIES = [0.05, 0.08, 0.12, 0.18, 0.25]
</script>

<template>
  <div class="grid gap-4" data-testid="template-theme-panel">
    <SelectField
      name="theme.font"
      :label="t('templates.theme.font')"
      :options="choices('font', FONTS)"
    />
    <SelectField
      name="theme.fontSize"
      :label="t('templates.theme.fontSize')"
      :options="SIZES.map((v) => ({ value: v, label: t('templates.theme.points', { n: v }) }))"
    />

    <div class="grid gap-2">
      <ChoiceField
        name="theme.colour"
        :label="t('templates.theme.colour')"
        :options="choices('colour', COLOUR_SOURCES)"
      />
      <div class="flex flex-wrap gap-2" aria-hidden="true">
        <span
          v-for="source in ['primary', 'secondary', 'accent'] as const"
          :key="source"
          class="flex items-center gap-1.5 text-xs text-muted-foreground"
        >
          <span
            class="size-3.5 rounded-full border"
            :style="{ backgroundColor: brandColours[source] || 'transparent' }"
          />
          {{ t(`templates.options.colour.${source}`) }}
        </span>
      </div>
      <FormField
        v-if="theme.colour === 'custom'"
        v-slot="{ componentField }"
        name="theme.customColour"
      >
        <FormItem class="gap-1.5">
          <FormLabel class="text-xs text-muted-foreground">{{
            t('templates.theme.customColour')
          }}</FormLabel>
          <div class="flex items-center gap-2">
            <FormControl>
              <Input
                v-bind="componentField"
                class="w-32 font-mono"
                autocomplete="off"
                data-testid="theme.customColour"
              />
            </FormControl>
            <span
              class="size-8 shrink-0 rounded-sm border"
              :style="{ backgroundColor: theme.customColour }"
              aria-hidden="true"
            />
          </div>
          <FormMessage />
        </FormItem>
      </FormField>
      <p class="text-xs text-muted-foreground">{{ t('templates.theme.colourHint') }}</p>
    </div>

    <FormField v-slot="{ componentField }" name="theme.textColour">
      <FormItem class="gap-1.5">
        <FormLabel class="text-xs text-muted-foreground">{{
          t('templates.theme.textColour')
        }}</FormLabel>
        <div class="flex items-center gap-2">
          <FormControl>
            <Input
              v-bind="componentField"
              class="w-32 font-mono"
              autocomplete="off"
              data-testid="theme.textColour"
            />
          </FormControl>
          <span
            class="size-8 shrink-0 rounded-sm border"
            :style="{ backgroundColor: theme.textColour }"
            aria-hidden="true"
          />
        </div>
        <FormMessage />
      </FormItem>
    </FormField>

    <ChoiceField
      name="theme.density"
      :label="t('templates.theme.density')"
      :options="choices('density', DENSITIES)"
    />
    <ChoiceField
      name="theme.corners"
      :label="t('templates.theme.corners')"
      :options="choices('corners', CORNERS)"
    />
    <SelectField
      name="theme.margin"
      :label="t('templates.theme.margin')"
      :options="
        MARGINS.map((v) => ({ value: v, label: t('templates.theme.millimetres', { n: v }) }))
      "
    />
    <SelectField
      name="theme.dateFormat"
      :label="t('templates.theme.dateFormat')"
      :options="
        DATE_FORMATS.map((v) => ({ value: v, label: t(`templates.options.dateFormat.${v}`) }))
      "
    />

    <div class="grid gap-3 rounded-md border p-3">
      <SwitchField
        name="theme.watermark.enabled"
        :label="t('templates.theme.watermark')"
        :description="t('templates.theme.watermarkHint')"
      />
      <template v-if="theme.watermark.enabled">
        <LocalTextField
          name="theme.watermark.text"
          :label="t('templates.theme.watermarkText')"
          :spec="spec"
        />
        <SelectField
          name="theme.watermark.opacity"
          :label="t('templates.theme.watermarkStrength')"
          :options="OPACITIES.map((v) => ({ value: v, label: `${Math.round(v * 100)} %` }))"
        />
      </template>
    </div>
  </div>
</template>
