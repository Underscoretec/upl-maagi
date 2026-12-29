<script setup lang="ts">
import { defineAsyncComponent, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { Skeleton } from '@/components/ui/skeleton'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import type { DocSpec } from '../../design/spec'
import FieldPicker from './FieldPicker.vue'

const CodeEditor = defineAsyncComponent({
  loader: () => import('./CodeEditor.vue'),
  loadingComponent: Skeleton,
})

/**
 * A template written by hand: its HTML (Handlebars) and CSS. For documents the
 * designer knows, the field list gives the exact names the backend sends.
 */
defineProps<{ spec?: DocSpec; readOnly: boolean }>()
const html = defineModel<string>('html', { required: true })
const css = defineModel<string>('css', { required: true })

const { t } = useI18n()
const tab = shallowRef<'html' | 'css'>('html')
const copied = shallowRef('')

async function copyField(path: string) {
  const token = `{{${path}}}`
  try {
    await navigator.clipboard.writeText(token)
    copied.value = token
  } catch {
    copied.value = ''
  }
}
</script>

<template>
  <div class="grid min-w-0 gap-3" data-testid="template-code-workspace">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <ToggleGroup
        :model-value="tab"
        type="single"
        :spacing="1"
        class="rounded-(--radius-button) bg-tab-bar p-1"
        :aria-label="t('templates.editor.codeParts')"
        @update:model-value="(value) => value && (tab = value as 'html' | 'css')"
      >
        <ToggleGroupItem
          v-for="part in ['html', 'css'] as const"
          :key="part"
          :value="part"
          class="h-7 rounded-(--radius-button) px-3 text-xs text-muted-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm"
          :data-testid="`template-code-${part}`"
        >
          {{ part.toUpperCase() }}
        </ToggleGroupItem>
      </ToggleGroup>
      <FieldPicker
        v-if="spec && !readOnly"
        :fields="spec.fields"
        size="xs"
        :button-label="t('templates.editor.copyField')"
        @pick="(field) => copyField(field.path)"
      />
    </div>
    <p v-if="copied" class="text-xs text-muted-foreground" role="status">
      {{ t('templates.editor.copied', { token: copied }) }}
    </p>
    <div class="h-[34rem] overflow-hidden rounded-md border">
      <CodeEditor
        v-if="tab === 'html'"
        v-model="html"
        :readonly="readOnly"
        :label="t('templates.editor.htmlLabel')"
      />
      <CodeEditor
        v-else
        v-model="css"
        :readonly="readOnly"
        :label="t('templates.editor.cssLabel')"
      />
    </div>
    <p class="text-xs text-muted-foreground">{{ t('templates.editor.codeHint') }}</p>
  </div>
</template>
