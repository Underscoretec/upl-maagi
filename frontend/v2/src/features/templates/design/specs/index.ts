import type { Language } from '../model'
import type { DocSpec } from '../spec'
import { leaseSpec } from './lease'
import { moveReportSpec, settlementSpec, terminationSpec } from './notices'
import { proposalSpec } from './proposal'
import { receiptSpec } from './receipt'
import { rentNoticeSpec } from './rentNotice'
import { CODE_SAMPLES } from './samples'
import { ownerStatementSpec, renterStatementSpec } from './statements'

/* The documents the section designer can build, by document kind id. */

const SPECS: Record<string, DocSpec> = {
  rent_notice: rentNoticeSpec,
  receipt: receiptSpec,
  statement: ownerStatementSpec,
  renter_account_statement: renterStatementSpec,
  proposal_invoice: proposalSpec,
  lease: leaseSpec,
  notice: terminationSpec,
  move_condition_report: moveReportSpec,
  move_out_settlement: settlementSpec,
}

export function specFor(kindId: string | undefined): DocSpec | undefined {
  return kindId ? SPECS[kindId] : undefined
}

/** Preview data for any kind: the designer's sample, else the code sample. */
export function sampleFor(kindId: string | undefined): {
  sample: Record<Language, Record<string, unknown>>
  meta?: Record<string, unknown>
} {
  const spec = specFor(kindId)
  if (spec) return { sample: spec.sample, meta: spec.meta }
  const sample = (kindId && CODE_SAMPLES[kindId]) || { en: {}, fr: {} }
  return { sample, meta: { generated_at: '2026-12-29T09:30:00Z' } }
}
