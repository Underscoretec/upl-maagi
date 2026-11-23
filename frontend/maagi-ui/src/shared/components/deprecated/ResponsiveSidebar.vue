<template>
  <div>
    <!-- Mobile sidebar overlay -->
    <div v-if="isMobileMenuOpen" class="fixed inset-0 z-40 lg:hidden">
      <div class="fixed inset-0 bg-gray-600 bg-opacity-75" @click="$emit('closeMobile')"></div>
      <div class="relative flex w-full max-w-xs flex-1 flex-col bg-white">
        <div class="absolute top-0 right-0 -mr-12 pt-2">
          <button
            type="button"
            class="ml-1 flex h-10 w-10 items-center justify-center rounded-full focus:outline-none focus:ring-2 focus:ring-inset focus:ring-white"
            @click="$emit('closeMobile')"
          >
            <XMarkIcon class="h-6 w-6 text-white" />
          </button>
        </div>
        <SidebarContent />
      </div>
    </div>

    <!-- Desktop sidebar -->
    <div class="hidden lg:fixed lg:inset-y-0 lg:flex lg:w-64 lg:flex-col">
      <SidebarContent />
    </div>
  </div>
</template>

<script setup lang="ts">
import { XMarkIcon } from '@heroicons/vue/24/outline'
import SidebarContent from './SidebarContent.vue'

interface Props {
  isMobileMenuOpen: boolean
}

defineProps<Props>()
defineEmits<{
  closeMobile: []
}>()
</script>