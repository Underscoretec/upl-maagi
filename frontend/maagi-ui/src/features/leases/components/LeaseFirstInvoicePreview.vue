<template>
  <div
    data-testid="lease-first-invoice-preview"
    class="rounded-xl border border-gray-200 bg-gray-50 p-4"
  >
    <div class="mb-2 flex items-center justify-between">
      <h4 class="text-sm font-semibold text-gray-900">
        {{ t('leases.wizard.firstInvoicePreview.title') }}
      </h4>
      <span v-if="loading" class="text-xs text-gray-400">{{
        t('leases.wizard.firstInvoicePreview.loading')
      }}</span>
    </div>
    <p class="mb-3 text-xs text-gray-500">{{ t('leases.wizard.firstInvoicePreview.subtitle') }}</p>

    <div
      v-if="error"
      data-testid="first-invoice-preview-error"
      class="rounded-md bg-red-50 p-2 text-xs text-red-700"
    >
      {{ error }}
    </div>

    <template v-else-if="preview">
      <ul class="divide-y divide-gray-200">
        <li
          v-for="line in preview.lines"
          :key="line.code"
          class="flex items-baseline justify-between gap-3 py-1.5 text-sm"
        >
          <span class="text-gray-700">
            {{ line.description }}
            <span v-if="line.quantity && line.quantity !== 1" class="ml-1 text-xs text-gray-400"
              >×{{ line.quantity }}</span
            >
          </span>
          <span class="font-medium tabular-nums text-gray-900">{{ money(line.totalMinor) }}</span>
        </li>
      </ul>
      <div class="mt-2 flex items-baseline justify-between border-t-2 border-gray-800 pt-2">
        <span class="text-sm font-semibold">{{
          t('leases.wizard.firstInvoicePreview.totalDue')
        }}</span>
        <span data-testid="first-invoice-preview-total" class="text-lg font-bold tabular-nums">{{
          money(preview.totalMinor)
        }}</span>
      </div>
      <p class="mt-2 text-[11px] leading-snug text-gray-400">
        {{ t('leases.wizard.firstInvoicePreview.note') }}
      </p>
    </template>

    <div v-else-if="!loading" class="py-3 text-xs text-gray-400">
      {{ t('leases.wizard.firstInvoicePreview.empty') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { configApi, type FirstInvoicePreview } from '@/services/configApi'
import { fromMinorUnits, formatCurrency, getDefaultCurrency } from '@/utils/currency'

const props = defineProps<{
  rent: number
  leaseType?: string
  compositionChoice?: string
  securityDeposit?: number
  termMonths?: number
}>()

const { t } = useI18n()
const preview = ref<FirstInvoicePreview | null>(null)
const loading = ref(false)
const error = ref('')
let timer: ReturnType<typeof setTimeout> | null = null

function money(minor: number): string {
  const currency = preview.value?.currency || getDefaultCurrency()
  return formatCurrency(fromMinorUnits(minor, currency), { style: 'currency', currency })
}

// Deposit months derived from the entered deposit (the wizard collects an amount,
// not months); omitted when there's no deposit so the config default applies.
function depositMonths(): number | undefined {
  if (!props.rent || !props.securityDeposit) return undefined
  return Math.max(1, Math.round(props.securityDeposit / props.rent))
}

async function fetchPreview() {
  if (!props.rent || props.rent <= 0) {
    preview.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    preview.value = await configApi.previewFirstInvoice({
      rent: props.rent,
      leaseType: props.leaseType || 'residential',
      compositionChoice: props.compositionChoice || undefined,
      depositMonths: depositMonths(),
      termMonths: props.termMonths,
    })
  } catch (e) {
    error.value = (e as Error)?.message || t('leases.wizard.firstInvoicePreview.error')
    preview.value = null
  } finally {
    loading.value = false
  }
}

function scheduleFetch() {
  if (timer) clearTimeout(timer)
  timer = setTimeout(fetchPreview, 350)
}

watch(
  () => [
    props.rent,
    props.leaseType,
    props.compositionChoice,
    props.securityDeposit,
    props.termMonths,
  ],
  scheduleFetch,
)
onMounted(fetchPreview)
onBeforeUnmount(() => {
  if (timer) clearTimeout(timer)
})
</script>
