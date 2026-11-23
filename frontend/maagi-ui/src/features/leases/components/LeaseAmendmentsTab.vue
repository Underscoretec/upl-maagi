<template>
  <div>
    <!-- Loading -->
    <div v-if="loading" class="text-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-3 text-sm text-gray-500">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="errorMsg" class="text-center py-8">
      <ExclamationTriangleIcon class="h-8 w-8 text-red-400 mx-auto mb-2" />
      <p class="text-sm text-gray-600">{{ errorMsg }}</p>
      <button @click="loadAmendments" class="mt-2 text-sm text-primary-600 hover:text-primary-700">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Content -->
    <div v-else>
      <!-- Header -->
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-sm font-medium text-gray-700">
          {{ t('leases.amendments.title') }}
          <span v-if="amendments.length" class="ml-1 text-gray-400">({{ amendments.length }})</span>
        </h3>
        <button
          v-if="canCreate"
          @click="showCreateModal = true"
          class="btn-primary flex items-center gap-2 text-sm"
        >
          <PlusIcon class="h-4 w-4" />
          {{ t('leases.amendments.createAmendment') }}
        </button>
      </div>

      <!-- Empty State -->
      <div v-if="amendments.length === 0" class="text-center py-8">
        <DocumentTextIcon class="h-10 w-10 text-gray-300 mx-auto mb-3" />
        <p class="text-sm text-gray-500">{{ t('leases.amendments.noAmendments') }}</p>
      </div>

      <!-- Desktop Table -->
      <div v-else class="hidden md:block overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">#</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.amendments.type') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.amendments.effectiveDate') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.amendments.description') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('common.status') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">{{ t('leases.amendments.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr v-for="amd in amendments" :key="amd.id" class="hover:bg-gray-50">
              <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ amd.amendmentNumber }}</td>
              <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ t(`leases.amendments.types.${amd.amendmentType}`) }}</td>
              <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ formatDate(amd.effectiveDate) }}</td>
              <td class="px-4 py-3 text-sm text-gray-500 max-w-[250px] truncate">{{ amd.description }}</td>
              <td class="px-4 py-3 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="statusClass(amd.status)">
                  {{ t(`leases.amendments.statuses.${amd.status}`) }}
                </span>
              </td>
              <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
                <button
                  v-if="amd.status === 'draft' || amd.status === 'pending_approval'"
                  @click="handleApprove(amd)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-green-700 bg-green-50 hover:bg-green-100"
                >
                  {{ t('leases.amendments.approve') }}
                </button>
                <button
                  v-if="amd.status === 'draft' || amd.status === 'pending_approval'"
                  @click="startReject(amd)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-red-700 bg-red-50 hover:bg-red-100"
                >
                  {{ t('leases.amendments.reject') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Mobile Cards -->
      <div class="md:hidden space-y-3">
        <div v-for="amd in amendments" :key="amd.id" class="border rounded-lg p-4">
          <div class="flex justify-between items-start mb-2">
            <div>
              <span class="text-sm font-medium text-gray-900">{{ amd.amendmentNumber }}</span>
              <span class="ml-2 text-xs text-gray-500">{{ t(`leases.amendments.types.${amd.amendmentType}`) }}</span>
            </div>
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="statusClass(amd.status)">
              {{ t(`leases.amendments.statuses.${amd.status}`) }}
            </span>
          </div>
          <p class="text-sm text-gray-500 mb-2">{{ amd.description }}</p>
          <div class="flex justify-between text-xs text-gray-400">
            <span>{{ formatDate(amd.effectiveDate) }}</span>
            <span v-if="amd.newRent">{{ formatCurrency(amd.newRent.amount, amd.newRent.currency) }}</span>
          </div>
          <div v-if="amd.status === 'draft' || amd.status === 'pending_approval'" class="mt-3 flex gap-2">
            <button @click="handleApprove(amd)" class="flex-1 btn-outline text-xs text-green-700 border-green-200 hover:bg-green-50">
              {{ t('leases.amendments.approve') }}
            </button>
            <button @click="startReject(amd)" class="flex-1 btn-outline text-xs text-red-700 border-red-200 hover:bg-red-50">
              {{ t('leases.amendments.reject') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Reject Confirmation -->
    <div v-if="rejectingAmendment" class="fixed inset-0 z-50 overflow-y-auto" aria-modal="true">
      <div class="flex min-h-screen items-center justify-center px-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="rejectingAmendment = null"></div>
        <div class="relative w-full max-w-md bg-white rounded-lg shadow-xl p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('leases.amendments.rejectTitle') }}</h3>
          <textarea
            v-model="rejectReason"
            rows="3"
            class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 text-sm"
            :placeholder="t('leases.amendments.rejectReasonPlaceholder')"
          ></textarea>
          <div class="mt-4 flex justify-end gap-3">
            <button @click="rejectingAmendment = null" class="btn-outline text-sm">{{ t('common.cancel') }}</button>
            <button @click="confirmReject" :disabled="!rejectReason.trim()" class="btn-primary text-sm bg-red-600 hover:bg-red-700 disabled:opacity-50">
              {{ t('leases.amendments.reject') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Modal -->
    <CreateAmendmentModal
      :is-open="showCreateModal"
      :lease-id="leaseId"
      @close="showCreateModal = false"
      @created="onAmendmentCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { ExclamationTriangleIcon, DocumentTextIcon, PlusIcon } from '@heroicons/vue/24/outline'
import CreateAmendmentModal from './CreateAmendmentModal.vue'
import { leaseApi } from '@/services/leaseApi'
import type { LeaseAmendment } from '@/types/amendment'

const { t, locale } = useI18n()

const props = defineProps<{
  leaseId: string
  leaseStatus: string
}>()

const emit = defineEmits<{
  (e: 'amendment-created'): void
}>()

const amendments = ref<LeaseAmendment[]>([])
const loading = ref(false)
const errorMsg = ref('')
const showCreateModal = ref(false)
const rejectingAmendment = ref<LeaseAmendment | null>(null)
const rejectReason = ref('')

const canCreate = computed(() => ['active', 'expiring_soon'].includes(props.leaseStatus))

function statusClass(status: string): string {
  const classes: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-800',
    pending_approval: 'bg-yellow-100 text-yellow-800',
    approved: 'bg-green-100 text-green-800',
    rejected: 'bg-red-100 text-red-800',
    superseded: 'bg-blue-100 text-blue-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  return new Intl.NumberFormat('fr-FR', { style: 'currency', currency, minimumFractionDigits: 0, maximumFractionDigits: 0 }).format(amount)
}

async function loadAmendments() {
  loading.value = true
  errorMsg.value = ''
  try {
    amendments.value = await leaseApi.listAmendments(props.leaseId)
  } catch {
    errorMsg.value = t('leases.amendments.fetchFailed')
  } finally {
    loading.value = false
  }
}

async function handleApprove(amd: LeaseAmendment) {
  try {
    await leaseApi.approveAmendment(props.leaseId, amd.id)
    await loadAmendments()
    emit('amendment-created')
  } catch {
    errorMsg.value = t('leases.amendments.approveFailed')
  }
}

function startReject(amd: LeaseAmendment) {
  rejectingAmendment.value = amd
  rejectReason.value = ''
}

async function confirmReject() {
  if (!rejectingAmendment.value || !rejectReason.value.trim()) return
  try {
    await leaseApi.rejectAmendment(props.leaseId, rejectingAmendment.value.id, { reason: rejectReason.value })
    rejectingAmendment.value = null
    await loadAmendments()
  } catch {
    errorMsg.value = t('leases.amendments.rejectFailed')
  }
}

async function onAmendmentCreated() {
  showCreateModal.value = false
  await loadAmendments()
  emit('amendment-created')
}

onMounted(loadAmendments)
</script>
