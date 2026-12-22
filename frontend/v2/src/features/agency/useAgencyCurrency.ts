import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { queryClient } from '@/lib/query'
import { getCurrentAgency, type ApiCurrentAgency } from './api'

/**
 * The agency's money and country, from GET /tenants/current: `currency` (ISO
 * 4217) and `country` (ISO 3166-1 alpha-2, absent while the agency has none).
 * One request for the whole session, shared by every screen (and by
 * useAgencyContext, which needs the name from the same response).
 *
 * The fallbacks apply only while the agency has not loaded, or when the API
 * sends something that is not a code. They are what the app assumed before
 * the API gave the values (Côte d'Ivoire, XOF).
 */
export const FALLBACK_CURRENCY = 'XOF'
export const FALLBACK_COUNTRY = 'CI'

export const agencyKeys = {
  current: () => ['agency', 'current'] as const,
}

/** A currency code the browser can format: three capital letters, known to Intl. */
export function normalizeCurrency(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  const code = value.trim().toUpperCase()
  if (!/^[A-Z]{3}$/.test(code)) return undefined
  try {
    new Intl.NumberFormat('en', { style: 'currency', currency: code })
    return code
  } catch {
    return undefined
  }
}

/** Two capital letters, or nothing. */
export function normalizeCountry(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  const code = value.trim().toUpperCase()
  return /^[A-Z]{2}$/.test(code) ? code : undefined
}

const agencyQuery = () => ({
  queryKey: agencyKeys.current(),
  queryFn: () => getCurrentAgency(),
  // The agency's currency does not change during a session.
  staleTime: Infinity,
})

/** The current agency (shared query). */
export function useCurrentAgency() {
  return useQuery(agencyQuery())
}

export function agencyFigures(agency: ApiCurrentAgency | undefined) {
  return {
    currency: normalizeCurrency(agency?.currency) ?? FALLBACK_CURRENCY,
    country: normalizeCountry(agency?.country) ?? FALLBACK_COUNTRY,
  }
}

/** The agency's currency and country as reactive values, with the fallbacks until it loads. */
export function useAgencyCurrency() {
  const query = useCurrentAgency()
  const figures = computed(() => agencyFigures(query.data.value))
  return {
    currency: computed(() => figures.value.currency),
    country: computed(() => figures.value.country),
    /** True once the agency's own values are known (not the fallbacks). */
    loaded: computed(() => query.isSuccess.value),
  }
}

/**
 * The agency's own currency and country, waiting for them if they are still
 * loading. For a save that turns money into minor units: it must not use the
 * fallback by accident. Rejects when the agency cannot be loaded.
 */
export async function ensureAgencyFigures() {
  return agencyFigures(await queryClient.fetchQuery(agencyQuery()))
}
