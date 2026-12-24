<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { formatPhone } from '@/lib/phone'
import { leaseKeys, listLeaseParties, removeLeaseParty } from '../api'
import type { ApiLease, ApiLeaseParty } from '../types'
import LeasePartyForm from './LeasePartyForm.vue'

/** The renters and other people attached to the lease: add, edit, remove. */
const props = defineProps<{ lease: ApiLease }>()

const { t, te } = useI18n()
const auth = useAuthStore()

const { data, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => [...leaseKeys.all, 'parties', props.lease.id] as const),
  queryFn: ({ signal }) => listLeaseParties(props.lease.id, signal),
})
const parties = computed(() => data.value ?? [])
const adding = shallowRef(false)
const editing = shallowRef<ApiLeaseParty | null>(null)
const removing = shallowRef<ApiLeaseParty | null>(null)

const nameOf = (party: ApiLeaseParty) =>
  party.renter_name || party.full_name || party.renter_code || '—'

const toast = useToast()
const queryClient = useQueryClient()
const removal = useMutation({
  mutationFn: (party: ApiLeaseParty) => removeLeaseParty(props.lease.id, party.id),
  onSuccess: () =>
    toast.success(t('leases.detail.partyList.removed'), { testId: 'lease-party-removed' }),
  onError: (error) =>
    toast.error(
      t(
        `leases.detail.partyList.errors.${isApiError(error) && error.status === 403 ? 'forbidden' : 'remove'}`,
      ),
    ),
  onSettled: async () => {
    removing.value = null
    await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
  },
})

const roleLabel = (role: string) => {
  const key = `leases.detail.partyList.roles.${role}`
  return te(key) ? t(key) : role
}
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-parties">
    <CardHeader class="flex flex-wrap items-start justify-between gap-2 px-4 sm:px-6">
      <div class="grid gap-1">
        <CardTitle>
          <h2 class="text-base">{{ t('leases.detail.partyList.title') }}</h2>
        </CardTitle>
        <p class="text-sm text-muted-foreground">{{ t('leases.detail.partyList.description') }}</p>
      </div>
      <Button
        v-if="auth.can('leases:write') && data && !adding"
        size="sm"
        data-testid="lease-party-add"
        @click="((adding = true), (editing = null))"
      >
        {{ t('leases.detail.partyList.add') }}
      </Button>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 text-sm sm:px-6">
      <Skeleton v-if="isPending" class="h-8" />
      <div v-else-if="isError" class="flex flex-wrap items-center justify-between gap-2">
        <p class="text-muted-foreground" role="alert">
          {{ t('leases.detail.partyList.loadError') }}
        </p>
        <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
      </div>
      <p v-else-if="!parties.length" class="text-muted-foreground">
        {{ t('leases.detail.partyList.empty') }}
      </p>
      <ul v-else class="grid gap-2">
        <li
          v-for="party in parties"
          :key="party.id"
          class="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
          data-testid="lease-party-row"
        >
          <div class="grid min-w-0 gap-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="truncate font-medium">{{ nameOf(party) }}</span>
              <Badge variant="secondary">{{ roleLabel(party.role) }}</Badge>
            </div>
            <div class="flex flex-wrap gap-x-3 text-muted-foreground">
              <span v-if="party.phone">{{ formatPhone(party.phone) }}</span>
              <span v-if="party.email" class="break-all">{{ party.email }}</span>
              <span v-if="party.responsible_share != null">
                {{ t('leases.detail.partyList.shareValue', { share: party.responsible_share }) }}
              </span>
            </div>
          </div>
          <div v-if="auth.can('leases:write')" class="flex gap-1">
            <Button
              variant="ghost"
              size="sm"
              class="text-primary"
              :aria-label="t('leases.detail.partyList.editName', { name: nameOf(party) })"
              data-testid="lease-party-edit"
              @click="((editing = party), (adding = false))"
            >
              {{ t('leases.detail.partyList.edit') }}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              class="text-destructive"
              :aria-label="t('leases.detail.partyList.removeName', { name: nameOf(party) })"
              data-testid="lease-party-remove"
              @click="removing = party"
            >
              {{ t('leases.detail.partyList.remove') }}
            </Button>
          </div>
        </li>
      </ul>
      <LeasePartyForm
        v-if="editing"
        :key="editing.id"
        :lease-id="lease.id"
        :taken="[]"
        :party="editing"
        @close="editing = null"
      />
      <LeasePartyForm
        v-if="adding"
        :lease-id="lease.id"
        :taken="parties.flatMap((p) => p.renter_id ?? [])"
        @close="adding = false"
      />
    </CardContent>
    <ConfirmActionDialog
      :open="!!removing"
      :title="t('leases.detail.partyList.removeTitle', { name: removing ? nameOf(removing) : '' })"
      :description="t('leases.detail.partyList.removeDescription')"
      :confirm-label="t('leases.detail.partyList.remove')"
      destructive
      :pending="removal.isPending.value"
      @confirm="removing && removal.mutate(removing)"
      @cancel="removing = null"
    />
  </Card>
</template>
