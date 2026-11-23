import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import JsonFieldEditor from '../JsonFieldEditor.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: {
    en: {
      admin: { config: { formatJson: 'Format', jsonValid: 'Valid JSON', jsonInvalid: 'Invalid JSON' } },
    },
  },
})

function mountEditor(modelValue: string) {
  return mount(JsonFieldEditor, {
    props: { modelValue, 'onUpdate:modelValue': () => {} },
    global: { plugins: [i18n] },
  })
}

describe('JsonFieldEditor', () => {
  it('reports validity: valid for parseable JSON, invalid otherwise', async () => {
    const valid = mountEditor('{"a":1}')
    expect(valid.emitted('validity')?.at(-1)).toEqual([true])
    expect(valid.find('[data-testid="json-validity"]').text()).toContain('Valid JSON')

    const invalid = mountEditor('{bad')
    expect(invalid.emitted('validity')?.at(-1)).toEqual([false])
    expect(invalid.find('[data-testid="json-validity"]').text()).toContain('Invalid JSON')
  })

  it('disables Format while invalid and emits pretty-printed JSON when clicked', async () => {
    const w = mountEditor('{"a":1,"b":[2,3]}')
    const btn = w.find('[data-testid="json-format"]')
    expect(btn.attributes('disabled')).toBeUndefined()
    await btn.trigger('click')
    const emitted = w.emitted('update:modelValue')?.at(-1)?.[0] as string
    expect(emitted).toBe('{\n  "a": 1,\n  "b": [\n    2,\n    3\n  ]\n}')
  })

  it('Format is disabled when the JSON is invalid', () => {
    const w = mountEditor('{bad')
    expect(w.find('[data-testid="json-format"]').attributes('disabled')).toBeDefined()
  })

  it('an empty value is treated as not-yet-valid and hides the validity badge', () => {
    const w = mountEditor('   ')
    expect(w.emitted('validity')?.at(-1)).toEqual([false])
    expect(w.find('[data-testid="json-validity"]').exists()).toBe(false)
  })
})
