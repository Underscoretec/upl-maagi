<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { ArrowLeft, Store } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { getVendor, vendorKeys } from '../api'
import VendorAccountPanel from '../components/VendorAccountPanel.vue'
import VendorExpensesPanel from '../components/VendorExpensesPanel.vue'
import VendorLoadError from '../components/VendorLoadError.vue'
import VendorOverview from '../components/VendorOverview.vue'
import VendorPaymentAccounts from '../components/VendorPaymentAccounts.vue'
import { vendorStatusVariant } from '../display'

/**
 * Operations → Vendors → one vendor, in tabs kept in the URL (`?tab=`). There
 * is no editing, as in the old app.
 */
const props = defineProps<{ id: string }>()

const { t, te } = useI18n()
const route = useRoute()
const router = useRouter()

/** Back to the list as it was left, when that is where we came from. */
const list = { name: 'agency.vendors' }
const listPath = router.resolve(list).path
const cameFrom = router.options.history.state.back
const backTo = typeof cameFrom === 'string' && cameFrom.split('?')[0] === listPath ? cameFrom : list

const query = useQuery({
  queryKey: computed(() => vendorKeys.detail(props.id)),
  queryFn: ({ signal }) => getVendor(props.id, signal),
})
const vendor = computed(() => query.data.value)

const TABS = ['overview', 'account', 'accounts', 'expenses'] as const
type Tab = (typeof TABS)[number]
const tab = computed<Tab>({
  get: () => TABS.find((name) => name === route.query.tab) ?? 'overview',
  // Another tab starts at its first page.
  set: (name) => void router.replace({ query: name === 'overview' ? {} : { tab: name } }),
})

const label = (group: 'kinds' | 'statuses', value: string) =>
  te(`vendors.${group}.${value}`) ? t(`vendors.${group}.${value}`) : value
</script>

<template>
  <div
    class="@container mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-4 py-2"
    data-testid="vendor-page"
  >
    <header class="flex items-start gap-3">
      <Button variant="outline" size="icon-sm" class="mt-1.5 shrink-0 rounded-full" as-child>
        <RouterLink :to="backTo" :aria-label="t('vendors.detail.back')" data-testid="vendor-back">
          <ArrowLeft aria-hidden="true" />
        </RouterLink>
      </Button>
      <template v-if="vendor">
        <span
          class="hidden size-11 shrink-0 place-items-center rounded-xl bg-primary/10 text-primary-accent sm:grid"
        >
          <Store class="size-5" aria-hidden="true" />
        </span>
        <div class="grid min-w-0 gap-1">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h1
              class="text-xl font-semibold tracking-tight text-balance wrap-anywhere"
              translate="no"
            >
              {{ vendor.display_name }}
            </h1>
            <Badge :variant="vendorStatusVariant(vendor.status)" data-testid="vendor-status">
              {{ label('statuses', vendor.status) }}
            </Badge>
          </div>
          <p class="text-table text-muted-foreground wrap-anywhere">
            {{ label('kinds', vendor.vendor_kind) }}
            <template v-if="vendor.legal_name && vendor.legal_name !== vendor.display_name">
              · {{ vendor.legal_name }}
            </template>
          </p>
        </div>
      </template>
      <h1 v-else class="mt-1.5 text-xl font-semibold tracking-tight">
        {{ t('vendors.detail.title') }}
      </h1>
    </header>

    <VendorLoadError
      v-if="query.isError.value"
      :error="query.error.value"
      what="vendor"
      :busy="query.isFetching.value"
      data-testid="vendor-load-error"
      @retry="query.refetch()"
    />
    <div
      v-else-if="!vendor"
      class="grid gap-4"
      role="status"
      :aria-label="t('vendors.detail.loading')"
      data-testid="vendor-loading"
    >
      <Skeleton class="h-10 w-72 rounded-full" />
      <Skeleton class="h-48 rounded-xl" />
    </div>
    <Tabs v-else v-model="tab" class="min-w-0 gap-4">
      <TabsList variant="pill" class="max-sm:w-full" :aria-label="t('vendors.detail.tabs.label')">
        <TabsTrigger
          v-for="name in TABS"
          :key="name"
          :value="name"
          class="min-h-9 shrink-0 rounded-(--radius-button) px-4"
          :data-testid="`vendor-tab-${name}`"
        >
          {{ t(`vendors.detail.tabs.${name}`) }}
        </TabsTrigger>
      </TabsList>
      <TabsContent value="overview"><VendorOverview :vendor="vendor" /></TabsContent>
      <TabsContent value="account">
        <VendorAccountPanel :key="id" :vendor-id="id" />
      </TabsContent>
      <TabsContent value="accounts">
        <VendorPaymentAccounts :key="id" :vendor-id="id" :vendor-name="vendor.display_name" />
      </TabsContent>
      <TabsContent value="expenses">
        <VendorExpensesPanel :key="id" :vendor-id="id" />
      </TabsContent>
    </Tabs>
  </div>
</template>
