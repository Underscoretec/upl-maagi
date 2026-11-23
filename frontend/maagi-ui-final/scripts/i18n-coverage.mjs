#!/usr/bin/env node
/**
 * i18n coverage audit.
 *
 * Walks src/**\/*.{vue,ts} for every `t(...)` invocation, extracts the key
 * (first argument), and cross-references it against en.json and fr.json.
 *
 * Outputs a Markdown report at reports/i18n-coverage.md and prints a summary
 * to stdout. Use this before shipping to catch:
 *
 *   - Keys used in code but missing from en.json or fr.json
 *   - Keys present in only ONE locale (drifted between en/fr)
 *   - Keys in the JSON but unused anywhere in the source (dead keys)
 *   - "Pages" (top-level views) with the most missing translations
 *
 * Usage:
 *   node scripts/i18n-coverage.mjs               # full report
 *   node scripts/i18n-coverage.mjs --missing-fr  # only keys missing in fr
 *   node scripts/i18n-coverage.mjs --by-page     # group output by page
 *
 * Exit codes:
 *   0  no missing keys
 *   1  one or more keys missing from a locale
 */

import { readFileSync, writeFileSync, readdirSync, statSync, mkdirSync, existsSync } from 'node:fs'
import { join, relative, dirname, basename } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = join(__dirname, '..')
const SRC = join(ROOT, 'src')
const EN_PATH = join(ROOT, 'src/i18n/locales/en.json')
const FR_PATH = join(ROOT, 'src/i18n/locales/fr.json')
const REPORT_DIR = join(ROOT, '..', '..', 'reports')
const REPORT_PATH = join(REPORT_DIR, 'i18n-coverage.md')

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------
const args = new Set(process.argv.slice(2))
const flagMissingFr = args.has('--missing-fr')
const flagByPage = args.has('--by-page')

// ---------------------------------------------------------------------------
// Locale loading
// ---------------------------------------------------------------------------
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

// ---------------------------------------------------------------------------
// Source walk + key extraction
// ---------------------------------------------------------------------------
const EXCLUDE_DIRS = new Set(['node_modules', '.git', 'dist', '__tests__', 'tests'])

function* walk(dir) {
  for (const entry of readdirSync(dir)) {
    if (EXCLUDE_DIRS.has(entry)) continue
    const path = join(dir, entry)
    const stat = statSync(path)
    if (stat.isDirectory()) {
      yield* walk(path)
    } else if (/\.(vue|ts)$/.test(entry) && !entry.endsWith('.spec.ts') && !entry.endsWith('.test.ts')) {
      yield path
    }
  }
}

/**
 * Extract t(...) calls. Matches:
 *   t('foo.bar')
 *   t('foo.bar', 'fallback')
 *   t('foo.bar', { interp })
 *   t('foo.bar', 'fallback', { interp })
 *   t(`foo.bar`)
 * Returns array of { key, fallback?, line }.
 *
 * Excludes obvious non-key cases: keys containing `${`, keys starting with a
 * non-identifier char (variable rather than literal).
 */
function stripComments(source) {
  return source
    .replace(/\/\*[\s\S]*?\*\//g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/<!--[\s\S]*?-->/g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/\/\/[^\n]*/g, (m) => m.replace(/[^\n]/g, ' '))
}

function extractKeys(rawSource) {
  const source = stripComments(rawSource)
  const out = []
  // Match t( with arg list; quote-aware, captures key string literally.
  const re = /(?:\b|[^.\w])t\s*\(\s*(['"`])((?:(?!\1).)*)\1\s*(?:,\s*(['"`])((?:(?!\3).)*)\3)?/g
  let m
  while ((m = re.exec(source)) !== null) {
    const key = m[2]
    if (!key) continue
    if (key.includes('${')) continue                     // template-literal interp
    if (!/^[a-zA-Z_][\w.]*$/.test(key)) continue         // not a dotted-id key
    if (key.length < 3) continue                          // too short to be real
    if (key.endsWith('.')) continue                       // dynamic suffix prefix
    const fallback = m[4]
    const before = source.slice(0, m.index)
    const line = (before.match(/\n/g) || []).length + 1
    out.push({ key, fallback, line })
  }
  return out
}

const usage = new Map() // key -> [{file, line, fallback?}, ...]

for (const file of walk(SRC)) {
  const source = readFileSync(file, 'utf8')
  const hits = extractKeys(source)
  for (const h of hits) {
    if (!usage.has(h.key)) usage.set(h.key, [])
    usage.get(h.key).push({ file: relative(ROOT, file), line: h.line, fallback: h.fallback })
  }
}

// ---------------------------------------------------------------------------
// Cross-reference
// ---------------------------------------------------------------------------
const missingEn = []
const missingFr = []
const missingBoth = []
const fallbackOnly = [] // key not in either locale BUT a fallback was inlined

for (const [key, sites] of usage) {
  const inEn = en.has(key)
  const inFr = fr.has(key)
  if (!inEn && !inFr) {
    missingBoth.push({ key, sites })
    if (sites.some((s) => s.fallback)) fallbackOnly.push({ key, sites })
  } else if (!inEn) {
    missingEn.push({ key, sites })
  } else if (!inFr) {
    missingFr.push({ key, sites })
  }
}

// Dead keys: in locale but no usage
const usedKeys = new Set(usage.keys())
const deadEn = [...en.keys()].filter((k) => !usedKeys.has(k))
const deadFr = [...fr.keys()].filter((k) => !usedKeys.has(k))
const deadInBoth = deadEn.filter((k) => fr.has(k))

// ---------------------------------------------------------------------------
// Per-page summary (top of `src/views` folder)
// ---------------------------------------------------------------------------
function pageOf(filePath) {
  // src/views/Foo.vue -> Foo
  // src/views/expenses/Bar.vue -> expenses/Bar
  const m = filePath.match(/src\/views\/(.+?)\.vue$/)
  if (m) return m[1]
  const m2 = filePath.match(/src\/components\/(.+?)\.vue$/)
  if (m2) return `component: ${m2[1]}`
  return filePath
}

const pageMisses = new Map() // page -> count
function bumpPage(sites) {
  const pages = new Set(sites.map((s) => pageOf(s.file)))
  for (const p of pages) pageMisses.set(p, (pageMisses.get(p) || 0) + 1)
}
for (const r of missingEn) bumpPage(r.sites)
for (const r of missingFr) bumpPage(r.sites)
for (const r of missingBoth) bumpPage(r.sites)

const topPages = [...pageMisses.entries()].sort((a, b) => b[1] - a[1]).slice(0, 20)

// ---------------------------------------------------------------------------
// Output
// ---------------------------------------------------------------------------
function formatList(records, header) {
  if (records.length === 0) return `### ${header}\n\n_None._\n`
  let out = `### ${header} (${records.length})\n\n`
  for (const { key, sites } of records.slice(0, 200)) {
    out += `- \`${key}\`\n`
    for (const s of sites.slice(0, 3)) {
      const fb = s.fallback ? ` — fallback: \`${s.fallback.slice(0, 80)}\`` : ''
      out += `  - ${s.file}:${s.line}${fb}\n`
    }
    if (sites.length > 3) out += `  - _…and ${sites.length - 3} more_\n`
  }
  if (records.length > 200) out += `\n_…and ${records.length - 200} more_\n`
  return out + '\n'
}

const totalUsage = usage.size
const totalEn = en.size
const totalFr = fr.size

const summary = `
## Summary

| Metric | Count |
|---|---:|
| Distinct \`t()\` keys used in code | ${totalUsage} |
| Keys in en.json | ${totalEn} |
| Keys in fr.json | ${totalFr} |
| **Missing in en.json (used but absent)** | **${missingEn.length}** |
| **Missing in fr.json (used but absent)** | **${missingFr.length}** |
| Missing in BOTH (rely on inline fallback) | ${missingBoth.length} |
| └ of which provide an inline English fallback | ${fallbackOnly.length} |
| Dead keys in en.json (unused) | ${deadEn.length} |
| Dead keys in fr.json (unused) | ${deadFr.length} |
| Dead keys in both | ${deadInBoth.length} |

`

const topPagesMd = topPages.length === 0
  ? ''
  : `## Top pages with translation gaps\n\n| Page | Missing keys |\n|---|---:|\n${
      topPages.map(([p, n]) => `| ${p} | ${n} |`).join('\n')
    }\n\n`

const md =
  `# i18n Coverage Report\n\n` +
  `Generated ${new Date().toISOString()} · maagi-ui-final\n` +
  summary +
  topPagesMd +
  formatList(missingFr, 'Missing in fr.json — translate these for full French coverage') +
  formatList(missingEn, 'Missing in en.json — translate these for full English coverage') +
  formatList(missingBoth, 'Missing in BOTH locales — rely entirely on inline fallback') +
  `### Dead keys in en.json (${deadEn.length})\n\n` +
  (deadEn.length === 0 ? '_None._\n' : '```\n' + deadEn.slice(0, 50).join('\n') + (deadEn.length > 50 ? `\n…and ${deadEn.length - 50} more` : '') + '\n```\n') +
  '\n' +
  `### Dead keys in fr.json (${deadFr.length})\n\n` +
  (deadFr.length === 0 ? '_None._\n' : '```\n' + deadFr.slice(0, 50).join('\n') + (deadFr.length > 50 ? `\n…and ${deadFr.length - 50} more` : '') + '\n```\n')

if (!existsSync(REPORT_DIR)) mkdirSync(REPORT_DIR, { recursive: true })
writeFileSync(REPORT_PATH, md)

// ---------------------------------------------------------------------------
// Stdout summary
// ---------------------------------------------------------------------------
console.log('i18n coverage')
console.log('─────────────')
console.log(`  keys in code:       ${totalUsage}`)
console.log(`  keys in en.json:    ${totalEn}`)
console.log(`  keys in fr.json:    ${totalFr}`)
console.log(`  missing in en:      ${missingEn.length}`)
console.log(`  missing in fr:      ${missingFr.length}`)
console.log(`  missing in both:    ${missingBoth.length}`)
console.log(`  dead in en:         ${deadEn.length}`)
console.log(`  dead in fr:         ${deadFr.length}`)
console.log('')
console.log(`Full report → ${relative(process.cwd(), REPORT_PATH)}`)

if (flagMissingFr && missingFr.length > 0) {
  console.log('')
  console.log('Missing in fr.json:')
  for (const { key, sites } of missingFr) {
    console.log(`  ${key}  (${sites[0].file}:${sites[0].line})`)
  }
}

if (flagByPage && topPages.length > 0) {
  console.log('')
  console.log('Top pages with gaps:')
  for (const [p, n] of topPages) {
    console.log(`  ${String(n).padStart(4)}  ${p}`)
  }
}

process.exit(missingEn.length + missingFr.length > 0 ? 1 : 0)
