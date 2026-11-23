/**
 * Stepper states of the create-lease form, derived from the form data and the proforma stage:
 *  1 Parties & property  done once the party and the unit are set
 *  2 Lease terms         done once type / effective date / duration are valid
 *  3 Financials          current while the proforma is a draft (prospect) or always (direct lease)
 *  4 Approval            current while issued / awaiting approval
 *  5 Contract            current once agreed
 */
import type { StepState } from '../components/createForm/CreateLeaseStepper.vue'
import type { CreateLeaseMode } from './createLeaseTerms'

export type LeaseStepKey = 'parties' | 'terms' | 'financials' | 'approval' | 'contract'

export interface DerivedStep {
  key: LeaseStepKey
  state: StepState
}

export function deriveLeaseSteps(input: {
  mode: CreateLeaseMode
  partiesDone: boolean
  termsDone: boolean
  /** Proforma flow states of steps 3-5 (prospect mode only). */
  flow?: Record<'proforma' | 'approval' | 'contract', StepState>
}): DerivedStep[] {
  const flow = input.mode === 'prospect' ? input.flow : undefined
  return [
    { key: 'parties', state: input.partiesDone ? 'done' : 'upcoming' },
    { key: 'terms', state: input.termsDone ? 'done' : 'upcoming' },
    { key: 'financials', state: flow?.proforma ?? 'active' },
    { key: 'approval', state: flow?.approval ?? 'upcoming' },
    { key: 'contract', state: flow?.contract ?? 'upcoming' },
  ]
}
