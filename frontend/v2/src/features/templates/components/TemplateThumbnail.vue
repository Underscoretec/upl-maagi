<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Skeleton } from '@/components/ui/skeleton'
import { useDocumentBrand } from '../composables/useDocumentBrand'
import { sampleFor } from '../design/specs'
import { buildContext, renderTemplate } from '../render/runtime'
import TemplatePreviewFrame from './TemplatePreviewFrame.vue'

/** The top of a template's first page, with sample data and the agency's brand. */
const props = defineProps<{
  html: string | null | undefined
  css?: string
  kindId: string
  title: string
  loading?: boolean
}>()

const { locale } = useI18n()
const { branding, agency } = useDocumentBrand()

const rendered = computed(() => {
  if (!props.html) return null
  const language = locale.value.startsWith('fr') ? 'fr' : 'en'
  const { sample, meta } = sampleFor(props.kindId)
  const result = renderTemplate(
    props.html,
    props.css,
    buildContext({
      data: sample[language],
      branding: branding.value,
      agency: agency.value,
      language,
      meta,
    }),
  )
  return result.html ?? null
})
</script>

<template>
  <div class="overflow-hidden rounded-md border bg-muted/40" data-testid="template-thumbnail">
    <Skeleton v-if="loading" class="aspect-[210/184] w-full rounded-none" />
    <TemplatePreviewFrame v-else-if="rendered" :html="rendered" :title="title" :margin="0" clip />
    <div v-else class="aspect-[210/184] w-full" />
  </div>
</template>
