/**
 * The tax overview (property tax redesign): the year the tax screens open on. The overview's figures come from the
 * register rows (utils/taxScreens.ts), so the overview, the tax files and the register always agree.
 */

/** The year the screens open on: the latest opened year up to this one, else this year. */
export function defaultYear(opened: number[], now = new Date()): number {
  const y = now.getFullYear()
  const past = opened.filter((x) => x <= y).sort((a, b) => b - a)
  return past[0] ?? y
}
