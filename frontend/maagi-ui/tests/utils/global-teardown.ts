/**
 * Global Test Teardown
 * 
 * Cleans up the testing environment after all tests complete.
 * Removes test data, clears authentication states, and generates reports.
 */

import { FullConfig } from '@playwright/test'
import fs from 'fs'
import path from 'path'

async function globalTeardown(config: FullConfig) {
  console.log('🧹 Starting global test cleanup...')
  
  try {
    // Clean up authentication files
    await cleanupAuthFiles()
    
    // Generate test summary report
    await generateTestSummary()
    
    console.log('✅ Global test cleanup completed successfully')
  } catch (error) {
    console.error('❌ Global test cleanup failed:', error)
    // Don't throw - cleanup failures shouldn't fail the test run
  }
}

async function cleanupAuthFiles() {
  console.log('🔑 Cleaning up authentication files...')
  
  const authDir = path.join(__dirname, '../fixtures/.auth')
  
  if (fs.existsSync(authDir)) {
    const authFiles = fs.readdirSync(authDir)
    
    for (const file of authFiles) {
      if (file.endsWith('.json')) {
        const filePath = path.join(authDir, file)
        fs.unlinkSync(filePath)
        console.log(`  🗑️  Removed auth file: ${file}`)
      }
    }
    
    // Remove the directory if empty
    try {
      fs.rmdirSync(authDir)
      console.log('  📁 Removed auth directory')
    } catch (error) {
      // Directory not empty or other error - that's ok
    }
  }
}

async function generateTestSummary() {
  console.log('📊 Generating test summary report...')
  
  const resultsDir = path.join(process.cwd(), 'test-results')
  const resultsFile = path.join(resultsDir, 'results.json')
  
  if (!fs.existsSync(resultsFile)) {
    console.log('  📋 No test results file found, skipping summary generation')
    return
  }
  
  try {
    const resultsData = JSON.parse(fs.readFileSync(resultsFile, 'utf8'))
    const summary = generateSummaryFromResults(resultsData)
    
    const summaryFile = path.join(resultsDir, 'summary.md')
    fs.writeFileSync(summaryFile, summary)
    
    console.log(`  📄 Test summary generated: ${summaryFile}`)
    console.log('  📈 Test Summary:')
    console.log(`    Total Tests: ${resultsData.stats?.total || 'N/A'}`)
    console.log(`    Passed: ${resultsData.stats?.passed || 'N/A'}`)
    console.log(`    Failed: ${resultsData.stats?.failed || 'N/A'}`)
    console.log(`    Skipped: ${resultsData.stats?.skipped || 'N/A'}`)
    
  } catch (error) {
    console.warn('  ⚠️  Failed to generate test summary:', error)
  }
}

function generateSummaryFromResults(results: any): string {
  const timestamp = new Date().toISOString()
  const stats = results.stats || {}
  
  const summary = `# E2E Test Summary Report

**Generated:** ${timestamp}

## Test Statistics

| Metric | Count |
|--------|-------|
| **Total Tests** | ${stats.total || 0} |
| **Passed** | ${stats.passed || 0} |
| **Failed** | ${stats.failed || 0} |
| **Skipped** | ${stats.skipped || 0} |
| **Duration** | ${formatDuration(stats.duration || 0)} |

## Test Categories

### Role-Based Authentication Tests
- System Admin Dashboard Access
- Agency Manager Portal Access  
- Property Manager Interface Access
- Financial Manager Dashboard Access
- Property Owner Portal Access
- Vendor/Service Provider Access
- Renter/Tenant Portal Access

### Adaptive UI Component Tests
- Permission Guard Visibility
- Role-Aware Component Behavior
- Navigation Menu Adaptation
- Responsive Design Validation

### Internationalization Tests
- Role-Specific Translation Loading
- Context-Aware Content Adaptation
- Multi-Language Support
- Fallback Behavior Validation

### Cross-Browser Compatibility
- Chrome Desktop & Mobile
- Firefox Desktop
- Safari Desktop & Mobile

## Performance Metrics

${generatePerformanceSection(results)}

## Accessibility Compliance

${generateAccessibilitySection(results)}

## Failed Tests

${generateFailedTestsSection(results)}

---

*This report was generated automatically by the MAAGI E2E test suite.*
`

  return summary
}

function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
  return `${(ms / 60000).toFixed(1)}m`
}

function generatePerformanceSection(results: any): string {
  // This would be populated with actual performance metrics from the test run
  return `
- Page Load Times: *To be implemented*
- Bundle Size Analysis: *To be implemented*  
- Memory Usage Validation: *To be implemented*
- Network Request Optimization: *To be implemented*
`
}

function generateAccessibilitySection(results: any): string {
  // This would be populated with actual accessibility test results
  return `
- WCAG 2.1 AA Compliance: *To be implemented*
- Screen Reader Compatibility: *To be implemented*
- Keyboard Navigation: *To be implemented*
- Color Contrast Validation: *To be implemented*
`
}

function generateFailedTestsSection(results: any): string {
  if (!results.suites) return '*No failed tests*'
  
  const failedTests: string[] = []
  
  function extractFailedTests(suite: any, suiteName = '') {
    if (suite.tests) {
      for (const test of suite.tests) {
        if (test.outcome === 'failed' || test.outcome === 'timedOut') {
          const fullName = suiteName ? `${suiteName} > ${test.title}` : test.title
          failedTests.push(`- **${fullName}**: ${test.outcome}`)
        }
      }
    }
    
    if (suite.suites) {
      for (const subSuite of suite.suites) {
        const subSuiteName = suiteName ? `${suiteName} > ${subSuite.title}` : subSuite.title
        extractFailedTests(subSuite, subSuiteName)
      }
    }
  }
  
  for (const suite of results.suites) {
    extractFailedTests(suite, suite.title)
  }
  
  return failedTests.length > 0 ? failedTests.join('\n') : '*No failed tests*'
}

export default globalTeardown