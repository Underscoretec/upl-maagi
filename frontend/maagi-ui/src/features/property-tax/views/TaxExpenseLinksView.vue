<!--
  TaxExpenseLinksView — property tax paid through owner expenses (property tax redesign P0.4e). Before the tax files,
  the agency paid an owner's property tax as an owner expense, often without the property. Each such expense is
  linked to the owner's tax file: it then pays the file's instalments by due date, and what they cannot take yet
  waits until the notice is recorded. The imported expense carries only its statement's date, so it may have paid
  that year or the year before: the agency chooses the tax file, or sets the expense aside as an earlier year already
  covered by the DGI account statement. The tax file the statement's year would give is shown as a hint only.
-->
<template>
  <div class="p-6 space-y-6" data-testid="tax-expense-links">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('tax.expenseLinks.title') }}</h1>
        <p class="mt-1 max-w-2xl text-sm text-gray-500">{{ t('tax.expenseLinks.subtitle') }}</p>
      </div>
    </div>

    <p v-if="loadError" class="rounded-md bg-danger-50 p-3 text-sm text-danger-700" role="alert">{{ t('tax.expenseLinks.loadError') }}</p>

    <template v-else-if="audit">
      <dl class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4" data-testid="tax-expense-links-totals">
        <div class="rounded-md bg-white p-3 shadow">
          <dt class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.unlinked') }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-gray-900" data-testid="tax-expense-links-unlinked">{{ money(audit.unlinked_amount) }}</dd>
          <dd class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.expenses', { count: audit.unlinked_count }, audit.unlinked_count) }}</dd>
        </div>
        <div class="rounded-md bg-white p-3 shadow">
          <dt class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.linked') }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-gray-900">{{ money(audit.linked_amount) }}</dd>
          <dd v-if="audit.earlier_year_count" class="text-xs text-gray-500" data-testid="tax-expense-links-earlier">
            {{ t('tax.expenseLinks.totals.earlierYear', { amount: money(audit.earlier_year_amount) }) }}
          </dd>
        </div>
        <div class="rounded-md bg-white p-3 shadow">
          <dt class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.pending') }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-gray-900">{{ money(audit.pending_amount) }}</dd>
          <dd class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.pendingHelp') }}</dd>
        </div>
        <div class="rounded-md bg-white p-3 shadow">
          <dt class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.legacy') }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-gray-900" data-testid="tax-expense-links-legacy">{{ audit.legacy_instalments_without_file }}</dd>
          <dd class="text-xs text-gray-500">{{ t('tax.expenseLinks.totals.legacyHelp') }}</dd>
        </div>
      </dl>

      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span class="text-gray-600">{{ t('tax.expenseLinks.show') }}</span>
        <button v-for="f in FILTERS" :key="f" type="button" class="rounded-full px-3 py-1" :class="filter === f ? 'bg-blue-600 text-white' : 'bg-white text-gray-700 shadow-sm'" :data-testid="`tax-expense-filter-${f}`" @click="filter = f">
          {{ t(`tax.expenseLinks.filter.${f}`) }}
        </button>
      </div>

      <p v-if="!rows.length" class="text-sm text-gray-500" data-testid="tax-expense-links-empty">{{ t('tax.expenseLinks.empty') }}</p>
      <div v-else class="overflow-x-auto rounded-lg bg-white shadow">
        <table class="min-w-full divide-y divide-gray-200 text-sm">
          <thead class="bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <tr>
              <th class="px-4 py-3">{{ t('tax.expenseLinks.columns.owner') }}</th>
              <th class="px-4 py-3">{{ t('tax.expenseLinks.columns.expense') }}</th>
              <th class="px-4 py-3 text-right">{{ t('tax.expenseLinks.columns.amount') }}</th>
              <th class="px-4 py-3">{{ t('tax.expenseLinks.columns.taxFile') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200">
            <tr v-for="e in rows" :key="e.expense_id" :data-testid="`tax-expense-${e.expense_id}`" :data-linked="e.link ? 'true' : 'false'" :data-reason="e.suggest_reason ?? ''">
              <td class="px-4 py-3 font-medium text-gray-900">{{ titledName(e.owner_name, e.owner_salutation, t) }}</td>
              <td class="px-4 py-3 text-gray-700">
                {{ e.description }}
                <span class="block text-xs text-gray-500">{{ t('tax.expenseLinks.paidOn', { date: formatCalendarDate(e.paid_on) }) }}</span>
                <span v-if="e.paid_with_advance" class="block text-xs text-gray-500" :data-testid="`tax-expense-advance-${e.expense_id}`">{{ t('tax.expenseLinks.paidWithAdvance') }}</span>
              </td>
              <td class="px-4 py-3 text-right tabular-nums">{{ money(e.amount) }}</td>
              <td class="px-4 py-3">
                <template v-if="e.link && e.link.kind === 'earlier_year'">
                  <span class="text-gray-900">{{ t('tax.expenseLinks.earlierYear') }}</span>
                  <span class="block text-xs text-gray-500">{{ t('tax.expenseLinks.earlierYearHelp') }}</span>
                  <button v-if="canManageTax" type="button" class="mt-1 text-xs font-medium text-red-700 hover:underline" :data-testid="`tax-expense-unlink-${e.expense_id}`" @click="unlink(e)">
                    {{ t('tax.expenseLinks.undo') }}
                  </button>
                </template>
                <template v-else-if="e.link">
                  <span class="text-gray-900">{{ fileLabel(e.link as ExpenseTaxFile) }}</span>
                  <span class="block text-xs text-gray-500">
                    {{ t('tax.expenseLinks.applied', { amount: money(e.link.applied) }) }}
                    <template v-if="e.link.pending > 0"> · {{ t('tax.expenseLinks.waiting', { amount: money(e.link.pending) }) }}</template>
                  </span>
                  <button v-if="canManageTax" type="button" class="mt-1 text-xs font-medium text-red-700 hover:underline" :data-testid="`tax-expense-unlink-${e.expense_id}`" @click="unlink(e)">
                    {{ t('tax.expenseLinks.unlink') }}
                  </button>
                </template>
                <template v-else>
                  <div class="flex flex-wrap items-center gap-2">
                    <select
                      :id="`tax-expense-file-${e.expense_id}`"
                      v-model="chosen[e.expense_id]"
                      class="rounded-md border-gray-300 text-sm"
                      :aria-label="t('tax.expenseLinks.columns.taxFile')"
                      :data-testid="`tax-expense-file-${e.expense_id}`"
                    >
                      <option value="">{{ t('tax.expenseLinks.chooseFile') }}</option>
                      <option v-for="f in e.choices" :key="f.dossier_id" :value="f.dossier_id">{{ fileLabel(f) }}</option>
                      <option :value="EARLIER">{{ t('tax.expenseLinks.earlierYearOption', { year: (e.years[1] ?? 0) }) }}</option>
                    </select>
                    <DsButton v-if="canManageTax" size="sm" :disabled="!chosen[e.expense_id]" :loading="working === e.expense_id" :data-testid="`tax-expense-link-${e.expense_id}`" @click="linkOne(e)">
                      {{ t('tax.expenseLinks.link') }}
                    </DsButton>
                  </div>
                  <span class="mt-1 block text-xs text-gray-500">{{ t('tax.expenseLinks.yearsHelp', { year: e.years[0] ?? 0, before: e.years[1] ?? 0 }) }}</span>
                  <span v-if="e.suggested" class="block text-xs text-gray-500" :data-testid="`tax-expense-hint-${e.expense_id}`">
                    {{ t('tax.expenseLinks.hint', { file: fileLabel(e.suggested) }) }}
                  </span>
                  <span v-else-if="!e.choices.length" class="block text-xs text-amber-700">{{ t('tax.expenseLinks.reason.no_tax_file') }}</span>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton } from '@/shared/components/ds'
import { getTaxExpenseAudit, linkTaxExpenses, unlinkTaxExpense, type ExpenseTaxFile, type TaxExpense, type TaxExpenseAudit } from '@/services/taxExpenseLinkApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { taxApiError } from '../utils/taxApiError'

const FILTERS = ['unlinked', 'linked', 'all'] as const
// The select's value for "an earlier year covered by the account statement".
const EARLIER = '__earlier_year__'

const { t, te } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const audit = ref<TaxExpenseAudit | null>(null)
const loadError = ref(false)
const working = ref('')
const filter = ref<(typeof FILTERS)[number]>('unlinked')
const chosen = reactive<Record<string, string>>({})

const rows = computed(() =>
  (audit.value?.expenses ?? []).filter((e) => filter.value === 'all' || (filter.value === 'linked' ? !!e.link : !e.link))
)
const money = (minor: number) => {
  const c = audit.value?.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, c), c)
}
function fileLabel(f: ExpenseTaxFile): string {
  return t('tax.expenseLinks.fileLabel', { year: f.fiscal_year, asset: f.asset_label || t('tax.expenseLinks.noAssetLabel') })
}
function errorMessage(code: string): string {
  const key = code ? `tax.expenseLinks.errors.${code.replace(/\./g, '_')}` : ''
  return key && te(key) ? t(key) : t('tax.files.errors.generic')
}

async function load(): Promise<void> {
  loadError.value = false
  try {
    audit.value = await getTaxExpenseAudit()
    // Nothing is preselected: the agency says what each expense paid.
    for (const e of audit.value.expenses) {
      if (!e.link) chosen[e.expense_id] = chosen[e.expense_id] ?? ''
    }
  } catch {
    loadError.value = true
  }
}

async function link(items: { expense_id: string; dossier_id?: string; earlier_year?: boolean }[], key: string): Promise<void> {
  working.value = key
  try {
    const results = await linkTaxExpenses(items)
    const failed = results.filter((r) => r.error)
    const linked = results.length - failed.length
    if (linked > 0) toast.success(t('tax.expenseLinks.linked', { count: linked }, linked))
    if (failed.length) toast.error(errorMessage(failed[0].error ?? ''))
    await load()
  } catch (err) {
    toast.error(errorMessage(taxApiError(err).code))
  } finally {
    working.value = ''
  }
}

function linkOne(e: TaxExpense): Promise<void> {
  const choice = chosen[e.expense_id]
  return link([choice === EARLIER ? { expense_id: e.expense_id, earlier_year: true } : { expense_id: e.expense_id, dossier_id: choice }], e.expense_id)
}

async function unlink(e: TaxExpense): Promise<void> {
  if (!e.link) return
  const ok = await confirmDialog({
    title: t('tax.expenseLinks.unlinkTitle'),
    message: t('tax.expenseLinks.unlinkConfirm'),
    confirmLabel: t('tax.expenseLinks.unlink'),
    tone: 'danger'
  })
  if (!ok) return
  try {
    await unlinkTaxExpense(e.link.id)
    toast.success(t('tax.expenseLinks.unlinked'))
    await load()
  } catch (err) {
    toast.error(errorMessage(taxApiError(err).code))
  }
}

onMounted(load)
</script>
