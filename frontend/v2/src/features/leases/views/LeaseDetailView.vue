<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  ArrowLeft,
  ArrowLeftRight,
  Ban,
  BellRing,
  CircleAlert,
  Download,
  EllipsisVertical,
  Info,
  Pencil,
} from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import CopyButton from '@/components/CopyButton.vue'
import EntityFilesList from '@/features/files/components/EntityFilesList.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { getLease, leaseKeys } from '../api'
import { takeLeaseCreatedNotice } from '../created'
import LeaseAmendmentsCard from '../components/LeaseAmendmentsCard.vue'
import LeaseDatesCard from '../components/LeaseDatesCard.vue'
import LeaseFirstPaymentCard from '../components/LeaseFirstPaymentCard.vue'
import LeaseCommissionCard from '../components/LeaseCommissionCard.vue'
import LeaseWithholdingCard from '../components/LeaseWithholdingCard.vue'
import LeasePartyListCard from '../components/LeasePartyListCard.vue'
import LeaseAutoRenewalCard from '../components/LeaseAutoRenewalCard.vue'
import LeasePaymentLinkCard from '../components/LeasePaymentLinkCard.vue'
import LeasePartiesCard from '../components/LeasePartiesCard.vue'
import LeasePaymentsCard from '../components/LeasePaymentsCard.vue'
import LeaseRentCard from '../components/LeaseRentCard.vue'
import LeaseTransfersCard from '../components/LeaseTransfersCard.vue'
import LeaseTimelineCard from '../components/LeaseTimelineCard.vue'
import LeaseEndDialog from '../components/LeaseEndDialog.vue'
import LeaseReminderDialog from '../components/LeaseReminderDialog.vue'
import LeaseStageActions from '../components/LeaseStageActions.vue'
import LeaseSummary from '../components/LeaseSummary.vue'
import ProgressSteps from '@/components/ProgressSteps.vue'
import {
  LEASE_STAGES,
  leaseStage,
  leaseStatusLabel,
  leaseStatusVariant,
  leaseUnitLine,
} from '../display'
import { useToast } from '@/composables/useToast'
import { agreementErrorKey, leaseAgreementUrl } from '../agreement'

/**
 * Leasing → Leases → one lease: where it stands, what the renter pays, its
 * dates, the first payment and the billing so far, with the renter and the
 * property beside, in tabs with its payments, documents and timeline. A lease that has not started can be
 * signed and activated; first payment, cancel and terminate are not here yet.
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
/** The draft is behind it once there is a stage: signature, payment, activation. */
const progress = computed(() =>
  ['draft', 'signature', 'payment', 'activation'].map((id) => ({
    id,
    label: t(`leases.detail.progress.${id}`),
  })),
)
const auth = useAuthStore()
const toast = useToast()
// As in the old app, every lease can be edited.
const canEdit = computed(() => !!lease.value && auth.can('leases:write'))
const canTransfer = computed(() => canEdit.value && lease.value?.status === 'active')
/** Cancel before it starts, terminate once it runs: the old app's "Cancel". */
const canEnd = computed(
  () => canEdit.value && ['draft', 'pending', 'active'].includes(lease.value?.status ?? ''),
)
const ending = ref(false)
const reminding = ref(false)
const downloading = ref(false)
async function downloadAgreement() {
  const l = lease.value
  if (!l || downloading.value) return
  downloading.value = true
  try {
    const link = document.createElement('a')
    link.href = await leaseAgreementUrl(l.id, `Lease agreement - ${l.lease_number}`)
    link.target = '_blank'
    link.rel = 'noopener noreferrer'
    link.click()
  } catch (error) {
    toast.error(t(agreementErrorKey(error)))
  } finally {
    downloading.value = false
  }
}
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

// --- tabs, kept in the address so a reload or a shared link opens the same one ----
const route = useRoute()
const router = useRouter()
/** Only a lease that has started can have been amended or transferred. */
const started = computed(
  () => !!lease.value && lease.value.status !== 'draft' && lease.value.status !== 'pending',
)
const tabs = computed(() =>
  [
    'information',
    'payments',
    started.value && 'amendments',
    started.value && 'transfers',
    'documents',
    'timeline',
  ].filter((id): id is string => !!id),
)
const tab = computed({
  get: () => tabs.value.find((id) => id === route.query.tab) ?? 'information',
  set: (id: string) => void router.replace({ query: { ...route.query, tab: id } }),
})

toast.follow(
  created,
  ({ leaseNumber }) => ({
    message: t('leases.detail.createdNotice', { number: leaseNumber }),
    testId: 'lease-created',
  }),
  () => (created.value = null),
)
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
          <div v-if="canEdit" class="ml-auto flex gap-2">
            <Button variant="outline" size="sm" as-child>
              <RouterLink
                :to="{ name: 'agency.leases.edit', params: { id: lease.id } }"
                data-testid="lease-edit"
              >
                <Pencil />
                {{ t('leases.detail.edit.button') }}
              </RouterLink>
            </Button>
            <DropdownMenu v-if="canEnd">
              <DropdownMenuTrigger as-child>
                <Button variant="outline" size="sm" data-testid="lease-more">
                  <Spinner v-if="downloading" />
                  <EllipsisVertical v-else />
                  {{ t('leases.detail.more.button') }}
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-64">
                <DropdownMenuItem
                  v-if="canTransfer"
                  data-testid="lease-more-reminder"
                  @select="reminding = true"
                >
                  <BellRing />
                  {{ t('leases.detail.more.reminder') }}
                </DropdownMenuItem>
                <DropdownMenuItem
                  :disabled="downloading"
                  data-testid="lease-more-agreement"
                  @select="downloadAgreement"
                >
                  <Download />
                  {{ t('leases.detail.more.agreement') }}
                </DropdownMenuItem>
                <DropdownMenuItem
                  v-if="canTransfer"
                  data-testid="lease-more-transfer"
                  @select="tab = 'transfers'"
                >
                  <ArrowLeftRight />
                  {{ t('leases.detail.more.transfer') }}
                </DropdownMenuItem>
                <DropdownMenuSeparator v-if="canTransfer" />
                <DropdownMenuItem
                  variant="destructive"
                  data-testid="lease-more-end"
                  @select="ending = true"
                >
                  <Ban />
                  {{ t('common.cancel') }}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
        <p class="truncate text-sm text-muted-foreground">{{ subtitle }}</p>
      </header>

      <LeaseEndDialog v-if="ending" :lease="lease" @close="ending = false" />
      <LeaseReminderDialog v-if="reminding" @close="reminding = false" />

      <LeaseSummary :lease="lease" />

      <!-- Where a lease that has not started stands. -->
      <ProgressSteps
        v-if="stage"
        :label="t('leases.detail.progress.label')"
        :current="LEASE_STAGES.indexOf(stage) + 1"
        :steps="progress"
      />
      <Alert v-if="stage" role="status" data-testid="lease-stage">
        <Info />
        <AlertTitle>{{ t(`leases.detail.stage.${stage}.title`) }}</AlertTitle>
        <AlertDescription>
          {{ t(`leases.detail.stage.${stage}.description`, { date: signedOn }) }}
          <LeaseStageActions :lease="lease" :stage="stage" />
        </AlertDescription>
      </Alert>

      <!-- Hidden tabs stay mounted: switching is instant and nothing is lost. -->
      <Tabs v-model="tab" :unmount-on-hide="false" class="min-w-0 gap-5">
        <TabsList
          variant="line"
          class="w-full justify-start overflow-x-auto overflow-y-hidden border-b [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          :aria-label="t('leases.detail.tabs.label')"
        >
          <TabsTrigger
            v-for="id in tabs"
            :key="id"
            :value="id"
            class="flex-none px-3 py-2 data-active:text-primary after:bg-primary"
            :data-testid="`lease-tab-${id}`"
          >
            {{ t(`leases.detail.tabs.${id}`) }}
          </TabsTrigger>
        </TabsList>

        <!-- The lease on the left, who and where beside it: both start on one line. -->
        <TabsContent
          value="information"
          class="grid grid-cols-1 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]"
        >
          <div class="grid min-w-0 grid-cols-1 gap-5">
            <LeaseRentCard :lease="lease" />
            <LeaseDatesCard :lease="lease" />
            <LeaseFirstPaymentCard
              v-if="lease.initial_obligation"
              :obligation="lease.initial_obligation"
            />
            <LeaseAutoRenewalCard v-if="lease.status === 'active'" :lease="lease" />
            <LeaseWithholdingCard :lease="lease" />
            <LeasePartyListCard :lease="lease" />
            <LeaseCommissionCard
              v-if="auth.can('leases:read') || auth.can('commissions:read')"
              :lease="lease"
            />
          </div>
          <aside class="grid min-w-0 grid-cols-1 gap-5 lg:sticky lg:top-4">
            <LeasePartiesCard :lease="lease" />
          </aside>
        </TabsContent>
        <TabsContent value="payments" class="grid gap-5">
          <LeasePaymentsCard :lease="lease" />
          <LeasePaymentLinkCard
            v-if="lease.status === 'active' && auth.can('financial:read')"
            :lease-id="lease.id"
          />
        </TabsContent>
        <TabsContent v-if="started" value="amendments">
          <LeaseAmendmentsCard :lease="lease" />
        </TabsContent>
        <TabsContent v-if="started" value="transfers">
          <LeaseTransfersCard :lease="lease" />
        </TabsContent>
        <TabsContent value="documents">
          <Card class="py-4 sm:py-6" data-testid="lease-documents">
            <CardContent class="px-4 sm:px-6">
              <EntityFilesList
                :title="t('leases.detail.documents.title')"
                :empty="t('leases.detail.documents.empty')"
                :query="{ entityType: 'lease', entityId: lease.id }"
              />
            </CardContent>
          </Card>
        </TabsContent>
        <TabsContent value="timeline">
          <LeaseTimelineCard :lease="lease" />
        </TabsContent>
      </Tabs>
    </template>
  </div>
</template>
