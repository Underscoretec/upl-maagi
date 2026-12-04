import type { Router } from 'vue-router'

/**
 * A ?redirect= value is user-controlled: only follow it if it is an internal
 * path to a real page (docs/DEVELOPMENT_GUIDE.md §11). Returns the path to go
 * to, or null to fall back to the user's home.
 */
export function safeRedirect(router: Router, raw: unknown): string | null {
  if (typeof raw !== 'string') return null
  // Internal paths only: "/x", never "//evil.com", "/\evil.com" or "https://…".
  if (!raw.startsWith('/') || raw.startsWith('//') || raw.includes('\\')) return null

  const target = router.resolve(raw)
  if (target.matched.length === 0 || target.name === 'not-found' || target.meta.guestOnly) {
    return null
  }
  return target.fullPath
}
