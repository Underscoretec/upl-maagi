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
      <button @click="loadTransfers" class="mt-2 text-sm text-primary-600 hover:text-primary-700">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Content -->
    <div v-else>
      <!-- Header -->
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-sm font-medium text-gray-700">
          {{ t('leases.transfers.title') }}
          <span v-if="transfers.length" class="ml-1 text-gray-400">({{ transfers.length }})</span>
        </h3>
        <button
          v-if="canCreate"
          @click="showCreateModal = true"
          class="btn-primary flex items-center gap-2 text-sm"
        >
          <PlusIcon class="h-4 w-4" />
          {{ t('leases.transfers.createTransfer') }}
        </button>
      </div>

      <!-- Empty State -->
      <div v-if="transfers.length === 0" class="text-center py-8">
        <ArrowsRightLeftIcon class="h-10 w-10 text-gray-300 mx-auto mb-3" />
        <p class="text-sm text-gray-500">{{ t('leases.transfers.noTransfers') }}</p>
      </div>

      <!-- Desktop Table -->
      <div v-else class="hidden md:block overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">#</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.transfers.type') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.transfers.effectiveDate') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('leases.transfers.description') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ t('common.status') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">{{ t('leases.transfers.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr v-for="xfr in transfers" :key="xfr.id" class="hover:bg-gray-50">
              <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ xfr.transferNumber }}</td>
              <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ t(`leases.transfers.types.${xfr.transferType}`) }}</td>
              <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ formatDate(xfr.effectiveDate) }}</td>
              <td class="px-4 py-3 text-sm text-gray-500 max-w-[250px] truncate">{{ xfr.description }}</td>
              <td class="px-4 py-3 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="statusClass(xfr.status)">
                  {{ t(`leases.transfers.statuses.${xfr.status}`) }}
                </span>
              </td>
              <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
                <button
                  v-if="xfr.status === 'pending_approval'"
                  @click="handleApprove(xfr)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-green-700 bg-green-50 hover:bg-green-100"
                >
                  {{ t('leases.transfers.approve') }}
                </button>
                <button
                  v-if="xfr.status === 'pending_approval'"
                  @click="startReject(xfr)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-red-700 bg-red-50 hover:bg-red-100"
                >
                  {{ t('leases.transfers.reject') }}
                </button>
                <button
                  v-if="['draft', 'pending_approval', 'approved'].includes(xfr.status)"
                  @click="handleCancel(xfr)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-gray-700 bg-gray-50 hover:bg-gray-100"
                >
                  {{ t('leases.transfers.cancel') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Mobile Cards -->
      <div class="md:hidden space-y-3">
        <div v-for="xfr in transfers" :key="xfr.id" class="border rounded-lg p-4">
          <div class="flex justify-between items-start mb-2">
            <div>
              <span class="text-sm font-medium text-gray-900">#{{ xfr.transferNumber }}</span>
              <span class="ml-2 text-xs text-gray-500">{{ t(`leases.transfers.types.${xfr.transferType}`) }}</span>
            </div>
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="statusClass(xfr.status)">
              {{ t(`leases.transfers.statuses.${xfr.status}`) }}
            </span>
          </div>
          <p class="text-sm text-gray-500 mb-2">{{ xfr.description }}</p>
          <div class="text-xs text-gray-400">{{ formatDate(xfr.effectiveDate) }}</div>
          <div v-if="xfr.status === 'pending_approval'" class="mt-3 flex gap-2">
            <button @click="handleApprove(xfr)" class="flex-1 btn-outline text-xs text-green-700 border-green-200 hover:bg-green-50">
              {{ t('leases.transfers.approve') }}
            </button>
            <button @click="startReject(xfr)" class="flex-1 btn-outline text-xs text-red-700 border-red-200 hover:bg-red-50">
              {{ t('leases.transfers.reject') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Reject Confirmation -->
    <div v-if="rejectingTransfer" class="fixed inset-0 z-50 overflow-y-auto" aria-modal="true">
      <div class="flex min-h-screen items-center justify-center px-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="rejectingTransfer = null"></div>
        <div class="relative w-full max-w-md bg-white rounded-lg shadow-xl p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('leases.transfers.rejectTitle') }}</h3>
          <textarea
            v-model="rejectReason"
            rows="3"
            class="w-full rounded-md border-gray-300 shadow-sm focus:ring-primary-500 focus:border-primary-500 text-sm"
            :placeholder="t('leases.transfers.rejectReasonPlaceholder')"
          ></textarea>
          <div class="mt-4 flex justify-end gap-3">
            <button @click="rejectingTransfer = null" class="btn-outline text-sm">{{ t('common.cancel') }}</button>
            <button @click="confirmReject" :disabled="!rejectReason.trim()" class="btn-primary text-sm bg-red-600 hover:bg-red-700 disabled:opacity-50">
              {{ t('leases.transfers.reject') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Modal -->
    <CreateTransferModal
      :is-open="showCreateModal"
      :lease-id="leaseId"
      @close="showCreateModal = false"
      @created="onTransferCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import { ExclamationTriangleIcon, ArrowsRightLeftIcon, PlusIcon } from '@heroicons/vue/24/outline'
import CreateTransferModal from './CreateTransferModal.vue'
import { leaseApi } from '@/services/leaseApi'
import type { LeaseTransfer } from '@/types/transfer'

const { t, locale } = useI18n()

const props = defineProps<{
  leaseId: string
  leaseStatus: string
}>()

const emit = defineEmits<{
  (e: 'transfer-created'): void
}>()

const transfers = ref<LeaseTransfer[]>([])
const loading = ref(false)
const errorMsg = ref('')
const showCreateModal = ref(false)
const rejectingTransfer = ref<LeaseTransfer | null>(null)
const rejectReason = ref('')

const canCreate = computed(() => ['active', 'expiring_soon'].includes(props.leaseStatus))

function statusClass(status: string): string {
  const classes: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-800',
    pending_approval: 'bg-yellow-100 text-yellow-800',
    approved: 'bg-green-100 text-green-800',
    rejected: 'bg-red-100 text-red-800',
    completed: 'bg-blue-100 text-blue-800',
    cancelled: 'bg-gray-100 text-gray-500'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

async function loadTransfers() {
  loading.value = true
  errorMsg.value = ''
  try {
    transfers.value = await leaseApi.listTransfers(props.leaseId)
  } catch {
    errorMsg.value = t('leases.transfers.fetchFailed')
  } finally {
    loading.value = false
  }
}

async function handleApprove(xfr: LeaseTransfer) {
  try {
    await leaseApi.approveTransfer(props.leaseId, xfr.id)
    await loadTransfers()
    emit('transfer-created')
  } catch {
    errorMsg.value = t('leases.transfers.approveFailed')
  }
}

function startReject(xfr: LeaseTransfer) {
  rejectingTransfer.value = xfr
  rejectReason.value = ''
}

async function confirmReject() {
  if (!rejectingTransfer.value || !rejectReason.value.trim()) return
  try {
    await leaseApi.rejectTransfer(props.leaseId, rejectingTransfer.value.id, { reason: rejectReason.value })
    rejectingTransfer.value = null
    await loadTransfers()
  } catch {
    errorMsg.value = t('leases.transfers.rejectFailed')
  }
}

async function handleCancel(xfr: LeaseTransfer) {
  try {
    await leaseApi.cancelTransfer(props.leaseId, xfr.id)
    await loadTransfers()
  } catch {
    errorMsg.value = t('leases.transfers.cancelFailed')
  }
}

async function onTransferCreated() {
  showCreateModal.value = false
  await loadTransfers()
  emit('transfer-created')
}

onMounted(loadTransfers)
</script>
