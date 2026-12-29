<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { LANGUAGES, type Language } from '../../design/model'
import { buildContext, renderTemplate, type BrandingValues } from '../../render/runtime'
import TemplatePreviewFrame from '../TemplatePreviewFrame.vue'

/**
 * The live preview: the template rendered in the browser with sample data and
 * the agency's real brand, in the chosen document language.
 */
const props = defineProps<{
  html: string
  css?: string
  sample: Record<Language, Record<string, unknown>>
  branding: BrandingValues
  agency: Record<string, unknown>
  /** document_number, generated_at…: what the backend adds at generation. */
  meta?: Record<string, unknown>
  margin?: number
  title: string
}>()
const language = defineModel<Language>('language', { default: 'en' })

const { t } = useI18n()

const rendered = shallowRef<{ html?: string; error?: string }>({})
function render() {
  const context = buildContext({
    data: props.sample[language.value],
    branding: props.branding,
    agency: props.agency,
    language: language.value,
    meta: props.meta,
  })
  rendered.value = renderTemplate(props.html, props.css, context)
}
// Typing stays smooth: the preview follows a moment later.
const later = useDebounceFn(render, 180)
watch(() => [props.html, props.css], later)
watch(() => [language.value, props.branding, props.agency, props.sample, props.meta], render, {
  immediate: true,
})

/** The last good page stays while the code cannot be read. */
const lastGood = shallowRef('')
watch(rendered, (value) => {
  if (value.html !== undefined) lastGood.value = value.html
})
const shown = computed(() => rendered.value.html ?? lastGood.value)
</script>

<template>
  <div class="grid content-start gap-3" data-testid="template-preview">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-xs text-muted-foreground">{{ t('templates.preview.sampleNote') }}</p>
      <ToggleGroup
        :model-value="language"
        type="single"
        :spacing="1"
        class="rounded-(--radius-button) bg-tab-bar p-1"
        :aria-label="t('templates.preview.language')"
        @update:model-value="(value) => value && (language = value as Language)"
      >
        <ToggleGroupItem
          v-for="lang in LANGUAGES"
          :key="lang"
          :value="lang"
          class="h-7 rounded-(--radius-button) px-3 text-xs text-muted-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm"
          :data-testid="`template-preview-lang-${lang}`"
        >
          {{ t(`templates.languages.${lang}`) }}
        </ToggleGroupItem>
      </ToggleGroup>
    </div>

    <Alert v-if="rendered.error" variant="destructive" data-testid="template-preview-error">
      <CircleAlert aria-hidden="true" />
      <AlertTitle>{{ t('templates.preview.errorTitle') }}</AlertTitle>
      <AlertDescription class="font-mono text-xs break-words">{{
        rendered.error
      }}</AlertDescription>
    </Alert>

    <TemplatePreviewFrame v-if="shown" :html="shown" :margin="margin ?? 0" :title="title" />
  </div>
</template>
