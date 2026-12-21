import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/documents.json'

const { mockList, mockRetry } = vi.hoisted(() => ({ mockList: vi.fn(), mockRetry: vi.fn() }))
vi.mock('@/services/renderFailuresApi', () => ({ renderFailuresApi: { list: mockList, retry: mockRetry } }))

import RenderFailuresPanel from '../RenderFailuresPanel.vue'

const i18n = () => createI18n({ legacy: false, locale: 'en', messages: { en: { documents: en } } })

const failure = {
  id: 'f1', kind: 'invoice_notice', entity_id: 'inv-1', label: 'AV-0007',
  error_code: 'render_timeout', attempts: 5, failed_at: '2026-11-29T10:00:00Z',
}

describe('RenderFailuresPanel', () => {
  beforeEach(() => {
    mockList.mockReset()
    mockRetry.mockReset()
  })

  it('shows nothing when every document rendered', async () => {
    mockList.mockResolvedValue([])
    const w = mount(RenderFailuresPanel, { global: { plugins: [i18n()] } })
    await flushPromises()
    expect(w.find('[data-testid="render-failures"]').exists()).toBe(false)
  })

  it('lists each failed document with a translated kind and reason, never the raw code', async () => {
    mockList.mockResolvedValue([failure])
    const w = mount(RenderFailuresPanel, { global: { plugins: [i18n()] } })
    await flushPromises()
    const text = w.find('[data-testid="render-failures"]').text()
    expect(text).toContain('1 document could not be rendered')
    expect(text).toContain('AV-0007')
    expect(text).toContain('Rent notice')
    expect(text).toContain('Rendering took too long')
    expect(text).not.toContain('render_timeout')
  })

  it('retry queues the render and marks the row as queued', async () => {
    mockList.mockResolvedValue([failure])
    mockRetry.mockResolvedValue({ ...failure, retried_at: '2026-11-29T11:00:00Z' })
    const w = mount(RenderFailuresPanel, { global: { plugins: [i18n()] } })
    await flushPromises()
    await w.find('[data-testid="render-failure-retry-f1"]').trigger('click')
    await flushPromises()
    expect(mockRetry).toHaveBeenCalledWith('f1')
    expect(w.find('[data-testid="render-failure-queued-f1"]').exists()).toBe(true)
  })

  it('a failed retry shows a translated message', async () => {
    mockList.mockResolvedValue([failure])
    mockRetry.mockRejectedValue(new Error('render_retry_unavailable'))
    const w = mount(RenderFailuresPanel, { global: { plugins: [i18n()] } })
    await flushPromises()
    await w.find('[data-testid="render-failure-retry-f1"]').trigger('click')
    await flushPromises()
    expect(w.text()).toContain('The document could not be queued again. Try again.')
    expect(w.text()).not.toContain('render_retry_unavailable')
  })
})
