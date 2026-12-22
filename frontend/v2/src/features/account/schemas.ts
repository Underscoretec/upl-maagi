import { z } from 'zod'

// Messages are i18n keys (FormMessage translates them).

/**
 * The backend keeps "+" and digits, and wants 10 to 15 of those characters
 * (internal/shared/domain/value_objects.go NewPhone): +225 07 12 34 56 78 is fine.
 */
export function isAccountPhone(value: string): boolean {
  if (!/^\+?[\d\s().-]+$/.test(value)) return false
  const kept = value.replace(/[^\d+]/g, '').length
  return kept >= 10 && kept <= 15
}

const personName = (required: string) =>
  z
    .string()
    .trim()
    .min(1, { error: required, abort: true })
    .max(100, { error: 'account.validation.nameTooLong' })

/**
 * Profile form. The backend ignores an empty phone, so one that is set cannot
 * be removed here: `hasPhone` (read at each check, as the saved profile can
 * change while the form is open) makes the field required in that case.
 */
export function profileSchema(hasPhone: () => boolean) {
  return z.object({
    firstName: personName('account.validation.firstNameRequired'),
    lastName: personName('account.validation.lastNameRequired'),
    phone: z
      .string()
      .trim()
      .refine((v) => v !== '' || !hasPhone(), { error: 'account.validation.phoneRequired' })
      .refine((v) => v === '' || isAccountPhone(v), { error: 'account.validation.phoneInvalid' }),
  })
}

export type ProfileInput = z.infer<ReturnType<typeof profileSchema>>
