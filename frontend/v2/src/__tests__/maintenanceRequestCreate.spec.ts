import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
  URL.createObjectURL = vi.fn<(blob: Blob) => string>(() => 'blob:photo')
  URL.revokeObjectURL = vi.fn<(url: string) => void>()
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/maintenance/requests/new'
const ID = '39dbe2b3-bb95-4701-a54d-43a702610774'

const renter = {
  id: 'rn-1',
  renter_type: 'individual',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  renter_code: 'R-1',
}
const lease = {
  id: 'l-1',
  lease_number: 'BAIL-1',
  status: 'active',
  property_id: 'p-1',
  unit_id: 'u-7',
  unit_number: '7',
  renter_id: 'rn-1',
  property_name: 'Immeuble',
  monthly_rent: { amount: 180000, currency: 'XOF' },
}

type Answer = () => ReturnType<typeof ok>

function signedIn(options: { leases?: unknown[]; create?: Answer; upload?: Answer } = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const sent: unknown[] = []
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    'GET /renters': () => ok({ renter_profiles: [renter], total: 1, page: 1, page_size: 25 }),
    'GET /leases': () =>
      ok({ items: options.leases ?? [lease], total: 1, page: 1, page_size: 50, total_pages: 1 }),
    'GET /properties/p-1/units': () => ok({ units: [{ id: 'u-7', unit_number: '7' }] }),
    'POST /maintenance/requests': (body) => {
      sent.push(body)
      return (options.create ?? (() => ok({ id: ID })))()
    },
    [`POST /maintenance/requests/${ID}/attachments`]: options.upload ?? (() => ok({})),
  })
  return { calls, sent }
}

const element = <T extends Element = HTMLElement>(id: string) =>
  document.body.querySelector<T & HTMLElement>(`[data-testid="${id}"]`)
const waitFor = (id: string) =>
  vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })

async function type(id: string, value: string) {
  const field = element<HTMLInputElement>(id)!
  field.value = value
  field.dispatchEvent(new Event(field.tagName === 'SELECT' ? 'change' : 'input'))
  await flushPromises()
}
async function open() {
  const mounted = await mountAt(PATH)
  await waitFor('create-form')
  return mounted
}
async function chooseRenter() {
  element('create-renter-search')!.click()
  await waitFor('picker-option')
  element('picker-option')!.click()
  await flushPromises()
}
async function fill() {
  await type('create-title', ' Leaking tap ')
  await type('create-description', 'Under the sink')
  await type('create-location', 'Kitchen')
  await type('create-category', 'plumbing')
  await type('create-priority', 'high')
}
async function submit() {
  element('create-form')!.dispatchEvent(new Event('submit', { cancelable: true }))
  await flushPromises()
}
async function addPhoto(file: File) {
  const input = element<HTMLInputElement>('create-photo-input')!
  Object.defineProperty(input, 'files', { value: [file], configurable: true })
  input.dispatchEvent(new Event('change'))
  await flushPromises()
}
const png = () => new File(['x'], 'tap.png', { type: 'image/png' })

describe('create maintenance request', () => {
  it('asks for every required field and sends nothing', async () => {
    const { sent } = signedIn()
    await open()
    await submit()
    await vi.waitFor(() => expect(document.body.textContent).toContain('Choose a renter.'))
    expect(document.body.textContent).toContain('This field is required.')
    expect(sent).toEqual([])
  })

  it("creates for the renter's lease and unit, then uploads the photos", async () => {
    const { sent, calls } = signedIn()
    await open()
    await chooseRenter()
    await waitFor('create-unit')
    await fill()
    await addPhoto(png())
    await submit()
    await submit()
    await vi.waitFor(() => expect(router.currentRoute.value.params.id).toBe(ID))
    expect(sent).toEqual([
      {
        property_id: 'p-1',
        unit_id: 'u-7',
        title: 'Leaking tap',
        description: 'Under the sink',
        category: 'plumbing',
        priority: 'high',
        location: 'Kitchen',
        requestor_type: 'agent',
        is_warranty_claim: false,
        tenant_visible: true,
        contact_info: { name: 'Awa Koné', email: 'awa@example.com', phone: '+2250700000000' },
      },
    ])
    expect(calls.filter((c) => c.route.endsWith('/attachments'))).toHaveLength(1)
  })

  it('sends that the renter is not to see the request', async () => {
    const { sent } = signedIn()
    await open()
    await chooseRenter()
    await waitFor('create-unit')
    await fill()
    element('create-visible')!.click()
    await flushPromises()
    await submit()
    await vi.waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toMatchObject({ tenant_visible: false })
  })

  it('keeps the request when the photos fail', async () => {
    const { sent } = signedIn({ upload: () => fail(500, 'internal_error') })
    await open()
    await chooseRenter()
    await waitFor('create-unit')
    await fill()
    await addPhoto(png())
    await submit()
    await vi.waitFor(() => expect(router.currentRoute.value.params.id).toBe(ID))
    expect(sent).toHaveLength(1)
  })

  it('says when the renter has no active lease', async () => {
    const { sent } = signedIn({ leases: [] })
    await open()
    await chooseRenter()
    await waitFor('create-no-lease')
    await fill()
    await submit()
    expect(sent).toEqual([])
  })

  it('refuses a file that is not a photo', async () => {
    signedIn()
    await open()
    await addPhoto(new File(['x'], 'a.pdf', { type: 'application/pdf' }))
    expect(element('create-photo-error')!.textContent).toContain('Only JPEG and PNG')
    expect(element('create-photo')).toBeNull()
  })

  it('refuses an empty photo and the same one twice', async () => {
    signedIn()
    await open()
    await addPhoto(new File([], 'blank.png', { type: 'image/png' }))
    expect(element('create-photo-error')!.textContent).toContain('empty')
    const photo = png()
    await addPhoto(photo)
    await addPhoto(photo)
    expect(element('create-photo-error')!.textContent).toContain('already added')
    expect(document.body.querySelectorAll('[data-testid="create-photo"]')).toHaveLength(1)
  })

  it('stays on the form and explains a refused creation', async () => {
    signedIn({ create: () => fail(400, 'bad_request') })
    await open()
    await chooseRenter()
    await waitFor('create-unit')
    await fill()
    await submit()
    await vi.waitFor(() =>
      expect(element('create-error')?.textContent).toContain('check all required fields'),
    )
    expect(element<HTMLButtonElement>('create-submit')!.disabled).toBe(false)
  })
})
