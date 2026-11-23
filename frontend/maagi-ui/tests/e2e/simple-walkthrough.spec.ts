import { test, expect } from '@playwright/test'

test.describe('MAAGI App Visual Walkthrough', () => {
  test('Capture all main screens', async ({ page }) => {
    // Set viewport for consistent screenshots
    await page.setViewportSize({ width: 1920, height: 1080 })
    
    console.log('📸 Starting MAAGI Application Walkthrough...')
    
    // 1. LOGIN SCREEN
    console.log('1. Navigating to Login...')
    await page.goto('http://localhost:5174/login')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/01-login-screen.png', fullPage: true })
    
    // 2. SIMPLE LOGIN (for demo mode)
    console.log('2. Logging in with demo credentials...')
    await page.goto('http://localhost:5174/simple-login')
    await page.waitForTimeout(1000)
    
    // Fill demo credentials
    const emailInput = await page.$('input[placeholder*="email" i], input[type="email"], input[name="email"]')
    if (emailInput) {
      await emailInput.fill('admin@maagi-demo.com')
    }
    
    const passwordInput = await page.$('input[placeholder*="password" i], input[type="password"], input[name="password"]')
    if (passwordInput) {
      await passwordInput.fill('password123')
    }
    
    await page.screenshot({ path: 'walkthrough/02-login-filled.png', fullPage: true })
    
    // Submit login
    const submitButton = await page.$('button[type="submit"], button:has-text("Login"), button:has-text("Sign In")')
    if (submitButton) {
      await submitButton.click()
      await page.waitForTimeout(3000)
    }
    
    // 3. DASHBOARD
    console.log('3. Dashboard...')
    await page.goto('http://localhost:5174/dashboard')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/03-dashboard.png', fullPage: true })
    
    // 4. PROPERTIES LIST
    console.log('4. Properties List...')
    await page.goto('http://localhost:5174/properties')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/04-properties-list.png', fullPage: true })
    
    // 5. ADD PROPERTY FORM
    console.log('5. Add Property Form...')
    await page.goto('http://localhost:5174/properties/new')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/05-add-property.png', fullPage: true })
    
    // Scroll to show more form fields
    await page.evaluate(() => window.scrollBy(0, 600))
    await page.waitForTimeout(1000)
    await page.screenshot({ path: 'walkthrough/05b-add-property-more.png', fullPage: true })
    
    // 6. PROPERTY SEARCH
    console.log('6. Property Search...')
    await page.goto('http://localhost:5174/properties/search')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/06-property-search.png', fullPage: true })
    
    // 7. ANALYTICS DASHBOARD
    console.log('7. Analytics Dashboard...')
    await page.goto('http://localhost:5174/analytics')
    await page.waitForTimeout(3000) // Extra time for charts to render
    await page.screenshot({ path: 'walkthrough/07-analytics.png', fullPage: true })
    
    // Scroll to show more charts
    await page.evaluate(() => window.scrollBy(0, 700))
    await page.waitForTimeout(1000)
    await page.screenshot({ path: 'walkthrough/07b-analytics-charts.png', fullPage: true })
    
    // 8. USERS MANAGEMENT
    console.log('8. Users Management...')
    await page.goto('http://localhost:5174/users')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/08-users-list.png', fullPage: true })
    
    // 9. ADD USER FORM
    console.log('9. Add User Form...')
    await page.goto('http://localhost:5174/users/new')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/09-add-user.png', fullPage: true })
    
    // 10. ROLES MANAGEMENT
    console.log('10. Roles Management...')
    await page.goto('http://localhost:5174/roles')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/10-roles.png', fullPage: true })
    
    // 11. PROPERTY TAX DASHBOARD
    console.log('11. Property Tax Dashboard...')
    await page.goto('http://localhost:5174/property-tax')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/11-property-tax.png', fullPage: true })
    
    // 12. TAX NOTICES
    console.log('12. Tax Notices...')
    await page.goto('http://localhost:5174/property-tax/notices')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/12-tax-notices.png', fullPage: true })
    
    // 13. TAX PAYMENTS
    console.log('13. Tax Payments...')
    await page.goto('http://localhost:5174/property-tax/payments')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/13-tax-payments.png', fullPage: true })
    
    // 14. REPORTS
    console.log('14. Reports...')
    await page.goto('http://localhost:5174/reports')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/14-reports.png', fullPage: true })
    
    // 15. SETTINGS
    console.log('15. Settings...')
    await page.goto('http://localhost:5174/settings')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/15-settings.png', fullPage: true })
    
    // 16. SECURITY DASHBOARD
    console.log('16. Security Dashboard...')
    await page.goto('http://localhost:5174/security')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/16-security.png', fullPage: true })
    
    // 17. USER PROFILE
    console.log('17. User Profile...')
    await page.goto('http://localhost:5174/profile')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/17-profile.png', fullPage: true })
    
    // RESPONSIVE VIEWS
    console.log('18. Mobile View (iPhone)...')
    await page.setViewportSize({ width: 375, height: 812 })
    await page.goto('http://localhost:5174/dashboard')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/18-mobile-dashboard.png', fullPage: true })
    
    // Mobile properties
    await page.goto('http://localhost:5174/properties')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/19-mobile-properties.png', fullPage: true })
    
    console.log('20. Tablet View (iPad)...')
    await page.setViewportSize({ width: 768, height: 1024 })
    await page.goto('http://localhost:5174/dashboard')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/20-tablet-dashboard.png', fullPage: true })
    
    // Tablet analytics
    await page.goto('http://localhost:5174/analytics')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/21-tablet-analytics.png', fullPage: true })
    
    console.log('✅ Walkthrough completed successfully!')
    console.log('📁 Screenshots saved in walkthrough/ directory')
  })
})