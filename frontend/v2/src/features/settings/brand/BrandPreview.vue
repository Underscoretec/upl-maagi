<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import BrandAppPreview from './BrandAppPreview.vue'
import BrandDocumentPreview from './BrandDocumentPreview.vue'
import type { BrandValues } from './schema'

/** What is being typed, as it will look: on a document and in the app. */
defineProps<{ values: BrandValues; logo: string; stamp: string }>()

const { t } = useI18n()
</script>

<template>
  <!-- The same card as the form's, so both columns start and pad alike. -->
  <aside
    class="min-w-0"
    :aria-label="t('settings.brand.preview.title')"
    data-testid="brand-preview"
  >
    <FormSection :title="t('settings.brand.preview.title')">
      <Tabs default-value="document" class="gap-3">
        <TabsList class="w-full">
          <TabsTrigger value="document" data-testid="brand-preview-document">
            {{ t('settings.brand.preview.document') }}
          </TabsTrigger>
          <TabsTrigger value="app" data-testid="brand-preview-app">
            {{ t('settings.brand.preview.app') }}
          </TabsTrigger>
        </TabsList>
        <TabsContent value="document">
          <BrandDocumentPreview :values="values" :logo="logo" :stamp="stamp" />
        </TabsContent>
        <TabsContent value="app">
          <BrandAppPreview :primary="values.primary_color" />
        </TabsContent>
      </Tabs>
      <p class="text-xs text-muted-foreground">{{ t('settings.brand.preview.note') }}</p>
    </FormSection>
  </aside>
</template>
