<template>
  <div class="p-6 max-w-3xl mx-auto">
    <div class="mb-6">
      <router-link
        :to="{ name: 'analytics-reports' }"
        class="text-sm text-gray-500 hover:text-gray-700 flex items-center gap-1"
      >
        <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
        {{ t('reports.title') }}
      </router-link>
    </div>

    <SubmitReportForm />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronLeftIcon } from '@heroicons/vue/24/outline'
import SubmitReportForm from '../components/SubmitReportForm.vue'

const { t } = useI18n()
</script>
