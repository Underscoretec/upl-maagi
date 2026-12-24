import { z } from 'zod'

import { phoneError } from '@/lib/phone'
import type { MemberChanges, TeamMember } from './types'

/**
 * The statuses the server accepts in an update. It refuses "invited", which the
 * old form offered too.
 */
export const EDITABLE_STATUSES = ['active', 'inactive', 'suspended', 'pending'] as const

const OWNER_ROLE = 'agency_owner'

/** The only active agency owner: locking them out would leave the agency without one. */
export function isLastOwner(member: TeamMember, members: TeamMember[]): boolean {
  const activeOwner = (m: TeamMember) =>
    !!m.account && m.status === 'active' && m.roles.some((role) => role.slug === OWNER_ROLE)
  return activeOwner(member) && !members.some((m) => m.id !== member.id && activeOwner(m))
}

export interface EditMemberForm {
  firstName: string
  lastName: string
  phone: string
  status: string
  roleIds: string[]
}

/** The old form's rules: both names, a status and, where roles can change, a role. */
export function editMemberSchema(originalPhone: string, rolesEditable: boolean) {
  const name = (error: string) => z.string().trim().min(1, error).max(100)
  return z.object({
    firstName: name('team.edit.validation.firstName'),
    lastName: name('team.edit.validation.lastName'),
    phone: z.string().superRefine((value, ctx) => {
      // An old number that was not touched is left as it is.
      if (value === originalPhone) return
      // The server cannot clear a number, only replace it.
      const message = value.trim() ? phoneError(value) : 'team.edit.validation.phoneKeep'
      if (message) ctx.addIssue({ code: 'custom', message })
    }),
    status: z.string().min(1, 'team.edit.validation.status'),
    roleIds: rolesEditable
      ? z.array(z.string()).min(1, 'team.edit.validation.role')
      : z.array(z.string()),
  })
}

export const sameSet = (a: string[], b: string[]) =>
  a.length === b.length && a.every((item) => b.includes(item))

/** What differs from the member, as the API takes it; empty when nothing does. */
export function memberChanges(
  member: TeamMember,
  form: EditMemberForm,
  /** Roles the signed-in user cannot give: they stay as they are. */
  keptRoleIds: string[],
): MemberChanges {
  const account = member.account
  if (!account) return {}
  const changes: MemberChanges = {}
  const firstName = form.firstName.trim()
  const lastName = form.lastName.trim()
  if (firstName !== account.firstName) changes.first_name = firstName
  if (lastName !== account.lastName) changes.last_name = lastName
  if (form.phone !== account.phone && form.phone.trim()) changes.phone = form.phone
  if (form.status !== member.status) changes.status = form.status
  const current = account.roles.map((role) => role.id)
  const wanted = [...new Set([...keptRoleIds, ...form.roleIds])]
  if (!sameSet(current, wanted)) {
    // The first role becomes the primary one: keep the current order.
    changes.role_ids = [
      ...current.filter((id) => wanted.includes(id)),
      ...wanted.filter((id) => !current.includes(id)),
    ]
  }
  return changes
}
