/**
 * Cleanup Teardown for E2E Tests
 *
 * Cleans up test data and authentication states after all tests complete.
 */

import { test as teardown } from '@playwright/test'
import fs from 'fs'
import path from 'path'
import { fileURLToPath } from 'url'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)


teardown('cleanup test data', async ({}) => {
  console.log('🧹 Starting test cleanup...')

  // Clean up authentication files
  const authDir = path.join(__dirname, '../fixtures/.auth')

  if (fs.existsSync(authDir)) {
    const files = fs.readdirSync(authDir)

    for (const file of files) {
      if (file.endsWith('.json')) {
        const filePath = path.join(authDir, file)
        try {
          fs.unlinkSync(filePath)
          console.log(`  🗑️  Removed auth file: ${file}`)
        } catch (error) {
          console.warn(`  ⚠️  Failed to remove ${file}:`, error)
        }
      }
    }

    // Try to remove the directory
    try {
      fs.rmdirSync(authDir)
      console.log('  📁 Removed auth directory')
    } catch (error) {
      // Directory not empty or permission issue - that's okay
    }
  }

  // Clean up any test artifacts
  const testResultsDir = path.join(process.cwd(), 'test-results')
  if (fs.existsSync(testResultsDir)) {
    console.log('  📊 Test results preserved for review')
  }

  console.log('✅ Test cleanup completed')
})
