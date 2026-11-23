import { describe, it, expect } from 'vitest'
import { deriveLeaseSteps } from '../createLeaseSteps'

const states = (steps: ReturnType<typeof deriveLeaseSteps>) => steps.map((s) => s.state)

describe('deriveLeaseSteps', () => {
  const flow = (p: string, a: string, c: string) => ({ proforma: p, approval: a, contract: c }) as never

  it('marks parties and terms done from the data, financials current on a draft', () => {
    const steps = deriveLeaseSteps({
      mode: 'prospect',
      partiesDone: true,
      termsDone: true,
      flow: flow('active', 'upcoming', 'upcoming'),
    })
    expect(steps.map((s) => s.key)).toEqual(['parties', 'terms', 'financials', 'approval', 'contract'])
    expect(states(steps)).toEqual(['done', 'done', 'active', 'upcoming', 'upcoming'])
  })

  it('leaves incomplete steps pending', () => {
    const steps = deriveLeaseSteps({
      mode: 'prospect',
      partiesDone: true,
      termsDone: false,
      flow: flow('active', 'upcoming', 'upcoming'),
    })
    expect(states(steps)).toEqual(['done', 'upcoming', 'active', 'upcoming', 'upcoming'])
  })

  it('follows the proforma stage: approval current when issued/pending, contract when agreed', () => {
    const base = { mode: 'prospect' as const, partiesDone: true, termsDone: true }
    expect(states(deriveLeaseSteps({ ...base, flow: flow('done', 'active', 'upcoming') }))).toEqual([
      'done', 'done', 'done', 'active', 'upcoming',
    ])
    expect(states(deriveLeaseSteps({ ...base, flow: flow('done', 'done', 'active') }))).toEqual([
      'done', 'done', 'done', 'done', 'active',
    ])
  })

  it('direct lease: financials current, nothing after', () => {
    const steps = deriveLeaseSteps({ mode: 'direct', partiesDone: false, termsDone: true })
    expect(states(steps)).toEqual(['upcoming', 'done', 'active', 'upcoming', 'upcoming'])
  })
})
