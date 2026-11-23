/**
 * Bank catalog API. Backend: GET /api/v1/banks?country=CI
 *
 * Banks are seeded per country in the database (avoid typos / inconsistencies
 * when picking a cheque issuer). Mirrors the PoC's `bankCatalogApi`.
 */
import { apiClient } from './apiClient'

export interface BankCatalogEntry {
  id: string
  country: string
  short_name: string
  full_name: string
  swift_code?: string
  active: boolean
}

function unwrap<T>(payload: unknown): T {
  const p = payload as { data?: { data?: T; items?: T } | T } | T
  const inner = (p as { data?: unknown })?.data
  if (inner && typeof inner === 'object') {
    const obj = inner as { data?: T; items?: T }
    if ('data' in obj && obj.data !== undefined) return obj.data as T
    if ('items' in obj && obj.items !== undefined) return obj.items as T
  }
  return (inner as T) ?? (payload as T)
}

export async function listBanks(country: string = 'CI'): Promise<BankCatalogEntry[]> {
  const res = await apiClient.get('/banks', { params: { country } })
  const data = unwrap<BankCatalogEntry[] | { items?: BankCatalogEntry[] }>(res)
  if (Array.isArray(data)) return data.filter((b) => b.active !== false)
  return ((data as { items?: BankCatalogEntry[] }).items ?? []).filter((b) => b.active !== false)
}

export const bankApi = { listBanks }
