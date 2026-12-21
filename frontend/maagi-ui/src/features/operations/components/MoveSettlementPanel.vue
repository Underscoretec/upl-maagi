<template>
  <section>
    <div class="mb-2 flex items-center justify-between">
      <h3 class="flex items-center gap-2 text-xs font-medium uppercase tracking-wide text-gray-500">
        {{ t('moveEvents.settlement.title') }}
        <span v-if="settlement?.status === 'finalized'" class="rounded-full bg-teal-100 px-2 py-0.5 text-[10px] font-semibold text-teal-800">{{ t('moveEvents.settlement.finalized') }}</span>
      </h3>
    </div>

    <div v-if="loading" class="py-2 text-xs text-gray-400">{{ t('common.loading') }}</div>

    <div v-else-if="settlement" class="space-y-3">
      <!-- Ressource: deposit -->
      <div class="flex items-center justify-between rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-xs">
        <span class="font-medium text-gray-600">{{ t('moveEvents.settlement.deposit') }}</span>
        <span class="font-semibold text-teal-700">{{ money(settlement.security_deposit) }}</span>
      </div>
      <p v-if="ownerHeld" class="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800" data-testid="settlement-owner-held">
        {{ t('moveEvents.settlement.ownerHeld') }}
      </p>

      <!-- Dépenses: editable lines -->
      <div class="overflow-hidden rounded-md border border-gray-200">
        <table class="min-w-full text-xs">
          <thead class="bg-gray-50 text-gray-500">
            <tr>
              <th class="px-2 py-1 text-left">{{ t('moveEvents.settlement.section') }}</th>
              <th class="px-2 py-1 text-left">{{ t('moveEvents.settlement.label') }}</th>
              <th class="px-2 py-1 text-right">{{ t('moveEvents.settlement.amount') }}</th>
              <th v-if="!locked" class="px-2 py-1"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-for="(l, i) in editLines" :key="i">
              <td class="px-2 py-1">
                <select v-model="l.section" :disabled="locked" class="w-full rounded border border-gray-300 px-1 py-0.5 text-xs">
                  <option v-for="s in sections" :key="s" :value="s">{{ t(`moveEvents.settlement.sections.${s}`) }}</option>
                </select>
              </td>
              <td class="px-2 py-1"><input v-model="l.label" :disabled="locked" class="w-full rounded border border-gray-300 px-1 py-0.5 text-xs" /></td>
              <td class="px-2 py-1 text-right"><input v-model.number="l.amountMajor" type="number" step="any" :disabled="locked" class="w-28 rounded border border-gray-300 px-1 py-0.5 text-right text-xs" /></td>
              <td v-if="!locked" class="px-2 py-1 text-right whitespace-nowrap">
                <span v-if="l.work_order_id" class="mr-1 text-[10px] font-medium text-teal-700">{{ t('moveEvents.settlement.repairCreated') }}</span>
                <button v-else-if="l.id && l.section === 'restoration_works'" type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-primary-600" :title="t('moveEvents.settlement.createRepair')" :disabled="busy" @click="createRepair(l.id)"><WrenchScrewdriverIcon class="h-3.5 w-3.5" /></button>
                <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-500" @click="editLines.splice(i, 1)"><TrashIcon class="h-3.5 w-3.5" /></button>
              </td>
            </tr>
            <tr v-if="!editLines.length"><td :colspan="locked ? 3 : 4" class="px-2 py-2 text-center text-gray-400">{{ t('moveEvents.settlement.noLines') }}</td></tr>
          </tbody>
        </table>
      </div>
      <div v-if="!locked" class="flex flex-wrap items-center gap-3">
        <button type="button" class="text-xs font-medium text-primary-600 hover:underline" @click="addLine">+ {{ t('moveEvents.settlement.addLine') }}</button>
        <select v-if="schedule.length" class="rounded border border-gray-300 px-2 py-1 text-xs text-gray-600" @change="addFromSchedule">
          <option value="">{{ t('moveEvents.settlement.addStandard') }}</option>
          <option v-for="item in schedule" :key="item.code" :value="item.code">{{ item.label }} — {{ money(item.default_amount) }}</option>
        </select>
      </div>

      <!-- Totals + net solde -->
      <dl class="space-y-1 rounded-md border border-gray-200 p-2 text-xs text-gray-600">
        <div class="flex justify-between"><dt>{{ t('moveEvents.settlement.resources') }}</dt><dd>{{ moneyMajor(depositMajor) }}</dd></div>
        <div class="flex justify-between"><dt>{{ t('moveEvents.settlement.expenses') }}</dt><dd>{{ moneyMajor(expensesMajor) }}</dd></div>
        <div class="flex justify-between border-t border-gray-200 pt-1 font-semibold" :class="soldeMajor < 0 ? 'text-red-600' : 'text-gray-900'">
          <dt>{{ t('moveEvents.settlement.solde') }} <span class="font-normal text-gray-400">· {{ t(`moveEvents.settlement.direction.${direction}`) }}</span></dt>
          <dd>{{ moneyMajor(soldeMajor) }}</dd>
        </div>
      </dl>

      <p v-if="error" class="text-xs text-amber-700">{{ error }}</p>

      <PermissionGuard requires-permission="move:manage">
        <div class="flex flex-wrap items-center gap-2">
          <template v-if="!locked">
            <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy" @click="save">{{ t('common.save') }}</button>
            <button type="button" class="btn-primary px-3 py-1.5 text-sm" :disabled="busy || !settlement.persisted" @click="finalize">{{ t('moveEvents.settlement.finalize') }}</button>
            <span v-if="!settlement.persisted" class="text-[11px] text-gray-400">{{ t('moveEvents.settlement.saveBeforeFinalize') }}</span>
          </template>
          <button type="button" class="inline-flex items-center gap-1 rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50" :disabled="busy || !settlement.persisted" @click="generateStatement"><DocumentArrowDownIcon class="h-4 w-4" />{{ preparing ? t('documents.rendering.preparing') : t('moveEvents.settlement.generateDoc') }}</button>
        </div>
      </PermissionGuard>
      <p class="text-[11px] text-gray-400">{{ t('moveEvents.settlement.note') }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { TrashIcon, DocumentArrowDownIcon, WrenchScrewdriverIcon } from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import { moveEventService } from '@/services/moveEventService'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import { documentErrorMessage, openGeneratedPdf } from '@/services/documentRender'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import type { LeaseSettlement, Money, SettlementSection, ChargeScheduleItem } from '@/types/moveEvent'

const props = defineProps<{ moveEventId: string }>()
const { t } = useI18n()

const sections: SettlementSection[] = ['unpaid_rent', 'charges', 'utility_bills', 'restoration_works', 'other']

const loading = ref(true)
const busy = ref(false)
const preparing = ref(false)
const error = ref('')
const settlement = ref<LeaseSettlement | null>(null)
const schedule = ref<ChargeScheduleItem[]>([])
const editLines = ref<Array<{ section: SettlementSection; label: string; amountMajor: number; source?: string; id?: string; bareme_ref?: string; work_order_id?: string }>>([])

const currency = computed(() => settlement.value?.security_deposit.currency || 'XOF')
const depositMajor = computed(() => (settlement.value ? fromMinorUnits(settlement.value.security_deposit.amount, currency.value) : 0))
const expensesMajor = computed(() => editLines.value.reduce((sum, l) => sum + (Number(l.amountMajor) || 0), 0))
const soldeMajor = computed(() => depositMajor.value - expensesMajor.value)
const direction = computed(() => (soldeMajor.value > 0 ? 'refund_to_renter' : soldeMajor.value < 0 ? 'owed_by_renter' : 'zero'))
const locked = computed(() => settlement.value?.status === 'finalized')
const ownerHeld = computed(() => settlement.value?.deposit_custody === 'held_by_owner')

function money(m: Money): string { return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency) }
function moneyMajor(v: number): string { return formatMoney(v, currency.value) }

function seed(s: LeaseSettlement): void {
  settlement.value = s
  editLines.value = s.lines.map((l) => ({ section: l.section, label: l.label, amountMajor: fromMinorUnits(l.amount.amount, l.amount.currency), source: l.source, id: l.id, bareme_ref: l.bareme_ref, work_order_id: l.work_order_id }))
}

function addLine(): void {
  editLines.value.push({ section: 'restoration_works', label: '', amountMajor: 0, source: 'manual' })
}

// Pre-fill a restoration line from a standard-charge (barème) item.
function addFromSchedule(e: Event): void {
  const sel = e.target as HTMLSelectElement
  const item = schedule.value.find((x) => x.code === sel.value)
  if (item) {
    editLines.value.push({
      section: 'restoration_works', label: item.label,
      amountMajor: fromMinorUnits(item.default_amount.amount, item.default_amount.currency),
      source: 'manual', bareme_ref: item.code,
    })
  }
  sel.value = ''
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    schedule.value = await moveEventService.chargeSchedule().catch(() => [])
    seed(await moveEventService.getSettlement(props.moveEventId))
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.settlement.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function save(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const lines = editLines.value
      .filter((l) => l.label.trim() && Number(l.amountMajor))
      .map((l) => ({ section: l.section, label: l.label.trim(), amount: { amount: toMinorUnits(Number(l.amountMajor), currency.value), currency: currency.value }, source: l.source === 'auto' ? 'auto' as const : 'manual' as const, bareme_ref: l.bareme_ref || undefined }))
    seed(await moveEventService.saveSettlement(props.moveEventId, { lines }))
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.settlement.saveFailed'))
  } finally {
    busy.value = false
  }
}

async function finalize(): Promise<void> {
  if (busy.value) return
  const confirmKey = ownerHeld.value ? 'moveEvents.settlement.finalizeConfirmOwnerHeld' : 'moveEvents.settlement.finalizeConfirm'
  if (!(await confirmDialog({ message: t(confirmKey) }))) return
  busy.value = true
  error.value = ''
  try {
    seed(await moveEventService.finalizeSettlement(props.moveEventId))
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.settlement.saveFailed'))
  } finally {
    busy.value = false
  }
}

// Create a maintenance work order for a persisted restoration line.
async function createRepair(lineId?: string): Promise<void> {
  if (!lineId || busy.value) return
  busy.value = true
  error.value = ''
  try {
    seed(await moveEventService.createSettlementRepair(props.moveEventId, lineId))
  } catch (err: unknown) {
    error.value = errMsg(err, t('moveEvents.settlement.saveFailed'))
  } finally {
    busy.value = false
  }
}

// Generate the solde-de-tout-compte PDF and open its download URL.
async function generateStatement(): Promise<void> {
  if (busy.value || !settlement.value?.persisted) return
  busy.value = true
  error.value = ''
  let waited = false
  try {
    // Language follows the tenant locale (resolved server-side) — not passed here.
    const resp = await documentTemplatesApi.generateDocument({
      document_type: 'move_out_settlement',
      title: t('moveEvents.settlement.title'),
      entity_ref: `move_settlement:${props.moveEventId}`,
    }, { onPreparing: () => { waited = true; preparing.value = true } })
    if (resp?.download_url) openGeneratedPdf(resp.download_url, { afterWait: waited, name: resp.document_number })
    else error.value = t('moveEvents.settlement.saveFailed')
  } catch (err: unknown) {
    error.value = documentErrorMessage(err, t, 'moveEvents.settlement.saveFailed')
  } finally {
    busy.value = false
    preparing.value = false
  }
}

function errMsg(err: unknown, fallback: string): string {
  const e = err as { response?: { data?: { message?: string } }; message?: string }
  return e?.response?.data?.message || e?.message || fallback
}

watch(() => props.moveEventId, load, { immediate: true })
</script>
