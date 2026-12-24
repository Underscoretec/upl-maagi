import { z } from 'zod'

/** The old dialog's rule for an address. */
const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export const isEmail = (entry: string) => EMAIL.test(entry)

/** What was typed or pasted, one entry each. */
export const splitEntries = (input: string) => input.split(/[\s,;]+/).filter(Boolean)

/**
 * The addresses typed, one per line or separated by commas, semicolons or
 * spaces: lower case, each once. What is not an address is returned too, so it
 * can be shown instead of dropped in silence.
 */
export function parseEmails(input: string): { valid: string[]; rejected: string[] } {
  const entries = [...new Set(splitEntries(input))]
  const valid = entries.filter((entry) => EMAIL.test(entry)).map((entry) => entry.toLowerCase())
  return {
    valid: [...new Set(valid)],
    rejected: entries.filter((entry) => !EMAIL.test(entry)),
  }
}

export interface InvitePerson {
  email: string
  /** Asked as the old dialog did; the server does not take them yet. */
  firstName: string
  lastName: string
  role: string
  locale: string
}

/** What the four steps fill in. */
export interface InviteForm {
  emails: string
  message: string
  people: InvitePerson[]
}

export const INVITE_STEPS = ['emails', 'roles', 'message', 'review'] as const
export type InviteStep = (typeof INVITE_STEPS)[number]

/** What each step checks before the next one. */
export const inviteSchemas = {
  emails: z.object({
    emails: z
      .string()
      .refine(
        (value) => parseEmails(value).valid.length > 0,
        'team.inviteDialog.validation.emails',
      ),
  }),
  roles: z.object({
    people: z.array(z.object({ role: z.string().min(1, 'team.inviteDialog.validation.role') })),
  }),
  message: z.object({}),
  review: z.object({}),
} satisfies Record<InviteStep, z.ZodType>

/** Why one address was refused, from the server's English reason. */
export function inviteFailureKey(reason: string): string {
  const text = reason.toLowerCase()
  if (text.includes('pending invitation already exists')) return 'team.inviteDialog.failure.invited'
  if (text.includes('already exists')) return 'team.inviteDialog.failure.exists'
  if (text.includes('role') && text.includes('not found')) return 'team.inviteDialog.failure.role'
  return 'team.inviteDialog.failure.generic'
}
