import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises, DOMWrapper } from '@vue/test-utils'

const { mockList, mockAvailable, mockSave, mockTest } = vi.hoisted(() => ({
  mockList: vi.fn(),
  mockAvailable: vi.fn(),
  mockSave: vi.fn(),
  mockTest: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({ hasPermission: () => true }),
}))
vi.mock('@/services/paymentGatewayApi', () => ({
  PAYMENT_GATEWAY_PROVIDERS: ['wave', 'orange_money', 'mtn_momo', 'mock_momo', 'pispi'],
  paymentGatewayApi: { list: mockList, available: mockAvailable, save: mockSave, setEnabled: vi.fn(), testConnection: mockTest },
}))

import PaymentGatewaySettings from '../PaymentGatewaySettings.vue'

// The form is a Headless UI dialog, rendered outside the component's own tree.
const doc = () => new DOMWrapper(document.body)

const PISPI_FIELDS = [
  { key: 'client_id', kind: 'text', secret: false, required: true },
  { key: 'token_url', kind: 'url', secret: false, required: false },
  { key: 'participant_code', kind: 'text', secret: false, required: false },
  { key: 'client_certificate', kind: 'pem', secret: true, required: true, environments: ['live'] },
  { key: 'client_private_key', kind: 'pem', secret: true, required: true, environments: ['live'] },
]

async function openAddForm(provider = 'pispi') {
  const wrapper = mount(PaymentGatewaySettings, { props: { embedded: true }, attachTo: document.body })
  await flushPromises()
  await wrapper.find(`[data-testid="pg-setup-${provider}"]`).trigger('click')
  await flushPromises()
  return wrapper
}

describe('PaymentGatewaySettings — provider-specific fields', () => {
  beforeEach(() => {
    mockList.mockReset().mockResolvedValue([])
    mockAvailable.mockReset().mockResolvedValue({
      country: 'CI',
      providers: ['wave', 'pispi'],
      fields: { wave: [], pispi: PISPI_FIELDS },
    })
    mockSave.mockReset().mockResolvedValue({})
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('shows PI-SPI fields for the chosen environment only', async () => {
    const wrapper = await openAddForm()

    expect(doc().find('[data-testid="pg-form-extra-client_id"]').exists()).toBe(true)
    expect(doc().find('[data-testid="pg-form-extra-token_url"]').exists()).toBe(true)
    // The mTLS certificate is a live-only field.
    expect(doc().find('[data-testid="pg-form-extra-client_certificate"]').exists()).toBe(false)

    await doc().find('[data-testid="pg-form-environment"]').setValue('live')
    expect(doc().find('[data-testid="pg-form-extra-client_certificate"]').element.tagName).toBe('TEXTAREA')
  })

  it('sends settings and only the secrets that were filled in', async () => {
    const wrapper = await openAddForm()
    await doc().find('[data-testid="pg-form-environment"]').setValue('live')
    await doc().find('[data-testid="pg-form-merchant-id"]').setValue('agency-shid')
    await doc().find('[data-testid="pg-form-extra-client_id"]').setValue('client-1')
    await doc().find('[data-testid="pg-form-extra-token_url"]').setValue('https://auth.pispi.test/token')
    await doc().find('[data-testid="pg-form-extra-client_certificate"]').setValue('-----BEGIN CERTIFICATE-----')
    await doc().find('form').trigger('submit')
    await flushPromises()

    expect(mockSave).toHaveBeenCalledTimes(1)
    const [provider, body] = mockSave.mock.calls[0]
    expect(provider).toBe('pispi')
    expect(body.settings).toEqual({ client_id: 'client-1', token_url: 'https://auth.pispi.test/token' })
    expect(body.extra_secrets).toEqual({ client_certificate: '-----BEGIN CERTIFICATE-----' })
  })

  it('sends no provider fields for a provider without any', async () => {
    const wrapper = await openAddForm('wave')
    expect(doc().find('[data-testid="pg-form-extra-fields"]').exists()).toBe(false)
    await doc().find('form').trigger('submit')
    await flushPromises()

    const [, body] = mockSave.mock.calls[0]
    expect(body.settings).toBeUndefined()
    expect(body.extra_secrets).toBeUndefined()
  })

  it('tests a saved gateway and shows each step, with the failing one explained', async () => {
    mockList.mockResolvedValue([{
      id: 'gw-1', provider: 'pispi', environment: 'sandbox', merchant_id: 'shid', base_url: 'https://pispi.test',
      api_key_masked: '••••1234', secret_masked: '••••5678', webhook_secret_masked: '', enabled: false, updated_at: '',
    }])
    mockTest.mockResolvedValue({
      provider: 'pispi', environment: 'sandbox', ok: false,
      checks: [
        { step: 'token', ok: true },
        { step: 'api', ok: false, code: 'missing_permission', detail: 'PI-SPI responded 403' },
      ],
    })
    const wrapper = mount(PaymentGatewaySettings, { props: { embedded: true }, attachTo: document.body })
    await flushPromises()

    await wrapper.find('[data-testid="pg-test-pispi"]').trigger('click')
    await flushPromises()

    expect(mockTest).toHaveBeenCalledWith('pispi', 'sandbox')
    const result = wrapper.find('[data-testid="pg-test-result-pispi"]')
    expect(result.text()).toContain('paymentGateways.test.failed')
    expect(wrapper.find('[data-testid="pg-test-step-api"]').text()).toContain('paymentGateways.test.codes.missing_permission')
    expect(wrapper.find('[data-testid="pg-test-step-token"]').text()).not.toContain('codes')
  })

  it('lists every gateway offered in the country, set up or not', async () => {
    mockList.mockResolvedValue([{
      id: 'gw-w', provider: 'wave', environment: 'sandbox', merchant_id: 'm', base_url: '', api_key_masked: '••••1234',
      secret_masked: '', webhook_secret_masked: '', enabled: true, updated_at: '',
    }])
    const wrapper = mount(PaymentGatewaySettings, { props: { embedded: true }, attachTo: document.body })
    await flushPromises()

    expect(wrapper.find('[data-testid="pg-status-wave"]').text()).toBe('paymentGateways.status.connected')
    expect(wrapper.find('[data-testid="pg-status-pispi"]').text()).toBe('paymentGateways.status.notSetUp')
    // PI-SPI is offered with a "Set up" action; Wave offers to add live credentials.
    expect(wrapper.find('[data-testid="pg-setup-pispi"]').text()).toBe('paymentGateways.actions.setUp')
    expect(wrapper.find('[data-testid="pg-setup-wave"]').text()).toContain('paymentGateways.actions.addEnvironment')
  })

  it('opens the form for the card\'s gateway and environment', async () => {
    mockList.mockResolvedValue([{
      id: 'gw-w', provider: 'wave', environment: 'sandbox', merchant_id: 'm', base_url: '', api_key_masked: '',
      secret_masked: '', webhook_secret_masked: '', enabled: true, updated_at: '',
    }])
    const wrapper = mount(PaymentGatewaySettings, { props: { embedded: true }, attachTo: document.body })
    await flushPromises()
    await wrapper.find('[data-testid="pg-setup-wave"]').trigger('click')
    await flushPromises()
    expect((doc().find('[data-testid="pg-form-environment"]').element as HTMLSelectElement).value).toBe('live')
    await doc().find('form').trigger('submit')
    await flushPromises()
    expect(mockSave.mock.calls[0][0]).toBe('wave')
    expect(mockSave.mock.calls[0][1].environment).toBe('live')
  })

  it('opens the set-up form in a modal and closes it from the close button', async () => {
    const wrapper = await openAddForm()
    expect(doc().find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="pg-form"]').exists()).toBe(false) // not inline in the page
    await doc().find('[data-testid="pg-form-close"]').trigger('click')
    await flushPromises()
    expect(mockSave).not.toHaveBeenCalled()
  })
})
