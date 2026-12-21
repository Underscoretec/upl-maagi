/**
 * The agency's collection accounts (where renters pay), and which of them can
 * have received a payment made with a given method: bank transfers and
 * deposits arrive in a bank account, Mobile Money in a number (the operator's
 * own first). Cash, cheques and cards have none.
 */
import { computed, ref } from 'vue'
import { paymentDestinationApi, type PaymentDestination } from '@/services/paymentDestinationApi'
import { tenantApi } from '@/services/tenantApi'
import { isMobileMoneyMethodCode } from '@/utils/mobileMoneyMethod'

const BANK_METHODS = ['bank_transfer', 'bank_deposit']

/** Collection accounts that can have received a payment made with `method`, the likeliest first. */
export function accountsForMethod(accounts: PaymentDestination[], method: string): PaymentDestination[] {
  if (BANK_METHODS.includes(method)) {
    return accounts
      .filter((a) => a.destinationKind === 'bank_transfer' || a.destinationKind === 'wire_swift')
      .sort((a, b) => Number(b.isPrimary) - Number(a.isPrimary))
  }
  if (isMobileMoneyMethodCode(method)) {
    const rank = (a: PaymentDestination) =>
      (a.details?.provider === method ? 2 : 0) + (a.isPrimary ? 1 : 0)
    return accounts
      .filter((a) => a.destinationKind === 'mobile_money')
      .sort((a, b) => rank(b) - rank(a))
  }
  return []
}

/** The account to preselect: the operator's default number, else the default bank account. */
export function defaultAccountForMethod(accounts: PaymentDestination[], method: string): PaymentDestination | null {
  const candidates = accountsForMethod(accounts, method)
  if (isMobileMoneyMethodCode(method)) {
    return candidates.find((a) => a.details?.provider === method) ?? null
  }
  return candidates.find((a) => a.isPrimary) ?? candidates[0] ?? null
}

export function useCollectionAccounts() {
  const accounts = ref<PaymentDestination[]>([])
  const loaded = ref(false)

  async function load() {
    try {
      const tenant = await tenantApi.getCurrentTenant()
      const list = await paymentDestinationApi.listForPayee('agency', tenant.id)
      accounts.value = list.filter((a) => a.active && a.purposes.includes('collection'))
    } catch {
      accounts.value = [] // Recording a payment never depends on this list.
    } finally {
      loaded.value = true
    }
  }

  return {
    accounts: computed(() => accounts.value),
    loaded,
    load,
    forMethod: (method: string) => accountsForMethod(accounts.value, method),
    defaultFor: (method: string) => defaultAccountForMethod(accounts.value, method),
  }
}
