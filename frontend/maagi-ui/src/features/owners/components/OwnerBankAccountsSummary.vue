<template>
  <div class="card p-6">
    <!-- Header — mirrors the Identity Documents card pattern -->
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center">
        <BuildingLibraryIcon class="h-6 w-6 text-gray-400 mr-2" />
        <h3 class="text-lg font-medium text-gray-900">
          {{ t('owner.bankAccounts.title') }}
        </h3>
      </div>
      <div class="flex items-center text-xs text-amber-600">
        <LockClosedIcon class="h-4 w-4 mr-1" />
        {{ t('owner.sensitiveInfo') }}
      </div>
    </div>

    <!-- Loading -->
    <p v-if="loading" class="text-sm text-gray-500">{{ t('common.loading') }}</p>

    <!-- List with masked values -->
    <dl
      v-else-if="accounts.length > 0"
      class="grid grid-cols-1 md:grid-cols-2 gap-4"
      data-testid="bank-accounts-summary-list"
    >
      <div
        v-for="acc in accounts"
        :key="acc.id"
        class="rounded-md border border-gray-200 p-3"
      >
        <div class="flex items-center gap-2 mb-1">
          <dt class="text-sm font-medium text-gray-900">
            {{ acc.bankName }}
          </dt>
          <span
            v-if="acc.isPrimary"
            class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-yellow-100 text-yellow-700"
          >
            {{ t('owner.bankAccounts.primary') }}
          </span>
        </div>
        <dd class="text-xs text-gray-500 mb-1">{{ acc.accountHolderName }}</dd>
        <dd class="text-sm text-gray-900 font-mono flex items-center">
          {{ acc.accountNumber }}
          <LockClosedIcon class="h-3 w-3 text-gray-400 ml-2" />
        </dd>
        <dd v-if="acc.iban" class="text-xs text-gray-700 font-mono mt-1 flex items-center">
          IBAN: {{ acc.iban }}
          <LockClosedIcon class="h-3 w-3 text-gray-400 ml-2" />
        </dd>
      </div>
    </dl>

    <!-- Empty state — mirrors the identity-docs empty state -->
    <div v-else class="text-center py-4">
      <BuildingLibraryIcon class="mx-auto h-8 w-8 text-gray-300" />
      <p class="mt-2 text-sm text-gray-500">{{ t('owner.bankAccounts.empty') }}</p>
      <router-link
        :to="{ name: 'owners-edit', params: { id: ownerId } }"
        class="mt-2 inline-flex items-center text-sm text-primary-600 hover:text-primary-500"
      >
        {{ t('owner.bankAccounts.add') }}
        <ArrowRightIcon class="ml-1 h-4 w-4" />
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingLibraryIcon,
  LockClosedIcon,
  ArrowRightIcon,
} from '@heroicons/vue/24/outline'
import { ownerService } from '@/services/ownerService'

interface Props {
  ownerId: string
}
const props = defineProps<Props>()
const { t } = useI18n()

interface AccountRow {
  id: string
  bankName: string
  accountHolderName: string
  accountNumber: string
  iban: string
  isPrimary: boolean
}

const accounts = ref<AccountRow[]>([])
const loading = ref(false)

async function fetchAccounts(): Promise<void> {
  if (!props.ownerId) return
  loading.value = true
  try {
    const raw = await ownerService.getBankAccounts(props.ownerId)
    accounts.value = raw.map((r) => ({
      id: (r.id as string) ?? '',
      bankName: (r.bank_name as string) ?? '',
      accountHolderName: (r.account_holder_name as string) ?? '',
      accountNumber: (r.account_number as string) ?? '',
      iban: (r.iban as string) ?? '',
      isPrimary: Boolean(r.is_primary),
    }))
  } catch {
    accounts.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.ownerId, () => {
  if (props.ownerId) void fetchAccounts()
})

onMounted(() => {
  if (props.ownerId) void fetchAccounts()
})
</script>
