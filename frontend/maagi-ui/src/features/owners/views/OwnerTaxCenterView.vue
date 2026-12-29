<template>
  <div class="owner-tax-center p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">
            {{ t('owner.taxCenter.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ t('owner.taxCenter.subtitle') }}
          </p>
        </div>
        <router-link
          :to="{ name: 'owner-portal-home' }"
          class="inline-flex items-center px-3 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
        >
          <ArrowLeftIcon class="h-4 w-4 mr-1" />
          {{ t('owner.portal.backToDashboard') }}
        </router-link>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="flex items-center justify-center h-64">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="rounded-lg bg-red-50 border border-red-200 p-6 text-center">
      <ExclamationTriangleIcon class="h-10 w-10 text-red-400 mx-auto mb-3" />
      <p class="text-sm font-medium text-red-800">{{ error }}</p>
      <button
        @click="loadData"
        class="mt-4 inline-flex items-center px-4 py-2 text-sm font-medium text-red-700 bg-red-100 hover:bg-red-200 rounded-md"
      >
        {{ t('owner.portal.retry') }}
      </button>
    </div>

    <template v-else>
      <!-- Tax Notice Banner (when there are pending tax engagements with upcoming deadlines) -->
      <div
        v-if="upcomingNotices.length > 0"
        class="mb-6 rounded-lg bg-amber-50 border border-amber-200 p-4"
        role="alert"
      >
        <div class="flex items-start">
          <BellAlertIcon class="h-5 w-5 text-amber-500 mt-0.5 mr-3 flex-shrink-0" />
          <div class="flex-1">
            <h3 class="text-sm font-semibold text-amber-800">
              {{ t('owner.taxCenter.noticeAlert', { count: upcomingNotices.length }) }}
            </h3>
            <ul class="mt-2 space-y-1">
              <li
                v-for="notice in upcomingNotices"
                :key="notice.id"
                class="text-sm text-amber-700"
              >
                {{ notice.label }}
              </li>
            </ul>
          </div>
        </div>
      </div>

      <!-- Summary Cards -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4">
          <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ t('owner.taxCenter.stats.totalEngagements') }}
          </dt>
          <dd class="mt-2 text-2xl font-semibold text-gray-900">{{ taxEngagements.length }}</dd>
        </div>
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4">
          <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ t('owner.taxCenter.stats.activeEngagements') }}
          </dt>
          <dd class="mt-2 text-2xl font-semibold text-green-600">{{ activeCount }}</dd>
        </div>
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4">
          <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ t('owner.taxCenter.stats.taxDocuments') }}
          </dt>
          <dd class="mt-2 text-2xl font-semibold text-blue-600">{{ taxDocuments.length }}</dd>
        </div>
      </div>

      <!-- Property tax files: assessed, paid, remaining and the receipts -->
      <div class="mb-8">
        <OwnerTaxFiles />
      </div>

      <!-- The owner's tax report, kept up to date, and their documents in one download (P0.5c) -->
      <div class="mb-8">
        <OwnerTaxReport />
      </div>

      <!-- Documents the agency asked for, the authorization, the documents it holds (P0.5b2) -->
      <div class="mb-8">
        <OwnerTaxDocumentRequests />
      </div>

      <!-- Main Content -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">

        <!-- Left: Tax Engagements -->
        <div class="lg:col-span-2 space-y-6">

          <!-- Tax Engagements Card -->
          <div class="bg-white shadow-sm rounded-lg border border-gray-200">
            <div class="px-6 py-4 border-b border-gray-200">
              <h2 class="text-base font-semibold text-gray-900">
                {{ t('owner.taxCenter.engagements.title') }}
              </h2>
            </div>

            <!-- Empty state -->
            <div v-if="taxEngagements.length === 0" class="p-8 text-center">
              <DocumentTextIcon class="h-12 w-12 text-gray-300 mx-auto mb-3" />
              <p class="text-sm font-medium text-gray-500">
                {{ t('owner.taxCenter.engagements.empty') }}
              </p>
              <p class="text-xs text-gray-400 mt-1">
                {{ t('owner.taxCenter.engagements.emptyDescription') }}
              </p>
            </div>

            <!-- Engagements list -->
            <ul v-else class="divide-y divide-gray-100">
              <li
                v-for="engagement in taxEngagements"
                :key="engagement.id"
                class="px-6 py-4"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center gap-2 mb-1">
                      <BuildingLibraryIcon class="h-4 w-4 text-yellow-500 flex-shrink-0" />
                      <span class="text-sm font-medium text-gray-900">
                        {{ t('owner.taxCenter.engagements.taxManagement') }}
                      </span>
                      <span
                        :class="[
                          'inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium',
                          engagement.status === 'active'
                            ? 'bg-green-100 text-green-800'
                            : engagement.status === 'pending'
                            ? 'bg-yellow-100 text-yellow-800'
                            : 'bg-gray-100 text-gray-600'
                        ]"
                      >
                        {{ t(`owner.taxCenter.status.${engagement.status}`, engagement.status) }}
                      </span>
                    </div>

                    <div class="text-xs text-gray-500 space-y-0.5">
                      <p v-if="engagement.start_date">
                        {{ t('owner.taxCenter.engagements.startDate') }}:
                        {{ formatDate(engagement.start_date) }}
                      </p>
                      <p v-if="engagement.end_date">
                        {{ t('owner.taxCenter.engagements.endDate') }}:
                        {{ formatDate(engagement.end_date) }}
                      </p>
                    </div>

                    <!-- Properties covered -->
                    <div v-if="engagement.properties?.length" class="mt-2">
                      <p class="text-xs text-gray-500 font-medium mb-1">
                        {{ t('owner.taxCenter.engagements.propertiesCovered') }}:
                      </p>
                      <div class="flex flex-wrap gap-1">
                        <span
                          v-for="prop in engagement.properties"
                          :key="prop.property_id"
                          class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-blue-50 text-blue-700 border border-blue-100"
                        >
                          {{ prop.title || prop.address }}
                        </span>
                      </div>
                    </div>
                  </div>

                  <div class="ml-4 flex-shrink-0 text-right">
                    <p class="text-xs text-gray-500">
                      {{ t('owner.taxCenter.engagements.fee') }}
                    </p>
                    <p class="text-sm font-semibold text-gray-900">
                      {{ formatFee(engagement) }}
                    </p>
                  </div>
                </div>

                <!-- Renewal notice -->
                <div
                  v-if="engagement.renewal_info?.expires_in_days != null && engagement.renewal_info.expires_in_days <= 60"
                  class="mt-3 flex items-center gap-2 p-2 bg-yellow-50 rounded-md border border-yellow-100"
                >
                  <ClockIcon class="h-4 w-4 text-yellow-500 flex-shrink-0" />
                  <p class="text-xs text-yellow-700">
                    {{ t('owner.taxCenter.engagements.expiresIn', { days: engagement.renewal_info.expires_in_days }) }}
                  </p>
                </div>
              </li>
            </ul>
          </div>

          <!-- Tax Documents Card -->
          <div class="bg-white shadow-sm rounded-lg border border-gray-200">
            <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
              <h2 class="text-base font-semibold text-gray-900">
                {{ t('owner.taxCenter.documents.title') }}
              </h2>
              <router-link
                :to="{ name: 'owner-documents', query: { type: 'tax_document' } }"
                class="text-xs font-medium text-blue-600 hover:text-blue-500"
              >
                {{ t('owner.portal.viewAll') }}
              </router-link>
            </div>

            <div v-if="documentsLoading" class="p-6 flex justify-center">
              <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
            </div>

            <div v-else-if="taxDocuments.length === 0" class="p-8 text-center">
              <FolderOpenIcon class="h-12 w-12 text-gray-300 mx-auto mb-3" />
              <p class="text-sm font-medium text-gray-500">
                {{ t('owner.taxCenter.documents.empty') }}
              </p>
              <p class="text-xs text-gray-400 mt-1">
                {{ t('owner.taxCenter.documents.emptyDescription') }}
              </p>
            </div>

            <ul v-else class="divide-y divide-gray-100">
              <li
                v-for="doc in taxDocuments.slice(0, 5)"
                :key="doc.id"
                class="px-6 py-3 flex items-center justify-between hover:bg-gray-50"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <DocumentTextIcon class="h-5 w-5 text-blue-400 flex-shrink-0" />
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-gray-900 truncate">
                      {{ doc.document_title || doc.document_type }}
                    </p>
                    <p class="text-xs text-gray-500">
                      {{ formatDate(doc.created_at) }}
                    </p>
                  </div>
                </div>
                <div class="ml-4 flex items-center gap-2 flex-shrink-0">
                  <a
                    v-if="doc.file_url"
                    :href="doc.file_url"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="p-1.5 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded"
                    :title="t('owner.portal.downloadDocument')"
                  >
                    <ArrowDownTrayIcon class="h-4 w-4" />
                  </a>
                </div>
              </li>
            </ul>
          </div>
        </div>

        <!-- Right: Info Panel -->
        <div class="space-y-6">

          <!-- What is tax management card -->
          <div class="bg-white shadow-sm rounded-lg border border-gray-200">
            <div class="px-6 py-4 border-b border-gray-200">
              <h2 class="text-base font-semibold text-gray-900">
                {{ t('owner.taxCenter.info.title') }}
              </h2>
            </div>
            <div class="p-6">
              <p class="text-sm text-gray-600 leading-relaxed">
                {{ t('owner.taxCenter.info.description') }}
              </p>
              <ul class="mt-4 space-y-2">
                <li
                  v-for="benefit in taxBenefits"
                  :key="benefit"
                  class="flex items-start gap-2"
                >
                  <CheckCircleIcon class="h-4 w-4 text-green-500 mt-0.5 flex-shrink-0" />
                  <span class="text-sm text-gray-600">{{ benefit }}</span>
                </li>
              </ul>
            </div>
          </div>

          <!-- Contact Agency card -->
          <div class="bg-white shadow-sm rounded-lg border border-gray-200">
            <div class="px-6 py-4 border-b border-gray-200">
              <h2 class="text-base font-semibold text-gray-900">
                {{ t('owner.taxCenter.contact.title') }}
              </h2>
            </div>
            <div class="p-6">
              <p class="text-sm text-gray-600 mb-4">
                {{ t('owner.taxCenter.contact.description') }}
              </p>
              <router-link
                :to="{ name: 'owner-messages' }"
                class="w-full inline-flex items-center justify-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700"
              >
                <ChatBubbleLeftRightIcon class="h-4 w-4 mr-2" />
                {{ t('owner.portal.sendMessageToAgency') }}
              </router-link>
            </div>
          </div>

          <!-- Annual Tax Documents Quick Links -->
          <div class="bg-gradient-to-br from-blue-50 to-indigo-50 rounded-lg border border-blue-100 p-4">
            <div class="flex items-center gap-2 mb-3">
              <BuildingLibraryIcon class="h-5 w-5 text-blue-600" />
              <h3 class="text-sm font-semibold text-blue-900">
                {{ t('owner.taxCenter.quickLinks.title') }}
              </h3>
            </div>
            <div class="space-y-2">
              <router-link
                :to="{ name: 'owner-annual-statement' }"
                class="flex items-center gap-2 text-sm text-blue-700 hover:text-blue-900 font-medium"
              >
                <DocumentChartBarIcon class="h-4 w-4 flex-shrink-0" />
                {{ t('owner.navigation.annualStatement') }}
              </router-link>
              <router-link
                :to="{ name: 'owner-documents' }"
                class="flex items-center gap-2 text-sm text-blue-700 hover:text-blue-900 font-medium"
              >
                <FolderOpenIcon class="h-4 w-4 flex-shrink-0" />
                {{ t('owner.taxCenter.quickLinks.allDocuments') }}
              </router-link>
            </div>
          </div>

        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeftIcon,
  ArrowDownTrayIcon,
  BuildingLibraryIcon,
  DocumentTextIcon,
  DocumentChartBarIcon,
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  FolderOpenIcon,
  ChatBubbleLeftRightIcon,
  BellAlertIcon
} from '@heroicons/vue/24/outline'
import { ownerPortalService } from '@/services/ownerPortalService'
import type { ManagementAgreement, LegalDocument } from '@/types/ownerPortal'
import { formatCalendarDate } from '@/utils/date'
import OwnerTaxFiles from '../components/OwnerTaxFiles.vue'
import OwnerTaxDocumentRequests from '../components/OwnerTaxDocumentRequests.vue'
import OwnerTaxReport from '../components/OwnerTaxReport.vue'

const { t } = useI18n()

// State
const loading = ref(false)
const error = ref<string | null>(null)
const documentsLoading = ref(false)
const allAgreements = ref<ManagementAgreement[]>([])
const taxDocuments = ref<LegalDocument[]>([])

// Derived: only tax-type active or pending agreements
const taxEngagements = computed(() =>
  allAgreements.value.filter(a => a.agreement_type === 'tax')
)

const activeCount = computed(() =>
  taxEngagements.value.filter(a => a.status === 'active').length
)

// Notices: engagements expiring within 30 days
const upcomingNotices = computed(() => {
  const notices: { id: string; label: string }[] = []
  for (const eng of taxEngagements.value) {
    if (eng.renewal_info?.expires_in_days != null && eng.renewal_info.expires_in_days <= 30) {
      notices.push({
        id: eng.id,
        label: t('owner.taxCenter.notices.expiringSoon', { days: eng.renewal_info.expires_in_days })
      })
    }
  }
  return notices
})

const taxBenefits = computed(() => [
  t('owner.taxCenter.info.benefit1'),
  t('owner.taxCenter.info.benefit2'),
  t('owner.taxCenter.info.benefit3')
])

// Load tax engagements from /owners/me/agreements
async function loadAgreements() {
  try {
    const response = await ownerPortalService.getMyAgreements()
    allAgreements.value = response.data
  } catch (err: any) {
    throw new Error(err.message || t('owner.taxCenter.errors.loadFailed'))
  }
}

// Load tax documents from /owners/me/documents filtered by type
async function loadTaxDocuments() {
  documentsLoading.value = true
  try {
    const response = await ownerPortalService.getMyDocuments({
      document_type: 'tax_document'
    })
    taxDocuments.value = response.data
  } catch {
    // Non-fatal: documents section will show empty state
    taxDocuments.value = []
  } finally {
    documentsLoading.value = false
  }
}

async function loadData() {
  loading.value = true
  error.value = null
  try {
    await loadAgreements()
  } catch (err: any) {
    error.value = err.message || t('owner.taxCenter.errors.loadFailed')
  } finally {
    loading.value = false
  }
  // Load documents in parallel (non-blocking for page render)
  loadTaxDocuments()
}

function formatDate(dateString: string): string {
  const result = formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  return result === '-' ? '' : result
}

function formatFee(engagement: ManagementAgreement): string {
  if (!engagement.management_fee_value) return '-'
  if (engagement.management_fee_type === 'percentage') {
    return `${engagement.management_fee_value}%`
  }
  return new Intl.NumberFormat('fr-CI', {
    style: 'currency',
    currency: 'XOF',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(engagement.management_fee_value)
}

onMounted(() => {
  loadData()
})
</script>
