<script setup lang="ts">
import {
  Ban,
  CircleCheck,
  EllipsisVertical,
  KeyRound,
  LoaderCircle,
  Pencil,
  Send,
  X,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate, formatDateTime, formatRelativeTime } from '@/lib/format'
import { initialsOf } from '@/lib/initials'
import { memberStatusVariant, roleLabel, statusLabel } from '../display'
import type { TeamMember } from '../types'

defineProps<{
  members: TeamMember[]
  loading?: boolean
  /** May edit members and resend and revoke invitations. */
  canManage: boolean
  /** Key of the row whose invitation is being sent again or revoked. */
  busyKey?: string | null
  /** Members whose status may not change, and why: yourself or the last owner. */
  locks?: ReadonlyMap<string, 'self' | 'lastOwner'>
}>()
const emit = defineEmits<{
  resend: [member: TeamMember]
  revoke: [member: TeamMember]
  edit: [member: TeamMember]
  toggleActive: [member: TeamMember]
  resetPassword: [member: TeamMember]
}>()

const { t, te, locale } = useI18n()

const COLUMNS = ['member', 'role', 'status', 'lastActive']
const SHOWN_ROLES = 2

/** As before: "3 days ago" for the last thirty days, then the date and time. */
const lastActive = (iso: string) =>
  Date.now() - Date.parse(iso) < 30 * 86_400_000
    ? formatRelativeTime(iso, locale.value)
    : formatDateTime(iso, locale.value)
</script>

<template>
  <div class="overflow-hidden rounded-xl border">
    <Table :aria-busy="loading">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead
            v-for="column in COLUMNS"
            :key="column"
            class="text-muted-foreground first:pl-4"
          >
            {{ t(`team.columns.${column}`) }}
          </TableHead>
          <TableHead v-if="canManage" class="w-24">
            <span class="sr-only">{{ t('team.columns.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="loading">
        <TableRow v-for="n in 6" :key="n" data-testid="team-row-skeleton">
          <TableCell v-for="column in COLUMNS" :key="column" class="first:pl-4">
            <Skeleton class="h-4 w-24" />
          </TableCell>
          <TableCell v-if="canManage"><Skeleton class="h-7 w-7" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow v-for="member in members" :key="member.key" data-testid="team-row">
          <TableCell class="pl-4">
            <div class="flex min-w-48 items-center gap-3">
              <Avatar class="size-9 rounded-md after:rounded-md" aria-hidden="true">
                <AvatarFallback class="rounded-md bg-muted text-xs font-semibold">{{
                  initialsOf(member.name)
                }}</AvatarFallback>
              </Avatar>
              <div class="grid min-w-0">
                <span class="max-w-64 truncate font-medium" :title="member.name">{{
                  member.name
                }}</span>
                <span
                  class="max-w-64 truncate text-xs text-muted-foreground"
                  :title="member.email"
                  >{{ member.invitation ? t('team.table.invitationPending') : member.email }}</span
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
          <TableCell class="whitespace-nowrap text-muted-foreground tabular-nums">
            <div v-if="member.invitation" class="grid">
              <span>{{ t('team.table.awaiting') }}</span>
              <span
                v-if="member.invitation.expiresAt"
                class="text-xs"
                :class="member.invitation.expired && 'text-destructive'"
              >
                {{
                  t(member.invitation.expired ? 'team.table.expired' : 'team.table.expires', {
                    date: formatDate(member.invitation.expiresAt, locale),
                  })
                }}
              </span>
            </div>
            <template v-else>
              {{ member.lastLoginAt ? lastActive(member.lastLoginAt) : t('team.table.never') }}
            </template>
          </TableCell>
          <TableCell v-if="canManage" class="pr-4 text-right whitespace-nowrap">
            <template v-if="member.invitation">
              <Button
                variant="outline"
                size="icon-sm"
                class="mr-1"
                :disabled="!!busyKey"
                :aria-label="t('team.actions.resend', { email: member.email })"
                :title="t('team.actions.resend', { email: member.email })"
                data-testid="resend-invitation"
                @click="emit('resend', member)"
              >
                <LoaderCircle v-if="busyKey === member.key" class="animate-spin" />
                <Send v-else />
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
                <X />
              </Button>
            </template>
            <template v-else>
              <Button
                variant="outline"
                size="icon-sm"
                class="mr-1"
                :aria-label="t('team.actions.edit', { name: member.name })"
                :title="t('team.actions.edit', { name: member.name })"
                data-testid="edit-member"
                @click="emit('edit', member)"
              >
                <Pencil />
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    :aria-label="t('team.actions.more', { name: member.name })"
                    data-testid="member-more"
                  >
                    <EllipsisVertical />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="w-auto min-w-44">
                  <DropdownMenuItem
                    :disabled="locks?.has(member.key)"
                    data-testid="member-toggle-active"
                    @select="emit('toggleActive', member)"
                  >
                    <Ban v-if="member.status === 'active'" />
                    <CircleCheck v-else />
                    {{
                      t(
                        member.status === 'active'
                          ? 'team.actions.deactivate'
                          : 'team.actions.activate',
                      )
                    }}
                  </DropdownMenuItem>
                  <DropdownMenuLabel
                    v-if="locks?.has(member.key)"
                    class="max-w-56 text-xs font-normal whitespace-normal text-muted-foreground"
                    data-testid="member-lock-reason"
                  >
                    {{ t(`team.edit.lock.${locks.get(member.key)}`) }}
                  </DropdownMenuLabel>
                  <DropdownMenuItem
                    data-testid="member-reset-password"
                    @select="emit('resetPassword', member)"
                  >
                    <KeyRound />
                    {{ t('team.actions.resetPassword') }}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </template>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
