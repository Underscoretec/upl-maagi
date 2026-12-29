import { designSchema, type TemplateDesign } from './model'

/*
 * The design travels inside the template's HTML as a comment, so it opens
 * again in the designer: <!--maagi-design:v1:BASE64URL-->. URL-safe base64
 * without padding holds no braces, slashes or "=", so neither Handlebars nor
 * the backend's template security check (security_validator.go) reads
 * anything into it.
 */

const PREFIX = 'maagi-design:v1:'
const MARKER = /<!--maagi-design:v1:([A-Za-z0-9_-]+)-->/

function toBase64(text: string): string {
  const bytes = new TextEncoder().encode(text)
  let binary = ''
  for (const byte of bytes) binary += String.fromCharCode(byte)
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

function fromBase64(value: string): string {
  const standard = value.replace(/-/g, '+').replace(/_/g, '/')
  const binary = atob(standard + '='.repeat((4 - (standard.length % 4)) % 4))
  const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0))
  return new TextDecoder().decode(bytes)
}

export function designComment(design: TemplateDesign): string {
  return `<!--${PREFIX}${toBase64(JSON.stringify(design))}-->`
}

/** The design a template was made from, or null for a template written as code. */
export function readDesign(html: string): TemplateDesign | null {
  const match = MARKER.exec(html)
  if (!match?.[1]) return null
  try {
    const parsed = designSchema.safeParse(JSON.parse(fromBase64(match[1])))
    return parsed.success ? parsed.data : null
  } catch {
    return null
  }
}

/** The HTML without its design: what is left once the code is edited by hand. */
export function stripDesign(html: string): string {
  return html.replace(MARKER, '').replace(/^\s*\n/, '')
}
