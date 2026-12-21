import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import invoices from '@/locales/enhanced/en/invoices.json'
import documents from '@/locales/enhanced/en/documents.json'

const api = {
  getRentNoticeForInvoice: vi.fn(),
  getRenterStatementDocumentBlob: vi.fn(),
  sendRenterStatement: vi.fn(),
  regenerateRenterStatement: vi.fn(),
  generateRenterStatement: vi.fn(),
}
vi.mock('@/services/financialApi', () => ({ financialApi: api }))

const render = { waitForDocumentReady: vi.fn(), listDocumentRevisions: vi.fn() }
vi.mock('@/services/documentRender', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/services/documentRender')>()
  return {
    ...actual,
    waitForDocumentReady: render.waitForDocumentReady,
    listDocumentRevisions: render.listDocumentRevisions,
    renderFailureMessage: (code: string) => `reason:${code}`,
  }
})

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      invoices,
      documents,
      common: { cancel: 'Cancel' },
      errors: { api: { document_renderer_busy: 'The PDF service is busy. Try again in a moment.' } },
    },
  },
})
const stubs = { PermissionGuard: { template: '<div><slot /></div>' } }

const notice = {
  id: 'n1',
  statement_number: 'AV-R-T4QXZ-2026-0189',
  period_start: '2026-09-01',
  has_pdf: true,
  document_id: 'd1',
  can_send: true,
  recipient_email: 'renter@example.com',
}

async function mountCard() {
  const { default: Card } = await import('../RentNoticeCard.vue')
  const w = mount(Card, { props: { invoiceId: 'inv1' }, global: { plugins: [i18n], stubs } })
  await flushPromises()
  return w
}

describe('RentNoticeCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.getRentNoticeForInvoice.mockResolvedValue({ ...notice })
  })

  it('shows the notice issued for the invoice', async () => {
    const w = await mountCard()
    expect(api.getRentNoticeForInvoice).toHaveBeenCalledWith('inv1')
    expect(w.get('[data-testid="rent-notice-number"]').text()).toContain('AV-R-T4QXZ-2026-0189')
  })

  it('renders nothing when the invoice has no notice', async () => {
    api.getRentNoticeForInvoice.mockResolvedValue(null)
    const w = await mountCard()
    expect(w.find('[data-testid="rent-notice-card"]').exists()).toBe(false)
  })

  it('opens the issued PDF', async () => {
    const pdf = new Blob(['%PDF'], { type: 'application/pdf' })
    api.getRenterStatementDocumentBlob.mockResolvedValue(pdf)
    const w = await mountCard()
    await w.get('[data-testid="rent-notice-open"]').trigger('click')
    await flushPromises()
    expect(w.emitted('open-pdf')?.[0]).toEqual([pdf])
  })

  it('sends to the renter after confirmation', async () => {
    api.sendRenterStatement.mockResolvedValue({ ...notice })
    const w = await mountCard()
    await w.get('[data-testid="rent-notice-send"]').trigger('click')
    expect(w.get('[data-testid="rent-notice-confirm"]').text()).toContain('renter@example.com')
    await w.get('[data-testid="rent-notice-confirm-yes"]').trigger('click')
    await flushPromises()
    expect(api.sendRenterStatement).toHaveBeenCalledWith('n1')
    expect(w.get('[data-testid="rent-notice-message"]').text()).toBe('Sent to renter@example.com.')
  })

  it('cannot send when the renter has no email', async () => {
    api.getRentNoticeForInvoice.mockResolvedValue({ ...notice, can_send: false, recipient_email: undefined })
    const w = await mountCard()
    expect(w.get('[data-testid="rent-notice-send"]').attributes('disabled')).toBeDefined()
  })

  it('regenerates and keeps the send state', async () => {
    api.regenerateRenterStatement.mockResolvedValue({ ...notice, can_send: undefined, recipient_email: undefined })
    const w = await mountCard()
    await w.get('[data-testid="rent-notice-regenerate"]').trigger('click')
    await w.get('[data-testid="rent-notice-confirm-yes"]').trigger('click')
    await flushPromises()
    expect(api.regenerateRenterStatement).toHaveBeenCalledWith('n1')
    expect(w.get('[data-testid="rent-notice-message"]').text()).toBe('Notice regenerated.')
    expect(w.get('[data-testid="rent-notice-send"]').attributes('disabled')).toBeUndefined()
  })

  async function regenerate(w: Awaited<ReturnType<typeof mountCard>>) {
    await w.get('[data-testid="rent-notice-regenerate"]').trigger('click')
    await w.get('[data-testid="rent-notice-confirm-yes"]').trigger('click')
  }

  it('shows "Preparing the PDF…" until the new PDF is ready', async () => {
    api.regenerateRenterStatement.mockResolvedValue({ ...notice, pdf_status: 'rendering' })
    let ready: () => void = () => {}
    render.waitForDocumentReady.mockReturnValue(new Promise<void>((resolve) => { ready = resolve }))
    const w = await mountCard()
    await regenerate(w)
    await flushPromises()

    expect(w.get('[data-testid="rent-notice-preparing"]').text()).toBe('Preparing the PDF…')
    expect(render.waitForDocumentReady).toHaveBeenCalledWith({ documentId: 'd1', documentNumber: notice.statement_number })
    expect(w.get('[data-testid="rent-notice-regenerate"]').attributes('disabled')).toBeDefined()

    ready()
    await flushPromises()
    expect(w.find('[data-testid="rent-notice-preparing"]').exists()).toBe(false)
    expect(w.get('[data-testid="rent-notice-message"]').text()).toBe('Notice regenerated.')
  })

  it('says the PDF is on its way when it takes longer than the screen waits', async () => {
    const { DocumentStillPreparingError } = await import('@/services/documentRender')
    api.regenerateRenterStatement.mockResolvedValue({ ...notice, pdf_status: 'rendering' })
    render.waitForDocumentReady.mockRejectedValue(new DocumentStillPreparingError('d1'))
    const w = await mountCard()
    await regenerate(w)
    await flushPromises()
    expect(w.get('[data-testid="rent-notice-message"]').text()).toContain('taking longer than usual')
    expect(w.find('[data-testid="rent-notice-error"]').exists()).toBe(false)
  })

  it('shows why the render failed', async () => {
    const { DocumentRenderFailedError } = await import('@/services/documentRender')
    api.regenerateRenterStatement.mockResolvedValue({ ...notice, pdf_status: 'rendering' })
    render.waitForDocumentReady.mockRejectedValue(new DocumentRenderFailedError('render_template_error'))
    const w = await mountCard()
    await regenerate(w)
    await flushPromises()
    expect(w.get('[data-testid="rent-notice-error"]').text()).toBe('reason:render_template_error')
  })

  it('translates a busy renderer', async () => {
    api.regenerateRenterStatement.mockRejectedValue({ code: 'document_renderer_busy' })
    const w = await mountCard()
    await regenerate(w)
    await flushPromises()
    expect(w.get('[data-testid="rent-notice-error"]').text()).toBe('The PDF service is busy. Try again in a moment.')
  })

  it('lists the versions of the notice', async () => {
    render.listDocumentRevisions.mockResolvedValue([
      { revision: 2, status: 'ready', reason: 'regenerate', template_version: 3, created_at: '2026-12-05T10:00:00Z', updated_at: '2026-12-05T10:00:01Z' },
      { revision: 1, status: 'ready', reason: 'existing', template_version: 2, created_at: '2026-11-01T08:00:00Z', updated_at: '2026-11-01T08:00:00Z' },
    ])
    const w = await mountCard()
    await w.get('[data-testid="rent-notice-history-toggle"]').trigger('click')
    await flushPromises()
    expect(render.listDocumentRevisions).toHaveBeenCalledWith('d1')
    const rows = w.findAll('[data-testid="rent-notice-history"] li')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('Version 2')
    expect(rows[0].text()).toContain('Current')
    expect(rows[0].text()).toContain('Regenerated')
    expect(rows[1].text()).toContain('Issued before version history')
  })

  it('waits for a first PDF prepared in the background, then opens it', async () => {
    vi.useFakeTimers()
    try {
      api.getRentNoticeForInvoice.mockResolvedValueOnce({ ...notice, has_pdf: false })
      api.generateRenterStatement.mockResolvedValue({ ...notice, has_pdf: false, pdf_status: 'rendering' })
      api.getRentNoticeForInvoice.mockResolvedValue({ ...notice, has_pdf: true })
      const pdf = new Blob(['%PDF'], { type: 'application/pdf' })
      api.getRenterStatementDocumentBlob.mockResolvedValue(pdf)
      const w = await mountCard()

      await w.get('[data-testid="rent-notice-open"]').trigger('click')
      await flushPromises()
      expect(api.generateRenterStatement).toHaveBeenCalledWith('n1')
      expect(w.find('[data-testid="rent-notice-preparing"]').exists()).toBe(true)
      expect(api.getRenterStatementDocumentBlob).not.toHaveBeenCalled()

      await vi.advanceTimersByTimeAsync(3000)
      await flushPromises()
      expect(w.emitted('open-pdf')?.[0]).toEqual([pdf])
      expect(w.find('[data-testid="rent-notice-preparing"]').exists()).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })
})
