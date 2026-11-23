<script setup lang="ts">
/**
 * LedgerAdjustmentCreatePage — draft a new ledger adjustment.
 *
 * Flow: this page only creates a **draft**. Submitting the draft (which
 * transitions to `pending_approval`) happens from the detail page, because
 * the backend requires at least one supporting document and a counterparty
 * to be set before `submit` is allowed.
 *
 * After successful create, we route to the detail page so the user can
 * finish the required pieces (counterparty, supporting doc) and submit.
 */
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Loader2, AlertCircle, ArrowLeft } from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import AccountPicker from '@/components/ui/AccountPicker.vue'

import { ledgerAdjustmentApi } from '@/services/ledgerAdjustmentApi'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'
import { useApiError } from '@/composables/useApiError'
import type {
  CreateLedgerAdjustmentRequest,
  AdjustmentReason,
  LedgerEntryType,
  AccountType,
} from '@/types/ledgerAdjustment'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const reasons: AdjustmentReason[] = [
  'data_entry_error',
  'legal_settlement',
  'migration_correction',
  'bank_reconciliation',
  'other',
]
const entryTypes: LedgerEntryType[] = [
  'charge',
  'payment',
  'credit',
  'debit',
  'refund',
  'write_off',
]
const accountTypes: AccountType[] = ['renter', 'owner', 'agency', 'vendor']

const form = ref({
  target_account_id: '',
  target_account_type: 'renter' as AccountType,
  counterparty_account_id: '',
  counterparty_account_type: 'agency' as AccountType,
  amount: null as number | null,
  currency: 'XOF',
  entry_type: 'credit' as LedgerEntryType,
  description: '',
  reason: 'data_entry_error' as AdjustmentReason,
  referenced_entry_id: '',
})

onMounted(() => {
  // Support deep-links from an account detail page that wants the adjustment
  // pre-filled against that account, e.g. /ledger-adjustments/new?account_id=X&account_type=owner
  const q = route.query
  if (typeof q.account_id === 'string') form.value.target_account_id = q.account_id
  if (typeof q.account_type === 'string') {
    const at = q.account_type as AccountType
    if (accountTypes.includes(at)) form.value.target_account_type = at
  }
})

const descriptionLength = computed(() => form.value.description.trim().length)
const descriptionMin = 20
const descriptionRemaining = computed(() =>
  Math.max(0, descriptionMin - descriptionLength.value),
)
const descriptionHelperLabel = computed(() =>
  descriptionRemaining.value > 0
    ? t('ledgerAdjustments.fields.descriptionMin', '{{n}} more character(s) required', {
        n: descriptionRemaining.value,
      })
    : t('ledgerAdjustments.fields.descriptionOk', 'Length OK'),
)

const loading = ref(false)
const { message: errorMsg, capture: captureSubmitError, clear: clearSubmitError } = useApiError()

const canSubmit = computed(() => {
  return (
    !loading.value &&
    !!form.value.target_account_id.trim() &&
    !!form.value.target_account_type &&
    !!form.value.amount &&
    form.value.amount > 0 &&
    !!form.value.currency.trim() &&
    !!form.value.entry_type &&
    !!form.value.reason &&
    descriptionLength.value >= descriptionMin
  )
})

function toMinorUnits(major: number, currency: string): number {
  // XOF has exponent 0, everything else we ship is 2-digit (USD/EUR). Backend
  // is authoritative — this is a reasonable default for the common case.
  const zeroDigitCurrencies = new Set(['XOF', 'JPY', 'KRW', 'VND', 'XAF'])
  return zeroDigitCurrencies.has(currency.toUpperCase())
    ? Math.round(major)
    : Math.round(major * 100)
}

async function onSubmit() {
  if (!canSubmit.value) return
  loading.value = true
  clearSubmitError()
  try {
    const body: CreateLedgerAdjustmentRequest = {
      target_account_id: form.value.target_account_id.trim(),
      target_account_type: form.value.target_account_type,
      amount: {
        amount: toMinorUnits(form.value.amount ?? 0, form.value.currency),
        currency: form.value.currency.toUpperCase(),
      },
      entry_type: form.value.entry_type,
      description: form.value.description.trim(),
      reason: form.value.reason,
    }
    if (form.value.counterparty_account_id.trim()) {
      body.counterparty_account_id = form.value.counterparty_account_id.trim()
      body.counterparty_account_type = form.value.counterparty_account_type
    }
    if (form.value.referenced_entry_id.trim()) {
      body.referenced_entry_id = form.value.referenced_entry_id.trim()
    }

    const created = await ledgerAdjustmentApi.create(body)
    toast.success(
      t('toasts.ledgerAdjustment.created', 'Adjustment draft created'),
    )
    router.push({
      name: 'ledger-adjustment-detail',
      params: { id: created.id },
    })
  } catch (err) {
    captureSubmitError(err)
    toast.error(friendlyApiError(err))
  } finally {
    loading.value = false
  }
}

const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'
const btnGhost =
  'inline-flex items-center gap-1.5 rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring'
const inputBase =
  'w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60'
const labelBase =
  'mb-1 block text-sm font-medium text-foreground'
</script>

<template>
  <div class="space-y-6 p-6">
    <PageHeader
      :title="t('ledgerAdjustments.create.title', 'New ledger adjustment')"
      :subtitle="
        t(
          'ledgerAdjustments.create.subtitle',
          'Create a draft correction. After saving, you will add a supporting document and submit it for approval.',
        )
      "
      :breadcrumbs="[
        {
          label: t('ledgerAdjustments.title', 'Ledger adjustments'),
          path: '/ledger-adjustments',
        },
        {
          label: t('ledgerAdjustments.create.title', 'New adjustment'),
          path: '/ledger-adjustments/new',
        },
      ]"
    >
      <template #actions>
        <button
          type="button"
          :class="btnGhost"
          @click="router.push({ name: 'ledger-adjustments' })"
        >
          <ArrowLeft class="h-4 w-4" />
          {{ t('common.backToList', 'Back to list') }}
        </button>
      </template>
    </PageHeader>

    <form class="space-y-6" @submit.prevent="onSubmit">
      <!-- Target & counterparty -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-4">
        <div class="flex items-center gap-2 text-sm font-semibold text-foreground">
          {{ t('ledgerAdjustments.create.section.accounts', 'Accounts') }}
        </div>

        <div class="grid gap-4 md:grid-cols-2">
          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.targetAccountType', 'Target account type') }}
              <span class="text-destructive">*</span>
            </label>
            <select v-model="form.target_account_type" :class="inputBase" required>
              <option v-for="a in accountTypes" :key="a" :value="a">
                {{ t(`ledgerAdjustments.accountTypes.${a}`, a) }}
              </option>
            </select>
          </div>

          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.targetAccount', 'Target account') }}
              <span class="text-destructive">*</span>
            </label>
            <!-- AccountPicker doesn't have any icons inside input, so it's fine to use as is -->
            <AccountPicker
              v-model="form.target_account_id"
              :account-type="form.target_account_type"
            />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.counterpartyType', 'Counterparty type') }}
            </label>
            <select
              v-model="form.counterparty_account_type"
              :class="inputBase"
            >
              <option v-for="a in accountTypes" :key="a" :value="a">
                {{ t(`ledgerAdjustments.accountTypes.${a}`, a) }}
              </option>
            </select>
            <p class="mt-1 text-xs text-muted-foreground">
              {{
                t(
                  'ledgerAdjustments.fields.counterpartyHint',
                  'Required before you can submit for approval.',
                )
              }}
            </p>
          </div>

          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.counterpartyAccount', 'Counterparty account') }}
            </label>
            <AccountPicker
              v-model="form.counterparty_account_id"
              :account-type="form.counterparty_account_type"
            />
          </div>
        </div>
      </section>

      <!-- Amount & entry type -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-4">
        <div class="text-sm font-semibold text-foreground">
          {{ t('ledgerAdjustments.create.section.entry', 'Entry details') }}
        </div>

        <div class="grid gap-4 md:grid-cols-3">
          <div class="md:col-span-2">
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.amount', 'Amount (major units)') }}
              <span class="text-destructive">*</span>
            </label>
            <input
              v-model.number="form.amount"
              type="number"
              min="0"
              step="0.01"
              :class="inputBase"
              required
            />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.currency', 'Currency') }}
              <span class="text-destructive">*</span>
            </label>
            <input
              v-model="form.currency"
              :class="inputBase"
              maxlength="3"
              required
              placeholder="XOF"
            />
          </div>

          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.entryType', 'Entry type') }}
              <span class="text-destructive">*</span>
            </label>
            <select v-model="form.entry_type" :class="inputBase" required>
              <option v-for="e in entryTypes" :key="e" :value="e">
                {{ t(`ledgerAdjustments.entryTypes.${e}`, e) }}
              </option>
            </select>
          </div>

          <div>
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.reason', 'Reason') }}
              <span class="text-destructive">*</span>
            </label>
            <select v-model="form.reason" :class="inputBase" required>
              <option v-for="r in reasons" :key="r" :value="r">
                {{ t(`ledgerAdjustments.reasons.${r}`, r.replace(/_/g, ' ')) }}
              </option>
            </select>
          </div>

          <div class="md:col-span-3">
            <label :class="labelBase">
              {{ t('ledgerAdjustments.fields.referencedEntryId', 'Referenced entry ID (optional)') }}
            </label>
            <input
              v-model="form.referenced_entry_id"
              :class="inputBase"
              placeholder="UUID of the ledger entry being corrected"
            />
          </div>
        </div>
      </section>

      <!-- Description -->
      <section class="rounded-lg border border-border bg-card p-5 space-y-2">
        <label :class="labelBase">
          {{ t('ledgerAdjustments.fields.description', 'Description') }}
          <span class="text-destructive">*</span>
        </label>
        <textarea
          v-model="form.description"
          :class="inputBase + ' min-h-[100px]'"
          rows="4"
          required
          :placeholder="
            t(
              'ledgerAdjustments.fields.descriptionPlaceholder',
              'Explain the correction in enough detail for a reviewer (min 20 characters).',
            )
          "
        />
        <p
          class="text-xs"
          :class="descriptionRemaining > 0 ? 'text-muted-foreground' : 'text-emerald-600'"
        >
          {{ descriptionHelperLabel }}
        </p>
      </section>

      <!-- Error -->
      <div
        v-if="errorMsg"
        class="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive"
      >
        <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
        <span>{{ errorMsg }}</span>
      </div>

      <div class="flex items-center justify-end gap-3">
        <button
          type="button"
          :class="btnGhost"
          @click="router.push({ name: 'ledger-adjustments' })"
        >
          {{ t('common.cancel', 'Cancel') }}
        </button>
        <button type="submit" :class="btnPrimary" :disabled="!canSubmit">
          <Loader2 v-if="loading" class="h-4 w-4 animate-spin" />
          {{ t('ledgerAdjustments.create.submit', 'Save draft') }}
        </button>
      </div>
    </form>
  </div>
</template>
