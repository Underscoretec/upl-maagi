<!--
  RenterAccountStatementView — agency-side detail view for the computed
  Renter Account Statement ledger (step 3 of
  docs/proposals/agency/renter-statements-and-document-culture.md §6).

  Deep-linked from the Statements workspace's renter rows (statement.id is
  the lease ID, forwarded here as ?lease_id=) and from the renter detail page.
-->
<template>
  <PermissionGuard requires-permission="agency_financials:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <!-- Header -->
        <div class="mb-8">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <!--
                Back always returns to the Statements workspace (item #2),
                not the renter-details page and not router.back() — the
                detail view is deep-linked from the workspace list.
              -->
              <button type="button" class="text-gray-400 hover:text-gray-600" :title="t('common.back')" @click="goBack">
                <ArrowLeftIcon class="h-6 w-6" />
              </button>
              <div>
                <h1 class="text-3xl font-bold text-gray-900">
                  {{ t('statements.accountStatement.title') }}
                </h1>
                <p v-if="view" class="mt-2 text-gray-600">{{ view.renter.display_name || view.renter.name }}</p>
              </div>
            </div>

            <div v-if="view" class="flex space-x-3">
              <button class="btn-outline" data-testid="account-statement-preview-btn" @click="openPreview">
                <EyeIcon class="mr-2 h-5 w-5" />
                {{ t('statements.accountStatement.preview') }}
              </button>
              <button class="btn-secondary" :disabled="preparingPdf" @click="viewPdf">
                <ArrowDownTrayIcon class="mr-2 h-5 w-5" />
                {{ preparingPdf ? t('common.loading') : t('statements.accountStatement.viewPdf') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Date range filter -->
        <div class="card mb-6 p-4">
          <form class="flex flex-wrap items-end gap-4" @submit.prevent="applyFilters">
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">
                {{ t('statements.accountStatement.from') }}
              </label>
              <input
                v-model="filters.from"
                type="date"
                class="rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">
                {{ t('statements.accountStatement.to') }}
              </label>
              <input
                v-model="filters.to"
                type="date"
                class="rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <button type="submit" class="btn-primary">{{ t('common.apply') }}</button>
            <button type="button" class="text-sm text-gray-600 hover:text-gray-900" @click="resetFilters">
              {{ t('common.resetFilters') }}
            </button>
          </form>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center py-12">
          <div class="h-12 w-12 animate-spin rounded-full border-b-2 border-primary-600"></div>
        </div>

        <!-- Error -->
        <div v-else-if="error" class="card p-6">
          <div class="py-12 text-center">
            <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('common.error') }}</h3>
            <p class="mt-2 text-gray-500">{{ error }}</p>
            <div class="mt-6">
              <button class="btn-primary" @click="load">{{ t('common.retry') }}</button>
            </div>
          </div>
        </div>

        <!-- Ledger -->
        <RenterAccountStatementLedger v-else-if="view" :view="view" />
      </div>
    </div>

    <!-- Inline PDF preview (item #7) — reuses the shared blob-iframe modal instead of opening a new tab. -->
    <AvisPreviewModal
      :visible="previewVisible"
      :title="previewTitle"
      :filename="previewTitle"
      :loader="previewLoader"
      @close="previewVisible = false"
    />

    <!-- HTML preview drawer — rendered (not persisted) statement, no PDF generation. -->
    <AccountStatementPreviewDrawer
      v-model="htmlPreviewVisible"
      :title="htmlPreviewTitle"
      :loader="htmlPreviewLoader"
    />

    <template #fallback>
      <div class="flex min-h-screen items-center justify-center bg-gray-50 px-4">
        <p class="text-gray-600">{{ t('errors.accessDenied', 'Access denied') }}</p>
      </div>
    </template>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon, ArrowDownTrayIcon, ExclamationTriangleIcon, EyeIcon } from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import RenterAccountStatementLedger from '../components/RenterAccountStatementLedger.vue'
import AccountStatementPreviewDrawer from '../components/AccountStatementPreviewDrawer.vue'
import AvisPreviewModal from '@/features/financial/components/AvisPreviewModal.vue'
import { renterAccountStatementService } from '@/services/renterAccountStatementService'
import type { RenterAccountStatementView as LedgerView } from '@/types/statements'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const toast = useToast()

const renterId = computed(() => route.params.id as string)

const view = ref<LedgerView | null>(null)
const loading = ref(false)
const error = ref('')
const preparingPdf = ref(false)

// Inline PDF preview state (item #7).
const previewVisible = ref(false)
const previewTitle = ref('')
const previewLoader = ref<(() => Promise<Blob>) | null>(null)

// HTML preview drawer — rendered (not persisted) statement, no PDF generated.
const htmlPreviewVisible = ref(false)
const htmlPreviewTitle = ref('')
const htmlPreviewLoader = ref<(() => Promise<string>) | null>(null)

const filters = ref({
  from: (route.query.from as string) || '',
  to: (route.query.to as string) || '',
})
const leaseId = (route.query.lease_id as string) || ''

/** Extract a message from an axios-shaped error without an `any` cast. */
function extractErrorMessage(err: unknown, fallback: string): string {
  const axiosErr = err as { response?: { data?: { message?: string } }; message?: string }
  return axiosErr?.response?.data?.message || axiosErr?.message || fallback
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    view.value = await renterAccountStatementService.getForRenter(renterId.value, {
      lease_id: leaseId || undefined,
      from: filters.value.from || undefined,
      to: filters.value.to || undefined,
    })
  } catch (err: unknown) {
    error.value = extractErrorMessage(err, t('statements.accountStatement.loadFailed'))
    view.value = null
  } finally {
    loading.value = false
  }
}

function applyFilters() {
  load()
}

function resetFilters() {
  filters.value = { from: '', to: '' }
  load()
}

function goBack() {
  router.push({ name: 'statements-workspace' })
}

/**
 * Generate the one-off PDF, then preview it inline via AvisPreviewModal
 * (item #7) instead of opening a new browser tab — the modal's `loader`
 * fetches the generated document's bytes same-origin as a blob.
 */
async function viewPdf() {
  if (!view.value) return
  preparingPdf.value = true
  try {
    const { documentId } = await renterAccountStatementService.generatePdf(renterId.value, view.value.renter.display_name || view.value.renter.name, {
      lease_id: leaseId || undefined,
      from: filters.value.from || undefined,
      to: filters.value.to || undefined,
    })
    previewTitle.value = t('statements.accountStatement.previewTitle', { name: view.value.renter.display_name || view.value.renter.name })
    previewLoader.value = () => renterAccountStatementService.getContentBlob(documentId)
    previewVisible.value = true
  } catch (err: unknown) {
    toast.error(extractErrorMessage(err, t('statements.accountStatement.pdfFailed')))
  } finally {
    preparingPdf.value = false
  }
}

/**
 * Open the HTML preview drawer (item #4 of the statements workspace
 * follow-up) — a lightweight, rendered-not-persisted view for pre-print
 * review, distinct from the official PDF download above.
 */
function openPreview() {
  if (!view.value) return
  htmlPreviewTitle.value = t('statements.accountStatement.previewTitle', { name: view.value.renter.display_name || view.value.renter.name })
  htmlPreviewLoader.value = () =>
    renterAccountStatementService.getPreviewHtml(renterId.value, {
      lease_id: leaseId || undefined,
      from: filters.value.from || undefined,
      to: filters.value.to || undefined,
    })
  htmlPreviewVisible.value = true
}

onMounted(load)
</script>
