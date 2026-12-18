<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, CircleCheck, UsersRound, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { isApiError } from '@/lib/api'
import OwnerKpiCards from '../components/OwnerKpiCards.vue'
import OwnersTable from '../components/OwnersTable.vue'
import OwnersToolbar from '../components/OwnersToolbar.vue'
import { useOwnerList } from '../composables/useOwnerList'
import { takeOwnerNotice } from '../created'
import { ownerDisplayName } from '../display'

/** Portfolio → Owners: KPIs, filters and the paginated list of the agency's owners. */
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { filters, query, setStatus, setPage } = useOwnerList()
const { data, isPending, isFetching, isError, error, refetch } = query

// The tab is in the URL too, so "Owner groups" can be linked to.
const tab = computed({
  get: () => (route.query.tab === 'groups' ? 'groups' : 'owners'),
  set: (value: string) =>
    void router.replace({
      query: { ...route.query, tab: value === 'groups' ? 'groups' : undefined },
    }),
})

// Back from "New owner" or "Edit owner": confirm it once.
const notice = ref(takeOwnerNotice())
const noticeText = computed(() => {
  if (!notice.value) return ''
  const { action, owner } = notice.value
  const name = ownerDisplayName(owner)
  if (action === 'updated') return t('owners.created.updated', { name })
  return owner.owner_code
    ? t('owners.created.withCode', { name, code: owner.owner_code })
    : t('owners.created.plain', { name })
})

const selected = ref<string[]>([])
watch(filters, () => (selected.value = []))

const hasFilters = computed(() => !!(filters.value.status || filters.value.search))
const errorKey = computed(() =>
  isApiError(error.value) && error.value.status === 403
    ? 'owners.errors.forbidden'
    : 'owners.errors.load',
)

function clearFilters() {
  void router.replace({ query: { tab: route.query.tab } })
}
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.owners') }}</h1>

    <Tabs v-model="tab" class="min-w-0">
      <TabsList>
        <TabsTrigger value="owners">{{ t('owners.tabs.owners') }}</TabsTrigger>
        <TabsTrigger value="groups">{{ t('owners.tabs.groups') }}</TabsTrigger>
      </TabsList>

      <TabsContent value="owners" class="mt-4 grid min-w-0 grid-cols-1 gap-5">
        <Alert v-if="notice" role="status" data-testid="owner-notice">
          <CircleCheck class="text-success" />
          <AlertDescription class="flex items-center justify-between gap-3">
            <span>{{ noticeText }}</span>
            <Button
              variant="ghost"
              size="icon-sm"
              :aria-label="t('owners.created.dismiss')"
              @click="notice = null"
            >
              <X />
            </Button>
          </AlertDescription>
        </Alert>
        <OwnerKpiCards />

        <OwnersToolbar :status="filters.status ?? null" @update:status="setStatus" />

        <Alert
          v-if="isError && !data"
          variant="destructive"
          role="alert"
          data-testid="owners-error"
        >
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t(errorKey) }}
            <Button variant="outline" size="sm" data-testid="owners-retry" @click="refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>

        <div
          v-else-if="data && data.total === 0"
          class="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-14 text-center"
          data-testid="owners-empty"
        >
          <span class="flex size-12 items-center justify-center rounded-full bg-muted">
            <UsersRound class="size-6 text-muted-foreground" />
          </span>
          <p class="font-medium">
            {{ t(hasFilters ? 'owners.empty.filteredTitle' : 'owners.empty.title') }}
          </p>
          <p class="max-w-sm text-sm text-muted-foreground">
            {{ t(hasFilters ? 'owners.empty.filteredDescription' : 'owners.empty.description') }}
          </p>
          <Button v-if="hasFilters" variant="outline" @click="clearFilters">
            {{ t('owners.empty.clearFilters') }}
          </Button>
        </div>

        <template v-else>
          <div
            :aria-busy="isFetching"
            class="transition-opacity"
            :class="isFetching && !isPending && 'opacity-60'"
          >
            <OwnersTable
              v-model:selected="selected"
              :owners="data?.items ?? []"
              :loading="isPending"
            />
          </div>
          <ListPagination
            v-if="data"
            :page="data.page"
            :page-size="data.pageSize"
            :total="data.total"
            :total-pages="data.totalPages"
            @update:page="setPage"
          />
        </template>
      </TabsContent>

      <!-- PLACEHOLDER: owner groups (GET /owners/groups) come in their own change. -->
      <TabsContent value="groups" class="mt-4">
        <div
          class="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-14 text-center"
          data-testid="owner-groups-coming-soon"
        >
          <p class="font-medium">{{ t('agency.comingSoon.title') }}</p>
          <p class="max-w-sm text-sm text-muted-foreground">{{ t('owners.groups.comingSoon') }}</p>
        </div>
      </TabsContent>
    </Tabs>
  </div>
</template>
