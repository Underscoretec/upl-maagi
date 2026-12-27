<script setup lang="ts">
import AppLogo from '@/components/AppLogo.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import NotificationBell from '@/features/notifications/components/NotificationBell.vue'
import UserMenu from './UserMenu.vue'

// Temporary shell shared by the workspaces until each gets its own
// (the agency workspace moves to the sidebar-07 layout from the mockup).
</script>

<template>
  <div class="flex min-h-svh flex-col bg-muted/40">
    <header class="sticky top-0 z-40 border-b bg-background/80 backdrop-blur">
      <div class="flex h-14 items-center gap-4 px-4 sm:px-6">
        <AppLogo />
        <div class="ml-auto flex items-center gap-1">
          <NotificationBell />
          <LanguageSwitcher />
          <ThemeToggle />
          <UserMenu />
        </div>
      </div>
    </header>
    <main class="flex-1">
      <RouterView />
    </main>
  </div>
</template>
