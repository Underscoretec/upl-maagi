<template>
  <div data-testid="owner-advances-panel">
    <div class="flex items-center justify-between mb-4">
      <h2 v-if="ownerId" class="text-lg font-semibold text-gray-900">{{ t('owner.advances.title') }}</h2>
      <span v-else></span>
      <button
        v-if="ownerId"
        type="button"
        class="btn-primary text-sm"
        data-testid="record-advance-button"
        @click="showRecord = true"
      >
        {{ t('owner.advances.record.title') }}
      </button>
    </div>

    <p v-if="actionError" class="mb-4 p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm" role="alert" data-testid="advance-action-error">
      {{ actionError }}
    </p>
    <p v-if="loadError" class="mb-4 p-3 bg-red-50 border border-red-200 rounded text-red-700 text-sm" role="alert">
      {{ loadError }}
    </p>

    <div v-if="loading && rows.length === 0" class="py-8 text-center text-gray-500">{{ t('common.loading') }}</div>
    <div v-else-if="rows.length === 0" class="py-8 text-center text-gray-500" data-testid="advances-empty">
      <p class="font-medium">{{ t('owner.advances.empty.title') }}</p>
      <p class="text-sm mt-1">{{ t('owner.advances.empty.description') }}</p>
    </div>
    <div v-else class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200" data-testid="advances-table">
        <thead class="bg-gray-50">
          <tr>
            <th v-for="col in columns" :key="col" scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t(`owner.advances.table.${col}`) }}
            </th>
            <th scope="col" class="px-4 py-3"></th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr v-for="a in rows" :key="a.id" data-testid="advance-row">
            <td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">{{ formatTimestamp(a.requested_at) }}</td>
            <td v-if="!ownerId" class="px-4 py-3 text-sm">
              <router-link :to="{ name: 'owners-detail', params: { id: a.owner_id } }" class="text-primary-600 hover:underline">
                {{ t('owner.advances.table.viewOwner') }}
              </router-link>
            </td>
            <td class="px-4 py-3 text-sm text-gray-700 max-w-xs truncate" :title="a.reason">{{ a.reason }}</td>
            <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ money(a.principal_amount) }}</td>
            <td class="px-4 py-3 text-sm text-gray-900 whitespace-nowrap">{{ money(a.outstanding_amount) }}</td>
            <td class="px-4 py-3 text-sm">
              <span :class="['inline-flex px-2 py-1 text-xs font-semibold rounded-full', statusClass(a.status)]">
                {{ statusLabel(a.status) }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm text-gray-700">{{ fundingLabel(a.funding_source) }}</td>
            <td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap" data-testid="advance-recovery">{{ recoveryLabel(a.recovery_start) }}</td>
            <td class="px-4 py-3 text-sm text-right whitespace-nowrap">
              <template v-if="a.status === 'requested'">
                <button
                  type="button"
                  class="btn-primary text-xs mr-2"
                  :disabled="busyId === a.id"
                  data-testid="approve-advance"
                  @click="approve(a)"
                >
                  {{ t('owner.advances.actions.approve') }}
                </button>
                <button
                  type="button"
                  class="btn-outline text-xs"
                  :disabled="busyId === a.id"
                  data-testid="reject-advance"
                  @click="startReject(a)"
                >
                  {{ t('owner.advances.actions.reject') }}
                </button>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Reject dialog -->
    <div v-if="rejecting" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" role="dialog" aria-modal="true" data-testid="reject-dialog">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-md p-6">
        <h3 class="text-lg font-semibold text-gray-900 mb-3">{{ t('owner.advances.reject.title') }}</h3>
        <label class="block text-sm font-medium text-gray-700 mb-1" for="reject-reason">{{ t('owner.advances.reject.reason') }}</label>
        <textarea id="reject-reason" v-model="rejectReason" rows="3" class="input w-full" data-testid="reject-reason"></textarea>
        <p v-if="rejectError" class="mt-2 text-sm text-red-700" role="alert">{{ rejectError }}</p>
        <div class="flex justify-end gap-3 mt-4">
          <button type="button" class="btn-outline text-sm" @click="rejecting = null">{{ t('common.cancel') }}</button>
          <button type="button" class="btn-primary text-sm" :disabled="busyId !== null" data-testid="confirm-reject" @click="confirmReject">
            {{ t('owner.advances.actions.reject') }}
          </button>
        </div>
      </div>
    </div>

    <RecordAdvanceDialog
      v-if="showRecord && ownerId"
      :owner-id="ownerId"
      @close="showRecord = false"
      @created="onCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate, formatTimestamp } from '@/utils/date'
import { ownerAdvanceApi, type MoneyResponse, type OwnerAdvance } from '@/services/ownerAdvanceApi'
import { advanceErrorMessage } from '@/features/owners/utils/advanceErrors'
import RecordAdvanceDialog from '@/features/owners/components/RecordAdvanceDialog.vue'

const props = defineProps<{
  /** When set, shows that owner's advances; otherwise all advances of the agency. */
  ownerId?: string
  status?: string
}>()
const emit = defineEmits<{ (e: 'changed'): void }>()

const { t, te, locale } = useI18n()

const advances = ref<OwnerAdvance[]>([])
const rows = computed(() => advances.value ?? [])
const loading = ref(false)
const loadError = ref('')
const actionError = ref('')
const busyId = ref<string | null>(null)
const showRecord = ref(false)
const rejecting = ref<OwnerAdvance | null>(null)
const rejectReason = ref('')
const rejectError = ref('')

const columns = computed(() => {
  const base = ['date', 'reason', 'amount', 'outstanding', 'status', 'fundingSource', 'recoveryStart']
  return props.ownerId ? base : ['date', 'owner', ...base.slice(1)]
})

function money(m: MoneyResponse | null | undefined): string {
  return m ? formatMoney(m.amount_major ?? m.amount, m.currency) : '-'
}

const STATUS_CLASSES: Record<string, string> = {
  requested: 'bg-blue-100 text-blue-800',
  approved: 'bg-indigo-100 text-indigo-800',
  rejected: 'bg-red-100 text-red-800',
  disbursed: 'bg-yellow-100 text-yellow-800',
  partially_recouped: 'bg-orange-100 text-orange-800',
  fully_recouped: 'bg-green-100 text-green-800',
  written_off: 'bg-gray-100 text-gray-600',
}
const statusClass = (s: string) => STATUS_CLASSES[s] ?? 'bg-gray-100 text-gray-600'
const statusLabel = (s: string) => (te(`owner.advances.status.${s}`) ? t(`owner.advances.status.${s}`) : s)
const fundingLabel = (f?: string) =>
  f && te(`owner.advances.fundingSource.${f}`) ? t(`owner.advances.fundingSource.${f}`) : t('owner.advances.fundingSource.agency_funds')

function recoveryLabel(ym?: string): string {
  if (!ym || !/^\d{4}-\d{2}$/.test(ym)) return t('owner.advances.recovery.nextSettlement')
  const month = formatCalendarDate(`${ym}-01`, {
    locale: locale.value,
    format: { year: 'numeric', month: 'long', day: undefined },
  })
  return t('owner.advances.recovery.from', { month })
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const result = props.ownerId
      ? await ownerAdvanceApi.listForOwner(props.ownerId)
      : await ownerAdvanceApi.listAll({ status: props.status || undefined, limit: 100 })
    advances.value = result.items ?? []
  } catch (err) {
    advances.value = []
    loadError.value = advanceErrorMessage(t, te, err)
  } finally {
    loading.value = false
  }
}

async function approve(a: OwnerAdvance) {
  actionError.value = ''
  busyId.value = a.id
  try {
    await ownerAdvanceApi.approve(a.owner_id, a.id)
    await load()
    emit('changed')
  } catch (err) {
    actionError.value = advanceErrorMessage(t, te, err)
  } finally {
    busyId.value = null
  }
}

function startReject(a: OwnerAdvance) {
  rejecting.value = a
  rejectReason.value = ''
  rejectError.value = ''
}

async function confirmReject() {
  const a = rejecting.value
  if (!a) return
  if (rejectReason.value.trim().length < 5) {
    rejectError.value = t('owner.advances.reject.reasonRequired')
    return
  }
  busyId.value = a.id
  try {
    await ownerAdvanceApi.reject(a.owner_id, a.id, rejectReason.value.trim())
    rejecting.value = null
    await load()
    emit('changed')
  } catch (err) {
    rejectError.value = advanceErrorMessage(t, te, err)
  } finally {
    busyId.value = null
  }
}

async function onCreated() {
  showRecord.value = false
  await load()
  emit('changed')
}

watch(() => [props.ownerId, props.status], load)
onMounted(load)
</script>
