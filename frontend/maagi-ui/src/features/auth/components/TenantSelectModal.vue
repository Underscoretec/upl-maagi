<template>
  <div
    v-if="visible"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
    @click.self="$emit('cancel')"
  >
    <div
      class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 overflow-hidden"
      role="dialog"
      :aria-label="t('auth.tenantSelect.title')"
      aria-modal="true"
    >
      <div class="px-6 py-5 border-b border-gray-200">
        <h3 class="text-lg font-semibold text-gray-900">
          {{ t('auth.tenantSelect.title') }}
        </h3>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('auth.tenantSelect.description') }}
        </p>
      </div>

      <div class="px-6 py-4 space-y-3 max-h-80 overflow-y-auto">
        <button
          v-for="tenant in tenants"
          :key="tenant.tenant_id"
          type="button"
          class="w-full text-left px-4 py-3 rounded-lg border-2 transition-colors hover:border-primary-400 hover:bg-primary-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
          :class="[
            selectedTenantId === tenant.tenant_id
              ? 'border-primary-500 bg-primary-50'
              : 'border-gray-200 bg-white'
          ]"
          @click="selectedTenantId = tenant.tenant_id"
        >
          <div class="flex items-center justify-between">
            <div>
              <p class="font-medium text-gray-900">{{ tenant.tenant_name || t('auth.tenantSelect.unnamed') }}</p>
              <p v-if="tenant.user_role" class="text-sm text-gray-500">
                {{ translateRole(tenant) }}
              </p>
            </div>
            <div
              v-if="selectedTenantId === tenant.tenant_id"
              class="flex-shrink-0 text-primary-600"
            >
              <CheckCircleIcon class="h-6 w-6" />
            </div>
          </div>
        </button>
      </div>

      <div class="px-6 py-4 border-t border-gray-200 flex justify-end gap-3">
        <button
          type="button"
          class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
          @click="$emit('cancel')"
        >
          {{ t('auth.tenantSelect.cancel') }}
        </button>
        <button
          type="button"
          :disabled="!selectedTenantId"
          class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          @click="handleSelect"
        >
          {{ t('auth.tenantSelect.continue') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckCircleIcon } from '@heroicons/vue/24/solid'
import type { TenantOption } from '@/types/auth'

const props = defineProps<{
  visible: boolean
  tenants: TenantOption[]
}>()

const emit = defineEmits<{
  select: [tenantId: string]
  cancel: []
}>()

const { t, te } = useI18n()
const selectedTenantId = ref<string>('')

// Translate role using slug (preferred) or fallback to raw name
function translateRole(tenant: TenantOption): string {
  const slug = tenant.user_role_slug
  if (slug) {
    const key = `auth.tenantSelect.roles.${slug}`
    if (te(key)) return t(key)
  }
  return tenant.user_role
}

// Try to restore last selected tenant from localStorage
watch(() => props.visible, (isVisible) => {
  if (isVisible && props.tenants.length > 0) {
    const lastTenantId = localStorage.getItem('maagi_last_tenant_id')
    if (lastTenantId && props.tenants.some(t => t.tenant_id === lastTenantId)) {
      selectedTenantId.value = lastTenantId
    } else {
      selectedTenantId.value = ''
    }
  }
})

function handleSelect() {
  if (selectedTenantId.value) {
    // Remember selection
    localStorage.setItem('maagi_last_tenant_id', selectedTenantId.value)
    emit('select', selectedTenantId.value)
  }
}
</script>
