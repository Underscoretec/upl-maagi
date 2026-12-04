import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { i18n } from './i18n'
import { setupAuth } from './features/auth/session'

const app = createApp(App)

app.use(createPinia())
app.use(i18n)
// Before the router: its first navigation restores the session.
setupAuth(router)
app.use(router)

app.mount('#app')
