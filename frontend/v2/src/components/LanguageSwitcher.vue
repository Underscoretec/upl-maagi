<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { computed } from 'vue'
import { ChevronDown, Languages } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { updateProfile } from '@/features/account/api'
import { useAuthStore } from '@/features/auth/store'
import { isLocale, LOCALE_NAMES, SUPPORTED_LOCALES, type Locale } from '@/i18n'

/**
 * The page language, as a menu like the theme toggle: "EN ▾" → English / Français.
 * Signed in, the choice is also saved on the account (preferred_language), so the
 * next reload or sign-in keeps it.
 */
const props = defineProps<{ class?: HTMLAttributes['class'] }>()

const route = useRoute()
const router = useRouter()
const { t, locale: current } = useI18n()
const auth = useAuthStore()

async function remember(language: Locale) {
  if (!auth.isAuthenticated) return
  try {
    const saved = await updateProfile({ preferred_language: language })
    auth.updateUser({ preferredLanguage: saved.preferred_language })
  } catch {
    // The page has changed language anyway; only the saved preference has not.
  }
}
const currentName = computed(() => (isLocale(current.value) ? LOCALE_NAMES[current.value] : ''))

// Swap only the :locale param; the rest of the path, the query and the hash stay.
const selected = computed({
  get: () => current.value,
  set: (locale: string) => {
    if (!isLocale(locale) || locale === current.value) return
    void router.push({
      name: route.name,
      params: { ...route.params, locale },
      query: route.query,
      hash: route.hash,
    })
    void remember(locale)
  },
})
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button
        variant="ghost"
        :class="props.class"
        :aria-label="t('common.languageCurrent', { name: currentName })"
        data-testid="language-switcher"
      >
        <Languages />
        {{ current.toUpperCase() }}
        <ChevronDown class="text-muted-foreground" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end">
      <DropdownMenuRadioGroup v-model="selected">
        <DropdownMenuRadioItem
          v-for="locale in SUPPORTED_LOCALES"
          :key="locale"
          :value="locale"
          :lang="locale"
        >
          {{ LOCALE_NAMES[locale] }}
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
