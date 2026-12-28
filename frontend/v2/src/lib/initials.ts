/**
 * "Awa Koné" → "AK": up to two initials for an avatar, "?" when there is no
 * name. Words that do not start with a letter or digit ("&", "–") are skipped:
 * "Iyer & Menon Associates" → "IM".
 */
export function initialsOf(name: string | null | undefined): string {
  const letters = (name ?? '')
    .trim()
    .split(/\s+/)
    .filter((word) => /^[\p{L}\p{N}]/u.test(word))
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join('')
  return letters || '?'
}
