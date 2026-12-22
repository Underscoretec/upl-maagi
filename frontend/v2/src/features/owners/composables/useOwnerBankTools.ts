import { computed, onScopeDispose, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'

import {
  getBankAccountDetails,
  getBankAccountHistory,
  isOwnerId,
  listBanks,
  listOwnerPaymentDestinations,
  ownerKeys,
  verifyBankAccount,
} from '../api'
import type { OwnerPaymentDestination } from '../types'
import { ownerErrorKey } from './useOwnerDetails'

/** How long numbers in clear stay on screen before they hide on their own. */
export const REVEAL_SECONDS = 60
/** A "number changed" warning shows for this many days after the change. */
export const NUMBER_CHANGE_DAYS = 30

/**
 * Whether `changedAt` is within the last NUMBER_CHANGE_DAYS days. A date in
 * the future (clock skew) counts as recent; an unreadable one does not.
 */
export function numberChangedRecently(changedAt: string | undefined, now = Date.now()): boolean {
  if (!changedAt) return false
  const at = Date.parse(changedAt)
  if (Number.isNaN(at)) return false
  return now - at < NUMBER_CHANGE_DAYS * 24 * 60 * 60 * 1000
}

/**
 * The owner's accounts as payment destinations: verified or not, and when the
 * number last changed. Needs financial:read; without it (or if the call fails)
 * the card simply shows no badge, it never blocks the accounts.
 */
export function useOwnerBankStatus(
  ownerId: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean>,
) {
  const query = useQuery({
    queryKey: computed(() => ownerKeys.bankDestinations(toValue(ownerId))),
    queryFn: ({ signal }) => listOwnerPaymentDestinations(toValue(ownerId), signal),
    enabled: computed(() => isOwnerId(toValue(ownerId)) && toValue(enabled)),
    retry: false,
  })
  /** By account id; only this owner's accounts (the server filters, checked again here). */
  const byId = computed(() => {
    const map = new Map<string, OwnerPaymentDestination>()
    for (const item of query.data.value ?? []) {
      if (item.payee_id === toValue(ownerId)) map.set(item.id, item)
    }
    return map
  })
  return { query, byId }
}

/**
 * One account's numbers in clear, on request. Security:
 * - only an id the screen listed for this owner can be revealed (`allowed`);
 * - one account at a time; nothing is cached (gcTime 0) or retried;
 * - hidden again after REVEAL_SECONDS, when the owner changes, after a write
 *   (`hide`), and when the screen closes.
 * Each reveal is recorded by the server in the account's history.
 */
export function useBankAccountReveal(
  ownerId: MaybeRefOrGetter<string>,
  allowed: MaybeRefOrGetter<readonly string[]>,
) {
  const queryClient = useQueryClient()
  const accountId = ref<string | null>(null)
  let timer: ReturnType<typeof setTimeout> | undefined

  const query = useQuery({
    queryKey: computed(() => ownerKeys.bankDetails(accountId.value ?? '')),
    queryFn: ({ signal }) => getBankAccountDetails(accountId.value!, signal),
    enabled: computed(() => accountId.value !== null),
    gcTime: 0,
    staleTime: 0,
    retry: false,
    refetchOnWindowFocus: false,
  })

  function forget(id: string | null) {
    if (id) queryClient.removeQueries({ queryKey: ownerKeys.bankDetails(id) })
  }
  function hide() {
    clearTimeout(timer)
    forget(accountId.value)
    accountId.value = null
  }
  function reveal(id: string) {
    if (!toValue(allowed).includes(id)) return
    hide()
    accountId.value = id
    timer = setTimeout(hide, REVEAL_SECONDS * 1000)
  }

  // A failed reveal (403, 500…) shows its message once and keeps nothing.
  const errorKey = ref<string | null>(null)
  watch(query.isError, (failed) => {
    if (failed) {
      errorKey.value = ownerErrorKey(query.error.value, 'bank')
      hide()
    }
  })
  watch(accountId, (id) => {
    if (id) errorKey.value = null
  })
  watch(() => toValue(ownerId), hide)
  // An account that disappeared from the list (deleted) cannot stay revealed.
  watch(
    () => toValue(allowed),
    (ids) => {
      if (accountId.value && !ids.includes(accountId.value)) hide()
    },
  )
  onScopeDispose(hide)

  return {
    accountId,
    details: computed(() => (accountId.value ? (query.data.value ?? null) : null)),
    loading: computed(() => accountId.value !== null && query.isFetching.value),
    errorKey,
    reveal,
    hide,
  }
}

/** The change history of one account, read when its dialog opens. */
export function useBankAccountHistory(accountId: MaybeRefOrGetter<string | null>) {
  const query = useQuery({
    queryKey: computed(() => ownerKeys.bankHistory(toValue(accountId) ?? '')),
    queryFn: ({ signal }) => getBankAccountHistory(toValue(accountId)!, signal),
    enabled: computed(() => toValue(accountId) !== null),
    staleTime: 0,
    retry: false,
  })
  return {
    query,
    entries: computed(() => query.data.value ?? []),
    errorKey: computed(() =>
      query.isError.value ? ownerErrorKey(query.error.value, 'bank') : null,
    ),
  }
}

/** The bank catalog of the agency's country, for the bank picker. Rarely changes. */
export function useBankCatalog(enabled: MaybeRefOrGetter<boolean>) {
  const query = useQuery({
    queryKey: ['banks', 'catalog'] as const,
    queryFn: ({ signal }) => listBanks(signal),
    enabled: computed(() => toValue(enabled)),
    staleTime: 60 * 60 * 1000,
    retry: false,
  })
  return { query, banks: computed(() => query.data.value ?? []) }
}

/** "Mark verified": then the badges and the history are read again. */
export function useVerifyBankAccount(ownerId: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: (accountId: string) => verifyBankAccount(accountId),
    onSuccess: async (_data, accountId) => {
      await queryClient.invalidateQueries({
        queryKey: ownerKeys.bankDestinations(toValue(ownerId)),
      })
      await queryClient.invalidateQueries({ queryKey: ownerKeys.bankHistory(accountId) })
    },
  })
  return {
    mutation,
    errorKey: computed(() =>
      mutation.isError.value ? ownerErrorKey(mutation.error.value, 'bank') : null,
    ),
  }
}
