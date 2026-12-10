/**
 * apiErrorMessage util tests.
 *
 * Covers both error shapes the FE sees:
 *   - Raw axios: { response: { data: { code, message } } }
 *   - MAAGIApiError (apiClient's transformApiError wrapper): { code, message }
 *
 * Regression for: backend returned PROPERTY_NO_RENTAL_ENGAGEMENT with a French
 * translation registered, but the toast showed the English backend message
 * because the util only inspected the raw-axios shape and the apiClient was
 * already wrapping into MAAGIApiError.
 */
import { describe, it, expect } from 'vitest'
import { apiErrorMessage } from '../apiErrorMessage'

// Stub t() that returns the translation when registered, else returns the key
// (matching vue-i18n's missing-key fallback behaviour).
const makeT = (translations: Record<string, string>) =>
  (key: string) => translations[key] ?? key

describe('apiErrorMessage', () => {
  describe('MAAGIApiError shape (post-transformApiError)', () => {
    it('returns translated message when code has a registered i18n key', () => {
      const err = {
        name: 'MAAGIApiError',
        message: 'Selected property has no active rental engagement; lease cannot be created',
        code: 'PROPERTY_NO_RENTAL_ENGAGEMENT',
        status: 409,
      }
      const t = makeT({
        'errors.api.property_no_rental_engagement': 'Le bien sélectionné n\'a aucun engagement de location actif.',
      })

      expect(apiErrorMessage(err, t, 'fallback.key')).toBe(
        'Le bien sélectionné n\'a aucun engagement de location actif.',
      )
    })

    it('falls back to the caller translation, never the backend message, when the code has no i18n entry', () => {
      const err = {
        name: 'MAAGIApiError',
        message: 'Custom backend message that has no translation yet',
        code: 'BRAND_NEW_CODE_NOT_YET_TRANSLATED',
        status: 422,
      }
      const t = makeT({ 'fallback.key': 'Something went wrong' })

      expect(apiErrorMessage(err, t, 'fallback.key')).toBe('Something went wrong')
    })

    it('falls back to the caller translation when MAAGIApiError carries no code at all', () => {
      // Legacy endpoint using SendErrorResponse (not …WithCode) — no code set.
      const err = {
        name: 'MAAGIApiError',
        message: 'Legacy untyped error',
        status: 500,
      }
      const t = makeT({ 'fallback.key': 'Something went wrong' })

      expect(apiErrorMessage(err, t, 'fallback.key')).toBe('Something went wrong')
    })
  })

  describe('Raw axios shape (pre-transformApiError)', () => {
    it('returns translated message when response.data.code has a registered i18n key', () => {
      const err = {
        response: {
          data: {
            code: 'PROPERTY_NO_RENTAL_ENGAGEMENT',
            message: 'Selected property has no active rental engagement',
          },
        },
      }
      const t = makeT({
        'errors.api.property_no_rental_engagement': 'Le bien sélectionné n\'a aucun engagement de location actif.',
      })

      expect(apiErrorMessage(err, t, 'fallback.key')).toBe(
        'Le bien sélectionné n\'a aucun engagement de location actif.',
      )
    })

    it('never shows backend response.data.message when the code is missing', () => {
      const err = {
        response: {
          data: {
            message: 'No code, just a message',
          },
        },
      }
      const t = makeT({ 'fallback.key': 'Something went wrong' })
      expect(apiErrorMessage(err, t, 'fallback.key')).toBe('Something went wrong')
    })
  })

  describe('Transport-level / unknown errors', () => {
    it('never shows a transport message such as "Network Error"', () => {
      const err = { message: 'Network Error' }
      const t = makeT({ 'fallback.key': 'Something went wrong' })
      expect(apiErrorMessage(err, t, 'fallback.key')).toBe('Something went wrong')
    })

    it('returns the fallback key translation when nothing else is available', () => {
      const t = makeT({ 'fallback.key': 'Something went wrong' })
      expect(apiErrorMessage({}, t, 'fallback.key')).toBe('Something went wrong')
    })

    it('returns the literal fallback key when even that has no translation', () => {
      const t = makeT({})
      expect(apiErrorMessage({}, t, 'fallback.key')).toBe('fallback.key')
    })
  })
})
