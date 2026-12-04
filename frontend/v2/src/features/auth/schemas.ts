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

export type IdentifierInput = z.infer<typeof identifierSchema>
export type PasswordInput = z.infer<typeof passwordSchema>
