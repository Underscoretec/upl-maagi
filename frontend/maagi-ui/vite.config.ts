import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'
// import VueI18nPlugin from '@intlify/unplugin-vue-i18n/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    vueDevTools(),
    // VueI18nPlugin({
    //   include: [fileURLToPath(new URL('./src/locales/**', import.meta.url))],
    //   runtimeOnly: false,
    //   compositionOnly: true,
    //   fullInstall: true
    // }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api/v1/realtime/sse': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 0,
        proxyTimeout: 0,
        configure: (proxy) => {
          // Fix SSE through Vite proxy: force keep-alive so the browser
          // keeps the EventSource stream open instead of treating it as done.
          proxy.on('proxyRes', (proxyRes) => {
            proxyRes.headers['connection'] = 'keep-alive'
          })
        },
      },
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        timeout: 10000,
        proxyTimeout: 10000,
      }
    }
  }
})
