<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-semibold text-gray-900">{{ $t('agreement.title') }}</h1>
        <p class="text-sm text-gray-600">{{ $t('agreement.subtitle') }}</p>
      </div>
      <button
        @click="showCreateModal = true"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
      >
        <svg class="-ml-1 mr-2 h-5 w-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
          <path fill-rule="evenodd" d="M10 3a1 1 0 011 1v5h5a1 1 0 110 2h-5v5a1 1 0 11-2 0v-5H4a1 1 0 110-2h5V4a1 1 0 011-1z" clip-rule="evenodd" />
        </svg>
        {{ $t('agreement.create') }}
      </button>
    </div>

    <!-- Filters -->
    <div class="bg-white shadow rounded-lg p-4">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <label for="status" class="block text-sm font-medium text-gray-700">{{ $t('common.status') }}</label>
          <select
            id="status"
            v-model="filters.status"
            @change="applyFilters"
            class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
          >
            <option value="">{{ $t('common.all') }}</option>
            <option value="draft">{{ $t('agreement.status.draft') }}</option>
            <option value="pending_signature">{{ $t('agreement.status.pendingSignature') }}</option>
            <option value="active">{{ $t('agreement.status.active') }}</option>
            <option value="expired">{{ $t('agreement.status.expired') }}</option>
            <option value="terminated">{{ $t('agreement.status.terminated') }}</option>
            <option value="cancelled">{{ $t('agreement.status.cancelled') }}</option>
          </select>
        </div>

        <div>
          <label for="agreementType" class="block text-sm font-medium text-gray-700">{{ $t('agreement.type.title') }}</label>
          <select
            id="agreementType"
            v-model="filters.agreementType"
            @change="applyFilters"
            class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
          >
            <option value="">{{ $t('common.all') }}</option>
            <option value="standard">{{ $t('agreement.type.standard') }}</option>
            <option value="exclusive">{{ $t('agreement.type.exclusive') }}</option>
            <option value="non_exclusive">{{ $t('agreement.type.nonExclusive') }}</option>
            <option value="custom">{{ $t('agreement.type.custom') }}</option>
          </select>
        </div>

        <div>
          <label for="search" class="block text-sm font-medium text-gray-700">{{ $t('common.search') }}</label>
          <input
            id="search"
            v-model="filters.search"
            @input="debounceSearch"
            type="text"
            :placeholder="$t('agreement.searchPlaceholder')"
            class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
          >
        </div>

        <div>
          <label for="expiringInDays" class="block text-sm font-medium text-gray-700">{{ $t('agreement.expiringInDays') }}</label>
          <select
            id="expiringInDays"
            v-model="filters.expiringInDays"
            @change="applyFilters"
            class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
          >
            <option :value="undefined">{{ $t('common.all') }}</option>
            <option :value="30">{{ $t('agreement.expiring30Days') }}</option>
            <option :value="60">{{ $t('agreement.expiring60Days') }}</option>
            <option :value="90">{{ $t('agreement.expiring90Days') }}</option>
          </select>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
      <div class="flex">
        <svg class="h-5 w-5 text-red-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
        </svg>
        <div class="ml-3">
          <p class="text-sm text-red-800">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Agreements Table -->
    <div v-else class="bg-white shadow overflow-hidden sm:rounded-md">
      <div v-if="agreements.length === 0" class="text-center py-8">
        <svg class="mx-auto h-12 w-12 text-gray-400" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('agreement.noAgreements') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('agreement.noAgreementsDescription') }}</p>
        <div class="mt-6">
          <button
            @click="showCreateModal = true"
            type="button"
            class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <svg class="-ml-1 mr-2 h-5 w-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 3a1 1 0 011 1v5h5a1 1 0 110 2h-5v5a1 1 0 11-2 0v-5H4a1 1 0 110-2h5V4a1 1 0 011-1z" clip-rule="evenodd" />
            </svg>
            {{ $t('agreement.create') }}
          </button>
        </div>
      </div>
      
      <ul v-else class="divide-y divide-gray-200">
        <li v-for="agreement in agreements" :key="agreement.id" class="px-6 py-4 hover:bg-gray-50">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="flex-shrink-0">
                <div class="h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center">
                  <svg class="h-6 w-6 text-blue-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                  </svg>
                </div>
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center space-x-2">
                  <p class="text-sm font-medium text-gray-900 truncate">{{ agreement.agreementNumber }}</p>
                  <span
                    :class="{
                      'bg-green-100 text-green-800': agreement.status === 'active',
                      'bg-yellow-100 text-yellow-800': agreement.status === 'pending_signature',
                      'bg-gray-100 text-gray-800': agreement.status === 'draft',
                      'bg-red-100 text-red-800': agreement.status === 'expired' || agreement.status === 'terminated',
                      'bg-purple-100 text-purple-800': agreement.status === 'cancelled'
                    }"
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  >
                    {{ getStatusText(agreement.status) }}
                  </span>
                  <span
                    v-if="agreement.requiresRenewal"
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-orange-100 text-orange-800"
                  >
                    {{ $t('agreement.requiresRenewal') }}
                  </span>
                </div>
                <div class="flex items-center space-x-4 text-sm text-gray-500">
                  <span>{{ getTypeText(agreement.agreementType) }}</span>
                  <span>•</span>
                  <span>{{ $t('agreement.startDate') }}: {{ formatDate(agreement.startDate) }}</span>
                  <span v-if="agreement.endDate">•</span>
                  <span v-if="agreement.endDate">{{ $t('agreement.endDate') }}: {{ formatDate(agreement.endDate) }}</span>
                  <span v-if="agreement.owner">•</span>
                  <span v-if="agreement.owner">{{ titledPartyName(agreement.owner, t) }}</span>
                </div>
              </div>
            </div>
            <div class="flex items-center space-x-2">
              <button
                @click="viewAgreement(agreement.id)"
                class="inline-flex items-center p-2 border border-transparent rounded-full text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <svg class="h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                </svg>
              </button>
              <button
                v-if="agreement.status === 'draft'"
                @click="editAgreement(agreement.id)"
                class="inline-flex items-center p-2 border border-transparent rounded-full text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <svg class="h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                </svg>
              </button>
            </div>
          </div>
        </li>
      </ul>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="bg-white px-4 py-3 flex items-center justify-between border-t border-gray-200 sm:px-6">
        <div class="flex-1 flex justify-between sm:hidden">
          <button
            @click="previousPage"
            :disabled="currentPage === 1"
            class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ $t('common.previous') }}
          </button>
          <button
            @click="nextPage"
            :disabled="currentPage === totalPages"
            class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ $t('common.next') }}
          </button>
        </div>
        <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
          <div>
            <p class="text-sm text-gray-700">
              {{ $t('common.showing') }}
              <span class="font-medium">{{ ((currentPage - 1) * pageSize) + 1 }}</span>
              {{ $t('common.to') }}
              <span class="font-medium">{{ Math.min(currentPage * pageSize, totalItems) }}</span>
              {{ $t('common.of') }}
              <span class="font-medium">{{ totalItems }}</span>
              {{ $t('common.results') }}
            </p>
          </div>
          <div>
            <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
              <button
                @click="previousPage"
                :disabled="currentPage === 1"
                class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg class="h-5 w-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M12.707 5.293a1 1 0 010 1.414L9.414 10l3.293 3.293a1 1 0 01-1.414 1.414l-4-4a1 1 0 010-1.414l4-4a1 1 0 011.414 0z" clip-rule="evenodd" />
                </svg>
              </button>
              <template v-for="page in visiblePages" :key="page">
                <button
                  v-if="page !== '...'"
                  @click="goToPage(page as number)"
                  :class="{
                    'bg-blue-50 border-blue-500 text-blue-600': page === currentPage,
                    'bg-white border-gray-300 text-gray-500 hover:bg-gray-50': page !== currentPage
                  }"
                  class="relative inline-flex items-center px-4 py-2 border text-sm font-medium"
                >
                  {{ page }}
                </button>
                <span
                  v-else
                  class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-700"
                >
                  ...
                </span>
              </template>
              <button
                @click="nextPage"
                :disabled="currentPage === totalPages"
                class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg class="h-5 w-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clip-rule="evenodd" />
                </svg>
              </button>
            </nav>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Agreement Modal -->
    <AgreementCreateModal
      v-if="showCreateModal"
      @close="showCreateModal = false"
      @created="onAgreementCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAgreementStore } from '@/stores/agreement'
import type { AgreementFilters } from '@/stores/agreement'
import { debounce } from '@/utils/debounce'
import { formatCalendarDate } from '@/utils/date'
import AgreementCreateModal from '../components/AgreementCreateModal.vue'

const { t, locale } = useI18n()
const router = useRouter()
const agreementStore = useAgreementStore()

// State
const showCreateModal = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)
const totalPages = ref(1)
const totalItems = ref(0)

const filters = ref<AgreementFilters>({
  status: '',
  agreementType: '',
  search: '',
  expiringInDays: undefined,
  page: 1,
  limit: 20
})

// Computed
const agreements = computed(() => agreementStore.agreements)
const loading = computed(() => agreementStore.loading)
const error = computed(() => agreementStore.error)

const visiblePages = computed(() => {
  const pages: (number | string)[] = []
  const total = totalPages.value
  const current = currentPage.value

  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    if (current <= 4) {
      for (let i = 1; i <= 5; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    } else if (current >= total - 3) {
      pages.push(1)
      pages.push('...')
      for (let i = total - 4; i <= total; i++) {
        pages.push(i)
      }
    } else {
      pages.push(1)
      pages.push('...')
      for (let i = current - 1; i <= current + 1; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    }
  }

  return pages
})

// Methods
const fetchAgreements = async () => {
  filters.value.page = currentPage.value
  filters.value.limit = pageSize.value
  
  const result = await agreementStore.fetchAgreements(filters.value)
  
  if (result) {
    totalPages.value = result.total_pages || 1
    totalItems.value = result.total || 0
  }
}

const applyFilters = () => {
  currentPage.value = 1
  fetchAgreements()
}

const debounceSearch = debounce(() => {
  applyFilters()
}, 300)

const goToPage = (page: number) => {
  currentPage.value = page
  fetchAgreements()
}

const previousPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
    fetchAgreements()
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    fetchAgreements()
  }
}

const viewAgreement = (id: string) => {
  router.push(`/agreements/${id}`)
}

const editAgreement = (id: string) => {
  router.push(`/agreements/${id}/edit`)
}

const formatDate = (dateString: string | null | undefined) => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

const getStatusText = (status: string) => {
  return agreementStore.getAgreementStatusText(status as any)
}

const getTypeText = (type: string) => {
  return agreementStore.getAgreementTypeText(type as any)
}

const onAgreementCreated = () => {
  showCreateModal.value = false
  fetchAgreements()
}

// Lifecycle
onMounted(() => {
  fetchAgreements()
})
</script>