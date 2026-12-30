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
import { formatDate } from '@/lib/format'
import { formatPhone } from '@/lib/phone'
import {
  listOwnerRepresentatives,
  ownerKeys,
  removeOwnerRepresentative,
  updateOwnerRepresentative,
} from '../api'
import { ownerErrorKey } from '../composables/useOwnerDetails'
import { useOwnerCountryLists } from '../create/composables/useOwnerCountryLists'
import {
  isPersonOwner,
  OWNER_REPRESENTATIVE_ROLES,
  type ApiOwner,
  type OwnerRepresentative,
} from '../types'
import OwnerDetailSection from './OwnerDetailSection.vue'
import OwnerRepresentativeDialog from './OwnerRepresentativeDialog.vue'

/**
 * The people who act for the owner (maagi-ui's OwnerRepresentativesCard):
 * legal representative, authorised signatory, main contact, payee. The
 * owner's manager mirrors the primary legal representative, and verifying it
 * can lift an estate's payout hold: a change reloads the owner and its
 * succession too.
 */
const props = defineProps<{ owner: ApiOwner; canEdit: boolean; canApprove: boolean }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const { capacityLabel } = useOwnerCountryLists()

const list = useQuery({
  queryKey: computed(() => ownerKeys.representatives(props.owner.id)),
  queryFn: ({ signal }) => listOwnerRepresentatives(props.owner.id, signal),
  retry: false,
})
const roles = computed(() =>
  OWNER_REPRESENTATIVE_ROLES.filter(
    (role) => !(role === 'legal_representative' && isPersonOwner(props.owner.owner_type)),
  ),
)
/** Grouped by role, in the roles' order. */
const sorted = computed(() =>
  [...(list.data.value ?? [])].sort(
    (a, b) =>
      OWNER_REPRESENTATIVE_ROLES.indexOf(a.role as never) -
      OWNER_REPRESENTATIVE_ROLES.indexOf(b.role as never),
  ),
)

const reload = () =>
  Promise.all(
    [ownerKeys.representatives, ownerKeys.succession, ownerKeys.detail].map((key) =>
      queryClient.invalidateQueries({ queryKey: key(props.owner.id) }),
    ),
  )

type Change = 'primary' | 'verify' | 'reject' | 'remove'
const change = useMutation({
  mutationFn: ({ id, kind }: { id: string; kind: Change }) =>
    kind === 'remove'
      ? removeOwnerRepresentative(props.owner.id, id)
      : updateOwnerRepresentative(
          props.owner.id,
          id,
          kind === 'primary' ? { is_primary: true } : { action: kind },
        ),
  onSettled: reload,
})
const removing = ref<OwnerRepresentative | null>(null)
async function run(id: string, kind: Change) {
  if (change.isPending.value) return
  try {
    await change.mutateAsync({ id, kind })
    toast.success(t(`owners.representatives.${kind === 'remove' ? 'removed' : 'updated'}`))
  } catch {
    // Shown in the card.
  }
  removing.value = null
}

/** undefined: closed; null: a new one. */
const editing = ref<OwnerRepresentative | null>()
function saved() {
  toast.success(t(editing.value ? 'owners.representatives.updated' : 'owners.representatives.saved'))
  editing.value = undefined
  void reload()
}

const label = (group: 'roles' | 'status', value: string) =>
  te(`owners.representatives.${group}.${value}`) ? t(`owners.representatives.${group}.${value}`) : value
const statusVariant = (status: string) =>
  status === 'verified' ? 'success' : status === 'rejected' ? 'destructive' : 'muted'
const nameOf = (rep: OwnerRepresentative) =>
  [rep.salutation ? t(`owners.salutations.${rep.salutation}`) : '', rep.full_name].filter(Boolean).join(' ')
const lineOf = (rep: OwnerRepresentative) =>
  [
    rep.capacity ? capacityLabel(rep.capacity) : '',
    rep.phone ? formatPhone(rep.phone) : '',
    rep.email,
    rep.effective_from &&
      t('owners.representatives.since', { date: formatDate(rep.effective_from, locale.value) }),
    rep.effective_to &&
      t('owners.representatives.until', { date: formatDate(rep.effective_to, locale.value) }),
  ]
    .filter(Boolean)
    .join(' · ')
const r = (key: string, params?: Record<string, unknown>) =>
  t(`owners.representatives.${key}`, params ?? {})
</script>

<template>
  <OwnerDetailSection
    :title="r('title')"
    :description="r('subtitle')"
    class="scroll-mt-24"
    data-testid="owner-representatives"
  >
    <template #actions>
      <Button
        v-if="canEdit && list.isSuccess.value"
        type="button"
        variant="outline"
        size="sm"
        data-testid="representative-add"
        @click="editing = null"
      >
        <Plus aria-hidden="true" />{{ r('add') }}
      </Button>
    </template>

    <Skeleton v-if="list.isPending.value" class="h-16" />
    <Alert v-else-if="list.isError.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ r('loadError') }}
        <Button type="button" variant="outline" size="sm" @click="list.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
    <template v-else>
      <Alert v-if="change.error.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(ownerErrorKey(change.error.value)) }}</AlertDescription>
      </Alert>
      <p v-if="!sorted.length" class="text-sm text-muted-foreground">{{ r('empty') }}</p>
      <ul v-else class="grid divide-y rounded-lg border">
        <li
          v-for="rep in sorted"
          :key="rep.id"
          class="flex flex-wrap items-center justify-between gap-3 px-3 py-2.5"
          data-testid="representative"
        >
          <div class="grid min-w-0 gap-0.5">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="text-sm font-medium" data-testid="representative-name">{{ nameOf(rep) }}</span>
              <Badge variant="muted">{{ label('roles', rep.role) }}</Badge>
              <Badge v-if="rep.is_primary" variant="info">{{ r('primary') }}</Badge>
              <Badge
                :variant="statusVariant(rep.verification_status ?? '')"
                data-testid="representative-status"
              >
                {{ label('status', rep.verification_status || 'unverified') }}
              </Badge>
            </div>
            <span class="text-xs break-words text-muted-foreground">{{ lineOf(rep) }}</span>
          </div>
          <div v-if="canEdit || canApprove" class="flex flex-wrap gap-1">
            <template v-if="canEdit">
              <Button type="button" variant="ghost" size="sm" @click="editing = rep">
                {{ r('edit') }}
              </Button>
              <Button
                v-if="!rep.is_primary"
                type="button"
                variant="ghost"
                size="sm"
                :disabled="change.isPending.value"
                @click="run(rep.id, 'primary')"
              >
                {{ r('makePrimary') }}
              </Button>
            </template>
            <template v-if="canApprove">
              <Button
                v-if="rep.verification_status !== 'verified'"
                type="button"
                variant="ghost"
                size="sm"
                :disabled="change.isPending.value"
                data-testid="representative-verify"
                @click="run(rep.id, 'verify')"
              >
                {{ r('verify') }}
              </Button>
              <Button
                v-if="rep.verification_status !== 'rejected'"
                type="button"
                variant="ghost"
                size="sm"
                :disabled="change.isPending.value"
                @click="run(rep.id, 'reject')"
              >
                {{ r('reject') }}
              </Button>
            </template>
            <Button
              v-if="canEdit"
              type="button"
              variant="ghost"
              size="sm"
              class="text-destructive"
              @click="removing = rep"
            >
              {{ r('remove') }}
            </Button>
          </div>
        </li>
      </ul>
    </template>

    <OwnerRepresentativeDialog
      v-if="editing !== undefined"
      :owner-id="owner.id"
      :representative="editing"
      :roles="roles"
      @saved="saved"
      @close="editing = undefined"
    />
    <ConfirmActionDialog
      :open="!!removing"
      :title="r('remove')"
      :description="r('confirmRemove', { name: removing ? nameOf(removing) : '' })"
      :confirm-label="r('remove')"
      destructive
      :pending="change.isPending.value"
      @confirm="removing && run(removing.id, 'remove')"
      @cancel="removing = null"
    />
  </OwnerDetailSection>
</template>
