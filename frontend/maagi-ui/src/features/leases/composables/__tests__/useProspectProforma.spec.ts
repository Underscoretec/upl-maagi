import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import type { CreateLeaseRequest } from '@/types/lease'
import type { Proforma, ProformaState } from '@/services/proformaApi'

const get = vi.fn()
const saveLeaseTerms = vi.fn()
const transition = vi.fn()
vi.mock('@/services/proformaApi', () => ({
  proformaApi: {
    get: (...a: unknown[]) => get(...a),
    saveLeaseTerms: (...a: unknown[]) => saveLeaseTerms(...a),
    transition: (...a: unknown[]) => transition(...a),
  },
}))

import { useProspectProforma, stageOf } from '../useProspectProforma'

const pf = (version: number, status: Proforma['status'], extra: Partial<Proforma> = {}): Proforma => ({
  id: `pf${version}`,
  prospect_id: 'abcdef123456',
  lease_id: 'l1',
  version,
  status,
  created_at: '',
  updated_at: '',
  ...extra,
})
const stateOf = (...h: Proforma[]): ProformaState => ({ lease_id: 'l1', current: h[0], history: h })
const request = { propertyId: 'p', unitId: 'u' } as CreateLeaseRequest

function setup(approval = false) {
  const needed = ref(approval)
  return { needed, p: useProspectProforma(() => 'abcdef123456', needed) }
}

describe('useProspectProforma', () => {
  beforeEach(() => vi.clearAllMocks())

  it('coalesces a null history and treats no version as a fresh draft v1', async () => {
    get.mockResolvedValue({ history: null })
    const { p } = setup()
    await p.load()
    expect(p.history.value).toEqual([])
    expect(p.versions.value).toEqual([])
    expect(p.stage.value).toBe('draft')
    expect(p.version.value).toBe(1)
    expect(p.hasProforma.value).toBe(false)
    expect(p.leaseId.value).toBeNull()
  })

  it('maps statuses to stages, locks and footer actions', async () => {
    const { p, needed } = setup()
    const cases: [Proforma['status'], string, boolean, string, string][] = [
      ['draft', 'draft', false, 'send', 'saveDraft'],
      ['issued', 'issued', true, 'accept', 'revise'],
      ['pending_approval', 'pending', true, 'awaiting', 'withdrawRevise'],
      ['agreed', 'agreed', true, 'create', 'withdrawRevise'],
    ]
    for (const [status, stage, locked, primary, secondary] of cases) {
      get.mockResolvedValue(stateOf(pf(2, status)))
      await p.load()
      expect(p.stage.value).toBe(stage)
      expect(p.locked.value).toBe(locked)
      expect(p.actions.value.primary.id).toBe(primary)
      expect(p.actions.value.secondary.id).toBe(secondary)
      expect(p.version.value).toBe(2)
    }
    get.mockResolvedValue(stateOf(pf(2, 'issued')))
    await p.load()
    needed.value = true
    expect(p.actions.value.primary.id).toBe('sendForApproval')
  })

  it.each(['superseded', 'expired', 'withdrawn'] as const)(
    'treats a %s current version as a fresh draft for the next version',
    async (status) => {
      get.mockResolvedValue(stateOf(pf(3, status)))
      const { p } = setup()
      await p.load()
      expect(stageOf(p.current.value)).toBe('draft')
      expect(p.locked.value).toBe(false)
      expect(p.version.value).toBe(4)
      expect(p.hasDraftVersion.value).toBe(false)
    },
  )

  it('reports an expired or withdrawn version (unit released) and offers the next version as a draft', async () => {
    const { p } = setup()
    get.mockResolvedValue(stateOf(pf(2, 'expired', { valid_until: '2026-12-01T10:00:00Z' }), pf(1, 'superseded')))
    await p.load()
    expect(p.stage.value).toBe('draft')
    expect(p.version.value).toBe(3)
    expect(p.closedNote.value).toEqual({ version: 2, status: 'expired', at: '2026-12-01T10:00:00Z' })

    get.mockResolvedValue(stateOf(pf(1, 'issued')))
    await p.load()
    expect(p.closedNote.value).toBeNull()
  })

  it('derives stepper states', async () => {
    const { p } = setup()
    const steps = async (s: Proforma['status']) => {
      get.mockResolvedValue(stateOf(pf(1, s)))
      await p.load()
      return p.stepStates.value
    }
    expect(await steps('draft')).toEqual({ proforma: 'active', approval: 'upcoming', contract: 'upcoming' })
    expect(await steps('issued')).toEqual({ proforma: 'done', approval: 'active', contract: 'upcoming' })
    expect(await steps('pending_approval')).toEqual({ proforma: 'done', approval: 'active', contract: 'upcoming' })
    expect(await steps('agreed')).toEqual({ proforma: 'done', approval: 'done', contract: 'active' })
  })

  it('exposes the server approval evaluation of the draft, else the recorded one of a locked version', async () => {
    const { p } = setup()
    const diff = [{ section: 'first_payment', code: 'security_deposit', label: 'Deposit', default: 1, proposed: 2 }]
    get.mockResolvedValue({ ...stateOf(pf(1, 'draft')), approval: { required: true, mode: 'any_change', diff } })
    await p.load()
    expect(p.approval.value).toEqual({ required: true, mode: 'any_change', diff })
    get.mockResolvedValue(stateOf(pf(1, 'issued', { approval: { required: true, diff } })))
    await p.load()
    expect(p.approval.value).toEqual({ required: true, diff })
    get.mockResolvedValue({ history: null })
    await p.load()
    expect(p.approval.value).toBeNull()
  })

  it('lists versions newest first with notes only on superseded rows', async () => {
    get.mockResolvedValue(
      stateOf(
        pf(2, 'draft', { total_minor: 900 }),
        pf(1, 'superseded', { note: 'Rejected: too low', snapshot: { currency: 'XOF', lease_type: 'residential', monthly_rent_minor: 1, lines: [], total_minor: 700 } }),
      ),
    )
    const { p } = setup()
    await p.load()
    expect(p.versions.value.map((v) => [v.version, v.totalMinor, v.note, v.current])).toEqual([
      [2, 900, '', true],
      [1, 700, 'Rejected: too low', false],
    ])
    expect(p.returnedNote.value).toEqual({ version: 1, note: 'Rejected: too low' })
    expect(p.docNumber.value).toBe('PROF-ABCDEF12 · v2')
  })

  it('send flow: PUT lease-terms then PATCH issue', async () => {
    get.mockResolvedValue({ history: [] })
    saveLeaseTerms.mockResolvedValue(stateOf(pf(1, 'draft')))
    transition.mockResolvedValue(stateOf(pf(1, 'issued', { valid_until: '2026-12-01T00:00:00Z' })))
    const { p } = setup()
    await p.load()
    expect(await p.saveAndSend(request, false)).toBe(true)
    expect(saveLeaseTerms).toHaveBeenCalledWith('abcdef123456', request)
    expect(transition).toHaveBeenCalledWith('abcdef123456', { action: 'issue' })
    expect(saveLeaseTerms.mock.invocationCallOrder[0]).toBeLessThan(transition.mock.invocationCallOrder[0])
    expect(p.stage.value).toBe('issued')
    expect(p.validUntil.value).toBe('2026-12-01T00:00:00Z')
  })

  it('withdraw sends the action and lands on the withdrawn version', async () => {
    get.mockResolvedValue(stateOf(pf(1, 'issued')))
    transition.mockResolvedValue({ ...stateOf(pf(1, 'withdrawn')), lease_id: undefined })
    const { p } = setup()
    await p.load()
    expect(await p.withdraw()).toBe(true)
    expect(transition).toHaveBeenCalledWith('abcdef123456', { action: 'withdraw' })
    expect(p.stage.value).toBe('draft')
    expect(p.closedNote.value?.status).toBe('withdrawn')
  })

  it('send flow skips the PUT for an unchanged saved draft, and re-saves when dirty', async () => {
    get.mockResolvedValue(stateOf(pf(1, 'draft')))
    transition.mockResolvedValue(stateOf(pf(1, 'issued')))
    saveLeaseTerms.mockResolvedValue(stateOf(pf(1, 'draft')))
    const { p } = setup()
    await p.load()
    await p.saveAndSend(request, false)
    expect(saveLeaseTerms).not.toHaveBeenCalled()
    await p.saveAndSend(request, true)
    expect(saveLeaseTerms).toHaveBeenCalledTimes(1)
  })

  it('does not issue when the save fails and keeps the error', async () => {
    get.mockResolvedValue({ history: [] })
    const boom = { code: 'INVALID_FIRST_PAYMENT_INPUTS' }
    saveLeaseTerms.mockRejectedValue(boom)
    const { p } = setup()
    await p.load()
    expect(await p.saveAndSend(request, true)).toBe(false)
    expect(transition).not.toHaveBeenCalled()
    expect(p.error.value).toEqual(boom)
    expect(p.busy.value).toBe(false)
  })

  it('creates the next version from a closed one with PUT then issue', async () => {
    get.mockResolvedValue(stateOf(pf(1, 'expired')))
    saveLeaseTerms.mockResolvedValue(stateOf(pf(2, 'draft'), pf(1, 'expired')))
    transition.mockResolvedValue(stateOf(pf(2, 'issued'), pf(1, 'expired')))
    const { p } = setup()
    await p.load()
    await p.saveAndSend(request, false)
    expect(saveLeaseTerms).toHaveBeenCalled()
    expect(p.version.value).toBe(2)
    expect(p.stage.value).toBe('issued')
  })

  it('accept sends the justification only when approval is needed, and requires it', async () => {
    get.mockResolvedValue(stateOf(pf(1, 'issued')))
    transition.mockResolvedValue(stateOf(pf(1, 'pending_approval')))
    const { p, needed } = setup(true)
    await p.load()
    expect(await p.accept()).toBe(false)
    expect(p.justificationError.value).toBe(true)
    expect(transition).not.toHaveBeenCalled()
    p.justification.value = '  Discount agreed with owner  '
    expect(await p.accept()).toBe(true)
    expect(transition).toHaveBeenCalledWith('abcdef123456', {
      action: 'accept',
      justification: 'Discount agreed with owner',
    })
    expect(p.stage.value).toBe('pending')

    needed.value = false
    transition.mockClear()
    transition.mockResolvedValue(stateOf(pf(1, 'agreed')))
    await p.accept()
    expect(transition).toHaveBeenCalledWith('abcdef123456', { action: 'accept', justification: undefined })
  })

  it('revise unlocks into a new draft and clears the justification', async () => {
    get.mockResolvedValue(stateOf(pf(1, 'agreed')))
    transition.mockResolvedValue(stateOf(pf(2, 'draft'), pf(1, 'superseded')))
    const { p } = setup()
    await p.load()
    p.justification.value = 'x'
    await p.revise()
    expect(transition).toHaveBeenCalledWith('abcdef123456', { action: 'revise' })
    expect(p.locked.value).toBe(false)
    expect(p.version.value).toBe(2)
    expect(p.justification.value).toBe('')
  })

  it('extend sends an RFC3339 date and the reason', async () => {
    get.mockResolvedValue(stateOf(pf(1, 'issued')))
    transition.mockResolvedValue(
      stateOf(pf(1, 'issued', { valid_until: '2026-12-20T00:00:00Z', extended_from: '2026-12-10T00:00:00Z', extend_reason: 'travel' })),
    )
    const { p } = setup()
    await p.load()
    await p.extend('2026-12-20', ' travel ')
    expect(transition).toHaveBeenCalledWith('abcdef123456', {
      action: 'extend',
      valid_until: '2026-12-20T00:00:00Z',
      reason: 'travel',
    })
    expect(p.extendedFrom.value).toBe('2026-12-10T00:00:00Z')
    expect(p.extendReason.value).toBe('travel')
  })

  it('create_lease carries no payload when a proforma exists, the form request otherwise', async () => {
    const build = vi.fn(() => request)
    get.mockResolvedValue(stateOf(pf(1, 'agreed')))
    const { p } = setup()
    await p.load()
    expect(p.leasePayloadForCreate(build)).toBeUndefined()
    expect(build).not.toHaveBeenCalled()

    get.mockResolvedValue({ history: [] })
    await p.load()
    expect(p.leasePayloadForCreate(build)).toBe(request)
  })
})
