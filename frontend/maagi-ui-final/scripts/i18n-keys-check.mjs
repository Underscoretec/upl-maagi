#!/usr/bin/env node
/**
 * i18n keys check — typecheck-like lint that fails when `t('key.path')` calls
 * reference keys that don't exist in en.json / fr.json.
 *
 * Modes:
 *   default (strict): any key used in code that is absent from BOTH locales
 *                     fails the check. Inline fallbacks are not a free pass.
 *   --allow-fallback: keys that provide an inline fallback (`t('k', 'fb')`)
 *                     are tolerated. Useful as an intermediate state while
 *                     migrating large numbers of strings to JSON.
 *   --locale=en|fr  : check only the given locale instead of both.
 *
 * Output is a human-readable list of `file:line  key` triples plus a
 * one-line tally. Exit code 1 when violations exist, 0 when clean.
 *
 * Wire into pre-commit or CI:
 *   - lint-staged:  "*.{vue,ts}": "node scripts/i18n-keys-check.mjs --allow-fallback"
 *   - GitHub Action: same command after `npm install` in the workflow.
 */

import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = join(__dirname, '..')
const SRC = join(ROOT, 'src')
const EN_PATH = join(ROOT, 'src/i18n/locales/en.json')
const FR_PATH = join(ROOT, 'src/i18n/locales/fr.json')

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------
const args = process.argv.slice(2)
const allowFallback = args.includes('--allow-fallback')
const localeArg = args.find((a) => a.startsWith('--locale='))?.slice('--locale='.length)
const checkLocales = localeArg ? [localeArg] : ['en', 'fr']

// ---------------------------------------------------------------------------
// Locale loading
// ---------------------------------------------------------------------------
function flatten(obj, prefix = '', out = new Set()) {
  for (const [k, v] of Object.entries(obj || {})) {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      flatten(v, key, out)
    } else {
      out.add(key)
    }
  }
  return out
}

const locales = {
  en: flatten(JSON.parse(readFileSync(EN_PATH, 'utf8'))),
  fr: flatten(JSON.parse(readFileSync(FR_PATH, 'utf8'))),
}

// ---------------------------------------------------------------------------
// Walk + extract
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

// t( … ) extractor — same as i18n-coverage.mjs.
function stripComments(source) {
  // Strip /* block */ and // line comments. Replace with same-length whitespace
  // so line numbers stay accurate. HTML <!-- --> comments are removed too.
  return source
    .replace(/\/\*[\s\S]*?\*\//g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/<!--[\s\S]*?-->/g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/\/\/[^\n]*/g, (m) => m.replace(/[^\n]/g, ' '))
}

function extractKeys(rawSource) {
  const source = stripComments(rawSource)
  const out = []
  const re = /(?:\b|[^.\w])t\s*\(\s*(['"`])((?:(?!\1).)*)\1\s*(?:,\s*(['"`])((?:(?!\3).)*)\3)?/g
  let m
  while ((m = re.exec(source)) !== null) {
    const key = m[2]
    if (!key) continue
    if (key.includes('${')) continue
    if (!/^[a-zA-Z_][\w.]*$/.test(key)) continue
    if (key.length < 3) continue
    if (key.endsWith('.')) continue // dynamic suffix (e.g. `engagements.status.${s}`)
    const fallback = m[4]
    const before = source.slice(0, m.index)
    const line = (before.match(/\n/g) || []).length + 1
    out.push({ key, fallback, line })
  }
  return out
}

const violations = []

for (const file of walk(SRC)) {
  const source = readFileSync(file, 'utf8')
  const hits = extractKeys(source)
  for (const h of hits) {
    for (const locale of checkLocales) {
      if (locales[locale].has(h.key)) continue
      if (allowFallback && h.fallback) continue
      violations.push({
        file: relative(ROOT, file),
        line: h.line,
        key: h.key,
        locale,
        hasFallback: !!h.fallback,
      })
    }
  }
}

// ---------------------------------------------------------------------------
// Output
// ---------------------------------------------------------------------------
if (violations.length === 0) {
  console.log(`✓ i18n keys check passed (${checkLocales.join(' + ')})`)
  process.exit(0)
}

// Group by file
const byFile = new Map()
for (const v of violations) {
  if (!byFile.has(v.file)) byFile.set(v.file, [])
  byFile.get(v.file).push(v)
}

console.error(`✗ i18n keys check failed: ${violations.length} violation(s) across ${byFile.size} file(s)\n`)

for (const [file, vs] of [...byFile.entries()].sort()) {
  console.error(file)
  for (const v of vs.sort((a, b) => a.line - b.line)) {
    const fb = v.hasFallback ? ' [has fallback]' : ''
    console.error(`  ${String(v.line).padStart(4)}  ${v.key}  (missing in ${v.locale})${fb}`)
  }
}

console.error(`\n${violations.length} violations · ${byFile.size} files · checked locales: ${checkLocales.join(', ')}`)
console.error(allowFallback
  ? '(running with --allow-fallback — keys with an inline fallback are skipped)'
  : '(strict mode — pass --allow-fallback to skip keys that have inline fallbacks)')

process.exit(1)
