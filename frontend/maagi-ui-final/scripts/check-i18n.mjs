#!/usr/bin/env node
/**
 * i18n Hardcoded Text Detector
 *
 * Scans Vue template sections for hardcoded English text that should use $t() / t().
 * Run: node scripts/check-i18n.mjs [--fix-suggestions]
 *
 * Catches:
 *   - Text content between HTML tags: >Some English Text<
 *   - Hardcoded placeholder="..." (not :placeholder)
 *   - Hardcoded title="..." (not :title)
 *   - Hardcoded aria-label="..." (not :aria-label)
 *
 * Ignores:
 *   - Text inside {{ }} (already using expressions)
 *   - CSS classes, data attributes, HTML comments
 *   - Script and style sections
 *   - Single words that look like variable names (camelCase)
 *   - Numbers, dates, URLs, code snippets
 */

import { readFileSync, readdirSync, statSync } from 'fs'
import { join, relative, dirname } from 'path'
import { fileURLToPath } from 'url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const SRC_DIR = join(__dirname, '..', 'src')
const VIEWS_DIR = join(SRC_DIR, 'views')
const COMPONENTS_DIR = join(SRC_DIR, 'components')

// Patterns that are NOT hardcoded text (safe to skip)
const IGNORE_PATTERNS = [
  /^\s*$/,                          // empty/whitespace
  /^\s*\{\{.*\}\}\s*$/,            // already interpolated {{ }}
  /^[a-z][a-zA-Z0-9]*$/,           // camelCase variable names
  /^[A-Z_]+$/,                     // CONSTANT_NAMES
  /^[\d.,]+$/,                     // numbers
  /^https?:\/\//,                  // URLs
  /^[#.]\w/,                       // CSS selectors
  /^\w+@\w+/,                      // emails
  /^[+\d()\s-]+$/,                 // phone numbers
  /^v-/,                           // Vue directives
  /^@/,                            // event handlers
  /^:/,                            // bound attributes
  /^\s*<!--.*-->\s*$/,             // HTML comments
  /^\s*<\/?/,                      // HTML tags
  /^(div|span|p|h[1-6]|ul|li|ol|a|button|input|label|form|table|tr|td|th|thead|tbody|img|svg|path|circle|rect|template|slot|component|transition|router-view|router-link)$/i,
  /^\s*$/,                          // whitespace only
  /^[{}()<>[\]|/\\:;,.'"`=+\-*&^%$#@!?~]+$/, // punctuation only
  /^['"].*['"],?$/,                 // JS string literals (in :class bindings etc.)
  /\?\s*['"]/,                      // ternary expressions (dynamic class bindings)
  /[a-z]-[a-z]/,                   // CSS-like tokens (bg-primary, text-zinc, etc.)
  /^[a-zA-Z]+Tab\s*===\s*['"]/,   // tab comparison: activeTab === 'team'
  /^\w+\.\w+\(/,                   // method calls: obj.method()
  /^\w+\s*\?\s*['"]/,             // ternary: var ? 'class'
  /^\w+\.map\(/,                   // array map operations
  /^value:\s/,                     // object literal: value: ...
  /^label:\s/,                     // object literal: label: ...
  /\$\{/,                          // template literals
  /^\?\s*t\(/,                     // translation function calls
  /^:\s*t\(/,                      // translation function calls
]

// Attributes that should be translated
const TRANSLATABLE_ATTRS = ['placeholder', 'title', 'aria-label', 'alt']

// Minimum word length to flag (single chars and short tokens are usually fine)
const MIN_TEXT_LENGTH = 2
const MIN_WORD_COUNT = 1

let totalIssues = 0
let filesWithIssues = 0

function isHardcodedText(text) {
  const trimmed = text.trim()
  if (trimmed.length < MIN_TEXT_LENGTH) return false
  if (IGNORE_PATTERNS.some(p => p.test(trimmed))) return false
  // Must contain at least one letter
  if (!/[a-zA-Z]/.test(trimmed)) return false
  // Skip if it's all lowercase single word (likely a CSS class or prop value)
  if (/^[a-z]+$/.test(trimmed) && trimmed.length < 8) return false
  return true
}

function extractTemplate(content) {
  // Find the root <template> tag and extract everything until the matching </template>
  // We need greedy matching because Vue files have nested <template v-if> etc.
  // Strategy: find first <template> and last </template> before <script
  const scriptStart = content.search(/<script[\s>]/)
  const templateSection = scriptStart > 0 ? content.substring(0, scriptStart) : content
  const openMatch = templateSection.match(/^<template[^>]*>/m)
  if (!openMatch) return null
  const startIdx = openMatch.index + openMatch[0].length
  const lastClose = templateSection.lastIndexOf('</template>')
  if (lastClose <= startIdx) return null
  const text = templateSection.substring(startIdx, lastClose)
  const startLine = content.substring(0, startIdx).split('\n').length
  return { text, startLine }
}

function checkFile(filePath) {
  const content = readFileSync(filePath, 'utf-8')
  const template = extractTemplate(content)
  if (!template) return

  const issues = []
  const lines = template.text.split('\n')

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const lineNum = template.startLine + i

    // Check for hardcoded attributes (placeholder="...", title="...", aria-label="...")
    for (const attr of TRANSLATABLE_ATTRS) {
      // Match attr="value" but NOT :attr="value" (bound) or v-bind:attr
      // Use a simpler approach: find all attr="..." then exclude ones preceded by : or v-bind:
      const attrRegex = new RegExp(`${attr}="([^"]+)"`, 'g')
      let attrMatch
      while ((attrMatch = attrRegex.exec(line)) !== null) {
        // Check if preceded by : or v-bind: (meaning it's already bound)
        const charBefore = attrMatch.index > 0 ? line[attrMatch.index - 1] : ''
        if (charBefore === ':') continue
        if (line.substring(Math.max(0, attrMatch.index - 7), attrMatch.index).includes('v-bind:')) continue
        const value = attrMatch[1]
        if (isHardcodedText(value)) {
          issues.push({
            line: lineNum,
            type: `hardcoded ${attr}`,
            text: value,
            suggestion: `:${attr}="$t('...')"`,
          })
        }
      }
    }

    // Check for text content between tags: >Text Here<
    // First strip all HTML tags (including their attributes) and Vue bindings
    const cleanLine = line
      .replace(/<[^>]+>/g, '|||TAG|||')          // strip HTML tags
      .replace(/\b\w+="[^"]*"/g, '')             // strip remaining attr="value"
      .replace(/\b\w+='[^']*'/g, '')             // strip remaining attr='value'
      .replace(/:[a-zA-Z-]+="[^"]*"/g, '')       // strip :bound="expr"
      .replace(/@[a-zA-Z.]+="[^"]*"/g, '')       // strip @event="handler"
    const textParts = cleanLine.split('|||TAG|||')
    for (const part of textParts) {
      const trimmed = part.trim()
      // Skip if contains {{ }} interpolation
      if (trimmed.includes('{{') || trimmed.includes('}}')) continue
      // Skip if it's a Vue expression or directive value
      if (trimmed.startsWith('$t(') || trimmed.startsWith('t(')) continue
      if (isHardcodedText(trimmed)) {
        const words = trimmed.split(/\s+/)
        // Flag if 2+ words, or 1 word that's clearly English (capitalized, 10+ chars)
        if (words.length >= 2 || (words.length === 1 && /^[A-Z]/.test(trimmed) && trimmed.length >= 10)) {
          issues.push({
            line: lineNum,
            type: 'hardcoded text',
            text: trimmed.substring(0, 80) + (trimmed.length > 80 ? '...' : ''),
          })
        }
      }
    }
  }

  if (issues.length > 0) {
    const relPath = relative(SRC_DIR, filePath)
    console.log(`\n\x1b[33m${relPath}\x1b[0m (${issues.length} issues)`)
    for (const issue of issues) {
      console.log(`  \x1b[90mL${issue.line}\x1b[0m  \x1b[31m${issue.type}\x1b[0m: "${issue.text}"${issue.suggestion ? `  \x1b[36m→ ${issue.suggestion}\x1b[0m` : ''}`)
    }
    totalIssues += issues.length
    filesWithIssues++
  }
}

function walkDir(dir) {
  try {
    const entries = readdirSync(dir)
    for (const entry of entries) {
      const fullPath = join(dir, entry)
      const stat = statSync(fullPath)
      if (stat.isDirectory()) {
        walkDir(fullPath)
      } else if (entry.endsWith('.vue')) {
        checkFile(fullPath)
      }
    }
  } catch {
    // Skip directories that don't exist
  }
}

console.log('🔍 Scanning Vue templates for hardcoded text...\n')
walkDir(VIEWS_DIR)
walkDir(COMPONENTS_DIR)

console.log(`\n${'─'.repeat(60)}`)
if (totalIssues > 0) {
  console.log(`\x1b[31m✖ Found ${totalIssues} hardcoded strings in ${filesWithIssues} files\x1b[0m`)
  console.log(`\x1b[90m  Replace with $t('key') and add keys to en.json + fr.json\x1b[0m`)
  process.exit(1)
} else {
  console.log(`\x1b[32m✓ No hardcoded text found in templates\x1b[0m`)
}
