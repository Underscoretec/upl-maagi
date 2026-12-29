<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50" data-testid="owner-bank-drawer">
      <div class="absolute inset-0 bg-gray-900/40" aria-hidden="true" @click="emit('close')" />
      <div
        ref="panel"
        role="dialog"
        aria-modal="true"
        :aria-label="t('owner.create.wizard.drawer.title')"
        class="owner-wizard absolute inset-y-0 right-0 flex w-full max-w-md flex-col bg-white shadow-xl"
        @keydown.esc.stop="emit('close')"
      >
        <header class="flex items-center justify-between px-6 pb-2 pt-5">
          <h2 class="text-lg font-semibold text-gray-900">{{ t('owner.create.wizard.drawer.title') }}</h2>
          <button type="button" class="rounded p-1 text-gray-500 hover:bg-gray-100" :aria-label="t('common.close')" @click="emit('close')">
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </button>
        </header>

        <form class="flex-1 space-y-4 overflow-y-auto px-6 py-4" novalidate @submit.prevent="submit">
          <div class="flex items-center gap-3">
            <span class="flex h-11 w-11 flex-none items-center justify-center rounded-lg bg-primary-50 text-primary-700" aria-hidden="true">
              <component :is="ownerKind === 'person' ? UserIcon : BuildingOffice2Icon" class="h-6 w-6" />
            </span>
            <p class="min-w-0 truncate font-semibold text-gray-900" data-testid="bank-drawer-owner-name">{{ ownerName }}</p>
          </div>

          <!-- Payout method -->
          <div>
            <p id="payout-method-label" class="label">{{ t('owner.create.wizard.drawer.method') }}</p>
            <div
              role="radiogroup"
              aria-labelledby="payout-method-label"
              class="grid overflow-hidden rounded-md border border-gray-300 bg-white p-0.5"
              :class="methods.length === 3 ? 'grid-cols-3' : 'grid-cols-2'"
              data-testid="payout-method-switch"
            >
              <button
                v-for="m in methods"
                :key="m"
                type="button"
                role="radio"
                :aria-checked="draft.method === m"
                class="rounded px-3 py-2 text-sm font-medium transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                :class="draft.method === m ? 'bg-primary-600 text-white' : 'text-gray-700 hover:bg-gray-50'"
                :data-testid="`payout-method-${m}`"
                @click="selectMethod(m)"
              >
                {{ t(`owner.payout.method.${m}`) }}
              </button>
            </div>
          </div>

          <div>
            <label for="drawerHolder" class="label">{{ t('owner.create.banking.accountHolder') }} *</label>
            <input id="drawerHolder" ref="firstField" v-model="draft.accountHolderName" type="text" class="input" data-testid="bank-account-holder" />
          </div>

          <!-- Bank transfer -->
          <template v-if="draft.method === 'bank'">
            <div>
              <label for="drawerBank" class="label">{{ t('owner.create.wizard.drawer.bank') }} *</label>
              <SelectMenu
                id="drawerBank"
                v-model="bankSelection"
                :options="bankOptions"
                :placeholder="banksLoading ? t('common.loading') : t('owner.create.wizard.drawer.bankPlaceholder')"
                data-testid="bank-account-bank-select"
                @update:model-value="onBankChange"
              />
              <input
                v-if="bankSelection === '__other__' || (!banksLoading && banks.length === 0)"
                v-model="draft.bankName"
                type="text"
                class="input mt-2"
                :placeholder="t('payments.cheque.bankOtherPlaceholder')"
                data-testid="bank-account-bankName"
              />
            </div>
            <div>
              <label for="drawerNumber" class="label">{{ t('owner.create.wizard.drawer.accountNumber') }} *</label>
              <input id="drawerNumber" v-model="draft.accountNumber" type="text" class="input" autocomplete="off" data-testid="bank-account-number" />
            </div>
          </template>

          <!-- Mobile money -->
          <template v-else-if="draft.method === 'mobile_money'">
            <div>
              <label for="drawerProvider" class="label">{{ t('owner.create.wizard.drawer.provider') }} *</label>
              <SelectMenu
                v-if="mobileProviders.length"
                id="drawerProvider"
                v-model="draft.bankName"
                :options="mobileProviders"
                :placeholder="t('owner.create.wizard.drawer.providerPlaceholder')"
                data-testid="payout-provider-select"
              />
              <input v-else id="drawerProvider" v-model="draft.bankName" type="text" class="input" data-testid="payout-provider-input" />
            </div>
            <div>
              <label for="drawerRecipient" class="label">{{ t('owner.create.wizard.drawer.recipient') }} *</label>
              <PhoneInput id="drawerRecipient" v-model="draft.accountNumber" data-testid="payout-recipient" @update:valid="(v: boolean) => (recipientValid = v)" />
            </div>
          </template>

          <!-- Another method the agency has configured -->
          <template v-else>
            <div>
              <label for="drawerOtherMethod" class="label">{{ t('owner.create.wizard.drawer.otherMethod') }} *</label>
              <SelectMenu
                id="drawerOtherMethod"
                v-model="draft.bankName"
                :options="otherMethods"
                :placeholder="t('owner.create.wizard.drawer.otherPlaceholder')"
                data-testid="payout-other-select"
              />
            </div>
            <div>
              <label for="drawerOtherRef" class="label">{{ t('owner.create.wizard.drawer.otherReference') }} *</label>
              <input id="drawerOtherRef" v-model="draft.accountNumber" type="text" class="input" autocomplete="off" data-testid="payout-other-reference" />
            </div>
          </template>

          <div>
            <label for="drawerLabel" class="label">
              {{ t('owner.create.wizard.drawer.label') }}
              <span class="font-normal text-gray-500">({{ t('common.optional') }})</span>
            </label>
            <input
              id="drawerLabel"
              v-model="draft.label"
              type="text"
              class="input"
              :placeholder="t('owner.create.wizard.drawer.labelPlaceholder')"
              data-testid="bank-account-label"
            />
          </div>

          <label class="flex items-center gap-2 text-sm text-gray-800">
            <input v-model="draft.isPrimary" type="checkbox" class="rounded border-gray-300 text-primary-600 focus:ring-primary-500" data-testid="bank-account-primary" />
            {{ t('owner.create.wizard.drawer.preferred') }}
          </label>

          <p v-if="error || serverError" class="text-sm text-red-600" role="alert" data-testid="bank-account-error">{{ error || serverError }}</p>
        </form>

        <footer class="flex items-center justify-between border-t border-gray-100 px-6 py-4">
          <button type="button" class="btn-outline" @click="emit('close')">{{ t('owner.cancel') }}</button>
          <button type="button" class="btn-primary" :disabled="saving" data-testid="bank-account-save" @click="submit">
            {{ t('owner.create.wizard.drawer.save') }}
          </button>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingOffice2Icon, UserIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { bankCatalogApi, type BankCatalogEntry } from '@/services/bankCatalogApi'
import { usePayoutMethods } from '../../composables/usePayoutMethods'
import { emptyBankAccount, type BankAccountDraft, type PayoutMethod } from '../../utils/ownerWizard'

const props = withDefaults(
  defineProps<{
    open: boolean
    ownerName: string
    /** Picks the owner's icon: a person, or an organisation / estate. */
    ownerKind?: 'person' | 'organization' | 'estate'
    hasAccounts: boolean
    /** An account being saved by the caller (the owner page): the button waits. */
    saving?: boolean
    /** Why the caller could not save the account, in words for the person. */
    serverError?: string
  }>(),
  { ownerKind: 'organization', saving: false, serverError: '' },
)
const emit = defineEmits<{ (e: 'close'): void; (e: 'save', account: BankAccountDraft): void }>()

const { t } = useI18n()
const { mobileProviders, otherMethods } = usePayoutMethods()
const draft = reactive<BankAccountDraft>(emptyBankAccount())
const banks = ref<BankCatalogEntry[]>([])
const banksLoading = ref(false)
const bankSelection = ref('')
const recipientValid = ref(true)
const bankOptions = computed(() => [
  ...banks.value.map((bank) => ({ value: bank.short_name, label: bank.short_name, description: bank.full_name })),
  { value: '__other__', label: t('payments.cheque.bankOther') },
])
// "Other" only when the agency has configured a method of its own.
const methods = computed<PayoutMethod[]>(() => (otherMethods.value.length ? ['bank', 'mobile_money', 'other'] : ['bank', 'mobile_money']))
const error = ref('')
const firstField = ref<HTMLInputElement | null>(null)

onMounted(async () => {
  banksLoading.value = true
  try {
    banks.value = await bankCatalogApi.listBanks()
  } catch {
    banks.value = []
  } finally {
    banksLoading.value = false
  }
})

// A fresh form each time the drawer opens, the holder starting as the owner.
watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) return
    Object.assign(draft, emptyBankAccount(), { accountHolderName: props.ownerName, isPrimary: !props.hasAccounts })
    bankSelection.value = ''
    recipientValid.value = true
    error.value = ''
    await nextTick()
    firstField.value?.focus()
  },
)

/** Switching the method drops what the other method had entered, so it is never sent. */
function selectMethod(method: PayoutMethod) {
  if (draft.method === method) return
  draft.method = method
  draft.bankName = ''
  draft.accountNumber = ''
  bankSelection.value = ''
  recipientValid.value = true
  error.value = ''
}

function onBankChange() {
  if (bankSelection.value === '__other__') {
    draft.bankName = ''
    return
  }
  const picked = banks.value.find((b) => b.short_name === bankSelection.value)
  if (picked) draft.bankName = picked.short_name
}

function submit() {
  const missing = !draft.bankName.trim() || !draft.accountHolderName.trim() || !draft.accountNumber.trim()
  if (missing) {
    error.value = t(`owner.create.wizard.drawer.required_${draft.method}`)
    return
  }
  if (draft.method === 'mobile_money' && !recipientValid.value) {
    error.value = t('owner.create.wizard.errors.phoneInvalid')
    return
  }
  error.value = ''
  emit('save', { ...draft })
}
</script>
