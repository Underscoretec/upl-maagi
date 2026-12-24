import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

function signedIn(permissions: string[]) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency staff',
    slug: 'agency_staff',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /properties': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }),
    'GET /owners': ok({ items: [], total: 0 }),
    'POST /imports/jobs': ok({ job: { id: 'job-1' } }),
    'GET /imports/jobs/job-1': ok({
      id: 'job-1',
      type: 'properties',
      status: 'completed',
      successful_records: 2,
      skipped_records: 0,
      failed_records: 1,
      progress_percent: 100,
      validation_errors: [{ row: 4, column: '', value: '', message: 'owner not found' }],
    }),
  })
}

const inBody = <T extends Element = HTMLElement>(testId: string) =>
  document.body.querySelector<T>(`[data-testid="${testId}"]`)

async function openAddMenu(wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper']) {
  await wrapper.get('[data-testid="add-property"]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
}

describe('import properties', () => {
  it('sends the CSV as a properties job, shows the result and reloads the list', async () => {
    const calls = signedIn(['*:*'])
    const { wrapper } = await mountAt('/en/agency/properties')
    await flushPromises()
    await openAddMenu(wrapper)
    inBody('properties-import')!.click()
    await flushPromises()

    const input = inBody<HTMLInputElement>('import-file')!
    const file = new File(['title\nVilla'], 'properties.csv', { type: 'text/csv' })
    Object.defineProperty(input, 'files', { value: [file], configurable: true })
    input.dispatchEvent(new Event('change'))
    await flushPromises()
    const listsBefore = calls.filter((c) => c.route === 'GET /properties').length
    // The file is read first: the review shows, then Import can be pressed.
    await vi.waitFor(() =>
      expect((inBody('import-submit') as HTMLButtonElement).disabled).toBe(false),
    )
    expect(inBody('import-preview')!.textContent).toContain('Villa')
    inBody('import-submit')!.click()

    await vi.waitFor(() => expect(inBody('import-done')).not.toBeNull())
    const form = calls.find((c) => c.route === 'POST /imports/jobs')!.body as FormData
    expect(form.get('entity_type')).toBe('properties')
    expect((form.get('file') as File).name).toBe('properties.csv')
    expect(inBody('import-row-errors')!.textContent).toContain('owner not found')
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === 'GET /properties').length).toBeGreaterThan(
        listsBefore,
      ),
    )
  })

  it('is offered only with the bulk import permission', async () => {
    signedIn(['properties:create', 'properties:read'])
    const { wrapper } = await mountAt('/en/agency/properties')
    await flushPromises()
    await openAddMenu(wrapper)

    expect(inBody('new-property')).not.toBeNull()
    expect(inBody('properties-import')).toBeNull()
  })
})
