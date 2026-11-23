<template>
  <div class="flex items-baseline justify-between gap-2">
    <dt class="text-gray-600">{{ label }}</dt>
    <dd class="text-gray-900 font-medium text-right">
      {{ value }}
      <span
        v-if="isDefault"
        class="ml-1 inline-flex items-center px-1.5 py-0.5 rounded text-[10px] uppercase tracking-wide text-gray-500 bg-gray-100"
      >
        {{ t('leasePaymentTerms.defaultChip') }}
      </span>
    </dd>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
defineProps<{ label: string; value: string; isDefault?: boolean }>()
const { t } = useI18n()
</script>
