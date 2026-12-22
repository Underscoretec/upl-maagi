import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import ListSearch from '../components/ListSearch.vue'
import { i18n } from '../i18n'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

function render(modelValue = '', extra: Record<string, unknown> = {}) {
  const wrapper = mount(ListSearch, {
    props: { modelValue, label: 'Search owners', ...extra },
    global: { plugins: [i18n] },
    attachTo: document.body,
  })
  const input = () => wrapper.get('input')
  const sent = () => (wrapper.emitted('update:modelValue') ?? []).map(([value]) => value)
  return { wrapper, input, sent }
}

describe('list search box', () => {
  it('waits for a pause in typing, then sends the trimmed text once', async () => {
    const { input, sent } = render()
    await input().setValue('k')
    await input().setValue('ko')
    await input().setValue('kou ')
    vi.advanceTimersByTime(299)
    expect(sent()).toEqual([])
    vi.advanceTimersByTime(1)
    expect(sent()).toEqual(['kou'])
  })

  it('sends at once on Enter, and nothing more after the pause', async () => {
    const { input, sent } = render()
    await input().setValue('awa')
    await input().trigger('keydown', { key: 'Enter' })
    expect(sent()).toEqual(['awa'])
    vi.advanceTimersByTime(500)
    // The pause fires too, but the list already applies "awa": nothing is sent twice.
    expect(sent()).toEqual(['awa'])
  })

  it('clears with Escape and with the clear button', async () => {
    const first = render('awa')
    expect(first.input().element.value).toBe('awa')
    await first.input().trigger('keydown', { key: 'Escape' })
    expect(first.input().element.value).toBe('')
    expect(first.sent()).toEqual([''])
    first.wrapper.unmount()

    const second = render('awa')
    await second.wrapper.get('[data-testid="list-search-clear"]').trigger('click')
    expect(second.sent()).toEqual([''])
    expect(second.wrapper.find('[data-testid="list-search-clear"]').exists()).toBe(false)
  })

  it('has no clear button while the box is empty', () => {
    const { wrapper } = render()
    expect(wrapper.find('[data-testid="list-search-clear"]').exists()).toBe(false)
  })

  it('sends nothing when only spaces changed', async () => {
    const { input, sent } = render('awa')
    await input().setValue('  awa  ')
    vi.advanceTimersByTime(400)
    await input().trigger('keydown', { key: 'Enter' })
    expect(sent()).toEqual([])
  })

  it('cuts the search at the length limit', async () => {
    const { input, sent } = render('', { maxLength: 10 })
    expect(input().attributes('maxlength')).toBe('10')
    await input().setValue('x'.repeat(30))
    await input().trigger('keydown', { key: 'Enter' })
    expect(sent()).toEqual(['x'.repeat(10)])
  })

  it('does not send while an accented letter is still being composed', async () => {
    const { input, sent } = render()
    await input().trigger('compositionstart')
    await input().setValue('kouam')
    vi.advanceTimersByTime(500)
    await input().trigger('keydown', { key: 'Enter' })
    expect(sent()).toEqual([])
    await input().setValue('kouamé')
    await input().trigger('compositionend')
    vi.advanceTimersByTime(300)
    expect(sent()).toEqual(['kouamé'])
  })

  it('follows the list when the search changes elsewhere (back button, clear filters)', async () => {
    const { wrapper, input } = render('awa')
    await wrapper.setProps({ modelValue: 'yao' })
    expect(input().element.value).toBe('yao')
    await wrapper.setProps({ modelValue: '' })
    expect(input().element.value).toBe('')
  })

  it('keeps what is being typed when the list catches up with it', async () => {
    const { wrapper, input } = render('')
    await input().setValue('awa ')
    await wrapper.setProps({ modelValue: 'awa' })
    expect(input().element.value).toBe('awa ')
  })

  it('says it is a search, with a label, and shows when the list is loading', async () => {
    const { wrapper, input } = render('', { busy: true, placeholder: 'Name, email or owner ID' })
    expect(wrapper.find('[role="search"]').exists()).toBe(true)
    expect(input().attributes('aria-label')).toBe('Search owners')
    expect(input().attributes('placeholder')).toBe('Name, email or owner ID')
    expect(wrapper.find('[data-testid="list-search-busy"]').exists()).toBe(true)
    await wrapper.setProps({ busy: false })
    expect(wrapper.find('[data-testid="list-search-busy"]').exists()).toBe(false)
  })
})
