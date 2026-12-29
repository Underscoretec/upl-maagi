import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ownerDirectoryApi } from '@/services/ownerDirectoryApi'
import { ownerRepresentativesApi } from '@/services/ownerRepresentativesApi'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { useToast } from '@/composables/useToast'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import { ownersToCsv, type DirectoryOwner } from '../utils/ownerDirectory'
import type { useOwnerDirectory } from './useOwnerDirectory'

export type BulkActionId = 'assignContact' | 'addToGroup' | 'deactivate' | 'activate'
export type BulkReason = 'alreadyActive' | 'alreadyInactive' | 'alreadyContact' | 'alreadyInGroup' | 'failed'

export interface BulkOutcome {
  action: BulkActionId
  succeeded: DirectoryOwner[]
  skipped: Array<{ owner: DirectoryOwner; reason: BulkReason }>
  failed: Array<{ owner: DirectoryOwner; reason: BulkReason }>
}

const STATUS_CHUNK = 100
const CONTACT_PARALLEL = 4

/** Runs `fn` over `list` with at most `limit` calls in flight, keeping each result in place. */
async function mapLimited<T, R>(list: T[], limit: number, fn: (item: T) => Promise<R>): Promise<R[]> {
  const out: R[] = new Array(list.length)
  let next = 0
  const worker = async () => {
    while (next < list.length) {
      const i = next++
      out[i] = await fn(list[i])
    }
  }
  await Promise.all(Array.from({ length: Math.min(limit, list.length) }, worker))
  return out
}

/** Export, Assign contact, Add to group and Activate / Deactivate for the selected owners. */
export function useOwnerBulkActions(dir: ReturnType<typeof useOwnerDirectory>, labels: { category: (c?: string | null) => string }) {
  const { t } = useI18n()
  const toast = useToast()
  
  const busy = ref(false)
  const outcome = ref<BulkOutcome | null>(null)
  const showAssign = ref(false)
  const showGroup = ref(false)

  const selected = computed(() => dir.selectedOwners.value)
  const hasActive = computed(() => selected.value.some((o) => (o.status ?? 'active') === 'active'))
  const hasInactive = computed(() => selected.value.some((o) => o.status === 'inactive'))
  const nameOf = (o: DirectoryOwner) => ownerDisplayName(o)

  async function finish(result: BulkOutcome) {
    outcome.value = result
    const message = t('ownerDirectory.result.announce', {
      action: t(`ownerDirectory.result.title.${result.action}`),
      done: result.succeeded.length,
      skipped: result.skipped.length,
      failed: result.failed.length,
    })
    dir.announce(message)
    if (result.failed.length) toast.error(message)
    else toast.success(message)
    await dir.refreshKeeping(result.failed.map((f) => f.owner.id))
  }

  function exportSelected() {
    const owners = selected.value
    if (!owners.length) return
    const csv = ownersToCsv(owners, {
      header: ['name', 'legalName', 'reference', 'category', 'email', 'phone', 'contact', 'contactPhone', 'status'].map((k) =>
        t(`ownerDirectory.export.${k}`),
      ),
      category: (c) => labels.category(c),
      status: (s) => t(`ownerDirectory.status.${s === 'inactive' ? 'inactive' : 'active'}`),
      displayName: nameOf,
    })
    // The BOM lets spreadsheets read the accents.
    const blob = new Blob(['﻿', csv], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `owners_selected_${new Date().toISOString().slice(0, 10)}.csv`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
    const message = t('ownerDirectory.export.done', { count: owners.length }, owners.length)
    dir.announce(message)
    toast.success(message)
  }

  async function changeStatus(status: 'active' | 'inactive') {
    const action: BulkActionId = status === 'inactive' ? 'deactivate' : 'activate'
    const owners = selected.value
    const targets = owners.filter((o) => (o.status ?? 'active') !== status)
    const skipped = owners
      .filter((o) => (o.status ?? 'active') === status)
      .map((owner) => ({ owner, reason: (status === 'inactive' ? 'alreadyInactive' : 'alreadyActive') as BulkReason }))
    if (!targets.length) {
      await finish({ action, succeeded: [], skipped, failed: [] })
      return
    }
    const ok = await confirmDialog({
      title: t(`ownerDirectory.confirm.${action}Title`),
      message: t(`ownerDirectory.confirm.${action}Many`, { count: targets.length }, targets.length),
      confirmLabel: t(`ownerDirectory.bulk.${action}`),
      tone: status === 'inactive' ? 'danger' : 'default',
    })
    if (!ok) return
    busy.value = true
    const succeeded: DirectoryOwner[] = []
    const failed: BulkOutcome['failed'] = []
    try {
      for (let i = 0; i < targets.length; i += STATUS_CHUNK) {
        const chunk = targets.slice(i, i + STATUS_CHUNK)
        try {
          const results = await ownerDirectoryApi.bulkStatus(chunk.map((o) => o.id), status)
          const byId = new Map(results.map((r) => [r.owner_id, r]))
          for (const owner of chunk) {
            if (byId.get(owner.id)?.status === 'success') succeeded.push(owner)
            else failed.push({ owner, reason: 'failed' })
          }
        } catch {
          for (const owner of chunk) failed.push({ owner, reason: 'failed' })
        }
      }
    } finally {
      busy.value = false
    }
    dir.patchOwners(succeeded.map((o) => o.id), { status })
    await finish({ action, succeeded, skipped, failed })
  }

  async function assignContact(input: { salutation: string; full_name: string; phone: string }) {
    showAssign.value = false
    busy.value = true
    const succeeded: DirectoryOwner[] = []
    const skipped: BulkOutcome['skipped'] = []
    const failed: BulkOutcome['failed'] = []
    try {
      const wanted = input.full_name.trim().toLowerCase()
      const todo: DirectoryOwner[] = []
      for (const o of selected.value) {
        if ((o.primary_contact?.full_name ?? '').trim().toLowerCase() === wanted) skipped.push({ owner: o, reason: 'alreadyContact' })
        else todo.push(o)
      }
      await mapLimited(todo, CONTACT_PARALLEL, async (owner) => {
        try {
          await ownerRepresentativesApi.create(owner.id, {
            role: 'contact',
            full_name: input.full_name,
            salutation: input.salutation || undefined,
            phone: input.phone || undefined,
            is_primary: true,
          })
          succeeded.push(owner)
        } catch {
          failed.push({ owner, reason: 'failed' })
        }
      })
    } finally {
      busy.value = false
    }
    await finish({ action: 'assignContact', succeeded, skipped, failed })
  }

  async function addToGroup(groupId: string) {
    showGroup.value = false
    busy.value = true
    const succeeded: DirectoryOwner[] = []
    const skipped: BulkOutcome['skipped'] = []
    const failed: BulkOutcome['failed'] = []
    try {
      let members = new Set<string>()
      try {
        members = new Set(await ownerDirectoryApi.groupMemberIds(groupId))
      } catch {
        /* the server rejects duplicates itself; they then count as failed */
      }
      const todo: DirectoryOwner[] = []
      for (const o of selected.value) {
        if (members.has(o.id)) skipped.push({ owner: o, reason: 'alreadyInGroup' })
        else todo.push(o)
      }
      if (todo.length) {
        try {
          await ownerDirectoryApi.addToGroup(groupId, todo.map((o) => o.id))
          succeeded.push(...todo)
        } catch {
          failed.push(...todo.map((owner) => ({ owner, reason: 'failed' as BulkReason })))
        }
      }
    } finally {
      busy.value = false
    }
    await finish({ action: 'addToGroup', succeeded, skipped, failed })
  }

  return { busy, outcome, showAssign, showGroup, hasActive, hasInactive, exportSelected, changeStatus, assignContact, addToGroup }
}
