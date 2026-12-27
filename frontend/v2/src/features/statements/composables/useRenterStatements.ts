import { computed, type Ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { listRenterStatements, statementKeys } from '../api'
import { renterBucketOf } from '../display'
import type { RenterBucket, RenterStatementRow, StatementMoney } from '../types'

const normalize = (value: string) =>
  value
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()

/**
 * The renters tab: every active lease with what its renter owes today, the
 * ones who owe the most first. Counts and the total owed are over every
 * lease; `visible` follows the card filter and the search (name or code,
 * accents ignored). Read only while the tab is open.
 */
export function useRenterStatements(options: {
  enabled: Ref<boolean>
  search: Ref<string>
  bucket: Ref<RenterBucket | null>
}) {
  const query = useQuery({
    queryKey: statementKeys.renters(),
    queryFn: ({ signal }) => listRenterStatements(signal),
    enabled: options.enabled,
  })

  const rows = computed<RenterStatementRow[]>(() =>
    [...(query.data.value ?? [])].sort((a, b) => (b.amount_due ?? 0) - (a.amount_due ?? 0)),
  )

  const counts = computed(() => {
    const out: Record<RenterBucket, number> = { owes: 0, upToDate: 0 }
    for (const row of rows.value) out[renterBucketOf(row)]++
    return out
  })

  const owed = computed<StatementMoney>(() => ({
    amount: rows.value.reduce((sum, r) => sum + Math.max(0, r.amount_due ?? 0), 0),
    currency: rows.value[0]?.currency || 'XOF',
  }))

  const visible = computed(() => {
    const q = normalize(options.search.value.trim())
    return rows.value.filter((row) => {
      if (options.bucket.value && renterBucketOf(row) !== options.bucket.value) return false
      if (!q) return true
      return [row.party_name, row.party_code ?? ''].some((v) => normalize(v ?? '').includes(q))
    })
  })

  return { query, rows, counts, owed, visible }
}
