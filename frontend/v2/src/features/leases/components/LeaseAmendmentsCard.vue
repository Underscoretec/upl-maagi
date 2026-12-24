<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { CircleAlert, Plus } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatMoney } from '@/lib/format'
import { amendmentErrorKey, isPending } from '../amendments'
import { approveAmendment, leaseKeys, listAmendments, rejectAmendment } from '../api'
import type { ApiLease, ApiLeaseAmendment } from '../types'
import AmendmentCreateDialog from './AmendmentCreateDialog.vue'
import RejectReasonDialog from './RejectReasonDialog.vue'

/** The changes made to a running lease, and those waiting for approval. */
const props = defineProps<{ lease: ApiLease }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const auth = useAuthStore()
const queryClient = useQueryClient()

const amendments = useQuery({
  queryKey: computed(() => leaseKeys.amendments(props.lease.id)),
  queryFn: ({ signal }) => listAmendments(props.lease.id, signal),
})

// The API checks no permission here: this hides the buttons, it does not protect.
const canWrite = computed(() => auth.can('leases:write') && props.lease.status === 'active')

const creating = shallowRef(false)
const approving = shallowRef<ApiLeaseAmendment | null>(null)
const rejecting = shallowRef<ApiLeaseAmendment | null>(null)

const approval = useMutation({
  mutationFn: (amendment: ApiLeaseAmendment) => approveAmendment(props.lease.id, amendment.id),
  onSuccess: () => toast.success(t('leases.detail.amendments.approve.success')),
  onError: (error) => toast.error(t(amendmentErrorKey(error))),
  // Success or not, the lease may have changed.
  onSettled: () => queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
})
async function approve() {
  if (!approving.value) return
  await approval.mutateAsync(approving.value).catch(() => undefined)
  approving.value = null
}

const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '—')
const money = (value?: { amount: number; currency: string } | null) =>
  value ? formatMoney(value, locale.value) : '—'
/** An extension the lease has since passed: approving it would shorten the lease. */
const outdated = (a: ApiLeaseAmendment) =>
  !!a.new_end_date && a.new_end_date.slice(0, 10) <= props.lease.end_date.slice(0, 10)
const label = (group: 'types' | 'statuses', value: string) => {
  const key = `leases.detail.amendments.${group}.${value}`
  return te(key) ? t(key) : value
}
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-amendments">
    <CardHeader class="flex flex-wrap items-center justify-between gap-2 px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.amendments.title') }}</h2>
      </CardTitle>
      <Button
        v-if="canWrite"
        variant="outline"
        size="sm"
        data-testid="amendment-new"
        @click="creating = true"
      >
        <Plus />
        {{ t('leases.detail.amendments.new') }}
      </Button>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 text-sm sm:px-6">
      <Skeleton v-if="amendments.isPending.value" class="h-12" />
      <Alert v-else-if="amendments.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.detail.amendments.loadError') }}
          <Button variant="outline" size="sm" @click="amendments.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <p v-else-if="!amendments.data.value?.length" class="text-muted-foreground">
        {{ t('leases.detail.amendments.empty') }}
      </p>
      <ul v-else class="divide-y rounded-lg border">
        <li
          v-for="a in amendments.data.value"
          :key="a.id"
          class="grid gap-1 px-3 py-2.5"
          data-testid="amendment"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium">{{ label('types', a.amendment_type) }}</span>
            <span class="font-mono text-xs text-muted-foreground">{{ a.amendment_number }}</span>
            <Badge :variant="isPending(a.status) ? 'warning' : 'muted'" class="ml-auto">
              {{ label('statuses', a.status) }}
            </Badge>
          </div>
          <p v-if="a.new_rent" class="tabular-nums">
            {{
              t('leases.detail.amendments.rent', {
                from: money(a.previous_rent),
                to: money(a.new_rent),
              })
            }}
          </p>
          <p v-if="a.new_end_date" class="tabular-nums">
            {{
              t('leases.detail.amendments.end', {
                from: day(a.previous_end_date),
                to: day(a.new_end_date),
              })
            }}
          </p>
          <p class="text-muted-foreground">
            {{ t('leases.detail.amendments.effective', { date: day(a.effective_date) }) }}
          </p>
          <p class="break-words whitespace-pre-line">{{ a.description }}</p>
          <p v-if="a.rejection_reason" class="text-destructive">
            {{ t('leases.detail.amendments.rejectedBecause', { reason: a.rejection_reason }) }}
          </p>
          <template v-if="canWrite && isPending(a.status)">
            <p v-if="outdated(a)" class="text-muted-foreground">
              {{ t('leases.detail.amendments.outdated', { date: day(lease.end_date) }) }}
            </p>
            <div class="flex flex-wrap gap-2 pt-1">
              <Button
                size="sm"
                :disabled="outdated(a)"
                data-testid="amendment-approve"
                @click="approving = a"
              >
                {{ t('leases.detail.amendments.approve.button') }}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                class="text-destructive hover:text-destructive"
                data-testid="amendment-reject"
                @click="rejecting = a"
              >
                {{ t('leases.detail.amendments.reject.button') }}
              </Button>
            </div>
          </template>
        </li>
      </ul>
    </CardContent>

    <AmendmentCreateDialog v-if="creating" :lease="lease" @close="creating = false" />
    <RejectReasonDialog
      v-if="rejecting"
      :title="t('leases.detail.amendments.reject.title', { number: rejecting.amendment_number })"
      :description="t('leases.detail.amendments.reject.description')"
      :success="t('leases.detail.amendments.reject.success')"
      :reject="(reason: string) => rejectAmendment(lease.id, rejecting!.id, reason)"
      :error-key-of="amendmentErrorKey"
      @close="rejecting = null"
    />
    <ConfirmActionDialog
      :open="!!approving"
      :title="
        t('leases.detail.amendments.approve.title', {
          number: approving?.amendment_number ?? '',
        })
      "
      :description="t('leases.detail.amendments.approve.description')"
      :confirm-label="t('leases.detail.amendments.approve.button')"
      :pending="approval.isPending.value"
      @confirm="approve"
      @cancel="approving = null"
    />
  </Card>
</template>
