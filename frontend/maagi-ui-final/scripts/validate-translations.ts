/**
 * Script to validate translation keys consistency
 * Run this in CI/CD or as part of the build process
 */

import { validateTranslations } from '../src/i18n/validate.ts'

const result = validateTranslations()

if (!result.valid) {
  console.error(' Translation validation failed!')
  result.errors.forEach((error) => console.error(error))
  process.exit(1)
} else {
  console.log(' All translations are consistent')
  process.exit(0)
}
