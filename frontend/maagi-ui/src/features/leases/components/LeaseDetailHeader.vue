<template>
  <!--
    LeaseDetailHeader — Wave 4: pending-clearance KPI tile.
    Drop this component inside any view that has access to the lease's payment list.
    It renders a tile only when pendingClearanceCount > 0.
  -->
  <div
    v-if="pendingClearanceCount > 0"
    class="rounded-lg border border-amber-200 bg-amber-50 px-5 py-4"
    data-testid="pending-clearance-kpi"
    role="status"
    :aria-label="t('lease.header.kpi.pending_clearance.label')"
  >
    <p class="text-xs font-medium uppercase tracking-wide text-amber-700">
      {{ t('lease.header.kpi.pending_clearance.label') }}
    </p>
    <p class="mt-1 text-sm font-semibold text-amber-900">
      {{ t('lease.header.kpi.pending_clearance.body', {
        n: pendingClearanceCount,
        total: formattedTotal,
      }) }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RentPayment } from '@/types/payments'
import { formatMoney } from '@/utils/currency'
import { getDefaultCurrency } from '@/utils/currency'

const props = defineProps<{
  payments: RentPayment[]
}>()

const { t } = useI18n()

const pendingPayments = computed(() =>
  props.payments.filter((p) => p.clearance_status === 'pending')
)

const pendingClearanceCount = computed(() => pendingPayments.value.length)

const pendingClearanceTotal = computed(() =>
  pendingPayments.value.reduce((sum, p) => sum + (p.amount_due?.amount ?? 0), 0)
)

const formattedTotal = computed(() =>
  formatMoney(pendingClearanceTotal.value, getDefaultCurrency())
)
</script>
