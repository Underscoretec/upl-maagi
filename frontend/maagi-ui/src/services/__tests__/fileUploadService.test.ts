import { describe, it, expect, vi, beforeEach } from 'vitest'

const post = vi.fn()
vi.mock('../apiClient', () => ({
  apiClient: { post: (...a: unknown[]) => post(...a) },
  handleApiResponse: (r: { data: { data: unknown } }) => r.data.data,
}))

import { uploadFile } from '../fileUploadService'
import { useUploadQueue } from '@/composables/useUploadQueue'

const f = new File(['x'], 'a.pdf', { type: 'application/pdf' })
beforeEach(() => { post.mockReset() })

describe('uploadFile', () => {
  it('posts multipart fields to /files and returns the id', async () => {
    post.mockResolvedValue({ data: { data: { file: { id: 'f1' } } } })
    expect(await uploadFile(f, { entityType: 'tax_receipt', entityId: 'e1', category: 'financial_document' })).toEqual({ id: 'f1' })
    const [url, fd] = post.mock.calls[0]
    expect(url).toBe('/files')
    expect((fd as FormData).get('entity_type')).toBe('tax_receipt')
    expect((fd as FormData).get('entity_id')).toBe('e1')
    expect((fd as FormData).get('category')).toBe('financial_document')
    expect((fd as FormData).get('file')).toBeInstanceOf(File)
  })

  it('supports the documents endpoint shape and reports progress', async () => {
    post.mockImplementation(async (...args: unknown[]) => { const cfg = args[2] as { onUploadProgress: (e: object) => void }; cfg.onUploadProgress({ loaded: 1, total: 4 }); return { data: { data: { id: 'd1' } } } })
    const seen: number[] = []
    expect(await uploadFile(f, { endpoint: '/documents/upload', onProgress: (p) => seen.push(p) })).toEqual({ id: 'd1' })
    expect(post.mock.calls[0][0]).toBe('/documents/upload')
    expect(seen).toEqual([25])
  })

  it('throws when no id comes back', async () => {
    post.mockResolvedValue({ data: { data: {} } })
    await expect(uploadFile(f)).rejects.toThrow()
  })
})

describe('useUploadQueue', () => {
  it('tracks progress and the resulting id', async () => {
    post.mockImplementation(async (...args: unknown[]) => { const cfg = args[2] as { onUploadProgress: (e: object) => void }; cfg.onUploadProgress({ loaded: 1, total: 2 }); return { data: { data: { file: { id: 'f2' } } } } })
    const q = useUploadQueue({ entityType: 'x' })
    const item = await q.add(f)
    expect(item).toMatchObject({ name: 'a.pdf', state: 'done', progress: 100, id: 'f2' })
    expect(q.items.value).toHaveLength(1)
  })

  it('records a failure without throwing', async () => {
    post.mockRejectedValue(new Error('boom'))
    const q = useUploadQueue()
    const item = await q.add(f)
    expect(item.state).toBe('failed')
    expect(item.error).toBe('boom')
    q.clear()
    expect(q.items.value).toHaveLength(0)
  })
})
