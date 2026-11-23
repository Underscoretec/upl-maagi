#!/usr/bin/env node
/**
 * Find keys where fr.json copies the en.json value verbatim — i.e. the FR
 * "translation" is just English text. Critical for Côte d'Ivoire users
 * (French is the primary locale) because the keys-check passes (both
 * locales have the key) but FR users see English in the UI.
 *
 * The check is conservative: identical values are flagged ONLY when the
 * EN value contains 3+ alphabetic characters in a row AND isn't on the
 * allow-list of legitimately-identical entries (brand names, currency
 * codes, acronyms, single-letter labels, etc.).
 *
 * Exit code:
 *   0  no untranslated keys
 *   1  one or more keys identical between en and fr
 */

import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = join(__dirname, '..')
const EN_PATH = join(ROOT, 'src/i18n/locales/en.json')
const FR_PATH = join(ROOT, 'src/i18n/locales/fr.json')

// Tokens / phrases that legitimately read the same in EN and FR.
// Brand names, product names, currency codes, common acronyms, single
// punctuation marks, etc. Extend as needed.
const ALLOW_IDENTICAL = new Set([
  // Brand / product
  'MAAGI', 'WhatsApp', 'Email', 'Skype', 'Telegram', 'Google',
  // Currency codes / units
  'XOF', 'XAF', 'EUR', 'USD', 'GBP', 'NGN', 'GHS', 'KES', 'ZAR', 'MAD', 'TND',
  'FCFA', 'CFA', '€', '$', '£',
  // File / format codes
  'PDF', 'CSV', 'ZIP', 'JPG', 'JPEG', 'PNG', 'SVG', 'JSON', 'HTML', 'XML',
  'Documents (ZIP)',
  // Software acronyms
  'API', 'URL', 'UUID', 'OCR', 'CRUD', 'KPI', 'RBAC', 'IBAN', 'SWIFT', 'BIC', 'IP',
  // Common short identical words
  'Mike', 'OK', 'Ok', 'No', 'Total',
  // Punctuation-only / numeric formatters
  '-', '—', '–', '•', ':', '/', '%',
  // Single letters used as labels
  'A', 'B', 'C', 'M', 'F', 'h', 'm', 's',
  // Country names that ARE the same (proper nouns)
  'Canada', 'France', 'Ghana', 'Kenya', 'Mali', 'Niger', 'Rwanda', 'Togo',
  'Congo', 'Gabon', 'Senegal', "Côte d'Ivoire", 'Tanzania', 'Uganda',
  'Burkina Faso',
  // True cognates — same word in both English and French
  'Actions', 'Action', 'Description', 'Date', 'Type', 'Logo', 'Page',
  'Notifications', 'Messages', 'Permissions', 'Information', 'Informations', 'Total',
  'Inspection', 'Maintenance', 'Contact', 'Accent', 'Documents', 'Document',
  'Mode', 'Standard', 'Format', 'Service', 'Services', 'Configuration',
  'Distribution', 'Position', 'Section', 'Sections', 'Application',
  'Applications', 'Variables', 'Variable', 'Options', 'Option',
  'Note', 'Notes', 'Status', 'Date format', 'Solution', 'Solutions',
  'Suspension', 'Audit', 'Date d\'engagement', 'Adresse',
  // Real-estate / unit-type cognates
  'Villa', 'Studio', 'Commercial', 'Condo', 'Parking', 'parking', 'Box',
  'Loft', 'Duplex', 'Penthouse', 'Suite',
  // Geography / measurements
  'District', 'Latitude', 'Longitude', 'Dimensions', 'Distance',
  // UI common labels
  'Min', 'Max', 'Images', 'Image', 'Internet', 'Email', 'Web', 'Site',
  'Profil', 'Profile',
  // Frequency-of-use labels
  'Prospects', 'Invitations', 'Invitation', 'Commission', 'Commissions',
  'Urgent', 'Standard',
  // Payment / fintech brand names (do not translate)
  'Stripe', 'Orange Money', 'MTN Money', 'Wave', 'Djamo', 'Moov Money',
  'PayPal', 'Visa', 'Mastercard', 'M-Pesa', 'Mobile Money',
  // Other brand-ish or invariant terms
  'Pro', 'Premium', 'Starter', 'Enterprise', 'Basic', 'Plus',
  // Phone/url format placeholders
  '+225 0X XX XX XX', 'https://...', 'http://...',
])

function flatten(obj, prefix = '', out = new Map()) {
  for (const [k, v] of Object.entries(obj || {})) {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      flatten(v, key, out)
    } else {
      out.set(key, v)
    }
  }
  return out
}

const en = flatten(JSON.parse(readFileSync(EN_PATH, 'utf8')))
const fr = flatten(JSON.parse(readFileSync(FR_PATH, 'utf8')))

/**
 * Heuristic: does this string contain structural English that doesn't exist
 * in French? Looks for English-only stop words / patterns.
 * Returns true when the string is "definitely English".
 */
const ENGLISH_MARKER = new RegExp(
  '\\b(' +
    [
      'the', 'with', 'and', 'are', 'is', 'was', 'were', 'be', 'been',
      'has', 'have', 'had', 'will', 'would', 'should', 'could',
      'this', 'that', 'these', 'those', 'their', 'they', 'them',
      'from', 'into', 'onto', 'upon', 'about', 'between',
      'click', 'enter', 'type', 'select', 'choose', 'please', 'sorry',
      'failed', 'success', 'error', 'warning', 'info',
      'create', 'update', 'delete', 'edit', 'view', 'save', 'cancel',
      'loading', 'processing', 'pending', 'completed', 'available',
      'required', 'optional', 'missing', 'invalid',
      'first', 'last', 'next', 'previous', 'before', 'after',
      'new', 'old', 'add', 'remove',
      'show', 'hide', 'open', 'close', 'start', 'stop',
      "doesn't", "don't", "can't", "won't", "isn't", "aren't",
      "didn't", "hasn't", "haven't", "you're", "you've", "we'll", "we've",
    ].join('|') +
    ')\\b',
  'i',
)

const violations = []
for (const [key, enVal] of en) {
  if (typeof enVal !== 'string') continue
  if (!fr.has(key)) continue
  const frVal = fr.get(key)
  if (typeof frVal !== 'string') continue
  if (enVal !== frVal) continue

  // Allow-listed
  if (ALLOW_IDENTICAL.has(enVal.trim())) continue

  // Skip values with no letters or fewer than 3 alphabetic characters
  // (numbers, punctuation, single-letter labels, etc. are often identical
  // legitimately).
  const letterCount = (enVal.match(/[a-zA-ZÀ-ÿ]/g) || []).length
  if (letterCount < 3) continue

  // Skip values that look like format strings / interpolations with no
  // translatable content beyond placeholders.
  const withoutInterp = enVal.replace(/\{\{[^}]+\}\}/g, '').trim()
  if ((withoutInterp.match(/[a-zA-ZÀ-ÿ]/g) || []).length < 3) continue

  // For single-word values, an EN==FR match is almost certainly a true
  // cognate (Studio, Villa, etc.). Only flag SINGLE WORDS if they contain
  // an English-specific contraction or one of a few known English-only
  // short words. Multi-word values get flagged when they contain an
  // English structural marker (the/with/and/...).
  const isSingleWord = !/\s/.test(enVal.trim())
  if (isSingleWord) {
    // Single-word + contains English contraction marker → flag
    if (!/(["'’][a-z]+|n['’]t)$/i.test(enVal.trim())) continue
  } else {
    const wordCount = enVal.trim().split(/\s+/).length
    const hasFrenchAccent = /[àâäçéèêëîïôöùûüÿœæÀÂÄÇÉÈÊËÎÏÔÖÙÛÜŸŒÆ]/.test(enVal)
    const hasEnglishMarker = ENGLISH_MARKER.test(enVal)
    // Multi-word — flag when EITHER it contains an English structural
    // marker, OR it's a long phrase (4+ words) with no French accents.
    // Long phrases that are identical and have no FR accents are almost
    // never legitimate cognates.
    if (hasEnglishMarker) {
      if (hasFrenchAccent) continue // accent + marker = already French
    } else if (wordCount < 4 || hasFrenchAccent) {
      continue
    }
  }

  violations.push({ key, value: enVal })
}

// Group by top-level namespace for the report.
const byNs = new Map()
for (const v of violations) {
  const ns = v.key.split('.')[0]
  if (!byNs.has(ns)) byNs.set(ns, [])
  byNs.get(ns).push(v)
}

console.log(`FR-untranslated check`)
console.log(`─────────────────────`)
console.log(`  keys in en.json:    ${en.size}`)
console.log(`  keys in fr.json:    ${fr.size}`)
console.log(`  identical EN ≡ FR:  ${violations.length}`)
console.log('')

if (violations.length === 0) {
  console.log('✓ No untranslated FR keys.')
  process.exit(0)
}

console.log(`Top namespaces with untranslated entries:`)
const ranked = [...byNs.entries()].sort((a, b) => b[1].length - a[1].length).slice(0, 15)
for (const [ns, list] of ranked) {
  console.log(`  ${String(list.length).padStart(4)}  ${ns}`)
}
console.log('')

// Write the full list to a report so it can be reviewed end-to-end.
import { writeFileSync, mkdirSync, existsSync } from 'node:fs'
const REPORT_DIR = join(ROOT, '..', '..', 'reports')
const REPORT_PATH = join(REPORT_DIR, 'i18n-fr-untranslated.md')
if (!existsSync(REPORT_DIR)) mkdirSync(REPORT_DIR, { recursive: true })

let md = `# FR Untranslated Audit\n\nGenerated ${new Date().toISOString()}\n\n`
md += `Found **${violations.length}** keys where \`fr.json\` value equals \`en.json\` value verbatim.\n\n`
md += `## By namespace\n\n| Namespace | Count |\n|---|---:|\n`
for (const [ns, list] of ranked) {
  md += `| ${ns} | ${list.length} |\n`
}
md += `\n## All violations\n\n`
for (const [ns, list] of [...byNs.entries()].sort()) {
  md += `### ${ns} (${list.length})\n\n`
  for (const v of list) {
    const display = v.value.length > 100 ? v.value.slice(0, 100) + '…' : v.value
    md += `- \`${v.key}\` — \`"${display}"\`\n`
  }
  md += '\n'
}
writeFileSync(REPORT_PATH, md)

const showSample = Math.min(40, violations.length)
console.log(`Sample of ${showSample} / ${violations.length}:`)
for (const v of violations.slice(0, showSample)) {
  const display = v.value.length > 80 ? v.value.slice(0, 80) + '…' : v.value
  console.log(`  ${v.key}`)
  console.log(`      "${display}"`)
}
if (violations.length > showSample) {
  console.log(`  …and ${violations.length - showSample} more`)
}
console.log('')
console.log(`Full report → ${REPORT_PATH.replace(process.cwd(), '.')}`)

process.exit(1)
