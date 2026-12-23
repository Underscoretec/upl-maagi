<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert, CircleCheck, Info, X } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import CopyButton from '@/components/CopyButton.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { getLease, leaseKeys } from '../api'
import { takeLeaseCreatedNotice } from '../created'
import LeaseDatesCard from '../components/LeaseDatesCard.vue'
import LeaseFirstPaymentCard from '../components/LeaseFirstPaymentCard.vue'
import LeasePartiesCard from '../components/LeasePartiesCard.vue'
import LeasePaymentsCard from '../components/LeasePaymentsCard.vue'
import LeaseRentCard from '../components/LeaseRentCard.vue'
import { leaseStage, leaseStatusLabel, leaseStatusVariant, leaseUnitLine } from '../display'

/**
 * Leasing → Leases → one lease: where it stands, what the renter pays, its
 * dates, the first payment and the billing so far, with the renter and the
 * property beside. Read only for now: the status changes (sign, first
 * payment, activate, cancel, terminate) come with the next screen.
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()

/** Just created by New Lease: confirmed once. */
const created = ref(takeLeaseCreatedNotice(props.id))

const {
  data: lease,
  isPending,
  isError,
  error,
  isFetching,
  refetch,
} = useQuery({
  queryKey: computed(() => leaseKeys.detail(props.id)),
  queryFn: ({ signal }) => getLease(props.id, signal),
})

/** 404 for an unknown lease, 400 for an id that is not one. */
const errorKey = computed(() => {
  if (!isError.value || lease.value) return null
  const err = error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400)) return 'leases.errors.notFound'
  if (isApiError(err) && err.status === 403) return 'leases.errors.forbidden'
  return 'leases.errors.loadOne'
})
const canRetry = computed(() => errorKey.value === 'leases.errors.loadOne')

const stage = computed(() => (lease.value ? leaseStage(lease.value) : null))
const signedOn = computed(() =>
  lease.value?.signed_date ? formatDate(lease.value.signed_date, locale.value) : '',
)
const subtitle = computed(() => {
  const l = lease.value
  if (!l) return ''
  return [l.property_name || t('leases.table.untitledProperty'), leaseUnitLine(l, t)]
    .filter(Boolean)
    .join(' · ')
})
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.leases' }">
        <ArrowLeft />
        {{ t('agency.nav.pages.leases') }}
      </RouterLink>
    </Button>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="lease-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button
          v-if="canRetry"
          variant="outline"
          size="sm"
          :disabled="isFetching"
          @click="refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="isPending">
      <div class="grid gap-2" data-testid="lease-detail-loading">
        <Skeleton class="h-8 w-64" />
        <Skeleton class="h-4 w-48" />
      </div>
      <div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid content-start gap-5">
          <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
        </div>
        <Skeleton class="h-64 rounded-xl" />
      </div>
    </template>

    <template v-else-if="lease">
      <header class="grid min-w-0 gap-1" data-testid="lease-detail-header">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="font-mono text-2xl font-semibold tracking-tight">{{ lease.lease_number }}</h1>
          <CopyButton :value="lease.lease_number" />
          <Badge :variant="leaseStatusVariant(lease.status)" data-testid="lease-status">
            {{ leaseStatusLabel(t, te, lease.status) }}
          </Badge>
        </div>
        <p class="truncate text-sm text-muted-foreground">{{ subtitle }}</p>
      </header>

      <Alert v-if="created" role="status" data-testid="lease-created">
        <CircleCheck class="text-success" />
        <AlertDescription class="flex items-center justify-between gap-3">
          <span>
            {{ t('leases.detail.createdNotice', { number: created.leaseNumber }) }}
            <template v-if="created.partiesFailed">
              <br />
              <span class="text-warning" data-testid="lease-created-parties-failed">
                {{ t('leases.detail.partiesFailed', created.partiesFailed) }}
              </span>
            </template>
          </span>
          <Button
            variant="ghost"
            size="icon-sm"
            :aria-label="t('leases.detail.dismiss')"
            @click="created = null"
          >
            <X />
          </Button>
        </AlertDescription>
      </Alert>

      <!-- Where a lease that has not started stands. -->
      <Alert v-if="stage" role="status" data-testid="lease-stage">
        <Info />
        <AlertTitle>{{ t(`leases.detail.stage.${stage}.title`) }}</AlertTitle>
        <AlertDescription>
          {{ t(`leases.detail.stage.${stage}.description`, { date: signedOn }) }}
        </AlertDescription>
      </Alert>

      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid min-w-0 gap-5">
          <LeaseRentCard :lease="lease" />
          <LeaseDatesCard :lease="lease" />
          <LeaseFirstPaymentCard
            v-if="lease.initial_obligation"
            :obligation="lease.initial_obligation"
          />
          <LeasePaymentsCard :lease-id="lease.id" />
        </div>
        <aside class="grid min-w-0 gap-5">
          <LeasePartiesCard :lease="lease" />
        </aside>
      </div>
    </template>
  </div>
</template>
