<template>
  <header class="bg-white shadow-sm">
    <div class="px-4 sm:px-6 lg:px-8">
      <div class="flex h-16 items-center justify-between">
        <!-- Page title -->
        <div class="flex items-center">
          <h1 class="text-lg font-semibold text-gray-900">
            {{ pageTitle }}
          </h1>
        </div>

        <!-- Right side actions -->
        <div class="flex items-center space-x-4">
          <!-- Notifications -->
          <button
            type="button"
            class="rounded-full bg-white p-1 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
          >
            <BellIcon class="h-6 w-6" />
          </button>

          <!-- Tenant Switcher -->
          <TenantSwitcher />

          <!-- User menu -->
          <div class="relative">
            <button
              @click="userMenuOpen = !userMenuOpen"
              type="button"
              class="flex items-center rounded-full bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
            >
              <div class="h-8 w-8 rounded-full bg-primary-600 text-white flex items-center justify-center">
                {{ userInitials }}
              </div>
            </button>

            <!-- Dropdown menu -->
            <div
              v-show="userMenuOpen"
              @click.away="userMenuOpen = false"
              class="absolute right-0 z-10 mt-2 w-48 origin-top-right rounded-md bg-white py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
            >
              <router-link
                :to="{ name: 'profile' }"
                class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                @click="userMenuOpen = false"
              >
                {{ $t('navigation.myProfile') }}
              </router-link>
              <router-link
                :to="{ name: 'settings' }"
                class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                @click="userMenuOpen = false"
              >
                {{ $t('settings.title') }}
              </router-link>
              <hr class="my-1" />
              <button
                @click="toggleLanguage"
                class="flex items-center w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <span class="mr-2">{{ currentLocaleFlag }}</span>
                {{ currentLocaleLabel }}
              </button>
              <hr class="my-1" />
              <button
                @click="handleLogout"
                class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                {{ $t('navigation.signOut') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { BellIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import TenantSwitcher from '@/features/tenants/components/TenantSwitcher.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { locale, t } = useI18n()

const userMenuOpen = ref(false)

const currentLocaleFlag = computed(() => locale.value === 'fr' ? '🇫🇷' : '🇬🇧')
const currentLocaleLabel = computed(() =>
  locale.value === 'fr'
    ? t('settings.header.language.switchToEnglish')
    : t('settings.header.language.switchToFrench')
)

function toggleLanguage() {
  const newLocale = locale.value === 'fr' ? 'en' : 'fr'
  // Applies immediately AND persists to the account (when logged in).
  authStore.setPreferredLanguage(newLocale as 'en' | 'fr')
  userMenuOpen.value = false
}

const userInitials = computed(() => {
  if (authStore.user) {
    const firstName = authStore.user.firstName || authStore.user.first_name || ''
    const lastName = authStore.user.lastName || authStore.user.last_name || ''

    if (firstName && lastName) {
      return `${firstName[0]}${lastName[0]}`.toUpperCase()
    }

    // Fallback to email initial if name not available
    if (authStore.user.email) {
      return authStore.user.email[0].toUpperCase()
    }
  }
  return 'U'
})

const pageTitle = computed(() => {
  // Property routes use i18n keys (verified flat strings in both EN+FR).
  // Other routes still use literals — their navigation.* keys are role-aware
  // nested objects with inconsistent shapes between EN and FR; switching them
  // requires picking the right subkey per UI profile and is out of scope here.
  // Views that render their own page H1 are intentionally omitted here so the
  // top bar doesn't duplicate the title (it carries context, not the page name).
  const i18nKeys: Record<string, string> = {
    'properties-create': 'property.createProperty',
    'properties-detail': 'property.details'
  }
  const literals: Record<string, string> = {
    'users-list': 'Users',
    'profile': 'Profile',
    'settings': 'Settings',
    'reports': 'Reports'
  }
  const routeName = route.name as string
  if (i18nKeys[routeName]) return t(i18nKeys[routeName])
  // No brand fallback — the top bar carries context, not branding (the MAAGI
  // wordmark lives in the sidebar only). Pages render their own H1 title.
  return literals[routeName] || ''
})

async function handleLogout() {
  await authStore.logout()
  router.push({ name: 'login' })
}
</script>