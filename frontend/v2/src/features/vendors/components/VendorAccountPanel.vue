<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { Wallet } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney } from '@/lib/format'
import { getVendorAccount, vendorKeys } from '../api'
import { vendorStatusVariant } from '../display'
import VendorLoadError from './VendorLoadError.vue'

/** The balance owed to the vendor. A failed load never shows as zero. */
const props = defineProps<{ vendorId: string }>()

const { t, te, locale } = useI18n()
const account = useQuery({
  queryKey: vendorKeys.account(props.vendorId),
  queryFn: ({ signal }) => getVendorAccount(props.vendorId, signal),
  refetchOnMount: 'always',
})
const status = (value: string) =>
  te(`vendors.statuses.${value}`) ? t(`vendors.statuses.${value}`) : value
</script>

<template>
  <Skeleton v-if="account.isPending.value" class="h-32 rounded-xl" />
  <VendorLoadError
    v-else-if="account.isError.value"
    :error="account.error.value"
    what="account"
    :busy="account.isFetching.value"
    data-testid="vendor-account-error"
    @retry="account.refetch()"
  />
  <section v-else class="grid gap-4 rounded-xl border bg-card p-4" data-testid="vendor-account">
    <div class="flex items-start justify-between gap-3">
      <div class="grid min-w-0 gap-1">
        <h2 class="text-xs text-muted-foreground uppercase">
          {{ t('vendors.detail.balance') }}
        </h2>
        <p class="text-2xl font-semibold wrap-anywhere tabular-nums">
          {{ formatMoney(account.data.value!.balance, locale) }}
        </p>
      </div>
      <span
        class="grid size-10 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary-accent"
      >
        <Wallet class="size-5" aria-hidden="true" />
      </span>
    </div>
    <dl class="flex flex-wrap gap-x-10 gap-y-3 border-t pt-3 text-table">
      <div class="grid gap-1">
        <dt class="text-xs text-muted-foreground">{{ t('vendors.detail.currency') }}</dt>
        <dd class="font-medium">{{ account.data.value!.currency }}</dd>
      </div>
      <div class="grid justify-items-start gap-1">
        <dt class="text-xs text-muted-foreground">{{ t('vendors.detail.accountStatus') }}</dt>
        <dd>
          <Badge :variant="vendorStatusVariant(account.data.value!.status)">
            {{ status(account.data.value!.status) }}
          </Badge>
        </dd>
      </div>
    </dl>
  </section>
</template>
