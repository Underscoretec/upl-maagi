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
      <!-- Reveal / hide unmasked values. The backend enforces elevated-role
           permission (403 on denial) AND writes an audit log entry for
           every call. We don't gate the BUTTON's visibility on role —
           operators with insufficient permission see a friendly error
           after click, which keeps the FE role-aware logic small. -->
      <button
        v-if="accounts.length > 0"
        type="button"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 border border-amber-300 text-sm font-medium rounded-md text-amber-700 bg-white hover:bg-amber-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-amber-500"
        :disabled="isRevealing"
        data-testid="reveal-bank-accounts-btn"
        @click="toggleReveal"
      >
        <LockClosedIcon v-if="!isRevealed" class="h-4 w-4" />
        <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
        </svg>
        {{ isRevealing ? t('common.loading') :
           isRevealed ? t('owner.bankAccounts.hideFullValues') : t('owner.bankAccounts.revealFullValues') }}
      </button>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        data-testid="add-bank-account-btn"
        @click="openAddForm"
      >
        <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ t('owner.bankAccounts.add') }}
      </button>
    </div>

    <!-- Reveal feedback -->
    <p v-if="revealError" class="text-sm text-red-600" data-testid="reveal-bank-accounts-error">
      {{ revealError }}
    </p>
    <p v-else-if="isRevealed" class="text-xs text-amber-700" data-testid="reveal-bank-accounts-notice">
      {{ t('owner.bankAccounts.revealAuditNotice') }}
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
      v-else-if="accounts.length === 0 && !showForm"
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
            <div class="flex-shrink-0 w-8 h-8 rounded-full bg-blue-100 flex items-center justify-center text-sm">
              🏦
            </div>
            <span class="text-sm font-medium text-gray-900">
              {{ edit.bankName || t('owner.bankAccounts.newAccount') }}
            </span>
            <span v-if="edit.isPrimary" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-yellow-100 text-yellow-700">
              {{ t('owner.bankAccounts.primary') }}
            </span>
          </div>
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

        <!-- Editable fields -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
          <!-- Bank name (dropdown + Other escape) -->
          <div>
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
            <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.accountNumber') }}</label>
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
          <div>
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
          <div>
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
          <div>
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

          <!-- Primary checkbox -->
          <div class="md:col-span-2">
            <label class="flex items-center gap-2 text-sm text-gray-700">
              <input
                v-model="edit.isPrimary"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              {{ t('owner.bankAccounts.fields.markPrimary') }}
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
      v-if="accounts.length > 0 || showForm"
      class="rounded-md bg-amber-50 border border-amber-200 p-3"
    >
      <p class="text-xs text-amber-700">
        ⚠️ {{ t('owner.bankAccounts.sensitiveWarning') }}
      </p>
    </div>

    <!-- Add form -->
    <div v-if="showForm" class="border border-dashed border-gray-300 rounded-md p-4 bg-gray-50">
      <h4 class="text-sm font-medium text-gray-900 mb-3">{{ t('owner.bankAccounts.newAccount') }}</h4>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <div>
          <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.bankName') }} *</label>
          <select
            v-model="bankSelection"
            class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
            data-testid="new-bank-select"
            @change="onBankSelectionChange"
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
            v-if="useOtherBank"
            v-model="form.bankName"
            type="text"
            class="mt-2 block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
            :placeholder="t('payments.cheque.bankOtherPlaceholder')"
            data-testid="new-bank-other"
          />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.accountHolderName') }} *</label>
          <input
            v-model="form.accountHolderName"
            type="text"
            class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
            data-testid="new-account-holder"
          />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.accountNumber') }} *</label>
          <input
            v-model="form.accountNumber"
            type="text"
            class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono"
            data-testid="new-account-number"
          />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.bankCode') }}</label>
          <input
            v-model="form.bankCode"
            type="text"
            class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono"
          />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.iban') }}</label>
          <input
            v-model="form.iban"
            type="text"
            class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono"
          />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-700 mb-1">{{ t('owner.bankAccounts.fields.swift') }}</label>
          <input
            v-model="form.swift"
            type="text"
            class="block w-full text-sm rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 font-mono"
          />
        </div>
        <div class="md:col-span-2">
          <label class="flex items-center gap-2 text-sm text-gray-700">
            <input
              v-model="form.isPrimary"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
            {{ t('owner.bankAccounts.fields.markPrimary') }}
          </label>
        </div>
      </div>
      <p v-if="formError" class="mt-2 text-sm text-red-600">{{ formError }}</p>
      <div class="mt-4 flex justify-end gap-2">
        <button
          type="button"
          class="px-3 py-1.5 text-sm border border-gray-300 rounded-md text-gray-700 bg-white hover:bg-gray-50"
          @click="cancelForm"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          type="button"
          class="px-3 py-1.5 text-sm rounded-md text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50"
          :disabled="isSaving || !formValid"
          data-testid="save-bank-account-btn"
          @click="saveAccount"
        >
          {{ isSaving ? t('common.saving') : t('common.save') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { LockClosedIcon } from '@heroicons/vue/24/outline'
import { ownerService } from '@/services/ownerService'
import { bankCatalogApi, type BankCatalogEntry } from '@/services/bankCatalogApi'

interface Props {
  ownerId: string
}

const props = defineProps<Props>()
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
}

const accounts = ref<BankAccount[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const showForm = ref(false)
const isSaving = ref(false)
const actingId = ref<string | null>(null)
const formError = ref<string | null>(null)

const form = reactive({
  bankName: '',
  accountHolderName: '',
  accountNumber: '',
  bankCode: '',
  iban: '',
  swift: '',
  isPrimary: false,
})

// Bank catalog dropdown — same source as the cheque-payment flow so the
// agency's known banks are consistent across surfaces. The sentinel
// `__other__` lets the operator escape to a free-text bank name.
const banks = ref<BankCatalogEntry[]>([])
const banksLoading = ref(false)
const bankSelection = ref('')
const useOtherBank = computed(() => bankSelection.value === '__other__')

async function loadBanks(): Promise<void> {
  banksLoading.value = true
  try {
    banks.value = await bankCatalogApi.listBanks('CI')
  } catch {
    // Soft-fail: the operator can still type a name via the "Other" escape.
    banks.value = []
  } finally {
    banksLoading.value = false
  }
}

function onBankSelectionChange(): void {
  if (bankSelection.value === '__other__') {
    // Clear out the previously-picked bank's auto-filled values so the
    // operator types fresh data; SWIFT specifically should not carry over.
    form.bankName = ''
    form.swift = ''
    return
  }
  const picked = banks.value.find((b) => b.short_name === bankSelection.value)
  if (picked) {
    form.bankName = picked.short_name
    if (picked.swift_code) {
      form.swift = picked.swift_code
    }
  }
}

const formValid = computed(() =>
  form.bankName.trim() !== '' &&
  form.accountHolderName.trim() !== '' &&
  form.accountNumber.trim() !== '',
)

function resetForm(): void {
  form.bankName = ''
  form.accountHolderName = ''
  form.accountNumber = ''
  form.bankCode = ''
  form.iban = ''
  form.swift = ''
  form.isPrimary = accounts.value.length === 0
  bankSelection.value = ''
  formError.value = null
}

function openAddForm(): void {
  resetForm()
  showForm.value = true
}

function cancelForm(): void {
  showForm.value = false
  formError.value = null
}

async function fetchAccounts(): Promise<void> {
  if (!props.ownerId) return
  loading.value = true
  error.value = null
  try {
    const raw = await ownerService.getBankAccounts(props.ownerId)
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
        accountHolderName: (r.account_name as string) ?? '',
        accountNumber: acctLast4 ? '•••• ' + acctLast4 : '',
        bankCode: routingLast4 ? '•••• ' + routingLast4 : '',
        iban: ibanLast4 ? '•••• ' + ibanLast4 : '',
        swift: swiftPartial ? swiftPartial + '••••' : '',
        isPrimary: Boolean(r.is_primary),
        isActive: Boolean(r.is_active),
        isVerified: Boolean(r.is_verified),
        currency: (r.currency as string) ?? '',
      }
    })
    rebuildEdits()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load bank accounts'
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

// Reveal-sensitive-data toggle. When isRevealed is true the *_Masked fields
// hold unmasked values fetched from the audited /full endpoint (so the
// existing placeholder rendering surfaces the real value as guidance). The
// backend writes one audit log entry per call regardless of grant/deny.
const isRevealed = ref(false)
const isRevealing = ref(false)
const revealError = ref<string | null>(null)

async function toggleReveal(): Promise<void> {
  revealError.value = null
  if (isRevealed.value) {
    // Hide → re-fetch masked. Cheap (single GET).
    isRevealed.value = false
    await fetchAccounts()
    return
  }
  isRevealing.value = true
  try {
    const raw = await ownerService.getBankAccountsFull(props.ownerId)
    // Splice unmasked values into the existing accounts (preserving order).
    const fullByID = new Map(raw.map((r) => [r.id as string, r]))
    accounts.value = accounts.value.map((acc) => {
      const f = fullByID.get(acc.id)
      if (!f) return acc
      return {
        ...acc,
        accountNumber: (f.account_number as string) ?? acc.accountNumber,
        bankCode: (f.bank_code as string) ?? acc.bankCode,
        iban: (f.iban as string) ?? acc.iban,
        swift: (f.swift_code as string) ?? acc.swift,
        accountHolderName: (f.account_holder_name as string) ?? acc.accountHolderName,
      }
    })
    rebuildEdits()
    isRevealed.value = true
  } catch (err) {
    // Backend returns 403 with a domain-error code; the apiClient wraps it.
    const msg = err instanceof Error ? err.message : 'Failed to reveal bank account data'
    revealError.value = msg.toLowerCase().includes('access_denied') ||
                        msg.toLowerCase().includes('insufficient')
      ? t('owner.bankAccounts.revealDenied')
      : msg
  } finally {
    isRevealing.value = false
  }
}

function makeEdit(acc: BankAccount): EditableBankAccount {
  // If the bankName matches a known catalog short_name, preselect it in the
  // dropdown; otherwise default to "Other" so the operator can keep typing.
  const known = banks.value.find((b) => b.short_name === acc.bankName)
  return {
    id: acc.id,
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
  if (e.isPrimary !== s.isPrimary) patch.isPrimary = e.isPrimary
  if (e.accountNumberNew.trim() !== '') patch.accountNumber = e.accountNumberNew.trim()
  if (e.bankCodeNew.trim() !== '') patch.bankCode = e.bankCodeNew.trim()
  if (e.ibanNew.trim() !== '') patch.iban = e.ibanNew.trim()
  if (e.swiftNew.trim() !== '') patch.swift = e.swiftNew.trim()
  try {
    await ownerService.updateBankAccount(props.ownerId, e.id, patch)
    await fetchAccounts()
  } catch (err) {
    e.error = err instanceof Error ? err.message : 'Failed to save bank account'
  } finally {
    e.isSaving = false
  }
}

async function saveAccount(): Promise<void> {
  if (!formValid.value || isSaving.value) return
  isSaving.value = true
  formError.value = null
  try {
    await ownerService.createBankAccount(props.ownerId, {
      bankName: form.bankName.trim(),
      accountHolderName: form.accountHolderName.trim(),
      accountNumber: form.accountNumber.trim(),
      bankCode: form.bankCode.trim() || undefined,
      iban: form.iban.trim() || undefined,
      swift: form.swift.trim() || undefined,
      isPrimary: form.isPrimary,
    })
    showForm.value = false
    await fetchAccounts()
  } catch (err) {
    formError.value = err instanceof Error ? err.message : 'Failed to save bank account'
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(acc: { id: string; bankName: string }): Promise<void> {
  if (!window.confirm(t('owner.bankAccounts.confirmDelete', { bank: acc.bankName }))) return
  actingId.value = acc.id
  try {
    await ownerService.deleteBankAccount(props.ownerId, acc.id)
    await fetchAccounts()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to delete bank account'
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
