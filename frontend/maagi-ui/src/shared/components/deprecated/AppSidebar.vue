<template>
  <div class="flex min-h-0 flex-1 flex-col border-r border-gray-200 bg-white">
    <!-- Logo -->
    <div class="flex flex-1 flex-col overflow-y-auto pt-5 pb-4">
      <div class="flex flex-shrink-0 items-center px-4">
        <span class="text-xl font-bold text-primary-600">MAAGI</span>
      </div>

      <!-- Navigation -->
      <nav class="mt-8 flex-1 space-y-1 bg-white px-2">
        <!-- Dashboard -->
        <router-link
          :to="{ name: 'dashboard' }"
          class="sidebar-item"
          :class="{ 'sidebar-item-active': $route.name === 'dashboard' }"
        >
          <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          {{ $t('navigation.dashboard') }}
        </router-link>

        <!-- Properties -->
        <div class="space-y-1">
          <button
            type="button"
            class="sidebar-item w-full justify-between"
            :class="{ 'sidebar-item-active': isPropertiesSection }"
            @click="togglePropertiesMenu"
          >
            <div class="flex items-center">
              <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
              {{ $t('navigation.properties') }}
            </div>
            <ChevronRightIcon
              class="h-5 w-5 transform transition-transform duration-200"
              :class="{ 'rotate-90': propertiesMenuOpen }"
            />
          </button>
          
          <div v-show="propertiesMenuOpen" class="space-y-1 pl-8">
            <router-link
              :to="{ name: 'properties-list' }"
              class="sidebar-item text-sm"
              :class="{ 'sidebar-item-active': $route.name === 'properties-list' }"
            >
              <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              {{ $t('property.listTitle') }}
            </router-link>
            
            <router-link
              :to="{ name: 'properties-create' }"
              class="sidebar-item text-sm"
              :class="{ 'sidebar-item-active': $route.name === 'properties-create' }"
            >
              <PlusIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              {{ $t('property.create') }}
            </router-link>
          </div>
        </div>

        <!-- Users (Admin only) -->
        <div v-if="canAccessUsers" class="space-y-1">
          <button
            type="button"
            class="sidebar-item w-full justify-between"
            :class="{ 'sidebar-item-active': isUsersSection }"
            @click="toggleUsersMenu"
          >
            <div class="flex items-center">
              <UsersIcon class="mr-3 h-5 w-5 flex-shrink-0" />
              {{ $t('navigation.users') }}
            </div>
            <ChevronRightIcon
              class="h-5 w-5 transform transition-transform duration-200"
              :class="{ 'rotate-90': usersMenuOpen }"
            />
          </button>
          
          <div v-show="usersMenuOpen" class="space-y-1 pl-8">
            <router-link
              :to="{ name: 'users-list' }"
              class="sidebar-item text-sm"
              :class="{ 'sidebar-item-active': $route.name === 'users-list' }"
            >
              <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              {{ $t('user.list') }}
            </router-link>
          </div>
        </div>

        <!-- Roles (Admin only) -->
        <div v-if="canAccessRoles" class="space-y-1">
          <button
            type="button"
            class="sidebar-item w-full justify-between"
            :class="{ 'sidebar-item-active': isRolesSection }"
            @click="toggleRolesMenu"
          >
            <div class="flex items-center">
              <ShieldCheckIcon class="mr-3 h-5 w-5 flex-shrink-0" />
              Roles
            </div>
            <ChevronRightIcon
              class="h-5 w-5 transform transition-transform duration-200"
              :class="{ 'rotate-90': rolesMenuOpen }"
            />
          </button>
          
          <div v-show="rolesMenuOpen" class="space-y-1 pl-8">
            <router-link
              :to="{ name: 'roles-list' }"
              class="sidebar-item text-sm"
              :class="{ 'sidebar-item-active': $route.name === 'roles-list' }"
            >
              <ListBulletIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              Role List
            </router-link>
            
            <router-link
              :to="{ name: 'permissions-matrix' }"
              class="sidebar-item text-sm"
              :class="{ 'sidebar-item-active': $route.name === 'permissions-matrix' }"
            >
              <TableCellsIcon class="mr-3 h-4 w-4 flex-shrink-0" />
              Permission Matrix
            </router-link>
          </div>
        </div>

        <!-- Reports -->
        <router-link
          :to="{ name: 'reports' }"
          class="sidebar-item"
          :class="{ 'sidebar-item-active': $route.name === 'reports' }"
        >
          <ChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          {{ $t('navigation.reports') }}
        </router-link>

        <!-- Settings -->
        <router-link
          :to="{ name: 'settings' }"
          class="sidebar-item"
          :class="{ 'sidebar-item-active': $route.name === 'settings' }"
        >
          <CogIcon class="mr-3 h-5 w-5 flex-shrink-0" />
          {{ $t('navigation.settings') }}
        </router-link>
      </nav>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  HomeIcon,
  BuildingOfficeIcon,
  UsersIcon,
  ChartBarIcon,
  CogIcon,
  ChevronRightIcon,
  ListBulletIcon,
  PlusIcon,
  ShieldCheckIcon,
  TableCellsIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const { t } = useI18n()
const authStore = useAuthStore()

const propertiesMenuOpen = ref(true)
const usersMenuOpen = ref(true)
const rolesMenuOpen = ref(true)

const isPropertiesSection = computed(() => 
  route.name?.toString().startsWith('properties') || false
)

const isUsersSection = computed(() => 
  route.name?.toString().startsWith('users') || false
)

const isRolesSection = computed(() => 
  route.name?.toString().startsWith('roles') || route.name?.toString().startsWith('permissions') || false
)

const canAccessUsers = computed(() => 
  authStore.hasPermission('users', 'read')
)

const canAccessRoles = computed(() => 
  authStore.hasPermission('roles', 'read')
)

const togglePropertiesMenu = () => {
  propertiesMenuOpen.value = !propertiesMenuOpen.value
}

const toggleUsersMenu = () => {
  usersMenuOpen.value = !usersMenuOpen.value
}

const toggleRolesMenu = () => {
  rolesMenuOpen.value = !rolesMenuOpen.value
}
</script>