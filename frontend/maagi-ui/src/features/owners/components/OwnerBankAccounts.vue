<template>
  <div class="space-y-4">
    <!-- Header: title on the left, Sensible badge far-right on the SAME row,
         and the Add button on a second row right-aligned. Mirrors Documents
         d'Identité layout for the title row and keeps the action visually
         separated from the meta indicator. -->
    <div class="flex items-center justify-between mb-2">
      <h2 class="text-xl font-semibold text-gray-900">
        {{ t('owner.bankAccounts.title') }}
      </h2>
      <div class="flex items-center text-xs text-amber-600">
        <LockClosedIcon class="h-4 w-4 mr-1" />
        {{ t('owner.sensitiveInfo') }}
      </div>
    </div>
    <div class="flex justify-end gap-2">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        data-testid="add-bank-account-btn"
        @click="openDrawer"
      >
        <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ t('owner.bankAccounts.add') }}
      </button>
    </div>

    <!-- Full numbers are shown per account ("Show"); each showing is recorded in the account's history. -->
    <p v-if="Object.keys(reveal.revealed).length" class="text-xs text-amber-700" data-testid="reveal-bank-accounts-notice">
      {{ t('paymentAccounts.reveal.notice') }}
    </p>

    <!-- Top-level "leave blank to keep" notice — same pattern as the
         identity documents section. Keeps each sensitive input clean
         (no per-field placeholder repeating the same instruction). -->
    <p class="text-sm text-gray-500">{{ t('owner.bankAccounts.editHelp') }}</p>

    <!-- Loading -->
    <div v-if="loading" class="flex justify-center py-6 text-sm text-gray-500">
      {{ t('common.loading') }}
    </div>

    <!-- Error -->
    <div v-else-if="error" class="rounded-md bg-red-50 p-3 border border-red-200 text-sm text-red-700">
      {{ error }}
    </div>

    <!-- Empty state -->
    <p
      v-else-if="accounts.length === 0"
      class="text-sm text-gray-400 italic"
      data-testid="bank-accounts-empty"
    >
      {{ t('owner.bankAccounts.empty') }}
    </p>

    <!-- Account list — each existing account renders as a fully editable
         card. Sensitive fields (account number, IBAN, SWIFT) follow the
         "leave blank to keep current" pattern from identity documents
         because the GET response only returns masked values. -->
    <div v-else-if="accounts.length > 0" class="space-y-3" data-testid="bank-accounts-list">
      <div
        v-for="(edit, idx) in edits"
        :key="edit.id"
        class="border border-gray-200 rounded-lg p-4 bg-white space-y-3"
        :data-testid="`bank-account-row-${edit.id}`"
      >
        <!-- Card header: bank icon + name + primary badge -->
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <div class="flex-shrink-0 w-8 h-8 rounded-full bg-blue-100 flex items-center justify-center text-blue-700">
              <component :is="edit.method === 'mobile_money' ? DevicePhoneMobileIcon : BuildingLibraryIcon" class="h-4 w-4" aria-hidden="true" />
            </div>
            <span class="text-sm font-medium text-gray-900" :data-testid="`bank-account-title-${edit.id}`">
              {{ headline(edit) }}
            </span>
            <span v-if="edit.isPrimary" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-yellow-100 text-yellow-700">
              {{ t('owner.create.wizard.drawer.preferredBadge') }}
            </span>
          </div>
          <div class="flex items-center gap-3">
            <button
              type="button"
              class="text-xs font-medium text-amber-700 hover:underline"
              :disabled="reveal.revealing.value === edit.id"
              :aria-label="t(reveal.isRevealed(edit.id) ? 'paymentAccounts.reveal.hideAria' : 'paymentAccounts.reveal.showAria', { label: edit.bankName })"
              :data-testid="`bank-account-reveal-${edit.id}`"
              @click="toggleReveal(edit.id)"
            >
              {{ reveal.revealing.value === edit.id ? t('paymentAccounts.reveal.loading') : t(reveal.isRevealed(edit.id) ? 'paymentAccounts.reveal.hide' : 'paymentAccounts.reveal.show') }}
            </button>
            <button
              type="button"
              class="text-xs font-medium text-gray-600 hover:underline"
              :aria-expanded="historyFor === edit.id"
              :data-testid="`bank-account-history-${edit.id}`"
              @click="historyFor = historyFor === edit.id ? null : edit.id"
            >
              {{ t(historyFor === edit.id ? 'paymentAccounts.history.hide' : 'paymentAccounts.history.show') }}
            </button>
            <button
              type="button"
              class="text-xs text-red-600 hover:text-red-700"
              :disabled="actingId === edit.id"
              :data-testid="`bank-account-delete-${edit.id}`"
              @click="confirmDelete(edit)"
            >
              {{ t('common.delete') }}
            </button>
          </div>
        </div>
        <p v-if="reveal.failedId.value === edit.id" class="text-xs text-red-600" role="alert">{{ t('paymentAccounts.reveal.failed') }}</p>
        <AccountNumberChangedChip :account-id="edit.id" :number-changed-at="numberChangedAt[edit.id]" :title="edit.bankName" />
        <div v-if="historyFor === edit.id" class="rounded-md bg-gray-50 p-3" :data-testid="`bank-account-history-panel-${edit.id}`">
          <AccountHistoryList :account-id="edit.id" />
        </div>

        <!-- Editable fields -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
          <!-- Bank name (dropdown + Other escape) -->
          <div v-if="edit.method === 'bank'">
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.bankName') }} *</label>
            <select
              v-model="edit.bankSelection"
              class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
              @change="onEditBankSelectionChange(idx)"
            >
              <option value="" disabled>
                {{ banksLoading ? t('common.loading') : t('payments.cheque.bankPlaceholder') }}
              </option>
              <option v-for="bank in banks" :key="bank.id" :value="bank.short_name">
                {{ bank.short_name }} — {{ bank.full_name }}
              </option>
              <option value="__other__">{{ t('payments.cheque.bankOther') }}</option>
            </select>
            <input
              v-if="edit.bankSelection === '__other__'"
              v-model="edit.bankName"
              type="text"
              class="mt-2 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
              :placeholder="t('payments.cheque.bankOtherPlaceholder')"
            />
          </div>

          <!-- Mobile money and other methods: the provider as saved -->
          <div v-else>
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t(edit.method === 'mobile_money' ? 'owner.create.wizard.drawer.provider' : 'owner.create.wizard.drawer.otherMethod') }}</label>
            <input v-model="edit.bankName" type="text" class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500" />
          </div>

          <!-- Account holder name -->
          <div>
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.accountHolderName') }} *</label>
            <input
              v-model="edit.accountHolderName"
              type="text"
              class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
            />
          </div>

          <!-- Account number — sensitive, leave-blank-to-keep. The masked
               current value sits in the placeholder so the operator sees
               what's stored without it being part of the submission. -->
          <div>
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t(edit.method === 'mobile_money' ? 'owner.create.wizard.drawer.recipient' : 'owner.bankAccounts.fields.accountNumber') }}</label>
            <div class="relative">
              <input
                v-model="edit.accountNumberNew"
                type="text"
                class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono pr-8"
                :placeholder="edit.accountNumberMasked"
              />
              <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
            </div>
          </div>

          <!-- Bank code — also masked by the BE on read, treat as sensitive. -->
         <div v-if="edit.method === 'bank'">
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.bankCode') }}</label>
            <div class="relative">
              <input
                v-model="edit.bankCodeNew"
                type="text"
                class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono pr-8"
                :placeholder="edit.bankCodeMasked"
              />
              <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
            </div>
          </div>

          <!-- IBAN — sensitive, leave-blank-to-keep -->
         <div v-if="edit.method === 'bank'">
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.iban') }}</label>
            <div class="relative">
              <input
                v-model="edit.ibanNew"
                type="text"
                class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono pr-8"
                :placeholder="edit.ibanMasked"
              />
              <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
            </div>
          </div>

          <!-- SWIFT — sensitive, leave-blank-to-keep -->
         <div v-if="edit.method === 'bank'">
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.swift') }}</label>
            <div class="relative">
              <input
                v-model="edit.swiftNew"
                type="text"
                class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono pr-8"
                :placeholder="edit.swiftMasked"
              />
              <LockClosedIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
            </div>
          </div>

          <!-- Label -->
          <div>
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.create.wizard.drawer.label') }}</label>
            <input
              v-model="edit.label"
              type="text"
              class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
              :placeholder="t('owner.create.wizard.drawer.labelPlaceholder')"
              :data-testid="`bank-account-label-${edit.id}`"
            />
          </div>

          <!-- Primary checkbox -->
          <div class="md:col-span-2">
            <label class="flex items-center gap-2 text-sm text-gray-700">
              <input
                v-model="edit.isPrimary"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              {{ t('owner.create.wizard.drawer.preferred') }}
            </label>
          </div>
        </div>

        <p v-if="edit.error" class="text-sm text-red-600">{{ edit.error }}</p>

        <!-- Save action — visible only when row is dirty -->
        <div v-if="isEditDirty(idx)" class="flex justify-end gap-2">
          <button
            type="button"
            class="px-3 py-1.5 text-sm border border-gray-300 rounded-md text-gray-700 bg-white hover:bg-gray-50"
            :disabled="edit.isSaving"
            @click="resetEdit(idx)"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="px-3 py-1.5 text-sm rounded-md text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50"
            :disabled="edit.isSaving"
            :data-testid="`bank-account-save-${edit.id}`"
            @click="saveEdit(idx)"
          >
            {{ edit.isSaving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Sensitive-data warning banner (same style as identity docs) -->
    <div
      v-if="accounts.length > 0"
      class="rounded-md bg-amber-50 border border-amber-200 p-3"
    >
      <p class="text-xs text-amber-700">
        ⚠️ {{ t('owner.bankAccounts.sensitiveWarning') }}
      </p>
    </div>

    <!-- Adding an account uses the same drawer as the owner wizard. -->
    <OwnerBankAccountDrawer
      :open="drawerOpen"
      :owner-name="ownerName"
      :owner-kind="ownerKind"
      :has-accounts="accounts.length > 0"
      :saving="isSaving"
      :server-error="formError ?? ''"
      @close="closeDrawer"
      @save="saveAccount"
    />
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingLibraryIcon, DevicePhoneMobileIcon, LockClosedIcon } from '@heroicons/vue/24/outline'
import { ownerService } from '@/services/ownerService'
import { bankCatalogApi, type BankCatalogEntry } from '@/services/bankCatalogApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import OwnerBankAccountDrawer from './create/OwnerBankAccountDrawer.vue'
import { payoutAccountBody, type BankAccountDraft, type PayoutMethod } from '../utils/ownerWizard'
import { payoutMethodLabel, payoutMethodOf } from '../utils/payoutAccounts'
import { paymentDestinationApi } from '@/services/paymentDestinationApi'
import AccountHistoryList from '@/features/financial/components/accounts/AccountHistoryList.vue'
import AccountNumberChangedChip from '@/features/financial/components/accounts/AccountNumberChangedChip.vue'
import { useAccountReveal } from '@/features/financial/components/accounts/useAccountReveal'

interface Props {
  ownerId: string
  /** The owner as named in the drawer; the holder of a new account starts as this. */
  ownerName?: string
  ownerKind?: 'person' | 'organization' | 'estate'
}

const props = withDefaults(defineProps<Props>(), { ownerName: '', ownerKind: 'organization' })
const { t } = useI18n()

interface BankAccount {
  id: string
  bankName: string
  accountHolderName: string
  accountNumber: string  // masked when returned by the backend
  bankCode: string
  iban: string
  swift: string
  isPrimary: boolean
  isActive: boolean
  isVerified: boolean
  currency: string
  method: PayoutMethod
  label: string
}

const accounts = ref<BankAccount[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const drawerOpen = ref(false)
const isSaving = ref(false)
const actingId = ref<string | null>(null)
const formError = ref<string | null>(null)

// Bank catalog dropdown — same source as the cheque-payment flow so the
// agency's known banks are consistent across surfaces. The sentinel
// `__other__` lets the operator escape to a free-text bank name.
const banks = ref<BankCatalogEntry[]>([])
const banksLoading = ref(false)

async function loadBanks(): Promise<void> {
  banksLoading.value = true
  try {
    banks.value = await bankCatalogApi.listBanks()
  } catch {
    // Soft-fail: the operator can still type a name via the "Other" escape.
    banks.value = []
  } finally {
    banksLoading.value = false
  }
}

function openDrawer(): void {
  formError.value = null
  drawerOpen.value = true
}

function closeDrawer(): void {
  drawerOpen.value = false
  formError.value = null
}

async function fetchAccounts(): Promise<void> {
  if (!props.ownerId) return
  loading.value = true
  error.value = null
  try {
    // The owner's accounts are payout accounts: the same records give when
    // each number last changed (for the "changed recently" warning).
    const [raw, destinations] = await Promise.all([
      ownerService.getBankAccounts(props.ownerId),
      paymentDestinationApi.listForPayee('owner', props.ownerId),
    ])
    numberChangedAt.value = Object.fromEntries((destinations ?? []).map((d) => [d.id, d.numberChangedAt]))
    // The masked GET endpoint returns *_last4 / *_partial fields instead of
    // raw values. Build human-friendly masked strings here so the inputs
    // can show them as the "current value" reference below each input.
    accounts.value = raw.map((r) => {
      const acctLast4 = (r.account_number_last4 as string) ?? ''
      const ibanLast4 = (r.iban_last4 as string) ?? ''
      const swiftPartial = (r.swift_code_partial as string) ?? ''
      const routingLast4 = (r.routing_number_last4 as string) ?? ''
      return {
        id: (r.id as string) ?? '',
        bankName: (r.bank_name as string) ?? '',
        // Backend uses `account_name` (the legacy field that the create
        // endpoint accepts as `account_holder_name` and stores there).
        accountHolderName: (r.account_name as string) ?? (r.account_holder_name as string) ?? '',
        accountNumber: acctLast4 ? '•••• ' + acctLast4 : '',
        bankCode: routingLast4 ? '•••• ' + routingLast4 : '',
        iban: ibanLast4 ? '•••• ' + ibanLast4 : '',
        swift: swiftPartial ? swiftPartial + '••••' : '',
        isPrimary: Boolean(r.is_primary),
        isActive: Boolean(r.is_active),
        isVerified: Boolean(r.is_verified),
        currency: (r.currency as string) ?? '',
        method: payoutMethodOf(r.account_type),
        label: (r.label as string) ?? '',
      }
    })
    reveal.hideAll() // fresh cards show masked numbers
    rebuildEdits()
  } catch (err) {
    error.value = apiErrorMessage(err, t, 'owner.payout.loadFailed')
  } finally {
    loading.value = false
  }
}

// ─── Per-row editing ─────────────────────────────────────────────────────────

// Editable mirror of each account. The *_Masked fields keep the value the
// backend returned (e.g. "**** 1234") so we can show it below the input as
// reference. The *_New fields hold the operator's replacement (when blank,
// the PATCH leaves the stored value unchanged).
interface EditableBankAccount {
  id: string
  method: PayoutMethod
  label: string
  bankName: string
  bankSelection: string
  accountHolderName: string
  accountNumberMasked: string
  accountNumberNew: string
  bankCodeMasked: string
  bankCodeNew: string
  ibanMasked: string
  ibanNew: string
  swiftMasked: string
  swiftNew: string
  isPrimary: boolean
  isSaving: boolean
  error: string | null
}

const edits = ref<EditableBankAccount[]>([])
const snapshots = ref<EditableBankAccount[]>([])

// Full numbers, per account. "Show" reads them through the payout account's
// recorded read (an entry in its history) and puts them in the card's
// placeholders; "Hide" or leaving the page masks them again.
const reveal = useAccountReveal()
/** The account whose history is open. */
const historyFor = ref<string | null>(null)
/** When each account's number last changed after it was added. */
const numberChangedAt = ref<Record<string, string | null>>({})

async function toggleReveal(id: string): Promise<void> {
  await reveal.toggle(id)
  const idx = accounts.value.findIndex((a) => a.id === id)
  if (idx < 0) return
  const full = reveal.revealed[id]
  const e = edits.value[idx]
  const masked = makeEdit(accounts.value[idx])
  if (!e) return
  e.accountNumberMasked = full ? String(full.account_number || full.phone || '') || masked.accountNumberMasked : masked.accountNumberMasked
  e.bankCodeMasked = full ? String(full.routing_number || '') || masked.bankCodeMasked : masked.bankCodeMasked
  e.ibanMasked = full ? String(full.iban || '') || masked.ibanMasked : masked.ibanMasked
  e.swiftMasked = full ? String(full.swift_code || '') || masked.swiftMasked : masked.swiftMasked
}

function makeEdit(acc: BankAccount): EditableBankAccount {
  // If the bankName matches a known catalog short_name, preselect it in the
  // dropdown; otherwise default to "Other" so the operator can keep typing.
  const known = banks.value.find((b) => b.short_name === acc.bankName)
  return {
    id: acc.id,
    method: acc.method,
    label: acc.label,
    bankName: acc.bankName,
    bankSelection: known ? acc.bankName : (acc.bankName ? '__other__' : ''),
    accountHolderName: acc.accountHolderName,
    accountNumberMasked: acc.accountNumber,
    accountNumberNew: '',
    bankCodeMasked: acc.bankCode,
    bankCodeNew: '',
    ibanMasked: acc.iban,
    ibanNew: '',
    swiftMasked: acc.swift,
    swiftNew: '',
    isPrimary: acc.isPrimary,
    isSaving: false,
    error: null,
  }
}

function rebuildEdits(): void {
  edits.value = accounts.value.map(makeEdit)
  snapshots.value = edits.value.map((e) => ({ ...e }))
}

function isEditDirty(idx: number): boolean {
  const e = edits.value[idx]
  const s = snapshots.value[idx]
  if (!e || !s) return false
  return (
    e.bankName !== s.bankName ||
    e.accountHolderName !== s.accountHolderName ||
    e.label !== s.label ||
    e.isPrimary !== s.isPrimary ||
    e.accountNumberNew.trim() !== '' ||
    e.bankCodeNew.trim() !== '' ||
    e.ibanNew.trim() !== '' ||
    e.swiftNew.trim() !== ''
  )
}

function onEditBankSelectionChange(idx: number): void {
  const e = edits.value[idx]
  if (!e) return
  if (e.bankSelection === '__other__') {
    // Switching to "Other" wipes the auto-filled bank name + SWIFT so the
    // operator types fresh values.
    e.bankName = ''
    e.swiftNew = ''
    return
  }
  const picked = banks.value.find((b) => b.short_name === e.bankSelection)
  if (picked) {
    e.bankName = picked.short_name
    if (picked.swift_code) {
      e.swiftNew = picked.swift_code
    }
  }
}

function resetEdit(idx: number): void {
  const acc = accounts.value[idx]
  if (acc) {
    edits.value[idx] = makeEdit(acc)
    snapshots.value[idx] = { ...edits.value[idx] }
  }
}

async function saveEdit(idx: number): Promise<void> {
  const e = edits.value[idx]
  const s = snapshots.value[idx]
  if (!e || !s || e.isSaving) return
  e.isSaving = true
  e.error = null
  const patch: Record<string, string | boolean> = {}
  if (e.bankName !== s.bankName) patch.bankName = e.bankName.trim()
  if (e.accountHolderName !== s.accountHolderName) patch.accountHolderName = e.accountHolderName.trim()
  if (e.label !== s.label) patch.label = e.label.trim()
  if (e.isPrimary !== s.isPrimary) patch.isPrimary = e.isPrimary
  if (e.accountNumberNew.trim() !== '') patch.accountNumber = e.accountNumberNew.trim()
  if (e.bankCodeNew.trim() !== '') patch.bankCode = e.bankCodeNew.trim()
  if (e.ibanNew.trim() !== '') patch.iban = e.ibanNew.trim()
  if (e.swiftNew.trim() !== '') patch.swift = e.swiftNew.trim()
  try {
    await ownerService.updateBankAccount(props.ownerId, e.id, patch)
    await fetchAccounts()
  } catch (err) {
    e.error = apiErrorMessage(err, t, 'owner.payout.saveFailed')
  } finally {
    e.isSaving = false
  }
}

async function saveAccount(account: BankAccountDraft): Promise<void> {
  if (isSaving.value) return
  isSaving.value = true
  formError.value = null
  try {
    await ownerService.createBankAccount(props.ownerId, payoutAccountBody(account))
    drawerOpen.value = false
    await fetchAccounts()
  } catch (err) {
    formError.value = apiErrorMessage(err, t, 'owner.payout.saveFailed')
  } finally {
    isSaving.value = false
  }
}

/** The card's title: the bank or provider, with the label when one is set. */
function headline(edit: EditableBankAccount): string {
  const name = edit.bankName || payoutMethodLabel(edit.method, t)
  return edit.label ? `${name} · ${edit.label}` : name
}

async function confirmDelete(acc: { id: string; bankName: string }): Promise<void> {
  if (!(await confirmDialog({ message: t('owner.bankAccounts.confirmDelete', { bank: acc.bankName }), tone: 'danger' }))) return
  actingId.value = acc.id
  try {
    await ownerService.deleteBankAccount(props.ownerId, acc.id)
    await fetchAccounts()
  } catch (err) {
    error.value = apiErrorMessage(err, t, 'owner.payout.deleteFailed')
  } finally {
    actingId.value = null
  }
}

watch(() => props.ownerId, () => {
  if (props.ownerId) void fetchAccounts()
})

onMounted(() => {
  void loadBanks()
  if (props.ownerId) void fetchAccounts()
})
</script>
