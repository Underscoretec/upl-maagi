/**
 * Possible duplicates while an owner is typed: another owner of the agency with the same email or phone.
 * A reminder only (a shared contact alone is no reason to merge), so a failed lookup shows nothing.
 */
import { ref, watch, type Ref } from 'vue'
import { ownerService } from '@/services/ownerService'
import { partyName } from '@/utils/partyName'

export interface DuplicateMatch {
  id: string
  name: string
}

type OwnerRow = Record<string, unknown>

const EMAIL_RE = /\S+@\S+\.\S+/
const digits = (v: unknown): string => String(v ?? '').replace(/\D/g, '')

/** Owners whose email equals `email` (case-insensitive) or whose phone has the same digits as `phone`. */
export function exactMatches(rows: OwnerRow[], kind: 'email' | 'phone', value: string): DuplicateMatch[] {
  const wanted = kind === 'email' ? value.trim().toLowerCase() : digits(value)
  if (!wanted) return []
  return rows
    .filter((row) =>
      kind === 'email'
        ? String(row.email ?? '').trim().toLowerCase() === wanted
        : digits(row.phone) === wanted || digits(row.secondary_phone) === wanted,
    )
    .map((row) => ({ id: String(row.id), name: partyName(row) || String(row.email ?? '') }))
}

export function useOwnerDuplicates(email: Ref<string>, phone: Ref<string>, delayMs = 500) {
  const emailMatches = ref<DuplicateMatch[]>([])
  const phoneMatches = ref<DuplicateMatch[]>([])
  const timers: Partial<Record<'email' | 'phone', ReturnType<typeof setTimeout>>> = {}
  const generation = { email: 0, phone: 0 }

  async function lookup(kind: 'email' | 'phone', value: string, target: Ref<DuplicateMatch[]>) {
    const mine = ++generation[kind]
    const ready = kind === 'email' ? EMAIL_RE.test(value.trim()) : digits(value).length >= 6
    if (!ready) {
      target.value = []
      return
    }
    try {
      const result = await ownerService.getOwners({ search: value.trim(), limit: 10 })
      if (mine !== generation[kind]) return
      target.value = exactMatches(result.owners as unknown as OwnerRow[], kind, value)
    } catch {
      if (mine === generation[kind]) target.value = []
    }
  }

  watch(email, (v) => schedule('email', v))
  watch(phone, (v) => schedule('phone', v))

  function schedule(kind: 'email' | 'phone', value: string) {
    clearTimeout(timers[kind])
    timers[kind] = setTimeout(() => lookup(kind, value, kind === 'email' ? emailMatches : phoneMatches), delayMs)
  }

  return { emailMatches, phoneMatches }
}
