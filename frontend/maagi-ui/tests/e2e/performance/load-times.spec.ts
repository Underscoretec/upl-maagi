/**
 * Performance Testing - Load Times
 * 
 * Tests page load performance across different user roles and scenarios.
 * Validates that role-based features don't negatively impact performance.
 */

import { test, expect } from '@playwright/test'
import { BasePage } from '../../utils/page-objects'

test.describe('Page Load Performance', () => {
  
  test('should load admin dashboard within performance budget', async ({ page }) => {
    // Set up admin user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-admin-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'ADMIN_DASHBOARD',
        roles: ['system_admin'],
        permissions: ['*']
      }))
    })
    
    // Measure performance
    const startTime = Date.now()
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Wait for role-specific content to load
    await expect(page.locator('text=System Administration')).toBeVisible({ timeout: 10000 })
    
    const loadTime = Date.now() - startTime
    
    console.log(`Admin dashboard load time: ${loadTime}ms`)
    
    // Performance budget: Admin dashboard should load within 3 seconds
    expect(loadTime).toBeLessThan(3000)
    
    // Verify core web vitals using Performance API
    const performanceMetrics = await page.evaluate(() => {
      return {
        navigationStart: performance.timing.navigationStart,
        domContentLoaded: performance.timing.domContentLoadedEventEnd,
        loadComplete: performance.timing.loadEventEnd
      }
    })
    
    const domContentLoadedTime = performanceMetrics.domContentLoaded - performanceMetrics.navigationStart
    const fullLoadTime = performanceMetrics.loadComplete - performanceMetrics.navigationStart
    
    console.log(`DOM Content Loaded: ${domContentLoadedTime}ms`)
    console.log(`Full Load Time: ${fullLoadTime}ms`)
    
    // DOM should be ready quickly
    expect(domContentLoadedTime).toBeLessThan(1500)
  })

  test('should load renter portal efficiently', async ({ page }) => {
    // Set up renter user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter'],
        permissions: ['maintenance:read', 'communication:read']
      }))
    })
    
    const startTime = Date.now()
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Wait for renter-specific content
    await expect(page.locator('text=Resident Home, text=Maintenance')).toBeVisible({ timeout: 8000 })
    
    const loadTime = Date.now() - startTime
    
    console.log(`Renter portal load time: ${loadTime}ms`)
    
    // Renter portal should be faster (less complex interface)
    expect(loadTime).toBeLessThan(2500)
  })

  test('should handle role switching without significant performance impact', async ({ page }) => {
    // Set up multi-role user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-multi-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager', 'property_owner'],
        activeRole: 'property_manager'
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Measure initial load
    const initialLoadStart = Date.now()
    await expect(page.locator('text=Property Management')).toBeVisible({ timeout: 8000 })
    const initialLoadTime = Date.now() - initialLoadStart
    
    console.log(`Initial role load time: ${initialLoadTime}ms`)
    
    // Switch roles if possible
    const roleSwitcher = page.locator('[data-testid="role-switcher"], .role-switcher')
    if (await roleSwitcher.isVisible()) {
      const switchStart = Date.now()
      
      await roleSwitcher.click()
      await page.click('text=Property Owner')
      
      // Wait for role switch to complete
      await expect(page.locator('text=Property Owner, text=My Properties')).toBeVisible({ timeout: 5000 })
      
      const switchTime = Date.now() - switchStart
      console.log(`Role switch time: ${switchTime}ms`)
      
      // Role switching should be fast (< 1 second)
      expect(switchTime).toBeLessThan(1000)
    }
  })

  test('should maintain performance with language switching', async ({ page }) => {
    // Set up agency user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Measure English load time
    const englishLoadStart = Date.now()
    await expect(page.locator('text=Agency Management')).toBeVisible({ timeout: 8000 })
    const englishLoadTime = Date.now() - englishLoadStart
    
    console.log(`English load time: ${englishLoadTime}ms`)
    
    // Switch to French
    const frenchSwitchStart = Date.now()
    await basePage.switchLanguage('fr')
    
    await expect(page.locator('text=Gestion d\'Agence')).toBeVisible({ timeout: 8000 })
    const frenchSwitchTime = Date.now() - frenchSwitchStart
    
    console.log(`French switch time: ${frenchSwitchTime}ms`)
    
    // Language switching should be reasonably fast
    expect(frenchSwitchTime).toBeLessThan(2000)
    
    // Switch back to English
    const englishSwitchStart = Date.now()
    await basePage.switchLanguage('en')
    
    await expect(page.locator('text=Agency Management')).toBeVisible({ timeout: 8000 })
    const englishSwitchTime = Date.now() - englishSwitchStart
    
    console.log(`English switch time: ${englishSwitchTime}ms`)
    
    // Subsequent switches should be faster (cached)
    expect(englishSwitchTime).toBeLessThan(1500)
  })
})

test.describe('Network Performance', () => {
  
  test('should minimize API calls for role-based content', async ({ page }) => {
    // Track network requests
    const apiCalls: string[] = []
    
    page.on('request', request => {
      if (request.url().includes('/api/')) {
        apiCalls.push(request.url())
      }
    })
    
    // Set up admin user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-admin-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'ADMIN_DASHBOARD',
        roles: ['system_admin']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Wait for content to load
    await expect(page.locator('text=System Administration')).toBeVisible({ timeout: 8000 })
    
    console.log(`Total API calls: ${apiCalls.length}`)
    console.log('API endpoints called:', apiCalls)
    
    // Should not make excessive API calls
    expect(apiCalls.length).toBeLessThan(10)
    
    // Should have essential calls
    const hasAuthCall = apiCalls.some(url => url.includes('/auth') || url.includes('/profile'))
    const hasUserCall = apiCalls.some(url => url.includes('/user'))
    
    expect(hasAuthCall || hasUserCall).toBeTruthy()
  })

  test('should handle slow network gracefully', async ({ page }) => {
    // Simulate slow network
    await page.route('**/api/**', async (route) => {
      // Add 1 second delay to all API calls
      await new Promise(resolve => setTimeout(resolve, 1000))
      await route.continue()
    })
    
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager']
      }))
    })
    
    const startTime = Date.now()
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    
    // Should show loading states
    await expect(page.locator('.loading, .spinner, text=Loading')).toBeVisible({ timeout: 2000 })
    
    await basePage.waitForLoad()
    await expect(page.locator('text=Agency Management')).toBeVisible({ timeout: 15000 })
    
    const totalTime = Date.now() - startTime
    console.log(`Slow network load time: ${totalTime}ms`)
    
    // Should handle slow network but not hang indefinitely
    expect(totalTime).toBeGreaterThan(1000) // Should reflect network delay
    expect(totalTime).toBeLessThan(10000)   // Should not hang
  })
})

test.describe('Memory Performance', () => {
  
  test('should not leak memory during navigation', async ({ page }) => {
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-property-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Get initial memory usage
    const initialMemory = await page.evaluate(() => {
      return (performance as any).memory?.usedJSHeapSize || 0
    })
    
    console.log(`Initial memory usage: ${initialMemory} bytes`)
    
    // Navigate through several sections
    const sections = ['maintenance', 'communication', 'dashboard']
    
    for (const section of sections) {
      await basePage.goto(`/${section}`)
      await basePage.waitForLoad()
      await page.waitForTimeout(1000) // Allow components to stabilize
    }
    
    // Force garbage collection if available
    await page.evaluate(() => {
      if ((window as any).gc) {
        (window as any).gc()
      }
    })
    
    // Get final memory usage
    const finalMemory = await page.evaluate(() => {
      return (performance as any).memory?.usedJSHeapSize || 0
    })
    
    console.log(`Final memory usage: ${finalMemory} bytes`)
    
    if (initialMemory > 0 && finalMemory > 0) {
      const memoryIncrease = finalMemory - initialMemory
      const memoryIncreasePercent = (memoryIncrease / initialMemory) * 100
      
      console.log(`Memory increase: ${memoryIncrease} bytes (${memoryIncreasePercent.toFixed(2)}%)`)
      
      // Memory shouldn't increase by more than 50% during normal navigation
      expect(memoryIncreasePercent).toBeLessThan(50)
    }
  })
})

test.describe('Mobile Performance', () => {
  
  test('should maintain performance on mobile devices', async ({ page }) => {
    // Simulate mobile device
    await page.setViewportSize({ width: 375, height: 667 })
    
    // Simulate slower mobile CPU
    await page.emulateMedia({ reducedMotion: 'reduce' })
    
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter']
      }))
    })
    
    const startTime = Date.now()
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Wait for mobile-optimized content
    await expect(page.locator('text=Resident Home, .mobile-layout')).toBeVisible({ timeout: 10000 })
    
    const loadTime = Date.now() - startTime
    
    console.log(`Mobile load time: ${loadTime}ms`)
    
    // Mobile should still be reasonably fast
    expect(loadTime).toBeLessThan(4000)
    
    // Test touch interactions
    const mobileMenuButton = page.locator('[data-testid="mobile-menu"], .mobile-menu-button')
    if (await mobileMenuButton.isVisible()) {
      const touchStart = Date.now()
      await mobileMenuButton.tap()
      
      await expect(page.locator('nav, .navigation-menu')).toBeVisible({ timeout: 2000 })
      
      const touchTime = Date.now() - touchStart
      console.log(`Touch interaction time: ${touchTime}ms`)
      
      // Touch interactions should be responsive
      expect(touchTime).toBeLessThan(300)
    }
  })
})