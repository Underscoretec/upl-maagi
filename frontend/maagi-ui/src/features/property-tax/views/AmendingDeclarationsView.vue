<template>
  <div class="p-6">
    <div class="text-center">
      <h1 class="text-2xl font-bold text-gray-900 mb-4">{{ t('propertyTax.amendingDeclarations') }}</h1>
      <p class="text-gray-500">{{ t('propertyTax.subtitle') }}</p>
      <div class="mt-8 bg-yellow-50 border border-yellow-200 rounded-md p-4">
        <p class="text-sm text-yellow-800">
          Amending Declarations view is under development and will be implemented in the next phase.
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>