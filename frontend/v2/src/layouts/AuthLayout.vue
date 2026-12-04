<script setup lang="ts">
import AppLogo from '@/components/AppLogo.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
</script>

<!-- Sign-in, password reset, invitations: no app navigation, just the form. -->
<template>
  <div class="flex min-h-svh flex-col bg-muted">
    <header class="flex h-14 items-center justify-between px-4 sm:px-6">
      <AppLogo />
      <div class="flex items-center gap-1">
        <LanguageSwitcher />
        <ThemeToggle />
      </div>
    </header>
    <main class="flex flex-1 items-center justify-center p-4 pb-14 sm:p-6 sm:pb-14">
      <RouterView />
    </main>
  </div>
</template>
