<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { Info } from '@lucide/vue'
import { useFormValues, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { brandPalette, parseHex, toHex } from '@/lib/brand'
import { cn } from '@/lib/utils'
import BrandColorEditor from './BrandColorEditor.vue'
import { BRAND_THEMES } from './presets'
import { COLOR_FIELDS, normalizeColor, type BrandValues } from './schema'

/**
 * The three brand colours: ready-made themes, one card per colour, and an editor
 * for the card that is selected.
 */
const props = defineProps<{ validateLive: boolean; disabled?: boolean }>()

const { t } = useI18n()
const values = useFormValues<BrandValues>()
const setters = {
  primary_color: useSetFieldValue<string>('primary_color'),
  secondary_color: useSetFieldValue<string>('secondary_color'),
  accent_color: useSetFieldValue<string>('accent_color'),
}

type ColorName = (typeof COLOR_FIELDS)[number]
const active = shallowRef<ColorName>('primary_color')

/** The typed code as "#rrggbb", for the swatch. */
function swatch(value: unknown) {
  const rgb = parseHex(typeof value === 'string' ? value : undefined)
  return rgb ? toHex(rgb) : undefined
}

function isChosen(theme: (typeof BRAND_THEMES)[number]) {
  return COLOR_FIELDS.every((name) => swatch(values.value[name]) === theme[name])
}

function applyTheme(theme: (typeof BRAND_THEMES)[number]) {
  for (const name of COLOR_FIELDS) setters[name](theme[name], props.validateLive)
}

/** The app darkens or lightens a primary colour that would be hard to see. */
const adjusted = computed(() => {
  const chosen = values.value.primary_color ?? ''
  const palette = brandPalette(chosen)
  if (!palette) return []
  return (['light', 'dark'] as const).filter(
    (mode) => palette[mode].primary !== normalizeColor(chosen),
  )
})
</script>

<template>
  <FormSection
    :title="t('settings.brand.colors.title')"
    :description="t('settings.brand.colors.description')"
  >
    <div class="grid gap-2">
      <p id="brand-themes" class="text-sm font-medium">{{ t('settings.brand.colors.themes') }}</p>
      <div
        class="grid grid-cols-2 gap-2 sm:grid-cols-3 2xl:grid-cols-6"
        role="group"
        aria-labelledby="brand-themes"
      >
        <Button
          v-for="theme in BRAND_THEMES"
          :key="theme.key"
          type="button"
          variant="outline"
          :class="
            cn(
              'h-auto flex-col items-stretch gap-2 rounded-lg p-2',
              isChosen(theme) && 'border-primary ring-1 ring-primary',
            )
          "
          :aria-pressed="isChosen(theme)"
          :data-testid="`brand-theme-${theme.key}`"
          @click="applyTheme(theme)"
        >
          <span class="flex h-8 overflow-hidden rounded-md" aria-hidden="true">
            <span class="grow-2" :style="{ backgroundColor: theme.primary_color }" />
            <span class="grow" :style="{ backgroundColor: theme.secondary_color }" />
            <span class="grow" :style="{ backgroundColor: theme.accent_color }" />
          </span>
          <span class="text-xs">{{ t(`settings.brand.colors.theme.${theme.key}`) }}</span>
        </Button>
      </div>
    </div>

    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_18rem]">
      <div class="grid gap-3">
        <FormField
          v-for="name in COLOR_FIELDS"
          :key="name"
          v-slot="{ componentField }"
          :name="name"
          :validate-on-model-update="validateLive"
        >
          <FormItem
            :class="
              cn(
                'gap-2 rounded-lg border p-3 transition-colors',
                active === name && 'border-primary bg-muted/40 ring-1 ring-primary',
              )
            "
          >
            <div class="flex flex-wrap items-center gap-3">
              <Button
                type="button"
                variant="outline"
                class="size-14 rounded-lg p-0"
                :style="{ backgroundColor: swatch(componentField.modelValue) }"
                :aria-label="
                  t('settings.brand.colors.pick', { name: t(`settings.brand.fields.${name}`) })
                "
                :aria-pressed="active === name"
                :data-testid="`brand-${name}-picker`"
                @click="active = name"
              />
              <div class="grid min-w-32 flex-1 gap-1">
                <FormLabel>{{ t(`settings.brand.fields.${name}`) }}</FormLabel>
                <p class="text-sm text-muted-foreground">
                  {{ t(`settings.brand.colors.use.${name}`) }}
                </p>
              </div>
              <FormControl>
                <Input
                  v-bind="componentField"
                  class="h-9 w-28 font-mono"
                  maxlength="7"
                  autocomplete="off"
                  spellcheck="false"
                  placeholder="#1a73e8"
                  :data-testid="`brand-${name}`"
                  @focus="active = name"
                />
              </FormControl>
            </div>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>

      <div
        class="grid gap-3 rounded-lg border p-4"
        role="group"
        :aria-label="
          t('settings.brand.colors.editing', { name: t(`settings.brand.fields.${active}`) })
        "
        data-testid="brand-editor"
      >
        <p class="text-sm font-medium" aria-live="polite">
          {{ t('settings.brand.colors.editing', { name: t(`settings.brand.fields.${active}`) }) }}
        </p>
        <!-- A new editor for each colour, so no hue is carried from one to another. -->
        <BrandColorEditor
          :key="active"
          :model-value="values[active]"
          :disabled="disabled"
          @update:model-value="setters[active]($event, validateLive)"
        />
      </div>
    </div>

    <div aria-live="polite">
      <p
        v-for="mode in adjusted"
        :key="mode"
        class="flex items-start gap-2 text-sm text-muted-foreground"
        :data-testid="`brand-adjusted-${mode}`"
      >
        <Info class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        {{ t(`settings.brand.colors.adjusted.${mode}`) }}
      </p>
    </div>
  </FormSection>
</template>
