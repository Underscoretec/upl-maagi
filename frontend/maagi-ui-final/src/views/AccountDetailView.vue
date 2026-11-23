<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAccountStore } from '@/stores/accountStore'
import type { RenterAccount, OwnerAccount, LedgerEntry } from '@/types/account'
import { formatMoneyFromMinor, majorToMinor } from '@/utils/accountMoney'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'
import { accountApi } from '@/services/accountApi'
import { ownerApi } from '@/services/ownerApi'
import { renterApi } from '@/services/renterApi'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const store = useAccountStore()

const accountType = computed(() => route.params.type as 'renter' | 'owner')
const accountId = computed(() => route.params.id as string)

const showSettlementModal = ref(false)
const showWriteOffModal = ref(false)
const showEscalateModal = ref(false)
const showPostChargeModal = ref(false)
const showPostPaymentModal = ref(false)
const settlementDueDate = ref('')
const writeOffReason = ref('')
const escalateReason = ref('')
const isSubmitting = ref(false)
const postAmount = ref('')
const postCategory = ref('rent')
const postDescription = ref('')
const postOccurredAt = ref(new Date().toISOString().slice(0, 16))
const postNotes = ref('')
const ledgerFromDate = ref('')
const ledgerToDate = ref('')

onMounted(async () => {
  store.clearCurrentAccount()
  if (accountType.value === 'renter') {
    await store.fetchRenterAccount(accountId.value)
    await store.fetchLedger('renter', accountId.value)
  } else {
    await store.fetchOwnerAccount(accountId.value)
    await store.fetchLedger('owner', accountId.value)
  }
})

watch(
  () => [route.params.type, route.params.id],
  async ([type, id]) => {
    if (!type || !id) return
    store.clearCurrentAccount()
    if (type === 'renter') {
      await store.fetchRenterAccount(id as string)
      await store.fetchLedger('renter', id as string)
    } else {
      await store.fetchOwnerAccount(id as string)
      await store.fetchLedger('owner', id as string)
    }
  },
)

const account = computed(() =>
  accountType.value === 'renter' ? store.currentRenterAccount : store.currentOwnerAccount,
)

/**
 * Hydrated subject identity (owner or renter name) — fetched from the
 * profile API when the account row itself doesn't carry the name.
 *
 * The OwnerAccount / RenterAccount API responses often leave owner_name /
 * renter_name empty (the records were created before we started persisting
 * those fields). Falling back to the account UUID makes the page header
 * unreadable; instead we fetch the profile by `owner_id` / `renter_id` and
 * use that.
 */
const hydratedSubjectName = ref<string>('')

async function hydrateSubjectName(): Promise<void> {
  hydratedSubjectName.value = ''
  const acc = account.value
  if (!acc) return
  try {
    if (accountType.value === 'renter') {
      const renterId = (acc as RenterAccount).renter_id
      if (!renterId) return
      const r = await renterApi.getRenterById(renterId)
      const name = `${r.first_name || ''} ${r.last_name || ''}`.trim()
      if (name) hydratedSubjectName.value = name
    } else {
      const ownerId = (acc as OwnerAccount).owner_id
      if (!ownerId) return
      const o = await ownerApi.getOwnerById(ownerId)
      const isCompany = ['company', 'trust', 'partnership'].includes(o.owner_type)
      const name = isCompany && o.company_name
        ? o.company_name
        : `${o.first_name || ''} ${o.last_name || ''}`.trim()
      if (name) hydratedSubjectName.value = name
    }
  } catch {
    // Non-blocking — the UI just falls back to email/UUID.
  }
}

watch(account, () => { void hydrateSubjectName() })

const displayName = computed(() => {
  const acc = account.value
  if (!acc) return ''
  if (accountType.value === 'renter') {
    const r = acc as RenterAccount
    return r.renter_name || hydratedSubjectName.value || r.renter_email || acc.id
  }
  const o = acc as OwnerAccount
  return o.owner_name || hydratedSubjectName.value || o.owner_email || acc.id
})

const rawStatus = computed(() => {
  const acc = account.value
  if (!acc) return ''
  return accountType.value === 'renter'
    ? (acc as RenterAccount).status
    : (acc as OwnerAccount).status
})

const statusKey = computed(() => {
  const acc = account.value
  if (!acc) return ''
  return accountType.value === 'renter'
    ? `accounts.renterStatus.${(acc as RenterAccount).status}`
    : `accounts.ownerStatus.${(acc as OwnerAccount).status}`
})

const balanceDisplay = computed(() => {
  const acc = account.value
  if (!acc) return { amount: 0, currency: '' }
  const b = (acc as RenterAccount).balance ?? (acc as OwnerAccount).balance
  return { amount: b?.amount ?? 0, currency: b?.currency ?? acc.currency ?? '' }
})

const canInitiateSettlement = computed(() => {
  const acc = store.currentRenterAccount
  return acc && ['current', 'in_arrears'].includes(acc.status)
})

const canCompleteSettlement = computed(() => {
  const acc = store.currentRenterAccount
  return acc && acc.status === 'awaiting_payment'
})

const canWriteOff = computed(() => {
  const acc = store.currentRenterAccount
  return acc && ['in_arrears', 'in_collections'].includes(acc.status)
})

const canEscalate = computed(() => {
  const acc = store.currentRenterAccount
  return acc && ['in_arrears', 'in_collections'].includes(acc.status)
})

function getStatusBadgeClass(status: string): string {
  const map: Record<string, string> = {
    current: 'bg-zinc-50 text-primary border-primary/20',
    active: 'bg-zinc-50 text-primary border-primary/20',
    settled: 'bg-zinc-50 text-primary border-primary/20',
    in_arrears: 'bg-red-50 text-red-600 border-red-600/20',
    in_collections: 'bg-red-50 text-red-600 border-red-600/20',
    written_off: 'bg-red-50 text-red-600 border-red-600/20',
    suspended: 'bg-red-50 text-red-600 border-red-600/20',
    settling: 'bg-amber-50 text-amber-500 border-amber-500/20',
    awaiting_payment: 'bg-amber-50 text-amber-500 border-amber-500/20',
    awaiting_refund: 'bg-amber-50 text-amber-500 border-amber-500/20',
    pending_payout: 'bg-amber-50 text-amber-500 border-amber-500/20',
    payout_processing: 'bg-primary-50 text-primary-700 border-primary-200',
    overpaid: 'bg-amber-50 text-amber-500 border-amber-500/20',
    closed: 'bg-zinc-50 text-zinc-500 border-zinc-200',
  }
  return map[status] ?? 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

function getLedgerEntryBadgeClass(entryType: string): string {
  const map: Record<string, string> = {
    payment: 'bg-zinc-50 text-primary border-primary/20',
    credit: 'bg-zinc-50 text-primary border-primary/20',
    refund: 'bg-primary-50 text-primary-700 border-primary-200',
    charge: 'bg-amber-50 text-amber-500 border-amber-500/20',
    debit: 'bg-amber-50 text-amber-500 border-amber-500/20',
    write_off: 'bg-red-50 text-red-600 border-red-600/20',
  }
  return map[entryType] ?? 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

async function handleInitiateSettlement() {
  if (!settlementDueDate.value) {
    toast.error(t('accounts.settlement.enterDueDate', 'Please enter a settlement due date.'))
    return
  }
  isSubmitting.value = true
  try {
    await store.initiateSettlement(accountId.value, settlementDueDate.value)
    toast.success(t('accounts.settlement.initiated', 'Settlement initiated.'))
    showSettlementModal.value = false
    settlementDueDate.value = ''
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmitting.value = false
  }
}

async function handleCompleteSettlement() {
  const ok = await customConfirm(t('accounts.settlement.confirmComplete', 'Complete settlement for this account?'))
  if (!ok) return
  isSubmitting.value = true
  try {
    await store.completeSettlement(accountId.value)
    toast.success(t('accounts.settlement.completed', 'Settlement completed.'))
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmitting.value = false
  }
}

async function handleWriteOff() {
  if (!writeOffReason.value.trim()) {
    toast.error(t('accounts.writeOff.enterReason', 'Please enter a reason.'))
    return
  }
  isSubmitting.value = true
  try {
    await store.writeOffAccount(accountId.value, writeOffReason.value)
    toast.success(t('accounts.writeOff.done', 'Account written off.'))
    showWriteOffModal.value = false
    writeOffReason.value = ''
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmitting.value = false
  }
}

async function handleEscalate() {
  if (!escalateReason.value.trim()) {
    toast.error(t('accounts.escalate.enterReason', 'Please enter a reason.'))
    return
  }
  isSubmitting.value = true
  try {
    await store.escalateAccount(accountId.value, escalateReason.value)
    toast.success(t('accounts.escalate.done', 'Account escalated to collections.'))
    showEscalateModal.value = false
    escalateReason.value = ''
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmitting.value = false
  }
}

function formatLedgerDate(value: string | undefined | null): string {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: '2-digit' })
}

function entryAmountDisplay(entry: LedgerEntry) {
  const amt = entry.amount?.amount ?? 0
  const cur = entry.amount?.currency ?? ''
  const formatted = formatMoneyFromMinor(Math.abs(amt), cur)
  const isCredit = ['payment', 'credit', 'refund'].includes(entry.entry_type)
  return { text: formatted, isCredit }
}

function goToCounterparty(entry: LedgerEntry) {
  if (!entry.counterparty_account_id || !entry.counterparty_account_type) return
  // Only renter/owner counterparties have a detail page in this app today.
  // Vendor/agency counterparties don't — clicking them would 404.
  const cpType = entry.counterparty_account_type
  if (cpType !== 'renter' && cpType !== 'owner') return
  router.push({ name: 'account-detail', params: { type: cpType, id: entry.counterparty_account_id } })
}

function setLedgerPage(p: number) {
  store.setLedgerPage(p)
  if (accountType.value === 'renter') {
    store.fetchLedger('renter', accountId.value)
  } else {
    store.fetchLedger('owner', accountId.value)
  }
}

function applyLedgerDateRange() {
  store.setLedgerDateRange(ledgerFromDate.value, ledgerToDate.value)
  if (accountType.value === 'renter') store.fetchLedger('renter', accountId.value)
}

const accountCurrency = computed(() => {
  const acc = account.value
  if (!acc) return 'XOF'
  const b = (acc as RenterAccount).balance ?? (acc as OwnerAccount).balance
  return b?.currency ?? acc.currency ?? 'XOF'
})

async function handlePostCharge() {
  const amountMajor = parseFloat(postAmount.value)
  if (Number.isNaN(amountMajor) || amountMajor <= 0) {
    toast.error(t('accounts.ledger.enterAmount', 'Enter a valid amount.'))
    return
  }
  if (!postDescription.value.trim()) {
    toast.error(t('accounts.ledger.enterDescription', 'Enter a description.'))
    return
  }
  isSubmitting.value = true
  try {
    const amountMinor = majorToMinor(amountMajor, accountCurrency.value)
    const occurredAt = postOccurredAt.value ? new Date(postOccurredAt.value).toISOString() : new Date().toISOString()
    await accountApi.postRenterLedgerCharge(accountId.value, {
      amount: amountMinor,
      currency: accountCurrency.value,
      category: postCategory.value,
      description: postDescription.value.trim(),
      occurred_at: occurredAt,
      notes: postNotes.value.trim() || undefined,
    })
    toast.success(t('accounts.ledger.chargePosted', 'Charge posted.'))
    showPostChargeModal.value = false
    postAmount.value = ''
    postDescription.value = ''
    postNotes.value = ''
    await store.fetchRenterAccount(accountId.value)
    await store.fetchLedger('renter', accountId.value)
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmitting.value = false
  }
}

async function handlePostPayment() {
  const amountMajor = parseFloat(postAmount.value)
  if (Number.isNaN(amountMajor) || amountMajor <= 0) {
    toast.error(t('accounts.ledger.enterAmount', 'Enter a valid amount.'))
    return
  }
  if (!postDescription.value.trim()) {
    toast.error(t('accounts.ledger.enterDescription', 'Enter a description.'))
    return
  }
  isSubmitting.value = true
  try {
    const amountMinor = majorToMinor(amountMajor, accountCurrency.value)
    const occurredAt = postOccurredAt.value ? new Date(postOccurredAt.value).toISOString() : new Date().toISOString()
    await accountApi.postRenterLedgerPayment(accountId.value, {
      amount: amountMinor,
      currency: accountCurrency.value,
      category: postCategory.value,
      description: postDescription.value.trim(),
      occurred_at: occurredAt,
      notes: postNotes.value.trim() || undefined,
    })
    toast.success(t('accounts.ledger.paymentPosted', 'Payment posted.'))
    showPostPaymentModal.value = false
    postAmount.value = ''
    postDescription.value = ''
    postNotes.value = ''
    await store.fetchRenterAccount(accountId.value)
    await store.fetchLedger('renter', accountId.value)
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e))
  } finally {
    isSubmitting.value = false
  }
}

const breadcrumbs = computed(() => [
  { label: t('accounts.title', 'Accounts'), path: '/accounts' },
  { label: displayName.value || accountId.value, path: '' },
])
</script>

<template>
  <div class="relative max-w-7xl mx-auto space-y-6">
    <PageHeader :breadcrumbs="breadcrumbs">
      <template #actions>
        <button
          type="button"
          class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 text-zinc-500 hover:text-zinc-900 transition-colors"
          @click="router.push({ name: 'accounts' })"
        >
          {{ t('common.buttons.back', 'Back') }}
        </button>
      </template>
    </PageHeader>

    <!-- Loading -->
    <div v-if="store.isLoadingDetail" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
    </div>

    <template v-else-if="account">
      <!-- Hero card: identity header + balance stat strip -->
      <div class="rounded-xl border border-border bg-card shadow-sm overflow-hidden">
        <!-- Identity row -->
        <div class="px-6 py-5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 border-b border-border">
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-3 flex-wrap">
              <h1 class="text-xl sm:text-2xl font-bold tracking-tight text-foreground truncate">
                {{ displayName || t('common.labels.loading', 'Loading...') }}
              </h1>
              <span
                :class="getStatusBadgeClass(rawStatus)"
                class="inline-flex items-center px-2.5 py-1 rounded text-xs font-medium border whitespace-nowrap"
              >
                {{ t(statusKey, rawStatus) }}
              </span>
            </div>
            <p v-if="account.opened_at" class="mt-1 text-xs text-muted-foreground">
              {{ t('accounts.openedOn', 'Opened on') }} {{ new Date(account.opened_at).toLocaleDateString() }}
            </p>
          </div>
          <div class="flex flex-wrap gap-x-4 gap-y-1 sm:justify-end shrink-0">
            <RouterLink
              v-if="accountType === 'renter' && (account as RenterAccount).engagement_id"
              :to="{ name: 'engagements-detail', params: { id: (account as RenterAccount).engagement_id } }"
              class="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline"
            >
              {{ t('accounts.viewEngagement', 'View engagement') }} →
            </RouterLink>
            <RouterLink
              v-if="accountType === 'renter' && (account as RenterAccount).lease_id"
              :to="{ name: 'lease-detail', params: { id: (account as RenterAccount).lease_id } }"
              class="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline"
            >
              {{ t('accounts.viewLease', 'View lease') }} →
            </RouterLink>
          </div>
        </div>

        <!-- Stat strip: balance + secondary meta -->
        <div class="grid grid-cols-2 sm:grid-cols-3 divide-x divide-border">
          <div class="px-6 py-5">
            <p class="text-[11px] uppercase tracking-wide text-muted-foreground mb-1.5 font-medium">{{ t('accounts.balance', 'Current balance') }}</p>
            <p
              class="text-2xl sm:text-3xl font-bold tabular-nums"
              :class="balanceDisplay.amount < 0 ? 'text-red-600' : balanceDisplay.amount > 0 ? 'text-emerald-600' : 'text-foreground'"
            >
              {{ formatMoneyFromMinor(balanceDisplay.amount, balanceDisplay.currency) }}
            </p>
          </div>
          <template v-if="accountType === 'renter'">
            <div class="px-6 py-5">
              <p class="text-[11px] uppercase tracking-wide text-muted-foreground mb-1.5 font-medium">{{ t('accounts.securityDeposit', 'Security deposit') }}</p>
              <p class="text-2xl sm:text-3xl font-bold tabular-nums text-foreground">
                {{ formatMoneyFromMinor((account as RenterAccount).security_deposit_held?.amount ?? 0, (account as RenterAccount).security_deposit_held?.currency ?? balanceDisplay.currency) }}
              </p>
            </div>
            <div class="px-6 py-5 hidden sm:block">
              <p class="text-[11px] uppercase tracking-wide text-muted-foreground mb-1.5 font-medium">{{ t('accounts.currency', 'Currency') }}</p>
              <p class="text-2xl sm:text-3xl font-bold text-foreground">{{ accountCurrency }}</p>
            </div>
          </template>
          <template v-else>
            <div class="px-6 py-5">
              <p class="text-[11px] uppercase tracking-wide text-muted-foreground mb-1.5 font-medium">{{ t('accounts.commission', 'Commission') }}</p>
              <p class="text-2xl sm:text-3xl font-bold text-foreground">
                {{ (account as OwnerAccount).commission_rate != null ? `${(account as OwnerAccount).commission_rate}%` : '—' }}
              </p>
            </div>
            <div class="px-6 py-5 hidden sm:block">
              <p class="text-[11px] uppercase tracking-wide text-muted-foreground mb-1.5 font-medium">{{ t('accounts.lastPayout', 'Last payout') }}</p>
              <p class="text-base font-semibold text-foreground mt-2">
                {{ (account as OwnerAccount).last_payout_date ? new Date((account as OwnerAccount).last_payout_date!).toLocaleDateString() : '—' }}
              </p>
            </div>
          </template>
        </div>
      </div>

      <!-- Unified action toolbar (settlement + ledger entry actions) -->
      <div
        v-if="accountType === 'renter'"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3"
      >
        <div class="flex flex-wrap items-center gap-2">
          <Button
            v-if="canInitiateSettlement"
            variant="outline"
            size="sm"
            @click="showSettlementModal = true"
          >
            {{ t('accounts.settlement.initiate', 'Initiate settlement') }}
          </Button>
          <Button
            v-if="canCompleteSettlement"
            variant="default"
            size="sm"
            @click="handleCompleteSettlement"
          >
            {{ t('accounts.settlement.complete', 'Complete settlement') }}
          </Button>
          <Button
            v-if="canEscalate"
            variant="outline"
            size="sm"
            @click="showEscalateModal = true"
          >
            {{ t('accounts.escalate.action', 'Escalate') }}
          </Button>
          <Button
            v-if="canWriteOff"
            variant="outline"
            size="sm"
            class="text-destructive border-destructive/30 hover:bg-destructive/5"
            @click="showWriteOffModal = true"
          >
            {{ t('accounts.writeOff.action', 'Write off') }}
          </Button>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" @click="showPostChargeModal = true">
            {{ t('accounts.ledger.postCharge', 'Post charge') }}
          </Button>
          <Button variant="default" size="sm" @click="showPostPaymentModal = true">
            {{ t('accounts.ledger.postPayment', 'Post payment') }}
          </Button>
        </div>
      </div>

      <!-- Ledger -->
      <div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-card shadow-sm overflow-hidden">
        <div class="px-6 py-4 border-b border-zinc-200 flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-sm font-bold text-zinc-900 uppercase tracking-[0.05em]">
            {{ t('accounts.ledger.title', 'Ledger') }}
          </h3>
          <div v-if="accountType === 'renter'" class="flex flex-wrap items-center gap-2">
            <DatePicker
              v-model="ledgerFromDate"
              :max="ledgerToDate"
              :placeholder="t('common.from', 'From')"
              size="sm"
              class="w-[140px]"
            />
            <span class="text-slate-300 text-sm">–</span>
            <DatePicker
              v-model="ledgerToDate"
              :min="ledgerFromDate"
              :placeholder="t('common.to', 'To')"
              size="sm"
              class="w-[140px]"
            />
            <Button variant="outline" size="sm" class="h-8" @click="applyLedgerDateRange">
              {{ t('accounts.ledger.filterDate', 'Filter') }}
            </Button>
          </div>
        </div>

        <div v-if="store.isLoadingLedger" class="p-8 text-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto mb-3"></div>
          <p class="text-sm text-zinc-500">{{ t('common.labels.loading', 'Loading...') }}</p>
        </div>

        <template v-else>
          <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
              <tr>
                <th class="w-[15%] text-left py-3 px-6 text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]">{{ t('accounts.ledger.date', 'Date') }}</th>
                <th class="w-[10%] text-left py-3 px-6 text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]">{{ t('accounts.ledger.type', 'Type') }}</th>
                <th class="w-[25%] text-left py-3 px-6 text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]">{{ t('accounts.ledger.description', 'Description') }}</th>
                <th class="w-[15%] text-right py-3 px-6 text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]">{{ t('accounts.ledger.amount', 'Amount') }}</th>
                <th class="w-[15%] text-right py-3 px-6 text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] hidden sm:table-cell">{{ t('accounts.ledger.balanceAfter', 'Balance after') }}</th>
                <th class="w-[20%] text-left py-3 px-6 text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] hidden md:table-cell">{{ t('accounts.ledger.counterparty', 'Counterparty') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-200 dark:divide-slate-700">
              <tr
                v-for="entry in store.ledgerEntries"
                :key="entry.id"
                class="transition-colors hover:bg-muted/40"
              >
                <td class="py-3 px-6 text-muted-foreground whitespace-nowrap">
                  {{ formatLedgerDate(entry.occurred_at || entry.created_at) }}
                </td>
                <td class="py-2.5 px-6">
                  <span
                    :class="getLedgerEntryBadgeClass(entry.entry_type)"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border whitespace-nowrap"
                  >
                    {{ t(`accounts.ledger.entryType.${entry.entry_type}`, entry.entry_type) }}
                  </span>
                </td>
                <td class="py-2.5 px-6 text-zinc-900">{{ entry.description || '—' }}</td>
                <td
                  class="py-2.5 px-6 text-right font-medium tabular-nums"
                  :class="entryAmountDisplay(entry).isCredit ? 'text-green-600 dark:text-green-400' : 'text-red-600 dark:text-red-400'"
                >
                  {{ entryAmountDisplay(entry).isCredit ? '+' : '-' }}{{ entryAmountDisplay(entry).text }}
                </td>
                <td class="py-2.5 px-6 text-right tabular-nums text-zinc-500 hidden sm:table-cell">
                  {{ formatMoneyFromMinor(entry.balance?.amount ?? 0, entry.balance?.currency ?? '') }}
                </td>
                <td class="py-2.5 px-6 hidden md:table-cell">
                  <button
                    v-if="entry.counterparty_account_id && (entry.counterparty_account_type === 'renter' || entry.counterparty_account_type === 'owner')"
                    type="button"
                    class="text-xs font-medium text-primary hover:underline"
                    @click="goToCounterparty(entry)"
                  >
                    {{ t('accounts.ledger.viewAccount', 'View account') }}
                  </button>
                  <span v-else-if="entry.counterparty_account_type" class="text-xs text-zinc-500 capitalize">
                    {{ entry.counterparty_account_type }}
                  </span>
                  <span v-else class="text-zinc-400">—</span>
                </td>
              </tr>
              <tr v-if="store.ledgerEntries.length === 0">
                <td colspan="6" class="py-16 text-center">
                  <svg class="w-12 h-12 text-zinc-400 mx-auto mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
                  </svg>
                  <p class="text-zinc-500 font-medium">{{ t('accounts.ledger.noEntries', 'No ledger entries.') }}</p>
                </td>
              </tr>
            </tbody>
          </table>
          </div>

          <!-- Pagination -->
          <div
            v-if="store.ledgerTotalPages > 1"
            class="flex items-center justify-between border-t border-zinc-100 px-6 py-4"
          >
            <div class="text-sm text-zinc-500">
              {{ (store.ledgerPage - 1) * store.ledgerPageSize + 1 }}–{{ Math.min(store.ledgerPage * store.ledgerPageSize, store.ledgerTotalCount) }}
              {{ t('accounts.of', 'of') }} {{ store.ledgerTotalCount }}
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed text-zinc-500 hover:text-zinc-900 transition-colors"
                :disabled="store.ledgerPage <= 1"
                @click="setLedgerPage(store.ledgerPage - 1)"
              >
                {{ t('common.buttons.previous', 'Previous') }}
              </button>
              <button
                type="button"
                class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed text-zinc-500 hover:text-zinc-900 transition-colors"
                :disabled="store.ledgerPage >= store.ledgerTotalPages"
                @click="setLedgerPage(store.ledgerPage + 1)"
              >
                {{ t('common.buttons.next', 'Next') }}
              </button>
            </div>
          </div>
        </template>
      </div>
    </template>

    <!--
      Not-found state: backend returned 404 (or any error) and `account`
      is null after loading finished. Common causes: stale list cache
      pointing at a deleted account, multi-tenant context mismatch, or
      a transient backend error. Surface a clear message with a way out
      instead of leaving the page blank with the raw 404 in the toast.
    -->
    <div
      v-else
      class="rounded-xl border border-border bg-card p-8 text-center"
    >
      <p class="text-base font-semibold text-foreground mb-1">
        {{ t('accounts.detail.notFoundTitle', 'Account not found') }}
      </p>
      <p class="text-sm text-muted-foreground mb-4 max-w-md mx-auto">
        {{
          t(
            'accounts.detail.notFoundHint',
            'This account may have been removed, or your list view is out of date. Refreshing the Accounts page usually resolves it.',
          )
        }}
      </p>
      <p
        v-if="store.lastError"
        class="text-xs text-muted-foreground mb-4 font-mono break-all"
      >
        {{ store.lastError }}
      </p>
      <Button size="sm" variant="outline" @click="router.push({ name: 'accounts' })">
        {{ t('common.backToList', 'Back to list') }}
      </Button>
    </div>

    <!-- Modals -->
    <Teleport to="body">
      <!-- Settlement modal -->
      <div
        v-if="showSettlementModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="showSettlementModal = false"
      >
        <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
          <div class="p-5 border-b border-zinc-200">
            <h4 class="text-lg font-semibold text-zinc-900">{{ t('accounts.settlement.initiate', 'Initiate settlement') }}</h4>
            <p class="text-sm text-zinc-500 mt-1">{{ t('accounts.settlement.dueDateHint', 'Settlement due date (ISO).') }}</p>
          </div>
          <div class="p-5">
            <DatePicker
              v-model="settlementDueDate"
              :placeholder="t('accounts.settlement.selectDate', 'Select date')"
              class="w-full"
            />
          </div>
          <div class="p-5 border-t border-zinc-200 flex justify-end gap-2">
            <Button variant="outline" @click="showSettlementModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
            <Button :disabled="isSubmitting" @click="handleInitiateSettlement">{{ t('common.buttons.submit', 'Submit') }}</Button>
          </div>
        </div>
      </div>

      <!-- Write-off modal -->
      <div
        v-if="showWriteOffModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="showWriteOffModal = false"
      >
        <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
          <div class="p-5 border-b border-zinc-200">
            <h4 class="text-lg font-semibold text-zinc-900">{{ t('accounts.writeOff.action', 'Write off') }}</h4>
            <p class="text-sm text-zinc-500 mt-1">{{ t('accounts.writeOff.reasonHint', 'Reason for write-off.') }}</p>
          </div>
          <div class="p-5">
            <textarea
              v-model="writeOffReason"
              rows="3"
              class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
              :placeholder="t('accounts.writeOff.reasonPlaceholder', 'Reason...')"
            />
          </div>
          <div class="p-5 border-t border-zinc-200 flex justify-end gap-2">
            <Button variant="outline" @click="showWriteOffModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
            <Button :disabled="isSubmitting" class="bg-destructive text-white hover:bg-destructive/90" @click="handleWriteOff">{{ t('common.buttons.submit', 'Submit') }}</Button>
          </div>
        </div>
      </div>

      <!-- Escalate modal -->
      <div
        v-if="showEscalateModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="showEscalateModal = false"
      >
        <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
          <div class="p-5 border-b border-zinc-200">
            <h4 class="text-lg font-semibold text-zinc-900">{{ t('accounts.escalate.action', 'Escalate') }}</h4>
            <p class="text-sm text-zinc-500 mt-1">{{ t('accounts.escalate.reasonHint', 'Reason for escalation.') }}</p>
          </div>
          <div class="p-5">
            <textarea
              v-model="escalateReason"
              rows="3"
              class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
              :placeholder="t('accounts.escalate.reasonPlaceholder', 'Reason...')"
            />
          </div>
          <div class="p-5 border-t border-zinc-200 flex justify-end gap-2">
            <Button variant="outline" @click="showEscalateModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
            <Button :disabled="isSubmitting" @click="handleEscalate">{{ t('common.buttons.submit', 'Submit') }}</Button>
          </div>
        </div>
      </div>

      <!-- Post charge modal -->
      <div
        v-if="showPostChargeModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="showPostChargeModal = false"
      >
        <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
          <div class="p-5 border-b border-zinc-200">
            <h4 class="text-lg font-semibold text-zinc-900">{{ t('accounts.ledger.postCharge', 'Post charge') }}</h4>
            <p class="text-sm text-zinc-500 mt-1">{{ t('accounts.ledger.amountHint', 'Amount in major units (e.g. 50.00).') }}</p>
          </div>
          <div class="p-5 space-y-4">
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.amount', 'Amount') }}</label>
              <input v-model="postAmount" type="number" step="any" min="0" placeholder="0.00" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.category', 'Category') }}</label>
              <input v-model="postCategory" type="text" :placeholder="t('accounts.ledger.category', 'Category')" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.description', 'Description') }}</label>
              <input v-model="postDescription" type="text" :placeholder="t('accounts.ledger.description', 'Description')" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.date', 'Date') }}</label>
              <DatePicker v-model="postOccurredAt" show-time />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.notes', 'Notes') }}</label>
              <textarea v-model="postNotes" rows="2" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" :placeholder="t('accounts.ledger.notes', 'Notes')" />
            </div>
          </div>
          <div class="p-5 border-t border-zinc-200 flex justify-end gap-2">
            <Button variant="outline" @click="showPostChargeModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
            <Button :disabled="isSubmitting" @click="handlePostCharge">{{ t('common.buttons.submit', 'Submit') }}</Button>
          </div>
        </div>
      </div>

      <!-- Post payment modal -->
      <div
        v-if="showPostPaymentModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="showPostPaymentModal = false"
      >
        <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl max-w-md w-full" @click.stop>
          <div class="p-5 border-b border-zinc-200">
            <h4 class="text-lg font-semibold text-zinc-900">{{ t('accounts.ledger.postPayment', 'Post payment') }}</h4>
            <p class="text-sm text-zinc-500 mt-1">{{ t('accounts.ledger.amountHint', 'Amount in major units (e.g. 50.00).') }}</p>
          </div>
          <div class="p-5 space-y-4">
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.amount', 'Amount') }}</label>
              <input v-model="postAmount" type="number" step="any" min="0" placeholder="0.00" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.category', 'Category') }}</label>
              <input v-model="postCategory" type="text" :placeholder="t('accounts.ledger.category', 'Category')" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.description', 'Description') }}</label>
              <input v-model="postDescription" type="text" :placeholder="t('accounts.ledger.description', 'Description')" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.date', 'Date') }}</label>
              <DatePicker v-model="postOccurredAt" show-time />
            </div>
            <div>
              <label class="block text-sm font-medium text-zinc-900 mb-1.5">{{ t('accounts.ledger.notes', 'Notes') }}</label>
              <textarea v-model="postNotes" rows="2" class="w-full rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary" :placeholder="t('accounts.ledger.notes', 'Notes')" />
            </div>
          </div>
          <div class="p-5 border-t border-zinc-200 flex justify-end gap-2">
            <Button variant="outline" @click="showPostPaymentModal = false">{{ t('common.buttons.cancel', 'Cancel') }}</Button>
            <Button :disabled="isSubmitting" @click="handlePostPayment">{{ t('common.buttons.submit', 'Submit') }}</Button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
