<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, PauseCircle } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { formatDate } from '@/lib/format'
import { changeOwnerSuccessionStatus, getOwnerSuccession, ownerKeys } from '../api'
import { ownerErrorKey } from '../composables/useOwnerDetails'
import { isPersonOwner, type ApiOwner, type SuccessionAction } from '../types'
import OwnerDetailSection from './OwnerDetailSection.vue'
import OwnerSuccessionDialog from './OwnerSuccessionDialog.vue'

/**
 * The owner's succession (maagi-ui's OwnerSuccessionCard): an estate's case
 * (pending, verified, disputed), why its payouts are held, and for a person
 * a discreet "Report a death". Payouts to an estate are held until its case
 * and its primary legal representative are both verified.
 */
const props = defineProps<{ owner: ApiOwner; canEdit: boolean; canApprove: boolean }>()

const { t, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const query = useQuery({
  queryKey: computed(() => ownerKeys.succession(props.owner.id)),
  queryFn: ({ signal }) => getOwnerSuccession(props.owner.id, signal),
  retry: false,
})
const view = computed(() => query.data.value)
const theCase = computed(() => view.value?.case ?? null)
const isEstate = computed(() => props.owner.owner_type === 'succession')
const canReport = computed(() => isPersonOwner(props.owner.owner_type) && props.canEdit)
/** Joint ownership and organisations without a case show nothing. */
const visible = computed(
  () => !!theCase.value || !!view.value?.payout_held || isEstate.value || canReport.value,
)

const reload = () =>
  Promise.all([
    queryClient.invalidateQueries({ queryKey: ownerKeys.succession(props.owner.id) }),
    queryClient.invalidateQueries({ queryKey: ownerKeys.detail(props.owner.id) }),
  ])

// ---- Status changes -----------------------------------------------------------------
const confirming = ref<SuccessionAction | null>(null)
const change = useMutation({
  mutationFn: (action: SuccessionAction) => changeOwnerSuccessionStatus(props.owner.id, action),
  onSuccess: () => toast.success(t('owners.succession.updated')),
  onSettled: () => {
    confirming.value = null
    void reload()
  },
})
const actions = computed<SuccessionAction[]>(() => {
  const status = theCase.value?.status
  return (['verify', 'dispute', 'reopen'] as const).filter(
    (a) => !(a === 'verify' && status === 'verified') && !(a === 'dispute' && status === 'disputed') && !(a === 'reopen' && status === 'pending'),
  )
})

// ---- Details --------------------------------------------------------------------------
/** undefined: closed; 'edit' or 'report'. */
const dialog = ref<'edit' | 'report'>()
const reportAs = computed(() => ({
  salutation: props.owner.salutation ?? '',
  name: [props.owner.first_name, props.owner.last_name].filter(Boolean).join(' '),
}))
function saved() {
  toast.success(t(dialog.value === 'report' ? 'owners.succession.report.done' : 'owners.succession.saved'))
  dialog.value = undefined
  void reload()
}

const s = (key: string, params?: Record<string, unknown>) => t(`owners.succession.${key}`, params ?? {})
const notRecorded = computed(() => s('notRecorded'))
const dateOf = (value?: string | null) => (value ? formatDate(value, locale.value) || notRecorded.value : notRecorded.value)
const deceased = computed(() => {
  const c = theCase.value
  if (!c?.deceased_name) return notRecorded.value
  return [c.deceased_salutation ? t(`owners.salutations.${c.deceased_salutation}`) : '', c.deceased_name]
    .filter(Boolean)
    .join(' ')
})
const statusVariant = (status: string) =>
  status === 'verified' ? 'success' : status === 'disputed' ? 'destructive' : 'warning'

function goToRepresentatives() {
  document.querySelector('[data-testid="owner-representatives"]')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<template>
  <div v-if="visible" class="grid gap-3" data-testid="owner-succession">
    <Alert
      v-if="view?.payout_held"
      class="border-warning/40 bg-warning/5"
      role="alert"
      data-testid="succession-payout-held"
    >
      <PauseCircle class="text-warning" />
      <AlertTitle>{{ s('held.title') }}</AlertTitle>
      <AlertDescription class="grid gap-1.5">
        <p data-testid="succession-held-reason">
          {{ view.payout_hold_reason ? s(`held.${view.payout_hold_reason}`) : '' }}
        </p>
        <Button
          v-if="view.payout_hold_reason === 'representative_not_verified'"
          type="button"
          variant="link"
          size="sm"
          class="h-auto w-fit p-0"
          data-testid="succession-go-representatives"
          @click="goToRepresentatives"
        >
          {{ s('held.goToRepresentatives') }}
        </Button>
      </AlertDescription>
    </Alert>

    <OwnerDetailSection
      v-if="theCase || isEstate"
      :title="s('title')"
      :description="s('subtitle')"
      data-testid="succession-card"
    >
      <template #actions>
        <Badge v-if="theCase" :variant="statusVariant(theCase.status)" data-testid="succession-status">
          {{ s(`status.${theCase.status}`) }}
        </Badge>
      </template>

      <Skeleton v-if="query.isPending.value" class="h-16" />
      <Alert v-else-if="query.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ s('loadError') }}
          <Button type="button" variant="outline" size="sm" @click="query.refetch()">{{ t('common.retry') }}</Button>
        </AlertDescription>
      </Alert>
      <template v-else-if="theCase">
        <dl class="grid gap-3 text-sm sm:grid-cols-2" data-testid="succession-details">
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">{{ s('deceased') }}</dt>
            <dd data-testid="succession-deceased">{{ deceased }}</dd>
          </div>
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">{{ s('deathDate') }}</dt>
            <dd>{{ dateOf(theCase.death_date) }}</dd>
          </div>
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">{{ s('reportedOn') }}</dt>
            <dd>{{ dateOf(theCase.reported_on) }}</dd>
          </div>
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">{{ s('heirCount') }}</dt>
            <dd data-testid="succession-heirs">{{ theCase.heir_count || notRecorded }}</dd>
          </div>
          <div v-if="theCase.notes" class="grid gap-0.5 sm:col-span-2">
            <dt class="text-xs text-muted-foreground">{{ s('notes') }}</dt>
            <dd class="whitespace-pre-line">{{ theCase.notes }}</dd>
          </div>
        </dl>
        <Alert v-if="change.error.value" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(ownerErrorKey(change.error.value)) }}</AlertDescription>
        </Alert>
        <div v-if="canEdit || canApprove" class="flex flex-wrap gap-2">
          <Button
            v-if="canEdit"
            type="button"
            variant="outline"
            size="sm"
            data-testid="succession-edit"
            @click="dialog = 'edit'"
          >
            {{ s('edit') }}
          </Button>
          <template v-if="canApprove">
            <Button
              v-for="action in actions"
              :key="action"
              type="button"
              :variant="action === 'verify' ? 'default' : 'outline'"
              size="sm"
              :disabled="change.isPending.value"
              :data-testid="`succession-${action}`"
              @click="confirming = action"
            >
              {{ s(action) }}
            </Button>
          </template>
        </div>
      </template>
      <Button
        v-else-if="canEdit"
        type="button"
        variant="outline"
        size="sm"
        class="w-fit"
        data-testid="succession-record"
        @click="dialog = 'edit'"
      >
        {{ s('edit') }}
      </Button>
    </OwnerDetailSection>

    <Button
      v-else-if="canReport && query.isSuccess.value"
      type="button"
      variant="link"
      size="sm"
      class="h-auto w-fit p-0 text-muted-foreground"
      data-testid="succession-report"
      @click="dialog = 'report'"
    >
      {{ s('report.action') }}
    </Button>

    <OwnerSuccessionDialog
      v-if="dialog"
      :owner-id="owner.id"
      :current="theCase"
      :report="dialog === 'report' ? reportAs : undefined"
      @saved="saved"
      @close="dialog = undefined"
    />
    <ConfirmActionDialog
      :open="!!confirming"
      :title="confirming ? s(confirming) : ''"
      :description="confirming ? s(`confirm.${confirming}`) : ''"
      :confirm-label="confirming ? s(confirming) : ''"
      :destructive="confirming === 'dispute'"
      :pending="change.isPending.value"
      @confirm="confirming && change.mutate(confirming)"
      @cancel="confirming = null"
    />
  </div>
</template>
