import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { createEnhancedI18n } from './i18n/enhancedI18n'

const app = createApp(App)

// Initialize enhanced i18n synchronously
const i18n = createEnhancedI18n()

app.use(createPinia())
app.use(router)
app.use(i18n)

app.mount('#app')
