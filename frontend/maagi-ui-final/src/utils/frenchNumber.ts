/**
 * Parse a French amount-in-words string (the kind written on cheques) into an
 * integer. Used by the cheque OCR cross-check that flags forgery attempts when
 * the numeric and word amounts diverge.
 *
 * Scope: matches the way amounts are written on West-African / European
 * cheques. Handles the common forms agencies actually see:
 *
 *   "cent cinquante mille"               → 150000
 *   "deux cent mille"                    → 200000
 *   "quatre-vingt-dix mille"             → 90000
 *   "soixante-quinze mille cinq cents"   → 75500
 *   "trois millions deux cent mille"     → 3200000
 *
 * Returns `null` when the input can't be confidently parsed (mixed text,
 * unknown tokens). Callers should treat null as "can't cross-check" — not as a
 * mismatch. The point of this parser is to avoid false positives, not to be
 * exhaustive.
 *
 * Intentionally NOT handled:
 *   - Decimals / cents (cheques in XOF have no fractional units).
 *   - Belgian "septante / octante / nonante" — Côte d'Ivoire uses standard French.
 *   - "et" elision rules (we accept both "vingt et un" and "vingt-et-un").
 */

const UNITS: Record<string, number> = {
  zero: 0, zéro: 0,
  un: 1, une: 1,
  deux: 2,
  trois: 3,
  quatre: 4,
  cinq: 5,
  six: 6,
  sept: 7,
  huit: 8,
  neuf: 9,
  dix: 10,
  onze: 11,
  douze: 12,
  treize: 13,
  quatorze: 14,
  quinze: 15,
  seize: 16,
}

const TENS: Record<string, number> = {
  vingt: 20,
  trente: 30,
  quarante: 40,
  cinquante: 50,
  soixante: 60,
  // 70, 80, 90 are composites in standard French ("soixante-dix",
  // "quatre-vingt", "quatre-vingt-dix"). We resolve those in the tokenizer.
}

/**
 * Normalise the input: strip accents (case-insensitive matching), collapse
 * whitespace + hyphens to single spaces, drop "et" connector words.
 */
function normalise(text: string): string {
  return text
    .toLowerCase()
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '') // strip combining marks
    .replace(/[-/]/g, ' ')
    .replace(/\bet\b/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

/**
 * Parse a single chunk (the part before "mille" / "million" etc.) into a
 * number 0–999. Returns null when an unknown token is hit.
 */
function parseChunk(tokens: string[]): number | null {
  if (tokens.length === 0) return 0
  let total = 0
  let i = 0

  // "cent" / "X cents" handling — "deux cent" = 200, "cinq cents" = 500
  // Find the "cent(s)" token if present.
  const centsIdx = tokens.findIndex((t) => t === 'cent' || t === 'cents')
  if (centsIdx >= 0) {
    const multTokens = tokens.slice(0, centsIdx)
    const mult = multTokens.length === 0 ? 1 : (UNITS[multTokens[0] ?? ''] ?? null)
    if (mult === null) return null
    total += mult * 100
    i = centsIdx + 1
  }

  // Remainder: tens + units
  while (i < tokens.length) {
    const tok = tokens[i] ?? ''
    // Composite forms first
    if (tok === 'soixante' && tokens[i + 1] === 'dix') {
      total += 70
      i += 2
      // Tail: 11..19 ("soixante-dix-sept" = 77)
      const tail = tokens[i] ?? ''
      const tailVal = UNITS[tail]
      if (tailVal !== undefined && tailVal >= 1 && tailVal <= 9) {
        total += tailVal
        i += 1
      } else if (tail === 'sept' || tail === 'huit' || tail === 'neuf') {
        // Already covered by UNITS, but guard.
      }
      continue
    }
    if (tok === 'quatre' && (tokens[i + 1] === 'vingt' || tokens[i + 1] === 'vingts')) {
      total += 80
      i += 2
      if (tokens[i] === 'dix') {
        total += 10
        i += 1
        const tail = tokens[i] ?? ''
        const tailVal = UNITS[tail]
        if (tailVal !== undefined && tailVal >= 1 && tailVal <= 9) {
          total += tailVal
          i += 1
        }
      } else {
        // "quatre-vingt-un" .. "quatre-vingt-neuf"
        const unit = UNITS[tokens[i] ?? '']
        if (unit !== undefined && unit >= 1 && unit <= 9) {
          total += unit
          i += 1
        }
      }
      continue
    }
    if (TENS[tok] !== undefined) {
      total += TENS[tok] ?? 0
      i += 1
      const next = tokens[i] ?? ''
      const nextVal = UNITS[next]
      if (nextVal !== undefined && nextVal >= 1 && nextVal <= 9) {
        total += nextVal
        i += 1
      }
      // "vingt et un" — "et" was stripped during normalise, so "vingt un" lands here
      continue
    }
    if (UNITS[tok] !== undefined) {
      total += UNITS[tok] ?? 0
      i += 1
      continue
    }
    // Unknown token — bail out so the caller treats this as unparseable.
    return null
  }

  return total
}

/**
 * Parse a full French amount-in-words string. Splits on the scale words
 * "mille", "million(s)", "milliard(s)" and applies each chunk.
 */
export function parseFrenchAmount(text: string | undefined | null): number | null {
  if (!text) return null
  const tokens = normalise(text).split(' ').filter(Boolean)
  if (tokens.length === 0) return null

  // Split into [billions chunk, millions chunk, thousands chunk, units chunk]
  // by walking right to left for scale words.
  const SCALES: Array<{ word: string[]; value: number }> = [
    { word: ['milliard', 'milliards'], value: 1_000_000_000 },
    { word: ['million', 'millions'], value: 1_000_000 },
    { word: ['mille', 'milles'], value: 1_000 },
  ]

  let total = 0
  let cursor = tokens

  for (const scale of SCALES) {
    const idx = cursor.findIndex((t) => scale.word.includes(t))
    if (idx === -1) continue
    const left = cursor.slice(0, idx)
    const chunkValue = left.length === 0 ? 1 : parseChunk(left)
    if (chunkValue === null) return null
    total += chunkValue * scale.value
    cursor = cursor.slice(idx + 1)
  }

  // Whatever's left is the units chunk (< 1000)
  const tail = parseChunk(cursor)
  if (tail === null) return null
  total += tail
  return total
}
