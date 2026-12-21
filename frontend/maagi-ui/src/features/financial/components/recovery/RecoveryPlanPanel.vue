<template>
  <section class="rounded-lg border border-gray-200" :data-testid="`recovery-plan-${plan.id}`">
    <header class="flex flex-wrap items-start justify-between gap-3 border-b border-gray-100 px-4 py-3">
      <div class="min-w-0">
        <p class="text-sm font-semibold text-gray-900">
          {{ t('paymentCenter.recovery.panel.title', { amount: money(plan.total), count: plan.instalmentsTotal }, plan.instalmentsTotal) }}
        </p>
        <p class="text-xs text-gray-500">
          <template v-if="plan.agreementRef">{{ t('paymentCenter.recovery.panel.agreement', { ref: plan.agreementRef }) }} · </template>
          {{ t('paymentCenter.recovery.panel.proposed', { name: plan.createdByName || '—', date: formatCalendarDate(plan.createdAt) }) }}
        </p>
      </div>
      <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="STATUS_STYLE[plan.status]" data-testid="recovery-plan-status">
        {{ t(`paymentCenter.recovery.status.${plan.status}`) }}
      </span>
    </header>

    <div class="space-y-3 px-4 py-3">
      <div v-if="plan.status === 'approved' || plan.status === 'completed'">
        <div class="flex justify-between text-xs text-gray-600">
          <span>{{ t('paymentCenter.recovery.panel.dueSoFar', { amount: money(plan.dueSoFar), done: plan.instalmentsDue, count: plan.instalmentsTotal }) }}</span>
          <span v-if="plan.nextDueOn">{{ t('paymentCenter.recovery.panel.next', { date: formatCalendarDate(plan.nextDueOn) }) }}</span>
        </div>
        <div class="mt-1 h-1.5 overflow-hidden rounded-full bg-gray-100" aria-hidden="true">
          <div class="h-full rounded-full bg-violet-500" :style="{ width: `${progress}%` }" />
        </div>
      </div>
      <p v-if="plan.debt > plan.total && plan.status === 'requested'" class="text-xs text-gray-600">
        {{ t('paymentCenter.recovery.panel.restDueNow', { owed: money(plan.debt), amount: money(plan.debt - plan.total) }) }}
      </p>
      <p v-if="plan.notes" class="text-sm text-gray-700">{{ plan.notes }}</p>
      <p v-if="plan.decisionReason && (plan.status === 'rejected' || plan.status === 'cancelled')" class="text-xs text-gray-600">
        {{ t('paymentCenter.recovery.panel.reason', { reason: plan.decisionReason }) }}
      </p>

      <div class="overflow-x-auto">
        <table class="w-full text-sm" data-testid="recovery-plan-schedule">
          <thead class="text-xs uppercase tracking-wide text-gray-500">
            <tr>
              <th class="py-1 pr-3 text-left font-medium">#</th>
              <th class="py-1 pr-3 text-left font-medium">{{ t('paymentCenter.recovery.dueOn') }}</th>
              <th class="py-1 text-right font-medium">{{ t('paymentCenter.recovery.amount') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-for="inst in shown" :key="inst.seq" :class="inst.due ? 'text-gray-500' : 'text-gray-900'">
              <td class="py-1 pr-3 tabular-nums">{{ inst.seq }}</td>
              <td class="py-1 pr-3">
                {{ formatCalendarDate(inst.dueOn) }}
                <span v-if="inst.due" class="ml-1 text-xs">· {{ t('paymentCenter.recovery.panel.fallenDue') }}</span>
              </td>
              <td class="py-1 text-right tabular-nums">{{ money(inst.amount) }}</td>
            </tr>
          </tbody>
        </table>
        <button v-if="plan.instalments.length > LIMIT" type="button" class="mt-1 text-xs font-medium text-primary-700 hover:underline" @click="all = !all">
          {{ all ? t('paymentCenter.recovery.panel.showLess') : t('paymentCenter.recovery.panel.showAll', { count: plan.instalments.length }) }}
        </button>
      </div>

      <div v-if="actions.length" class="flex flex-wrap justify-end gap-2 pt-1">
        <button
          v-for="a in actions"
          :key="a"
          type="button"
          class="px-3 py-1 text-sm"
          :class="a === 'approve' ? 'btn-primary' : 'btn-secondary'"
          :disabled="busy"
          :data-testid="`recovery-plan-${a}`"
          @click="act(a)"
        >
          {{ t(`paymentCenter.recovery.actions.${a}`) }}
        </button>
      </div>
      <p v-if="error" class="text-right text-xs text-red-700" role="alert" data-testid="recovery-plan-error">{{ error }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { recoveryPlansApi, recoveryPlanErrorCode, type RecoveryPlan, type RecoveryPlanAction, type RecoveryPlanStatus } from '@/services/recoveryPlansApi'
import { confirmDialog, promptDialog } from '@/composables/useConfirmDialog'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { recoveryPlanError } from './recoveryPlanErrors'

/**
 * One recovery plan: its instalments and where it stands, with the actions open to it. Approving
 * and rejecting are the agency owner's; the server refuses anyone else and the refusal is shown.
 */
const props = defineProps<{ plan: RecoveryPlan }>()
const emit = defineEmits<{ (e: 'changed', plan: RecoveryPlan): void }>()
const { t, te } = useI18n()

const LIMIT = 6
const all = ref(false)
const busy = ref(false)
const error = ref('')

const STATUS_STYLE: Record<RecoveryPlanStatus, string> = {
  requested: 'bg-amber-50 text-amber-800',
  approved: 'bg-violet-50 text-violet-800',
  completed: 'bg-green-50 text-green-800',
  rejected: 'bg-gray-100 text-gray-600',
  cancelled: 'bg-gray-100 text-gray-600',
}

const shown = computed(() => (all.value ? props.plan.instalments : props.plan.instalments.slice(0, LIMIT)))
const progress = computed(() => (props.plan.total > 0 ? Math.round((props.plan.dueSoFar / props.plan.total) * 100) : 0))
const actions = computed<RecoveryPlanAction[]>(() => {
  if (props.plan.status === 'requested') return ['reject', 'cancel', 'approve']
  if (props.plan.status === 'approved') return ['cancel']
  return []
})

function money(amount: number): string {
  return formatMoney(amount, props.plan.currency)
}

async function act(action: RecoveryPlanAction): Promise<void> {
  let reason = ''
  if (action === 'reject' || action === 'cancel') {
    const answer = await promptDialog({
      title: t(`paymentCenter.recovery.dialogs.${action}.title`),
      message: t(`paymentCenter.recovery.dialogs.${action}.message${action === 'cancel' && props.plan.status === 'approved' ? 'Approved' : ''}`, { name: titledName(props.plan.ownerName, props.plan.ownerSalutation, t) }),
      inputLabel: t('paymentCenter.recovery.dialogs.reason'),
      required: false,
      confirmLabel: t(`paymentCenter.recovery.actions.${action}`),
      tone: 'danger',
    })
    if (answer === null) return
    reason = answer
  } else {
    const ok = await confirmDialog({
      title: t('paymentCenter.recovery.dialogs.approve.title'),
      message: t('paymentCenter.recovery.dialogs.approve.message', { name: titledName(props.plan.ownerName, props.plan.ownerSalutation, t), amount: money(props.plan.total), count: props.plan.instalmentsTotal }),
      confirmLabel: t('paymentCenter.recovery.actions.approve'),
    })
    if (!ok) return
  }
  busy.value = true
  error.value = ''
  try {
    emit('changed', await recoveryPlansApi.act(props.plan.id, action, reason))
  } catch (err) {
    error.value = recoveryPlanError(t, te, recoveryPlanErrorCode(err))
  } finally {
    busy.value = false
  }
}
</script>
