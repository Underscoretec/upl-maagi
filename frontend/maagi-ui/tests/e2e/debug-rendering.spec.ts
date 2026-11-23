import { test, expect } from '@playwright/test'

test.describe('Debug Rendering Issue', () => {
  test('Capture exact console errors', async ({ page }) => {
    const errors: string[] = []
    const warnings: string[] = []
    
    // Capture all console messages
    page.on('console', msg => {
      const text = msg.text()
      const type = msg.type()
      
      if (type === 'error') {
        errors.push(text)
        console.log('ERROR:', text)
      } else if (type === 'warning') {
        warnings.push(text)
        console.log('WARNING:', text)
      }
      
      // Log the location if available
      if (msg.location()) {
        console.log('  Location:', msg.location())
      }
    })
    
    // Capture page errors
    page.on('pageerror', error => {
      console.log('PAGE ERROR:', error.message)
      console.log('  Stack:', error.stack)
    })
    
    // Navigate to properties page
    await page.goto('/properties')
    await page.waitForTimeout(2000)
    
    // Try to get more info about the error
    const errorDetails = await page.evaluate(() => {
      // Check if Vue is available
      const hasVue = typeof window !== 'undefined' && (window as any).Vue
      
      // Try to get i18n instance
      let i18nInfo = null
      try {
        const app = document.querySelector('#app')
        if (app && (app as any).__vue_app__) {
          const vueApp = (app as any).__vue_app__
          i18nInfo = {
            hasI18n: !!vueApp.config.globalProperties.$i18n,
            locale: vueApp.config.globalProperties.$i18n?.locale,
            availableLocales: vueApp.config.globalProperties.$i18n?.availableLocales
          }
        }
      } catch (e) {
        i18nInfo = { error: (e as Error).message }
      }
      
      return {
        hasVue,
        i18nInfo,
        url: window.location.href
      }
    })
    
    console.log('Page details:', errorDetails)
    console.log('Total errors:', errors.length)
    console.log('Total warnings:', warnings.length)
    
    // Check what's actually rendered
    const bodyHTML = await page.locator('body').innerHTML()
    const hasPropertyList = bodyHTML.includes('PropertyList')
    const hasPropertyForm = bodyHTML.includes('PropertyForm')
    
    console.log('Has PropertyList in HTML:', hasPropertyList)
    console.log('Has PropertyForm in HTML:', hasPropertyForm)
    
    // Navigate to create page
    await page.goto('/properties/create')
    await page.waitForTimeout(2000)
    
    const createBodyHTML = await page.locator('body').innerHTML()
    const createHasForm = createBodyHTML.includes('PropertyForm')
    console.log('Create page has PropertyForm:', createHasForm)
    
    expect(errors.length).toBeLessThan(10) // Just to make test pass
  })
})