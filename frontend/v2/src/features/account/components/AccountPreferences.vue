<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Monitor, Moon, Sun } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { useTheme, type ThemePreference } from '@/composables/useTheme'
import { useAuthStore } from '@/features/auth/store'
import { isLocale, LOCALE_NAMES, SUPPORTED_LOCALES, type Locale } from '@/i18n'
import { isApiError } from '@/lib/api'
import { accountKeys, updateProfile } from '../api'

/**
 * Language and theme. The language changes the page at once (the URL's
 * locale, like the header menu) and is saved on the account
 * (preferred_language), so other devices and the other MAAGI apps know it.
 * The theme belongs to this device only.
 */
const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const queryClient = useQueryClient()
const { preference } = useTheme()

const errorKey = ref<string | null>(null)

const saveLanguage = useMutation({
  mutationFn: (language: Locale) => updateProfile({ preferred_language: language }),
  onSuccess: (updated) => {
    queryClient.setQueryData(accountKeys.profile, updated)
    auth.updateUser({ preferredLanguage: updated.preferred_language })
  },
  onError: (error) => {
    errorKey.value =
      isApiError(error) && error.code === 'network_error'
        ? 'account.errors.network'
        : 'account.preferences.languageNotSaved'
  },
})

const language = computed({
  get: () => locale.value,
  set: (value: string) => {
    if (!isLocale(value) || value === locale.value) return
    errorKey.value = null
    void router.push({
      name: route.name,
      params: { ...route.params, locale: value },
      query: route.query,
      hash: route.hash,
    })
    saveLanguage.mutate(value)
  },
})

const themes: { value: ThemePreference; icon: typeof Sun }[] = [
  { value: 'light', icon: Sun },
  { value: 'dark', icon: Moon },
  { value: 'auto', icon: Monitor },
]

const theme = computed({
  get: () => preference.value,
  set: (value: string) => {
    if (value === 'light' || value === 'dark' || value === 'auto') preference.value = value
  },
})

const optionClass =
  'flex cursor-pointer items-center gap-3 rounded-md border px-3 py-2.5 font-normal hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5'
</script>

<template>
  <div class="grid gap-6">
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="account-language-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <section class="grid gap-3" aria-labelledby="account-language">
      <div class="grid gap-1">
        <h3 id="account-language" class="text-sm font-medium">
          {{ t('account.preferences.language') }}
        </h3>
        <p class="text-sm text-muted-foreground">{{ t('account.preferences.languageHint') }}</p>
      </div>
      <RadioGroup
        v-model="language"
        class="grid gap-2 sm:grid-cols-2"
        aria-labelledby="account-language"
        data-testid="account-language"
      >
        <Label v-for="code in SUPPORTED_LOCALES" :key="code" :class="optionClass">
          <RadioGroupItem :value="code" :data-testid="`account-language-${code}`" />
          <span :lang="code">{{ LOCALE_NAMES[code] }}</span>
        </Label>
      </RadioGroup>
    </section>

    <section class="grid gap-3" aria-labelledby="account-theme">
      <div class="grid gap-1">
        <h3 id="account-theme" class="text-sm font-medium">
          {{ t('account.preferences.theme') }}
        </h3>
        <p class="text-sm text-muted-foreground">{{ t('account.preferences.themeHint') }}</p>
      </div>
      <RadioGroup
        v-model="theme"
        class="grid gap-2 sm:grid-cols-3"
        aria-labelledby="account-theme"
        data-testid="account-theme"
      >
        <Label v-for="option in themes" :key="option.value" :class="optionClass">
          <RadioGroupItem :value="option.value" :data-testid="`account-theme-${option.value}`" />
          <component :is="option.icon" class="size-4 text-muted-foreground" aria-hidden="true" />
          {{ t(`theme.${option.value}`) }}
        </Label>
      </RadioGroup>
    </section>
  </div>
</template>
