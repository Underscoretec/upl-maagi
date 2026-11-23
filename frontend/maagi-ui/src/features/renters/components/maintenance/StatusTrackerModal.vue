<template>
  <TransitionRoot as="template" :show="true">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <div class="flex items-center justify-between mb-6">
                <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900">
                  {{ $t('renter.maintenance.trackStatus') }}
                </DialogTitle>
                <button
                  @click="$emit('close')"
                  class="text-gray-400 hover:text-gray-600"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <div class="space-y-4">
                <div v-for="request in activeRequests" :key="request.id" class="border border-gray-200 rounded-lg p-4">
                  <div class="flex items-start justify-between mb-3">
                    <div>
                      <h4 class="text-base font-medium text-gray-900">{{ request.title }}</h4>
                      <p class="text-sm text-gray-600">{{ request.category }} • {{ request.location }}</p>
                    </div>
                    <span 
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getStatusBadgeClass(request.status)"
                    >
                      {{ $t(`renter.maintenance.status.${request.status}`) }}
                    </span>
                  </div>

                  <!-- Progress Bar -->
                  <div class="mb-3">
                    <div class="flex items-center justify-between text-xs text-gray-600 mb-1">
                      <span>{{ getProgressLabel(request.status) }}</span>
                      <span>{{ getProgressPercentage(request.status) }}%</span>
                    </div>
                    <div class="w-full bg-gray-200 rounded-full h-2">
                      <div 
                        class="h-2 rounded-full transition-all duration-300"
                        :class="getProgressBarClass(request.status)"
                        :style="{ width: `${getProgressPercentage(request.status)}%` }"
                      ></div>
                    </div>
                  </div>

                  <!-- Details -->
                  <div class="grid grid-cols-2 gap-4 text-sm">
                    <div>
                      <span class="text-gray-500">{{ $t('renter.maintenance.reportedDate') }}:</span>
                      <span class="ml-1 text-gray-900">{{ formatDate(request.reportedDate) }}</span>
                    </div>
                    <div v-if="request.scheduledDate">
                      <span class="text-gray-500">{{ $t('renter.maintenance.scheduled') }}:</span>
                      <span class="ml-1 text-gray-900">{{ formatDate(request.scheduledDate) }}</span>
                    </div>
                    <div v-if="request.assignedContractorName">
                      <span class="text-gray-500">{{ $t('renter.maintenance.assignedTo') }}:</span>
                      <span class="ml-1 text-gray-900">{{ request.assignedContractorName }}</span>
                    </div>
                    <div v-if="request.estimatedCost">
                      <span class="text-gray-500">{{ $t('renter.maintenance.estimated') }}:</span>
                      <span class="ml-1 text-gray-900">${{ request.estimatedCost }}</span>
                    </div>
                  </div>

                  <!-- Actions -->
                  <div class="flex items-center justify-end space-x-2 mt-3">
                    <button
                      @click="$emit('view-details', request)"
                      class="text-sm text-blue-600 hover:text-blue-700 font-medium"
                    >
                      {{ $t('common.viewDetails') }}
                    </button>
                  </div>
                </div>

                <div v-if="activeRequests.length === 0" class="text-center py-8">
                  <CheckCircleIcon class="mx-auto h-12 w-12 text-gray-400 mb-4" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">
                    {{ $t('renter.maintenance.noActiveRequests') }}
                  </h3>
                  <p class="text-sm text-gray-500">
                    {{ $t('renter.maintenance.allRequestsComplete') }}
                  </p>
                </div>
              </div>

              <div class="mt-6 flex justify-end">
                <button
                  @click="$emit('close')"
                  class="inline-flex justify-center rounded-md border border-transparent bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
                >
                  {{ $t('common.close') }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatTimestamp } from '@/utils/date'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  XMarkIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import type { MaintenanceRequest } from '@/types/maintenance'

interface Props {
  requests: MaintenanceRequest[]
}

interface Emits {
  (event: 'close'): void
  (event: 'view-details', request: MaintenanceRequest): void
}

const props = defineProps<Props>()
defineEmits<Emits>()

const activeRequests = computed(() => {
  return props.requests.filter(r => 
    !['completed', 'closed', 'cancelled'].includes(r.status)
  )
})

const formatDate = (dateString: string | null | undefined): string => {
  return formatTimestamp(dateString, { format: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const getStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    acknowledged: 'bg-yellow-100 text-yellow-800',
    assigned: 'bg-orange-100 text-orange-800',
    in_progress: 'bg-purple-100 text-purple-800',
    waiting_parts: 'bg-gray-100 text-gray-800',
    waiting_approval: 'bg-gray-100 text-gray-800',
    on_hold: 'bg-yellow-100 text-yellow-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getProgressLabel = (status: string): string => {
  const labels: Record<string, string> = {
    submitted: 'Request submitted',
    acknowledged: 'Request acknowledged',
    assigned: 'Contractor assigned',
    in_progress: 'Work in progress',
    waiting_parts: 'Waiting for parts',
    waiting_approval: 'Waiting for approval',
    on_hold: 'On hold'
  }
  return labels[status] || 'Processing'
}

const getProgressPercentage = (status: string): number => {
  const percentages: Record<string, number> = {
    submitted: 20,
    acknowledged: 40,
    assigned: 60,
    in_progress: 80,
    waiting_parts: 70,
    waiting_approval: 75,
    on_hold: 50
  }
  return percentages[status] || 0
}

const getProgressBarClass = (status: string): string => {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-500',
    acknowledged: 'bg-yellow-500',
    assigned: 'bg-orange-500',
    in_progress: 'bg-purple-500',
    waiting_parts: 'bg-gray-500',
    waiting_approval: 'bg-gray-500',
    on_hold: 'bg-yellow-500'
  }
  return classes[status] || 'bg-blue-500'
}
</script>