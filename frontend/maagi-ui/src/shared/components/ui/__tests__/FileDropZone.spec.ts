import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import FileDropZone from '../FileDropZone.vue'
import en from '@/locales/enhanced/en/common.json'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { common: en } } })
const mk = (props: Record<string, unknown> = {}, attrs: Record<string, unknown> = {}) =>
  mount(FileDropZone, { props, attrs, global: { plugins: [i18n] } })
const file = (name: string, type = 'application/pdf', size = 10) => {
  const f = new File(['x'], name, { type })
  Object.defineProperty(f, 'size', { value: size })
  return f
}
const drop = (w: ReturnType<typeof mk>, files: File[]) =>
  w.find('[role=button]').trigger('drop', { dataTransfer: { files } })

describe('FileDropZone', () => {
  it('click on the zone opens the file input', async () => {
    const w = mk()
    const spy = vi.spyOn(w.find('input').element as HTMLInputElement, 'click')
    await w.find('[role=button]').trigger('click')
    expect(spy).toHaveBeenCalledTimes(1)
  })

  it('Enter and Space open the input', async () => {
    const w = mk()
    const spy = vi.spyOn(w.find('input').element as HTMLInputElement, 'click')
    await w.find('[role=button]').trigger('keydown', { key: 'Enter' })
    await w.find('[role=button]').trigger('keydown', { key: ' ' })
    expect(spy).toHaveBeenCalledTimes(2)
  })

  it('emits the dropped files', async () => {
    const w = mk({ multiple: true })
    const a = file('a.pdf'), b = file('b.pdf')
    await drop(w, [a, b])
    expect(w.emitted('files')![0][0]).toEqual([a, b])
  })

  it('keeps only one file when not multiple', async () => {
    const w = mk()
    const a = file('a.pdf')
    await drop(w, [a, file('b.pdf')])
    expect(w.emitted('files')![0][0]).toEqual([a])
  })

  it('rejects a wrong type with a message', async () => {
    const w = mk({ accept: '.pdf,image/*' })
    await drop(w, [file('x.exe', 'application/octet-stream')])
    expect(w.emitted('files')).toBeUndefined()
    expect(w.emitted('rejected')).toHaveLength(1)
    expect(w.get('[role=alert]').text()).toContain('x.exe')
  })

  it('accepts by extension and by mime wildcard', async () => {
    const w = mk({ accept: '.pdf,image/*', multiple: true })
    await drop(w, [file('a.PDF', ''), file('p.png', 'image/png')])
    expect(w.emitted('files')![0][0]).toHaveLength(2)
  })

  it('rejects a file over the size limit', async () => {
    const w = mk({ maxSizeMb: 1 })
    await drop(w, [file('big.pdf', 'application/pdf', 2 * 1024 * 1024)])
    expect(w.emitted('files')).toBeUndefined()
    expect(w.get('[role=alert]').text()).toContain('1 MB')
  })

  it('does nothing when disabled', async () => {
    const w = mk({ disabled: true })
    const spy = vi.spyOn(w.find('input').element as HTMLInputElement, 'click')
    await w.find('[role=button]').trigger('click')
    await drop(w, [file('a.pdf')])
    expect(spy).not.toHaveBeenCalled()
    expect(w.emitted('files')).toBeUndefined()
    expect(w.find('[role=button]').attributes('aria-disabled')).toBe('true')
  })

  it('emits from the input change and forwards test ids', async () => {
    const w = mk({ inputTestId: 'the-input', compact: true, fileName: 'chosen.pdf' }, { 'data-testid': 'zone' })
    expect(w.find('[data-testid=zone]').exists()).toBe(true)
    expect(w.text()).toContain('chosen.pdf')
    const input = w.get('[data-testid=the-input]')
    Object.defineProperty(input.element, 'files', { value: [file('a.pdf')], configurable: true })
    await input.trigger('change')
    expect(w.emitted('files')).toHaveLength(1)
  })
})
