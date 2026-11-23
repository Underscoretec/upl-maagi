<script setup lang="ts">
import { computed, ref, provide, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { PanelLeftClose, PanelLeftOpen, ChevronDown, Menu, Settings, X, Lock, Building2, LogOut, User, ChevronsUpDown } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import MaagiLogo from '@/components/ui/MaagiLogo.vue'
import { cn } from '@/lib/utils'
import type { Component } from 'vue'

const isCollapsed = ref(false)
const isMobileMenuOpen = ref(false)
const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 768
  if (isMobile.value) {
    isMobileMenuOpen.value = false
  }
}

interface NavigationItem {
  id: string
  label: string
  icon?: Component | string
  route?: string | { name: string; params?: Record<string, any>; query?: Record<string, any> }
  isActive?: boolean
  badge?: string | number
  locked?: boolean
}

interface NavigationGroup {
  id?: string
  label?: string
  items: NavigationItem[]
}

interface Props {
  navigationItems?: NavigationItem[]
  navigationGroups?: NavigationGroup[]
  showUpgrade?: boolean
  showSettings?: boolean
  brandName?: string
}

const props = withDefaults(defineProps<Props>(), {
  navigationItems: () => [],
  navigationGroups: () => [],
  showUpgrade: true,
  showSettings: false,
  brandName: 'MAAGI',
})

const computedGroups = computed<NavigationGroup[]>(() => {
  if (props.navigationGroups && props.navigationGroups.length > 0) {
    return props.navigationGroups
  }
  if (props.navigationItems && props.navigationItems.length > 0) {
    return [{ items: props.navigationItems }]
  }
  return []
})

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { t } = useTranslation()

const userFullName = computed(() => authStore.userFullName || 'User')

const translatedRoleName = computed(() => {
  const user = authStore.user
  if (!user) return ''
  const primary = user.primaryRole ?? (user as typeof user & { primary_role?: { slug?: string; name?: string } }).primary_role
  const slug = primary?.slug ?? ''
  const name = authStore.userRoleName
  if (!name) return ''
  if (slug) {
    const translated = t(`common.roles.${slug}`, '')
    if (translated) return translated
  }
  const derivedSlug = name.toLowerCase().replace(/\s+/g, '_').replace(/[^a-z0-9_]/g, '')
  const fallback = t(`common.roles.${derivedSlug}`, '')
  return fallback || name
})

const userInitials = computed(() => {
  const name = userFullName.value || 'User'
  const parts = name.split(' ')
  if (parts.length >= 2) {
    return `${parts[0]?.[0] || ''}${parts[1]?.[0] || ''}`.toUpperCase()
  }
  return (name[0] || 'U').toUpperCase()
})

const userEmail = computed(() => authStore.user?.email || '')
const showUserPopover = ref(false)
const userPopoverRef = ref<HTMLDivElement | null>(null)

// Close popover on outside click
function onClickOutsidePopover(e: MouseEvent) {
  if (userPopoverRef.value && !userPopoverRef.value.contains(e.target as Node)) {
    showUserPopover.value = false
  }
}
onMounted(() => document.addEventListener('click', onClickOutsidePopover))
onUnmounted(() => document.removeEventListener('click', onClickOutsidePopover))

const handleNavigation = (item: NavigationItem) => {
  if (item.route) {
    router.push(item.route)
    if (isMobile.value) {
      setTimeout(() => {
        isMobileMenuOpen.value = false
      }, 300)
    }
  }
}

const toggleSidebar = () => {
  isCollapsed.value = !isCollapsed.value
}

// Provide sidebar state so AppHeader can show expand button when collapsed
provide('sidebarCollapsed', isCollapsed)
provide('toggleSidebar', toggleSidebar)

const toggleMobileMenu = () => {
  isMobileMenuOpen.value = !isMobileMenuOpen.value
}

const closeMobileMenu = () => {
  isMobileMenuOpen.value = false
}

const handleLogout = async () => {
  try {
    await authStore.logout()
    router.push('/login')
  } catch (error) {
    console.error('Logout failed:', error)
  }
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})

const isActive = (item: NavigationItem) => {
  if (item.isActive !== undefined) {
    return item.isActive
  }
  if (item.route) {
    if (typeof item.route === 'string') {
      return route.path === item.route
    } else {
      return route.name === item.route.name
    }
  }
  return false
}

// Collapsible groups state
const collapsedGroups = ref<Set<string>>(new Set())

const toggleGroup = (groupId: string) => {
  if (collapsedGroups.value.has(groupId)) {
    collapsedGroups.value.delete(groupId)
  } else {
    collapsedGroups.value.add(groupId)
  }
}

const isGroupCollapsed = (groupId: string) => {
  return collapsedGroups.value.has(groupId)
}
</script>

<template>
  <div class="flex h-screen">
    <!-- ═══════════════════════ MOBILE ═══════════════════════ -->

    <!-- Mobile Header Bar -->
    <div
      v-if="isMobile"
      class="fixed top-0 left-0 right-0 z-50 bg-white/90 backdrop-blur-md border-b border-zinc-100 h-14"
    >
      <div class="flex items-center justify-between px-4 h-full">
        <button
          @click="toggleMobileMenu"
          class="h-10 w-10 inline-flex items-center justify-center rounded-xl hover:bg-zinc-50 transition-colors"
          :aria-label="isMobileMenuOpen ? 'Close menu' : 'Open menu'"
        >
          <X v-if="isMobileMenuOpen" class="h-5 w-5" />
          <Menu v-else class="h-5 w-5" />
        </button>
        <MaagiLogo size="md" variant="full" />
        <div class="w-10" />
      </div>
    </div>

    <!-- Mobile Overlay -->
    <Transition name="fade">
      <div
        v-if="isMobile && isMobileMenuOpen"
        class="fixed inset-0 z-[60] bg-black/40 backdrop-blur-[2px]"
        @click="closeMobileMenu"
      />
    </Transition>

    <!-- Mobile Sidebar Drawer -->
    <div
      v-if="isMobile"
      :class="
        cn(
          'fixed top-0 left-0 z-[60] h-full w-[280px] max-w-[85vw] bg-white shadow-2xl transform transition-transform duration-300 ease-in-out',
          isMobileMenuOpen ? 'translate-x-0' : '-translate-x-full',
        )
      "
    >
      <div class="flex h-full flex-col">
        <!-- Mobile Drawer Header -->
        <div class="flex h-14 items-center justify-between px-4 border-b border-zinc-100 shrink-0">
          <MaagiLogo size="md" variant="full" />
          <button
            @click="closeMobileMenu"
            class="h-8 w-8 inline-flex items-center justify-center rounded-lg hover:bg-zinc-50 transition-colors"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <!-- Mobile User Info -->
        <div class="border-b border-zinc-100 px-4 py-3 shrink-0">
          <div class="flex items-center gap-3">
            <div class="h-9 w-9 rounded-2xl bg-zinc-100 ring-1 ring-zinc-200 text-zinc-600 flex items-center justify-center text-xs font-bold uppercase shrink-0">
              {{ userInitials }}
            </div>
            <div class="min-w-0">
              <p class="text-sm font-bold text-zinc-900 truncate">{{ userFullName }}</p>
              <p v-if="translatedRoleName" class="text-[10px] text-zinc-500 font-medium uppercase tracking-wider truncate">{{ translatedRoleName }}</p>
            </div>
          </div>
        </div>

        <!-- Mobile Navigation (scrollable) -->
        <nav class="flex-1 overflow-y-auto py-4">
          <div class="space-y-6 px-3">
            <div v-for="group in computedGroups" :key="group.id || 'group'">
              <p
                v-if="group.label"
                class="px-3 text-xs font-medium text-zinc-400 uppercase tracking-wider mb-2"
              >
                {{ group.label }}
              </p>
              <ul class="space-y-1">
                <li v-for="item in group.items" :key="item.id">
                  <button
                    @click="handleNavigation(item)"
                    :class="
                      cn(
                        'w-full flex items-center gap-3 px-3 py-2.5 rounded-xl font-medium text-sm transition-colors',
                        isActive(item)
                          ? 'bg-primary-50 text-primary'
                          : 'text-zinc-700 hover:bg-zinc-50',
                      )
                    "
                  >
                    <component
                      v-if="item.icon && typeof item.icon !== 'string'"
                      :is="item.icon"
                      class="w-4 h-4 shrink-0"
                    />
                    <Icon
                      v-else-if="item.icon && typeof item.icon === 'string'"
                      :icon="item.icon"
                      :size="16"
                      class="shrink-0"
                    />
                    <span class="flex-1 text-left">{{ item.label }}</span>
                    <Lock v-if="item.locked" class="ml-auto h-3.5 w-3.5 text-zinc-400 shrink-0" aria-hidden />
                    <span
                      v-else-if="item.badge"
                      class="ml-auto inline-flex items-center rounded-full bg-primary-50 text-primary-700 px-2 py-0.5 text-xs font-semibold"
                    >
                      {{ item.badge }}
                    </span>
                  </button>
                </li>
              </ul>
            </div>
          </div>
        </nav>

        <!-- Mobile Settings -->
        <div v-if="showSettings" class="border-t border-zinc-100 px-3 py-3 shrink-0">
          <button class="w-full flex items-center gap-3 px-3 py-2.5 text-sm font-medium text-zinc-500 hover:text-zinc-700 hover:bg-zinc-50 rounded-xl transition-colors">
            <Settings class="w-4 h-4 shrink-0" />
            {{ t('features.navigation.settings') }}
          </button>
        </div>

        <!-- Mobile Logout -->
        <div class="border-t border-zinc-100 px-3 py-3 shrink-0">
          <button
            @click="handleLogout"
            class="w-full flex items-center gap-3 px-3 py-2.5 text-sm font-medium text-red-600 hover:bg-red-50 rounded-xl transition-colors"
          >
            <svg class="h-4 w-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
            </svg>
            {{ t('navigation.logout') }}
          </button>
        </div>
      </div>
    </div>

    <!-- ═══════════════════════ DESKTOP ═══════════════════════ -->

    <aside
      v-if="!isMobile"
      :class="
        cn(
          'bg-white border-r border-zinc-100 flex flex-col h-full relative overflow-hidden',
          'transition-[width] duration-200 ease-[cubic-bezier(0.4,0,0.2,1)]',
          isCollapsed ? 'w-16' : 'w-64',
        )
      "
    >
      <!-- Decorative background icon -->
      <Building2
        v-if="!isCollapsed"
        :stroke-width="0.8"
        class="pointer-events-none select-none absolute -bottom-10 -right-10 w-52 h-52 text-zinc-900/[0.03] sidebar-spin"
        aria-hidden="true"
      />

      <!-- Header -->
      <div class="h-16 flex items-center justify-between px-4 border-b border-zinc-100 shrink-0">
        <Transition name="fade">
          <MaagiLogo
            v-if="!isCollapsed"
            size="md"
            variant="full"
            class="[&_span]:text-zinc-900 shrink-0"
          />
          <MaagiLogo
            v-else
            size="md"
            variant="icon"
            class="shrink-0 mx-auto"
          />
        </Transition>
        <button
          v-if="!isCollapsed"
          @click="toggleSidebar"
          class="h-8 w-8 inline-flex items-center justify-center rounded-lg hover:bg-zinc-50 transition-colors text-zinc-400 hover:text-zinc-700 shrink-0"
          :aria-label="$t('common.collapseSidebar')"
        >
          <PanelLeftClose class="h-4 w-4" />
        </button>
      </div>

      <!-- Navigation (scrollable) -->
      <nav class="flex-1 overflow-y-auto px-3 py-4">
        <div class="space-y-6">
          <div v-for="group in computedGroups" :key="group.id || 'group'">
            <!-- Group Label (with optional collapse toggle) -->
            <Transition name="fade">
              <button
                v-if="group.label && !isCollapsed && group.items.length > 0"
                @click="toggleGroup(group.id || group.label || '')"
                class="w-full flex items-center justify-between px-3 mb-2 text-xs font-medium text-zinc-400 uppercase tracking-wider hover:text-zinc-500 transition-colors"
              >
                <span>{{ group.label }}</span>
                <ChevronDown
                  :class="cn(
                    'h-3 w-3 transition-transform duration-200 text-zinc-400',
                    isGroupCollapsed(group.id || group.label || '') && '-rotate-90'
                  )"
                />
              </button>
            </Transition>

            <!-- Group Items -->
            <Transition name="collapse">
              <ul v-if="!isGroupCollapsed(group.id || group.label || '')" class="space-y-1">
                <li v-for="item in group.items" :key="item.id">
                  <button
                    @click="handleNavigation(item)"
                    :class="
                      cn(
                        'w-full flex items-center gap-3 rounded-xl font-medium text-sm transition-colors',
                        isCollapsed ? 'justify-center px-2 py-2.5' : 'px-3 py-2.5',
                        isActive(item)
                          ? 'bg-primary-50 text-primary'
                          : 'text-zinc-700 hover:bg-zinc-50',
                      )
                    "
                    :title="isCollapsed ? item.label : undefined"
                  >
                    <component
                      v-if="item.icon && typeof item.icon !== 'string'"
                      :is="item.icon"
                      :class="cn(
                        'w-4 h-4 shrink-0',
                        isCollapsed && 'mx-auto',
                      )"
                    />
                    <Icon
                      v-else-if="item.icon && typeof item.icon === 'string'"
                      :icon="item.icon"
                      :size="16"
                      :class="cn(
                        'shrink-0',
                        isCollapsed && 'mx-auto',
                      )"
                    />
                    <Transition name="fade">
                      <span v-if="!isCollapsed" class="flex-1 text-left whitespace-nowrap">{{ item.label }}</span>
                    </Transition>
                    <Lock v-if="item.locked && !isCollapsed" class="ml-auto h-3.5 w-3.5 text-zinc-400 shrink-0" aria-hidden />
                    <span
                      v-else-if="item.badge && !isCollapsed"
                      class="ml-auto inline-flex items-center rounded-full bg-primary-50 text-primary-700 px-2 py-0.5 text-xs font-semibold"
                    >
                      {{ item.badge }}
                    </span>
                  </button>
                </li>
              </ul>
            </Transition>
          </div>
        </div>
      </nav>

      <!-- Settings -->
      <div v-if="showSettings" class="border-t border-zinc-100 px-3 py-3 shrink-0">
        <button
          :class="cn(
            'w-full flex items-center gap-3 rounded-xl font-medium text-sm text-zinc-500 hover:text-zinc-700 hover:bg-zinc-50 transition-colors',
            isCollapsed ? 'justify-center px-2 py-2' : 'px-3 py-2',
          )"
        >
          <Settings :class="cn('w-4 h-4 shrink-0', isCollapsed && 'mx-auto')" />
          <Transition name="fade">
            <span v-if="!isCollapsed">{{ t('features.navigation.settings') }}</span>
          </Transition>
        </button>
      </div>

      <!-- Footer: User Profile with Popover -->
      <div ref="userPopoverRef" class="shrink-0 border-t border-zinc-100 relative">
        <!-- Trigger -->
        <button
          @click.stop="showUserPopover = !showUserPopover"
          :class="cn(
            'w-full flex items-center gap-3 transition-all',
            isCollapsed ? 'justify-center px-3 py-3' : 'px-4 py-3 hover:bg-zinc-50',
          )"
        >
          <div :class="cn(
            'bg-zinc-900 rounded-xl flex items-center justify-center text-white font-semibold text-xs uppercase shrink-0',
            isCollapsed ? 'w-8 h-8' : 'w-9 h-9',
          )">
            {{ userInitials }}
          </div>
          <template v-if="!isCollapsed">
            <div class="flex-1 min-w-0 text-left">
              <p class="text-sm font-semibold text-zinc-900 truncate">{{ userFullName }}</p>
              <p v-if="translatedRoleName" class="text-[10px] text-zinc-400 font-medium truncate">{{ translatedRoleName }}</p>
            </div>
            <ChevronsUpDown class="w-4 h-4 text-zinc-400 shrink-0" />
          </template>
        </button>

        <!-- Popover -->
        <Transition
          enter-active-class="transition ease-out duration-150"
          enter-from-class="opacity-0 translate-y-2 scale-95"
          enter-to-class="opacity-100 translate-y-0 scale-100"
          leave-active-class="transition ease-in duration-100"
          leave-from-class="opacity-100 translate-y-0 scale-100"
          leave-to-class="opacity-0 translate-y-2 scale-95"
        >
          <div
            v-if="showUserPopover"
            :class="cn(
              'absolute bottom-full mb-2 bg-zinc-900 rounded-xl shadow-xl border border-zinc-800 overflow-hidden z-50',
              isCollapsed ? 'left-2 w-56' : 'left-3 right-3',
            )"
          >
            <!-- User info -->
            <div class="px-4 py-3 border-b border-zinc-800">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 bg-zinc-700 rounded-xl flex items-center justify-center text-white font-semibold text-sm uppercase shrink-0">
                  {{ userInitials }}
                </div>
                <div class="min-w-0">
                  <p class="text-sm font-semibold text-white truncate">{{ userFullName }}</p>
                  <p class="text-xs text-zinc-400 truncate">{{ userEmail }}</p>
                </div>
              </div>
              <p v-if="translatedRoleName" class="mt-2 inline-flex items-center px-2 py-0.5 rounded-md text-[10px] font-medium bg-zinc-800 text-zinc-300 border border-zinc-700">
                {{ translatedRoleName }}
              </p>
            </div>

            <!-- Actions -->
            <div class="py-1.5">
              <button
                @click="router.push({ name: 'profile' }); showUserPopover = false"
                class="w-full flex items-center gap-3 px-4 py-2.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white transition-colors"
              >
                <User class="w-4 h-4" />
                {{ t('navigation.profile', 'My Profile') }}
              </button>
              <button
                @click="router.push({ name: 'settings' }); showUserPopover = false"
                class="w-full flex items-center gap-3 px-4 py-2.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white transition-colors"
              >
                <Settings class="w-4 h-4" />
                {{ t('features.navigation.settings', 'Settings') }}
              </button>
            </div>

            <!-- Logout -->
            <div class="border-t border-zinc-800 py-1.5">
              <button
                @click="handleLogout"
                class="w-full flex items-center gap-3 px-4 py-2.5 text-sm text-red-400 hover:bg-red-500/10 hover:text-red-300 transition-colors"
              >
                <LogOut class="w-4 h-4" />
                {{ t('navigation.logout', 'Sign out') }}
              </button>
            </div>
          </div>
        </Transition>
      </div>
    </aside>

    <!-- ═══════════════════════ MAIN CONTENT ═══════════════════════ -->

    <div class="flex-1 flex flex-col overflow-hidden">
      <div v-if="isMobile" class="h-14 shrink-0"></div>
      <main class="flex-1 overflow-y-auto">
        <slot />
      </main>
    </div>
  </div>
</template>

<style scoped>
.fade-enter-active {
  transition: opacity 0.15s cubic-bezier(0.4, 0, 0.2, 1);
}
.fade-leave-active {
  transition: opacity 0.1s cubic-bezier(0.4, 0, 0.2, 1);
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.collapse-enter-active {
  transition: max-height 0.2s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.15s ease;
  overflow: hidden;
}
.collapse-leave-active {
  transition: max-height 0.15s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.1s ease;
  overflow: hidden;
}
.collapse-enter-from,
.collapse-leave-to {
  max-height: 0;
  opacity: 0;
}
.collapse-enter-to,
.collapse-leave-from {
  max-height: 500px;
  opacity: 1;
}

@keyframes sidebar-spin {
  0% { transform: rotate(-12deg); }
  50% { transform: rotate(12deg); }
  100% { transform: rotate(-12deg); }
}
.sidebar-spin {
  animation: sidebar-spin 120s ease-in-out infinite;
}
</style>
