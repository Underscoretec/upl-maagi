<template>
  <section class="bg-white border border-gray-200 rounded-2xl shadow-sm" data-testid="cfg-renter-policy-panel">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><rect x="3" y="5" width="18" height="14" rx="2" /><path d="M3 10h18" /></svg>
      </span>
      <div>
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('accountingSettings.renterPolicy.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('accountingSettings.renterPolicy.subtitle') }}</p>
      </div>
    </div>

    <div v-if="loading" class="py-10 text-center"><div class="animate-spin rounded-full h-7 w-7 border-b-2 border-primary-600 mx-auto"></div></div>

    <div v-else class="px-5 py-2">
      <div class="grid grid-cols-[1fr_auto] gap-4 items-start py-3.5 border-b border-gray-50">
        <div>
          <p class="text-sm font-medium text-gray-900">{{ t('accountingSettings.renterPolicy.allowPartial') }}</p>
          <p class="text-xs text-gray-500 mt-0.5">{{ t('accountingSettings.renterPolicy.allowPartialHelp') }}</p>
        </div>
        <button type="button" role="switch" :aria-checked="policy.allowPartialPayments" data-testid="cfg-renter-partial"
          class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0" :class="policy.allowPartialPayments ? 'bg-primary-600' : 'bg-gray-300'"
          @click="policy.allowPartialPayments = !policy.allowPartialPayments">
          <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="policy.allowPartialPayments ? 'translate-x-4' : ''"></span>
        </button>
      </div>
      <div class="grid grid-cols-[1fr_auto] gap-4 items-start py-3.5">
        <div>
          <p class="text-sm font-medium text-gray-900">{{ t('accountingSettings.renterPolicy.allowOverpay') }}</p>
          <p class="text-xs text-gray-500 mt-0.5">{{ t('accountingSettings.renterPolicy.allowOverpayHelp') }}</p>
        </div>
        <button type="button" role="switch" :aria-checked="policy.allowOverpayment" data-testid="cfg-renter-overpay"
          class="relative mt-0.5 w-10 h-6 rounded-full transition flex-shrink-0" :class="policy.allowOverpayment ? 'bg-primary-600' : 'bg-gray-300'"
          @click="policy.allowOverpayment = !policy.allowOverpayment">
          <span class="absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition" :class="policy.allowOverpayment ? 'translate-x-4' : ''"></span>
        </button>
      </div>
      <div class="mt-2 rounded-lg bg-blue-50/60 border border-blue-100 px-3 py-2 flex items-start gap-2">
        <svg class="w-4 h-4 text-blue-500 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></svg>
        <p class="text-xs text-blue-700/90 leading-relaxed">{{ t('paymentMethodCatalog.about.settlementNote') }}</p>
      </div>
    </div>

    <div class="px-5 py-3 border-t border-gray-100 flex items-center justify-end gap-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-renter-saved">{{ t('accountingSettings.saveSuccess', 'Saved') }}</span>
      <span v-if="error" class="text-sm text-red-600">{{ error }}</span>
      <button type="button" class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty" data-testid="cfg-renter-save" @click="save">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
        {{ saving ? t('accountingSettings.saving', 'Saving…') : t('accountingSettings.save', 'Save changes') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { renterPaymentPolicyApi } from '@/services/renterPaymentPolicyApi'

const { t } = useI18n()
const emit = defineEmits<{ (e: 'saved'): void }>()

const policy = reactive({ allowPartialPayments: true, allowOverpayment: true })
let loaded = { allowPartialPayments: true, allowOverpayment: true }
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const isDirty = computed(() =>
  policy.allowPartialPayments !== loaded.allowPartialPayments || policy.allowOverpayment !== loaded.allowOverpayment,
)

async function load() {
  try {
    const p = await renterPaymentPolicyApi.get()
    policy.allowPartialPayments = p.allowPartialPayments
    policy.allowOverpayment = p.allowOverpayment
    loaded = { allowPartialPayments: p.allowPartialPayments, allowOverpayment: p.allowOverpayment }
  } catch { /* defaults */ }
}
onMounted(async () => { await load(); loading.value = false })

async function save() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.renterPaymentPolicy'),
  })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const p = await renterPaymentPolicyApi.update({ allowPartialPayments: policy.allowPartialPayments, allowOverpayment: policy.allowOverpayment }, reason)
    policy.allowPartialPayments = p.allowPartialPayments
    policy.allowOverpayment = p.allowOverpayment
    loaded = { allowPartialPayments: p.allowPartialPayments, allowOverpayment: p.allowOverpayment }
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    error.value = (e as Error)?.message || t('accountingSettings.saveError', 'Failed to save')
  } finally {
    saving.value = false
  }
}
</script>
