import { test, expect } from '@playwright/test'

test.describe('MAAGI Application Complete Walkthrough', () => {
  test('Complete application tour with screenshots', async ({ page }) => {
    // Set viewport for consistent screenshots
    await page.setViewportSize({ width: 1920, height: 1080 })
    
    // 1. LOGIN SCREEN
    await page.goto('http://localhost:5174/')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/01-login-screen.png', fullPage: true })
    
    // 2. PERFORM LOGIN
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.screenshot({ path: 'walkthrough/02-login-filled.png', fullPage: true })
    
    await page.click('button[type="submit"]')
    await page.waitForTimeout(2000)
    
    // 3. DASHBOARD
    await page.waitForSelector('text=Dashboard', { timeout: 10000 })
    await page.screenshot({ path: 'walkthrough/03-dashboard.png', fullPage: true })
    
    // 4. PROPERTIES LIST
    await page.click('text=Properties')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/04-properties-list.png', fullPage: true })
    
    // 5. PROPERTY DETAILS (click first property if exists)
    const propertyCards = await page.$$('.property-card')
    if (propertyCards.length > 0) {
      await propertyCards[0].click()
      await page.waitForTimeout(2000)
      await page.screenshot({ path: 'walkthrough/05-property-details.png', fullPage: true })
      await page.goBack()
      await page.waitForTimeout(1000)
    }
    
    // 6. ADD PROPERTY
    await page.click('text=Add Property')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/06-add-property.png', fullPage: true })
    
    // Scroll down to show more of the form
    await page.evaluate(() => window.scrollBy(0, 500))
    await page.waitForTimeout(1000)
    await page.screenshot({ path: 'walkthrough/06b-add-property-scrolled.png', fullPage: true })
    
    // 7. PROPERTY SEARCH
    await page.click('a[href*="/properties/search"]')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/07-property-search.png', fullPage: true })
    
    // 8. ANALYTICS
    await page.click('text=Analytics')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/08-analytics-dashboard.png', fullPage: true })
    
    // Scroll to show charts
    await page.evaluate(() => window.scrollBy(0, 500))
    await page.waitForTimeout(1000)
    await page.screenshot({ path: 'walkthrough/08b-analytics-charts.png', fullPage: true })
    
    // 9. USERS
    await page.click('text=Users')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/09-users-list.png', fullPage: true })
    
    // 10. ADD USER
    const addUserBtn = await page.$('text=Add User')
    if (addUserBtn) {
      await addUserBtn.click()
      await page.waitForTimeout(2000)
      await page.screenshot({ path: 'walkthrough/10-add-user.png', fullPage: true })
    }
    
    // 11. ROLES
    await page.click('text=Roles')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/11-roles-list.png', fullPage: true })
    
    // 12. PROPERTY TAX
    await page.click('text=Property Tax')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/12-property-tax.png', fullPage: true })
    
    // Click on Tax Notices sub-menu if exists
    const taxNotices = await page.$('text=Tax Notices')
    if (taxNotices) {
      await taxNotices.click()
      await page.waitForTimeout(2000)
      await page.screenshot({ path: 'walkthrough/12b-tax-notices.png', fullPage: true })
    }
    
    // 13. REPORTS
    await page.click('text=Reports')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/13-reports.png', fullPage: true })
    
    // 14. SETTINGS
    await page.click('text=Settings')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/14-settings.png', fullPage: true })
    
    // 15. SECURITY (if available)
    const securityLink = await page.$('text=Security')
    if (securityLink) {
      await securityLink.click()
      await page.waitForTimeout(2000)
      await page.screenshot({ path: 'walkthrough/15-security.png', fullPage: true })
    }
    
    // 16. USER PROFILE (click on user menu)
    const userMenu = await page.$('[aria-label*="User menu"]')
    if (userMenu) {
      await userMenu.click()
      await page.waitForTimeout(1000)
      await page.screenshot({ path: 'walkthrough/16-user-menu.png', fullPage: true })
      
      // Click Profile if available
      const profileLink = await page.$('text=Profile')
      if (profileLink) {
        await profileLink.click()
        await page.waitForTimeout(2000)
        await page.screenshot({ path: 'walkthrough/17-user-profile.png', fullPage: true })
      }
    }
    
    // 17. MOBILE VIEW - Show responsive design
    await page.setViewportSize({ width: 375, height: 812 }) // iPhone X size
    await page.goto('http://localhost:5174/dashboard')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/18-mobile-dashboard.png', fullPage: true })
    
    // Mobile menu
    const mobileMenu = await page.$('[aria-label*="menu"]')
    if (mobileMenu) {
      await mobileMenu.click()
      await page.waitForTimeout(1000)
      await page.screenshot({ path: 'walkthrough/19-mobile-menu.png', fullPage: true })
    }
    
    // 18. TABLET VIEW
    await page.setViewportSize({ width: 768, height: 1024 }) // iPad size
    await page.goto('http://localhost:5174/properties')
    await page.waitForTimeout(2000)
    await page.screenshot({ path: 'walkthrough/20-tablet-properties.png', fullPage: true })
    
    console.log('✅ Walkthrough completed! Screenshots saved in walkthrough/ directory')
  })
})