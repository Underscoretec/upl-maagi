/**
 * Validates if a string is a valid UUID format
 * @param id - The string to validate
 * @returns true if the string is a valid UUID, false otherwise
 */
export function isValidUUID(id: string | undefined | null): boolean {
  if (!id || typeof id !== 'string') {
    return false
  }

  // UUID v4 format: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
  // where x is any hexadecimal digit and y is one of 8, 9, A, or B
  const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
  return uuidRegex.test(id)
}

/**
 * Validates if a string is a valid UUID and throws an error if not
 * @param id - The string to validate
 * @param fieldName - The name of the field for error messages (default: "ID")
 * @returns The validated ID
 * @throws Error if the ID is not a valid UUID
 */
export function validateUUID(id: string | undefined | null, fieldName: string = 'ID'): string {
  if (!isValidUUID(id)) {
    throw new Error(`Invalid ${fieldName}: expected a valid UUID, got "${id}"`)
  }
  return id as string
}
