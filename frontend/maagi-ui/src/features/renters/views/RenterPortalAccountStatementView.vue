<!--
  RenterPortalAccountStatementView — renter-portal self-service view of the
  computed Renter Account Statement ledger (step 3 of
  docs/proposals/agency/renter-statements-and-document-culture.md §6).
  Same payload/ledger as the agency view; reuses RenterAccountStatementLedger
  for the table. Kept intentionally simple — no date-range filtering, just the
  default lease-to-date ledger + a PDF download.
-->
<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <div class="mb-8 flex items-center justify-between">
        <div>
          <h1 class="text-3xl font-bold text-gray-900">
            {{ t('statements.renterPortal.title') }}
          </h1>
          <p class="mt-2 text-gray-600">{{ t('statements.renterPortal.subtitle') }}</p>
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

    <!-- Inline PDF preview (item #7) — reuses the shared blob-iframe modal instead of opening a new tab. -->
    <AvisPreviewModal
      :visible="previewVisible"
      :title="previewTitle"
      :filename="previewTitle"
      :loader="previewLoader"
      @close="previewVisible = false"
    />

    <!-- HTML preview drawer — rendered (not persisted) statement, no PDF generated. -->
    <AccountStatementPreviewDrawer
      v-model="htmlPreviewVisible"
      :title="htmlPreviewTitle"
      :loader="htmlPreviewLoader"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDownTrayIcon, ExclamationTriangleIcon, EyeIcon } from '@heroicons/vue/24/outline'
import RenterAccountStatementLedger from '../components/RenterAccountStatementLedger.vue'
import AccountStatementPreviewDrawer from '../components/AccountStatementPreviewDrawer.vue'
import AvisPreviewModal from '@/features/financial/components/AvisPreviewModal.vue'
import { renterAccountStatementService } from '@/services/renterAccountStatementService'
import { renterService } from '@/services/renterService'
import type { RenterAccountStatementView as LedgerView } from '@/types/statements'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()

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

/** Extract a message from an axios-shaped error without an `any` cast. */
function extractErrorMessage(err: unknown, fallback: string): string {
  const axiosErr = err as { response?: { data?: { message?: string } }; message?: string }
  return axiosErr?.response?.data?.message || axiosErr?.message || fallback
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    view.value = await renterAccountStatementService.getMine()
  } catch (err: unknown) {
    error.value = extractErrorMessage(err, t('statements.accountStatement.loadFailed'))
    view.value = null
  } finally {
    loading.value = false
  }
}

/**
 * Generate the one-off PDF, then preview it inline via AvisPreviewModal
 * (item #7) instead of opening a new browser tab.
 */
async function viewPdf() {
  if (!view.value) return
  preparingPdf.value = true
  try {
    // The ledger payload has no renter ID (self-scoped by JWT on the backend)
    // — resolve it once here for the entity_ref the generate-document flow needs.
    const profile = (await renterService.getMyProfile()) as { id?: string }
    const { documentId } = await renterAccountStatementService.generatePdf(
      profile?.id || '',
      view.value.renter.display_name || view.value.renter.name
    )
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
  htmlPreviewLoader.value = () => renterAccountStatementService.getMyPreviewHtml()
  htmlPreviewVisible.value = true
}

onMounted(load)
</script>
