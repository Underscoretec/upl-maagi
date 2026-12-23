<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Plus } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { isRetryable, renterErrorKey } from '../errors'
import {
  listRepresentatives,
  removeRepresentative,
  representativeKey,
  updateRepresentative,
  type ApiRepresentative,
} from '../representatives'
import { isPersonType, type ApiRenter } from '../types'
import RenterRepresentativeDialog from './RenterRepresentativeDialog.vue'
import RenterSection from './RenterSection.vue'

const props = defineProps<{ renter: ApiRenter }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()
const canWrite = computed(() => auth.can('renters:write'))

const list = useQuery({
  queryKey: computed(() => representativeKey(props.renter.id)),
  queryFn: ({ signal }) => listRepresentatives(props.renter.id, signal),
  retry: false,
})
/** A server without this feature answers 404. */
const unavailable = computed(() => isApiError(list.error.value) && list.error.value.status === 404)
const reload = () => queryClient.invalidateQueries({ queryKey: representativeKey(props.renter.id) })

type Change = 'primary' | 'verify' | 'reject' | 'remove'
const change = useMutation({
  mutationFn: ({ id, kind }: { id: string; kind: Change }) =>
    kind === 'remove'
      ? removeRepresentative(props.renter.id, id)
      : updateRepresentative(
          props.renter.id,
          id,
          kind === 'primary' ? { is_primary: true } : { action: kind },
        ),
  onSettled: reload,
})
const removing = ref<ApiRepresentative | null>(null)
async function run(id: string, kind: Change) {
  if (change.isPending.value) return
  try {
    await change.mutateAsync({ id, kind })
    toast.success(t(`renters.representatives.${kind === 'remove' ? 'removed' : 'updated'}`))
  } catch {
    // Shown in the card.
  }
  removing.value = null
}

/** undefined: closed; null: a new one. */
const editing = ref<ApiRepresentative | null>()
function saved() {
  editing.value = undefined
  toast.success(t('renters.representatives.saved'))
  void reload()
}

const label = (group: 'roles' | 'status', value: string) =>
  te(`renters.representatives.${group}.${value}`)
    ? t(`renters.representatives.${group}.${value}`)
    : value
const statusVariant = (status: string) =>
  status === 'verified' ? 'success' : status === 'rejected' ? 'destructive' : 'muted'
const period = (rep: ApiRepresentative) =>
  [
    rep.effective_from &&
      t('renters.representatives.since', {
        date: formatDate(rep.effective_from, locale.value),
      }),
    rep.effective_to &&
      t('renters.representatives.until', { date: formatDate(rep.effective_to, locale.value) }),
  ]
    .filter(Boolean)
    .join(' · ')
</script>

<template>
  <RenterSection :title="t('renters.representatives.title')">
    <template #actions>
      <Button
        v-if="canWrite && list.isSuccess.value"
        variant="outline"
        size="sm"
        class="rounded-full"
        data-testid="add-representative"
        @click="editing = null"
      >
        <Plus aria-hidden="true" />{{ t('renters.representatives.add') }}
      </Button>
    </template>

    <Skeleton v-if="list.isPending.value" class="h-16" />
    <p v-else-if="unavailable" class="text-sm text-muted-foreground">
      {{ t('renters.representatives.unavailable') }}
    </p>
    <Alert v-else-if="list.isError.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(renterErrorKey(list.error.value)) }}
        <Button
          v-if="isRetryable(list.error.value)"
          variant="outline"
          size="sm"
          @click="list.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
    <template v-else>
      <Alert v-if="change.error.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(renterErrorKey(change.error.value)) }}</AlertDescription>
      </Alert>
      <p v-if="!list.data.value?.length" class="text-sm text-muted-foreground">
        {{ t('renters.representatives.empty') }}
      </p>
      <ul v-else class="grid divide-y rounded-lg border">
        <li
          v-for="rep in list.data.value"
          :key="rep.id"
          class="flex flex-wrap items-center justify-between gap-3 px-3 py-2.5"
          data-testid="representative"
        >
          <div class="grid min-w-0 gap-0.5">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="text-sm font-medium">{{ rep.full_name }}</span>
              <Badge variant="muted">{{ label('roles', rep.role) }}</Badge>
              <Badge v-if="rep.is_primary" variant="info">
                {{ t('renters.representatives.primary') }}
              </Badge>
              <Badge :variant="statusVariant(rep.verification_status ?? '')">
                {{ label('status', rep.verification_status || 'unverified') }}
              </Badge>
            </div>
            <span class="text-xs break-words text-muted-foreground">
              {{ [rep.phone, rep.email, period(rep)].filter(Boolean).join(' · ') }}
            </span>
          </div>
          <div v-if="canWrite" class="flex flex-wrap gap-1">
            <Button variant="ghost" size="sm" @click="editing = rep">
              {{ t('renters.representatives.editShort') }}
            </Button>
            <Button
              v-if="!rep.is_primary"
              variant="ghost"
              size="sm"
              :disabled="change.isPending.value"
              @click="run(rep.id, 'primary')"
            >
              {{ t('renters.representatives.makePrimary') }}
            </Button>
            <Button
              v-if="rep.verification_status !== 'verified'"
              variant="ghost"
              size="sm"
              :disabled="change.isPending.value"
              data-testid="verify-representative"
              @click="run(rep.id, 'verify')"
            >
              {{ t('renters.representatives.verify') }}
            </Button>
            <Button
              v-if="rep.verification_status !== 'rejected'"
              variant="ghost"
              size="sm"
              :disabled="change.isPending.value"
              @click="run(rep.id, 'reject')"
            >
              {{ t('renters.representatives.reject') }}
            </Button>
            <Button variant="ghost" size="sm" class="text-destructive" @click="removing = rep">
              {{ t('renters.representatives.remove') }}
            </Button>
          </div>
        </li>
      </ul>
    </template>

    <RenterRepresentativeDialog
      v-if="editing !== undefined"
      :renter-id="renter.id"
      :representative="editing"
      :default-role="isPersonType(renter.renter_type) ? 'contact' : 'legal_representative'"
      @saved="saved"
      @close="editing = undefined"
    />
    <ConfirmActionDialog
      :open="!!removing"
      :title="t('renters.representatives.remove')"
      :description="t('renters.representatives.confirmRemove', { name: removing?.full_name ?? '' })"
      :confirm-label="t('renters.representatives.remove')"
      destructive
      :pending="change.isPending.value"
      @confirm="removing && run(removing.id, 'remove')"
      @cancel="removing = null"
    />
  </RenterSection>
</template>
