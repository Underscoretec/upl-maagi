<script setup lang="ts">
import { ref } from 'vue'

import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'
import AgencySearch from './components/AgencySearch.vue'
import AgencySidebar from './components/AgencySidebar.vue'
import AgencyTopbar from './components/AgencyTopbar.vue'
import { useAgencyContext } from './useAgencyContext'

useAgencyContext()
const searchOpen = ref(false)
</script>

<template>
  <!-- Grey page; floating sidebar card on the left, content card on the right (the design). -->
  <!-- 14rem: the mockup's sidebar card (about 208px plus the floating margin). -->
  <SidebarProvider class="bg-muted dark:bg-background" :style="{ '--sidebar-width': '14rem' }">
    <AgencySidebar />
    <SidebarInset class="min-w-0 bg-workspace md:my-2 md:mr-2 md:rounded-xl md:border md:shadow-sm">
      <AgencyTopbar @search="searchOpen = true" />
      <div class="flex-1 px-3 pb-6 sm:px-4">
        <RouterView />
      </div>
    </SidebarInset>
    <AgencySearch v-model:open="searchOpen" />
  </SidebarProvider>
</template>
