/** Logo and stamp files: what may be uploaded, checked by content, never by name. */

export const IMAGE_ACCEPT = 'image/png,image/jpeg,image/webp'
export const IMAGE_MAX_BYTES = 2 * 1024 * 1024

export type ImageName = 'logo' | 'stamp'
/** null: unchanged; '': remove the saved image; otherwise a new image as a data URL. */
export type ImageChange = string | null

export type ImageResult =
  | { dataUrl: string; error?: undefined }
  | { error: 'type' | 'size' | 'empty' | 'unreadable'; dataUrl?: undefined }

/** The first bytes of each accepted format. SVG is left out: it can carry scripts. */
function mimeOf(head: string): string | null {
  if (head.startsWith('\x89PNG\r\n\x1a\n')) return 'image/png'
  if (head.startsWith('\xff\xd8\xff')) return 'image/jpeg'
  if (head.startsWith('RIFF') && head.slice(8, 12) === 'WEBP') return 'image/webp'
  return null
}

export function readImage(file: File): Promise<ImageResult> {
  if (!file.size) return Promise.resolve({ error: 'empty' })
  if (file.size > IMAGE_MAX_BYTES) return Promise.resolve({ error: 'size' })
  return new Promise((resolve) => {
    const reader = new FileReader()
    reader.onerror = () => resolve({ error: 'unreadable' })
    reader.onload = () => {
      const base64 = String(reader.result).split(',')[1] ?? ''
      const mime = mimeOf(atob(base64.slice(0, 16)))
      resolve(mime ? { dataUrl: `data:${mime};base64,${base64}` } : { error: 'type' })
    }
    reader.readAsDataURL(file)
  })
}
