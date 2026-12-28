import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { getExpense, getOwner, ownerKeys, runExpenseAction } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { markBillPaid } from '@/features/payouts/api'
import { getLease } from '@/features/leases/api'
import { listPaymentMethods, paymentKeys } from '@/features/payments/api'
import { getProperty } from '@/features/properties/api'
import { propertyDetailKeys } from '@/features/properties/detail/api'
import { isApiError } from '@/lib/api'
import { financeKeys } from '../api'
import { expenseActionErrorKey, expenseLoadErrorKey } from '../errors'
import type { ExpenseChange, ExpenseDetail } from '../types'

const SAFE_ID = /^[A-Za-z0-9_-]+$/

/**
 * One expense (GET /expenses/{id}), the names behind its owner and property
 * ids, and the state changes (PATCH /expenses/{id}). After a change, refused
 * or not, the expense and the lists showing it are asked again, so the page
 * never keeps offering actions for a status that has moved on.
 */
export function useExpenseDetail(
  id: MaybeRefOrGetter<string>,
  /** When set, an expense this owner does not bear does not exist here. */
  onlyOwnerId?: MaybeRefOrGetter<string | undefined>,
) {
  const { t } = useI18n()
  const toast = useToast()
  const auth = useAuthStore()
  const queryClient = useQueryClient()
  const valid = computed(() => SAFE_ID.test(toValue(id)))

  const query = useQuery({
    queryKey: computed(() => financeKeys.expense(toValue(id))),
    queryFn: ({ signal }): Promise<ExpenseDetail> => getExpense(toValue(id), signal),
    enabled: valid,
    staleTime: 0,
    retry: false,
  })
  /** Another owner's expense, seen through this owner's address. */
  const foreign = computed(() => {
    const only = toValue(onlyOwnerId)
    const e = query.data.value
    return !!only && !!e && (e.bearer_type !== 'owner' || e.bearer_id !== only)
  })
  // Nothing of a foreign expense is read further, so no name of its owner is asked.
  const expense = computed(() => (foreign.value ? null : (query.data.value ?? null)))

  const ownerId = computed(() => {
    const e = expense.value
    return e && (e.bearer_type === 'owner' || e.bearer_type === 'passthrough')
      ? (e.bearer_id ?? '')
      : ''
  })
  const owner = useQuery({
    queryKey: computed(() => financeKeys.ownerName(ownerId.value)),
    queryFn: async ({ signal }) => ownerDisplayName(await getOwner(ownerId.value, signal)),
    enabled: computed(() => SAFE_ID.test(ownerId.value) && auth.can('owners:read')),
    retry: false,
  })
  const propertyId = computed(() => expense.value?.property_id ?? '')
  const property = useQuery({
    queryKey: computed(() => financeKeys.propertyName(propertyId.value)),
    queryFn: async ({ signal }) => (await getProperty(propertyId.value, signal)).title,
    enabled: computed(() => SAFE_ID.test(propertyId.value) && auth.can('properties:read')),
    retry: false,
  })

  /** A renter's expense: its lease names the renter too. */
  const leaseId = computed(() => expense.value?.lease_id ?? '')
  const lease = useQuery({
    queryKey: computed(() => financeKeys.leaseName(leaseId.value)),
    queryFn: ({ signal }) => getLease(leaseId.value, signal),
    enabled: computed(() => SAFE_ID.test(leaseId.value) && auth.can('leases:read')),
    retry: false,
  })
  const methods = useQuery({
    queryKey: paymentKeys.methods,
    queryFn: ({ signal }) => listPaymentMethods(signal),
    enabled: computed(() => !!expense.value?.channel),
    retry: false,
  })

  const change = useMutation({
    mutationFn: async ({ target, input }: { target: ExpenseDetail; input: ExpenseChange }) => {
      if (input.action === 'mark-paid') {
        await markBillPaid(target.id, input)
      } else {
        await runExpenseAction(target.id, input)
      }
    },
    onSuccess: () => toast.success(t('finance.detail.updated')),
    onSettled: async (_data, _error, { target }) => {
      const keys: (readonly unknown[])[] = [financeKeys.all]
      if (target.bearer_type === 'owner' && target.bearer_id) {
        keys.push(ownerKeys.expenses(target.bearer_id))
      }
      if (target.property_id) keys.push(propertyDetailKeys.expenses(target.property_id))
      await Promise.all(keys.map((queryKey) => queryClient.invalidateQueries({ queryKey })))
    },
  })

  /** A change already under way is not sent twice. */
  function run(input: ExpenseChange) {
    const target = expense.value
    if (target && !change.isPending.value) change.mutate({ target, input })
  }

  const notFound = computed(
    () =>
      !valid.value ||
      foreign.value ||
      (isApiError(query.error.value) && query.error.value.status === 404),
  )
  const loadErrorKey = computed(() => {
    if (notFound.value) return 'finance.detail.errors.notFound'
    // A failed reload keeps what is already on screen.
    return query.isError.value && !expense.value ? expenseLoadErrorKey(query.error.value) : null
  })

  return {
    query,
    expense: computed(() => (notFound.value ? null : expense.value)),
    loadErrorKey,
    canRetry: computed(
      () => !notFound.value && !(isApiError(query.error.value) && query.error.value.status === 403),
    ),
    ownerId,
    ownerName: computed(() => owner.data.value ?? ''),
    propertyName: computed(() => property.data.value ?? ''),
    lease: computed(() => (leaseId.value ? (lease.data.value ?? null) : null)),
    methods: computed(() => methods.data.value ?? []),
    run,
    reset: () => change.reset(),
    pending: computed(() => change.isPending.value),
    actionErrorKey: computed(() =>
      change.isError.value ? expenseActionErrorKey(change.error.value) : null,
    ),
  }
}
