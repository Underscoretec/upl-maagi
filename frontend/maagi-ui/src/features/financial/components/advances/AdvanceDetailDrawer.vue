<template>
  <Teleport to="body">
    <div v-if="advance" class="fixed inset-0 z-40 bg-black/40" data-testid="advance-detail-backdrop" @click="close" />
    <aside
      v-if="advance"
      class="fixed inset-y-0 right-0 z-50 w-full max-w-xl overflow-y-auto bg-white shadow-2xl"
      role="dialog"
      aria-modal="true"
      :aria-label="t('owner.advances.detail.ariaLabel')"
      data-testid="advance-detail-drawer"
      @keydown.esc="close"
    >
      <header class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-gray-200 bg-white px-6 py-4">
        <div class="min-w-0 flex-1">
          <p class="text-xs uppercase tracking-wide text-gray-500">{{ kindLabel(advance.kind) }}</p>
          <h2 class="mt-0.5 truncate text-lg font-semibold text-gray-900">{{ titledName(advance.owner_name, advance.owner_salutation, t) || t('owner.advances.table.unknownOwner') }}</h2>
          <span :class="['mt-2 inline-flex px-2 py-1 text-xs font-semibold rounded-full', statusClass(advance.status)]">
            {{ statusLabel(advance.status) }}
          </span>
        </div>
        <button
          type="button"
          class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600"
          :aria-label="t('common.close')"
          data-testid="advance-detail-close"
          @click="close"
        >
          <XMarkIcon class="h-5 w-5" aria-hidden="true" />
        </button>
      </header>

      <div class="space-y-6 px-6 py-5">
        <p v-if="actionError" class="rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert" data-testid="advance-detail-error">
          {{ actionError }}
        </p>

        <!-- Amounts -->
        <div class="grid grid-cols-2 gap-4">
          <div class="rounded-lg border p-4">
            <p class="text-sm text-gray-500">{{ t('owner.advances.table.amount') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(advance.principal_amount) }}</p>
          </div>
          <div class="rounded-lg border p-4">
            <p class="text-sm text-gray-500">{{ t('owner.advances.table.outstanding') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900" data-testid="advance-detail-outstanding">{{ money(advance.outstanding_amount) }}</p>
          </div>
        </div>

        <!-- Terms -->
        <section>
          <h3 class="mb-2 text-sm font-semibold text-gray-900">{{ t('owner.advances.detail.terms') }}</h3>
          <dl class="divide-y divide-gray-100 rounded-lg border text-sm">
            <div v-for="row in terms" :key="row.label" class="flex justify-between gap-4 px-4 py-2.5">
              <dt class="text-gray-500">{{ row.label }}</dt>
              <dd class="text-right text-gray-900">{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <section v-if="advance.reason || advance.agreement_note">
          <h3 class="mb-2 text-sm font-semibold text-gray-900">{{ t('owner.advances.table.reason') }}</h3>
          <p class="whitespace-pre-line text-sm text-gray-700">{{ advanceReason(advance) }}</p>
          <template v-if="advance.agreement_note">
            <h3 class="mb-2 mt-4 text-sm font-semibold text-gray-900">{{ t('owner.advances.record.agreementNote') }}</h3>
            <p class="whitespace-pre-line text-sm text-gray-700">{{ advance.agreement_note }}</p>
          </template>
        </section>

        <!-- Recovery history -->
        <section>
          <h3 class="mb-2 text-sm font-semibold text-gray-900">{{ t('owner.advances.detail.recoveries') }}</h3>
          <p v-if="loadingRecoveries" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
          <p v-else-if="recoveries.length === 0" class="text-sm text-gray-500" data-testid="advance-recoveries-empty">
            {{ t('owner.advances.detail.noRecoveries') }}
          </p>
          <table v-else class="min-w-full divide-y divide-gray-200 rounded-lg border text-sm" data-testid="advance-recoveries">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-4 py-2 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('owner.advances.table.date') }}</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('owner.advances.detail.recovered') }}</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('owner.advances.detail.remainingAfter') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="r in recoveries" :key="r.id">
                <td class="whitespace-nowrap px-4 py-2 text-gray-700">{{ formatTimestamp(r.recouped_at) }}</td>
                <td class="whitespace-nowrap px-4 py-2 text-right text-gray-900">{{ money(r.amount) }}</td>
                <td class="whitespace-nowrap px-4 py-2 text-right text-gray-700">{{ money(r.remaining_after) }}</td>
              </tr>
            </tbody>
          </table>
        </section>

        <!-- Reason entry for reject / write-off -->
        <section v-if="pending" class="rounded-lg border border-gray-200 p-4" data-testid="advance-reason-form">
          <label class="mb-1 block text-sm font-medium text-gray-700" for="advance-action-reason">
            {{ pending === 'reject' ? t('owner.advances.reject.reason') : t('owner.advances.writeOff.reason') }}
          </label>
          <p v-if="pending === 'writeOff'" class="mb-2 text-xs text-gray-500">{{ t('owner.advances.writeOff.hint') }}</p>
          <textarea id="advance-action-reason" v-model="reasonText" rows="3" class="input w-full" data-testid="advance-action-reason"></textarea>
          <div class="mt-3 flex justify-end gap-2">
            <button type="button" class="btn-outline text-sm" @click="pending = null">{{ t('common.cancel') }}</button>
            <button type="button" class="btn-primary text-sm" :disabled="busy" data-testid="advance-confirm-action" @click="confirm">
              {{ pending === 'reject' ? t('owner.advances.actions.reject') : t('owner.advances.actions.writeOff') }}
            </button>
          </div>
        </section>
      </div>

      <footer v-if="!pending" class="sticky bottom-0 flex flex-wrap justify-end gap-2 border-t border-gray-200 bg-white px-6 py-4">
        <router-link :to="{ name: 'owners-detail', params: { id: advance.owner_id } }" class="btn-outline mr-auto text-sm" data-testid="advance-open-owner">
          {{ t('owner.advances.detail.openOwner') }}
        </router-link>
        <template v-if="canAct && isRequested">
          <button type="button" class="btn-outline text-sm" :disabled="busy" data-testid="advance-reject" @click="startReason('reject')">
            {{ t('owner.advances.actions.reject') }}
          </button>
          <button type="button" class="btn-primary text-sm" :disabled="busy" data-testid="advance-approve" @click="approve">
            {{ t('owner.advances.actions.approve') }}
          </button>
        </template>
        <button v-if="canAct && isRecoverable" type="button" class="btn-outline text-sm" :disabled="busy" data-testid="advance-write-off" @click="startReason('writeOff')">
          {{ t('owner.advances.actions.writeOff') }}
        </button>
      </footer>
    </aside>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { formatMoney } from '@/utils/currency'
import { formatTimestamp } from '@/utils/date'
import { ownerAdvanceApi, type AdvanceRecoupment, type MoneyResponse, type OwnerAdvance } from '@/services/ownerAdvanceApi'
import { advanceErrorMessage } from '@/features/owners/utils/advanceErrors'
import { useAdvanceLabels } from './useAdvanceLabels'

const props = defineProps<{ advance: OwnerAdvance | null; canAct: boolean }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'changed'): void }>()

const { t, te } = useI18n()
const { advanceReason, statusClass, statusLabel, kindLabel, fundingLabel, recoveryLabel, recoupmentLabel } = useAdvanceLabels()

const recoveries = ref<AdvanceRecoupment[]>([])
const loadingRecoveries = ref(false)
const busy = ref(false)
const actionError = ref('')
const pending = ref<'reject' | 'writeOff' | null>(null)
const reasonText = ref('')

const isRequested = computed(() => props.advance?.status === 'requested')
const isRecoverable = computed(() => ['disbursed', 'partially_recouped'].includes(props.advance?.status ?? ''))

function money(m: MoneyResponse | null | undefined): string {
  return m ? formatMoney(m.amount_major ?? m.amount, m.currency) : '-'
}

const terms = computed(() => {
  const a = props.advance
  if (!a) return []
  const rows = [
    { label: t('owner.advances.table.date'), value: formatTimestamp(a.requested_at) },
    { label: t('owner.advances.table.fundingSource'), value: fundingLabel(a.funding_source) },
    { label: t('owner.advances.table.recoveryStart'), value: recoveryLabel(a.recovery_start) },
    { label: t('owner.advances.record.recoupmentMode'), value: recoupmentLabel(a) },
  ]
  if (a.fee_amount) rows.push({ label: t('owner.advances.detail.fee'), value: money(a.fee_amount) })
  if (a.disbursed_at) rows.push({ label: t('owner.advances.detail.paidOut'), value: formatTimestamp(a.disbursed_at) })
  if (a.fully_recouped_at) rows.push({ label: t('owner.advances.detail.fullyRecovered'), value: formatTimestamp(a.fully_recouped_at) })
  return rows
})

async function loadRecoveries() {
  recoveries.value = []
  const a = props.advance
  if (!a || a.status === 'requested' || a.status === 'rejected') return
  loadingRecoveries.value = true
  try {
    recoveries.value = await ownerAdvanceApi.recoupments(a.owner_id, a.id)
  } catch (err) {
    actionError.value = advanceErrorMessage(t, te, err)
  } finally {
    loadingRecoveries.value = false
  }
}

function close() {
  emit('close')
}

function startReason(kind: 'reject' | 'writeOff') {
  pending.value = kind
  reasonText.value = ''
  actionError.value = ''
}

async function run(action: () => Promise<unknown>) {
  busy.value = true
  actionError.value = ''
  try {
    await action()
    pending.value = null
    emit('changed')
  } catch (err) {
    actionError.value = advanceErrorMessage(t, te, err)
  } finally {
    busy.value = false
  }
}

function approve() {
  const a = props.advance
  if (a) run(() => ownerAdvanceApi.approve(a.owner_id, a.id))
}

function confirm() {
  const a = props.advance
  if (!a) return
  const reason = reasonText.value.trim()
  if (reason.length < 5) {
    actionError.value = t('owner.advances.reject.reasonRequired')
    return
  }
  if (pending.value === 'reject') run(() => ownerAdvanceApi.reject(a.owner_id, a.id, reason))
  else run(() => ownerAdvanceApi.writeOff(a.owner_id, a.id, reason))
}

watch(
  () => props.advance?.id,
  () => {
    pending.value = null
    actionError.value = ''
    loadRecoveries()
  },
  { immediate: true }
)
</script>
