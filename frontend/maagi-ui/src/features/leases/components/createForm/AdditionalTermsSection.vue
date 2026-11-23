<template>
  <details
    class="group rounded-xl border border-gray-200 bg-gray-50/60"
    data-testid="section-additional"
  >
    <summary
      class="flex cursor-pointer list-none items-center gap-2 px-4 py-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-blue-500"
    >
      <span class="text-gray-500 transition-transform group-open:rotate-90"><FormIcon name="chevron" size="h-4 w-4" /></span>
      <span class="text-blue-600"><FormIcon name="document" /></span>
      <span class="text-sm font-bold text-gray-900">{{ t('leases.createForm.additionalTerms') }}</span>
      <span class="hidden truncate text-xs text-gray-500 sm:inline">
        {{ t('leases.createForm.additionalTermsHint') }}
      </span>
    </summary>
    <div class="border-t border-gray-200 p-4">
      <LeaseTermsForm v-model="terms" />
    </div>
  </details>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LeaseTermsForm from '../forms/LeaseTermsForm.vue'
import FormIcon from './FormIcon.vue'
import { useCreateLeaseForm } from './createLeaseFormContext'

const { terms } = useCreateLeaseForm()
const { t } = useI18n()
</script>
