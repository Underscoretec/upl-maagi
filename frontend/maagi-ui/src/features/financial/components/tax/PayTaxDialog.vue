<script setup lang="ts">
/**
 * Pay tax: pays owners' property tax instalments to the tax authority from their tax reserve.
 * One payment (draft disbursement) per accounting post; the usual Payment Center flow follows.
 */
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsBadge, DsButton, DsCard, DsDialog, DsEmptyState, DsField, DsInput } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import propertyTaxApi, { type TaxAuthority } from '@/services/propertyTaxApi'
import { listPayableInstalments } from '@/services/taxPaymentApi'
import { disbursementApi, type DisbursementMethod } from '@/services/disbursementApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import {
  buildGroups,
  buildPayloads,
  canSubmit,
  capToReserve,
  groupTotal,
  ownerSummaries,
  rowValid,
  PAY_TAX_DEFAULTS,
  type PayTaxGroup,
  type PayTaxPayload,
} from './payTax'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  /** At least one payment was created: the lists behind need a refresh. */
  (e: 'created', count: number): void
}>()

const { t, te, locale } = useI18n()
const toast = useToast()

const METHODS: DisbursementMethod[] = ['bank_transfer', 'mobile_money', 'cash', 'check']
const method = ref<DisbursementMethod>('bank_transfer')
const methodOptions = computed(() => METHODS.map(m => ({ value: m, label: t(`paymentCenter.method.${m}`) })))

const loading = ref(false)
const loadFailed = ref(false)
const submitting = ref(false)
const submitError = ref('')
const authority = ref<TaxAuthority | null>(null)
const groups = ref<PayTaxGroup[]>([])
const createdPosts = ref<Set<string>>(new Set())
const currentYear = new Date().getFullYear()

const currency = computed(() => groups.value[0]?.rows[0]?.instalment.payable.currency ?? '')
function fmt(minor: number, cur: string = currency.value): string {
  return formatMoney(fromMinorUnits(minor, cur), cur)
}

async function load(): Promise<void> {
  loading.value = true
  loadFailed.value = false
  submitError.value = ''
  createdPosts.value = new Set()
  try {
    const [rows, auth] = await Promise.all([
      listPayableInstalments(),
      propertyTaxApi.getTaxAuthority().catch(() => null),
    ])
    authority.value = auth
    groups.value = buildGroups(rows)
    advanced.value = new Set()
  } catch {
    loadFailed.value = true
    groups.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.open, (isOpen) => { if (isOpen) void load() }, { immediate: true })

function localized(map: Record<string, string> | undefined): string {
  return map?.[locale.value] || map?.en || Object.values(map ?? {})[0] || ''
}
function postLabel(post: string): string {
  if (post) {
    const found = authority.value?.accounting_posts?.find(p => p.code === post)
    if (found?.name) return found.name
  }
  return localized(authority.value?.short_name) || localized(authority.value?.name) || t('paymentCenter.payTax.authorityFallback')
}
function payeeId(post: string): string {
  const found = post ? authority.value?.accounting_posts?.find(p => p.code === post) : undefined
  return found?.payee_id || authority.value?.payee_id || ''
}

function ownerLabel(name: string, salutation: string): string {
  return titledName(name, salutation, t)
}

const summaries = computed(() => ownerSummaries(groups.value))
// Owners whose shortfall the agency advances (P0.4c): approved like any advance; the payment waits for it.
const advanced = ref<Set<string>>(new Set())
function setAdvanced(ownerId: string, on: boolean): void {
  const next = new Set(advanced.value)
  if (on) next.add(ownerId)
  else next.delete(ownerId)
  advanced.value = next
}
const overOwners = computed(() => [...summaries.value.values()].filter(s => s.shortfall > 0 && !advanced.value.has(s.ownerId)))
const advancedTotal = computed(() => [...summaries.value.values()].reduce((sum, s) => sum + (advanced.value.has(s.ownerId) ? s.shortfall : 0), 0))
const ownerRows = computed(() => {
  const seen = new Map<string, { id: string; label: string }>()
  for (const g of groups.value) {
    for (const r of g.rows) {
      const o = r.instalment.taxpayer
      if (r.ticked && !seen.has(o.owner_id)) seen.set(o.owner_id, { id: o.owner_id, label: ownerLabel(o.name, o.salutation) })
    }
  }
  return [...seen.values()].map(o => ({ ...o, ...summaries.value.get(o.id)! }))
})
const overallTotal = computed(() => groups.value.reduce((s, g) => s + groupTotal(g), 0))
const submittable = computed(() => !submitting.value && canSubmit(groups.value, advanced.value))
const hasRows = computed(() => groups.value.some(g => g.rows.length > 0))

function amountInput(minor: number, cur: string): string {
  return String(fromMinorUnits(minor, cur))
}
function setAmount(row: { amount: number }, value: string, cur: string): void {
  const n = parseFloat(value.replace(',', '.'))
  row.amount = Number.isFinite(n) && n > 0 ? toMinorUnits(n, cur) : 0
}
function rowInvalid(r: PayTaxGroup['rows'][number]): boolean {
  return r.ticked && !rowValid(r)
}
function useWhatReserveHolds(): void {
  capToReserve(groups.value)
}

function errorMessage(err: unknown): string {
  const code = err && typeof err === 'object' ? (err as { code?: unknown }).code : undefined
  const key = typeof code === 'string' ? `paymentCenter.errors.${code}` : ''
  return key && te(key) ? t(key) : t('paymentCenter.payTax.errors.generic')
}

async function submit(): Promise<void> {
  if (!submittable.value) return
  submitting.value = true
  submitError.value = ''
  const payloads: PayTaxPayload[] = buildPayloads(groups.value, advanced.value)
  let created = 0
  try {
    for (const p of payloads) {
      if (createdPosts.value.has(p.post)) continue
      await disbursementApi.create({
        payeeType: 'tax_authority',
        payeeId: payeeId(p.post),
        amount: { amount: p.amount, currency: p.currency },
        method: method.value,
        payeeNameHint: localized(authority.value?.short_name) || undefined,
        ...(p.post ? { accountingPost: p.post } : {}),
        taxAllocations: p.allocations,
      })
      createdPosts.value.add(p.post)
      created++
    }
    toast.success(t('paymentCenter.payTax.created', { count: created }, created))
    emit('created', created)
    emit('update:open', false)
  } catch (err) {
    submitError.value = errorMessage(err)
    if (created > 0) {
      toast.success(t('paymentCenter.payTax.created', { count: created }, created))
      emit('created', created)
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <DsDialog
    :open="open"
    :title="t('paymentCenter.payTax.title')"
    :subtitle="t('paymentCenter.payTax.subtitle')"
    size="lg"
    testid="pay-tax-dialog"
    :close-label="t('paymentCenter.detail.close')"
    @update:open="emit('update:open', $event)"
  >
    <p v-if="loading" class="py-8 text-center text-sm text-secondary-500" data-testid="pay-tax-loading">{{ t('paymentCenter.payTax.loading') }}</p>
    <p v-else-if="loadFailed" class="py-8 text-center text-sm text-danger-700" role="alert" data-testid="pay-tax-load-failed">{{ t('paymentCenter.payTax.loadFailed') }}</p>
    <DsEmptyState
      v-else-if="!hasRows"
      :title="t('paymentCenter.payTax.emptyTitle')"
      :description="t('paymentCenter.payTax.emptyHint')"
      data-testid="pay-tax-empty"
    />
    <div v-else class="space-y-5">
      <DsField :label="t('paymentCenter.payTax.method')">
        <SelectMenu v-model="method" :options="methodOptions" :aria-label="t('paymentCenter.payTax.method')" />
      </DsField>

      <!-- Owner reserves -->
      <DsCard v-if="ownerRows.length > 0" data-testid="pay-tax-owners">
        <h3 class="mb-2 text-sm font-medium text-ink">{{ t('paymentCenter.payTax.reserveTitle') }}</h3>
        <ul class="divide-y divide-line">
          <li v-for="o in ownerRows" :key="o.id" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2 text-sm" :data-testid="`pay-tax-owner-${o.id}`">
            <span class="font-medium text-ink">{{ o.label }}</span>
            <span class="text-secondary-600">
              {{ t('paymentCenter.payTax.reserveAvailable') }} {{ fmt(o.available) }}
              · {{ t('paymentCenter.payTax.reservePlanned') }} {{ fmt(o.planned) }}
            </span>
            <span v-if="o.shortfall > 0" class="w-full rounded-md bg-warning-50 px-2 py-1 text-warning-700" role="alert" :data-testid="`pay-tax-shortfall-${o.id}`">
              {{ t('paymentCenter.payTax.shortfall', { amount: fmt(o.shortfall) }) }}
              <label v-if="PAY_TAX_DEFAULTS.offerAdvance" class="mt-1 flex items-start gap-2 text-secondary-700">
                <input
                  :id="`pay-tax-advance-${o.id}`"
                  type="checkbox"
                  class="mt-0.5"
                  :checked="advanced.has(o.id)"
                  :data-testid="`pay-tax-advance-${o.id}`"
                  @change="setAdvanced(o.id, ($event.target as HTMLInputElement).checked)"
                />
                <span>{{ t('paymentCenter.payTax.advance', { amount: fmt(o.shortfall) }) }}</span>
              </label>
            </span>
          </li>
        </ul>
        <p v-if="advancedTotal > 0" class="mt-3 text-xs text-secondary-600" data-testid="pay-tax-advance-note">
          {{ t('paymentCenter.payTax.advanceNote', { amount: fmt(advancedTotal) }) }}
        </p>
        <div v-if="overOwners.length > 0" class="mt-3 space-y-2">
          <p class="text-xs text-secondary-600">{{ t('paymentCenter.payTax.shortfallHint') }}</p>
          <DsButton variant="secondary" size="sm" data-testid="pay-tax-use-reserve" @click="useWhatReserveHolds">
            {{ t('paymentCenter.payTax.useReserve') }}
          </DsButton>
        </div>
      </DsCard>

      <!-- One group per accounting post -->
      <section v-for="g in groups" :key="g.post || '_authority'" class="space-y-2" :data-testid="`pay-tax-group-${g.post || 'authority'}`">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <h3 class="text-sm font-semibold text-ink">{{ postLabel(g.post) }}</h3>
          <span class="text-sm text-secondary-600" :data-testid="`pay-tax-group-total-${g.post || 'authority'}`">
            {{ t('paymentCenter.payTax.groupTotal') }} {{ fmt(groupTotal(g)) }}
          </span>
        </div>
        <ul class="divide-y divide-line rounded-lg border border-line">
          <li v-for="r in g.rows" :key="r.instalment.id" class="grid gap-2 p-3 sm:grid-cols-[auto_1fr_auto]" :data-testid="`pay-tax-row-${r.instalment.id}`">
            <input
              v-model="r.ticked"
              type="checkbox"
              class="mt-1 h-4 w-4"
              :aria-label="t('paymentCenter.payTax.select', { owner: ownerLabel(r.instalment.taxpayer.name, r.instalment.taxpayer.salutation) })"
              :data-testid="`pay-tax-tick-${r.instalment.id}`"
            />
            <div class="min-w-0 text-sm">
              <p class="font-medium text-ink">{{ ownerLabel(r.instalment.taxpayer.name, r.instalment.taxpayer.salutation) }}</p>
              <p class="truncate text-secondary-600">{{ r.instalment.asset_label }}</p>
              <p class="flex flex-wrap items-center gap-2 text-xs text-secondary-500">
                <span>{{ t('paymentCenter.payTax.instalment', { number: r.instalment.number, year: r.instalment.fiscal_year }) }}</span>
                <DsBadge v-if="r.instalment.fiscal_year < currentYear" tone="warning" size="sm">{{ t('paymentCenter.payTax.arrears', { year: r.instalment.fiscal_year }) }}</DsBadge>
                <DsBadge v-else-if="r.instalment.status === 'overdue'" tone="danger" size="sm">{{ t('paymentCenter.payTax.overdue') }}</DsBadge>
                <span>{{ t('paymentCenter.payTax.dueOn', { date: formatCalendarDate(r.instalment.due_date) }) }}</span>
              </p>
              <p class="text-xs text-secondary-600">
                {{ t('paymentCenter.payTax.stillToPay') }} <span class="tabular-nums">{{ fmt(r.instalment.payable.amount, r.instalment.payable.currency) }}</span>
              </p>
            </div>
            <div class="sm:w-40">
              <DsField :label="t('paymentCenter.payTax.amountToPay')" :error="rowInvalid(r) ? t('paymentCenter.payTax.amountInvalid') : undefined">
                <DsInput
                  type="number"
                  :model-value="amountInput(r.amount, r.instalment.payable.currency)"
                  :disabled="!r.ticked"
                  :invalid="rowInvalid(r)"
                  :data-testid="`pay-tax-amount-${r.instalment.id}`"
                  @update:model-value="setAmount(r, $event, r.instalment.payable.currency)"
                />
              </DsField>
            </div>
          </li>
        </ul>
      </section>

      <p class="text-right text-sm font-semibold text-ink" data-testid="pay-tax-total">{{ t('paymentCenter.payTax.total') }} {{ fmt(overallTotal) }}</p>
      <p v-if="submitError" class="rounded-md bg-danger-50 px-3 py-2 text-sm text-danger-700" role="alert" data-testid="pay-tax-error">{{ submitError }}</p>
    </div>

    <template #footer>
      <DsButton variant="secondary" data-testid="pay-tax-cancel" @click="emit('update:open', false)">{{ t('paymentCenter.payTax.cancel') }}</DsButton>
      <DsButton v-if="hasRows" :disabled="!submittable" :loading="submitting" data-testid="pay-tax-submit" @click="submit">
        {{ t('paymentCenter.payTax.submit') }}
      </DsButton>
    </template>
  </DsDialog>
</template>
