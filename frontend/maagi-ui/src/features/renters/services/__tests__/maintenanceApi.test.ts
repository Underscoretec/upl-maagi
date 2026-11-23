import { describe, it, expect, beforeEach, vi } from 'vitest'

const client = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), patch: vi.fn(), put: vi.fn() }))
vi.mock('@/services/apiClient', async () => {
  const actual = await vi.importActual<any>('@/services/apiClient')
  return { ...actual, createApiClient: () => client }
})

import renterMaintenanceApi, {
  buildCreatePayload,
  toMaintenanceRequest,
  RenterMaintenanceUnavailableError
} from '../maintenanceApi'

const ok = (data: unknown, status = 200) => ({ status, data: { success: true, data } })
const RAW = {
  id: 'r1',
  property_id: 'p1',
  unit_id: 'u1',
  requestor_id: 'user-1',
  title: 'Leak',
  description: 'Drip',
  category: 'plumbing',
  priority: 'high',
  status: 'submitted',
  location: 'Kitchen',
  contact_info: { name: 'Renter', email: 'r@x.com', phone: '1' },
  requested_at: '2026-11-01T10:00:00Z',
  satisfaction_rating: 4,
  property_name: 'Villa',
  unit_number: 'A1'
}

describe('renter maintenance client', () => {
  beforeEach(() => vi.clearAllMocks())

  it('maps raw responses once (camelCase added, raw keys kept)', () => {
    const m = toMaintenanceRequest(RAW)
    expect(m).toMatchObject({ id: 'r1', propertyId: 'p1', unitNumber: 'A1', propertyName: 'Villa', reportedDate: RAW.requested_at, tenantRating: 4, urgency: 'urgent' })
    expect(m.property_id).toBe('p1')
  })

  it('lists from GET /renters/me/maintenance (not the agency route) and maps items', async () => {
    client.get.mockResolvedValue(ok({ items: [RAW], total: 1, page: 1, limit: 100, total_pages: 1 }))
    const res = await renterMaintenanceApi.getMyMaintenanceRequests({ status: ['submitted', 'assigned'] })
    const url = client.get.mock.calls[0][0] as string
    expect(url.startsWith('/renters/me/maintenance?')).toBe(true)
    expect(url).not.toContain('/maintenance/requests')
    expect(decodeURIComponent(url)).toContain('status=submitted,assigned')
    expect(res.requests[0].propertyId).toBe('p1')
    expect(res.pagination.total).toBe(1)
  })

  it('tolerates a null item list', async () => {
    client.get.mockResolvedValue(ok({ items: null, total: 0 }))
    expect((await renterMaintenanceApi.getMyMaintenanceRequests()).requests).toEqual([])
  })

  it('propagates list errors instead of inventing requests', async () => {
    client.get.mockRejectedValue(new Error('403'))
    await expect(renterMaintenanceApi.getMyMaintenanceRequests()).rejects.toThrow('403')
  })

  it('gets one request from /renters/me/maintenance/:id and propagates 404', async () => {
    client.get.mockResolvedValueOnce(ok(RAW))
    expect((await renterMaintenanceApi.getMaintenanceRequest('r1')).id).toBe('r1')
    expect(client.get).toHaveBeenCalledWith('/renters/me/maintenance/r1')
    client.get.mockRejectedValueOnce(Object.assign(new Error('nf'), { code: 'MAINTENANCE_REQUEST_NOT_FOUND' }))
    await expect(renterMaintenanceApi.getMaintenanceRequest('zz')).rejects.toThrow('nf')
  })

  it('creates as JSON without requestor fields', async () => {
    client.post.mockResolvedValue(ok(RAW, 201))
    const payload = { property_id: 'p1', unit_id: 'u1', title: 'Leak', description: 'Drip', category: 'plumbing', priority: 'high' }
    await renterMaintenanceApi.submitRequest(payload)
    expect(client.post).toHaveBeenCalledWith('/renters/me/maintenance', payload)
    expect(Object.keys(client.post.mock.calls[0][1])).not.toContain('requestor_id')
  })

  it('creates as multipart with before_images[i] and contact_info.<k>', async () => {
    client.post.mockResolvedValue(ok(RAW, 201))
    const file = new File(['x'], 'a.png', { type: 'image/png' })
    await renterMaintenanceApi.submitRequest(
      { property_id: 'p1', title: 't', description: 'd', category: 'plumbing', priority: 'low', contact_info: { name: 'N', email: 'e@x.com' } },
      [file]
    )
    const [url, form] = client.post.mock.calls[0]
    expect(url).toBe('/renters/me/maintenance')
    expect(form).toBeInstanceOf(FormData)
    expect(form.get('property_id')).toBe('p1')
    expect(form.get('contact_info.name')).toBe('N')
    expect((form.get('before_images[0]') as File).name).toBe('a.png')
  })

  it('does not fake a success when creation fails', async () => {
    client.post.mockRejectedValue(Object.assign(new Error('nope'), { code: 'MAINTENANCE_NOT_YOUR_UNIT' }))
    await expect(
      renterMaintenanceApi.createMaintenanceRequest(
        { title: 't', description: 'd', category: 'plumbing', priority: 'low', location: { specific_location: 'k' }, contacts: [], is_emergency: false, property_id: 'p1' } as any,
        { id: 'u', name: 'N', email: 'e@x.com' }
      )
    ).rejects.toThrow('nope')
  })

  it('validates locally before creating (no network call)', async () => {
    await expect(
      renterMaintenanceApi.createMaintenanceRequest({ title: '', description: '', category: '', priority: '', location: { specific_location: '' }, contacts: [], is_emergency: false } as any, { id: 'u', name: 'N', email: 'e' })
    ).rejects.toThrow(/Validation failed/)
    expect(client.post).not.toHaveBeenCalled()
  })

  it('buildCreatePayload sends the unit and no requestor', () => {
    const p = buildCreatePayload(
      { title: ' t ', description: 'd', category: 'plumbing', priority: 'low', location: { specific_location: ' k ' }, contacts: [], is_emergency: false, property_id: 'p1', unit_id: 'u1' } as any,
      { id: 'u', name: 'N', email: 'e@x.com' }
    )
    expect(p).toMatchObject({ property_id: 'p1', unit_id: 'u1', title: 't', location: 'k' })
    expect(p).not.toHaveProperty('requestor_id')
  })

  it('cancels with PATCH {action: cancel, reason}', async () => {
    client.patch.mockResolvedValue(ok({ ...RAW, status: 'cancelled' }))
    const r = await renterMaintenanceApi.cancelMaintenanceRequest('r1', 'fixed it myself')
    expect(client.patch).toHaveBeenCalledWith('/renters/me/maintenance/r1', { action: 'cancel', reason: 'fixed it myself' })
    expect(r.status).toBe('cancelled')
  })

  it('propagates a 409 on cancel', async () => {
    client.patch.mockRejectedValue(new Error('409'))
    await expect(renterMaintenanceApi.cancelMaintenanceRequest('r1')).rejects.toThrow('409')
  })

  it('rates with PUT /:id/rating', async () => {
    client.put.mockResolvedValue(ok(RAW))
    await renterMaintenanceApi.rateMaintenanceRequest('r1', 5, 'great')
    expect(client.put).toHaveBeenCalledWith('/renters/me/maintenance/r1/rating', { rating: 5, feedback: 'great' })
  })

  it('has no network calls or mock data for features without a renter endpoint', async () => {
    expect(await renterMaintenanceApi.getEmergencyContacts()).toEqual([])
    expect(await renterMaintenanceApi.getCommunications('r1')).toEqual([])
    expect((await renterMaintenanceApi.getMyWorkOrders()).work_orders).toEqual([])
    await expect(renterMaintenanceApi.addCommunication('r1', 'hi')).rejects.toBeInstanceOf(RenterMaintenanceUnavailableError)
    await expect(renterMaintenanceApi.uploadAttachments('r1', [])).rejects.toBeInstanceOf(RenterMaintenanceUnavailableError)
    await expect(renterMaintenanceApi.updateMaintenanceRequest('r1', {})).rejects.toBeInstanceOf(RenterMaintenanceUnavailableError)
    for (const fn of Object.values(client)) expect(fn).not.toHaveBeenCalled()
  })
})
