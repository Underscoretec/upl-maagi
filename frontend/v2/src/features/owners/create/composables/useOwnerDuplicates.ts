import { ref, watch, type Ref } from 'vue'
import { watchDebounced } from '@vueuse/core'

import { listOwners } from '../../api'
import { ownerDisplayName } from '../../display'
import type { ApiOwner } from '../../types'

export interface DuplicateMatch {
  id: string
  name: string
}

const EMAIL = /\S+@\S+\.\S+/
const digits = (value: unknown) => String(value ?? '').replace(/\D/g, '')

/** Owners whose email is the same (case aside), or whose phone has the same digits. */
export function exactMatches(rows: ApiOwner[], kind: 'email' | 'phone', value: string) {
  const wanted = kind === 'email' ? value.trim().toLowerCase() : digits(value)
  if (!wanted) return []
  return rows
    .filter((row) =>
      kind === 'email'
        ? (row.email ?? '').trim().toLowerCase() === wanted
        : digits(row.phone) === wanted || digits(row.secondary_phone) === wanted,
    )
    .map((row) => ({ id: row.id, name: ownerDisplayName(row) }))
}

/**
 * Another owner of the agency with the same email or phone, while the new one
 * is typed (maagi-ui's useOwnerDuplicates). Only a reminder: a shared contact
 * is no reason to stop, so a failed lookup shows nothing.
 */
export function useOwnerDuplicates(
  email: Readonly<Ref<string>>,
  phone: Readonly<Ref<string>>,
  delay = 500,
) {
  const emailMatches = ref<DuplicateMatch[]>([])
  const phoneMatches = ref<DuplicateMatch[]>([])
  const turn = { email: 0, phone: 0 }

  async function lookup(kind: 'email' | 'phone', value: string, target: Ref<DuplicateMatch[]>) {
    const mine = ++turn[kind]
    const ready = kind === 'email' ? EMAIL.test(value.trim()) : digits(value).length >= 6
    if (!ready) {
      target.value = []
      return
    }
    try {
      const page = await listOwners({ page: 1, search: value.trim() })
      if (mine === turn[kind]) target.value = exactMatches(page.items, kind, value)
    } catch {
      if (mine === turn[kind]) target.value = []
    }
  }

  watchDebounced(email, (v) => lookup('email', v, emailMatches), { debounce: delay })
  watchDebounced(phone, (v) => lookup('phone', v, phoneMatches), { debounce: delay })
  // A cleared field hides its notice at once.
  watch(email, (v) => !v && (emailMatches.value = []))
  watch(phone, (v) => !v && (phoneMatches.value = []))

  return { emailMatches, phoneMatches }
}
