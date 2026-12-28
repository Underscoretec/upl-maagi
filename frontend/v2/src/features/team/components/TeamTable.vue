<script setup lang="ts">
import { computed } from 'vue'
import {
  ArrowDown,
  ArrowUp,
  Ban,
  ChevronsUpDown,
  KeyRound,
  LoaderCircle,
  RefreshCw,
  SquarePen,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate } from '@/lib/format'
import { initialsOf } from '@/lib/initials'
import { memberStatusVariant, roleLabel, statusLabel } from '../display'
import type { MemberSort } from '../members'
import type { TeamMember } from '../types'

const props = defineProps<{
  members: TeamMember[]
  loading?: boolean
  /** May edit members and resend and revoke invitations. */
  canManage: boolean
  /** Key of the row whose invitation is being sent again or revoked. */
  busyKey?: string | null
  /** Members whose status may not change, and why: yourself or the last owner. */
  locks?: ReadonlyMap<string, 'self' | 'lastOwner'>
  sort?: MemberSort | null
}>()
/** Keys of the ticked rows. */
const selected = defineModel<string[]>('selected', { default: () => [] })
const emit = defineEmits<{
  resend: [member: TeamMember]
  revoke: [member: TeamMember]
  edit: [member: TeamMember]
  toggleActive: [member: TeamMember]
  resetPassword: [member: TeamMember]
  sort: [column: MemberSort['by']]
}>()

const { t, te, locale } = useI18n()

const COLUMNS = [
  { id: 'member', sort: 'member' },
  { id: 'role' },
  { id: 'status', sort: 'status' },
  { id: 'opened', sort: 'opened' },
  { id: 'lastActive' },
] as const
const SHOWN_ROLES = 2

const timeOf = (iso: string) =>
  new Intl.DateTimeFormat(locale.value, { timeStyle: 'short' }).format(new Date(iso))

const direction = (by?: string) => (by && props.sort?.by === by ? props.sort.dir : null)
const ariaSort = (by?: string) => {
  const dir = direction(by)
  return dir ? (dir === 'asc' ? 'ascending' : 'descending') : undefined
}

const allState = computed(() => {
  const ticked = props.members.filter((member) => selected.value.includes(member.key)).length
  if (!ticked) return false
  return ticked === props.members.length ? true : 'indeterminate'
})
const selectAll = (on: boolean) => {
  selected.value = on ? props.members.map((member) => member.key) : []
}
const select = (key: string, on: boolean) => {
  selected.value = on ? [...selected.value, key] : selected.value.filter((other) => other !== key)
}
</script>

<template>
  <div class="overflow-hidden rounded-xl border">
    <Table :aria-busy="loading">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead v-if="canManage" class="w-10 pl-4">
            <Checkbox
              :model-value="allState"
              :aria-label="t('team.table.selectAll')"
              :disabled="loading"
              data-testid="select-all"
              @update:model-value="selectAll($event === true)"
            />
          </TableHead>
          <TableHead
            v-for="column in COLUMNS"
            :key="column.id"
            class="whitespace-nowrap text-muted-foreground first:pl-4"
            :aria-sort="'sort' in column ? ariaSort(column.sort) : undefined"
          >
            <Button
              v-if="'sort' in column"
              variant="ghost"
              size="xs"
              class="-mx-2 font-medium text-muted-foreground"
              :data-testid="`team-sort-${column.id}`"
              @click="emit('sort', column.sort)"
            >
              {{ t(`team.columns.${column.id}`) }}
              <ArrowUp v-if="direction(column.sort) === 'asc'" aria-hidden="true" />
              <ArrowDown v-else-if="direction(column.sort) === 'desc'" aria-hidden="true" />
              <ChevronsUpDown v-else class="opacity-50" aria-hidden="true" />
            </Button>
            <template v-else>{{ t(`team.columns.${column.id}`) }}</template>
          </TableHead>
          <TableHead v-if="canManage" class="pr-4 text-right text-muted-foreground">
            {{ t('team.columns.actions') }}
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="team-row-skeleton">
          <TableCell v-if="canManage" class="pl-4"><Skeleton class="size-4" /></TableCell>
          <TableCell v-for="column in COLUMNS" :key="column.id" class="first:pl-4">
            <Skeleton class="h-4 w-24" />
          </TableCell>
          <TableCell v-if="canManage"><Skeleton class="ml-auto h-7 w-24" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow
          v-for="member in members"
          :key="member.key"
          :data-state="selected.includes(member.key) ? 'selected' : undefined"
          data-testid="team-row"
        >
          <TableCell v-if="canManage" class="pl-4">
            <Checkbox
              :model-value="selected.includes(member.key)"
              :aria-label="t('team.table.select', { name: member.name })"
              data-testid="select-member"
              @update:model-value="select(member.key, $event === true)"
            />
          </TableCell>
          <TableCell class="first:pl-4">
            <div class="flex min-w-48 items-center gap-3">
              <Avatar class="size-8" aria-hidden="true">
                <AvatarFallback class="bg-muted text-xs font-semibold">{{
                  initialsOf(member.name)
                }}</AvatarFallback>
              </Avatar>
              <div class="grid min-w-0">
                <span class="max-w-64 truncate font-medium" :title="member.name">{{
                  member.name
                }}</span>
                <span
                  v-if="!member.invitation"
                  class="max-w-64 truncate text-xs text-muted-foreground"
                  :title="member.email"
                  >{{ member.email }}</span
                >
              </div>
            </div>
          </TableCell>
          <TableCell>
            <div v-if="member.roles.length" class="flex flex-wrap gap-1">
              <Badge
                v-for="role in member.roles.slice(0, SHOWN_ROLES)"
                :key="role.slug"
                variant="muted"
              >
                {{ roleLabel(t, te, role) }}
              </Badge>
              <Badge
                v-if="member.roles.length > SHOWN_ROLES"
                variant="outline"
                :title="
                  member.roles
                    .slice(SHOWN_ROLES)
                    .map((role) => roleLabel(t, te, role))
                    .join(', ')
                "
              >
                +{{ member.roles.length - SHOWN_ROLES }}
              </Badge>
            </div>
            <span v-else class="text-muted-foreground">{{ t('team.table.noRole') }}</span>
          </TableCell>
          <TableCell>
            <Badge :variant="memberStatusVariant(member.status)">
              {{ statusLabel(t, te, member.status) }}
            </Badge>
          </TableCell>
          <TableCell class="whitespace-nowrap">
            <div v-if="member.invitation" class="grid justify-items-start gap-0.5">
              <Badge :variant="member.invitation.expired ? 'destructive' : 'info'">
                {{
                  t(
                    member.invitation.expired
                      ? 'team.table.invitationExpired'
                      : 'team.table.invitationPending',
                  )
                }}
              </Badge>
              <span v-if="member.invitation.expiresAt" class="text-xs text-muted-foreground">
                {{
                  t(member.invitation.expired ? 'team.table.expired' : 'team.table.expires', {
                    date: formatDate(member.invitation.expiresAt, locale),
                  })
                }}
              </span>
            </div>
            <span v-else class="text-muted-foreground">--</span>
          </TableCell>
          <TableCell class="whitespace-nowrap tabular-nums">
            <div v-if="member.lastLoginAt" class="grid">
              <span>{{ formatDate(member.lastLoginAt, locale) }}</span>
              <span class="text-xs text-muted-foreground">{{ timeOf(member.lastLoginAt) }}</span>
            </div>
            <span v-else class="text-muted-foreground">
              {{ member.invitation ? '--' : t('team.table.never') }}
            </span>
          </TableCell>
          <TableCell v-if="canManage" class="pr-4">
            <div class="flex items-center justify-end gap-2">
              <template v-if="member.invitation">
                <Button
                  variant="outline"
                  size="icon-sm"
                  :disabled="!!busyKey"
                  :aria-label="t('team.actions.resend', { email: member.email })"
                  :title="t('team.actions.resend', { email: member.email })"
                  data-testid="resend-invitation"
                  @click="emit('resend', member)"
                >
                  <LoaderCircle v-if="busyKey === member.key" class="animate-spin" />
                  <RefreshCw v-else />
                </Button>
                <Button
                  variant="outline"
                  size="icon-sm"
                  :disabled="!!busyKey"
                  :aria-label="t('team.actions.revoke', { email: member.email })"
                  :title="t('team.actions.revoke', { email: member.email })"
                  data-testid="revoke-invitation"
                  @click="emit('revoke', member)"
                >
                  <Ban />
                </Button>
              </template>
              <template v-else>
                <!-- The reason is on the wrapper: a disabled switch shows no tooltip. -->
                <span
                  class="mr-1 inline-flex"
                  :title="
                    locks?.has(member.key)
                      ? t(`team.edit.lock.${locks.get(member.key)}`)
                      : undefined
                  "
                >
                  <Switch
                    :model-value="member.status === 'active'"
                    :disabled="locks?.has(member.key)"
                    :aria-label="
                      t(
                        member.status === 'active'
                          ? 'team.actions.deactivateOf'
                          : 'team.actions.activateOf',
                        { name: member.name },
                      )
                    "
                    data-testid="member-toggle-active"
                    @update:model-value="emit('toggleActive', member)"
                  />
                  <span
                    v-if="locks?.has(member.key)"
                    class="sr-only"
                    data-testid="member-lock-reason"
                  >
                    {{ t(`team.edit.lock.${locks.get(member.key)}`) }}
                  </span>
                </span>
                <Button
                  variant="outline"
                  size="icon-sm"
                  :aria-label="t('team.actions.resetPasswordOf', { name: member.name })"
                  :title="t('team.actions.resetPassword')"
                  data-testid="member-reset-password"
                  @click="emit('resetPassword', member)"
                >
                  <KeyRound />
                </Button>
                <Button
                  variant="outline"
                  size="icon-sm"
                  :aria-label="t('team.actions.edit', { name: member.name })"
                  :title="t('team.actions.edit', { name: member.name })"
                  data-testid="edit-member"
                  @click="emit('edit', member)"
                >
                  <SquarePen />
                </Button>
              </template>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
