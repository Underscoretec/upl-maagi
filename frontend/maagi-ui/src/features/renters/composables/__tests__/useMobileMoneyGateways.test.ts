import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useMobileMoneyGateways } from '../useMobileMoneyGateways'

vi.mock('../../services/paymentApi', () => ({
  default: {
    getEnabledGateways: vi.fn(),
  },
}))

describe('useMobileMoneyGateways', () => {
  let paymentApiMock: { getEnabledGateways: ReturnType<typeof vi.fn> }

  beforeEach(async () => {
    vi.clearAllMocks()
    paymentApiMock = (await import('../../services/paymentApi')).default as unknown as {
      getEnabledGateways: ReturnType<typeof vi.fn>
    }
  })

  it('starts disabled with no providers loaded', () => {
    const { providers, isEnabled, loading, loaded } = useMobileMoneyGateways()
    expect(providers.value).toEqual([])
    expect(isEnabled.value).toBe(false)
    expect(loading.value).toBe(false)
    expect(loaded.value).toBe(false)
  })

  it('gates on: enabled when >= 1 provider is returned', async () => {
    paymentApiMock.getEnabledGateways.mockResolvedValue(['wave', 'orange_money'])

    const { providers, isEnabled, load, loaded } = useMobileMoneyGateways()
    await load()

    expect(providers.value).toEqual(['wave', 'orange_money'])
    expect(isEnabled.value).toBe(true)
    expect(loaded.value).toBe(true)
  })

  it('gates off: disabled when the tenant has none enabled', async () => {
    paymentApiMock.getEnabledGateways.mockResolvedValue([])

    const { isEnabled, load } = useMobileMoneyGateways()
    await load()

    expect(isEnabled.value).toBe(false)
  })

  it('fails closed (disabled, no throw) when the request errors', async () => {
    paymentApiMock.getEnabledGateways.mockRejectedValue(new Error('network down'))

    const { isEnabled, providers, error, load } = useMobileMoneyGateways()
    await expect(load()).resolves.toBeUndefined()

    expect(isEnabled.value).toBe(false)
    expect(providers.value).toEqual([])
    expect(error.value).toBe('network down')
  })

  it('sets loading true during the request and false after', async () => {
    let resolveFn: (value: string[]) => void = () => {}
    paymentApiMock.getEnabledGateways.mockReturnValue(
      new Promise((resolve) => {
        resolveFn = resolve
      })
    )

    const { loading, load } = useMobileMoneyGateways()
    const promise = load()
    expect(loading.value).toBe(true)

    resolveFn(['wave'])
    await promise

    expect(loading.value).toBe(false)
  })
})
