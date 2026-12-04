<script setup lang="ts">
import AppNavbar from '@/components/AppNavbar.vue'
</script>

<template>
  <div class="flex min-h-svh flex-col">
    <AppNavbar />
    <main class="flex flex-1 flex-col">
      <RouterView />
    </main>
  </div>
</template>
