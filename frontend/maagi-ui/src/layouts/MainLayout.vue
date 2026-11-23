<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Mobile sidebar overlay -->
    <div v-if="sidebarOpen" class="fixed inset-0 z-40 lg:hidden">
      <div class="fixed inset-0 bg-gray-600 bg-opacity-75" @click="sidebarOpen = false"></div>
      <div class="relative flex w-full max-w-xs flex-1 flex-col bg-white">
        <div class="absolute top-0 right-0 -mr-12 pt-2">
          <button
            type="button"
            class="ml-1 flex h-10 w-10 items-center justify-center rounded-full focus:outline-none focus:ring-2 focus:ring-inset focus:ring-white"
            @click="sidebarOpen = false"
          >
            <XMarkIcon class="h-6 w-6 text-white" />
          </button>
        </div>
        <NewFinalSidebar />
      </div>
    </div>

    <!-- Desktop sidebar -->
    <div
      class="hidden lg:fixed lg:inset-y-0 lg:flex lg:flex-col transition-[width] duration-200"
      :class="collapsed ? 'lg:w-16' : 'lg:w-56'"
    >
      <NewFinalSidebar />
    </div>

    <!-- Main content -->
    <div class="transition-[padding] duration-200" :class="collapsed ? 'lg:pl-16' : 'lg:pl-56'">
      <!-- Top navigation -->
      <div class="sticky top-0 z-10 bg-white pl-1 pt-1 sm:pl-3 sm:pt-3 lg:hidden">
        <button
          type="button"
          class="-ml-0.5 -mt-0.5 inline-flex h-12 w-12 items-center justify-center rounded-md text-gray-500 hover:text-gray-900 focus:outline-none focus:ring-2 focus:ring-inset focus:ring-primary-500"
          @click="sidebarOpen = true"
        >
          <Bars3Icon class="h-6 w-6" />
        </button>
      </div>

      <!-- Header -->
      <AppHeader />

      <!-- Page content -->
      <main class="py-6">
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Bars3Icon, XMarkIcon } from '@heroicons/vue/24/outline'
import NewFinalSidebar from '@/shared/components/NewFinalSidebar.vue'
import AppHeader from '@/shared/components/SimpleAppHeader.vue'
import { useSidebarCollapsed } from '@/composables/useSidebarCollapsed'

const sidebarOpen = ref(false)
const { collapsed } = useSidebarCollapsed()
</script>