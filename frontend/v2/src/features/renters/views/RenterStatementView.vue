<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowLeft, CircleAlert, Eye, FileText } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { getRenterStatement, isRenterId, renterKeys } from '../api'
import RenterStatementFilters from '../components/RenterStatementFilters.vue'
import RenterStatementLedger from '../components/RenterStatementLedger.vue'
import RenterStatementPdf from '../components/RenterStatementPdf.vue'
import RenterStatementPreview from '../components/RenterStatementPreview.vue'
import { isRetryable, renterErrorKey } from '../errors'
import { isDay } from '../schemas'
import type { StatementFilters } from '../types'

/** Portfolio → Renters → one renter's account statement (`renters/:id/statement`). */
const props = defineProps<{ id: string }>()

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

// The filters live in the URL; anything that is not an id or a day is ignored.
const filters = computed<StatementFilters>(() => {
  const { lease_id, from, to } = route.query
  const day = (value: unknown) => (typeof value === 'string' && isDay(value) ? value : undefined)
  return {
    leaseId: isRenterId(lease_id) ? lease_id : undefined,
    from: day(from),
    to: day(to),
  }
})
function apply(next: StatementFilters) {
  void router.replace({ query: { lease_id: next.leaseId, from: next.from, to: next.to } })
}

const statement = useQuery({
  queryKey: computed(() => renterKeys.statement(props.id, filters.value, locale.value)),
  queryFn: ({ signal }) => getRenterStatement(props.id, filters.value, signal),
  // Figures move with every payment.
  staleTime: 0,
  retry: false,
})
const data = computed(() => statement.data.value)
/**
 * Without an active lease the server needs to be told which one. It should say
 * so with a 400; it currently answers 500 "renter … has no active lease".
 */
const needsLease = computed(() => {
  const error = statement.error.value
  if (!isApiError(error) || filters.value.leaseId) return false
  return error.status === 400 || /no active lease/i.test(String(error.details))
})
const errorKey = computed(() => {
  const error = statement.error.value
  if (!error) return null
  return needsLease.value ? 'renters.statement.chooseLease' : renterErrorKey(error)
})

const previewing = ref(false)
const showPdf = ref(false)
/** The PDF already made: kept while the figures and filters stay the same. */
const documentId = ref<string>()
watch(
  () => JSON.stringify([props.id, filters.value, locale.value, data.value]),
  () => (documentId.value = undefined),
)
const name = computed(() => data.value?.renter.display_name || data.value?.renter.name || '')
const fileName = computed(
  () => `account-statement-${(data.value?.renter.code || 'renter').replace(/[^\w-]+/g, '-')}.pdf`,
)
</script>

<template>
  <div class="grid gap-5">
    <Button as-child variant="ghost" size="sm" class="justify-self-start rounded-full">
      <RouterLink :to="{ name: 'agency.renters.detail', params: { locale, id } }">
        <ArrowLeft aria-hidden="true" />{{ t('renters.edit.back') }}
      </RouterLink>
    </Button>

    <header class="flex flex-wrap items-center justify-between gap-3">
      <div class="grid gap-0.5">
        <h1 class="text-xl font-semibold">{{ t('renters.statement.title') }}</h1>
        <p v-if="name" class="text-sm text-muted-foreground">{{ name }}</p>
      </div>
      <div v-if="data" class="flex gap-2">
        <Button
          variant="outline"
          shape="pill"
          data-testid="open-preview"
          @click="previewing = true"
        >
          <Eye aria-hidden="true" />{{ t('renters.statement.preview') }}
        </Button>
        <Button shape="pill" data-testid="open-pdf" @click="showPdf = true">
          <FileText aria-hidden="true" />{{ t('renters.statement.pdf') }}
        </Button>
      </div>
    </header>

    <RenterStatementFilters :id="id" :filters="filters" @apply="apply" />

    <div v-if="statement.isPending.value" class="grid gap-4">
      <Skeleton class="h-32 rounded-xl" />
      <Skeleton class="h-64 rounded-xl" />
    </div>
    <Alert v-else-if="errorKey" variant="destructive" role="alert" data-testid="statement-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(errorKey) }}
        <Button
          v-if="!needsLease && isRetryable(statement.error.value)"
          variant="outline"
          size="sm"
          @click="statement.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
    <RenterStatementLedger v-else-if="data" :statement="data" />

    <RenterStatementPreview
      v-if="previewing"
      :id="id"
      :filters="filters"
      @close="previewing = false"
    />
    <RenterStatementPdf
      v-if="showPdf"
      :id="id"
      :filters="filters"
      :title="t('renters.statement.documentTitle', { name })"
      :file-name="fileName"
      :document-id="documentId"
      @generated="documentId = $event"
      @close="showPdf = false"
    />
  </div>
</template>
