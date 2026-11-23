#!/usr/bin/env node
/**
 * i18n raw-text check — finds human-readable text in Vue templates that isn't
 * wrapped in `{{ t(...) }}`.
 *
 * The detector is intentionally conservative: false positives are noisier than
 * false negatives, so we exclude:
 *
 *   - <script> and <style> blocks
 *   - Mustache interpolations: `{{ ... }}`
 *   - HTML attribute values (so `placeholder="raw"` is NOT flagged here —
 *     attribute-bound strings are easier to spot via grep and many are
 *     legitimately literal, e.g. CSS class names)
 *   - Pure whitespace, punctuation, digits, hex codes, units
 *   - Strings shorter than 3 alphabetic chars
 *   - Single-emoji / symbol nodes
 *   - Lines with `<!-- i18n-ignore -->` or `<!-- i18n-ignore-next -->`
 *
 * Output: file:line  "raw text"  triples, grouped by file. Exit 1 when any
 * raw text is found.
 *
 * Wire into pre-commit:
 *   "*.vue": "node scripts/i18n-raw-text-check.mjs"
 *
 * False positive? Add `<!-- i18n-ignore -->` on the offending line:
 *   <span class="badge">v1.0</span> <!-- i18n-ignore -->
 */

import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = join(__dirname, '..')
const SRC = join(ROOT, 'src')

const EXCLUDE_DIRS = new Set(['node_modules', '.git', 'dist', '__tests__', 'tests'])

// Skip files we never localize.
const EXCLUDE_FILES = new Set([
  // i18n machinery + locale files
  'src/i18n/i18n.ts',
  // pure code-shape components
])

function* walk(dir) {
  for (const entry of readdirSync(dir)) {
    if (EXCLUDE_DIRS.has(entry)) continue
    const path = join(dir, entry)
    const stat = statSync(path)
    if (stat.isDirectory()) {
      yield* walk(path)
    } else if (entry.endsWith('.vue')) {
      yield path
    }
  }
}

/**
 * Extract the `<template>` block from a Vue SFC. Returns the template content
 * along with its starting line number in the original file so we can map
 * findings back to file:line coordinates.
 */
function extractTemplate(source) {
  const open = source.indexOf('<template')
  if (open === -1) return null
  const tagEnd = source.indexOf('>', open)
  if (tagEnd === -1) return null
  // Find the FIRST `</template>` after the opening tag — naive but correct.
  // (Earlier we used lastIndexOf, which overshoots when JSDoc examples in the
  // `<script>` block contain the literal string `</template>`.)
  const close = source.indexOf('</template>', tagEnd + 1)
  if (close === -1) return null
  const startLine = source.slice(0, tagEnd + 1).split('\n').length
  return { body: source.slice(tagEnd + 1, close), startLine }
}

/**
 * Strip attribute values from an HTML chunk so the text-node walker doesn't
 * misread `placeholder="Search…"` as a text node.
 */
function stripAttributes(html) {
  // Replace every quoted attribute value with empty quotes. Naive but
  // sufficient for SFC templates which don't have embedded HTML in attributes.
  return html.replace(/=\s*"(?:[^"\\]|\\.)*"/g, '=""').replace(/=\s*'(?:[^'\\]|\\.)*'/g, "=''")
}

/**
 * Replace every `{{ ... }}` mustache (possibly multi-line, with nested generics
 * like `<string, unknown>` inside type assertions) with same-length whitespace
 * so the text-node walker never sees template expressions as literal text.
 * Preserving length keeps line numbers accurate.
 */
function blankMustaches(html) {
  return html.replace(/\{\{[\s\S]*?\}\}/g, (m) => m.replace(/[^\n]/g, ' '))
}

/**
 * Tokenize the (attribute-stripped) template into text nodes. A "text node" is
 * the slice between a `>` and the next `<`. We track line numbers by counting
 * newlines as we go.
 */
function* iterateTextNodes(template) {
  const len = template.length
  let line = 1
  let i = 0
  while (i < len) {
    if (template[i] === '<') {
      // Skip the tag/comment. Count newlines inside so `line` stays accurate.
      const end = template.indexOf('>', i)
      if (end === -1) break
      const inside = template.slice(i, end + 1)
      line += (inside.match(/\n/g) || []).length
      i = end + 1
      continue
    }
    if (template[i] === '>') {
      i += 1
      continue
    }
    // Walk forward to the next `<` — that's our text node.
    let j = i
    while (j < len && template[j] !== '<') j += 1
    const text = template.slice(i, j)
    // Reported line is the line of the FIRST non-whitespace char inside
    // the text node — not where the node opens (that would point at the
    // closing `>` for elements like `<div>\n  Hello</div>`).
    const firstNonWs = text.search(/\S/)
    const leadingNL = firstNonWs === -1 ? 0 : text.slice(0, firstNonWs).split('\n').length - 1
    if (text.trim().length > 0) {
      yield { text, line: line + leadingNL }
    }
    line += (text.match(/\n/g) || []).length
    i = j
  }
}

/**
 * Decide whether a text node is a candidate for translation. Returns the
 * actual translatable phrase(s) found inside, or null when the node should
 * be ignored.
 */
// Tokens we never want to flag — currency codes, common acronyms,
// font names, programming-ish noise. Extend as false positives emerge.
const IGNORE_TOKENS = new Set([
  // Currency codes
  'XOF', 'XAF', 'USD', 'EUR', 'GBP', 'NGN', 'GHS', 'KES', 'ZAR', 'MAD', 'TND',
  'XOF (FCFA)', 'XAF (FCFA)',
  // Trading / units users see literally
  'FCFA', 'CFA', 'PDF', 'CSV', 'ZIP', 'JPG', 'JPEG', 'PNG', 'SVG',
  // Software-ish
  'MAAGI', 'OCR', 'API', 'URL', 'UUID', 'CRUD', 'KPI', 'RBAC', 'HTML', 'JSON', 'IBAN',
  // Font family names — these are typeface identifiers, never translated
  'Inter', 'Roboto', 'Open Sans', 'Lato', 'Montserrat', 'Times New Roman',
  'Georgia', 'Arial', 'Helvetica', 'Verdana', 'Courier New', 'Tahoma',
  // Handlebars helper docs in template editor (technical, not user-prose)
  'formatCurrency amount currency', 'formatDate date "DD/MM/YYYY"',
  '#if condition ... /if', '#each array ... /each',
  // Email/contact literals
  'privacy@maagi.com',
])

// Reject text that looks like leaked TypeScript / template JS expressions
// (e.g. `{{ (foo as Record<string, unknown>).bar }}` — our mustache stripper
// can leave fragments behind when the expression has nested template syntax).
function looksLikeCodeFragment(s) {
  if (/^[{}().\s]*$/.test(s)) return true
  if (/\bas\s+(unknown|Record|string|number|boolean)\b/.test(s)) return true
  if (/^[)}\s.[\]]+$/.test(s)) return true
  if (/^\(\)/.test(s) || s.startsWith('defineSlots') || s.startsWith('defineProps')) return true
  if (/^\*\//.test(s) || /\*\/$/.test(s)) return true
  if (/^\.[\w]+$/.test(s)) return true                 // ".name" trailing identifier
  if (/^&copy;/.test(s) || /^&amp;/.test(s) || /^&lt;/.test(s)) return true
  return false
}

function findRawPhrases(text) {
  // Strip mustache interpolations first.
  let cleaned = text.replace(/\{\{[\s\S]*?\}\}/g, ' ')
  // Strip v-text / v-html expressions (text inside a `>` is already gone via
  // the attribute strip; this handles edge cases).
  cleaned = cleaned.replace(/v-(?:text|html)\s*=\s*"[^"]*"/g, ' ')
  cleaned = cleaned.trim()
  if (cleaned.length === 0) return null

  // Reject if the whole thing is whitespace + punctuation + digits.
  const lettersOnly = cleaned.replace(/[^a-zA-ZÀ-ÿ]/g, '')
  if (lettersOnly.length < 3) return null

  // Reject explicit ignore tokens (currency codes, common acronyms).
  if (IGNORE_TOKENS.has(cleaned)) return null

  // Reject TypeScript / template JS fragments that leaked through mustache
  // stripping (e.g. `(foo as Record<string, unknown>).bar`).
  if (looksLikeCodeFragment(cleaned)) return null

  // Reject single tokens that look like code (camelCase, snake_case,
  // file extensions, hex colors, units).
  if (/^[a-z]+([A-Z][a-z]+)+$/.test(cleaned)) return null   // camelCase
  if (/^[a-z]+(_[a-z]+)+$/i.test(cleaned)) return null        // snake_case
  if (/^#[0-9a-fA-F]{3,8}$/.test(cleaned)) return null         // hex color
  if (/^\d+(px|rem|em|%|ms|s|vh|vw)$/i.test(cleaned)) return null

  // Reject "obvious code" — looks like `mdi:foo-bar`, `text-rose-700`, etc.
  if (/^[a-z]+:[a-z0-9-]+$/i.test(cleaned)) return null
  if (/^[a-z-]+(:[a-z0-9-]+)+$/i.test(cleaned)) return null

  return cleaned
}

// ---------------------------------------------------------------------------
// Walk
// ---------------------------------------------------------------------------
const violations = []

for (const file of walk(SRC)) {
  const rel = relative(ROOT, file)
  if (EXCLUDE_FILES.has(rel)) continue
  const source = readFileSync(file, 'utf8')
  const tpl = extractTemplate(source)
  if (!tpl) continue

  const ignoredLines = new Set()
  // <!-- i18n-ignore --> on the same line, or
  // <!-- i18n-ignore-next --> on the previous line
  const ignoreRe = /<!--\s*i18n-ignore(-next)?\s*-->/g
  let m
  while ((m = ignoreRe.exec(tpl.body)) !== null) {
    const lineInBody = tpl.body.slice(0, m.index).split('\n').length
    const absLine = tpl.startLine + lineInBody - 1
    ignoredLines.add(absLine)
    if (m[1] === '-next') ignoredLines.add(absLine + 1)
  }

  const stripped = stripAttributes(blankMustaches(tpl.body))

  for (const { text, line } of iterateTextNodes(stripped)) {
    const phrase = findRawPhrases(text)
    if (!phrase) continue
    const absLine = tpl.startLine + line - 1
    if (ignoredLines.has(absLine)) continue
    violations.push({ file: rel, line: absLine, phrase: phrase.length > 80 ? phrase.slice(0, 80) + '…' : phrase })
  }
}

// ---------------------------------------------------------------------------
// Output
// ---------------------------------------------------------------------------
if (violations.length === 0) {
  console.log('✓ i18n raw-text check passed')
  process.exit(0)
}

const byFile = new Map()
for (const v of violations) {
  if (!byFile.has(v.file)) byFile.set(v.file, [])
  byFile.get(v.file).push(v)
}

console.error(`✗ i18n raw-text check failed: ${violations.length} raw text node(s) across ${byFile.size} file(s)\n`)

for (const [file, vs] of [...byFile.entries()].sort()) {
  console.error(file)
  for (const v of vs.sort((a, b) => a.line - b.line)) {
    console.error(`  ${String(v.line).padStart(4)}  "${v.phrase}"`)
  }
}

console.error(`\n${violations.length} raw text nodes · ${byFile.size} files`)
console.error('Wrap with t() or add `<!-- i18n-ignore -->` on the line if intentional.')

process.exit(1)
