import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import 'vue-sonner/style.css'
import App from './App.vue'
import router from './router'
import { i18nInitialized, i18next, I18NextVue } from './i18n'
import { useAuthStore } from './stores/auth'

// Wait for i18n to initialize before mounting the app
i18nInitialized.then(async () => {
  const app = createApp(App)
  const pinia = createPinia()

  app.use(pinia)
  app.use(router)
  app.use(I18NextVue, { i18next })

  // Dev: log feature flags so you can verify env (e.g. scheduling, tax) – restart dev server after changing .env
  if (import.meta.env.DEV) {
    const { useFeatureFlagsStore } = await import('@/stores/featureFlags')
    const flags = useFeatureFlagsStore()
    console.log('[MAAGI] Feature flags:', {
      schedulingModuleEnabled: flags.schedulingModuleEnabled,
      taxModuleEnabled: flags.taxModuleEnabled,
      bulkImportEnabled: flags.bulkImportEnabled,
    })
  }

  // Initialize auth store
  const authStore = useAuthStore()
  await authStore.initialize()

  app.mount('#app')
})
