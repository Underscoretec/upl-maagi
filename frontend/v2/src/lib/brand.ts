/**
 * Agency brand colour (docs/DEVELOPMENT_GUIDE.md §5).
 *
 * An agency picks one colour. From it we derive `--primary`,
 * `--primary-foreground` and `--primary-accent` (the brand as text and
 * outlines) for light and dark mode; every other brand-coloured
 * token (ring, sidebar active item, tints) is defined from `--primary` in
 * main.css, so it follows. Status colours never take the brand colour.
 *
 * Readability rules:
 * - The primary colour stands out from the page: at least 3:1 contrast in
 *   light mode (WCAG non-text contrast; too light a colour is darkened) and
 *   4.5:1 in dark mode, where dark brand colours look muddy (it is lightened).
 * - The accent is read as text on the page: at least 4.5:1 in both modes.
 * - Text on primary is white or near-black, whichever reads better.
 */

/** MAAGI's own colour (the mockup's teal), used when an agency has none. */
export const DEFAULT_BRAND = '#2f6b5e'

/** localStorage key of the last applied palette, read by index.html before first paint. */
export const BRAND_STORAGE_KEY = 'maagi.brand'
const STYLE_ID = 'maagi-brand'

type Rgb = readonly [number, number, number]

interface BrandColors {
  primary: string
  primaryForeground: string
  primaryAccent: string
}

export interface BrandPalette {
  light: BrandColors
  dark: BrandColors
}

// The page colours the primary must stand out from (see main.css).
export const LIGHT_PAGE: Rgb = [255, 255, 255]
export const DARK_PAGE: Rgb = [23, 23, 23]
const WHITE: Rgb = [255, 255, 255]
const NEAR_BLACK: Rgb = [23, 23, 23]

const HEX = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i

/** Parse #rgb or #rrggbb; anything else (names, rgb(), garbage) is null. */
export function parseHex(value: unknown): Rgb | null {
  if (typeof value !== 'string') return null
  const match = HEX.exec(value.trim())
  if (!match?.[1]) return null
  const hex = match[1].length === 3 ? [...match[1]].map((c) => c + c).join('') : match[1]
  return [0, 2, 4].map((i) => parseInt(hex.slice(i, i + 2), 16)) as unknown as Rgb
}

export function toHex(rgb: Rgb): string {
  return `#${rgb.map((c) => Math.round(c).toString(16).padStart(2, '0')).join('')}`
}

function luminance([r, g, b]: Rgb): number {
  const channel = (c: number) => {
    const s = c / 255
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  }
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b)
}

export function contrast(a: Rgb, b: Rgb): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number]
  return (hi + 0.05) / (lo + 0.05)
}

function mix(from: Rgb, to: Rgb, amount: number): Rgb {
  return from.map((c, i) => c + (to[i]! - c) * amount) as unknown as Rgb
}

/** Move the colour toward `target` in small steps until it stands out from `page`. */
function ensureContrast(color: Rgb, page: Rgb, target: Rgb, min: number): Rgb {
  let result = color
  for (let step = 1; step <= 20 && contrast(result, page) < min; step++) {
    result = mix(color, target, step * 0.05)
  }
  return result
}

export function foregroundFor(background: Rgb): string {
  return toHex(contrast(background, WHITE) >= contrast(background, NEAR_BLACK) ? WHITE : NEAR_BLACK)
}

/** The palette for a brand colour, or null if it is not a valid hex colour. */
export function brandPalette(hex: unknown): BrandPalette | null {
  const rgb = parseHex(hex)
  if (!rgb) return null
  const light = ensureContrast(rgb, LIGHT_PAGE, [0, 0, 0], 3)
  const lightAccent = ensureContrast(rgb, LIGHT_PAGE, [0, 0, 0], 4.5)
  const dark = ensureContrast(rgb, DARK_PAGE, [255, 255, 255], 4.5)
  return {
    light: {
      primary: toHex(light),
      primaryForeground: foregroundFor(light),
      primaryAccent: toHex(lightAccent),
    },
    // Already at 4.5:1, so the dark primary is readable as text too.
    dark: {
      primary: toHex(dark),
      primaryForeground: foregroundFor(dark),
      primaryAccent: toHex(dark),
    },
  }
}

function css(p: BrandPalette): string {
  const vars = (v: BrandColors) =>
    `--primary:${v.primary};--primary-foreground:${v.primaryForeground};--primary-accent:${v.primaryAccent};`
  // html:root / html.dark outrank main.css's :root / .dark wherever this style
  // sits in the page (Vite may add its stylesheet after it).
  return `html:root{${vars(p.light)}}html.dark{${vars(p.dark)}}`
}

function paint(palette: BrandPalette): void {
  let style = document.getElementById(STYLE_ID)
  if (!style) {
    style = document.createElement('style')
    style.id = STYLE_ID
    document.head.append(style)
  }
  // textContent, never innerHTML: the values are validated hex colours anyway.
  style.textContent = css(palette)
}

/**
 * Apply an agency's colour, or go back to MAAGI's default and forget the
 * cached one with null (sign-out). The palette is cached so the next visit
 * paints in the right colour at once.
 */
export function applyBrand(hex: string | null | undefined): void {
  const palette = hex ? brandPalette(hex) : null
  if (!palette) {
    hideBrand()
    try {
      localStorage.removeItem(BRAND_STORAGE_KEY)
    } catch {
      // Storage unavailable: nothing cached.
    }
    return
  }
  paint(palette)
  try {
    localStorage.setItem(BRAND_STORAGE_KEY, JSON.stringify(palette))
  } catch {
    // Storage unavailable: the colour applies for this visit only.
  }
}

/** Show MAAGI's colour but keep the agency's cached for a return to the workspace. */
export function hideBrand(): void {
  document.getElementById(STYLE_ID)?.remove()
}

/** Paint the cached agency colour, if any, while the current one is fetched. */
export function showCachedBrand(): void {
  try {
    const cached: unknown = JSON.parse(localStorage.getItem(BRAND_STORAGE_KEY) ?? 'null')
    const valid = (v: unknown): v is BrandColors => {
      const hex = /^#[0-9a-f]{6}$/i
      const o = v as Partial<BrandColors> | null
      return (
        !!o &&
        hex.test(String(o.primary)) &&
        hex.test(String(o.primaryForeground)) &&
        hex.test(String(o.primaryAccent))
      )
    }
    const p = cached as Partial<BrandPalette> | null
    if (p && valid(p.light) && valid(p.dark)) paint({ light: p.light, dark: p.dark })
  } catch {
    // Unreadable cache: keep the current colour.
  }
}
