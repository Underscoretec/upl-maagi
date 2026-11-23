<template>
  <div class="p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('renter.documents.statements') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ t('renter.documents.statementsDescription') }}</p>
    </div>

    <!-- Loading -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ error }}</p>
      <button class="btn-outline" @click="load">{{ t('common.retry') }}</button>
    </div>

    <!-- Content -->
    <div v-else>
      <div class="bg-white rounded-lg border overflow-hidden overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('renter.avis.ariaLabel')">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('renter.avis.table.number') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('renter.avis.table.period') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('renter.avis.table.amountDue') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('renter.avis.table.actions') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-if="statements.length === 0">
              <td colspan="4">
                <div class="text-center py-16">
                  <DocumentChartBarIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('renter.avis.empty') }}</h3>
                  <p class="text-gray-500">{{ t('renter.avis.emptyHint') }}</p>
                </div>
              </td>
            </tr>
            <tr
              v-for="statement in statements"
              :key="statement.id"
              class="hover:bg-gray-50 cursor-pointer"
              @click="openPreview(statement)"
            >
              <td class="px-4 py-3 text-sm font-medium text-gray-900 whitespace-nowrap">{{ statement.statement_number }}</td>
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatPeriod(statement.period_start) }}</td>
              <td class="px-4 py-3 text-sm font-medium text-gray-900 text-right whitespace-nowrap">
                {{ formatMoney(fromMinorUnits(statement.total_due, statement.currency), statement.currency) }}
              </td>
              <td class="px-4 py-3 whitespace-nowrap text-right">
                <button
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100 transition-colors"
                  :title="t('renter.avis.view')"
                  @click.stop="openPreview(statement)"
                >
                  <EyeIcon class="h-4 w-4" aria-hidden="true" />
                  <span>{{ t('renter.avis.view') }}</span>
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="statements.length > 0 && totalPages > 1"
        class="mt-6 px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg"
      >
        <span class="text-sm font-medium text-gray-700">
          {{ t('common.pageOf', { current: currentPage, total: totalPages }) }}
        </span>
        <div class="flex items-center space-x-2">
          <button
            :disabled="currentPage === 1"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(currentPage - 1)"
          >
            <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
          </button>
          <button
            :disabled="currentPage >= totalPages"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(currentPage + 1)"
          >
            <ChevronRightIcon class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>

    <!-- Inline PDF preview -->
    <AvisPreviewModal
      :visible="previewVisible"
      :title="previewTitle"
      :filename="previewTitle"
      :loader="previewLoader"
      @close="previewVisible = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ExclamationTriangleIcon,
  DocumentChartBarIcon,
  EyeIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
} from '@heroicons/vue/24/outline'
import { financialApi, type RenterStatementDTO } from '@/services/financialApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatMonthYear } from '@/utils/date'
import AvisPreviewModal from '@/features/financial/components/AvisPreviewModal.vue'

const { t, locale } = useI18n()

const statements = ref<RenterStatementDTO[]>([])
const isLoading = ref(false)
const error = ref('')
const currentPage = ref(1)
const totalPages = ref(0)
const pageSize = 20

// Inline preview state
const previewVisible = ref(false)
const previewTitle = ref('')
const previewLoader = ref<(() => Promise<Blob>) | null>(null)

function formatPeriod(iso: string | null | undefined): string {
  if (!iso) return '—'
  return formatMonthYear(iso, { locale: locale.value })
}

function openPreview(statement: RenterStatementDTO) {
  previewTitle.value = statement.statement_number
  previewLoader.value = () => financialApi.getMyRenterStatementDocumentBlob(statement.id)
  previewVisible.value = true
}

async function load() {
  isLoading.value = true
  error.value = ''
  try {
    const page = await financialApi.getMyRenterStatements(currentPage.value, pageSize)
    statements.value = page.items
    totalPages.value = page.totalPages
    currentPage.value = page.page
  } catch (err: any) {
    console.error('Failed to load renter statements', err)
    error.value = err?.message || t('renter.avis.loadFailed')
    statements.value = []
  } finally {
    isLoading.value = false
  }
}

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value && page !== currentPage.value) {
    currentPage.value = page
    load()
  }
}

onMounted(load)
</script>
