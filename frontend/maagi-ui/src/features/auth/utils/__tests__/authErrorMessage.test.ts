/**
 * Unit tests for mapAuthError utility
 */

import { describe, it, expect, vi } from 'vitest'
import { mapAuthError } from '../authErrorMessage'

// Minimal mock of the vue-i18n ComposerTranslation function.
// Each known i18n key returns the realistic French value to simulate a
// French-locale scenario — the important thing is that mapAuthError returns
// the t() result, not the original English backend message.
const mockT = vi.fn((key: string) => {
  const map: Record<string, string> = {
    'auth.invalidCredentials': 'E-mail ou mot de passe invalide',
    'auth.tenantSuspended': 'Votre organisation est suspendue',
    'auth.tenantInactive': 'Votre organisation est désactivée',
    'auth.portalNotAvailable': "L'accès pour votre type de compte n'est pas encore disponible",
    'auth.magicLink.errors.invalid': 'Lien magique invalide ou expiré',
    'auth.magicLink.errors.failed': 'Échec de l\'envoi du lien magique. Veuillez réessayer.',
    'auth.passkey.errors.failed': 'L\'authentification par clé d\'accès a échoué. Veuillez réessayer ou utiliser la connexion par mot de passe.',
  }
  return map[key] ?? key
}) as any

describe('mapAuthError', () => {
  // ── Code-based resolution (preferred path) ──

  it('maps response.data.code=invalid_credentials to auth.invalidCredentials', () => {
    const error = { response: { data: { code: 'invalid_credentials', message: 'Invalid email or password' } } }
    expect(mapAuthError(error, mockT)).toBe('E-mail ou mot de passe invalide')
  })

  it('maps response.data.code=tenant_suspended to auth.tenantSuspended', () => {
    const error = { response: { data: { code: 'tenant_suspended' } } }
    expect(mapAuthError(error, mockT)).toBe('Votre organisation est suspendue')
  })

  it('maps response.data.code=portal_not_available to auth.portalNotAvailable', () => {
    const error = { response: { data: { code: 'portal_not_available' } } }
    expect(mapAuthError(error, mockT)).toBe("L'accès pour votre type de compte n'est pas encore disponible")
  })

  it('maps response.data.code=tenant_inactive to auth.tenantInactive', () => {
    const error = { response: { data: { code: 'tenant_inactive' } } }
    expect(mapAuthError(error, mockT)).toBe('Votre organisation est désactivée')
  })

  it('falls back to top-level error.code when no response.data.code', () => {
    const error = { code: 'invalid_credentials', message: 'whatever' }
    expect(mapAuthError(error, mockT)).toBe('E-mail ou mot de passe invalide')
  })

  it('falls through unknown codes to message-pattern matching', () => {
    const error = { response: { data: { code: 'unknown_code', message: 'Invalid email or password' } } }
    expect(mapAuthError(error, mockT)).toBe('E-mail ou mot de passe invalide')
  })

  // ── Legacy message-pattern fallbacks (safety net for stale backends) ──

  it('maps "Invalid email or password" to auth.invalidCredentials when no code', () => {
    const error = new Error('Invalid email or password')
    expect(mapAuthError(error, mockT)).toBe('E-mail ou mot de passe invalide')
  })

  it('maps "Invalid credentials" (alternate form) to auth.invalidCredentials', () => {
    const error = new Error('invalid credentials')
    expect(mapAuthError(error, mockT)).toBe('E-mail ou mot de passe invalide')
  })

  it('maps "Invalid or expired magic link" to auth.magicLink.errors.invalid', () => {
    const error = new Error('Invalid or expired magic link')
    expect(mapAuthError(error, mockT)).toBe('Lien magique invalide ou expiré')
  })

  it('maps "Failed to send magic link" to auth.magicLink.errors.failed', () => {
    const error = new Error('Failed to send magic link')
    expect(mapAuthError(error, mockT)).toBe(
      'Échec de l\'envoi du lien magique. Veuillez réessayer.'
    )
  })

  it('is case-insensitive for known patterns', () => {
    const error = new Error('INVALID EMAIL OR PASSWORD')
    expect(mapAuthError(error, mockT)).toBe('E-mail ou mot de passe invalide')
  })

  // ── Edge cases ──

  it('passes through unknown backend messages as-is', () => {
    const error = new Error('Some unexpected server error')
    expect(mapAuthError(error, mockT)).toBe('Some unexpected server error')
  })

  it('returns null when error is null', () => {
    expect(mapAuthError(null, mockT)).toBeNull()
  })

  it('returns null when error is undefined', () => {
    expect(mapAuthError(undefined, mockT)).toBeNull()
  })

  it('returns null when error message is empty string', () => {
    expect(mapAuthError(new Error(''), mockT)).toBeNull()
  })
})
