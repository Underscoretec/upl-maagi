import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'

import App from './App.vue'
import router from './router'
import { i18n } from './i18n'
import { setupAuth } from './features/auth/session'
import { queryClient } from './lib/query'

const app = createApp(App)

app.use(createPinia())
app.use(i18n)
app.use(VueQueryPlugin, { queryClient })
// Before the router: its first navigation restores the session.
setupAuth(router)
app.use(router)

// Mount once the first page is ready (session restored, its code loaded). Until
// then the startup screen in index.html stays; mounting replaces it.
void router.isReady().finally(() => app.mount('#app'))
