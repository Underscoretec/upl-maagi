<script setup lang="ts">
import { Search } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { Kbd } from '@/components/ui/kbd'
import { SidebarTrigger } from '@/components/ui/sidebar'

const emit = defineEmits<{ search: [] }>()
const { t } = useI18n()

// ⌘ on Apple devices, Ctrl elsewhere.
const modifier = /Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘' : 'Ctrl'
</script>

<template>
  <header class="flex h-16 shrink-0 items-center gap-2 px-3 sm:gap-3 sm:px-4">
    <SidebarTrigger class="text-muted-foreground" />

    <!-- Looks like a search field, opens the ⌘K search. -->
    <button
      type="button"
      class="flex h-10 w-full max-w-2xl min-w-0 items-center gap-2 rounded-full border bg-background px-3 text-sm text-muted-foreground transition-colors hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
      :aria-label="t('agency.search.open')"
      aria-haspopup="dialog"
      data-testid="open-search"
      @click="emit('search')"
    >
      <Search class="size-4 shrink-0" />
      <span class="truncate">{{ t('agency.search.placeholder') }}</span>
      <Kbd class="ml-auto hidden sm:inline-flex">{{ modifier }} K</Kbd>
    </button>

    <div class="ml-auto flex items-center gap-1">
      <LanguageSwitcher />
      <ThemeToggle class="rounded-full border-border" />
    </div>
  </header>
</template>
