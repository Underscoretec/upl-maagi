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
import { formatDate, formatMoney, type Money } from '@/lib/format'
import { actOnTransfer, leaseKeys, listTransfers } from '../api'
import { transferErrorKey } from '../transfers'
import { renterName } from '../renterName'
import type { ApiLease, ApiLeaseTransfer, ApiRenterOption } from '../types'
import RejectReasonDialog from './RejectReasonDialog.vue'
import RenterName from './RenterName.vue'
import TransferCreateDialog from './TransferCreateDialog.vue'

/** Moving a running lease to another renter, and the requests waiting. */
const props = defineProps<{ lease: ApiLease }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const auth = useAuthStore()
const queryClient = useQueryClient()

const transfers = useQuery({
  queryKey: computed(() => leaseKeys.transfers(props.lease.id)),
  queryFn: ({ signal }) => listTransfers(props.lease.id, signal),
})

// The API checks no permission here: this hides the buttons, it does not protect.
const canWrite = computed(() => auth.can('leases:write') && props.lease.status === 'active')
const isOpen = (status: string) => ['draft', 'pending_approval', 'approved'].includes(status)
const isWaiting = (status: string) => ['draft', 'pending_approval'].includes(status)
/** Created for a renter who is no longer on the lease. */
const stale = (item: ApiLeaseTransfer) => item.from_renter_id !== props.lease.renter_id

const creating = shallowRef(false)
const rejecting = shallowRef<ApiLeaseTransfer | null>(null)
const confirming = shallowRef<{ item: ApiLeaseTransfer; action: 'approve' | 'cancel' } | null>(null)

const act = useMutation({
  mutationFn: ({ item, action }: NonNullable<typeof confirming.value>) =>
    actOnTransfer(props.lease.id, item.id, action),
  onSuccess: (_data, { action }) => toast.success(t(`leases.detail.transfers.${action}.success`)),
  onError: (error) => toast.error(t(transferErrorKey(error))),
  onSettled: () => queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
})
async function confirm() {
  if (!confirming.value) return
  await act.mutateAsync(confirming.value).catch(() => undefined)
  confirming.value = null
}

const label = (group: 'types' | 'statuses' | 'deposits', value: string) => {
  const key = `leases.detail.transfers.${group}.${value}`
  return te(key) ? t(key) : value
}
const money = (value: Money) => formatMoney(value, locale.value)
/** For the confirmation's sentence: the name the list has already loaded. */
const toName = computed(() => {
  const id = confirming.value?.item.to_renter_id
  if (!id) return ''
  const r = queryClient.getQueryData<ApiRenterOption>(['renters', 'one', id])
  return r ? renterName(r) : t('leases.detail.transfers.unknownRenter')
})
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-transfers">
    <CardHeader class="flex flex-wrap items-center justify-between gap-2 px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.transfers.title') }}</h2>
      </CardTitle>
      <Button
        v-if="canWrite"
        variant="outline"
        size="sm"
        data-testid="transfer-new"
        @click="creating = true"
      >
        <Plus />
        {{ t('leases.detail.transfers.new') }}
      </Button>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 text-sm sm:px-6">
      <Skeleton v-if="transfers.isPending.value" class="h-12" />
      <Alert v-else-if="transfers.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.detail.transfers.loadError') }}
          <Button variant="outline" size="sm" @click="transfers.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <p v-else-if="!transfers.data.value?.length" class="text-muted-foreground">
        {{ t('leases.detail.transfers.empty') }}
      </p>
      <ul v-else class="divide-y rounded-lg border">
        <li
          v-for="item in transfers.data.value"
          :key="item.id"
          class="grid gap-1 px-3 py-2.5"
          data-testid="transfer"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium">{{ label('types', item.transfer_type) }}</span>
            <Badge :variant="isOpen(item.status) ? 'warning' : 'muted'" class="ml-auto">
              {{ label('statuses', item.status) }}
            </Badge>
          </div>
          <p class="flex flex-wrap gap-1.5">
            <RenterName :id="item.from_renter_id" />
            <span aria-hidden="true">→</span>
            <RenterName :id="item.to_renter_id" />
          </p>
          <p class="text-muted-foreground">
            {{
              t('leases.detail.amendments.effective', {
                date: formatDate(item.effective_date, locale),
              })
            }}
            · {{ label('deposits', item.deposit_action) }}
          </p>
          <p v-if="item.new_monthly_rent">
            {{ t('leases.detail.transfers.newRent', { amount: money(item.new_monthly_rent) }) }}
          </p>
          <p v-if="item.transfer_fee">
            {{ t('leases.detail.transfers.fee', { amount: money(item.transfer_fee) }) }}
          </p>
          <p class="break-words whitespace-pre-line">{{ item.description }}</p>
          <p v-if="item.rejection_reason" class="text-destructive">
            {{ t('leases.detail.amendments.rejectedBecause', { reason: item.rejection_reason }) }}
          </p>
          <template v-if="canWrite && isOpen(item.status)">
            <p v-if="stale(item)" class="text-muted-foreground">
              {{ t('leases.detail.transfers.stale') }}
            </p>
            <div class="flex flex-wrap gap-2 pt-1">
              <template v-if="isWaiting(item.status)">
                <Button
                  size="sm"
                  :disabled="stale(item)"
                  data-testid="transfer-approve"
                  @click="confirming = { item, action: 'approve' }"
                >
                  {{ t('leases.detail.transfers.approve.button') }}
                </Button>
                <Button variant="outline" size="sm" @click="rejecting = item">
                  {{ t('leases.detail.amendments.reject.button') }}
                </Button>
              </template>
              <Button
                variant="ghost"
                size="sm"
                class="text-destructive hover:text-destructive"
                @click="confirming = { item, action: 'cancel' }"
              >
                {{ t('leases.detail.transfers.cancel.button') }}
              </Button>
            </div>
          </template>
        </li>
      </ul>
    </CardContent>

    <TransferCreateDialog v-if="creating" :lease="lease" @close="creating = false" />
    <RejectReasonDialog
      v-if="rejecting"
      :title="t('leases.detail.transfers.reject.title')"
      :description="t('leases.detail.transfers.reject.description')"
      :success="t('leases.detail.transfers.reject.success')"
      :reject="(reason: string) => actOnTransfer(lease.id, rejecting!.id, 'reject', reason)"
      :error-key-of="transferErrorKey"
      @close="rejecting = null"
    />
    <ConfirmActionDialog
      :open="!!confirming"
      :title="confirming ? t(`leases.detail.transfers.${confirming.action}.title`) : ''"
      :description="
        confirming
          ? t(`leases.detail.transfers.${confirming.action}.description`, { to: toName })
          : ''
      "
      :confirm-label="confirming ? t(`leases.detail.transfers.${confirming.action}.button`) : ''"
      :destructive="confirming?.action === 'cancel'"
      :pending="act.isPending.value"
      @confirm="confirm"
      @cancel="confirming = null"
    />
  </Card>
</template>
