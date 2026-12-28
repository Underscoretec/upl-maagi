<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  Ban,
  CircleAlert,
  CircleCheck,
  CircleX,
  ClipboardList,
  EllipsisVertical,
  KeyRound,
  LoaderCircle,
  Plus,
  Send,
  Truck,
  UsersRound,
  X,
} from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ListPagination from '@/components/ListPagination.vue'
import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useToast } from '@/composables/useToast'
import { forgotPassword } from '@/features/auth/api'
import { useAuthStore } from '@/features/auth/store'
import { formatDateTime, formatNumber } from '@/lib/format'
import { listTeamUsers, resendInvitation, revokeInvitation, teamKeys, updateMember } from '../api'
import { isLastOwner } from '../edit'
import { buildMembers } from '../members'
import { memberStatusVariant, roleLabel } from '../display'
import { isRetryable, memberErrorKey, teamErrorKey } from '../errors'
import {
  actOnRenterInvitation,
  listPartyInvitations,
  partyKeys,
  type ApiPartyInvitation,
  type PartyType,
} from '../parties'
import { TEAM_PAGE_SIZE, TEAM_PAGE_SIZES } from '../types'
import InvitePartyDialog from './InvitePartyDialog.vue'
import TeamPageSize from './TeamPageSize.vue'

/** The Owners, Renters and Vendors tabs: that party's invitations and accounts. */
const props = defineProps<{
  party: PartyType
  /** Where the invite button shows: beside the tab bar. */
  actions: HTMLElement | null
}>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()
const route = useRoute()
const router = useRouter()

const { data, error, isPending, isError, refetch } = useQuery({
  queryKey: partyKeys.list(props.party),
  queryFn: ({ signal }) => listPartyInvitations(props.party, signal),
})
const invitations = computed(() => data.value ?? [])
const pendingCount = computed(
  () => invitations.value.filter((row) => row.status === 'pending').length,
)
const waiting = computed(
  () =>
    new Set(
      invitations.value
        .filter((row) => row.status === 'pending')
        .map((row) => row.email.toLowerCase()),
    ),
)
const figure = (value: number) => (data.value ? formatNumber(value, locale.value) : '—')

const pageSize = computed(() => {
  const asked = Number(route.query.size)
  return (TEAM_PAGE_SIZES as readonly number[]).includes(asked) ? asked : TEAM_PAGE_SIZE
})
const totalPages = computed(() => Math.ceil(invitations.value.length / pageSize.value))
const page = computed(() => {
  const asked = Number(route.query.page)
  const valid = Number.isSafeInteger(asked) && asked > 0 ? asked : 1
  return Math.min(valid, Math.max(totalPages.value, 1))
})
const rows = computed(() =>
  invitations.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value),
)
const setPage = (next: number) =>
  void router.replace({ query: { ...route.query, page: next > 1 ? next : undefined } })
const setPageSize = (size: number) =>
  void router.replace({
    query: { ...route.query, page: undefined, size: size === TEAM_PAGE_SIZE ? undefined : size },
  })

// Hides buttons only: the server is the security boundary.
const canManage = computed(() => auth.can('users:write'))
const inviting = ref(false)

const statusText = (status: string) =>
  te(`team.invitationStatuses.${status}`) ? t(`team.invitationStatuses.${status}`) : status
const statusVariant = (status: string) =>
  status === 'accepted'
    ? 'success'
    : status === 'cancelled' || status === 'revoked'
      ? 'destructive'
      : memberStatusVariant(status)

type Kind = 'resend' | 'revoke' | 'activate' | 'deactivate' | 'reset'
type Action = { row: ApiPartyInvitation; kind: Kind }

/** An owner's account can also be the agency's owner: never lock the last one out. */
class LastOwnerError extends Error {}
async function keepAnOwner(userId: string) {
  const users = await queryClient.fetchQuery({
    queryKey: teamKeys.users(),
    queryFn: ({ signal }) => listTeamUsers(signal),
    staleTime: 0,
  })
  const members = buildMembers(users, [])
  const target = members.find((member) => member.id === userId)
  if (target && isLastOwner(target, members)) throw new LastOwnerError()
}
const isSelf = (row: ApiPartyInvitation) => row.user_id === auth.user?.id

const action = useMutation({
  mutationFn: async ({ row, kind }: Action) => {
    if (kind === 'reset') await forgotPassword(row.email)
    else if (kind === 'activate' || kind === 'deactivate') {
      if (kind === 'deactivate') await keepAnOwner(row.user_id!)
      await updateMember(row.user_id!, { status: kind === 'activate' ? 'active' : 'inactive' })
    } else if (props.party === 'renter') await actOnRenterInvitation(row.id, kind)
    else await (kind === 'resend' ? resendInvitation : revokeInvitation)(row.id)
  },
})

/** The action waiting for a yes; `shown` keeps the dialog's text while it closes. */
const asked = ref<Action | null>(null)
const shown = ref<Action | null>(null)
watch(asked, (value) => {
  if (value) shown.value = value
})

const doneKey = (kind: Kind) =>
  kind === 'resend' || kind === 'revoke' ? `team.done.${kind}` : `team.account.${kind}.done`

async function run(current: Action) {
  if (action.isPending.value) return
  try {
    await action.mutateAsync(current)
    toast.success(t(doneKey(current.kind), { email: current.row.email }))
  } catch (failure) {
    const account = current.kind === 'activate' || current.kind === 'deactivate'
    const key =
      failure instanceof LastOwnerError
        ? 'team.edit.lock.lastOwner'
        : account
          ? memberErrorKey(failure)
          : teamErrorKey(failure)
    toast.error(t(key))
  }
  asked.value = null
  await queryClient.invalidateQueries({ queryKey: teamKeys.all })
}

const dialogKey = computed(() =>
  shown.value?.kind === 'revoke' ? 'team.revoke' : `team.account.${shown.value?.kind}`,
)
const COLUMNS = ['invitee', 'role', 'status', 'sent']
const resending = (row: ApiPartyInvitation) =>
  action.isPending.value &&
  action.variables.value?.kind === 'resend' &&
  action.variables.value.row.id === row.id
</script>

<template>
  <div class="grid grid-cols-1 gap-5">
    <Teleport :to="props.actions" :disabled="!props.actions">
      <Button
        v-if="canManage && party !== 'vendor'"
        shape="pill"
        :disabled="!data"
        data-testid="invite-party"
        @click="inviting = true"
      >
        <Plus />
        {{ t(`team.party.invite.${party}`) }}
      </Button>
    </Teleport>

    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <StatCard
        :label="t('team.party.total')"
        :value="figure(invitations.length)"
        :icon="ClipboardList"
      />
      <StatCard :label="t('team.stats.pending')" :value="figure(pendingCount)" :icon="CircleX" />
    </div>

    <Alert v-if="party === 'vendor'" data-testid="vendors-soon">
      <Truck />
      <AlertTitle>{{ t('team.vendors.title') }}</AlertTitle>
      <AlertDescription>{{ t('team.vendors.description') }}</AlertDescription>
    </Alert>

    <Alert v-if="isError" variant="destructive" role="alert" data-testid="party-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(teamErrorKey(error)) }}</span>
        <Button v-if="isRetryable(error)" variant="outline" size="sm" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty v-if="data && !data.length" class="border py-14" data-testid="party-empty">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <UsersRound class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t('team.party.empty') }}</EmptyTitle>
      </EmptyHeader>
    </Empty>

    <template v-else-if="isPending || data">
      <div class="overflow-hidden rounded-xl border">
        <Table :aria-busy="isPending">
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead
                v-for="column in COLUMNS"
                :key="column"
                class="text-muted-foreground first:pl-4"
              >
                {{ t(`team.party.columns.${column}`) }}
              </TableHead>
              <TableHead v-if="canManage" class="w-24">
                <span class="sr-only">{{ t('team.columns.actions') }}</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody v-if="isPending">
            <TableRow v-for="n in 4" :key="n">
              <TableCell v-for="column in COLUMNS" :key="column" class="first:pl-4">
                <Skeleton class="h-4 w-24" />
              </TableCell>
              <TableCell v-if="canManage"><Skeleton class="h-7 w-7" /></TableCell>
            </TableRow>
          </TableBody>
          <TableBody v-else>
            <TableRow v-for="row in rows" :key="row.id" data-testid="party-row">
              <TableCell class="pl-4">
                <div class="grid min-w-48">
                  <span class="max-w-64 truncate font-medium" :title="row.target || row.email">{{
                    row.target || row.email
                  }}</span>
                  <span
                    v-if="row.target && row.target !== row.email"
                    class="max-w-64 truncate text-xs text-muted-foreground"
                    >{{ row.email }}</span
                  >
                </div>
              </TableCell>
              <TableCell>
                <Badge v-if="row.role" variant="muted">
                  {{ roleLabel(t, te, { slug: row.role }) }}
                </Badge>
                <span v-else class="text-muted-foreground">—</span>
              </TableCell>
              <TableCell>
                <Badge :variant="statusVariant(row.status)">{{ statusText(row.status) }}</Badge>
              </TableCell>
              <TableCell class="whitespace-nowrap text-muted-foreground tabular-nums">
                {{ row.sent_at ? formatDateTime(row.sent_at, locale) : '—' }}
              </TableCell>
              <TableCell v-if="canManage" class="pr-4 text-right whitespace-nowrap">
                <template v-if="row.status === 'pending'">
                  <Button
                    variant="outline"
                    size="icon-sm"
                    class="mr-1"
                    :disabled="action.isPending.value"
                    :aria-label="t('team.actions.resend', { email: row.email })"
                    :title="t('team.actions.resend', { email: row.email })"
                    data-testid="party-resend"
                    @click="run({ row, kind: 'resend' })"
                  >
                    <LoaderCircle v-if="resending(row)" class="animate-spin" />
                    <Send v-else />
                  </Button>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    :disabled="action.isPending.value"
                    :aria-label="t('team.actions.revoke', { email: row.email })"
                    :title="t('team.actions.revoke', { email: row.email })"
                    data-testid="party-revoke"
                    @click="asked = { row, kind: 'revoke' }"
                  >
                    <X />
                  </Button>
                </template>
                <DropdownMenu v-else-if="row.user_id">
                  <DropdownMenuTrigger as-child>
                    <Button
                      variant="outline"
                      size="icon-sm"
                      :aria-label="t('team.actions.more', { name: row.target || row.email })"
                      data-testid="party-more"
                    >
                      <EllipsisVertical />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end" class="w-auto min-w-44">
                    <DropdownMenuItem
                      data-testid="party-reset"
                      @select="asked = { row, kind: 'reset' }"
                    >
                      <KeyRound />
                      {{ t('team.actions.resetPassword') }}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      :disabled="isSelf(row) && row.user_active"
                      data-testid="party-toggle-active"
                      @select="asked = { row, kind: row.user_active ? 'deactivate' : 'activate' }"
                    >
                      <Ban v-if="row.user_active" />
                      <CircleCheck v-else />
                      {{ t(row.user_active ? 'team.actions.deactivate' : 'team.actions.activate') }}
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <ListPagination
        v-if="data"
        :page="page"
        :page-size="pageSize"
        :total="invitations.length"
        :total-pages="totalPages"
        @update:page="setPage"
      >
        <TeamPageSize :model-value="pageSize" @update:model-value="setPageSize" />
      </ListPagination>
    </template>

    <InvitePartyDialog
      v-if="party !== 'vendor'"
      v-model:open="inviting"
      :party="party"
      :waiting="waiting"
    />

    <ConfirmActionDialog
      :open="!!asked"
      :title="shown ? t(`${dialogKey}.title`) : ''"
      :description="
        shown
          ? t(`${dialogKey}.description`, { email: shown.row.email, name: shown.row.target })
          : ''
      "
      :confirm-label="shown ? t(`${dialogKey}.confirm`) : ''"
      :destructive="shown?.kind === 'revoke' || shown?.kind === 'deactivate'"
      :pending="action.isPending.value"
      @confirm="asked && run(asked)"
      @cancel="asked = null"
    />
  </div>
</template>
