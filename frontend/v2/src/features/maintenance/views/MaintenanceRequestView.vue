<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ProgressSteps from '@/components/ProgressSteps.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import EntityFilesList from '@/features/files/components/EntityFilesList.vue'
import AssignRequestDialog from '../components/AssignRequestDialog.vue'
import CompleteRequestDialog from '../components/CompleteRequestDialog.vue'
import RequestAttachmentUpload from '../components/RequestAttachmentUpload.vue'
import ApproveRequestDialog from '../components/ApproveRequestDialog.vue'
import RequestActionDialog from '../components/RequestActionDialog.vue'
import RequestMessages from '../components/RequestMessages.vue'
import RequestOverview from '../components/RequestOverview.vue'
import RequestPlace from '../components/RequestPlace.vue'
import { useRequestDetail } from '../composables/useRequestDetail'
import { pathIndex, priorityVariant, REQUEST_PATH, statusVariant } from '../requests/display'
import { contractorKeys, contractorName, listContractors } from '../requests/contractors'
import type { RequestAction } from '../requests/types'

/** Operations → Maintenance requests → one request. */
const props = defineProps<{ id: string }>()

const { t, te } = useI18n()
const router = useRouter()

/** Back to the list as it was left, when that is where we came from. */
const list = { name: 'agency.maintenanceRequests' }
const cameFrom = router.options.history.state.back
const backTo =
  typeof cameFrom === 'string' && cameFrom.split('?')[0] === router.resolve(list).path
    ? cameFrom
    : list

const { query, request, transitions, actions, loadErrorKey, canRetry } = useRequestDetail(
  () => props.id,
)

const label = (group: 'statuses' | 'priorities', value: string) =>
  te(`maintenance.requests.${group}.${value}`) ? t(`maintenance.requests.${group}.${value}`) : value

const steps = computed(() => REQUEST_PATH.map((id) => ({ id, label: label('statuses', id) })))
const progress = computed(() =>
  request.value ? pathIndex(request.value.status, request.value.previousStatus) : -1,
)

/** The request carries the contractor's id only. */
const contractors = useQuery({
  queryKey: contractorKeys.all,
  queryFn: ({ signal }) => listContractors(signal),
  enabled: computed(() => !!request.value?.contractorId),
})
const contractor = computed(() => {
  const found = contractors.data.value?.find((item) => item.id === request.value?.contractorId)
  return found ? contractorName(found) : ''
})
/** The server offers scheduling and refuses it, so an assigned request stays there. */
const stuck = computed(
  () =>
    request.value?.status === 'assigned' &&
    !actions.value.some((action) => action === 'start_work' || action === 'complete'),
)

const asked = ref<RequestAction | null>(null)
watch(
  () => props.id,
  () => (asked.value = null),
)
const variant = (action: RequestAction) =>
  action === 'put_on_hold' || action === 'reject' || action === 'cancel' ? 'outline' : 'default'
</script>

<template>
  <div
    class="@container mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-3 py-2"
    data-testid="request-page"
  >
    <header class="flex items-start gap-3">
      <Button variant="outline" size="icon-sm" class="mt-0.5 shrink-0 rounded-full" as-child>
        <RouterLink
          :to="backTo"
          :aria-label="t('maintenance.requests.detail.back')"
          data-testid="request-back"
        >
          <ArrowLeft />
        </RouterLink>
      </Button>
      <div v-if="request" class="grid min-w-0 gap-1">
        <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
          <h1 class="text-xl font-semibold tracking-tight wrap-anywhere">
            {{ request.title || t('maintenance.requests.detail.title') }}
          </h1>
          <Badge :variant="statusVariant(request.status)" data-testid="request-status">
            {{ label('statuses', request.status) }}
          </Badge>
          <Badge v-if="request.priority" :variant="priorityVariant(request.priority)">
            {{ label('priorities', request.priority) }}
          </Badge>
        </div>
        <p class="text-table text-muted-foreground wrap-anywhere">{{ request.property }}</p>
      </div>
      <h1 v-else class="text-xl font-semibold tracking-tight">
        {{ t('maintenance.requests.detail.title') }}
      </h1>
    </header>

    <Alert v-if="loadErrorKey" variant="destructive" role="alert" data-testid="request-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(loadErrorKey) }}
        <Button v-if="canRetry" variant="outline" size="sm" @click="query.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div
      v-else-if="!request"
      class="grid gap-3"
      role="status"
      :aria-label="t('maintenance.requests.detail.loading')"
    >
      <Skeleton class="h-16 rounded-xl" />
      <Skeleton class="h-64 rounded-xl" />
    </div>

    <template v-else>
      <Alert
        v-if="request.status === 'rejected' || request.status === 'cancelled'"
        :variant="request.status === 'rejected' ? 'destructive' : 'default'"
        data-testid="request-closed"
      >
        <CircleAlert />
        <AlertDescription class="wrap-anywhere">
          {{ t(`maintenance.requests.detail.closed.${request.status}`) }}
          <span v-if="request.rejectionReason" class="font-medium">
            {{ request.rejectionReason }}
          </span>
        </AlertDescription>
      </Alert>
      <div v-else-if="progress >= 0" class="grid gap-2 rounded-xl border bg-card p-3">
        <ProgressSteps
          :label="t('maintenance.requests.detail.progress')"
          :current="progress"
          :steps="steps"
        />
      </div>

      <Alert v-if="transitions.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('maintenance.requests.detail.actionsError') }}
          <Button variant="outline" size="sm" @click="transitions.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-else-if="actions.length"
        class="flex flex-wrap justify-end gap-2"
        data-testid="request-actions"
      >
        <Button
          v-for="action in actions"
          :key="action"
          :variant="variant(action)"
          size="sm"
          :class="(action === 'reject' || action === 'cancel') && 'text-destructive'"
          :disabled="transitions.isFetching.value"
          :data-testid="`action-${action}`"
          @click="asked = action"
        >
          {{ t(`maintenance.requests.action.${action}.button`) }}
        </Button>
      </div>

      <Alert v-if="request.status === 'assigned' && !request.contractorId" data-testid="nobody">
        <CircleAlert />
        <AlertDescription>{{ t('maintenance.requests.detail.nobodyAssigned') }}</AlertDescription>
      </Alert>
      <Alert v-if="stuck && transitions.data.value" data-testid="stuck">
        <CircleAlert />
        <AlertDescription>{{ t('maintenance.requests.detail.cannotStart') }}</AlertDescription>
      </Alert>

      <div class="grid items-start gap-3 @3xl:grid-cols-[minmax(0,1fr)_20rem]">
        <div class="grid min-w-0 gap-3">
          <RequestOverview :request="request" :contractor="contractor" />
          <EntityFilesList
            :key="request.id"
            :title="t('maintenance.requests.detail.attachments')"
            :empty="t('maintenance.requests.detail.noAttachments')"
            :query="{ entityType: 'maintenance_request', entityId: request.id }"
          />
          <RequestAttachmentUpload :key="request.id" :request-id="request.id" />
          <RequestMessages :messages="request.messages" />
        </div>
        <aside class="grid min-w-0 gap-3">
          <RequestPlace :key="request.id" :request="request" />
        </aside>
      </div>

      <ApproveRequestDialog v-if="asked === 'approve'" :request="request" @close="asked = null" />
      <AssignRequestDialog
        v-else-if="asked === 'assign'"
        :id="request.id"
        :title="request.title"
        @close="asked = null"
      />
      <CompleteRequestDialog
        v-else-if="asked === 'complete'"
        :id="request.id"
        :title="request.title"
        @close="asked = null"
      />
      <RequestActionDialog
        v-else-if="asked"
        :id="request.id"
        :title="request.title"
        :action="asked"
        @close="asked = null"
      />
    </template>
  </div>
</template>
