<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Plus, UsersRound } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ListSearch from '@/components/ListSearch.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { formatNumber } from '@/lib/format'
import { archiveOwnerGroup, listOwnerGroups, ownerKeys } from '../../api'
import type { OwnerGroup } from '../../types'
import OwnerGroupDialog from './OwnerGroupDialog.vue'
import OwnerGroupSheet from './OwnerGroupSheet.vue'

/**
 * Portfolio → Owners → Owner groups (maagi-ui's OwnerGroupsTab): the agency's
 * active groups, searched here; a group opens on the right with its members.
 */
const { t, locale } = useI18n()
const g = (key: string, params?: Record<string, unknown>, n?: number) =>
  t(`owners.groups.${key}`, params ?? {}, n ?? 1)
const auth = useAuthStore()
const canEdit = computed(() => auth.can('owners:write'))
const toast = useToast()
const queryClient = useQueryClient()

const { data, isPending, isError, refetch } = useQuery({
  queryKey: ownerKeys.groups(),
  queryFn: ({ signal }) => listOwnerGroups(signal),
})
const search = ref('')
const groups = computed(() => {
  const term = search.value.trim().toLowerCase()
  const all = data.value ?? []
  return term
    ? all.filter((group) => `${group.name} ${group.description ?? ''}`.toLowerCase().includes(term))
    : all
})

const openId = ref<string | null>(null)
/** The dialog: null closed, 'new' to create, or the group to edit. */
const editing = ref<OwnerGroup | 'new' | null>(null)
const archiving = ref<OwnerGroup | null>(null)

async function onSaved(group: OwnerGroup) {
  const created = editing.value === 'new'
  editing.value = null
  toast.success(g(created ? 'created' : 'saved', { name: group.name }))
  await queryClient.invalidateQueries({ queryKey: ownerKeys.groups() })
  if (created) openId.value = group.id
}
function editOpen() {
  const group = queryClient.getQueryData<OwnerGroup>(ownerKeys.group(openId.value ?? ''))
  if (group) editing.value = group
}
function archiveOpen() {
  const group = queryClient.getQueryData<OwnerGroup>(ownerKeys.group(openId.value ?? ''))
  if (group) archiving.value = group
}
async function confirmArchive() {
  const group = archiving.value
  if (!group) return
  archiving.value = null
  try {
    await archiveOwnerGroup(group.id)
    openId.value = null
    toast.success(g('archived', { name: group.name }))
    await queryClient.invalidateQueries({ queryKey: ownerKeys.groups() })
  } catch {
    toast.error(g('errors.archiveFailed', { name: group.name }))
  }
}
</script>

<template>
  <div class="grid min-w-0 grid-cols-1 gap-5">
    <div class="flex flex-wrap items-center gap-2">
      <ListSearch
        v-model="search"
        :label="g('search')"
        :placeholder="g('search')"
        data-testid="groups-search"
      />
      <ToolbarButton
        v-if="canEdit"
        variant="default"
        class="ml-auto"
        data-testid="groups-create"
        @click="editing = 'new'"
      >
        <Plus />
        {{ g('create') }}
      </ToolbarButton>
    </div>

    <Alert v-if="isError" variant="destructive" role="alert" data-testid="groups-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ g('errors.load') }}
        <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="isPending" class="grid gap-2" data-testid="groups-loading">
      <Skeleton v-for="n in 4" :key="n" class="h-12 rounded-lg" />
    </div>

    <Empty v-else-if="!groups.length" class="border py-14" data-testid="groups-empty">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <UsersRound class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ g(search ? 'noMatchTitle' : 'emptyTitle') }}</EmptyTitle>
        <EmptyDescription>{{ g(search ? 'noMatchHint' : 'emptyHint') }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button v-if="search" variant="outline" @click="search = ''">{{ t('owners.empty.clearFilters') }}</Button>
        <Button v-else-if="canEdit" @click="editing = 'new'"><Plus />{{ g('create') }}</Button>
      </EmptyContent>
    </Empty>

    <div v-else class="overflow-hidden rounded-xl border">
      <Table data-testid="groups-table">
        <TableHeader class="bg-muted/50">
          <TableRow class="hover:bg-transparent">
            <TableHead class="pl-4 text-muted-foreground">{{ g('name') }}</TableHead>
            <TableHead class="text-muted-foreground">{{ g('type') }}</TableHead>
            <TableHead class="text-muted-foreground">{{ g('members') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="group in groups" :key="group.id" :data-testid="`group-row-${group.id}`">
            <TableCell class="pl-4">
              <Button
                variant="link"
                class="h-auto p-0 font-medium text-foreground"
                :data-testid="`group-open-${group.id}`"
                @click="openId = group.id"
              >
                {{ group.name }}
              </Button>
              <p v-if="group.description" class="max-w-md truncate text-xs text-muted-foreground">
                {{ group.description }}
              </p>
            </TableCell>
            <TableCell>
              <Badge variant="outline">{{ g(`types.${group.group_type}`) }}</Badge>
              <Badge v-if="group.is_system" variant="secondary" class="ml-1">{{ g('system') }}</Badge>
            </TableCell>
            <TableCell class="tabular-nums">
              {{ g('memberCount', { n: formatNumber(group.member_count ?? 0, locale) }, group.member_count ?? 0) }}
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <OwnerGroupSheet
      v-if="openId"
      :group-id="openId"
      :can-edit="canEdit"
      @close="openId = null"
      @edit="editOpen"
      @archive="archiveOpen"
    />
    <OwnerGroupDialog
      v-if="editing"
      :group="editing === 'new' ? null : editing"
      @close="editing = null"
      @saved="onSaved"
    />
    <ConfirmActionDialog
      :open="!!archiving"
      :title="g('archiveTitle')"
      :description="g('archiveBody', { name: archiving?.name ?? '' })"
      :confirm-label="g('archive')"
      destructive
      @confirm="confirmArchive"
      @cancel="archiving = null"
    />
  </div>
</template>
