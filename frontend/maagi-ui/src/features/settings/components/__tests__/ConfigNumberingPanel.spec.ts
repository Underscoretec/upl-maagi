import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import ConfigNumberingPanel from '../ConfigNumberingPanel.vue'

const { apis, setAgencyCodeMock } = vi.hoisted(() => {
const BASE = ['PREFIX', 'YYYY', 'YY', 'MM', 'DD', 'SEQ', 'RAND'].map((token) => ({ token, context: false, applies_to: ['invoice', 'lease'] }))
const scheme = (template: string, confirmed: boolean) => ({
  template, prefix: template.split('-')[0], seq_reset_mode: 'yearly', seq_padding: 4, confirmed, samples: [template.replace('{SEQ}', '0001')],
  agency_code: 'Y5CW4',
  available_tokens: [
    ...BASE,
    { token: 'TENANT_CODE', context: true, applies_to: ['engagement', 'invoice', 'lease'] },
    { token: 'PROP_CODE', context: true, applies_to: ['engagement', 'invoice', 'lease'] },
  ],
})
const mk = (template: string, confirmed: boolean) => ({
  getActiveScheme: vi.fn().mockResolvedValue(scheme(template, confirmed)),
  updateScheme: vi.fn().mockResolvedValue(scheme(template, confirmed)),
  previewScheme: vi.fn().mockResolvedValue({ samples: [] }),
  confirmScheme: vi.fn().mockResolvedValue(undefined),
})
  const apis = {
  lease: mk('LSE-{SEQ}', true),
  invoice: mk('INV-{SEQ}', true),
  statement: mk('AV-{SEQ}', true),
  engagement: mk('ENG-{SEQ}', false),
  receipt: mk('REC-{SEQ}', false),
  owner_statement: mk('STMT-{OWNER_CODE}-{SEQ}', false),
}
  return { apis, setAgencyCodeMock: vi.fn().mockResolvedValue(undefined) }
})

vi.mock('@/services/leaseNumberingApi', () => ({ leaseNumberingApi: apis.lease }))
vi.mock('@/services/invoiceNumberingApi', () => ({ invoiceNumberingApi: apis.invoice }))
vi.mock('@/services/renterStatementNumberingApi', () => ({ renterStatementNumberingApi: apis.statement }))
vi.mock('@/services/numberingApi', () => ({ engagementNumberingApi: apis.engagement, receiptNumberingApi: apis.receipt, ownerStatementNumberingApi: apis.owner_statement, setAgencyCode: setAgencyCodeMock }))
vi.mock('@/services/renterDocumentCultureApi', () => ({ renterDocumentCultureApi: { get: vi.fn().mockResolvedValue({ culture: 'notice_first' }) } }))

describe('ConfigNumberingPanel', () => {
  beforeEach(() => vi.clearAllMocks())

  it('lists the engagement series and saves it with the others', async () => {
    const w = mount(ConfigNumberingPanel)
    await flushPromises()
    const input = w.find('[data-testid="cfg-numbering-engagement"]')
    expect(input.exists()).toBe(true)
    expect((input.element as HTMLInputElement).value).toBe('ENG-{SEQ}')

    await input.setValue('MAN-{SEQ}')
    await w.find('[data-testid="cfg-numbering-save"]').trigger('click')
    await flushPromises()
    expect(apis.engagement.updateScheme).toHaveBeenCalledWith(expect.objectContaining({ template: 'MAN-{SEQ}' }))
  })

  it('lists the receipt and owner statement series and saves an owner statement pattern', async () => {
    const w = mount(ConfigNumberingPanel)
    await flushPromises()
    expect((w.find('[data-testid="cfg-numbering-receipt"]').element as HTMLInputElement).value).toBe('REC-{SEQ}')
    const owner = w.find('[data-testid="cfg-numbering-owner_statement"]')
    expect((owner.element as HTMLInputElement).value).toBe('STMT-{OWNER_CODE}-{SEQ}')

    await owner.setValue('RP-{OWNER_CODE}-{YYYY}-{SEQ}')
    await w.find('[data-testid="cfg-numbering-save"]').trigger('click')
    await flushPromises()
    expect(apis.owner_statement.updateScheme).toHaveBeenCalledWith(expect.objectContaining({ template: 'RP-{OWNER_CODE}-{YYYY}-{SEQ}' }))
    expect(apis.receipt.updateScheme).not.toHaveBeenCalled()
  })

  it("doesn't open the import confirmation for the engagement series", async () => {
    const w = mount(ConfigNumberingPanel)
    await flushPromises()
    expect(w.find('[data-testid="cfg-numbering-confirm"]').exists()).toBe(false)
  })

  it('shows the tokens reported by the API, with where each applies', async () => {
    const w = mount(ConfigNumberingPanel)
    await flushPromises()
    const legend = w.find('[data-testid="cfg-numbering-legend"]')
    expect(legend.text()).toContain('{TENANT_CODE}')
    expect(legend.text()).toContain('{PROP_CODE}')
    expect(legend.text()).toContain('{SEQ:N}')
    expect(w.find('[data-testid="cfg-numbering-token-TENANT_CODE"]').text()).toMatch(/engagement|Engagements|Mandats/i)
  })

  it('shows the agency code and saves a new one', async () => {
    const w = mount(ConfigNumberingPanel)
    await flushPromises()
    const input = w.find('[data-testid="cfg-numbering-agency-code-input"]')
    expect((input.element as HTMLInputElement).value).toBe('Y5CW4')
    await input.setValue('kcra')
    await w.find('[data-testid="cfg-numbering-agency-code-save"]').trigger('click')
    await flushPromises()
    expect(setAgencyCodeMock).toHaveBeenCalledWith('KCRA')
  })

  it('translates a token the document does not support instead of showing backend text', async () => {
    const { MAAGIApiError } = await import('@/services/apiClient')
    apis.invoice.updateScheme.mockRejectedValueOnce(new MAAGIApiError({
      message: 'raw backend text', status: 400, code: 'NUMBERING_TOKEN_NOT_AVAILABLE',
      details: { details: { token: 'UNIT' } }, timestamp: '',
    } as never))
    const w = mount(ConfigNumberingPanel)
    await flushPromises()
    await w.find('[data-testid="cfg-numbering-invoice"]').setValue('INV-{UNIT}-{SEQ}')
    await w.find('[data-testid="cfg-numbering-save"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="cfg-numbering-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('tokenNotAvailable')
    expect(err.text()).not.toContain('raw backend text')
  })
})
