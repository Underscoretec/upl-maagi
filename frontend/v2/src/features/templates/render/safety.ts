/*
 * The checks the backend runs on a template every time it makes a document
 * (rendering_service.go RenderTemplateToHTML → security_validator.go
 * ValidateSyntax and the "critical" part of ValidateTemplate). A template that
 * fails them saves fine but then makes no document at all, so the editor runs
 * them before saving. Same rules, same order, same quirks (the "../" rule is
 * written as the literal text "\.\./").
 */

import { withCss } from './runtime'

export type TemplateProblem =
  | { kind: 'braces'; open: number; close: number }
  | { kind: 'unclosedTag'; tag: string; balance: number }
  | { kind: 'blockedText'; text: string }
  | { kind: 'blockedHelper'; helper: string }

const BLOCKED_TEXT = [
  '<script',
  '<iframe',
  '<embed',
  '<object',
  '<applet',
  'javascript:',
  'onerror=',
  'onload=',
  'onclick=',
  'onmouseover=',
  'onfocus=',
]
const BLOCKED_HELPERS = ['exec', 'eval', 'system', 'readFile', 'writeFile', 'require', 'import']
const FILE_PATTERNS = ['\\.\\./', '/etc/', '/proc/', 'C:\\\\', 'file://']
const SELF_CLOSING = new Set([
  'br',
  'hr',
  'img',
  'input',
  'meta',
  'link',
  'path',
  'circle',
  'ellipse',
  'line',
  'rect',
  'polyline',
  'polygon',
  'use',
  'image',
  'stop',
])

const count = (text: string, part: string) => text.split(part).length - 1

/** What the backend would refuse in this template (its HTML with the CSS put in). */
export function templateProblems(html: string, css = ''): TemplateProblem[] {
  const template = withCss(html, css)
  const problems: TemplateProblem[] = []

  const open = count(template, '{{')
  const close = count(template, '}}')
  if (open !== close) problems.push({ kind: 'braces', open, close })

  const balance = new Map<string, number>()
  for (const match of template.matchAll(/<([a-zA-Z][a-zA-Z0-9]*)[^>]*>/g)) {
    const tag = match[1]!.toLowerCase()
    if (!SELF_CLOSING.has(tag)) balance.set(tag, (balance.get(tag) ?? 0) + 1)
  }
  for (const match of template.matchAll(/<\/([a-zA-Z][a-zA-Z0-9]*)>/g)) {
    const tag = match[1]!.toLowerCase()
    if (!SELF_CLOSING.has(tag)) balance.set(tag, (balance.get(tag) ?? 0) - 1)
  }
  for (const [tag, value] of balance) {
    if (value !== 0) problems.push({ kind: 'unclosedTag', tag, balance: value })
  }

  const lower = template.toLowerCase()
  for (const text of BLOCKED_TEXT) {
    if (lower.includes(text)) problems.push({ kind: 'blockedText', text })
  }
  for (const helper of BLOCKED_HELPERS) {
    if (template.includes(`{{${helper}`)) problems.push({ kind: 'blockedHelper', helper })
  }
  for (const text of FILE_PATTERNS) {
    if (template.includes(text)) problems.push({ kind: 'blockedText', text })
  }
  return problems
}
