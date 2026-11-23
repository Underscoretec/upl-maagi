import { test, expect } from '@playwright/test'

test.describe('Properties Final Check', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to app and let it auto-initialize with demo session
    await page.goto('/')
    await page.waitForTimeout(1000)
  })

  test('Properties List renders with content', async ({ page }) => {
    await page.goto('/properties')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/properties-list-final.png', fullPage: true })
    
    // Check for page title
    const title = await page.locator('h1').textContent()
    console.log('Page title:', title)
    
    // Check for any visible text that indicates the page is working
    const visibleText = await page.locator('body').textContent()
    console.log('Has "Properties" text:', visibleText?.includes('Properties'))
    
    // Check if we're redirected to login
    const isLoginPage = page.url().includes('/login')
    console.log('Is login page:', isLoginPage)
    
    // Check for main layout elements
    const hasSidebar = await page.locator('[class*="sidebar"], aside').count() > 0
    const hasMainContent = await page.locator('main, [class*="main-content"]').count() > 0
    console.log('Has sidebar:', hasSidebar)
    console.log('Has main content:', hasMainContent)
    
    expect(visibleText).toContain('Properties')
    expect(isLoginPage).toBe(false)
  })

  test('Properties Create renders with form', async ({ page }) => {
    await page.goto('/properties/create')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/properties-create-final.png', fullPage: true })
    
    // Check for page title
    const title = await page.locator('h1').textContent()
    console.log('Page title:', title)
    
    // Check for any visible text
    const visibleText = await page.locator('body').textContent()
    console.log('Has "Create" or "Add" text:', visibleText?.includes('Create') || visibleText?.includes('Add'))
    
    // Look for any form-like elements
    const hasInputs = await page.locator('input, textarea, select').count()
    console.log('Number of form inputs:', hasInputs)
    
    // Check if we're redirected to login
    const isLoginPage = page.url().includes('/login')
    console.log('Is login page:', isLoginPage)
    
    expect(visibleText).toMatch(/Create|Add/)
    expect(isLoginPage).toBe(false)
  })
})