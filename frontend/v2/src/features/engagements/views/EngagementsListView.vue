<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, CircleCheck, Handshake, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { isApiError } from '@/lib/api'
import CloseEngagementDialog from '../components/CloseEngagementDialog.vue'
import EngagementKpiCards from '../components/EngagementKpiCards.vue'
import EngagementsTable from '../components/EngagementsTable.vue'
import EngagementsToolbar from '../components/EngagementsToolbar.vue'
import ReplaceActiveDialog from '../components/ReplaceActiveDialog.vue'
import { useEngagementActions } from '../composables/useEngagementActions'
import { useEngagementList } from '../composables/useEngagementList'
import { takeEngagementNotice } from '../created'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'

/** Portfolio → Engagements: counts, filters and the paginated list of the agency's engagements. */
const { t } = useI18n()
const router = useRouter()
const { filters, query, setType, setStatus, setExpiring, setSearch, setPage } = useEngagementList()
const { data, isPending, isFetching, isError, error, refetch } = query

const actions = useEngagementActions()

// Back from the form: confirm it once.
const formNotice = ref(takeEngagementNotice())

/** The latest confirmation or failure: a status change here, else the form's. */
const notice = computed(() => {
  const outcome = actions.outcome.value
  if (outcome) return { error: outcome.kind === 'error', text: t(outcome.key, outcome.params) }
  if (formNotice.value) {
    const { action, reference, errorKey } = formNotice.value
    const text = t(`engagements.notice.${action}`, { reference })
    return errorKey ? { error: true, text: `${text} ${t(errorKey)}` } : { error: false, text }
  }
  return null
})
function dismissNotice() {
  formNotice.value = null
  actions.outcome.value = null
}

const hasFilters = computed(() => {
  const f = filters.value
  return !!(f.type || f.status || f.expiring || f.search)
})
const errorKey = computed(() =>
  isApiError(error.value) && error.value.status === 403
    ? 'engagements.errors.forbidden'
    : 'engagements.errors.load',
)

function clearFilters() {
  void router.replace({ query: {} })
}
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.engagements') }}</h1>

    <Alert
      v-if="notice"
      :variant="notice.error ? 'destructive' : 'default'"
      :role="notice.error ? 'alert' : 'status'"
      data-testid="engagement-notice"
    >
      <CircleAlert v-if="notice.error" />
      <CircleCheck v-else class="text-success" />
      <AlertDescription class="flex items-center justify-between gap-3">
        <span>{{ notice.text }}</span>
        <Button
          variant="ghost"
          size="icon-sm"
          :aria-label="t('engagements.notice.dismiss')"
          @click="dismissNotice"
        >
          <X />
        </Button>
      </AlertDescription>
    </Alert>

    <EngagementKpiCards />

    <EngagementsToolbar
      :type="filters.type ?? null"
      :status="filters.status ?? null"
      :expiring="!!filters.expiring"
      :search="filters.search ?? ''"
      :has-filters="hasFilters"
      @update:type="setType"
      @update:status="setStatus"
      @update:expiring="setExpiring"
      @update:search="setSearch"
      @clear="clearFilters"
    />

    <Alert
      v-if="isError && !data"
      variant="destructive"
      role="alert"
      data-testid="engagements-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(errorKey) }}
        <Button variant="outline" size="sm" data-testid="engagements-retry" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty
      v-else-if="data && data.total === 0"
      data-testid="engagements-empty"
      class="border py-14"
    >
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <Handshake class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{
          t(hasFilters ? 'engagements.empty.filteredTitle' : 'engagements.empty.title')
        }}</EmptyTitle>
        <EmptyDescription>{{
          t(hasFilters ? 'engagements.empty.filteredDescription' : 'engagements.empty.description')
        }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button v-if="hasFilters" variant="outline" @click="clearFilters">
          {{ t('engagements.empty.clearFilters') }}
        </Button>
        <Button v-else class="rounded-full" as-child>
          <RouterLink :to="{ name: 'agency.engagements.new' }">
            {{ t('engagements.actions.new') }}
          </RouterLink>
        </Button>
      </EmptyContent>
    </Empty>

    <template v-else>
      <div
        :aria-busy="isFetching"
        class="transition-opacity"
        :class="isFetching && !isPending && 'opacity-60'"
      >
        <EngagementsTable
          :engagements="data?.items ?? []"
          :loading="isPending"
          :busy-id="actions.busyId.value"
          @action="actions.start"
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

    <CloseEngagementDialog
      :engagement="actions.closing.value"
      :busy="!!actions.busyId.value"
      :error-key="actions.dialogError.value"
      @confirm="actions.confirmClose"
      @cancel="actions.cancelDialogs"
    />
    <ReplaceActiveDialog
      :engagement="actions.replacing.value"
      :busy="!!actions.busyId.value"
      :error-key="actions.dialogError.value"
      @confirm="actions.confirmReplace"
      @cancel="actions.cancelDialogs"
    />
  </div>
</template>
