<template>
  <div class="rounded-lg border border-gray-100 bg-white px-5 py-4 shadow-sm" data-testid="country-first-invoice-simulator">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h4 class="text-sm font-semibold text-gray-900">{{ t('admin.config.country.simulator.title') }}</h4>
        <p class="mt-0.5 text-xs text-gray-500">{{ t('admin.config.country.simulator.hint') }}</p>
      </div>
    </div>

    <!-- Inputs -->
    <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-4">
      <div>
        <label :for="`sim-rent-${code}`" class="block text-xs font-medium text-gray-600">{{ t('admin.config.country.simulator.rent') }}</label>
        <input
          :id="`sim-rent-${code}`"
          v-model="rent"
          type="number"
          min="0"
          inputmode="numeric"
          data-testid="sim-rent"
          :placeholder="t('admin.config.country.simulator.rentPlaceholder')"
          class="mt-1 block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
      <div>
        <label :for="`sim-currency-${code}`" class="block text-xs font-medium text-gray-600">{{ t('admin.config.country.simulator.currency') }}</label>
        <input
          :id="`sim-currency-${code}`"
          v-model="currencyInput"
          type="text"
          data-testid="sim-currency"
          class="mt-1 block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
        />
      </div>
      <div>
        <label :for="`sim-lease-type-${code}`" class="block text-xs font-medium text-gray-600">{{ t('admin.config.country.simulator.leaseType') }}</label>
        <select
          :id="`sim-lease-type-${code}`"
          v-model="leaseType"
          data-testid="sim-lease-type"
          class="mt-1 block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
        >
          <option value="residential">{{ t('admin.config.country.simulator.leaseTypeResidential') }}</option>
          <option value="commercial">{{ t('admin.config.country.simulator.leaseTypeCommercial') }}</option>
        </select>
      </div>
      <div class="flex items-end">
        <button
          type="button"
          data-testid="sim-run"
          class="w-full rounded-md border border-transparent bg-primary-600 px-3 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 disabled:opacity-50"
          :disabled="loading"
          @click="run"
        >{{ loading ? t('common.loading') : t('admin.config.country.simulator.run') }}</button>
      </div>
    </div>

    <div v-if="error" class="mt-3 rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="sim-error">{{ error }}</div>

    <!-- Result -->
    <div v-else-if="result" class="mt-5 space-y-5" data-testid="sim-result">
      <p v-if="result.rulesOnly" class="rounded-md bg-gray-50 p-2 text-xs text-gray-500">
        {{ t('admin.config.country.simulator.rulesOnlyNote') }}
      </p>

      <!-- Payment-profile rules -->
      <div>
        <h5 class="text-xs font-semibold uppercase tracking-wide text-gray-500">{{ t('admin.config.country.simulator.profileRules') }}</h5>
        <ul class="mt-2 divide-y divide-gray-50 rounded-md border border-gray-100">
          <li v-for="pr in result.profileRules" :key="pr.name" class="flex items-center justify-between gap-3 px-3 py-1.5 text-sm">
            <span class="text-gray-600">{{ pr.name }}</span>
            <span class="flex items-center gap-2">
              <code class="text-xs text-gray-900">{{ formatValue(pr.value) }}</code>
              <span :class="levelBadge(pr.level)">{{ levelLabel(pr.level) }}</span>
            </span>
          </li>
        </ul>
      </div>

      <!-- Fee rules -->
      <div v-if="result.feeRules.length">
        <h5 class="text-xs font-semibold uppercase tracking-wide text-gray-500">{{ t('admin.config.country.simulator.feeRules') }}</h5>
        <div class="mt-2 overflow-x-auto rounded-md border border-gray-100">
          <table class="min-w-full divide-y divide-gray-100 text-sm">
            <tbody class="divide-y divide-gray-50">
              <tr v-for="fr in result.feeRules" :key="fr.code" :class="fr.applied ? '' : 'opacity-50'">
                <td class="px-3 py-1.5 font-mono text-xs text-gray-900">{{ fr.code }}</td>
                <td class="px-3 py-1.5 text-xs text-gray-500">{{ fr.kind }}</td>
                <td class="px-3 py-1.5"><span :class="levelBadge(fr.level)">{{ levelLabel(fr.level) }}</span></td>
                <td class="px-3 py-1.5 text-right text-xs">
                  <span v-if="fr.applied && fr.computedMinor != null" class="font-medium text-gray-900">{{ money(fr.computedMinor) }}</span>
                  <span v-else class="text-gray-400">{{ fr.applied ? t('admin.config.country.simulator.applied') : t('admin.config.country.simulator.notApplied') }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Composed lines + total (only when a rent was given) -->
      <div v-if="!result.rulesOnly && result.lines.length">
        <h5 class="text-xs font-semibold uppercase tracking-wide text-gray-500">{{ t('admin.config.country.simulator.lines') }}</h5>
        <div class="mt-2 overflow-x-auto rounded-md border border-gray-100">
          <table class="min-w-full divide-y divide-gray-100 text-sm">
            <tbody class="divide-y divide-gray-50">
              <tr v-for="(l, i) in result.lines" :key="`${l.code}-${i}`">
                <td class="px-3 py-1.5 text-gray-700">{{ l.description || l.code }}</td>
                <td class="px-3 py-1.5 text-right text-xs tabular-nums text-gray-500">{{ l.quantity }} × {{ money(l.unitPriceMinor) }}</td>
                <td class="px-3 py-1.5 text-right text-sm font-medium tabular-nums text-gray-900">{{ money(l.totalMinor) }}</td>
              </tr>
            </tbody>
            <tfoot>
              <tr class="border-t border-gray-200 bg-gray-50/60">
                <td class="px-3 py-2 text-sm font-semibold text-gray-900" colspan="2">{{ t('admin.config.country.simulator.total') }}</td>
                <td class="px-3 py-2 text-right text-sm font-bold tabular-nums text-gray-900" data-testid="sim-total">{{ money(result.totalMinor) }}</td>
              </tr>
            </tfoot>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { configApi, type FirstInvoicePreview } from '@/services/configApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'

const props = defineProps<{ code: string; currency?: string }>()

const { t } = useI18n()

const rent = ref<string>('')
const currencyInput = ref<string>(props.currency || 'XOF')
const leaseType = ref<string>('residential')
const loading = ref(false)
const error = ref('')
const result = ref<FirstInvoicePreview | null>(null)

function money(minor: number): string {
  const cur = currencyInput.value || 'XOF'
  return formatMoney(fromMinorUnits(minor, cur), cur)
}

function formatValue(v: unknown): string {
  if (v === null || v === undefined) return '—'
  if (typeof v === 'string') return v
  try {
    return JSON.stringify(v)
  } catch {
    return String(v)
  }
}

function levelLabel(level: string): string {
  const key = `admin.config.country.simulator.level.${level}`
  const label = t(key)
  return label === key ? level : label
}
function levelBadge(level: string): string {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-medium'
  return level === 'country' ? `${base} bg-primary-100 text-primary-700` : `${base} bg-gray-100 text-gray-500`
}

async function run() {
  if (!props.code) return
  loading.value = true
  error.value = ''
  try {
    const rentRaw = String(rent.value ?? '').trim()
    const rentNum = rentRaw === '' ? NaN : Number(rentRaw)
    result.value = await configApi.previewCountryFirstInvoice(props.code, {
      rent: !Number.isNaN(rentNum) && rentNum > 0 ? rentNum : undefined,
      currency: currencyInput.value || undefined,
      leaseType: leaseType.value || undefined,
    })
  } catch (err) {
    error.value = (err as Error).message || t('admin.config.country.simulator.failed')
    result.value = null
  } finally {
    loading.value = false
  }
}

// Auto-run the rules-only view whenever the selected country changes, so the panel
// shows the resolved rules immediately without requiring a rent.
watch(
  () => props.code,
  code => {
    result.value = null
    error.value = ''
    rent.value = ''
    currencyInput.value = props.currency || 'XOF'
    if (code) run()
  },
  { immediate: true }
)
</script>
