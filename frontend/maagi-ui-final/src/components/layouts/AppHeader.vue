<script setup lang="ts">
import { computed, ref, inject, watch, onMounted } from 'vue'
import type { Ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Bell, ChevronDown, Languages, Landmark, PanelLeftOpen } from 'lucide-vue-next'

const sidebarCollapsed = inject<Ref<boolean>>('sidebarCollapsed', ref(false))
const toggleSidebar = inject<() => void>('toggleSidebar', () => {})
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
import { notificationApi, type NotificationItem } from '@/services/notificationApi'
import { getCurrentTenant } from '@/services/tenantApi'

const { t, i18next } = useTranslation()

const authStore = useAuthStore()
const router = useRouter()

const userFullName = computed(() => {
  const fullName = authStore.userFullName?.trim()
  return fullName && fullName.length > 0 ? fullName : t('common.labels.user', 'User')
})
const userEmail = computed(() => authStore.user?.email || '')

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
  // Fallback: derive slug from name
  const derivedSlug = name.toLowerCase().replace(/\s+/g, '_').replace(/[^a-z0-9_]/g, '')
  const fallback = t(`common.roles.${derivedSlug}`, '')
  return fallback || name
})
const userInitials = computed(() => {
  const name = userFullName.value
  const parts = name.split(' ')
  if (parts.length >= 2) {
    return `${parts[0]?.[0] || ''}${parts[1]?.[0] || ''}`.toUpperCase()
  }
  return (name[0] || 'U').toUpperCase()
})
// ... (skip down to template changes)
// Wait, I can't skip in one replacement block unless I use multi_replace.
// I'll use multi_replace for AppHeader.vue.

const orgName = ref('')

onMounted(async () => {
  const tenantId = authStore.user?.tenantId
  if (!tenantId) return
  // Check cache first
  const cached = localStorage.getItem(`maagi_org_name_${tenantId}`)
  if (cached) {
    orgName.value = cached
    return
  }
  try {
    const tenant = await getCurrentTenant()
    orgName.value = tenant.name || ''
    if (tenant.name) localStorage.setItem(`maagi_org_name_${tenantId}`, tenant.name)
  } catch {
    // Fallback: derive from email domain
    const email = authStore.user?.email || ''
    const domain = email.split('@')[1]
    if (domain) {
      const name = domain.split('.')[0] ?? ''
      orgName.value = name ? name.charAt(0).toUpperCase() + name.slice(1) : ''
    }
  }
})

const userDropdownOpen = ref(false)
const languageDropdownOpen = ref(false)
const notificationDropdownOpen = ref(false)
const notifications = ref<NotificationItem[]>([])
const notificationsLoading = ref(false)
const unreadCount = ref(0)

async function loadNotifications() {
  notificationsLoading.value = true
  try {
    const res = await notificationApi.getNotifications({ limit: 10 })
    notifications.value = res.notifications ?? []
    unreadCount.value = res.unread_count ?? 0
  } catch {
    notifications.value = []
  } finally {
    notificationsLoading.value = false
  }
}

watch(notificationDropdownOpen, (open) => {
  if (open) loadNotifications()
})

function formatNotificationTime(dateString: string): string {
  if (!dateString) return '—'
  const d = new Date(dateString)
  if (Number.isNaN(d.getTime())) return dateString
  const now = new Date()
  const diffMs = now.getTime() - d.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)
  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`
  return d.toLocaleDateString(undefined, { dateStyle: 'short' })
}

const allLanguages = [
  { code: 'en', name: 'English', flag: '🇺🇸' },
  { code: 'fr', name: 'Français', flag: '🇫🇷' },
]

const availableLanguages = computed(() => {
  const browserLang = (navigator.language || '').split('-')[0]
  if (browserLang === 'fr') return [...allLanguages].reverse()
  return allLanguages
})

const currentLanguage = computed(() => {
  const lang = i18next.language || 'en'
  const langCode = lang.split('-')[0] || 'en'
  return availableLanguages.value.find((l) => l.code.startsWith(langCode)) || availableLanguages.value[0]
})

const handleLogout = async () => {
  userDropdownOpen.value = false
  try {
    await authStore.logout()
    await router.push('/login')
  } catch (error) {
    console.error('Logout failed:', error)
  }
}

const handleNotifications = () => {
  notificationDropdownOpen.value = !notificationDropdownOpen.value
}

const handleLanguageChange = (langCode: string) => {
  i18next.changeLanguage(langCode)
  languageDropdownOpen.value = false
}

const closeAllDropdowns = () => {
  userDropdownOpen.value = false
  languageDropdownOpen.value = false
  notificationDropdownOpen.value = false
}
</script>

<template>
  <header
    class="hidden md:flex h-16 border-b border-zinc-200 items-center justify-between px-4 sm:px-6 lg:px-8 relative z-50"
    style="backdrop-filter: blur(8px); background: rgba(255, 255, 255, 0.8);"
  >
    <!-- Left section: Sidebar expand + Org brand -->
    <div class="flex items-center gap-3">
      <button
        v-if="sidebarCollapsed"
        @click="toggleSidebar"
        class="h-8 w-8 inline-flex items-center justify-center rounded-lg hover:bg-slate-100 transition-colors text-slate-400 hover:text-slate-700"
        :aria-label="$t('common.expandSidebar')"
      >
        <PanelLeftOpen class="h-4 w-4" />
      </button>
    <div v-if="orgName" class="flex items-center gap-2 px-3 py-1.5 bg-slate-100/50 border border-slate-200/60 rounded-2xl cursor-pointer hover:bg-slate-100 transition shadow-sm">
      <div class="w-5 h-5 bg-slate-900 rounded-2xl text-white flex items-center justify-center text-[10px] font-bold">
        {{ orgName.charAt(0).toUpperCase() }}
      </div>
      <span class="text-xs font-bold text-slate-700">{{ orgName }}</span>
      <ChevronDown class="w-3 h-3 text-slate-400" />
    </div>
    <div v-else />
    </div>

    <!-- Right section: Language, Notifications, User info, and dropdown -->
    <div class="flex items-center gap-4">
      <!-- Language Switcher -->
      <div class="relative">
        <button
          @click="languageDropdownOpen = !languageDropdownOpen"
          class="text-zinc-600 hover:text-primary transition-colors p-2 hover:bg-primary-50 rounded-lg flex items-center gap-2"
          :aria-label="$t('common.changeLanguage')"
        >
          <Languages class="h-5 w-5" />
          <span class="text-sm font-medium">{{ currentLanguage?.flag || '🇺🇸' }}</span>
        </button>

        <!-- Language Dropdown -->
        <Transition name="dropdown">
          <div
            v-if="languageDropdownOpen"
            class="absolute top-12 right-0 bg-white border border-zinc-200 rounded-lg shadow-lg py-2 min-w-[160px] z-50"
          >
            <button
              v-for="lang in availableLanguages"
              :key="lang.code"
              @click="handleLanguageChange(lang.code)"
              :class="[
                'w-full px-4 py-2 text-left text-sm transition-colors',
                currentLanguage?.code === lang.code
                  ? 'bg-zinc-50 text-zinc-900 font-medium'
                  : 'text-zinc-700 hover:bg-zinc-50',
              ]"
            >
              <div class="flex items-center gap-2">
                <span>{{ lang.flag }}</span>
                <span>{{ lang.name }}</span>
              </div>
            </button>
          </div>
        </Transition>
      </div>

      <!-- Notifications -->
      <div class="relative">
        <button
          @click="handleNotifications"
          class="text-zinc-600 hover:text-primary transition-colors p-2 hover:bg-primary-50 rounded-lg relative"
          :aria-label="$t('common.notifications.title')"
        >
          <Bell class="h-5 w-5" />
          <span
            v-if="unreadCount > 0"
            class="absolute top-1 right-1 h-2 w-2 bg-[#DC2626] rounded-full min-w-[8px]"
            aria-hidden="true"
          />
        </button>
        <Transition name="dropdown">
          <div
            v-if="notificationDropdownOpen"
            class="absolute top-12 right-0 w-[360px] max-h-[400px] flex flex-col bg-white border border-zinc-200 rounded-2xl shadow-lg z-50 overflow-hidden"
          >
            <div class="px-4 py-3 border-b border-[#E2E8F0] flex items-center justify-between">
              <span class="text-sm font-semibold text-[#0F172A]">{{ t('navigation.notifications', 'Notifications') }}</span>
              <router-link
                :to="{ name: 'notification-center' }"
                class="text-sm font-medium text-primary hover:underline"
                @click="notificationDropdownOpen = false"
              >
                {{ t('common.viewAll', 'View all') }}
              </router-link>
            </div>
            <div class="overflow-y-auto flex-1 min-h-0">
              <div v-if="notificationsLoading" class="p-6 text-center text-sm text-[#64748B]">
                {{ t('common.loading', 'Loading...') }}
              </div>
              <template v-else-if="notifications.length === 0">
                <div class="p-6 text-center text-sm text-[#64748B]">
                  {{ t('notifications.empty', 'No notifications yet') }}
                </div>
              </template>
              <ul v-else class="py-1">
                <li
                  v-for="n in notifications"
                  :key="n.id"
                  class="px-4 py-3 hover:bg-[#F8FAFC] border-b border-[#F1F5F9] last:border-b-0"
                  :class="{ 'bg-primary-50/50': !n.read_at }"
                >
                  <p class="text-sm font-medium text-[#0F172A] line-clamp-1">{{ n.title || 'Notification' }}</p>
                  <p class="text-xs text-[#64748B] mt-0.5 line-clamp-2">{{ n.message }}</p>
                  <p class="text-xs text-[#94A3B8] mt-1">{{ formatNotificationTime(n.created_at) }}</p>
                </li>
              </ul>
            </div>
          </div>
        </Transition>
      </div>

      <!-- User avatar + popup -->
      <div class="relative">
        <button
          @click="userDropdownOpen = !userDropdownOpen"
          class="flex items-center gap-2.5 px-2 py-1.5 rounded-xl hover:bg-zinc-50 transition-colors"
          :aria-label="$t('common.userMenu')"
        >
          <div class="text-right hidden sm:block">
            <p class="text-sm font-medium text-zinc-900">{{ userFullName }}</p>
            <p v-if="translatedRoleName" class="text-[10px] text-zinc-400 font-medium">{{ translatedRoleName }}</p>
          </div>
          <div class="h-9 w-9 rounded-xl bg-zinc-900 flex items-center justify-center">
            <span class="text-xs font-semibold text-white">{{ userInitials }}</span>
          </div>
        </button>

        <!-- Dark popup -->
        <Transition name="dropdown">
          <div
            v-if="userDropdownOpen"
            class="absolute top-full mt-2 right-0 w-64 bg-zinc-900 rounded-xl shadow-xl border border-zinc-800 overflow-hidden z-50"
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
              <router-link
                to="/profile"
                class="flex items-center gap-3 px-4 py-2.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white transition-colors"
                @click="userDropdownOpen = false"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" /></svg>
                {{ t('navigation.profile', 'My Profile') }}
              </router-link>
              <router-link
                to="/settings"
                class="flex items-center gap-3 px-4 py-2.5 text-sm text-zinc-300 hover:bg-zinc-800 hover:text-white transition-colors"
                @click="userDropdownOpen = false"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" /><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /></svg>
                {{ t('features.navigation.settings', 'Settings') }}
              </router-link>
            </div>

            <!-- Logout -->
            <div class="border-t border-zinc-800 py-1.5">
              <button
                @click="handleLogout"
                class="w-full flex items-center gap-3 px-4 py-2.5 text-sm text-red-400 hover:bg-red-500/10 hover:text-red-300 transition-colors"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" /></svg>
                {{ t('navigation.logout', 'Sign out') }}
              </button>
            </div>
          </div>
        </Transition>
      </div>
    </div>
  </header>

  <!-- Overlay to close dropdowns when clicking outside -->
  <div
    v-if="userDropdownOpen || languageDropdownOpen || notificationDropdownOpen"
    class="hidden md:block fixed inset-0 z-40"
    @click="closeAllDropdowns"
  ></div>
</template>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: all 0.2s ease;
}

.dropdown-enter-from {
  opacity: 0;
  transform: translateY(-10px);
}

.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>
