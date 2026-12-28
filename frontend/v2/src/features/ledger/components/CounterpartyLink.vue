<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { titledName } from '@/features/payouts/display'
import { getAccount, ledgerKeys } from '../api'
import type { AccountType, OwnerAccount, RenterAccount } from '../types'

/**
 * The account on the other side of an entry, by name, linked to its ledger.
 * Each account is read once, whatever the number of entries naming it.
 */
const props = defineProps<{ type: AccountType; id: string }>()

const { t } = useI18n()
const account = useQuery({
  queryKey: computed(() => ledgerKeys.account(props.type, props.id)),
  queryFn: ({ signal }) => getAccount<RenterAccount | OwnerAccount>(props.type, props.id, signal),
  staleTime: 5 * 60_000,
})
const name = computed(() => {
  const a = account.data.value
  if (!a) return ''
  return 'owner_name' in a || props.type === 'owner'
    ? titledName(t, (a as OwnerAccount).owner_name, (a as OwnerAccount).owner_salutation)
    : titledName(t, (a as RenterAccount).renter_name, (a as RenterAccount).renter_salutation)
})
</script>

<template>
  <RouterLink
    :to="{ name: 'agency.ledger.account', params: { type, id } }"
    class="underline-offset-4 hover:underline"
    :data-testid="`ledger-counterparty-${id}`"
  >
    {{ t(`ledger.accountType.${type}`) }}<template v-if="name">: {{ name }}</template>
  </RouterLink>
</template>
