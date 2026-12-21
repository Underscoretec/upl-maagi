import { globalIgnores } from 'eslint/config'
import { defineConfigWithVueTs, vueTsConfigs } from '@vue/eslint-config-typescript'
import pluginVue from 'eslint-plugin-vue'
import pluginVitest from '@vitest/eslint-plugin'
import skipFormatting from '@vue/eslint-config-prettier/skip-formatting'

// To allow more languages other than `ts` in `.vue` files, uncomment the following lines:
// import { configureVueProject } from '@vue/eslint-config-typescript'
// configureVueProject({ scriptLangs: ['ts', 'tsx'] })
// More info at https://github.com/vuejs/eslint-config-typescript/#advanced-setup

export default defineConfigWithVueTs(
  {
    name: 'app/files-to-lint',
    files: ['**/*.{ts,mts,tsx,vue}'],
  },

  globalIgnores(['**/dist/**', '**/dist-ssr/**', '**/coverage/**']),

  pluginVue.configs['flat/essential'],
  vueTsConfigs.recommended,

  {
    // Prevent ad-hoc date formatting outside of utils/date.ts.
    // Use formatCalendarDate or formatTimestamp from @/utils/date instead.
    name: 'app/no-raw-date-formatting',
    files: ['**/*.{ts,mts,tsx,vue}'],
    ignores: [
      'src/utils/date.ts',
      'src/utils/__tests__/date.test.ts',
      'src/features/onboarding/components/__tests__/TenantOnboardingWorkflow.test.ts',
    ],
    rules: {
      'no-restricted-syntax': [
        'error',
        {
          selector: "CallExpression[callee.property.name='toLocaleDateString']",
          message:
            'Use formatCalendarDate or formatTimestamp from @/utils/date instead of toLocaleDateString. Calendar-date fields need timeZone:UTC.',
        },
        {
          selector:
            "NewExpression[callee.object.name='Intl'][callee.property.name='DateTimeFormat']",
          message:
            'Use formatCalendarDate or formatTimestamp from @/utils/date instead of constructing Intl.DateTimeFormat directly.',
        },
      ],
    },
  },

  {
    // Native alert/confirm/prompt dialogs are blocked in some browsers, cannot be translated or
    // styled, and look foreign to the app. Use confirmDialog/promptDialog from
    // @/composables/useConfirmDialog, or a toast from @/composables/useToast.
    name: 'app/no-native-dialogs',
    files: ['src/**/*.{ts,mts,tsx,vue}'],
    ignores: ['src/**/__tests__/**', 'src/**/*.spec.ts', 'src/**/*.test.ts'],
    rules: {
      'no-alert': 'error',
    },
  },

  {
    ...pluginVitest.configs.recommended,
    files: ['src/**/__tests__/*'],
  },
  skipFormatting,
)
