<script setup lang="ts">
import { computed, defineAsyncComponent, shallowRef, watch } from 'vue'
import { Code, Layers, Paintbrush } from '@lucide/vue'
import { useFormValues } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { stripDesign } from '../../design/embed'
import type { TemplateDesign } from '../../design/model'
import type { DocSpec } from '../../design/spec'
import SectionList from './SectionList.vue'
import SectionPanel from './SectionPanel.vue'
import ThemePanel from './ThemePanel.vue'

const CodeEditor = defineAsyncComponent(() => import('./CodeEditor.vue'))

/**
 * The section designer: the document's sections (order, show, add, remove),
 * each one's options opening under it, the look of the whole page, and the code it
 * makes (read only; "edit as code" leaves the designer).
 */
const props = defineProps<{
  spec: DocSpec
  html: string
  brandColours: Partial<Record<'primary' | 'secondary' | 'accent', string>>
  readOnly: boolean
}>()
const emit = defineEmits<{ toCode: [] }>()

const { t } = useI18n()
const values = useFormValues<TemplateDesign>()
const tab = shallowRef<'sections' | 'style' | 'code'>('sections')
/** The section whose options are open under it; -1: none. */
const selected = shallowRef(-1)

const sections = computed(() => values.value.sections ?? [])
watch(
  () => sections.value.length,
  (length) => {
    if (selected.value >= length) selected.value = length - 1
  },
)
/** The code without the design kept in it (an unreadable line of data). */
const code = computed(() => stripDesign(props.html))
</script>

<template>
  <Tabs v-model="tab" class="min-w-0 gap-4" data-testid="template-design-workspace">
    <TabsList variant="pill" class="w-full" :aria-label="t('templates.editor.panels')">
      <TabsTrigger value="sections" class="flex-1" data-testid="template-panel-sections">
        <Layers aria-hidden="true" />
        {{ t('templates.editor.sections') }}
      </TabsTrigger>
      <TabsTrigger value="style" class="flex-1" data-testid="template-panel-style">
        <Paintbrush aria-hidden="true" />
        {{ t('templates.editor.style') }}
      </TabsTrigger>
      <TabsTrigger value="code" class="flex-1" data-testid="template-panel-code">
        <Code aria-hidden="true" />
        {{ t('templates.editor.code') }}
      </TabsTrigger>
    </TabsList>

    <TabsContent value="sections" class="grid gap-4">
      <fieldset :disabled="readOnly" class="grid min-w-0 gap-4">
        <SectionList :spec="spec" :selected="selected" @select="selected = $event">
          <template #panel="{ section, index }">
            <SectionPanel :key="section.id" :spec="spec" :section="section" :index="index" />
          </template>
        </SectionList>
      </fieldset>
    </TabsContent>

    <TabsContent value="style">
      <fieldset :disabled="readOnly" class="min-w-0">
        <ThemePanel :spec="spec" :brand-colours="brandColours" />
      </fieldset>
    </TabsContent>

    <TabsContent value="code" class="grid gap-3">
      <p class="text-sm text-muted-foreground">{{ t('templates.editor.codeFromDesign') }}</p>
      <div class="h-[28rem] overflow-hidden rounded-md border">
        <CodeEditor :model-value="code" readonly :label="t('templates.editor.htmlLabel')" />
      </div>
      <Button
        v-if="!readOnly"
        variant="outline"
        shape="pill"
        class="justify-self-start"
        data-testid="template-to-code"
        @click="emit('toCode')"
      >
        <Code aria-hidden="true" />
        {{ t('templates.editor.editAsCode') }}
      </Button>
    </TabsContent>
  </Tabs>
</template>
