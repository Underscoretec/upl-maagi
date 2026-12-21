<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import ComingSoonButton from '@/components/ComingSoonButton.vue'
import OwnerDetailSection from './OwnerDetailSection.vue'

/**
 * Placeholder of the design's "Validation" card (documents received, request
 * documents, validate the full paperwork). It needs an API and a business rule
 * (which documents are required) that do not exist yet, so nothing here is live.
 */
const { t } = useI18n()
</script>

<template>
  <OwnerDetailSection
    :title="t('owners.detail.validation.title')"
    :description="t('owners.detail.validation.description')"
  >
    <div
      class="grid gap-3 rounded-lg border border-dashed bg-muted/30 p-3 text-sm"
      data-testid="owner-validation"
    >
      <p class="text-muted-foreground">{{ t('owners.detail.validation.placeholder') }}</p>
      <div class="flex flex-wrap gap-2">
        <ComingSoonButton>{{ t('owners.detail.validation.request') }}</ComingSoonButton>
        <ComingSoonButton variant="default">{{
          t('owners.detail.validation.validate')
        }}</ComingSoonButton>
      </div>
    </div>
  </OwnerDetailSection>
</template>
