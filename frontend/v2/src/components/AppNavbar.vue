<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import AppLogo from '@/components/AppLogo.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/features/auth/store'

const { t } = useI18n()
const auth = useAuthStore()

// Named routes keep the current :locale. Add a link by adding an entry here
// and its label under "nav" in src/locales/{en,fr}/nav.json.
const links = [{ name: 'home', label: 'nav.home' }] as const
</script>

<template>
  <header class="sticky top-0 z-40 border-b bg-background/80 backdrop-blur">
    <div class="mx-auto flex h-14 max-w-6xl items-center gap-6 px-4 sm:px-6">
      <AppLogo />

      <nav :aria-label="t('nav.main')" class="hidden items-center gap-1 sm:flex">
        <RouterLink
          v-for="link in links"
          :key="link.name"
          :to="{ name: link.name }"
          class="rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
          exact-active-class="bg-accent text-accent-foreground"
        >
          {{ t(link.label) }}
        </RouterLink>
      </nav>

      <div class="ml-auto flex items-center gap-1">
        <LanguageSwitcher />
        <ThemeToggle />
        <Button as-child size="sm" class="ml-2">
          <RouterLink
            v-if="auth.isAuthenticated && auth.homeRouteName"
            :to="{ name: auth.homeRouteName }"
          >
            {{ t('nav.openWorkspace') }}
          </RouterLink>
          <RouterLink v-else :to="{ name: 'login' }">{{ t('nav.signIn') }}</RouterLink>
        </Button>
      </div>
    </div>
  </header>
</template>
