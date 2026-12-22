<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, CircleCheck, TriangleAlert, UsersRound, X } from '@lucide/vue'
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
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'

/** Portfolio → Owners: KPIs, filters and the paginated list of the agency's owners. */
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { filters, query, setStatus, setOwnerType, setPage } = useOwnerList()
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

const hasFilters = computed(
  () => !!(filters.value.status || filters.value.ownerType || filters.value.search),
)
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
          <TriangleAlert v-if="notice.invitation === 'failed'" class="text-warning" />
          <CircleCheck v-else class="text-success" />
          <AlertDescription class="flex items-center justify-between gap-3">
            <span>
              {{ noticeText }}
              <template v-if="notice.invitation === 'sent'">
                {{ t('owners.created.invitationSent') }}
              </template>
              <template v-else-if="notice.invitation === 'failed'">
                {{ t('owners.created.invitationFailed') }}
                <RouterLink
                  :to="{ name: 'agency.owners.detail', params: { id: notice.owner.id } }"
                  class="rounded-sm font-medium underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                  data-testid="owner-notice-invite"
                >
                  {{ t('owners.created.inviteAgain') }}
                </RouterLink>
              </template>
            </span>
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

        <OwnersToolbar
          :status="filters.status ?? null"
          :owner-type="filters.ownerType ?? null"
          @update:status="setStatus"
          @update:owner-type="setOwnerType"
        />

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

        <Empty v-else-if="data && data.total === 0" data-testid="owners-empty" class="border py-14">
          <EmptyHeader>
            <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
              <UsersRound class="size-6" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">{{
              t(hasFilters ? 'owners.empty.filteredTitle' : 'owners.empty.title')
            }}</EmptyTitle>
            <EmptyDescription>{{
              t(hasFilters ? 'owners.empty.filteredDescription' : 'owners.empty.description')
            }}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Button v-if="hasFilters" variant="outline" @click="clearFilters">
              {{ t('owners.empty.clearFilters') }}
            </Button>
          </EmptyContent>
        </Empty>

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
        <Empty data-testid="owner-groups-coming-soon" class="border py-14">
          <EmptyHeader>
            <EmptyTitle class="text-base">{{ t('agency.comingSoon.title') }}</EmptyTitle>
            <EmptyDescription>{{ t('owners.groups.comingSoon') }}</EmptyDescription>
          </EmptyHeader>
        </Empty>
      </TabsContent>
    </Tabs>
  </div>
</template>
