/**
 * How an owner is named and pictured everywhere (list, quick view, page header, pickers).
 *
 * - Display name: the curated display name when set; otherwise the full legal name (a company's name,
 *   or "first last"), prefix and legal form included ("AYANTS DROIT Serifou").
 * - Initials: from the display name, without a recognised leading prefix ("AYANTS DROIT Serifou" -> SE;
 *   the prefixes come from the country pack, party_name_prefixes, and say nothing about the owner's
 *   category), skipping legal forms and small linking words. One meaningful
 *   word gives its first two letters, several give the first letters of the first two; none gives null
 *   (the caller shows a type icon).
 * - Colour: a stable pastel pair derived from the owner id.
 */

export interface OwnerNameInput {
  id?: string | null
  display_name?: string | null
  displayName?: string | null
  company_name?: string | null
  companyName?: string | null
  first_name?: string | null
  firstName?: string | null
  last_name?: string | null
  lastName?: string | null
}

/** Lower-cased, accent-free, hyphen/spacing-normalised form used only for matching. */
export function foldForMatch(text: string): string {
  return (text ?? '')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[.'’]/g, '')
    .replace(/[\s-]+/g, ' ')
    .trim()
}

function splitWords(text: string): string[] {
  return (text ?? '').split(/\s+/).filter(Boolean)
}

/** The folded phrases (longest first) a name may start with. */
function foldedPhrases(phrases: ReadonlyArray<string>): string[] {
  const seen = new Set<string>()
  for (const p of phrases) {
    const f = foldForMatch(p)
    if (f) seen.add(f)
  }
  return [...seen].sort((a, b) => b.length - a.length)
}

/**
 * Number of leading words of `words` that form one of `phrases` (whole words only), 0 when none.
 * A hyphenated word counts as one word and matches its spaced spelling.
 */
function leadingMatch(words: string[], phrases: string[]): number {
  for (let k = Math.min(words.length, 6); k >= 1; k--) {
    const folded = foldForMatch(words.slice(0, k).join(' '))
    if (phrases.includes(folded)) return k
  }
  return 0
}

/** The owner's legal name: a company's name, else "first last". */
export function legalNameOf(o: OwnerNameInput | null | undefined): string {
  if (!o) return ''
  const company = (o.company_name ?? o.companyName ?? '').trim()
  if (company) return company
  return [o.first_name ?? o.firstName, o.last_name ?? o.lastName].filter(Boolean).join(' ').trim()
}

/** The name without a recognised leading prefix, or null when it has none (or nothing is left). */
export function stripLeadingPrefix(name: string, prefixes: ReadonlyArray<string>): string | null {
  const words = splitWords(name)
  const k = leadingMatch(words, foldedPhrases(prefixes))
  if (k === 0 || k >= words.length) return null
  return words.slice(k).join(' ')
}

/** The name shown for an owner: the curated display name, else the full legal name. */
export function ownerDisplayName(o: OwnerNameInput | null | undefined): string {
  if (!o) return ''
  const curated = (o.display_name ?? o.displayName ?? '').trim()
  return curated || legalNameOf(o)
}

/** The name initials are taken from: the shown name without a recognised leading prefix. */
export function initialsSource(o: OwnerNameInput | null | undefined, prefixes: ReadonlyArray<string> = []): string {
  const name = ownerDisplayName(o)
  return stripLeadingPrefix(name, prefixes) ?? name
}

// Small linking words that never make an initial ("Commune de Bassam" -> CB).
const LINKING_WORDS = new Set(['de', 'du', 'des', 'la', 'le', 'les', 'et', 'and', 'of', 'the', 'd', 'l', '&'])

const firstLetter = (word: string): string => Array.from(word).find((c) => /\p{L}/u.test(c)) ?? ''

function lettersOf(word: string): string[] {
  return Array.from(word).filter((c) => /\p{L}/u.test(c))
}

/** Initials of a display name, or null when no meaningful letters remain. */
export function ownerInitials(displayName: string, legalForms: ReadonlyArray<string> = []): string | null {
  const words = splitWords(displayName)
  const forms = foldedPhrases(legalForms)
  const meaningful: string[] = []
  for (let i = 0; i < words.length; ) {
    const k = leadingMatch(words.slice(i), forms)
    if (k > 0) {
      i += k
      continue
    }
    const w = words[i]
    i++
    if (LINKING_WORDS.has(foldForMatch(w)) || !firstLetter(w)) continue
    meaningful.push(w)
  }
  if (meaningful.length === 0) return null
  const letters =
    meaningful.length === 1
      ? lettersOf(meaningful[0]).slice(0, 2)
      : [firstLetter(meaningful[0]), firstLetter(meaningful[1])]
  return letters.join('').toLocaleUpperCase()
}

export interface AvatarColors {
  background: string
  color: string
}

// Pastel background + readable text pairs (green, blue, violet, amber, teal, rose, sky, orange).
const AVATAR_PALETTE: ReadonlyArray<AvatarColors> = [
  { background: '#DCFCE7', color: '#166534' },
  { background: '#DBEAFE', color: '#1D4ED8' },
  { background: '#EDE9FE', color: '#6D28D9' },
  { background: '#FEF3C7', color: '#92400E' },
  { background: '#CCFBF1', color: '#115E59' },
  { background: '#FFE4E6', color: '#9F1239' },
  { background: '#E0F2FE', color: '#075985' },
  { background: '#FFEDD5', color: '#9A3412' },
]

/** FNV-1a hash of the id. */
export function hashId(id: string): number {
  let h = 0x811c9dc5
  for (let i = 0; i < id.length; i++) {
    h ^= id.charCodeAt(i)
    h = Math.imul(h, 0x01000193)
  }
  return h >>> 0
}

/** The owner's avatar colours, the same everywhere for the same id. */
export function ownerAvatarColors(id: string | null | undefined): AvatarColors {
  return AVATAR_PALETTE[hashId(id ?? '') % AVATAR_PALETTE.length]
}

export const AVATAR_PALETTE_SIZE = AVATAR_PALETTE.length
