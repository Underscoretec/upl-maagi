#!/usr/bin/env node
/**
 * Extract `t('key', 'fallback')` calls where the key is missing from BOTH
 * locales, grouped by view file. Prints each key + its inline EN fallback
 * so a translator (or this script's caller) can mint FR strings.
 *
 * Usage:
 *   node scripts/i18n-extract-missing.mjs              # all pages
 *   node scripts/i18n-extract-missing.mjs LeaseDetail  # only pages matching substring
 */
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = join(__dirname, '..')
const SRC = join(ROOT, 'src')
const EN_PATH = join(ROOT, 'src/i18n/locales/en.json')
const FR_PATH = join(ROOT, 'src/i18n/locales/fr.json')

const filter = process.argv.slice(2).filter((a) => !a.startsWith('--'))

function flatten(obj, prefix = '', out = new Set()) {
  for (const [k, v] of Object.entries(obj || {})) {
    const key = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) flatten(v, key, out)
    else out.add(key)
  }
  return out
}
const en = flatten(JSON.parse(readFileSync(EN_PATH, 'utf8')))
const fr = flatten(JSON.parse(readFileSync(FR_PATH, 'utf8')))

function stripComments(s) {
  return s
    .replace(/\/\*[\s\S]*?\*\//g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/<!--[\s\S]*?-->/g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/\/\/[^\n]*/g, (m) => m.replace(/[^\n]/g, ' '))
}

const EXCLUDE = new Set(['node_modules', '.git', 'dist', '__tests__', 'tests'])
function* walk(dir) {
  for (const e of readdirSync(dir)) {
    if (EXCLUDE.has(e)) continue
    const p = join(dir, e)
    const s = statSync(p)
    if (s.isDirectory()) yield* walk(p)
    else if (/\.(vue|ts)$/.test(e) && !e.endsWith('.spec.ts') && !e.endsWith('.test.ts')) yield p
  }
}

const out = new Map() // page -> Map(key -> fallback)
for (const file of walk(SRC)) {
  const rel = relative(ROOT, file)
  if (filter.length > 0 && !filter.some((f) => rel.includes(f))) continue
  const src = stripComments(readFileSync(file, 'utf8'))
  const re = /(?:\b|[^.\w])t\s*\(\s*(['"`])((?:(?!\1).)*)\1\s*(?:,\s*(['"`])((?:(?!\3).)*)\3)?/g
  let m
  while ((m = re.exec(src)) !== null) {
    const key = m[2], fb = m[4]
    if (!key || key.includes('${') || !/^[a-zA-Z_][\w.]*$/.test(key) || key.length < 3 || key.endsWith('.')) continue
    if (en.has(key) || fr.has(key)) continue
    if (!fb) continue // no fallback = can't auto-translate
    if (!out.has(rel)) out.set(rel, new Map())
    if (!out.get(rel).has(key)) out.get(rel).set(key, fb)
  }
}

// Output JSON so we can pipe to another script for translation.
const payload = {}
let total = 0
for (const [page, map] of out) {
  payload[page] = Object.fromEntries(map)
  total += map.size
}
console.log(JSON.stringify({ total, pages: payload }, null, 2))
