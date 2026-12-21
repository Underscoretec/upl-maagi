<template>
  <section class="rounded-2xl border border-gray-200 bg-white shadow-sm" data-testid="cfg-declaration-fee-panel">
    <div class="border-b border-gray-100 px-5 py-4">
      <h3 class="text-[15px] font-semibold text-gray-900">{{ t('tax.fiscal.settings.title') }}</h3>
      <p class="text-xs text-gray-500">{{ t('tax.fiscal.settings.subtitle') }}</p>
    </div>

    <div v-if="loading" class="py-8 text-center"><div class="mx-auto h-6 w-6 animate-spin rounded-full border-b-2 border-primary-600"></div></div>

    <fieldset v-else class="px-5 py-4" :disabled="!canManageTax">
      <legend class="sr-only">{{ t('tax.fiscal.settings.title') }}</legend>
      <div class="space-y-2">
        <label
          v-for="p in POLICIES"
          :key="p"
          class="flex cursor-pointer items-start gap-3 rounded-xl border p-3"
          :class="policy === p ? 'border-primary-600 bg-primary-50' : 'border-gray-200 hover:bg-gray-50'"
        >
          <input v-model="policy" type="radio" name="declaration-fee-policy" :value="p" class="mt-0.5 h-4 w-4 text-primary-600 focus:ring-primary-500" :data-testid="`cfg-declaration-fee-${p}`" />
          <span>
            <span class="block text-sm font-medium text-gray-900">{{ t(`tax.fiscal.feePolicy.${p}`) }}</span>
            <span class="block text-xs text-gray-500">{{ t(`tax.fiscal.settings.help.${p}`) }}</span>
          </span>
        </label>
      </div>

      <div v-if="policy === 'discount'" class="mt-4 flex items-center gap-2">
        <label for="cfg-declaration-fee-percent" class="text-sm text-gray-700">{{ t('tax.fiscal.settings.discountPercent') }}</label>
        <input
          id="cfg-declaration-fee-percent"
          v-model.number="percent"
          type="number"
          min="0"
          max="100"
          step="1"
          class="w-24 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
          data-testid="cfg-declaration-fee-percent"
        />
        <span class="text-sm text-gray-500">%</span>
      </div>

      <p class="mt-3 text-xs text-gray-500">{{ t('tax.fiscal.settings.capNote') }}</p>
    </fieldset>

    <div class="flex items-center justify-end gap-3 border-t border-gray-100 px-5 py-3">
      <span v-if="saved" class="text-sm text-green-600" data-testid="cfg-declaration-fee-saved">{{ t('tax.fiscal.settings.saved') }}</span>
      <span v-if="error" class="text-sm text-red-600" role="alert" data-testid="cfg-declaration-fee-error">{{ error }}</span>
      <button
        v-if="canManageTax"
        type="button"
        class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
        :disabled="saving || loading || !isDirty || !percentValid"
        data-testid="cfg-declaration-fee-save"
        @click="save"
      >{{ saving ? t('common.saving') : t('common.save') }}</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import { configApi, type ConfigWriteItem } from '@/services/configApi'
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'

const emit = defineEmits<{ (e: 'saved'): void }>()
const { t } = useI18n()
const { canManageTax } = useTaxPermissions()

const POLICY_KEY = 'tax.declaration_fee.policy'
const PERCENT_KEY = 'tax.declaration_fee.discount_percent'
const POLICIES = ['scale', 'discount', 'waived'] as const
type Policy = (typeof POLICIES)[number]

const policy = ref<Policy>('scale')
const percent = ref(0)
const loadedPolicy = ref<Policy>('scale')
const loadedPercent = ref(0)
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const percentValid = computed(
  () => policy.value !== 'discount' || (Number.isInteger(percent.value) && percent.value >= 0 && percent.value <= 100)
)
const isDirty = computed(
  () => policy.value !== loadedPolicy.value || (policy.value === 'discount' && percent.value !== loadedPercent.value)
)

async function load() {
  try {
    const eff = await configApi.getEffective()
    const p = eff.knobs.find((k) => k.key === POLICY_KEY)?.value
    const pct = eff.knobs.find((k) => k.key === PERCENT_KEY)?.value
    const nextPolicy: Policy = (POLICIES as readonly unknown[]).includes(p) ? (p as Policy) : 'scale'
    const nextPercent = typeof pct === 'number' ? pct : 0
    policy.value = loadedPolicy.value = nextPolicy
    percent.value = loadedPercent.value = nextPercent
  } catch {
    error.value = t('tax.fiscal.settings.loadError')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function save() {
  const reason = await requestChangeReason({ kind: 'save', summary: t('tax.fiscal.settings.changeSummary') })
  if (!reason) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const items: ConfigWriteItem[] = [{ key: POLICY_KEY, value: policy.value }]
    if (policy.value === 'discount') items.push({ key: PERCENT_KEY, value: percent.value })
    await configApi.setKnobs(items, reason)
    loadedPolicy.value = policy.value
    if (policy.value === 'discount') loadedPercent.value = percent.value
    saved.value = true
    emit('saved')
    setTimeout(() => { saved.value = false }, 3000)
  } catch {
    error.value = t('tax.fiscal.settings.saveError')
  } finally {
    saving.value = false
  }
}
</script>
