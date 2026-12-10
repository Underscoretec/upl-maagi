import { fileURLToPath } from 'node:url'
import { mergeConfig, defineConfig, configDefaults } from 'vitest/config'
import viteConfig from './vite.config'

export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      environment: 'jsdom',
      // Node 25+ ships its own global localStorage, which shadows jsdom's and
      // is undefined without --localstorage-file; keep jsdom's storage.
      poolOptions: { forks: { execArgv: ['--no-experimental-webstorage'] } },
      exclude: [...configDefaults.exclude, 'e2e/**', 'tests/e2e/**'],
      root: fileURLToPath(new URL('./', import.meta.url)),
      coverage: {
        provider: 'v8',
        reporter: ['text', 'json', 'html'],
        exclude: [
          'node_modules/',
          'dist/',
          'coverage/',
          '**/*.d.ts',
          '**/*.config.*',
          '**/types/**',
          '**/__tests__/**',
          '**/*.test.*',
          '**/*.spec.*'
        ],
        thresholds: {
          global: {
            branches: 70,
            functions: 70,
            lines: 70,
            statements: 70
          }
        }
      },
      globals: true,
      setupFiles: ['./src/test/setup.ts']
    },
  }),
)
