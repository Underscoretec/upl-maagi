import { createI18n } from 'vue-i18n'
import * as fs from 'fs'
import * as path from 'path'
import { fileURLToPath, pathToFileURL } from 'url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))

// Test function to simulate the Vue app's translation loading
async function loadLocaleMessages() {
  const messages = {
    en: {},
    fr: {}
  }

  // Load main locale files
  const mainEn = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/en.json'), 'utf8'))
  const mainFr = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/fr.json'), 'utf8'))
  
  messages.en = mainEn
  messages.fr = mainFr

  // Load enhanced translations
  const enhancedDir = path.join(__dirname, 'src/locales/enhanced')
  
  for (const locale of ['en', 'fr']) {
    const localeDir = path.join(enhancedDir, locale)
    if (fs.existsSync(localeDir)) {
      const files = fs.readdirSync(localeDir).filter(f => f.endsWith('.json'))
      for (const file of files) {
        const namespace = file.replace('.json', '')
        const content = JSON.parse(fs.readFileSync(path.join(localeDir, file), 'utf8'))
        messages[locale][namespace] = {
          ...(messages[locale][namespace] || {}),
          ...content
        }
      }
    }
  }

  return messages
}

// Test translation keys that were reported as problematic
const testKeys = [
  'signup.landing.title',
  'signup.userTypes.agency.title',
  'auth.signInToAccount',
  'common.general.yes',
  'common.general.no',
  'errors.auth.invalidCredentials',
  'payments.payment',
  'leases.lease',
  'maintenance.maintenance'
]

async function testTranslations() {
  console.log('🧪 Testing Translation System\n')
  
  try {
    const messages = await loadLocaleMessages()
    
    // Create i18n instance
    const i18n = createI18n({
      legacy: false,
      locale: 'en',
      fallbackLocale: 'en',
      messages
    })

    console.log('📚 Available message keys structure:')
    console.log('English keys:', Object.keys(messages.en))
    console.log('French keys:', Object.keys(messages.fr))
    console.log()

    console.log('🔍 Testing key resolution:\n')

    // Test each problematic key
    for (const key of testKeys) {
      const enValue = i18n.global.t(key, {}, { locale: 'en' })
      const frValue = i18n.global.t(key, {}, { locale: 'fr' })
      
      const enResolved = enValue !== key
      const frResolved = frValue !== key
      
      console.log(`Key: ${key}`)
      console.log(`  EN: ${enResolved ? '✅' : '❌'} "${enValue}"`)
      console.log(`  FR: ${frResolved ? '✅' : '❌'} "${frValue}"`)
      console.log()
    }

    // Summary
    const allResolved = testKeys.every(key => {
      const enValue = i18n.global.t(key, {}, { locale: 'en' })
      const frValue = i18n.global.t(key, {}, { locale: 'fr' })
      return enValue !== key && frValue !== key
    })

    console.log('📋 Summary:')
    console.log(`Translation system status: ${allResolved ? '✅ WORKING' : '❌ ISSUES FOUND'}`)
    
    if (allResolved) {
      console.log('🎉 All translation keys are resolving correctly!')
      console.log('The enhanced translation system is working as expected.')
    } else {
      console.log('⚠️  Some translation keys are still showing as raw keys.')
      console.log('This indicates missing translations in the enhanced files.')
    }
    
  } catch (error) {
    console.error('❌ Error testing translations:', error)
  }
}

testTranslations()