import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'

import { downloadBlob } from '@/lib/download'
import { isApiError } from '@/lib/api'
import {
  bulkUpdateOwnerStatus,
  createOwnerRepresentative,
  exportOwnersCsv,
  importOwnersCsv,
  ownerKeys,
  type BulkOwnerStatus,
} from '../api'
import type { ApiOwner, OwnerListFilters } from '../types'

/** The i18n key of a failed export, in the user's words (never the server's). */
export function exportErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'owners.bulk.errors.generic'
  if (error.status === 403) return 'owners.bulk.errors.forbidden'
  if (error.code === 'network_error') return 'owners.bulk.errors.network'
  if (error.code === 'export_invalid') return 'owners.bulk.errors.exportInvalid'
  return 'owners.bulk.errors.exportFailed'
}

/** The i18n key of a failed bulk status change (when no owner at all was changed). */
export function bulkStatusErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'owners.bulk.errors.generic'
  if (error.status === 403) return 'owners.bulk.errors.forbidden'
  if (error.code === 'network_error') return 'owners.bulk.errors.network'
  return 'owners.bulk.errors.statusFailed'
}

const today = () => new Date().toISOString().slice(0, 10)

/**
 * "Export to CSV": every owner that matches the list's filters, downloaded as
 * `owners-YYYY-MM-DD.csv`. One export at a time: `run` does nothing while one
 * is under way.
 */
export function useOwnerExport(filters: MaybeRefOrGetter<OwnerListFilters>) {
  const mutation = useMutation({
    mutationFn: () => exportOwnersCsv(toValue(filters)),
    onSuccess: (file) => downloadBlob(file, `owners-${today()}.csv`),
  })
  return {
    exporting: mutation.isPending,
    done: mutation.isSuccess,
    errorKey: computed(() =>
      mutation.isError.value ? exportErrorKey(mutation.error.value) : null,
    ),
    run: () => {
      if (!mutation.isPending.value) mutation.mutate()
    },
    reset: mutation.reset,
  }
}

/**
 * "Change status" of several owners (PATCH /owners/bulk-status). Whatever the
 * outcome, the lists, the statistics cards and the pickers are fetched again:
 * some owners may have changed even when the call reports failures.
 */
export function useBulkOwnerStatus() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: { ids: readonly string[]; status: BulkOwnerStatus; reason?: string }) =>
      bulkUpdateOwnerStatus(input.ids, input.status, input.reason),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ownerKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: ownerKeys.stats() }),
        queryClient.invalidateQueries({ queryKey: ownerKeys.directory() }),
      ]),
  })
}

/** The i18n key of a failed import (the request itself failed: no owner is known to be created). */
export function importErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'owners.import.errors.generic'
  if (error.code.startsWith('import_')) return `owners.import.errors.${error.code.slice(7)}`
  if (error.status === 403) return 'owners.import.errors.forbidden'
  if (error.status === 413) return 'owners.import.errors.tooLarge'
  if (error.code === 'network_error') return 'owners.import.errors.network'
  if (error.status === 400) return 'owners.import.errors.unreadable'
  return 'owners.import.errors.failed'
}

/**
 * "Import owners": send the CSV, and fetch the owners, the statistics cards and
 * the pickers again when at least one owner was created.
 */
export function useOwnerImport() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (file: File) => importOwnersCsv(file),
    onSuccess: (result) => {
      if (result.created === 0) return
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: ownerKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: ownerKeys.stats() }),
        queryClient.invalidateQueries({ queryKey: ownerKeys.directory() }),
      ])
    },
  })
}

/** What "Assign contact" did: the owners it set, skipped (already that contact) and failed. */
export interface AssignContactOutcome {
  assigned: string[]
  skipped: string[]
  failed: string[]
}
export interface AssignContactInput {
  salutation: string
  full_name: string
  phone: string
}

/** At most this many requests at once. */
const ASSIGN_PARALLEL = 4

/**
 * Makes one person the main contact of each ticked owner (maagi-ui's "Assign
 * contact"): POST /owners/{id}/representatives with role contact and primary.
 * An owner whose main contact already has this name is skipped.
 */
export async function assignOwnerContact(
  owners: ApiOwner[],
  input: AssignContactInput,
): Promise<AssignContactOutcome> {
  const wanted = input.full_name.trim().toLowerCase()
  const outcome: AssignContactOutcome = { assigned: [], skipped: [], failed: [] }
  const todo = owners.filter((owner) => {
    // primary_contact falls back to the legal representative: only a contact counts.
    const current = owner.primary_contact
    const same =
      current?.role === 'contact' && (current.full_name ?? '').trim().toLowerCase() === wanted
    if (same) outcome.skipped.push(owner.id)
    return !same
  })
  let next = 0
  const worker = async () => {
    while (next < todo.length) {
      const owner = todo[next++]!
      try {
        await createOwnerRepresentative(owner.id, {
          role: 'contact',
          full_name: input.full_name.trim(),
          ...(input.salutation ? { salutation: input.salutation } : {}),
          ...(input.phone ? { phone: input.phone } : {}),
          is_primary: true,
        })
        outcome.assigned.push(owner.id)
      } catch {
        outcome.failed.push(owner.id)
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(ASSIGN_PARALLEL, todo.length) }, worker))
  return outcome
}
