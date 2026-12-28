<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  CircleAlert,
  CircleCheck,
  CircleX,
  ClipboardList,
  Plus,
  UserX,
  UsersRound,
} from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ListSearch from '@/components/ListSearch.vue'
import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { useToast } from '@/composables/useToast'
import { forgotPassword } from '@/features/auth/api'
import { useAuthStore } from '@/features/auth/store'
import { formatNumber } from '@/lib/format'
import { resendInvitation, revokeInvitation, teamKeys, updateMember } from '../api'
import EditMemberDialog from './EditMemberDialog.vue'
import InviteMemberDialog from './InviteMemberDialog.vue'
import TeamTable from './TeamTable.vue'
import TeamBulkBar from './TeamBulkBar.vue'
import { useTeamList } from '../composables/useTeamList'
import { roleLabel } from '../display'
import { isLastOwner } from '../edit'
import { isRetryable, memberErrorKey, teamErrorKey } from '../errors'
import { MEMBER_STATUSES, TEAM_PAGE_SIZES, type MemberStatus, type TeamMember } from '../types'

/** The Staff tab: the agency's staff and pending team invitations. */
const props = defineProps<{
  /** Where the search, filters and invite button show: beside the tab bar. */
  actions: HTMLElement | null
  /** Where the figures show: above the tab bar. */
  summary: HTMLElement | null
}>()
const { t, te, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

const {
  users,
  invitations,
  filters,
  members,
  counts,
  roles,
  rows,
  page,
  pageSize,
  total,
  totalPages,
  setSearch,
  setStatus,
  setRole,
  setPage,
  setPageSize,
  sort,
  toggleSort,
  clear,
} = useTeamList()

// Hides buttons only: the server is the security boundary.
const canManage = computed(() => auth.can('users:write'))
const hasFilters = computed(
  () => !!(filters.value.search || filters.value.status || filters.value.role),
)
const loading = computed(() => users.isPending.value || invitations.isPending.value)
const failed = computed(() => users.isError.value && !users.data.value)

const statusOptions = computed(() =>
  MEMBER_STATUSES.map((value) => ({ value, label: t(`team.statuses.${value}`) })),
)
const roleOptions = computed(() =>
  (roles.data.value ?? []).map((role) => ({ value: role.slug, label: roleLabel(t, te, role) })),
)

const canAssignRoles = computed(() => auth.can('roles:assign'))

/** Why a member's status and roles may not be changed here. */
function lockOf(member: TeamMember): 'self' | 'lastOwner' | null {
  if (member.id === auth.user?.id) return 'self'
  return isLastOwner(member, members.value) ? 'lastOwner' : null
}
const locks = computed(
  () =>
    new Map(
      members.value.flatMap((member) => {
        const lock = member.account ? lockOf(member) : null
        return lock ? [[member.key, lock] as const] : []
      }),
    ),
)

const editing = ref<TeamMember | null>(null)

type AccountAction = { member: TeamMember; kind: 'activate' | 'deactivate' | 'reset' }
/** The account action waiting for a yes. */
const asked = ref<AccountAction | null>(null)
/** Kept while the dialog closes, so its text does not blank out. */
const shown = ref<AccountAction | null>(null)
watch(asked, (value) => {
  if (value) shown.value = value
})

const toggleActive = (member: TeamMember) =>
  (asked.value = { member, kind: member.status === 'active' ? 'deactivate' : 'activate' })

const account = useMutation({
  mutationFn: async ({ member, kind }: AccountAction) => {
    if (kind === 'reset') await forgotPassword(member.email)
    else await updateMember(member.id, { status: kind === 'activate' ? 'active' : 'inactive' })
  },
})

async function confirmAccountAction() {
  const current = asked.value
  if (!current || account.isPending.value) return
  try {
    await account.mutateAsync(current)
    toast.success(t(`team.account.${current.kind}.done`, { email: current.member.email }))
  } catch (error) {
    toast.error(t(memberErrorKey(error)))
  }
  asked.value = null
  if (current.kind !== 'reset') await reload()
}

const inviting = ref(false)
const route = useRoute()
const router = useRouter()
// "?action=invite" opens the dialog, as the old app's links did.
watch(
  () => route.query.action,
  (action) => {
    if (action !== 'invite') return
    if (canManage.value) inviting.value = true
    void router.replace({ query: { ...route.query, action: undefined } })
  },
  { immediate: true },
)

const STATS = ['total', 'active', 'pending', 'inactive'] as const
function figure(stat: (typeof STATS)[number]) {
  // Pending includes invitations: without them the number would be too low.
  const unknown = stat === 'pending' && !invitations.data.value
  const value = unknown ? undefined : counts.value?.[stat]
  return value === undefined ? '—' : formatNumber(value, locale.value)
}

const STAT_ICONS = {
  total: ClipboardList,
  active: CircleCheck,
  pending: CircleX,
  inactive: UserX,
}
/** "View details" filters the list by that figure; "total" shows everyone. */
const viewing = (stat: (typeof STATS)[number]) =>
  stat === 'total' ? null : (stat satisfies MemberStatus)

const selected = ref<string[]>([])
// Another page or filter shows other rows: nothing hidden stays ticked.
watch(
  () => JSON.stringify([filters.value, page.value, pageSize.value]),
  () => (selected.value = []),
)
const selectedMembers = computed(() =>
  rows.value.filter((member) => selected.value.includes(member.key)),
)

function retry() {
  void users.refetch()
  void invitations.refetch()
  void roles.refetch()
}

/** The list may be out of date after any answer, good or bad. */
const reload = () => queryClient.invalidateQueries({ queryKey: teamKeys.all })

const action = useMutation({
  mutationFn: ({ member, kind }: { member: TeamMember; kind: 'resend' | 'revoke' }) =>
    (kind === 'resend' ? resendInvitation : revokeInvitation)(member.id),
})
const busyKey = computed(() =>
  action.isPending.value ? (action.variables.value?.member.key ?? null) : null,
)

const toRevoke = ref<TeamMember | null>(null)

async function run(member: TeamMember, kind: 'resend' | 'revoke') {
  if (action.isPending.value) return
  try {
    await action.mutateAsync({ member, kind })
    toast.success(t(`team.done.${kind}`, { email: member.email }))
  } catch (error) {
    toast.error(t(teamErrorKey(error)))
  }
  toRevoke.value = null
  await reload()
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5">
    <Teleport :to="props.summary" :disabled="!props.summary">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard
          v-for="stat in STATS"
          :key="stat"
          :label="t(`team.stats.${stat}`)"
          :value="figure(stat)"
          :icon="STAT_ICONS[stat]"
          :pressed="stat !== 'total' && filters.status === stat"
          :action-text="t('team.stats.view')"
          :action-testid="`view-${stat}`"
          :link-label="t('team.stats.viewOf', { stat: t(`team.stats.${stat}`) })"
          @action="setStatus(viewing(stat))"
        />
      </div>
    </Teleport>

    <Teleport :to="props.actions" :disabled="!props.actions">
      <div class="flex flex-wrap items-center justify-end gap-2">
        <ListSearch
          :model-value="filters.search"
          :label="t('team.filters.search')"
          :placeholder="t('team.filters.searchPlaceholder')"
          data-testid="team-search"
          @update:model-value="setSearch"
        />
        <FilterPill
          :model-value="filters.status"
          :label="t('team.filters.status')"
          :placeholder="t('team.filters.allStatuses')"
          :options="statusOptions"
          data-testid="status-filter"
          @update:model-value="setStatus($event ?? null)"
        />
        <FilterPill
          :model-value="filters.role"
          :label="t('team.filters.role')"
          :placeholder="t('team.filters.allRoles')"
          :options="roleOptions"
          data-testid="role-filter"
          @update:model-value="setRole($event ?? null)"
        />
        <ClearFiltersButton v-if="hasFilters" data-testid="clear-filters" @click="clear" />
        <Button v-if="canManage" shape="pill" data-testid="invite-member" @click="inviting = true">
          <Plus />
          {{ t('team.invite') }}
        </Button>
      </div>
    </Teleport>

    <Alert v-if="users.isError.value" variant="destructive" role="alert" data-testid="team-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(teamErrorKey(users.error.value)) }}</span>
        <Button
          v-if="isRetryable(users.error.value)"
          variant="outline"
          size="sm"
          data-testid="team-retry"
          @click="retry"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
    <Alert
      v-else-if="invitations.isError.value"
      variant="destructive"
      role="alert"
      data-testid="invitations-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t('team.invitationsFailed') }}</span>
        <Button variant="outline" size="sm" @click="retry">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <Alert v-if="roles.isError.value && !users.isError.value" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t('team.rolesFailed') }}</span>
        <Button variant="outline" size="sm" @click="retry">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <template v-if="!failed">
      <Empty v-if="!loading && total === 0" class="border py-14" data-testid="team-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <UsersRound class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">{{
            t(members.length ? 'team.empty.filteredTitle' : 'team.empty.title')
          }}</EmptyTitle>
          <EmptyDescription>{{
            t(members.length ? 'team.empty.filteredDescription' : 'team.empty.description')
          }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="hasFilters || canManage">
          <Button v-if="hasFilters" variant="outline" @click="clear">{{
            t('common.filter.clearAll')
          }}</Button>
          <Button v-else shape="pill" @click="inviting = true">{{ t('team.inviteFirst') }}</Button>
        </EmptyContent>
      </Empty>

      <template v-else>
        <TeamBulkBar
          v-if="canManage"
          :selected="selectedMembers"
          :members="members"
          :locks="locks"
          @done="selected = $event"
        />
        <TeamTable
          v-model:selected="selected"
          :sort="sort"
          :members="rows"
          :loading="loading"
          :can-manage="canManage"
          :busy-key="busyKey"
          :locks="locks"
          @sort="toggleSort"
          @edit="editing = $event"
          @toggle-active="toggleActive"
          @reset-password="asked = { member: $event, kind: 'reset' }"
          @resend="run($event, 'resend')"
          @revoke="toRevoke = $event"
        />
        <ListPagination
          :page="page"
          :page-size="pageSize"
          :total="total"
          :total-pages="totalPages"
          :page-sizes="TEAM_PAGE_SIZES"
          @update:page="setPage"
          @update:page-size="setPageSize"
        />
      </template>
    </template>

    <EditMemberDialog
      v-model:member="editing"
      :roles="roles.data.value ?? []"
      :can-assign-roles="canAssignRoles"
      :lock="editing ? lockOf(editing) : null"
    />

    <ConfirmActionDialog
      :open="!!asked"
      :title="shown ? t(`team.account.${shown.kind}.title`) : ''"
      :description="
        shown
          ? t(`team.account.${shown.kind}.description`, {
              name: shown.member.name,
              email: shown.member.email,
            })
          : ''
      "
      :confirm-label="shown ? t(`team.account.${shown.kind}.confirm`) : ''"
      :destructive="shown?.kind === 'deactivate'"
      :pending="account.isPending.value"
      @confirm="confirmAccountAction"
      @cancel="asked = null"
    />

    <InviteMemberDialog v-model:open="inviting" :roles="roles.data.value ?? []" />

    <ConfirmActionDialog
      :open="!!toRevoke"
      :title="t('team.revoke.title')"
      :description="t('team.revoke.description', { email: toRevoke?.email ?? '' })"
      :confirm-label="t('team.revoke.confirm')"
      destructive
      :pending="action.isPending.value"
      @confirm="toRevoke && run(toRevoke, 'revoke')"
      @cancel="toRevoke = null"
    />
  </div>
</template>
