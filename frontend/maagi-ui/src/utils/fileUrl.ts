/**
 * Build a browser-accessible URL for API-served files.
 *
 * <img> / <video> tags cannot send Authorization headers, so for inline
 * file endpoints (e.g. /api/v1/files/{id}/inline) we append the current
 * JWT token as a query parameter.
 *
 * IMPORTANT: Call this at **render time** (in computed / template), NOT at
 * data-transform time, so the token is always fresh.
 */
export function buildAuthenticatedFileUrl(url: string | undefined): string {
  if (!url) return ''

  // Only append token for API inline file endpoints
  if (url.includes('/files/') && url.includes('/inline')) {
    const token =
      localStorage.getItem('maagi_access_token') ||
      localStorage.getItem('token') ||
      ''
    if (token) {
      const separator = url.includes('?') ? '&' : '?'
      return `${url}${separator}token=${encodeURIComponent(token)}`
    }
  }

  return url
}
