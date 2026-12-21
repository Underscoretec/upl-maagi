<template>
  <div class="rounded-lg border border-gray-200 bg-white">
    <!-- Collapsible header -->
    <button
      type="button"
      class="flex w-full items-center justify-between px-6 py-4 text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500"
      :aria-expanded="isOpen"
      @click="isOpen = !isOpen"
    >
      <div class="flex items-center gap-3">
        <ChevronRightIcon
          class="h-5 w-5 flex-shrink-0 text-gray-400 transition-transform"
          :class="{ 'rotate-90': isOpen }"
          aria-hidden="true"
        />
        <span class="font-semibold text-gray-900">{{ property.propertyName }}</span>
        <span class="inline-flex items-center rounded-full bg-blue-100 px-2 py-0.5 text-xs font-medium text-blue-700">
          {{ activeTenants }}
          {{ $t('owner.reports.annualStatement.tenants') }}
        </span>
      </div>
      <span class="ml-4 flex-shrink-0 text-sm font-semibold text-gray-700">
        {{ formatMoney(property.subtotal.total, currency) }}
      </span>
    </button>

    <!-- Collapsible body -->
    <div v-show="isOpen">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 text-sm">
          <thead class="bg-gray-50">
            <tr>
              <!-- Sticky first column -->
              <th
                scope="col"
                class="sticky left-0 z-10 min-w-[200px] bg-gray-50 px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-600"
              >
                {{ $t('owner.reports.annualStatement.table.tenant') }}
              </th>
              <th
                scope="col"
                class="min-w-[80px] px-3 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
              >
                {{ $t('owner.reports.annualStatement.table.rent') }}
              </th>
              <th
                scope="col"
                class="min-w-[80px] px-3 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
              >
                {{ $t('owner.reports.annualStatement.table.deposit') }}
              </th>
              <th
                scope="col"
                class="min-w-[80px] px-3 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
              >
                {{ $t('owner.reports.annualStatement.table.arrears') }}
              </th>
              <th
                v-for="month in MONTH_KEYS"
                :key="month"
                scope="col"
                class="min-w-[60px] px-2 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
              >
                {{ $t(`owner.reports.annualStatement.months.${month}`) }}
              </th>
              <th
                scope="col"
                class="min-w-[80px] px-4 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-700"
              >
                {{ $t('owner.reports.annualStatement.total') }}
              </th>
            </tr>
          </thead>

          <tbody class="divide-y divide-gray-100 bg-white">
            <tr
              v-for="(tenant, tIdx) in property.tenants"
              :key="tIdx"
              :class="[
                tenant.isVacant
                  ? 'border border-dashed border-gray-200 bg-gray-50 opacity-50'
                  : 'hover:bg-gray-50'
              ]"
            >
              <!-- Tenant name — sticky -->
              <td
                class="sticky left-0 z-10 px-4 py-3 font-medium"
                :class="[
                  tenant.isVacant
                    ? 'bg-gray-50 italic text-gray-400'
                    : 'bg-white text-gray-900'
                ]"
              >
                <span v-if="tenant.isVacant">
                  {{ $t('owner.reports.annualStatement.vacant') }}
                </span>
                <span v-else>{{ titledName(tenant.tenantName, tenant.tenantSalutation, t) }}</span>
              </td>

              <!-- Monthly rent -->
              <td class="px-3 py-3 text-right tabular-nums text-gray-600">
                <span v-if="tenant.isVacant" class="text-gray-300">—</span>
                <span v-else>{{ compactMoney(tenant.monthlyRent, currency) }}</span>
              </td>

              <!-- Deposit -->
              <td class="px-3 py-3 text-right tabular-nums text-gray-600">
                <span v-if="tenant.isVacant || !tenant.deposit" class="text-gray-300">—</span>
                <span v-else>{{ compactMoney(tenant.deposit, currency) }}</span>
              </td>

              <!-- Arrears carried forward -->
              <td class="px-3 py-3 text-right tabular-nums">
                <span v-if="tenant.isVacant || !tenant.arrears" class="text-gray-300">—</span>
                <span v-else class="font-medium text-amber-600">
                  {{ compactMoney(tenant.arrears, currency) }}
                </span>
              </td>

              <!-- Monthly cells -->
              <td
                v-for="(amount, mIdx) in tenant.months"
                :key="mIdx"
                class="px-2 py-3 text-right tabular-nums"
                :class="getCellClass(tenant, mIdx, amount)"
                :title="getCellTitle(tenant, mIdx)"
              >
                <span v-if="tenant.isVacant" class="text-gray-200">—</span>
                <span v-else-if="amount === null" class="text-gray-300">—</span>
                <span v-else-if="amount === 0" class="text-red-600">0</span>
                <span v-else>{{ compactMoney(amount, currency) }}</span>
              </td>

              <!-- Row total -->
              <td
                class="px-4 py-3 text-right font-semibold tabular-nums"
                :class="tenant.isVacant ? 'text-gray-300' : 'text-gray-900'"
              >
                <span v-if="tenant.isVacant">—</span>
                <span v-else>{{ compactMoney(tenant.total, currency) }}</span>
              </td>
            </tr>

            <!-- Property subtotal row -->
            <tr class="border-t-2 border-gray-300 bg-blue-50 font-semibold">
              <td class="sticky left-0 z-10 bg-blue-50 px-4 py-3 text-blue-900">
                {{ $t('owner.reports.annualStatement.subtotal') }}
              </td>
              <td colspan="3" class="px-3 py-3" />
              <td
                v-for="(amount, mIdx) in property.subtotal.months"
                :key="mIdx"
                class="px-2 py-3 text-right tabular-nums text-blue-900"
              >
                {{ amount ? compactMoney(amount, currency) : '—' }}
              </td>
              <td class="px-4 py-3 text-right tabular-nums text-blue-900">
                {{ compactMoney(property.subtotal.total, currency) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Arrears recovered section for this property (if any belong to tenants here) -->
      <div v-if="localArrearsRecovered.length > 0" class="border-t border-gray-200 bg-amber-50 px-6 py-4">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-amber-800">
          {{ $t('owner.reports.annualStatement.arrearsRecovered') }}
        </h3>
        <div class="space-y-2">
          <div
            v-for="(arrear, aIdx) in localArrearsRecovered"
            :key="aIdx"
            class="flex items-center justify-between text-sm"
          >
            <div>
              <span class="font-medium text-gray-900">{{ titledName(arrear.tenantName, arrear.tenantSalutation, t) }}</span>
              <span class="ml-2 text-gray-500">
                ({{ $t('owner.reports.annualStatement.arrearsOrigin') }}: {{ arrear.originPeriod }})
              </span>
            </div>
            <div class="text-right">
              <span class="font-semibold text-amber-700">{{ formatMoney(arrear.amount, currency) }}</span>
              <span class="ml-2 text-xs text-gray-500">
                — {{ monthLabel(arrear.recoveredMonth) }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ChevronRightIcon } from '@heroicons/vue/24/outline'
import type { PropertyStatement, TenantRow } from '@/types/ownerPortal'
import { formatMoney } from '@/utils/currency'

const props = defineProps<{
  property: PropertyStatement
  currency: string
  arrearsRecovered: {
    tenantName: string
    tenantSalutation?: string | null
    originPeriod: string
    recoveredMonth: number
    amount: number
  }[]
  defaultOpen?: boolean
}>()

const { t } = useI18n()

const isOpen = ref(props.defaultOpen ?? true)

const MONTH_KEYS = [
  'jan', 'feb', 'mar', 'apr', 'may', 'jun',
  'jul', 'aug', 'sep', 'oct', 'nov', 'dec'
] as const

// Only show arrears recovered for tenants that belong to this property
const localArrearsRecovered = computed(() => {
  const tenantNames = new Set(props.property.tenants.map((t) => t.tenantName))
  return props.arrearsRecovered.filter((a) => tenantNames.has(a.tenantName))
})

const activeTenants = computed(() =>
  props.property.tenants.filter((t) => !t.isVacant).length
)

function compactMoney(amount: number, currency: string): string {
  if (amount === 0) return '0'
  if (Math.abs(amount) >= 1_000_000) {
    return `${(amount / 1_000_000).toFixed(1)} M`
  }
  if (Math.abs(amount) >= 1_000) {
    return `${Math.round(amount / 1_000)} k`
  }
  return formatMoney(amount, currency)
}

/**
 * Determines the CSS class for a monthly payment cell based on lateness.
 * - amber if 1 month late (amount is 0 but rent was expected)
 * - red if 2+ months late
 */
function getCellClass(
  tenant: TenantRow,
  monthIdx: number,
  amount: number | null
): string {
  if (tenant.isVacant || amount === null) return ''
  const lateMonths = tenant.lateMonths ?? []
  const lateCount = lateMonths.filter((m) => m <= monthIdx).length
  if (lateCount >= 2) return 'bg-red-50 text-red-700'
  if (lateCount === 1) return 'bg-amber-50 text-amber-700'
  return 'text-gray-700'
}

function getCellTitle(tenant: TenantRow, monthIdx: number): string {
  if (tenant.isVacant) return ''
  const lateMonths = tenant.lateMonths ?? []
  const lateCount = lateMonths.filter((m) => m <= monthIdx).length
  if (lateCount >= 2) return t('owner.reports.annualStatement.lateTwoPlus')
  if (lateCount === 1) return t('owner.reports.annualStatement.lateOne')
  return ''
}

function monthLabel(monthIndex: number): string {
  const idx = monthIndex - 1
  if (idx < 0 || idx > 11) return ''
  return t(`owner.reports.annualStatement.months.${MONTH_KEYS[idx]}`)
}
</script>
