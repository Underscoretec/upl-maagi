/**
 * Normalizes a phone number by removing formatting characters
 * Keeps the + sign and digits only
 * Example: "+1 (986) 526-2538" -> "+19865262538"
 */
export function normalizePhoneNumber(phone: string): string {
  if (!phone) return phone

  // Remove all non-digit characters except +
  const cleaned = phone.replace(/[^\d+]/g, '')

  // Ensure it starts with + if it has a country code
  // If it doesn't start with + but has digits, keep as is (backend will handle)
  return cleaned
}

/**
 * Validates if a phone number is in a valid format
 * Checks if it has at least 10 digits after the + (if present)
 */
export function isValidPhoneNumber(phone: string): boolean {
  if (!phone) return false

  const normalized = normalizePhoneNumber(phone)

  // Must have at least 10 digits
  const digits = normalized.replace(/\+/g, '')
  return digits.length >= 10 && digits.length <= 15
}
