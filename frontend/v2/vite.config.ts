import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig(({ command, mode }) => {
  // .env, then .env.[mode], then their .local overrides (see .env.example).
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  const apiTarget = env.VITE_API_PROXY_TARGET
  // The dev server needs a backend to forward /api to; builds and tests do not.
  if (command === 'serve' && !process.env.VITEST && !apiTarget) {
    throw new Error(
      'VITE_API_PROXY_TARGET is not set. Copy .env.example to .env (or set it in .env.local).',
    )
  }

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
          target: apiTarget,
          changeOrigin: true,
          secure: true,
        },
      },
    },
  }
})
