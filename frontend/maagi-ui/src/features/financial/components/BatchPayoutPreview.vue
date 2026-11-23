<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h2 class="text-lg font-semibold text-gray-900" data-testid="preview-title">
        {{ t('paymentCenter.batch.previewTitle') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500" data-testid="preview-subtitle">
        {{ t('paymentCenter.batch.previewSubtitle') }}
      </p>
    </div>

    <!-- Preview table -->
    <div class="overflow-x-auto rounded-lg border border-gray-200" data-testid="preview-table">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('paymentCenter.batch.columnOwner') }}
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('paymentCenter.batch.columnPeriod') }}
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('paymentCenter.batch.columnAmount') }}
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
            >
              {{ t('paymentCenter.batch.columnStatementPeriod') }}
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-100">
          <tr
            v-for="row in rows"
            :key="row.owner_id"
            class="hover:bg-gray-50"
            data-testid="preview-row"
          >
            <td class="px-4 py-3 text-sm font-medium text-gray-900">{{ row.owner_name }}</td>
            <td class="px-4 py-3 text-sm text-gray-600">{{ row.period }}</td>
            <td class="px-4 py-3 text-sm text-right font-medium text-gray-900">
              {{ formatMoney(row.amount) }}
            </td>
            <td class="px-4 py-3 text-sm text-gray-600">{{ row.statement_period_covered }}</td>
          </tr>

          <!-- Empty state -->
          <tr v-if="rows.length === 0">
            <td colspan="4" class="px-4 py-8 text-center text-sm text-gray-400">
              {{ t('common.noData') }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Actions -->
    <div class="flex justify-end space-x-3 pt-2">
      <button
        type="button"
        data-testid="preview-cancel-btn"
        class="rounded-md bg-white px-4 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
        @click="emit('cancel')"
      >
        {{ t('paymentCenter.batch.previewCancel') }}
      </button>

      <button
        type="button"
        data-testid="preview-confirm-btn"
        :disabled="rows.length === 0"
        class="rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
        @click="emit('confirm')"
      >
        {{ t('paymentCenter.batch.previewConfirm') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import type { BatchPreviewRow } from '@/types/ownerFinancial'

interface Props {
  rows: BatchPreviewRow[]
}

interface Emits {
  (e: 'confirm'): void
  (e: 'cancel'): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
</script>
