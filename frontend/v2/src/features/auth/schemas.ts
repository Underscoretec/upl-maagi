import { z } from 'zod'

// Messages are i18n keys; FormMessage translates them, so errors already on
// screen follow a language switch.

const emailFormat = z.email()

/** +225 07 12 34 56 78, 0712345678, (07) 12-34-56-78: 8 to 15 digits. */
export function isPhoneNumber(value: string): boolean {
  if (!/^\+?[\d\s().-]+$/.test(value)) return false
  const digits = value.replace(/\D/g, '').length
  return digits >= 8 && digits <= 15
}

export function isEmail(value: string): boolean {
  return emailFormat.safeParse(value).success
}

/** Step 1: email or phone number (POST /auth/discover takes either). */
export const identifierSchema = z.object({
  identifier: z
    .string()
    .trim()
    .min(1, { error: 'auth.validation.identifierRequired', abort: true })
    .refine((v) => isEmail(v) || isPhoneNumber(v), {
      error: 'auth.validation.identifierInvalid',
    }),
})

/** Step 2: password. The API's LoginRequest only requires it to be present. */
export const passwordSchema = z.object({
  password: z.string().min(1, { error: 'auth.validation.passwordRequired' }),
})

/**
 * A password the person chooses (invitation, reset). 8 characters minimum:
 * the invitation API's rule (reset accepts 6; we ask the same everywhere).
 * At most 72 bytes: the backend hashes with bcrypt, which refuses longer.
 */
export const PASSWORD_MIN_LENGTH = 8
const PASSWORD_MAX_BYTES = 72

const newPassword = z
  .string()
  .min(PASSWORD_MIN_LENGTH, { error: 'auth.validation.passwordTooShort', abort: true })
  .refine((v) => new TextEncoder().encode(v).length <= PASSWORD_MAX_BYTES, {
    error: 'auth.validation.passwordTooLong',
  })

const confirmation = z.string().min(1, { error: 'auth.validation.confirmRequired' })

const passwordsMatch = (v: { password: string; confirmPassword: string }) =>
  v.password === v.confirmPassword
const mismatch = { error: 'auth.validation.passwordMismatch', path: ['confirmPassword'] }

const personName = (required: string) =>
  z.string().trim().min(1, { error: required, abort: true }).max(100, {
    error: 'auth.validation.nameTooLong',
  })

/** Forgot password: the account's email (the reset API takes an email only). */
export const forgotPasswordSchema = z.object({
  email: z
    .string()
    .trim()
    .min(1, { error: 'auth.validation.emailRequired', abort: true })
    .refine(isEmail, { error: 'auth.validation.emailInvalid' }),
})

/** Reset password: the new one, typed twice. */
export const resetPasswordSchema = z
  .object({ password: newPassword, confirmPassword: confirmation })
  .refine(passwordsMatch, mismatch)

/** Accept an invitation with a new account: names and a password. */
export const acceptInvitationSchema = z
  .object({
    firstName: personName('auth.validation.firstNameRequired'),
    lastName: personName('auth.validation.lastNameRequired'),
    password: newPassword,
    confirmPassword: confirmation,
  })
  .refine(passwordsMatch, mismatch)

export type IdentifierInput = z.infer<typeof identifierSchema>
export type PasswordInput = z.infer<typeof passwordSchema>
