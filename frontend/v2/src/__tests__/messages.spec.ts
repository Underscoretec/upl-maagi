import { describe, expect, it } from 'vitest'

import { i18n, SUPPORTED_LOCALES } from '../i18n'

/** Every leaf key, e.g. 'auth.login.title'. */
function keysOf(messages: object, prefix = ''): string[] {
  return Object.entries(messages).flatMap(([key, value]) =>
    typeof value === 'object' && value !== null
      ? keysOf(value, `${prefix}${key}.`)
      : [`${prefix}${key}`],
  )
}

describe('translation messages', () => {
  // vue-i18n syntax characters (@ $ | { }) in plain text break a page at render
  // time, e.g. an email placeholder must be written name{'@'}agency.com.
  it.each(SUPPORTED_LOCALES)('every %s message compiles', (locale) => {
    const { t, getLocaleMessage } = i18n.global
    const broken = keysOf(getLocaleMessage(locale)).filter((key) => {
      try {
        t(key, {}, { locale })
        return false
      } catch {
        return true
      }
    })
    expect(broken).toEqual([])
  })
})
