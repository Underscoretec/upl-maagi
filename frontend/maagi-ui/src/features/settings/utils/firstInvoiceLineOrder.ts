/**
 * Pure helpers for the first-invoice line order (registry knob
 * `billing.first_payment.line_order`).
 *
 * Backend rules: listed codes come first in list order, unlisted lines follow in
 * their default order, and custom fees / discounts (`custom_fee_*`,
 * `custom_discount_*`) are always last and are not orderable.
 */

export const LINE_ORDER_KEY = 'billing.first_payment.line_order'

/** Custom one-time lines are pinned to the end and cannot be reordered. */
export function isOrderableLineCode(code: string): boolean {
  return !code.startsWith('custom_fee_') && !code.startsWith('custom_discount_')
}

/** The orderable codes of a list of lines, in their current order (duplicates dropped). */
export function orderableCodes(lines: ReadonlyArray<{ code: string }>): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const l of lines) {
    if (isOrderableLineCode(l.code) && !seen.has(l.code)) {
      seen.add(l.code)
      out.push(l.code)
    }
  }
  return out
}

/** Move the item at `index` by `delta` positions (clamped). Returns a new array. */
export function moveLine(codes: readonly string[], index: number, delta: number): string[] {
  const next = [...codes]
  if (index < 0 || index >= next.length) return next
  const target = Math.max(0, Math.min(next.length - 1, index + delta))
  if (target === index) return next
  const [item] = next.splice(index, 1)
  next.splice(target, 0, item)
  return next
}

/** Drag-and-drop reorder: take the item at `from` and drop it at position `to`. */
export function reorderLines(codes: readonly string[], from: number, to: number): string[] {
  const next = [...codes]
  if (from < 0 || from >= next.length || to < 0 || to >= next.length || from === to) return next
  const [item] = next.splice(from, 1)
  next.splice(to, 0, item)
  return next
}

/**
 * Arrange `rows` by `order`: orderable rows follow `order` (rows missing from it
 * keep their relative position after the listed ones), custom rows stay last in
 * their original order.
 */
export function applyLineOrder<T extends { code: string }>(
  rows: readonly T[],
  order: readonly string[] | null | undefined
): T[] {
  const orderable = rows.filter((r) => isOrderableLineCode(r.code))
  const custom = rows.filter((r) => !isOrderableLineCode(r.code))
  const rank = new Map<string, number>()
  ;(order ?? []).forEach((c, i) => {
    if (!rank.has(c)) rank.set(c, i)
  })
  const listed = orderable.filter((r) => rank.has(r.code)).sort((a, b) => rank.get(a.code)! - rank.get(b.code)!)
  const unlisted = orderable.filter((r) => !rank.has(r.code))
  return [...listed, ...unlisted, ...custom]
}

export function sameOrder(a: readonly string[], b: readonly string[]): boolean {
  return a.length === b.length && a.every((c, i) => c === b[i])
}

/** The value to persist: the orderable codes only, in display order. */
export function buildLineOrderValue(codes: readonly string[]): string[] {
  return codes.filter(isOrderableLineCode)
}

/** The value that resets to the default order. */
export function resetLineOrderValue(): string[] {
  return []
}

/** Read the knob value defensively (`[]`, null or a non-array all mean "default order"). */
export function parseLineOrder(value: unknown): string[] {
  return Array.isArray(value) ? value.filter((v): v is string => typeof v === 'string') : []
}
