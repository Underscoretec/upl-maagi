<template>
  <section class="space-y-4" data-testid="vendor-payment-accounts">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h3 class="text-sm font-semibold text-gray-900">{{ t('vendors.paymentAccounts.title') }}</h3>
        <p class="text-xs text-gray-500">{{ t('vendors.paymentAccounts.hint') }}</p>
      </div>
      <button v-if="!adding" type="button" class="btn-primary px-3 py-1.5 text-sm" data-testid="vendor-account-add" @click="startAdd">
        {{ t('vendors.paymentAccounts.add') }}
      </button>
    </div>

    <p v-if="loading" class="py-6 text-center text-sm text-gray-500">{{ t('vendors.paymentAccounts.loading') }}</p>
    <p v-else-if="loadError" class="text-sm text-red-700" role="alert">{{ t('vendors.paymentAccounts.loadFailed') }}</p>
    <p v-else-if="accounts.length === 0 && !adding" class="rounded-md border border-dashed border-gray-300 px-4 py-6 text-center text-sm text-gray-500" data-testid="vendor-accounts-empty">
      {{ t('vendors.paymentAccounts.empty') }}
    </p>
    <ul v-else-if="accounts.length" class="divide-y divide-gray-100 overflow-hidden rounded-md border border-gray-200">
      <li v-for="acc in accounts" :key="acc.id" class="px-3 py-2.5" :data-testid="`vendor-account-${acc.id}`">
        <div class="flex items-center gap-3">
          <component :is="acc.destinationKind === 'mobile_money' ? DevicePhoneMobileIcon : BuildingLibraryIcon" class="h-5 w-5 flex-none text-gray-500" aria-hidden="true" />
          <span class="min-w-0 flex-1">
            <span class="block truncate text-sm font-medium text-gray-900">{{ acc.displayLabel }}</span>
            <span class="block text-xs text-gray-500">
              {{ t(`disbursement.destinationKind.${acc.destinationKind}`) }}
              <template v-if="numberText(acc)"> · <span class="tabular-nums" :data-testid="`vendor-account-number-${acc.id}`">{{ numberText(acc) }}</span></template>
            </span>
          </span>
          <button
            v-if="accountNumberTail(acc)"
            type="button"
            class="text-xs font-medium text-primary-700 hover:underline"
            :disabled="reveal.revealing.value === acc.id"
            :aria-label="t(reveal.isRevealed(acc.id) ? 'paymentAccounts.reveal.hideAria' : 'paymentAccounts.reveal.showAria', { label: acc.displayLabel })"
            :data-testid="`vendor-account-reveal-${acc.id}`"
            @click="reveal.toggle(acc.id)"
          >
            {{ reveal.revealing.value === acc.id ? t('paymentAccounts.reveal.loading') : t(reveal.isRevealed(acc.id) ? 'paymentAccounts.reveal.hide' : 'paymentAccounts.reveal.show') }}
          </button>
          <button
            type="button"
            class="text-xs font-medium text-gray-600 hover:underline"
            :aria-expanded="historyFor === acc.id"
            :data-testid="`vendor-account-history-${acc.id}`"
            @click="historyFor = historyFor === acc.id ? null : acc.id"
          >
            {{ t(historyFor === acc.id ? 'paymentAccounts.history.hide' : 'paymentAccounts.history.show') }}
          </button>
          <span v-if="acc.isPrimary" class="rounded-full border border-gray-200 px-2 text-xs text-gray-600">{{ t('disbursement.destinations.primary') }}</span>
          <button v-else type="button" class="text-xs font-medium text-primary-700 hover:underline" :disabled="busy" :data-testid="`vendor-account-primary-${acc.id}`" @click="makePrimary(acc)">
            {{ t('vendors.paymentAccounts.makePrimary') }}
          </button>
          <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-red-600" :disabled="busy" :aria-label="t('vendors.paymentAccounts.remove')" :data-testid="`vendor-account-remove-${acc.id}`" @click="remove(acc)">
            <TrashIcon class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
        <p v-if="reveal.failedId.value === acc.id" class="mt-1 pl-8 text-xs text-red-700" role="alert">{{ t('paymentAccounts.reveal.failed') }}</p>
        <AccountNumberChangedChip class="ml-8 mt-1.5" :account-id="acc.id" :number-changed-at="acc.numberChangedAt" :title="acc.displayLabel" />
        <div v-if="historyFor === acc.id" class="ml-8 mt-2 rounded-md bg-gray-50 p-3">
          <AccountHistoryList :account-id="acc.id" />
        </div>
      </li>
    </ul>

    <div v-if="adding" class="rounded-md border border-gray-200 p-4" data-testid="vendor-account-form">
      <DestinationKindForm v-model="draft" v-model:valid="draftValid" :default-payee-name="vendorName" />
      <p v-if="saveError" class="mt-3 text-sm text-red-600" role="alert">{{ saveError }}</p>
      <div class="mt-3 flex justify-end gap-2">
        <button type="button" class="btn-secondary px-3 py-1.5 text-sm" @click="adding = false">{{ t('common.cancel') }}</button>
        <button type="button" class="btn-primary px-3 py-1.5 text-sm" :disabled="busy || !draftValid" data-testid="vendor-account-save" @click="save">
          {{ t('vendors.paymentAccounts.save') }}
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
/**
 * A vendor's payment accounts (bank or mobile money): the accounts a vendor payment is paid into.
 * Stored with every other payee's accounts; the primary one is chosen by default when paying.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingLibraryIcon, DevicePhoneMobileIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { paymentDestinationApi, type PaymentDestination } from '@/services/paymentDestinationApi'
import DestinationKindForm from '@/features/financial/components/disbursements/DestinationKindForm.vue'
import { defaultDestinationForm, type DestinationFormValue } from '@/features/financial/components/disbursements/destinationKind'
import { confirmDialog } from '@/composables/useConfirmDialog'
import AccountHistoryList from '@/features/financial/components/accounts/AccountHistoryList.vue'
import AccountNumberChangedChip from '@/features/financial/components/accounts/AccountNumberChangedChip.vue'
import { accountNumberTail } from '@/features/financial/components/accounts/accountHistory'
import { useAccountReveal } from '@/features/financial/components/accounts/useAccountReveal'
import { useToast } from '@/composables/useToast'

const props = defineProps<{ vendorId: string; vendorName: string }>()
const { t, te } = useI18n()
const notify = useToast()

const list = ref<PaymentDestination[]>([])
const accounts = computed(() => [...list.value].sort((a, b) => Number(b.isPrimary) - Number(a.isPrimary)))
const loading = ref(false)
const loadError = ref(false)
const busy = ref(false)
const adding = ref(false)
const draft = ref<DestinationFormValue>(defaultDestinationForm())
const draftValid = ref(false)
const saveError = ref('')
/** The account whose history is open. */
const historyFor = ref<string | null>(null)
/** Numbers are masked; "Show" fetches them in full (recorded in the account's history). */
const reveal = useAccountReveal()

function numberText(acc: PaymentDestination): string {
  const full = reveal.revealed[acc.id]
  if (full) return String(full.account_number || full.iban || full.phone || '')
  return accountNumberTail(acc)
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    list.value = (await paymentDestinationApi.listForPayee('vendor', props.vendorId)) ?? []
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

function startAdd(): void {
  draft.value = { ...defaultDestinationForm(props.vendorName), isPrimary: list.value.length === 0 }
  saveError.value = ''
  adding.value = true
}

function errorText(err: unknown): string {
  const code = String((err as { code?: string })?.code ?? '').toLowerCase()
  const key = `disbursement.destinations.errors.${code}`
  return code && te(key) ? t(key) : t('disbursement.destinations.saveFailed')
}

async function save(): Promise<void> {
  busy.value = true
  saveError.value = ''
  try {
    await paymentDestinationApi.create({
      payeeType: 'vendor',
      payeeId: props.vendorId,
      payeeName: props.vendorName,
      destinationKind: draft.value.destinationKind,
      displayLabel: draft.value.displayLabel.trim(),
      isPrimary: draft.value.isPrimary,
      details: draft.value.details,
    })
    adding.value = false
    notify.success(t('vendors.paymentAccounts.saved'))
    await load()
  } catch (err) {
    saveError.value = errorText(err)
  } finally {
    busy.value = false
  }
}

async function makePrimary(acc: PaymentDestination): Promise<void> {
  busy.value = true
  try {
    await paymentDestinationApi.update(acc.id, { isPrimary: true })
    await load()
  } catch (err) {
    notify.error(errorText(err))
  } finally {
    busy.value = false
  }
}

async function remove(acc: PaymentDestination): Promise<void> {
  const ok = await confirmDialog({
    title: t('vendors.paymentAccounts.removeTitle'),
    message: t('vendors.paymentAccounts.removeConfirm', { label: acc.displayLabel }),
    confirmLabel: t('vendors.paymentAccounts.remove'),
    tone: 'danger',
  })
  if (!ok) return
  busy.value = true
  try {
    await paymentDestinationApi.softDelete(acc.id)
    await load()
  } catch (err) {
    notify.error(errorText(err))
  } finally {
    busy.value = false
  }
}

watch(() => props.vendorId, () => { void load() })
onMounted(load)
</script>
