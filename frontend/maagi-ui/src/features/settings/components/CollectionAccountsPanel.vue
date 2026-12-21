<template>
  <div data-testid="collection-accounts-panel" class="bg-white border border-gray-200 rounded-2xl shadow-sm">
    <div class="px-5 py-4 border-b border-gray-100 flex items-center gap-3">
      <span class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7" aria-hidden="true">
          <path d="M3 10l9-6 9 6M5 10v9h14v-9M9 19v-5h6v5" />
        </svg>
      </span>
      <div class="min-w-0">
        <h3 class="text-[15px] font-semibold text-gray-900">{{ t('configuration.collectionAccounts.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('configuration.collectionAccounts.subtitle') }}</p>
      </div>
      <button
        v-if="canEdit && !editor"
        type="button"
        data-testid="collection-add"
        class="ml-auto inline-flex items-center gap-1 rounded-lg bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700 flex-shrink-0"
        @click="startAdd"
      >
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
        {{ t('configuration.collectionAccounts.add') }}
      </button>
    </div>

    <p v-if="loading" class="py-10 text-center text-sm italic text-gray-500">{{ t('configuration.collectionAccounts.loading') }}</p>
    <p v-else-if="loadError" class="py-10 text-center text-sm text-red-600" role="alert">{{ loadError }}</p>

    <template v-else>
      <p v-if="!canEdit" class="mx-5 mt-4 rounded-md bg-amber-50 px-3 py-2 text-sm text-amber-800">
        {{ t('configuration.collectionAccounts.adminOnly') }}
      </p>

      <!-- Accounts -->
      <ul v-if="accounts.length" class="divide-y divide-gray-100 px-2 py-1">
        <li v-for="a in accounts" :key="a.id" class="px-3 py-3" :data-testid="`collection-account-${a.id}`">
          <div class="flex items-start gap-3">
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-gray-900">{{ a.displayLabel }}</span>
                <span class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[11px] font-medium text-gray-600">
                  {{ t(`configuration.collectionAccounts.kinds.${a.destinationKind}`) }}
                </span>
                <span v-if="a.isPrimary" class="rounded-md bg-blue-50 px-1.5 py-0.5 text-[11px] font-medium text-blue-700">
                  {{ t('configuration.collectionAccounts.default') }}
                </span>
                <span v-if="a.showOnDocuments" class="rounded-md bg-emerald-50 px-1.5 py-0.5 text-[11px] font-medium text-emerald-700">
                  {{ t('configuration.collectionAccounts.onDocuments') }}
                </span>
              </div>
              <p class="mt-0.5 text-xs text-gray-500 break-words tabular-nums" :data-testid="`collection-summary-${a.id}`">
                {{ summary(a) }}
              </p>
              <p v-if="reveal.failedId.value === a.id" class="mt-0.5 text-xs text-red-700" role="alert">{{ t('paymentAccounts.reveal.failed') }}</p>
              <AccountNumberChangedChip class="mt-1.5" :account-id="a.id" :number-changed-at="a.numberChangedAt" :title="a.displayLabel" />
            </div>

            <div class="flex shrink-0 items-center gap-0.5">
              <template v-if="confirmingRemove === a.id">
                <span class="mr-1 text-xs text-gray-600">{{ t('configuration.collectionAccounts.confirmRemoveQuestion') }}</span>
                <button
                  type="button" :class="iconButton + ' text-red-600 hover:bg-red-50'" :disabled="saving"
                  :aria-label="t('configuration.collectionAccounts.confirmRemove')" :title="t('configuration.collectionAccounts.confirmRemove')"
                  :data-testid="`collection-remove-confirm-${a.id}`" @click="remove(a)"
                >
                  <CheckIcon class="h-4 w-4" aria-hidden="true" />
                </button>
                <button
                  type="button" :class="iconButton" :aria-label="t('configuration.collectionAccounts.cancel')" :title="t('configuration.collectionAccounts.cancel')"
                  @click="confirmingRemove = null"
                >
                  <XMarkIcon class="h-4 w-4" aria-hidden="true" />
                </button>
              </template>
              <template v-else>
                <button
                  v-if="canEdit && hasMaskedValue(a)"
                  type="button" :class="iconButton" :aria-pressed="reveal.isRevealed(a.id)"
                  :disabled="reveal.revealing.value === a.id"
                  :aria-label="reveal.isRevealed(a.id) ? t('configuration.collectionAccounts.hideNumbers') : t('configuration.collectionAccounts.showNumbers')"
                  :title="reveal.isRevealed(a.id) ? t('configuration.collectionAccounts.hideNumbers') : t('paymentAccounts.reveal.notice')"
                  :data-testid="`collection-reveal-${a.id}`" @click="reveal.toggle(a.id)"
                >
                  <EyeSlashIcon v-if="reveal.isRevealed(a.id)" class="h-4 w-4" aria-hidden="true" />
                  <EyeIcon v-else class="h-4 w-4" aria-hidden="true" />
                </button>
                <button
                  type="button" :class="[iconButton, openHistory === a.id ? 'bg-gray-100 text-gray-900' : '']"
                  :aria-expanded="openHistory === a.id"
                  :aria-label="t('paymentAccounts.history.show')" :title="t('paymentAccounts.history.show')"
                  :data-testid="`collection-history-toggle-${a.id}`"
                  @click="openHistory = openHistory === a.id ? null : a.id"
                >
                  <ClockIcon class="h-4 w-4" aria-hidden="true" />
                </button>
                <button
                  type="button" :class="[iconButton, openPayments === a.id ? 'bg-gray-100 text-gray-900' : '']"
                  :aria-expanded="openPayments === a.id"
                  :aria-label="t('configuration.collectionAccounts.payments.show')" :title="t('configuration.collectionAccounts.payments.show')"
                  :data-testid="`collection-payments-toggle-${a.id}`"
                  @click="openPayments = openPayments === a.id ? null : a.id"
                >
                  <QueueListIcon class="h-4 w-4" aria-hidden="true" />
                </button>
                <template v-if="canEdit && !editor">
                  <button
                    type="button" :class="iconButton + ' hover:text-blue-700'"
                    :aria-label="t('configuration.collectionAccounts.edit')" :title="t('configuration.collectionAccounts.edit')"
                    :data-testid="`collection-edit-${a.id}`" @click="startEdit(a)"
                  >
                    <PencilSquareIcon class="h-4 w-4" aria-hidden="true" />
                  </button>
                  <button
                    type="button" :class="iconButton + ' hover:text-red-600'"
                    :aria-label="t('configuration.collectionAccounts.remove')" :title="t('configuration.collectionAccounts.remove')"
                    :data-testid="`collection-remove-${a.id}`" @click="confirmingRemove = a.id"
                  >
                    <TrashIcon class="h-4 w-4" aria-hidden="true" />
                  </button>
                </template>
              </template>
            </div>
          </div>
          <CollectionAccountPayments v-if="openPayments === a.id" :account-id="a.id" />
          <div v-if="openHistory === a.id" class="mt-3 rounded-lg bg-gray-50 p-3" :data-testid="`collection-history-${a.id}`">
            <h4 class="mb-2 text-xs font-semibold uppercase tracking-wide text-gray-500">{{ t('paymentAccounts.history.title') }}</h4>
            <AccountHistoryList :account-id="a.id" />
          </div>
        </li>
      </ul>
      <p v-else-if="!editor" class="px-5 py-8 text-center text-sm text-gray-500" data-testid="collection-empty">
        {{ t('configuration.collectionAccounts.empty') }}
      </p>

      <!-- Add / edit -->
      <form v-if="editor" class="space-y-4 border-t border-gray-100 px-5 py-4" data-testid="collection-editor" @submit.prevent="save">
        <div v-if="!editor.id" class="inline-flex rounded-lg border border-gray-200 p-0.5" role="radiogroup" :aria-label="t('configuration.collectionAccounts.kind')">
          <button
            v-for="k in kinds"
            :key="k"
            type="button"
            role="radio"
            :aria-checked="editor.kind === k"
            class="rounded-md px-3 py-1.5 text-sm font-medium"
            :class="editor.kind === k ? 'bg-primary-50 text-primary-700' : 'text-gray-600 hover:bg-gray-50'"
            @click="switchKind(k)"
          >
            {{ t(`configuration.collectionAccounts.kinds.${k}`) }}
          </button>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label for="collection-label" class="mb-1 block text-sm font-medium text-gray-700">
              {{ t('configuration.collectionAccounts.label') }}<span class="text-red-500"> *</span>
            </label>
            <input id="collection-label" v-model="editor.label" type="text" class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500" :placeholder="t(`configuration.collectionAccounts.labelPlaceholder.${editor.kind}`)" />
            <p v-if="errors.label" class="mt-1 text-xs text-red-600">{{ t(`country_forms.errors.${errors.label}`) }}</p>
          </div>

          <div v-if="editor.kind === 'bank_transfer'">
            <label for="collection-bank" class="mb-1 block text-sm font-medium text-gray-700">
              {{ t('configuration.collectionAccounts.bank') }}<span class="text-red-500"> *</span>
            </label>
            <select id="collection-bank" v-model="editor.bankId" class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500">
              <option value="">{{ t('country_forms.choose') }}</option>
              <option v-for="b in banks" :key="b.id" :value="b.id">{{ b.short_name }} — {{ b.full_name }}</option>
            </select>
            <p v-if="errors.bank_name" class="mt-1 text-xs text-red-600">{{ t(`country_forms.errors.${errors.bank_name}`) }}</p>
          </div>

          <template v-else>
            <div>
              <label for="collection-provider" class="mb-1 block text-sm font-medium text-gray-700">
                {{ t('configuration.collectionAccounts.provider') }}<span class="text-red-500"> *</span>
              </label>
              <select id="collection-provider" v-model="editor.details.provider" class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500">
                <option value="">{{ t('country_forms.choose') }}</option>
                <option v-for="p in providers" :key="p.code" :value="p.code">{{ p.label }}</option>
              </select>
              <p v-if="errors.provider" class="mt-1 text-xs text-red-600">{{ t(`country_forms.errors.${errors.provider}`) }}</p>
            </div>
            <div>
              <label for="collection-phone" class="mb-1 block text-sm font-medium text-gray-700">
                {{ t('configuration.collectionAccounts.phone') }}<span class="text-red-500"> *</span>
              </label>
              <input id="collection-phone" v-model="editor.details.phone" type="tel" class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500" aria-describedby="collection-phone-hint" />
              <p v-if="errors.phone" class="mt-1 text-xs text-red-600">{{ t(`country_forms.errors.${errors.phone}`) }}</p>
              <p v-else-if="phoneHintKey" id="collection-phone-hint" class="mt-1 text-xs text-gray-500">{{ t(phoneHintKey) }}</p>
            </div>
            <div>
              <label for="collection-account-name" class="mb-1 block text-sm font-medium text-gray-700">
                {{ t('country_forms.bank.account_holder') }}<span class="text-red-500"> *</span>
              </label>
              <input id="collection-account-name" v-model="editor.details.account_name" type="text" class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500" />
              <p v-if="errors.account_name" class="mt-1 text-xs text-red-600">{{ t(`country_forms.errors.${errors.account_name}`) }}</p>
            </div>
          </template>
        </div>

        <CountryFormFields
          v-if="editor.kind === 'bank_transfer'"
          v-model="editor.details"
          :schema="bankSchema"
          :errors="errors"
          id-prefix="collection-bank"
        />

        <div class="flex flex-col gap-2">
          <label class="inline-flex items-center gap-2 text-sm text-gray-700">
            <input v-model="editor.isPrimary" type="checkbox" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500" />
            {{ t(`configuration.collectionAccounts.makeDefault.${editor.kind}`) }}
          </label>
          <label class="inline-flex items-center gap-2 text-sm text-gray-700">
            <input v-model="editor.showOnDocuments" type="checkbox" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500" />
            {{ t('configuration.collectionAccounts.showOnDocuments') }}
          </label>
        </div>

        <p v-if="saveError" class="text-sm text-red-600" role="alert">{{ saveError }}</p>

        <div class="flex justify-end gap-3">
          <button type="button" class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" data-testid="collection-cancel" @click="closeEditor">
            {{ t('configuration.collectionAccounts.cancel') }}
          </button>
          <button type="submit" class="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50" :disabled="saving" data-testid="collection-save">
            {{ saving ? t('configuration.collectionAccounts.saving') : t('configuration.collectionAccounts.save') }}
          </button>
        </div>
      </form>
    </template>
  </div>
</template>

<script setup lang="ts">
/**
 * The agency's collection accounts: the bank accounts and Mobile Money numbers
 * renters pay into (party accounts with holder "agency", purpose "collection").
 * Those marked "show on documents" print on contracts, rent notices and
 * receipts. Only agency administrators can change them; the API enforces it.
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { paymentDestinationApi, type DestinationKind, type PaymentDestination } from '@/services/paymentDestinationApi'
import { bankCatalogApi, type BankCatalogEntry } from '@/services/bankCatalogApi'
import { paymentMethodCatalogApi } from '@/services/paymentMethodCatalogApi'
import { customizationsApi, type UISchema } from '@/services/customizationsApi'
import { tenantApi } from '@/services/tenantApi'
import { useAuthStore } from '@/stores/auth'
import { hasAgencyAdminRole } from '@/utils/agencyAdmin'
import CountryFormFields from '@/shared/components/CountryFormFields.vue'
import CollectionAccountPayments from './CollectionAccountPayments.vue'
import { CheckIcon, ClockIcon, EyeIcon, EyeSlashIcon, PencilSquareIcon, QueueListIcon, TrashIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import AccountHistoryList from '@/features/financial/components/accounts/AccountHistoryList.vue'
import AccountNumberChangedChip from '@/features/financial/components/accounts/AccountNumberChangedChip.vue'
import { maskTail } from '@/features/financial/components/accounts/accountHistory'
import { useAccountReveal } from '@/features/financial/components/accounts/useAccountReveal'
import { countryFormPayload, validateCountryForm, type CountryFormErrors } from '@/utils/countryForm'

const emit = defineEmits<{ saved: [] }>()
const { t, locale } = useI18n()
const authStore = useAuthStore()

type CollectionKind = Extract<DestinationKind, 'bank_transfer' | 'mobile_money'>
const kinds: CollectionKind[] = ['bank_transfer', 'mobile_money']
const MOBILE_MONEY_CODES = ['orange_money', 'mtn_momo', 'moov_money', 'wave']

interface Editor {
  id: string | null
  kind: CollectionKind
  label: string
  bankId: string
  isPrimary: boolean
  showOnDocuments: boolean
  details: Record<string, unknown>
}

const accounts = ref<PaymentDestination[]>([])
const banks = ref<BankCatalogEntry[]>([])
const providers = ref<Array<{ code: string; label: string }>>([])
const bankSchema = ref<UISchema | null>(null)
/** The country pack's phone format hint (its `phone` form), shown under the number. */
const phoneHintKey = ref('')
const agencyId = ref('')
const agencyName = ref('')
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const saveError = ref('')
const editor = ref<Editor | null>(null)
const errors = ref<CountryFormErrors>({})
const confirmingRemove = ref<string | null>(null)
/** The account whose received payments are shown. */
const openPayments = ref<string | null>(null)
/** The account whose history is open. */
const openHistory = ref<string | null>(null)
/**
 * Numbers come masked for everyone. An admin's "Show" fetches them in full,
 * which the server records in the account's history; they stay shown until
 * "Hide" or leaving the page.
 */
const reveal = useAccountReveal()
/** The account shown in full only because it is being edited: masked again when the form closes. */
const shownForEdit = ref<string | null>(null)

function closeEditor() {
  editor.value = null
  if (shownForEdit.value) reveal.hide(shownForEdit.value)
  shownForEdit.value = null
}
const iconButton = 'inline-flex h-8 w-8 items-center justify-center rounded-md text-gray-500 hover:bg-gray-100 hover:text-gray-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 disabled:opacity-50'

const canEdit = computed(() => hasAgencyAdminRole(authStore.user?.roles))

function sortAccounts(list: PaymentDestination[]) {
  return [...list].sort((a, b) =>
    a.sortOrder - b.sortOrder || Number(b.isPrimary) - Number(a.isPrimary) || a.displayLabel.localeCompare(b.displayLabel))
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const tenant = await tenantApi.getCurrentTenant()
    agencyId.value = tenant.id
    agencyName.value = tenant.company_info?.legal_name || tenant.name
    const [list, bankList, catalog, schema] = await Promise.all([
      paymentDestinationApi.listForPayee('agency', tenant.id),
      bankCatalogApi.listBanks().catch(() => [] as BankCatalogEntry[]),
      paymentMethodCatalogApi.get().catch(() => null),
      customizationsApi.getUISchema('bank_account').catch(() => null),
    ])
    customizationsApi.getUISchema('phone')
      .then((phone) => { phoneHintKey.value = phone?.fields?.find((f) => f.input === 'phone')?.hintKey ?? '' })
      .catch(() => { phoneHintKey.value = '' })
    accounts.value = sortAccounts(list.filter((a) => a.active && a.purposes.includes('collection')))
    banks.value = bankList
    providers.value = (catalog ?? [])
      .filter((m) => m.enabled && MOBILE_MONEY_CODES.includes(m.code))
      .map((m) => ({ code: m.code, label: locale.value.startsWith('fr') ? m.label_fr : m.label_en }))
    bankSchema.value = schema && !schema.empty ? schema : fallbackBankSchema()
  } catch {
    loadError.value = t('configuration.collectionAccounts.loadFailed')
  } finally {
    loading.value = false
  }
}

/** Countries without a bank_account form get the fields every bank account needs. */
function fallbackBankSchema(): UISchema {
  return {
    name: 'bank_account',
    empty: false,
    fields: [
      { key: 'account_name', input: 'text', required: true, labelKey: 'country_forms.bank.account_holder' },
      { key: 'account_number', input: 'text', required: true, labelKey: 'country_forms.bank.account_number' },
      { key: 'iban', input: 'text', required: false, labelKey: 'country_forms.bank.iban' },
      { key: 'swift_code', input: 'text', required: false, labelKey: 'country_forms.bank.swift_code' },
    ],
  }
}

function hasMaskedValue(a: PaymentDestination): boolean {
  const d = a.details as Record<string, string | undefined>
  return !!(d.account_number || d.iban || d.phone)
}

/** One line per account; numbers masked unless revealed. */
function summary(a: PaymentDestination): string {
  const full = reveal.isRevealed(a.id)
  const d = { ...a.details, ...(reveal.revealed[a.id] ?? {}) } as Record<string, string | undefined>
  if (a.destinationKind === 'mobile_money') {
    const provider = providers.value.find((p) => p.code === d.provider)?.label ?? d.provider ?? ''
    return [provider, full ? d.phone : maskTail(d.phone), d.account_name].filter(Boolean).join(' · ')
  }
  const number = full
    ? ([d.bank_code, d.branch_code, d.account_number, d.rib_key].filter(Boolean).join(' ') || d.iban)
    : maskTail(d.account_number || d.iban)
  return [d.bank_name, number, d.account_name].filter(Boolean).join(' · ')
}

function startAdd() {
  confirmingRemove.value = null
  errors.value = {}
  saveError.value = ''
  editor.value = {
    id: null,
    kind: 'bank_transfer',
    label: '',
    bankId: '',
    isPrimary: !hasDefault('bank_transfer'),
    showOnDocuments: true,
    details: { account_name: agencyName.value },
  }
}

/** Each type (bank, Mobile Money) has its own default account. */
function hasDefault(kind: CollectionKind): boolean {
  return accounts.value.some((a) => a.destinationKind === kind && a.isPrimary)
}

function switchKind(kind: CollectionKind) {
  if (!editor.value) return
  editor.value.kind = kind
  editor.value.isPrimary = !hasDefault(kind)
  errors.value = {}
}

/**
 * Editing needs the numbers in full: the form loads them through the recorded
 * read (a "Full number shown" entry in the history). Without them the form
 * does not open.
 */
async function startEdit(a: PaymentDestination) {
  confirmingRemove.value = null
  errors.value = {}
  saveError.value = ''
  const wasShown = reveal.isRevealed(a.id)
  if (!wasShown && !(await reveal.show(a.id))) return
  shownForEdit.value = wasShown ? null : a.id
  editor.value = {
    id: a.id,
    kind: a.destinationKind === 'mobile_money' ? 'mobile_money' : 'bank_transfer',
    label: a.displayLabel,
    bankId: a.bankId ?? '',
    isPrimary: a.isPrimary,
    showOnDocuments: a.showOnDocuments,
    details: { ...a.details, ...(reveal.revealed[a.id] ?? {}) },
  }
}

/** Client-side checks; the API has the final say. */
function validate(e: Editor): CountryFormErrors {
  const out: CountryFormErrors = {}
  if (!e.label.trim()) out.label = 'required'
  if (e.kind === 'bank_transfer') {
    if (!e.bankId) out.bank_name = 'required'
    Object.assign(out, validateCountryForm(bankSchema.value, e.details))
  } else {
    for (const key of ['provider', 'phone', 'account_name']) {
      if (!String(e.details[key] ?? '').trim()) out[key] = 'required'
    }
  }
  return out
}

function detailsPayload(e: Editor): Record<string, unknown> {
  if (e.kind === 'mobile_money') {
    return {
      provider: String(e.details.provider ?? '').trim(),
      phone: String(e.details.phone ?? '').trim(),
      account_name: String(e.details.account_name ?? '').trim(),
    }
  }
  const bank = banks.value.find((b) => b.id === e.bankId)
  return { ...countryFormPayload(bankSchema.value, e.details), bank_name: bank?.short_name ?? '' }
}

async function save() {
  const e = editor.value
  if (!e) return
  errors.value = validate(e)
  if (Object.keys(errors.value).length) return
  saving.value = true
  saveError.value = ''
  try {
    const details = detailsPayload(e)
    if (e.id) {
      await paymentDestinationApi.update(e.id, {
        displayLabel: e.label.trim(),
        isPrimary: e.isPrimary,
        details,
        bankId: e.kind === 'bank_transfer' ? e.bankId : null,
        showOnDocuments: e.showOnDocuments,
      })
    } else {
      await paymentDestinationApi.create({
        payeeType: 'agency',
        payeeId: agencyId.value,
        payeeName: agencyName.value,
        destinationKind: e.kind,
        displayLabel: e.label.trim(),
        isPrimary: e.isPrimary,
        details,
        purposes: ['collection'],
        bankId: e.kind === 'bank_transfer' ? e.bankId : null,
        showOnDocuments: e.showOnDocuments,
        sortOrder: accounts.value.length,
      })
    }
    closeEditor()
    await load()
    emit('saved')
  } catch (err: any) {
    const code = err?.code
    saveError.value = code === 'PAYMENT_DESTINATION_DUPLICATE'
      ? t('configuration.collectionAccounts.duplicate')
      : code === 'AGENCY_ADMIN_REQUIRED'
        ? t('configuration.collectionAccounts.adminOnly')
        : t('configuration.collectionAccounts.saveFailed')
  } finally {
    saving.value = false
  }
}

async function remove(a: PaymentDestination) {
  saving.value = true
  try {
    await paymentDestinationApi.softDelete(a.id)
    confirmingRemove.value = null
    await load()
    emit('saved')
  } catch {
    loadError.value = t('configuration.collectionAccounts.saveFailed')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
