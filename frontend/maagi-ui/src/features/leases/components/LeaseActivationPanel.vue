<!--
  LeaseActivationPanel — guides an agency operator through activating a pre-active
  lease: Signature → Initial payment → Activation. The active step is derived from
  the lease's computed sub_status; each step's CTA is emitted to the parent, which
  owns the actions (sign modal, record payment, activate).
-->
<template>
  <div
    class="rounded-lg border border-blue-200 bg-blue-50/60 p-5 mb-6"
    data-testid="lease-activation-panel"
  >
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-base font-semibold text-gray-900">{{ t('leases.activation.title') }}</h2>
        <p class="mt-0.5 text-sm text-gray-600">{{ t('leases.activation.subtitle') }}</p>
      </div>
    </div>

    <!-- Stepper -->
    <ol class="mt-4 flex flex-col sm:flex-row sm:items-center gap-3 sm:gap-2">
      <li
        v-for="(step, i) in steps"
        :key="step.key"
        class="flex items-center gap-2"
        :data-testid="`activation-step-${step.key}`"
        :data-state="stepState(i)"
      >
        <span
          class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold"
          :class="stepState(i) === 'done'
            ? 'bg-green-600 text-white'
            : stepState(i) === 'active'
              ? 'bg-primary-600 text-white'
              : 'bg-gray-200 text-gray-500'"
        >
          <CheckIcon v-if="stepState(i) === 'done'" class="h-4 w-4" aria-hidden="true" />
          <template v-else>{{ i + 1 }}</template>
        </span>
        <span
          class="text-sm"
          :class="stepState(i) === 'active' ? 'font-medium text-gray-900' : 'text-gray-500'"
        >
          {{ t(`leases.activation.steps.${step.key}`) }}
        </span>
        <span v-if="i < steps.length - 1" class="hidden sm:block h-px w-6 bg-gray-300" aria-hidden="true"></span>
      </li>
    </ol>

    <!-- Initial obligation breakdown -->
    <div class="mt-4 rounded-md border border-gray-200 bg-white p-3">
      <p class="text-xs font-medium uppercase tracking-wide text-gray-400">{{ t('leases.activation.obligation.title') }}</p>

      <!-- Resolved from tenant config (deposit + prepaid + fees) when available. -->
      <dl v-if="lease.initialObligation" class="mt-2 space-y-1 text-sm">
        <div class="flex justify-between">
          <dt class="text-gray-500">{{ t('leases.activation.obligation.deposit') }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ money(lease.initialObligation.deposit) }}</dd>
        </div>
        <div class="flex justify-between">
          <dt class="text-gray-500">{{ t('leases.activation.obligation.prepaidRent') }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ money(lease.initialObligation.prepaid_rent) }}</dd>
        </div>
        <div v-for="fee in lease.initialObligation.fees" :key="fee.code" class="flex justify-between">
          <dt class="text-gray-500">{{ fee.label }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ money(fee.amount) }}</dd>
        </div>
        <div class="flex justify-between border-t border-gray-100 pt-1 font-medium">
          <dt class="text-gray-700">{{ t('leases.activation.obligation.total') }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ money(lease.initialObligation.total) }}</dd>
        </div>
        <div v-if="!lease.initialObligation.settled" class="flex justify-between text-xs">
          <dt class="text-red-600">{{ t('leases.activation.obligation.outstanding') }}</dt>
          <dd class="text-red-600 font-medium tabular-nums">{{ money(lease.initialObligation.outstanding) }}</dd>
        </div>
      </dl>

      <!-- Fallback (deposit + prepaid heuristic) until the resolved obligation loads. -->
      <dl v-else class="mt-2 space-y-1 text-sm">
        <div class="flex justify-between">
          <dt class="text-gray-500">{{ t('leases.activation.obligation.deposit') }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ formatCurrency(lease.securityDeposit || 0) }}</dd>
        </div>
        <div class="flex justify-between">
          <dt class="text-gray-500">{{ t('leases.activation.obligation.prepaidRent') }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ formatCurrency(lease.rentAmount || 0) }}</dd>
        </div>
        <div class="flex justify-between border-t border-gray-100 pt-1 font-medium">
          <dt class="text-gray-700">{{ t('leases.activation.obligation.total') }}</dt>
          <dd class="text-gray-900 tabular-nums">{{ formatCurrency(obligationTotal) }}</dd>
        </div>
      </dl>
    </div>

    <!-- CTA for the active step -->
    <div class="mt-4">
      <button
        v-if="activeStep === 'sign'"
        type="button"
        class="btn btn-primary inline-flex items-center gap-1.5"
        data-testid="activation-cta-sign"
        @click="$emit('sign')"
      >
        {{ t('leases.activation.cta.sign') }}
      </button>
      <button
        v-else-if="activeStep === 'payment'"
        type="button"
        class="btn btn-primary inline-flex items-center gap-1.5"
        data-testid="activation-cta-payment"
        @click="$emit('record-payment')"
      >
        {{ t('leases.activation.cta.payment') }}
      </button>
      <button
        v-else-if="activeStep === 'activate'"
        type="button"
        class="btn btn-primary inline-flex items-center gap-1.5"
        data-testid="activation-cta-activate"
        :disabled="activating"
        @click="$emit('activate')"
      >
        {{ activating ? t('leases.activation.cta.activating') : t('leases.activation.cta.activate') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckIcon } from '@heroicons/vue/24/outline'
import { formatCurrency, formatMoney, fromMinorUnits } from '@/utils/currency'
import type { LeaseInitialObligation, LeaseMoney } from '@/types/lease'

interface ActivationLease {
  subStatus?: string
  securityDeposit?: number
  rentAmount?: number
  initialObligation?: LeaseInitialObligation
}

// Format a backend Money ({ amount minor units, currency }).
function money(m?: LeaseMoney | null): string {
  if (!m) return '—'
  return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency)
}

const props = withDefaults(defineProps<{ lease: ActivationLease; activating?: boolean }>(), {
  activating: false,
})

defineEmits<{ sign: []; 'record-payment': []; activate: [] }>()

const { t } = useI18n()

const steps = [
  { key: 'sign' },
  { key: 'payment' },
  { key: 'activate' },
] as const

// Map the computed sub_status to the active step.
const activeStep = computed<'sign' | 'payment' | 'activate'>(() => {
  switch (props.lease?.subStatus) {
    case 'ready_for_signature': return 'sign'
    case 'awaiting_initial_payment': return 'payment'
    case 'ready_to_activate': return 'activate'
    default: return 'sign'
  }
})

const activeIndex = computed(() => steps.findIndex(s => s.key === activeStep.value))

function stepState(i: number): 'done' | 'active' | 'todo' {
  if (i < activeIndex.value) return 'done'
  if (i === activeIndex.value) return 'active'
  return 'todo'
}

const obligationTotal = computed(() => (props.lease?.securityDeposit || 0) + (props.lease?.rentAmount || 0))
</script>
