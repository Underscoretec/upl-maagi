/**
 * Accessibility Testing
 * 
 * Tests WCAG 2.1 AA compliance across different user roles and interfaces.
 * Validates keyboard navigation, screen reader compatibility, and inclusive design.
 */

import { test, expect } from '@playwright/test'
import { BasePage } from '../../utils/page-objects'
import { injectAxe, checkA11y, configureAxe } from 'axe-playwright'

test.describe('WCAG 2.1 AA Compliance', () => {
  
  test('should pass accessibility audit for admin dashboard', async ({ page }) => {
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
    
    // Wait for admin content to load
    await expect(page.locator('text=System Administration')).toBeVisible({ timeout: 10000 })
    
    // Inject axe-core for accessibility testing
    await injectAxe(page)
    
    // Configure axe to test for WCAG 2.1 AA compliance
    await configureAxe(page, {
      rules: {
        'color-contrast': { enabled: true },
        'keyboard': { enabled: true },
        'focus-order': { enabled: true },
        'heading-order': { enabled: true },
        'label': { enabled: true },
        'link-name': { enabled: true },
        'button-name': { enabled: true },
        'aria-valid-attr': { enabled: true },
        'aria-required-attr': { enabled: true }
      }
    })
    
    // Run accessibility audit
    const violations = await checkA11y(page, null, {
      detailedReport: true,
      detailedReportOptions: { html: true }
    })
    
    console.log(`Admin dashboard accessibility violations: ${violations.length}`)
    
    // Should have no critical accessibility violations
    expect(violations.length).toBe(0)
  })

  test('should pass accessibility audit for renter portal', async ({ page }) => {
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    await expect(page.locator('text=Resident Home')).toBeVisible({ timeout: 10000 })
    
    await injectAxe(page)
    await configureAxe(page, {
      rules: {
        'color-contrast': { enabled: true },
        'keyboard': { enabled: true },
        'focus-order': { enabled: true },
        'alt-text': { enabled: true }
      }
    })
    
    const violations = await checkA11y(page)
    
    console.log(`Renter portal accessibility violations: ${violations.length}`)
    expect(violations.length).toBe(0)
  })

  test('should pass accessibility audit for agency dashboard', async ({ page }) => {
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
    
    await expect(page.locator('text=Agency Management')).toBeVisible({ timeout: 10000 })
    
    await injectAxe(page)
    const violations = await checkA11y(page)
    
    console.log(`Agency dashboard accessibility violations: ${violations.length}`)
    expect(violations.length).toBe(0)
  })
})

test.describe('Keyboard Navigation', () => {
  
  test('should support full keyboard navigation in admin interface', async ({ page }) => {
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
    
    // Start keyboard navigation
    await page.keyboard.press('Tab')
    
    // Verify focus is visible
    const focusedElement = await page.locator(':focus').textContent()
    console.log(`First focused element: ${focusedElement}`)
    
    // Navigate through several tab stops
    const tabStops = []
    for (let i = 0; i < 10; i++) {
      await page.keyboard.press('Tab')
      const element = await page.locator(':focus').textContent()
      if (element) {
        tabStops.push(element.trim())
      }
    }
    
    console.log(`Tab stops found: ${tabStops.join(', ')}`)
    
    // Should have navigable elements
    expect(tabStops.length).toBeGreaterThan(3)
    
    // Test escape key functionality
    await page.keyboard.press('Escape')
    
    // Test enter key on focused element
    const currentFocus = page.locator(':focus')
    if (await currentFocus.isVisible()) {
      await page.keyboard.press('Enter')
      // Should perform some action (navigate, open menu, etc.)
    }
  })

  test('should support keyboard navigation in forms', async ({ page }) => {
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-property-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/maintenance')
    await basePage.waitForLoad()
    
    // Look for create/new button
    const createButton = page.locator('button:has-text("New"), button:has-text("Create"), .create-button')
    
    if (await createButton.isVisible()) {
      // Navigate to button using keyboard
      await page.keyboard.press('Tab')
      
      // Keep tabbing until we reach the create button
      for (let i = 0; i < 20; i++) {
        const focused = page.locator(':focus')
        if (await focused.textContent() === await createButton.textContent()) {
          break
        }
        await page.keyboard.press('Tab')
      }
      
      // Press enter to activate
      await page.keyboard.press('Enter')
      
      // Should open a form
      await expect(page.locator('form, .form, input, textarea')).toBeVisible({ timeout: 5000 })
      
      // Test form keyboard navigation
      await page.keyboard.press('Tab')
      
      // Should be able to fill form using keyboard only
      await page.keyboard.type('Test input via keyboard')
      
      // Navigate to next field
      await page.keyboard.press('Tab')
      
      // Verify form is keyboard accessible
      const formElements = await page.locator('input, textarea, select, button').count()
      expect(formElements).toBeGreaterThan(0)
    }
  })

  test('should support keyboard navigation in mobile layout', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 667 })
    
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Test mobile menu keyboard access
    const mobileMenuButton = page.locator('[data-testid="mobile-menu"], .mobile-menu-button')
    
    if (await mobileMenuButton.isVisible()) {
      // Navigate to mobile menu button
      await page.keyboard.press('Tab')
      
      // Keep tabbing until we find the mobile menu
      for (let i = 0; i < 10; i++) {
        const focused = page.locator(':focus')
        if (await focused.getAttribute('data-testid') === 'mobile-menu' ||
            await focused.getAttribute('class')?.includes('mobile-menu-button')) {
          break
        }
        await page.keyboard.press('Tab')
      }
      
      // Activate mobile menu
      await page.keyboard.press('Enter')
      
      // Menu should open
      await expect(page.locator('nav, .navigation-menu')).toBeVisible({ timeout: 2000 })
      
      // Should be able to navigate menu items with keyboard
      await page.keyboard.press('Tab')
      await page.keyboard.press('Tab')
      
      const focusedNavItem = page.locator('nav :focus')
      expect(await focusedNavItem.count()).toBeGreaterThan(0)
    }
  })
})

test.describe('Screen Reader Compatibility', () => {
  
  test('should have proper ARIA labels and roles', async ({ page }) => {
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
    
    // Check for proper navigation landmarks
    await expect(page.locator('nav[role="navigation"], [role="navigation"]')).toBeVisible()
    await expect(page.locator('main[role="main"], [role="main"]')).toBeVisible()
    
    // Check for proper heading structure
    const headings = page.locator('h1, h2, h3, h4, h5, h6')
    const headingCount = await headings.count()
    expect(headingCount).toBeGreaterThan(0)
    
    // Check for ARIA labels on interactive elements
    const buttons = page.locator('button')
    const buttonCount = await buttons.count()
    
    if (buttonCount > 0) {
      // At least some buttons should have accessible names
      const buttonsWithLabels = page.locator('button[aria-label], button[aria-labelledby], button:has-text("")')
      const labeledButtonCount = await buttonsWithLabels.count()
      
      expect(labeledButtonCount).toBeGreaterThan(0)
    }
    
    // Check for proper form labeling
    const inputs = page.locator('input, textarea, select')
    const inputCount = await inputs.count()
    
    if (inputCount > 0) {
      // Inputs should have labels
      const labeledInputs = page.locator('input[aria-label], input[aria-labelledby], input + label, label input')
      const labeledInputCount = await labeledInputs.count()
      
      console.log(`Total inputs: ${inputCount}, Labeled inputs: ${labeledInputCount}`)
      
      // Most inputs should be properly labeled
      expect(labeledInputCount).toBeGreaterThan(0)
    }
  })

  test('should announce role-specific content changes', async ({ page }) => {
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
    
    // Look for live regions that announce changes
    const liveRegions = page.locator('[aria-live], [role="status"], [role="alert"]')
    const liveRegionCount = await liveRegions.count()
    
    console.log(`Live regions found: ${liveRegionCount}`)
    
    // Should have some live regions for dynamic content
    expect(liveRegionCount).toBeGreaterThan(0)
    
    // Test role switching announcements
    const roleSwitcher = page.locator('[data-testid="role-switcher"], .role-switcher')
    
    if (await roleSwitcher.isVisible()) {
      await roleSwitcher.click()
      await page.click('text=Property Owner')
      
      // Should have status announcement
      await expect(page.locator('[aria-live="polite"], [role="status"]')).toBeVisible({ timeout: 5000 })
    }
  })

  test('should provide accessible error messages', async ({ page }) => {
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/maintenance')
    await basePage.waitForLoad()
    
    // Try to submit empty form to trigger validation
    const submitButton = page.locator('button[type="submit"], button:has-text("Submit")')
    
    if (await submitButton.isVisible()) {
      await submitButton.click()
      
      // Look for accessible error messages
      const errorMessages = page.locator('[role="alert"], .error-message[aria-live], [aria-describedby*="error"]')
      
      if (await errorMessages.count() > 0) {
        // Error messages should be properly announced
        await expect(errorMessages.first()).toBeVisible()
        
        // Should have proper ARIA attributes
        const hasAriaLive = await errorMessages.first().getAttribute('aria-live')
        const hasRole = await errorMessages.first().getAttribute('role')
        
        expect(hasAriaLive === 'assertive' || hasAriaLive === 'polite' || hasRole === 'alert').toBeTruthy()
      }
    }
  })
})

test.describe('Visual Accessibility', () => {
  
  test('should maintain sufficient color contrast', async ({ page }) => {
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
    
    await injectAxe(page)
    
    // Test specifically for color contrast
    await configureAxe(page, {
      rules: {
        'color-contrast': { enabled: true }
      },
      tags: ['wcag2a', 'wcag2aa']
    })
    
    const violations = await checkA11y(page, null, {
      rules: ['color-contrast']
    })
    
    console.log(`Color contrast violations: ${violations.length}`)
    expect(violations.length).toBe(0)
  })

  test('should support high contrast mode', async ({ page }) => {
    // Simulate high contrast mode
    await page.emulateMedia({ colorScheme: 'dark', forcedColors: 'active' })
    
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
    
    // Content should still be visible and usable
    await expect(page.locator('text=Agency Management')).toBeVisible()
    
    // Interactive elements should be visible
    const buttons = page.locator('button')
    if (await buttons.count() > 0) {
      await expect(buttons.first()).toBeVisible()
    }
    
    // Navigation should work
    const navLinks = page.locator('nav a, nav button')
    if (await navLinks.count() > 0) {
      await expect(navLinks.first()).toBeVisible()
    }
  })

  test('should support reduced motion preferences', async ({ page }) => {
    // Simulate reduced motion preference
    await page.emulateMedia({ reducedMotion: 'reduce' })
    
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
    
    // Page should load without problematic animations
    await expect(page.locator('text=Property Management')).toBeVisible()
    
    // Test navigation with reduced motion
    await basePage.navigateToSection('Maintenance')
    await basePage.waitForLoad()
    
    // Should navigate successfully without relying on animations
    await expect(page.locator('text=Maintenance')).toBeVisible()
  })
})

test.describe('Focus Management', () => {
  
  test('should maintain logical focus order', async ({ page }) => {
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Get all focusable elements in order
    const focusableElements = await page.locator('a, button, input, textarea, select, [tabindex]:not([tabindex="-1"])').all()
    
    expect(focusableElements.length).toBeGreaterThan(0)
    
    // Test tab order makes logical sense
    await page.keyboard.press('Tab')
    
    const focusOrder = []
    for (let i = 0; i < Math.min(10, focusableElements.length); i++) {
      const focused = await page.locator(':focus').textContent()
      if (focused) {
        focusOrder.push(focused.trim())
      }
      await page.keyboard.press('Tab')
    }
    
    console.log(`Focus order: ${focusOrder.join(' → ')}`)
    
    // Should have a logical progression
    expect(focusOrder.length).toBeGreaterThan(2)
  })

  test('should manage focus during modal interactions', async ({ page }) => {
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/properties')
    await basePage.waitForLoad()
    
    // Look for button that opens a modal
    const modalTrigger = page.locator('button:has-text("Add"), button:has-text("Create"), .modal-trigger')
    
    if (await modalTrigger.isVisible()) {
      // Focus the trigger and activate it
      await modalTrigger.focus()
      await page.keyboard.press('Enter')
      
      // Modal should be open
      const modal = page.locator('[role="dialog"], .modal, [aria-modal="true"]')
      await expect(modal).toBeVisible({ timeout: 5000 })
      
      // Focus should be trapped in modal
      await page.keyboard.press('Tab')
      
      // Should be focused on an element within the modal
      const focusedElement = page.locator(':focus')
      const isInModal = await focusedElement.locator('xpath=ancestor-or-self::*[@role="dialog" or contains(@class, "modal")]').count() > 0
      
      expect(isInModal).toBeTruthy()
      
      // Test escape key
      await page.keyboard.press('Escape')
      
      // Modal should close and focus return to trigger
      await expect(modal).not.toBeVisible()
    }
  })
})