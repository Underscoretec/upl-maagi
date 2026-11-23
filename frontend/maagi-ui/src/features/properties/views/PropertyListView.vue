<template>
    <div class="p-6">
      <div class="mb-8">
        <h1 class="text-2xl font-bold text-gray-900">{{ t('property.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('property.subtitle') }}
        </p>
      </div>

      <PropertyList />
    </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import PropertyList from '../components/PropertyList.vue'

const { t } = useI18n()
</script>