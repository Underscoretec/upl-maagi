import { afterEach, describe, expect, it } from 'vitest'
import { defineComponent, nextTick } from 'vue'
import { mount } from '@vue/test-utils'

import { THEME_STORAGE_KEY, useTheme } from '../composables/useTheme'

function mountTheme() {
  let theme!: ReturnType<typeof useTheme>
  mount(
    defineComponent({
      setup() {
        theme = useTheme()
        return () => null
      },
    }),
  )
  return theme
}

afterEach(() => {
  localStorage.clear()
  document.documentElement.className = ''
})

describe('useTheme', () => {
  it('follows the system by default', () => {
    expect(mountTheme().preference.value).toBe('auto')
  })

  it('applies and saves an explicit choice', async () => {
    const theme = mountTheme()

    theme.preference.value = 'dark'
    await nextTick()
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')

    theme.preference.value = 'light'
    await nextTick()
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })
})
