/**
 * Owner statements screens: the month list (every active owner, review
 * reasons, generate and send) and the preview (any period; save only a whole
 * month).
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import en from '@/locales/enhanced/en/ownerStatements.json'

const svc = vi.hoisted(() => ({
  month: vi.fn(),
  generateMonth: vi.fn(),
  sendReady: vi.fn(),
  approve: vi.fn(),
  send: vi.fn(),
  generateForOwner: vi.fn(),
  pdf: vi.fn(),
  preview: vi.fn(),
  previewPdf: vi.fn(),
  emailPreview: vi.fn(),
  previewHtml: vi.fn(),
  estimates: vi.fn(),
  amend: vi.fn(),
  returnToReview: vi.fn(),
}))
vi.mock('@/composables/useChangeReason', () => ({ requestChangeReason: vi.fn().mockResolvedValue('wrong expense unit') }))
vi.mock('@/services/ownerStatementsService', async (orig) => ({
  ...(await orig<typeof import('@/services/ownerStatementsService')>()),
  ownerStatementsService: svc,
}))

import OwnerStatementsMonth from '../OwnerStatementsMonth.vue'
import OwnerStatementPreview from '../OwnerStatementPreview.vue'

const i18n = () => createI18n({ legacy: false, locale: 'en', messages: { en: { ownerStatements: en } } })
const xof = (amount: number) => ({ amount, currency: 'XOF' })

const month = {
  period: '2026-11',
  owners: [
    { owner_id: 'o1', owner_name: 'SCI Kncig', has_email: true, statement: { id: 's1', statement_number: 'OS-1', status: 'pending_review', gross_rental_income: xof(4_500_000), net_amount: xof(3_870_000), review_reasons: [{ code: 'net_change', percent: -41 }] } },
    { owner_id: 'o2', owner_name: 'Tchimou', owner_code: 'P-TCH12', has_email: true, statement: { id: 's2', statement_number: 'OS-2', status: 'finalized', gross_rental_income: xof(360_000), net_amount: xof(324_000), review_reasons: [] } },
    { owner_id: 'o3', owner_name: 'Kouadio', has_email: false, statement: null },
    { owner_id: 'o4', owner_name: 'Ouattara', has_email: true, statement: { id: 's4', statement_number: 'OS-4', status: 'sent', gross_rental_income: xof(90_000), net_amount: xof(81_000), review_reasons: [] } },
  ],
}

beforeEach(() => {
  Object.values(svc).forEach((f) => f.mockReset())
  svc.month.mockResolvedValue(month)
  svc.estimates.mockResolvedValue({ o3: { gross_rental_income: xof(650_000), net_amount: xof(600_000) } })
  svc.previewHtml.mockResolvedValue('<html><body>Relevé</body></html>')
})

describe('OwnerStatementsMonth', () => {
  it('lists every owner with status, reasons and counts, and sends only when some are ready', async () => {
    const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n()], stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    expect(w.find('[data-testid="count-not-generated"]').text()).toContain('1')
    expect(w.find('[data-testid="count-needs-review"]').text()).toContain('1')
    expect(w.find('[data-testid="count-ready-to-send"]').text()).toContain('1')
    expect(w.find('[data-testid="owner-row-o1"]').text()).toContain('Net due −41% vs last month')
    expect(w.find('[data-testid="owner-row-o3"]').text()).toContain('No statement yet')
    expect(w.find('[data-testid="owner-row-o3"]').text()).toContain('No email address')

    svc.sendReady.mockResolvedValue({ sent: 1, no_email: 0, failed: 0 })
    await w.find('[data-testid="send-ready-button"]').trigger('click')
    await flushPromises()
    expect(svc.sendReady).toHaveBeenCalledWith(expect.stringMatching(/^\d{4}-\d{2}$/))
    expect(w.find('[data-testid="month-notice"]').text()).toContain('1 statements sent')
  })

  it('labels older statuses and counts delivered ones as sent', async () => {
    svc.month.mockResolvedValue({
      period: '2026-11',
      owners: [
        { owner_id: 'o5', owner_name: 'Yao', has_email: true, statement: { id: 's5', statement_number: 'OS-5', status: 'issued', gross_rental_income: xof(100_000), net_amount: xof(90_000), review_reasons: [] } },
        { owner_id: 'o6', owner_name: 'Koffi', has_email: true, statement: { id: 's6', statement_number: 'OS-6', status: 'paid', gross_rental_income: xof(100_000), net_amount: xof(90_000), review_reasons: [] } },
      ],
    })
    const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n()], stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    expect(w.find('[data-testid="owner-row-o5"]').text()).toContain('Issued')
    expect(w.find('[data-testid="owner-row-o5"]').text()).not.toContain('issued')
    expect(w.find('[data-testid="owner-row-o6"]').text()).toContain('Paid')
    expect(w.find('[data-testid="count-needs-review"]').text()).toContain('1')
    expect(w.find('[data-testid="count-sent"]').text()).toContain('1')
  })

  it('shows computed figures for owners without a statement, and generates for the selected ones only', async () => {
    const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n()], stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(svc.estimates).toHaveBeenCalledWith(expect.any(String), ['o3'])
    expect(w.find('[data-testid="estimate-gross-o3"]').text()).toMatch(/650.?000/)

    await w.find('[data-testid="select-o3"]').setValue(true)
    expect(w.find('[data-testid="generate-all-button"]').text()).toContain('Generate for 1 selected')
    svc.generateMonth.mockResolvedValue({ generated: 1, ready_to_send: 1, needs_review: 0, skipped: 0, failed: 0 })
    await w.find('[data-testid="generate-all-button"]').trigger('click')
    await flushPromises()
    expect(svc.generateMonth).toHaveBeenCalledWith(expect.any(String), ['o3'])
  })

  it('amends a sent statement and takes a ready one back to review, with a reason', async () => {
    const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n()], stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    svc.amend.mockResolvedValue(undefined)
    svc.returnToReview.mockResolvedValue(undefined)

    await w.find('[data-testid="amend-o4"]').trigger('click')
    await flushPromises()
    expect(svc.amend).toHaveBeenCalledWith('o4', 's4', 'wrong expense unit')
    expect(w.find('[data-testid="month-notice"]').text()).toContain('Corrected revision created')

    await w.find('[data-testid="back-to-review-o2"]').trigger('click')
    await flushPromises()
    expect(svc.returnToReview).toHaveBeenCalledWith('o2', 's2', 'wrong expense unit')
  })

  it('approves a statement held for review, and filters by a count card', async () => {
    const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n()], stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    svc.approve.mockResolvedValue(undefined)
    await w.find('[data-testid="approve-o1"]').trigger('click')
    await flushPromises()
    expect(svc.approve).toHaveBeenCalledWith('o1', 's1')

    await w.find('[data-testid="count-ready-to-send"]').trigger('click')
    expect(w.find('[data-testid="owner-row-o2"]').exists()).toBe(true)
    expect(w.find('[data-testid="owner-row-o1"]').exists()).toBe(false)
  })

  it('shows the owner code under the name, copies it and finds the owner by it', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const w = mount(OwnerStatementsMonth, { global: { plugins: [i18n()], stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    const code = w.find('[data-testid="owner-row-o2"] button[title]')
    expect(code.text()).toBe('P-TCH12')
    await code.trigger('click')
    expect(writeText).toHaveBeenCalledWith('P-TCH12')

    await w.find('#owner-statements-search').setValue('tch12')
    expect(w.find('[data-testid="owner-row-o2"]').exists()).toBe(true)
    expect(w.find('[data-testid="owner-row-o1"]').exists()).toBe(false)
  })
})

describe('OwnerStatementPreview', () => {
  const preview = {
    period: { start: '2026-11-01', end: '2026-11-30', label: 'Novembre 2026' },
    currency: 'XOF', is_preview: true,
    totals: { gross_rental_income: xof(1_410_000), agency_commission: xof(112_800), total_expenses: xof(63_600), net_amount: xof(1_233_600) },
    properties: [], expenses: [], scheduled_recovery: [],
  }

  it('shows the figures and offers saving only for a whole calendar month', async () => {
    svc.preview.mockResolvedValue(preview)
    const w = mount(OwnerStatementPreview, {
      props: { ownerId: 'o3', initialStart: '2026-11-01', initialEnd: '2026-11-30', autoload: true },
      global: { plugins: [i18n()] },
    })
    await flushPromises()
    expect(svc.preview).toHaveBeenCalledWith('o3', { start: '2026-11-01', end: '2026-11-30' })
    expect(w.find('[data-testid="preview-total-net"]').text()).toMatch(/1.?233.?600/)
    expect(w.find('[data-testid="preview-template"]').attributes('srcdoc')).toContain('Relevé')
    expect(w.find('[data-testid="preview-save"]').exists()).toBe(true)
    expect(w.findAll('button').map((b) => b.text())).not.toContain('Print')

    await w.find('[data-testid="preview-end"]').setValue('2026-11-23')
    expect(w.find('[data-testid="preview-save"]').exists()).toBe(false)
  })

  it('emails the preview to the owner', async () => {
    svc.preview.mockResolvedValue(preview)
    svc.emailPreview.mockResolvedValue(undefined)
    const w = mount(OwnerStatementPreview, {
      props: { ownerId: 'o3', initialStart: '2026-11-01', initialEnd: '2026-11-30', autoload: true },
      global: { plugins: [i18n()] },
    })
    await flushPromises()
    await w.find('[data-testid="preview-email"]').trigger('click')
    await flushPromises()
    expect(svc.emailPreview).toHaveBeenCalledWith('o3', { start: '2026-11-01', end: '2026-11-30' }, 'en')
    expect(w.find('[data-testid="preview-notice"]').text()).toContain('Preview emailed')
  })
})
