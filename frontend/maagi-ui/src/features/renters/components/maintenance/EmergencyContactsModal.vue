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
            <DialogPanel class="w-full max-w-md transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <div class="flex items-center justify-between mb-6">
                <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900">
                  {{ $t('renter.emergency.contacts') }}
                </DialogTitle>
                <button
                  @click="$emit('close')"
                  class="text-gray-400 hover:text-gray-600"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <p v-if="!contacts || contacts.length === 0" class="text-sm text-gray-600" data-testid="emergency-contacts-unavailable">
                {{ $t('renter.emergency.notAvailableYet') }}
              </p>

              <div class="space-y-4">
                <div v-for="contact in contacts" :key="contact.id" class="border border-gray-200 rounded-lg p-4">
                  <div class="flex items-start justify-between">
                    <div class="flex-1">
                      <h4 class="text-base font-medium text-gray-900">{{ contact.name }}</h4>
                      <p class="text-sm text-gray-600">{{ contact.role }}</p>
                      <div class="mt-2 space-y-1">
                        <div class="flex items-center space-x-2">
                          <PhoneIcon class="h-4 w-4 text-gray-400" />
                          <a :href="`tel:${contact.phone_number}`" class="text-sm text-blue-600 hover:text-blue-700">
                            {{ contact.phone_number }}
                          </a>
                        </div>
                        <div v-if="contact.email" class="flex items-center space-x-2">
                          <EnvelopeIcon class="h-4 w-4 text-gray-400" />
                          <a :href="`mailto:${contact.email}`" class="text-sm text-blue-600 hover:text-blue-700">
                            {{ contact.email }}
                          </a>
                        </div>
                      </div>
                      <div class="mt-2 flex items-center space-x-4 text-xs text-gray-500">
                        <span v-if="contact.is_24_7_available" class="inline-flex items-center px-2 py-1 rounded bg-green-100 text-green-800">
                          {{ $t('renter.emergency.available247') }}
                        </span>
                        <span>{{ $t('renter.emergency.responseTime', { minutes: contact.response_time_minutes }) }}</span>
                      </div>
                    </div>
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
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  XMarkIcon,
  PhoneIcon,
  EnvelopeIcon
} from '@heroicons/vue/24/outline'
import type { MaintenanceEmergencyContact } from '@/types/maintenance'

interface Props {
  contacts: MaintenanceEmergencyContact[]
}

interface Emits {
  (event: 'close'): void
}

defineProps<Props>()
defineEmits<Emits>()
</script>