<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" @close="handleClose" class="relative z-50">
      <!-- Backdrop -->
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" aria-hidden="true" />
      </TransitionChild>

      <!-- Panel -->
      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-lg transform overflow-hidden rounded-2xl bg-white shadow-2xl transition-all">
              <!-- Header -->
              <div class="border-b border-gray-200 px-6 py-4">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-lg font-semibold text-gray-900">
                    {{ t('leaseNumbering.import.confirmModal.title') }}
                  </DialogTitle>
                  <button
                    type="button"
                    @click="handleClose"
                    class="text-gray-400 hover:text-gray-500 transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 rounded"
                    :aria-label="t('common.close')"
                  >
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>
                <p class="mt-1 text-sm text-gray-500">
                  {{ t('leaseNumbering.import.confirmModal.description') }}
                </p>
              </div>

              <!-- Body -->
              <div class="px-6 py-5">
                <!-- Loading state -->
                <div v-if="loading" class="flex items-center gap-2 text-sm text-gray-500 py-4">
                  <svg class="animate-spin h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                  </svg>
                  {{ t('leaseNumbering.import.confirmModal.loading') }}
                </div>

                <!-- Scheme details -->
                <div v-else-if="scheme" class="space-y-4">
                  <!-- Current template -->
                  <div>
                    <p class="text-xs font-medium uppercase tracking-wide text-gray-500 mb-1">
                      {{ t('leaseNumbering.import.confirmModal.currentTemplate') }}
                    </p>
                    <code class="block text-sm font-mono bg-gray-50 border border-gray-200 rounded px-3 py-2 text-gray-900 break-all">
                      {{ scheme.template }}
                    </code>
                  </div>

                  <!-- Sample numbers -->
                  <div v-if="scheme.samples && scheme.samples.length > 0">
                    <p class="text-xs font-medium uppercase tracking-wide text-gray-500 mb-1">
                      {{ t('leaseNumbering.import.confirmModal.sampleNumbers') }}
                    </p>
                    <ul class="space-y-1">
                      <li
                        v-for="(sample, idx) in scheme.samples"
                        :key="idx"
                        class="font-mono text-sm bg-gray-50 border border-gray-200 rounded px-3 py-1.5 text-gray-900"
                      >
                        {{ sample }}
                      </li>
                    </ul>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="border-t border-gray-200 px-6 py-4 flex flex-col-reverse sm:flex-row sm:justify-end gap-3">
                <button
                  type="button"
                  @click="handleChangeScheme"
                  class="inline-flex justify-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 shadow-sm hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                >
                  {{ t('leaseNumbering.import.confirmModal.changeScheme') }}
                </button>
                <button
                  type="button"
                  @click="handleConfirmAndProceed"
                  :disabled="confirming || loading || !scheme"
                  class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
                >
                  <svg v-if="confirming" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                  </svg>
                  {{ t('leaseNumbering.import.confirmModal.confirmAndProceed') }}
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
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { leaseNumberingApi } from '@/services/leaseNumberingApi'
import type { LeaseNumberingScheme } from '@/services/leaseNumberingApi'

// ---------------------------------------------------------------------------
// Props & emits
// ---------------------------------------------------------------------------

interface Props {
  isOpen: boolean
}

const props = defineProps<Props>()

const emit = defineEmits<{
  confirm: []
  close: []
}>()

// ---------------------------------------------------------------------------
// State
// ---------------------------------------------------------------------------

const { t } = useI18n()
const router = useRouter()

const loading = ref(false)
const confirming = ref(false)
const scheme = ref<LeaseNumberingScheme | null>(null)

// ---------------------------------------------------------------------------
// Load scheme when modal opens
// ---------------------------------------------------------------------------

watch(
  () => props.isOpen,
  async (open) => {
    if (!open) {
      scheme.value = null
      return
    }
    loading.value = true
    try {
      scheme.value = await leaseNumberingApi.getActiveScheme()
    } catch {
      scheme.value = null
    } finally {
      loading.value = false
    }
  },
  { immediate: true }
)

// ---------------------------------------------------------------------------
// Actions
// ---------------------------------------------------------------------------

function handleClose() {
  emit('close')
}

async function handleConfirmAndProceed() {
  confirming.value = true
  try {
    await leaseNumberingApi.confirmScheme()
    emit('confirm')
  } catch {
    // Even if the confirm API fails we still allow the user to proceed —
    // the backend will treat an unconfirmed scheme gracefully.
    emit('confirm')
  } finally {
    confirming.value = false
  }
}

function handleChangeScheme() {
  emit('close')
  router.push({ name: 'settings-lease-numbering' })
}
</script>
