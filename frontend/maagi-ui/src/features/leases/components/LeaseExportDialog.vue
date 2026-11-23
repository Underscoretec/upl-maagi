<template>
  <div class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="lease-export-title" role="dialog" aria-modal="true">
    <div class="flex items-end justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="cancel" />
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block px-4 pt-5 pb-4 overflow-hidden text-left align-bottom bg-white rounded-lg shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <div class="sm:flex sm:items-start">
          <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-primary-100 sm:mx-0 sm:h-10 sm:w-10">
            <ArrowDownTrayIcon class="w-6 h-6 text-primary-600" aria-hidden="true" />
          </div>
          <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left w-full">
            <h3 id="lease-export-title" class="text-lg font-medium leading-6 text-gray-900">
              {{ t('leases.export.title') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500">{{ t('leases.export.subtitle') }}</p>
          </div>
        </div>

        <form class="mt-5 space-y-4" @submit.prevent="handleConfirm">
          <!-- Status scope (card-style toggle, mirrors the report submit form) -->
          <fieldset>
            <legend class="text-sm font-medium text-gray-700 mb-2">{{ t('leases.export.scope_label') }}</legend>
            <label
              :class="[
                'flex items-start gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
                form.activeOnly
                  ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                  : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
              ]"
            >
              <input
                v-model="form.activeOnly"
                type="checkbox"
                class="mt-1 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                data-testid="lease-export-active-only"
              />
              <span>
                <span class="font-medium">{{ t('leases.export.active_only') }}</span>
                <span class="block text-xs text-gray-500">{{ t('leases.export.active_only_hint') }}</span>
              </span>
            </label>
          </fieldset>

          <!-- Column families (card-style toggles, one per column family) -->
          <fieldset>
            <legend class="text-sm font-medium text-gray-700 mb-2">{{ t('leases.export.columns_label') }}</legend>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <label
                :class="[
                  'flex items-start gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
                  form.includeRenter
                    ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                    : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
                ]"
              >
                <input
                  v-model="form.includeRenter"
                  type="checkbox"
                  class="mt-1 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  data-testid="lease-export-include-renter"
                />
                <span class="font-medium">{{ t('leases.export.include_renter') }}</span>
              </label>

              <label
                :class="[
                  'flex items-start gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
                  form.includeProperty
                    ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                    : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
                ]"
              >
                <input
                  v-model="form.includeProperty"
                  type="checkbox"
                  class="mt-1 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  data-testid="lease-export-include-property"
                />
                <span class="font-medium">{{ t('leases.export.include_property') }}</span>
              </label>

              <label
                :class="[
                  'flex items-start gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
                  form.includeOwner
                    ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                    : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
                ]"
              >
                <input
                  v-model="form.includeOwner"
                  type="checkbox"
                  class="mt-1 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  data-testid="lease-export-include-owner"
                />
                <span class="font-medium">{{ t('leases.export.include_owner') }}</span>
              </label>

              <label
                :class="[
                  'flex items-start gap-2 px-3 py-2 rounded-md border cursor-pointer transition-colors text-sm',
                  form.includeLegacyIds
                    ? 'bg-primary-50 border-primary-500 text-primary-700 ring-1 ring-primary-500'
                    : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50',
                ]"
              >
                <input
                  v-model="form.includeLegacyIds"
                  type="checkbox"
                  class="mt-1 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  data-testid="lease-export-include-legacy-ids"
                />
                <span>
                  <span class="font-medium">{{ t('leases.export.include_legacy_ids') }}</span>
                  <span class="block text-xs text-gray-500">{{ t('leases.export.include_legacy_ids_hint') }}</span>
                </span>
              </label>
            </div>
          </fieldset>

          <!-- Error -->
          <div v-if="error" class="p-3 rounded-md bg-red-50 border border-red-200 text-sm text-red-700" role="alert">
            {{ error }}
          </div>

          <!-- Actions -->
          <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
            <button
              type="submit"
              class="w-full inline-flex justify-center items-center gap-2 rounded-md border border-transparent shadow-sm px-4 py-2 bg-primary-600 text-base font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="loading"
              data-testid="lease-export-confirm"
            >
              <span
                v-if="loading"
                class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full"
                aria-hidden="true"
              />
              <ArrowDownTrayIcon v-else class="h-4 w-4" aria-hidden="true" />
              {{ loading ? t('leases.export.exporting') : t('leases.export.confirm') }}
            </button>
            <button
              type="button"
              class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:w-auto sm:text-sm sm:mr-3 disabled:opacity-50"
              :disabled="loading"
              @click="cancel"
              data-testid="lease-export-cancel"
            >
              {{ t('common.cancel') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDownTrayIcon } from '@heroicons/vue/24/outline'
import { leaseApi, type ExportLeasesOptions } from '@/services/leaseApi'

const { t } = useI18n()

const emit = defineEmits<{
  close: []
}>()

// Sensible defaults: scope to active leases (most common operational use), include
// renter + property by default, leave owner + legacy_ids off (advanced / migration).
const form = reactive<ExportLeasesOptions>({
  activeOnly: true,
  includeRenter: true,
  includeProperty: true,
  includeOwner: false,
  includeLegacyIds: false,
})

const loading = ref(false)
const error = ref<string | null>(null)

async function handleConfirm(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    const blob = await leaseApi.exportLeases(form)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.rel = 'noopener'
    a.download = `leases_export_${new Date().toISOString().split('T')[0]}.csv`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    emit('close')
  } catch (err: unknown) {
    const anyErr = err as { status?: number; response?: { status?: number } }
    const status = anyErr?.status ?? anyErr?.response?.status
    if (status === 403) {
      error.value = t('leases.export.error_forbidden_legacy_ids')
    } else {
      error.value = (err as Error)?.message ?? t('leases.export.error_generic')
    }
  } finally {
    loading.value = false
  }
}

function cancel(): void {
  if (loading.value) return
  emit('close')
}
</script>
