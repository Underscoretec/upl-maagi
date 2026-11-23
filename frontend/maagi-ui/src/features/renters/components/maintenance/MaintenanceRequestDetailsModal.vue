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
            <DialogPanel class="w-full max-w-4xl transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <div class="flex items-center justify-between mb-6">
                <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900">
                  {{ request.title }}
                </DialogTitle>
                <button
                  @click="$emit('close')"
                  class="text-gray-400 hover:text-gray-600"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <!-- Main Content -->
                <div class="lg:col-span-2 space-y-6">
                  <!-- Request Details -->
                  <div class="bg-gray-50 rounded-lg p-4">
                    <h4 class="text-base font-medium text-gray-900 mb-3">{{ $t('renter.maintenance.requestDetails') }}</h4>
                    <div class="space-y-3">
                      <div>
                        <span class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.description') }}:</span>
                        <p class="mt-1 text-sm text-gray-900">{{ request.description }}</p>
                      </div>
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <span class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.category') }}:</span>
                          <p class="mt-1 text-sm text-gray-900 capitalize">{{ $t(`renter.maintenance.categories.${request.category}`) }}</p>
                        </div>
                        <div>
                          <span class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.priorityLabel') }}:</span>
                          <span 
                            class="mt-1 inline-flex items-center px-2 py-1 rounded text-xs font-medium"
                            :class="getPriorityBadgeClass(request.priority)"
                          >
                            {{ $t(`renter.maintenance.priority.${request.priority}`) }}
                          </span>
                        </div>
                        <div>
                          <span class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.location') }}:</span>
                          <p class="mt-1 text-sm text-gray-900">{{ request.location }}</p>
                        </div>
                        <div>
                          <span class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.reportedDate') }}:</span>
                          <p class="mt-1 text-sm text-gray-900">{{ formatDate(request.reportedDate) }}</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Progress Timeline -->
                  <div class="bg-white border border-gray-200 rounded-lg p-4">
                    <h4 class="text-base font-medium text-gray-900 mb-4">{{ $t('renter.maintenance.progressTimeline') }}</h4>
                    <div class="space-y-3">
                      <div class="flex items-center space-x-3">
                        <div class="flex-shrink-0">
                          <div class="w-8 h-8 bg-green-500 rounded-full flex items-center justify-center">
                            <CheckIcon class="w-5 h-5 text-white" />
                          </div>
                        </div>
                        <div class="flex-1">
                          <p class="text-sm font-medium text-gray-900">{{ $t('renter.maintenance.status.submitted') }}</p>
                          <p class="text-xs text-gray-500">{{ formatDate(request.reportedDate) }}</p>
                        </div>
                      </div>
                      
                      <div v-if="request.status !== 'submitted'" class="flex items-center space-x-3">
                        <div class="flex-shrink-0">
                          <div class="w-8 h-8 bg-green-500 rounded-full flex items-center justify-center">
                            <CheckIcon class="w-5 h-5 text-white" />
                          </div>
                        </div>
                        <div class="flex-1">
                          <p class="text-sm font-medium text-gray-900">{{ $t('renter.maintenance.status.acknowledged') }}</p>
                          <p class="text-xs text-gray-500">{{ $t('renter.maintenance.requestReceived') }}</p>
                        </div>
                      </div>

                      <div v-if="request.assignedContractorName" class="flex items-center space-x-3">
                        <div class="flex-shrink-0">
                          <div class="w-8 h-8 bg-green-500 rounded-full flex items-center justify-center">
                            <CheckIcon class="w-5 h-5 text-white" />
                          </div>
                        </div>
                        <div class="flex-1">
                          <p class="text-sm font-medium text-gray-900">{{ $t('renter.maintenance.status.assigned') }}</p>
                          <p class="text-xs text-gray-500">{{ $t('renter.maintenance.assignedTo') }}: {{ request.assignedContractorName }}</p>
                        </div>
                      </div>

                      <div v-if="request.status === 'in_progress'" class="flex items-center space-x-3">
                        <div class="flex-shrink-0">
                          <div class="w-8 h-8 bg-blue-500 rounded-full flex items-center justify-center">
                            <WrenchScrewdriverIcon class="w-5 h-5 text-white" />
                          </div>
                        </div>
                        <div class="flex-1">
                          <p class="text-sm font-medium text-gray-900">{{ $t('renter.maintenance.status.in_progress') }}</p>
                          <p class="text-xs text-gray-500">{{ $t('renter.maintenance.workInProgress') }}</p>
                        </div>
                      </div>

                      <div v-if="request.status === 'completed'" class="flex items-center space-x-3">
                        <div class="flex-shrink-0">
                          <div class="w-8 h-8 bg-green-500 rounded-full flex items-center justify-center">
                            <CheckIcon class="w-5 h-5 text-white" />
                          </div>
                        </div>
                        <div class="flex-1">
                          <p class="text-sm font-medium text-gray-900">{{ $t('renter.maintenance.status.completed') }}</p>
                          <p class="text-xs text-gray-500">{{ formatDate(request.completedDate || '') }}</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Images -->
                  <div v-if="request.images && request.images.length > 0" class="bg-white border border-gray-200 rounded-lg p-4">
                    <h4 class="text-base font-medium text-gray-900 mb-4">{{ $t('renter.maintenance.attachments') }}</h4>
                    <div class="grid grid-cols-2 md:grid-cols-3 gap-4">
                      <div v-for="image in request.images" :key="image.id" class="relative">
                        <img
                          :src="image.thumbnailUrl || image.url"
                          :alt="image.caption || 'Maintenance image'"
                          class="w-full h-24 object-cover rounded-lg border border-gray-200"
                        />
                        <div class="absolute inset-0 bg-black bg-opacity-0 hover:bg-opacity-25 transition-opacity rounded-lg flex items-center justify-center">
                          <EyeIcon class="w-6 h-6 text-white opacity-0 hover:opacity-100 transition-opacity" />
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Sidebar -->
                <div class="space-y-6">
                  <!-- Status Card -->
                  <div class="bg-white border border-gray-200 rounded-lg p-4">
                    <h4 class="text-base font-medium text-gray-900 mb-3">{{ $t('renter.maintenance.currentStatus') }}</h4>
                    <div class="space-y-3">
                      <div>
                        <span 
                          class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
                          :class="getStatusBadgeClass(request.status)"
                        >
                          {{ $t(`renter.maintenance.status.${request.status}`) }}
                        </span>
                      </div>
                      
                      <div v-if="request.scheduledDate" class="text-sm">
                        <span class="font-medium text-gray-500">{{ $t('renter.maintenance.scheduled') }}:</span>
                        <p class="text-gray-900">{{ formatDate(request.scheduledDate) }}</p>
                      </div>

                      <div v-if="request.estimatedCost" class="text-sm">
                        <span class="font-medium text-gray-500">{{ $t('renter.maintenance.estimatedCost') }}:</span>
                        <p class="text-gray-900">${{ request.estimatedCost }}</p>
                      </div>

                      <div v-if="request.actualCost" class="text-sm">
                        <span class="font-medium text-gray-500">{{ $t('renter.maintenance.actualCost') }}:</span>
                        <p class="text-gray-900">${{ request.actualCost }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Actions -->
                  <div class="bg-white border border-gray-200 rounded-lg p-4">
                    <h4 class="text-base font-medium text-gray-900 mb-3">{{ $t('common.actionsTitle') }}</h4>
                    <div class="space-y-2">
                      <button
                        v-if="canContactSupport"
                        class="w-full inline-flex justify-center items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
                      >
                        <ChatBubbleLeftIcon class="h-4 w-4 mr-2" />
                        {{ $t('renter.maintenance.contactSupport') }}
                      </button>

                      <button
                        v-if="request.status === 'completed' && !request.tenantRating"
                        class="w-full inline-flex justify-center items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
                      >
                        <StarIcon class="h-4 w-4 mr-2" />
                        {{ $t('renter.maintenance.rateService') }}
                      </button>

                      <button
                        v-if="canEdit"
                        class="w-full inline-flex justify-center items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
                      >
                        <PencilIcon class="h-4 w-4 mr-2" />
                        {{ $t('common.edit') }}
                      </button>

                      <button
                        v-if="canCancel"
                        class="w-full inline-flex justify-center items-center px-3 py-2 border border-red-300 shadow-sm text-sm leading-4 font-medium rounded-md text-red-700 bg-red-50 hover:bg-red-100"
                      >
                        <XMarkIcon class="h-4 w-4 mr-2" />
                        {{ $t('common.cancel') }}
                      </button>
                    </div>
                  </div>

                  <!-- Rating (if completed) -->
                  <div v-if="request.tenantRating" class="bg-white border border-gray-200 rounded-lg p-4">
                    <h4 class="text-base font-medium text-gray-900 mb-3">{{ $t('renter.maintenance.yourRating') }}</h4>
                    <div class="flex items-center space-x-1 mb-2">
                      <StarIcon 
                        v-for="i in 5" 
                        :key="i"
                        class="w-5 h-5"
                        :class="i <= request.tenantRating ? 'text-yellow-400' : 'text-gray-300'"
                      />
                    </div>
                    <p class="text-sm text-gray-600">{{ request.tenantRating }}/5 stars</p>
                  </div>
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
  CheckIcon,
  WrenchScrewdriverIcon,
  EyeIcon,
  ChatBubbleLeftIcon,
  StarIcon,
  PencilIcon
} from '@heroicons/vue/24/outline'
import type { MaintenanceRequest } from '@/types/maintenance'

interface Props {
  request: MaintenanceRequest
}

interface Emits {
  (event: 'close'): void
  (event: 'updated', request: MaintenanceRequest): void
}

const props = defineProps<Props>()
defineEmits<Emits>()

const canEdit = computed(() => {
  return ['submitted', 'acknowledged'].includes(props.request.status)
})

const canCancel = computed(() => {
  return ['submitted', 'acknowledged', 'assigned'].includes(props.request.status)
})

const canContactSupport = computed(() => {
  return !['completed', 'closed', 'cancelled'].includes(props.request.status)
})

const formatDate = (dateString: string): string => {
  if (!dateString) return ''
  return formatTimestamp(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const getStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    acknowledged: 'bg-yellow-100 text-yellow-800',
    assigned: 'bg-orange-100 text-orange-800',
    in_progress: 'bg-purple-100 text-purple-800',
    waiting_parts: 'bg-gray-100 text-gray-800',
    waiting_approval: 'bg-gray-100 text-gray-800',
    completed: 'bg-green-100 text-green-800',
    closed: 'bg-gray-100 text-gray-800',
    cancelled: 'bg-red-100 text-red-800',
    on_hold: 'bg-yellow-100 text-yellow-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getPriorityBadgeClass = (priority: string): string => {
  const classes: Record<string, string> = {
    low: 'bg-green-100 text-green-800',
    medium: 'bg-yellow-100 text-yellow-800',
    high: 'bg-orange-100 text-orange-800',
    urgent: 'bg-red-100 text-red-800'
  }
  return classes[priority] || 'bg-gray-100 text-gray-800'
}
</script>