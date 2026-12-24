<script setup lang="ts">
import { useFormValues, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import BrandImageField from './BrandImageField.vue'
import type { ImageChange, ImageName } from './image'

/** Logo and stamp. Nothing is uploaded until the form is saved. */
defineProps<{ saved: Record<ImageName, string>; disabled?: boolean }>()
const emit = defineEmits<{ broken: [name: ImageName]; loaded: [name: ImageName] }>()

const { t } = useI18n()
const values = useFormValues<Record<ImageName, ImageChange>>()
const setters = {
  logo: useSetFieldValue<ImageChange>('logo'),
  stamp: useSetFieldValue<ImageChange>('stamp'),
}
</script>

<template>
  <FormSection
    :title="t('settings.brand.images.title')"
    :description="t('settings.brand.images.description')"
  >
    <div class="grid gap-6 sm:grid-cols-2">
      <BrandImageField
        v-for="name in ['logo', 'stamp'] as const"
        :key="name"
        :name="name"
        :value="values[name] ?? null"
        :saved-src="saved[name]"
        :disabled="disabled"
        @change="setters[name]($event, false)"
        @broken="emit('broken', name)"
        @loaded="emit('loaded', name)"
      />
    </div>
  </FormSection>
</template>
