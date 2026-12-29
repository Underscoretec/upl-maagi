<template>
  <DsCard data-testid="payout-accounts-card" :title="t('owner.bankAccounts.title')">
    <template #actions>
      <span class="hidden items-center text-caption text-warning-700 sm:flex">
        <LockClosedIcon class="mr-1 h-4 w-4" aria-hidden="true" />
        {{ t('owner.sensitiveInfo') }}
      </span>
      <DsButton variant="secondary" size="sm" data-testid="payout-add-account" @click="openDrawer">
        + {{ t('owner.bankAccounts.add') }}
      </DsButton>
    </template>

    <p v-if="loading" class="text-sm text-gray-500">{{ t('common.loading') }}</p>

    <!-- Masked destinations: method · bank or provider · last four · label · Preferred -->
    <ul v-else-if="accounts.length > 0" class="divide-y divide-gray-100 rounded-lg border border-gray-200" data-testid="bank-accounts-summary-list">
      <li v-for="acc in accounts" :key="acc.id" class="flex items-start gap-3 px-3 py-2.5" :data-testid="`payout-row-${acc.id}`">
        <component
          :is="acc.method === 'mobile_money' ? DevicePhoneMobileIcon : BuildingLibraryIcon"
          class="mt-0.5 h-5 w-5 flex-none text-gray-400"
          aria-hidden="true"
        />
        <div class="min-w-0">
          <p class="break-words text-sm font-medium text-gray-900">{{ describePayoutAccount(acc, t) }}</p>
          <p v-if="acc.holder" class="truncate text-xs text-gray-500">{{ acc.holder }}</p>
        </div>
      </li>
    </ul>

    <div v-else class="text-center py-4">
      <BuildingLibraryIcon class="mx-auto h-8 w-8 text-gray-300" />
      <p class="mt-2 text-sm text-gray-500">{{ t('owner.bankAccounts.empty') }}</p>
    </div>

    <OwnerBankAccountDrawer
      :open="drawerOpen"
      :owner-name="ownerName"
      :owner-kind="ownerKind"
      :has-accounts="accounts.length > 0"
      :saving="saving"
      :server-error="saveError"
      @close="drawerOpen = false"
      @save="saveAccount"
    />
  </DsCard>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingLibraryIcon, DevicePhoneMobileIcon, LockClosedIcon } from '@heroicons/vue/24/outline'
import { DsButton, DsCard } from '@/shared/components/ds'
import { ownerService } from '@/services/ownerService'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import OwnerBankAccountDrawer from './create/OwnerBankAccountDrawer.vue'
import { payoutAccountBody, type BankAccountDraft } from '../utils/ownerWizard'
import { describePayoutAccount, payoutAccountFromWire, type PayoutAccountRow } from '../utils/payoutAccounts'

const props = withDefaults(
  defineProps<{ ownerId: string; ownerName?: string; ownerKind?: 'person' | 'organization' | 'estate' }>(),
  { ownerName: '', ownerKind: 'organization' },
)
const emit = defineEmits<{ (e: 'changed'): void }>()
const { t } = useI18n()

const accounts = ref<PayoutAccountRow[]>([])
const loading = ref(false)
const drawerOpen = ref(false)
const saving = ref(false)
const saveError = ref('')

async function fetchAccounts(): Promise<void> {
  if (!props.ownerId) return
  loading.value = true
  try {
    accounts.value = (await ownerService.getBankAccounts(props.ownerId)).map(payoutAccountFromWire)
  } catch {
    accounts.value = []
  } finally {
    loading.value = false
  }
}

function openDrawer() {
  saveError.value = ''
  drawerOpen.value = true
}

async function saveAccount(account: BankAccountDraft) {
  if (saving.value) return
  saving.value = true
  saveError.value = ''
  try {
    await ownerService.createBankAccount(props.ownerId, payoutAccountBody(account))
    drawerOpen.value = false
    await fetchAccounts()
    emit('changed')
  } catch (err) {
    saveError.value = apiErrorMessage(err, t, 'owner.payout.saveFailed')
  } finally {
    saving.value = false
  }
}

watch(() => props.ownerId, () => {
  if (props.ownerId) void fetchAccounts()
})

onMounted(() => {
  if (props.ownerId) void fetchAccounts()
})
</script>
