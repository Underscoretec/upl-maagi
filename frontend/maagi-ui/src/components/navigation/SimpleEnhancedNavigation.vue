<template>
  <div class="space-y-1">
    <!-- Dashboard -->
    <router-link
      :to="{ name: 'dashboard' }"
      class="text-gray-900 hover:bg-gray-50 group flex items-center px-2 py-2 text-sm font-medium rounded-md"
    >
      🏠 Dashboard
      <span class="ml-auto bg-blue-100 text-blue-800 text-xs px-2 py-1 rounded-full">3</span>
    </router-link>

    <!-- Property Owners -->
    <router-link
      :to="{ name: 'owners-list' }"
      class="text-gray-600 hover:bg-gray-50 hover:text-gray-900 group flex items-center px-2 py-2 text-sm font-medium rounded-md"
    >
      👥 Owners
      <span class="ml-auto bg-green-100 text-green-800 text-xs px-2 py-1 rounded-full">12</span>
    </router-link>

    <!-- Properties -->
    <router-link
      :to="{ name: 'properties-list' }"
      class="text-gray-600 hover:bg-gray-50 hover:text-gray-900 group flex items-center px-2 py-2 text-sm font-medium rounded-md"
    >
      🏢 Properties
      <span class="ml-auto bg-yellow-100 text-yellow-800 text-xs px-2 py-1 rounded-full">24</span>
    </router-link>

    <!-- Renter Management -->
    <div class="space-y-1">
      <router-link
        :to="{ name: 'renter-screening' }"
        class="text-gray-600 hover:bg-gray-50 hover:text-gray-900 group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      >
        🏠 Renter Management
        <span class="ml-auto bg-red-100 text-red-800 text-xs px-2 py-1 rounded-full">NEW</span>
      </router-link>

      <!-- Quick Actions Dropdown -->
      <div class="relative ml-4">
        <button
          @click="toggleQuickActions"
          class="w-full text-left text-gray-500 hover:bg-gray-50 hover:text-gray-700 group flex items-center px-2 py-1 text-xs rounded-md"
        >
          ⚡ Quick Actions
          <span class="ml-auto">{{ isQuickActionsOpen ? '▼' : '▶' }}</span>
        </button>

        <div v-if="isQuickActionsOpen" class="ml-2 mt-1 space-y-1">
          <button class="w-full text-left text-gray-500 hover:bg-blue-50 hover:text-blue-700 px-2 py-1 text-xs rounded">
            📋 Screen Applicant
          </button>
          <button class="w-full text-left text-gray-500 hover:bg-blue-50 hover:text-blue-700 px-2 py-1 text-xs rounded">
            ✅ Onboard Tenant
          </button>
          <button class="w-full text-left text-gray-500 hover:bg-blue-50 hover:text-blue-700 px-2 py-1 text-xs rounded">
            🔄 Process Renewal
          </button>
        </div>
      </div>
    </div>

    <!-- Operations -->
    <router-link
      :to="{ name: 'staff-management' }"
      class="text-gray-600 hover:bg-gray-50 hover:text-gray-900 group flex items-center px-2 py-2 text-sm font-medium rounded-md"
    >
      ✉️ Invitations
      <span class="ml-auto bg-gray-100 text-gray-800 text-xs px-2 py-1 rounded-full">Enhanced</span>
    </router-link>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const isQuickActionsOpen = ref(false)

const toggleQuickActions = () => {
  isQuickActionsOpen.value = !isQuickActionsOpen.value
}
</script>