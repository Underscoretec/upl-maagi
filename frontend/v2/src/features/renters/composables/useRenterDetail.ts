import { computed, onScopeDispose, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'

import {
  getRenterDetail,
  getRenterIdentity,
  getRenterIdentityFull,
  inviteRenter,
  isRenterId,
  renterKeys,
  resendRenterInvitation,
  revokeRenterInvitation,
  verifyRenter,
} from '../api'
import { isRetryable } from '../errors'

const retry = (failures: number, error: unknown) => failures < 1 && isRetryable(error)

export function useRenterDetail(id: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => renterKeys.detail(toValue(id))),
    // An unsafe id is refused by the call itself and reads as "not found".
    queryFn: ({ signal }) => getRenterDetail(toValue(id), signal),
    retry,
  })
}

export type InvitationAction = 'send' | 'resend' | 'revoke'
const INVITATION_CALLS = {
  send: inviteRenter,
  resend: resendRenterInvitation,
  revoke: revokeRenterInvitation,
}

/** Verify and portal invitation; the renter is read again after each, failed or not. */
export function useRenterActions(id: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const reload = () => queryClient.invalidateQueries({ queryKey: renterKeys.all })
  return {
    verify: useMutation({ mutationFn: () => verifyRenter(toValue(id)), onSettled: reload }),
    invitation: useMutation({
      mutationFn: (action: InvitationAction) => INVITATION_CALLS[action](toValue(id)),
      onSettled: reload,
    }),
  }
}

/** How long the full number stays on screen after a reveal. */
export const IDENTITY_REVEAL_MS = 60_000

/**
 * The masked identity, and the number in clear on request only. The clear
 * answer is not kept (gcTime 0) and is hidden after IDENTITY_REVEAL_MS, when
 * the renter changes and when the page closes. The server audits each read.
 */
export function useRenterIdentity(id: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const masked = useQuery({
    queryKey: computed(() => renterKeys.identity(toValue(id))),
    queryFn: ({ signal }) => getRenterIdentity(toValue(id), signal),
    enabled: computed(() => isRenterId(toValue(id))),
    retry,
  })

  const asked = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  const full = useQuery({
    queryKey: computed(() => renterKeys.identityFull(toValue(id))),
    queryFn: ({ signal }) => getRenterIdentityFull(toValue(id), signal),
    enabled: computed(() => asked.value && isRenterId(toValue(id))),
    gcTime: 0,
    staleTime: 0,
    retry: false,
    // Only a click reads it: coming back to the tab must not.
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })

  function hide(of = toValue(id)) {
    clearTimeout(timer)
    asked.value = false
    queryClient.removeQueries({ queryKey: renterKeys.identityFull(of) })
  }
  function reveal() {
    clearTimeout(timer)
    asked.value = true
    timer = setTimeout(() => hide(), IDENTITY_REVEAL_MS)
    // Asked again after a failure: the failed read must run again.
    if (full.isError.value) void full.refetch()
  }
  watch(
    () => toValue(id),
    (_, previous) => hide(previous),
  )
  onScopeDispose(() => hide())

  const number = computed(() => {
    const data = asked.value ? full.data.value : undefined
    if (!data) return null
    return data.government_id || data.passport_number || null
  })

  return {
    masked,
    number,
    reveal,
    hide: () => hide(),
    /** The server answered a reveal without any number. */
    nothingToShow: computed(() => asked.value && full.isSuccess.value && !number.value),
    isRevealing: computed(() => asked.value && full.isFetching.value),
    revealError: computed(() => (asked.value ? full.error.value : null)),
  }
}
