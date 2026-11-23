<template>
  <div v-if="canRead" class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-emerald-50 rounded-lg">
            <svg class="w-6 h-6 text-emerald-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.payments.title') }}</h3>
        </div>
        <span
          v-if="!loading"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
          :class="enabledCount > 0 ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800'"
        >
          {{ enabledCount > 0
            ? t('configuration.payments.badgeEnabledCount', { count: enabledCount })
            : t('configuration.payments.badgeActionNeeded') }}
        </span>
      </div>

      <div class="space-y-3">
        <p v-if="loading" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
        <p v-else-if="loadFailed" class="text-sm text-gray-500">{{ t('configuration.payments.summaryUnavailable') }}</p>
        <template v-else>
          <p v-if="gateways.length === 0" class="text-sm text-gray-600">
            {{ t('configuration.payments.noneConfigured') }}
          </p>
          <div v-for="gw in gateways" :key="gw.id" class="flex items-center justify-between">
            <span class="text-sm text-gray-600">
              {{ gw.enabled ? '✅' : '❌' }} {{ providerLabel(gw.provider) }}
              <span class="text-xs text-gray-400">({{ t(`paymentGateways.environment.${gw.environment}`) }})</span>
            </span>
          </div>
        </template>
      </div>

      <div class="mt-5 pt-5 border-t border-gray-200">
        <button
          type="button"
          class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1"
          @click="navigateToSettings"
        >
          {{ canManage ? t('configuration.payments.configureGateways') : t('configuration.payments.viewGateways') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { paymentGatewayApi, type PaymentGatewayConfig } from '@/services/paymentGatewayApi'

const { t } = useI18n()
const router = useRouter()
const { hasPermission } = useRolePermissions()

// This card is only meaningful to users who can at least see gateway
// configuration — the settings screen it links to enforces the same gate
// (plus a separate payment_gateways:manage gate for write controls).
const canRead = computed(() => hasPermission('payment_gateways', 'read'))
const canManage = computed(() => hasPermission('payment_gateways', 'manage'))

const gateways = ref<PaymentGatewayConfig[]>([])
const loading = ref(true)
const loadFailed = ref(false)

const enabledCount = computed(() => gateways.value.filter((g) => g.enabled).length)

function providerLabel(provider: string): string {
  return t(`payments.mobileMoney.providers.${provider}`, provider)
}

function navigateToSettings(): void {
  router.push({ name: 'settings-payment-gateways' })
}

onMounted(async () => {
  if (!canRead.value) {
    loading.value = false
    return
  }
  try {
    gateways.value = await paymentGatewayApi.list()
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
})
</script>
