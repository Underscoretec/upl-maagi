<script setup lang="ts">
import { Search } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { Button } from '@/components/ui/button'
import { Kbd } from '@/components/ui/kbd'
import { SidebarTrigger } from '@/components/ui/sidebar'
import NotificationBell from '@/features/notifications/components/NotificationBell.vue'

const emit = defineEmits<{ search: [] }>()
const { t } = useI18n()

// ⌘ on Apple devices, Ctrl elsewhere.
const modifier = /Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘' : 'Ctrl'
</script>

<template>
  <header class="flex h-16 shrink-0 items-center gap-2 px-3 sm:gap-3 sm:px-4">
    <SidebarTrigger class="text-muted-foreground" />

    <!-- Looks like a search field, opens the ⌘K search. -->
    <Button
      variant="outline"
      class="h-10 w-full max-w-2xl min-w-0 shrink justify-start gap-2 rounded-full px-3 font-normal text-muted-foreground"
      :aria-label="t('agency.search.open')"
      aria-haspopup="dialog"
      data-testid="open-search"
      @click="emit('search')"
    >
      <Search class="size-4 shrink-0" />
      <span class="truncate">{{ t('agency.search.placeholder') }}</span>
      <Kbd class="ml-auto hidden sm:inline-flex">{{ modifier }} K</Kbd>
    </Button>

    <div class="ml-auto flex items-center gap-1">
      <NotificationBell />
      <LanguageSwitcher />
      <ThemeToggle class="rounded-full border-border" />
    </div>
  </header>
</template>
