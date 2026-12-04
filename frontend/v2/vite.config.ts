import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'
import tailwindcss from '@tailwindcss/vite'

/** Hosted dev backend; override with VITE_API_PROXY_TARGET (e.g. http://localhost:8080). */
const DEFAULT_API_TARGET = 'https://dev.api.maagi.utplco.com'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_')

  return {
    plugins: [vue(), vueDevTools(), tailwindcss()],
    define: {
      // vue-i18n bundler flags: Composition API only, no devtools in production.
      __VUE_I18N_FULL_INSTALL__: true,
      __VUE_I18N_LEGACY_API__: false,
      __INTLIFY_PROD_DEVTOOLS__: false,
    },
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    server: {
      // maagi-ui runs on 5173; v2 runs alongside it.
      port: 5174,
      proxy: {
        // The browser calls /api/v1/... on its own origin; Vite forwards to the
        // backend, so no CORS setup is needed in development.
        '/api': {
          target: env.VITE_API_PROXY_TARGET || DEFAULT_API_TARGET,
          changeOrigin: true,
          secure: true,
        },
      },
    },
  }
})
