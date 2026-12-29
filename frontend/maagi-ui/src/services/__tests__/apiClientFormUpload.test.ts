/**
 * A form (file upload) goes out as multipart, whatever the caller passes: the client's default JSON content
 * type would make axios serialize the form to JSON, which the server rejects.
 */
import { describe, it, expect, vi } from 'vitest'
import { createApiClient } from '@/services/apiClient'

// axios is mocked globally (src/test/setup.ts): take the request handler the client registers.
const prepare = (data: unknown) => {
  vi.mocked(localStorage.getItem).mockReturnValue('token')
  const client = createApiClient()
  const calls = vi.mocked(client.interceptors.request.use).mock.calls
  const onRequest = calls[calls.length - 1][0] as (c: any) => any
  return onRequest({ url: '/files', method: 'post', data, headers: { 'Content-Type': 'application/json' } })
}

describe('form uploads', () => {
  it('sends a form as multipart', () => {
    const fd = new FormData()
    fd.append('file', new Blob(['x']), 'photo.jpg')
    expect(prepare(fd).headers['Content-Type']).toBe('multipart/form-data')
  })

  it('keeps JSON for other bodies', () => {
    expect(prepare({ a: 1 }).headers['Content-Type']).toBe('application/json')
  })
})
