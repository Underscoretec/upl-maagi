/**
 * Translation health-check suite.
 *
 * Catches the four classes of i18n drift we keep hitting in production:
 *
 *   1. PARITY — a key exists in one locale but not the other.
 *   2. USAGE  — code calls `t('foo.bar')` but the key is missing from both
 *               locales (renders the raw key, or the fallback prose, in prod).
 *   3. DRIFT  — FR slot still holds the English value (copy-paste mistake).
 *   4. PLACEHOLDERS — `{{var}}` placeholders differ between locales (silent
 *      rendering bug, e.g. EN has `{{count}}` but FR has `{{nombre}}`).
 *
 * This file is run by `npm run test:unit`. Failures are loud and list every
 * offending key so the fix is mechanical — open the JSON, add the missing
 * translation, re-run.
 */
import { describe, it, expect } from 'vitest'
import fs from 'node:fs'
import path from 'node:path'
import en from '@/i18n/locales/en.json'
import fr from '@/i18n/locales/fr.json'

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

type LocaleNode = string | { [k: string]: LocaleNode }

/** Recursively flatten a locale JSON to ['a.b.c', 'a.b.d', ...]. */
function flatKeys(obj: LocaleNode, prefix = ''): string[] {
  if (typeof obj === 'string') return [prefix]
  const out: string[] = []
  for (const [k, v] of Object.entries(obj as Record<string, LocaleNode>)) {
    const next = prefix ? `${prefix}.${k}` : k
    out.push(...flatKeys(v, next))
  }
  return out
}

function getPath(obj: LocaleNode, dotted: string): string | undefined {
  const parts = dotted.split('.')
  let cur: LocaleNode | undefined = obj
  for (const p of parts) {
    if (cur === undefined || typeof cur === 'string') return undefined
    cur = (cur as Record<string, LocaleNode>)[p]
  }
  return typeof cur === 'string' ? cur : undefined
}

const SRC = path.resolve(__dirname, '../../')

/**
 * Walk the src/ tree and pull every static i18n key referenced by a
 * `t('...')` / `t("...")` call. Dynamic keys (`t(\`prefix.${var}\`)`) are
 * skipped intentionally — covering them would require a runtime trace.
 */
function collectUsedKeys(): Set<string> {
  const keys = new Set<string>()
  const EXTS = new Set(['.ts', '.tsx', '.vue', '.js'])
  // Match  t('foo.bar')  and  t("foo.bar")  — single or double quotes.
  const T_CALL = /\bt\(\s*(['"])([a-zA-Z0-9_.]+?)\1/g
  const IGNORE = /(node_modules|__tests__|dist|\.git)/

  function walk(dir: string) {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, ent.name)
      if (IGNORE.test(full)) continue
      if (ent.isDirectory()) { walk(full); continue }
      const ext = path.extname(ent.name)
      if (!EXTS.has(ext)) continue
      let src = fs.readFileSync(full, 'utf8')
      // Strip comments before scanning so doc-comments inside Vue/TS files
      // (which show `t('page.title')` as USAGE EXAMPLES) don't get counted
      // as real callsites. Order matters: block comments first, then line
      // comments, then HTML/Vue template comments.
      src = src.replace(/\/\*[\s\S]*?\*\//g, '')
      src = src.replace(/(^|[^:])\/\/.*$/gm, '$1')
      src = src.replace(/<!--[\s\S]*?-->/g, '')
      let m: RegExpExecArray | null
      while ((m = T_CALL.exec(src))) {
        const k = m[2]
        // Filter out obvious false positives:
        //  - single-word identifiers (no dots) — i18n keys we register all
        //    use dotted namespaces.
        //  - trailing-dot keys, which are the static prefix of a template-
        //    literal lookup like t(`engagements.status.${row.status}`). Those
        //    are dynamic and the JSON only holds the suffixed leaves.
        if (!k.includes('.')) continue
        if (k.endsWith('.')) continue
        keys.add(k)
      }
    }
  }
  walk(SRC)
  return keys
}

const EN = en as unknown as LocaleNode
const FR = fr as unknown as LocaleNode

const EN_KEYS = flatKeys(EN)
const FR_KEYS = flatKeys(FR)

// ─────────────────────────────────────────────────────────────────────────────
// 1. PARITY
// ─────────────────────────────────────────────────────────────────────────────

describe('i18n: parity', () => {
  it('every EN key exists in FR', () => {
    const missing = EN_KEYS.filter((k) => getPath(FR, k) === undefined)
    expect(missing, `Missing in fr.json:\n  ${missing.slice(0, 50).join('\n  ')}`).toEqual([])
  })

  it('every FR key exists in EN', () => {
    const missing = FR_KEYS.filter((k) => getPath(EN, k) === undefined)
    expect(missing, `Missing in en.json:\n  ${missing.slice(0, 50).join('\n  ')}`).toEqual([])
  })
})

// ─────────────────────────────────────────────────────────────────────────────
// 2. USAGE — every static t() call resolves to a real key
// ─────────────────────────────────────────────────────────────────────────────

describe('i18n: usage', () => {
  const used = collectUsedKeys()

  it('every static t() call has an EN translation', () => {
    const missing: string[] = []
    for (const k of used) {
      if (getPath(EN, k) === undefined) missing.push(k)
    }
    expect(missing, `Used in code but missing from en.json:\n  ${missing.slice(0, 50).join('\n  ')}`).toEqual([])
  })

  it('every static t() call has an FR translation', () => {
    const missing: string[] = []
    for (const k of used) {
      if (getPath(FR, k) === undefined) missing.push(k)
    }
    expect(missing, `Used in code but missing from fr.json:\n  ${missing.slice(0, 50).join('\n  ')}`).toEqual([])
  })
})

// ─────────────────────────────────────────────────────────────────────────────
// 3. DRIFT — FR value should not be a verbatim copy of EN value
// ─────────────────────────────────────────────────────────────────────────────

/**
 * Allowlist of strings that legitimately read the same in EN and FR. Brand
 * names, codes, abbreviations, single tokens, emojis, etc. Extend this list
 * as you find real cross-locale identities — keep it short so the test stays
 * a reliable signal.
 */
const EN_FR_IDENTICAL_ALLOWLIST = new Set<string>([
  // Brand names / product names
  'Wave', 'Orange Money', 'MTN Money', 'MTN Mobile Money', 'Moov Money', 'Djamo',
  'MAAGI', 'Mobile Money',
  // Codes / abbreviations / units
  'PDF', 'CSV', 'XOF', 'XAF', 'EUR', 'USD', 'CFA', 'FCFA', 'KPI', 'OCR',
  'ID', 'URL', 'API', 'UUID', 'SMS', 'IBAN', 'BIC', 'RIB', 'TVA', 'SIRET',
  // Single-letter / numeric / symbols
  '—', '-', '·', '/', '+', '%', 'Q1', 'Q2', 'Q3', 'Q4',
  // Names of standardized things that don't translate
  'Visa', 'Mastercard', 'Stripe', 'WhatsApp', 'Telegram',
  // Proper nouns / sample data that read the same in EN and FR
  "Abidjan, Côte d'Ivoire",
  // French template/document names referenced verbatim in EN docs
  'Relevé de compte',
])

/** Allowlist by key suffix — for cases where the localized term is a proper
 *  noun matching the slug exactly. Currently empty; extend as needed. */
const KEY_SUFFIX_ALLOWLIST: string[] = []

/** Some EN strings are short labels (1–2 words) whose French value happens
 *  to be identical (e.g. "Format", "Action"). To avoid maintaining a giant
 *  allowlist, we only enforce FR ≠ EN for strings with 3+ words OR strings
 *  containing letters that would normally need a French equivalent. */
function shouldEnforceDifference(en: string): boolean {
  // Allow numbers / symbols / single tokens through.
  if (!/[a-zA-Z]/.test(en)) return false
  if (en.length < 3) return false
  // Allowlist hit?
  if (EN_FR_IDENTICAL_ALLOWLIST.has(en)) return false
  if (KEY_SUFFIX_ALLOWLIST.some((k) => en.endsWith(k))) return false
  // Templates that are mostly placeholders + punctuation ("Proforma — {{name}}",
  // "{{bank_name}} — {{account_number}}") are language-neutral — strip the
  // placeholders and check what's left.
  const stripped = en.replace(/\{\{[^}]+\}\}/g, '').trim()
  if (!stripped) return false
  // Phone-number-like placeholders ("+225 XX XX XX XX") are also language-
  // neutral — they read identically in both locales by design.
  if (/^[\+0-9\sX().-]+$/.test(stripped)) return false
  // Technical labels with slashes / commas / colons but few real words
  // ("SWIFT / BIC", "NIF / SIRET / ...", "PDF, JPG, PNG").
  if (/^[A-Z0-9\s.,/:;\-()…]+$/.test(stripped) && stripped.split(/\s+/).filter(Boolean).length <= 5) return false
  // Strings of 3+ real words almost always differ between EN and FR.
  // Strings of 1–2 words may legitimately match — skip them.
  const realWords = stripped.split(/\s+/).filter((w) => /[a-zA-Z]/.test(w))
  return realWords.length >= 3
}

describe('i18n: drift', () => {
  it('FR values are not verbatim copies of EN values (≥3-word strings)', () => {
    const dupes: { key: string; val: string }[] = []
    for (const k of EN_KEYS) {
      const enVal = getPath(EN, k)
      const frVal = getPath(FR, k)
      if (enVal === undefined || frVal === undefined) continue
      if (!shouldEnforceDifference(enVal)) continue
      if (enVal === frVal) dupes.push({ key: k, val: enVal })
    }
    expect(
      dupes,
      `FR slot still holds the English value:\n  ${dupes.slice(0, 30).map((d) => `${d.key}  →  "${d.val}"`).join('\n  ')}`,
    ).toEqual([])
  })
})

// ─────────────────────────────────────────────────────────────────────────────
// 4. ENGLISH STOPWORDS IN FR (catches "Please wait" left in a FR slot)
// ─────────────────────────────────────────────────────────────────────────────

/** Words that appear almost exclusively in English copy — if they show up
 *  inside a French translation, it's a tell that the FR value is still
 *  English. Tuned for low false-positive rate. */
// `continue` removed — French has the same word ("l'utilisation continue").
// `create`, `enter`, `submit`, `select` kept — they don't appear in French
// copy and are reliable English tells.
const ENGLISH_ONLY_TELLS = /\b(the|and|with|from|please|click|select|save|cancel|loading|success|failed|completed|enter|create|submit)\b/i

describe('i18n: english tells inside FR', () => {
  it('FR strings of 3+ words do not contain English-only words', () => {
    const offenders: { key: string; val: string }[] = []
    for (const k of FR_KEYS) {
      const v = getPath(FR, k)
      if (typeof v !== 'string') continue
      // Skip allowlisted FR values (brand names, etc.)
      if (EN_FR_IDENTICAL_ALLOWLIST.has(v)) continue
      // Strip `{{var}}` placeholders before applying the regex — the inner
      // var names are slugs (e.g. `{{from}}`, `{{to}}`) and shouldn't count
      // as English content inside an otherwise French string.
      const stripped = v.replace(/\{\{[^}]+\}\}/g, '').trim()
      const words = stripped.split(/\s+/).filter(Boolean)
      if (words.length < 3) continue
      if (ENGLISH_ONLY_TELLS.test(stripped)) offenders.push({ key: k, val: v })
    }
    expect(
      offenders,
      `FR strings containing English-only words:\n  ${offenders.slice(0, 30).map((o) => `${o.key}  →  "${o.val}"`).join('\n  ')}`,
    ).toEqual([])
  })
})

// ─────────────────────────────────────────────────────────────────────────────
// 5. PLACEHOLDER PARITY — {{var}} interpolation must match across locales
// ─────────────────────────────────────────────────────────────────────────────

describe('i18n: placeholders', () => {
  it('{{var}} placeholders match between EN and FR', () => {
    const mismatches: { key: string; en: string[]; fr: string[] }[] = []
    for (const k of EN_KEYS) {
      const enVal = getPath(EN, k)
      const frVal = getPath(FR, k)
      if (typeof enVal !== 'string' || typeof frVal !== 'string') continue
      const enVars = (enVal.match(/\{\{[^}]+\}\}/g) || []).sort()
      const frVars = (frVal.match(/\{\{[^}]+\}\}/g) || []).sort()
      if (enVars.join('|') !== frVars.join('|')) {
        mismatches.push({ key: k, en: enVars, fr: frVars })
      }
    }
    expect(
      mismatches,
      `Placeholder mismatches:\n  ${mismatches.slice(0, 30).map((m) => `${m.key}  EN ${JSON.stringify(m.en)}  FR ${JSON.stringify(m.fr)}`).join('\n  ')}`,
    ).toEqual([])
  })
})
