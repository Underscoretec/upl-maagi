<template>
  <div class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-3xl mx-auto space-y-6">

      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900">{{ $t('owner.portal.settings.title') }}</h1>
        <p class="mt-2 text-gray-600">{{ $t('owner.portal.settings.subtitle') }}</p>
      </div>

      <!-- Profile Section -->
      <div class="card p-6">
        <h2 class="text-xl font-semibold text-gray-900 mb-4">{{ $t('owner.portal.settings.profileTitle') }}</h2>
        <div class="space-y-4">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('owner.firstName') }}</label>
              <div class="mt-1 block w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700">
                {{ userFirstName || '—' }}
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('owner.lastName') }}</label>
              <div class="mt-1 block w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700">
                {{ userLastName || '—' }}
              </div>
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('owner.email') }}</label>
            <div class="mt-1 block w-full rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700">
              {{ userEmail || '—' }}
            </div>
          </div>
          <p class="text-sm text-gray-500 italic">{{ $t('owner.portal.settings.contactAgencyNote') }}</p>
        </div>
      </div>

      <!-- Language Preference -->
      <div class="card p-6">
        <h2 class="text-xl font-semibold text-gray-900 mb-4">{{ $t('owner.preferences') }}</h2>
        <div class="flex items-center justify-between py-3">
          <div>
            <h3 class="text-sm font-medium text-gray-900">{{ $t('owner.preferredLanguage') }}</h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.settings.languageDescription') }}</p>
          </div>
          <select
            v-model="selectedLocale"
            class="mt-1 block w-36 rounded-md border-gray-300 py-2 pl-3 pr-10 text-sm focus:border-primary-500 focus:outline-none focus:ring-primary-500"
            :aria-label="$t('owner.preferredLanguage')"
            @change="onLocaleChange"
          >
            <option value="en">{{ $t('owner.portal.settings.languageEnglish') }}</option>
            <option value="fr">{{ $t('owner.portal.settings.languageFrench') }}</option>
          </select>
        </div>
      </div>

      <!-- Notification Preferences -->
      <div class="card p-6">
        <h2 class="text-xl font-semibold text-gray-900 mb-2">{{ $t('owner.notifications') }}</h2>
        <p class="text-sm text-gray-500 mb-6">{{ $t('owner.portal.settings.notificationsDescription') }}</p>

        <div class="space-y-0 divide-y divide-gray-200">
          <!-- Email Notifications -->
          <div class="flex items-center justify-between py-4">
            <div class="pr-4">
              <h3 class="text-sm font-medium text-gray-900">{{ $t('owner.emailNotifications') }}</h3>
              <p class="text-sm text-gray-500">{{ $t('owner.portal.settings.emailNotificationsDescription') }}</p>
            </div>
            <button
              type="button"
              role="switch"
              :aria-checked="notifications.email"
              :aria-label="$t('owner.emailNotifications')"
              class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
              :class="notifications.email ? 'bg-primary-600' : 'bg-gray-200'"
              @click="toggleNotification('email')"
            >
              <span
                class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                :class="notifications.email ? 'translate-x-5' : 'translate-x-0'"
              />
            </button>
          </div>

          <!-- SMS Notifications -->
          <div class="flex items-center justify-between py-4">
            <div class="pr-4">
              <h3 class="text-sm font-medium text-gray-900">{{ $t('owner.smsNotifications') }}</h3>
              <p class="text-sm text-gray-500">{{ $t('owner.portal.settings.smsNotificationsDescription') }}</p>
            </div>
            <button
              type="button"
              role="switch"
              :aria-checked="notifications.sms"
              :aria-label="$t('owner.smsNotifications')"
              class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
              :class="notifications.sms ? 'bg-primary-600' : 'bg-gray-200'"
              @click="toggleNotification('sms')"
            >
              <span
                class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                :class="notifications.sms ? 'translate-x-5' : 'translate-x-0'"
              />
            </button>
          </div>

          <!-- In-App Notifications -->
          <div class="flex items-center justify-between py-4">
            <div class="pr-4">
              <h3 class="text-sm font-medium text-gray-900">{{ $t('owner.portal.settings.inAppNotifications') }}</h3>
              <p class="text-sm text-gray-500">{{ $t('owner.portal.settings.inAppNotificationsDescription') }}</p>
            </div>
            <button
              type="button"
              role="switch"
              :aria-checked="notifications.inApp"
              :aria-label="$t('owner.portal.settings.inAppNotifications')"
              class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
              :class="notifications.inApp ? 'bg-primary-600' : 'bg-gray-200'"
              @click="toggleNotification('inApp')"
            >
              <span
                class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                :class="notifications.inApp ? 'translate-x-5' : 'translate-x-0'"
              />
            </button>
          </div>

          <!-- Monthly Reports -->
          <div class="flex items-center justify-between py-4">
            <div class="pr-4">
              <h3 class="text-sm font-medium text-gray-900">{{ $t('owner.monthlyReports') }}</h3>
              <p class="text-sm text-gray-500">{{ $t('owner.portal.settings.monthlyReportsDescription') }}</p>
            </div>
            <button
              type="button"
              role="switch"
              :aria-checked="notifications.monthlyReports"
              :aria-label="$t('owner.monthlyReports')"
              class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
              :class="notifications.monthlyReports ? 'bg-primary-600' : 'bg-gray-200'"
              @click="toggleNotification('monthlyReports')"
            >
              <span
                class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                :class="notifications.monthlyReports ? 'translate-x-5' : 'translate-x-0'"
              />
            </button>
          </div>
        </div>

        <!-- Save confirmation -->
        <div
          v-if="savedVisible"
          class="mt-4 flex items-center gap-2 text-sm text-green-700"
          role="status"
          aria-live="polite"
        >
          <svg class="h-4 w-4 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />
          </svg>
          {{ $t('owner.portal.settings.saved') }}
        </div>
      </div>

      <!-- Navigation View Mode -->
      <div class="card p-6">
        <div class="flex-1">
          <h2 class="text-xl font-semibold text-gray-900 mb-2">{{ $t('owner.portal.settings.viewMode') }}</h2>
          <p class="text-sm text-gray-600 mb-6">{{ $t('owner.portal.settings.viewModeDescription') }}</p>

          <div class="space-y-4">
            <!-- Simple View -->
            <div
              role="radio"
              :aria-checked="isSimpleMode"
              tabindex="0"
              @click="setViewMode('simple')"
              @keydown.enter="setViewMode('simple')"
              @keydown.space.prevent="setViewMode('simple')"
              class="relative border rounded-lg p-4 cursor-pointer transition-all focus:outline-none focus:ring-2 focus:ring-primary-500"
              :class="[
                isSimpleMode
                  ? 'border-primary-500 bg-primary-50 ring-2 ring-primary-500'
                  : 'border-gray-300 hover:border-gray-400'
              ]"
            >
              <div class="flex items-start">
                <div class="flex-shrink-0">
                  <div
                    class="h-5 w-5 rounded-full border-2 flex items-center justify-center"
                    :class="isSimpleMode ? 'border-primary-500 bg-primary-500' : 'border-gray-300'"
                    aria-hidden="true"
                  >
                    <div v-if="isSimpleMode" class="h-2 w-2 rounded-full bg-white" />
                  </div>
                </div>
                <div class="ml-4 flex-1">
                  <div class="flex items-center justify-between">
                    <h3 class="text-base font-medium text-gray-900">{{ $t('owner.portal.settings.simpleView') }}</h3>
                    <span
                      v-if="isSimpleMode"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800"
                    >
                      {{ $t('owner.portal.settings.current') }}
                    </span>
                  </div>
                  <p class="mt-1 text-sm text-gray-600">{{ $t('owner.portal.settings.simpleViewDescription') }}</p>
                  <div class="mt-3 flex flex-wrap gap-2">
                    <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800">{{ $t('owner.portal.settings.flatNav') }}</span>
                    <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800">{{ $t('owner.portal.settings.mobileOptimized') }}</span>
                    <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800">{{ $t('owner.portal.settings.quickAccess') }}</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Advanced View -->
            <div
              role="radio"
              :aria-checked="isAdvancedMode"
              tabindex="0"
              @click="setViewMode('advanced')"
              @keydown.enter="setViewMode('advanced')"
              @keydown.space.prevent="setViewMode('advanced')"
              class="relative border rounded-lg p-4 cursor-pointer transition-all focus:outline-none focus:ring-2 focus:ring-primary-500"
              :class="[
                isAdvancedMode
                  ? 'border-primary-500 bg-primary-50 ring-2 ring-primary-500'
                  : 'border-gray-300 hover:border-gray-400'
              ]"
            >
              <div class="flex items-start">
                <div class="flex-shrink-0">
                  <div
                    class="h-5 w-5 rounded-full border-2 flex items-center justify-center"
                    :class="isAdvancedMode ? 'border-primary-500 bg-primary-500' : 'border-gray-300'"
                    aria-hidden="true"
                  >
                    <div v-if="isAdvancedMode" class="h-2 w-2 rounded-full bg-white" />
                  </div>
                </div>
                <div class="ml-4 flex-1">
                  <div class="flex items-center justify-between">
                    <h3 class="text-base font-medium text-gray-900">{{ $t('owner.portal.settings.advancedView') }}</h3>
                    <span
                      v-if="isAdvancedMode"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800"
                    >
                      {{ $t('owner.portal.settings.current') }}
                    </span>
                  </div>
                  <p class="mt-1 text-sm text-gray-600">{{ $t('owner.portal.settings.advancedViewDescription') }}</p>
                  <div class="mt-3 flex flex-wrap gap-2">
                    <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800">{{ $t('owner.portal.settings.hierarchicalMenus') }}</span>
                    <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800">{{ $t('owner.portal.settings.groupedFeatures') }}</span>
                    <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800">{{ $t('owner.portal.settings.desktopFocused') }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="mt-6 p-4 bg-blue-50 border border-blue-200 rounded-lg">
            <div class="flex">
              <svg class="h-5 w-5 text-blue-400 mt-0.5 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
              </svg>
              <p class="ml-3 text-sm text-blue-700">{{ $t('owner.portal.settings.viewModeInfo') }}</p>
            </div>
          </div>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useOwnerViewPreference } from '@/composables/useOwnerViewPreference'

const { locale } = useI18n()
const authStore = useAuthStore()

// -----------------------------------------------------------------------
// View mode (existing composable)
// -----------------------------------------------------------------------
const { isSimpleMode, isAdvancedMode, setViewMode, initializeViewMode } = useOwnerViewPreference()

// -----------------------------------------------------------------------
// Profile (read-only from auth store)
// -----------------------------------------------------------------------
const userFirstName = computed(() => {
  const user = authStore.user as Record<string, unknown> | null
  if (!user) return ''
  if (typeof user.firstName === 'string') return user.firstName
  if (typeof user.first_name === 'string') return user.first_name
  return ''
})

const userLastName = computed(() => {
  const user = authStore.user as Record<string, unknown> | null
  if (!user) return ''
  if (typeof user.lastName === 'string') return user.lastName
  if (typeof user.last_name === 'string') return user.last_name
  return ''
})

const userEmail = computed(() => {
  const user = authStore.user as Record<string, unknown> | null
  if (!user) return ''
  if (typeof user.email === 'string') return user.email
  return ''
})

// -----------------------------------------------------------------------
// Language preference
// -----------------------------------------------------------------------
const LOCALE_STORAGE_KEY = 'owner_portal_locale'

const selectedLocale = ref<string>(locale.value)

const onLocaleChange = () => {
  locale.value = selectedLocale.value
  localStorage.setItem(LOCALE_STORAGE_KEY, selectedLocale.value)
}

// -----------------------------------------------------------------------
// Notification preferences (local-only, persisted to localStorage)
// -----------------------------------------------------------------------
const NOTIFICATIONS_STORAGE_KEY = 'owner_portal_notifications'

interface NotificationPrefs {
  email: boolean
  sms: boolean
  inApp: boolean
  monthlyReports: boolean
}

const DEFAULT_NOTIFICATIONS: NotificationPrefs = {
  email: true,
  sms: false,
  inApp: true,
  monthlyReports: true
}

const notifications = ref<NotificationPrefs>({ ...DEFAULT_NOTIFICATIONS })
const savedVisible = ref(false)
let savedTimer: ReturnType<typeof setTimeout> | null = null

const loadNotifications = () => {
  try {
    const stored = localStorage.getItem(NOTIFICATIONS_STORAGE_KEY)
    if (stored) {
      const parsed = JSON.parse(stored) as Partial<NotificationPrefs>
      notifications.value = { ...DEFAULT_NOTIFICATIONS, ...parsed }
    }
  } catch {
    // silently use defaults if localStorage is unavailable or corrupt
  }
}

const saveNotifications = () => {
  try {
    localStorage.setItem(NOTIFICATIONS_STORAGE_KEY, JSON.stringify(notifications.value))
  } catch {
    // ignore write failures
  }
  savedVisible.value = true
  if (savedTimer !== null) clearTimeout(savedTimer)
  savedTimer = setTimeout(() => { savedVisible.value = false }, 3000)
}

const toggleNotification = (key: keyof NotificationPrefs) => {
  notifications.value[key] = !notifications.value[key]
  saveNotifications()
}

// -----------------------------------------------------------------------
// Initialisation
// -----------------------------------------------------------------------
onMounted(() => {
  initializeViewMode()
  loadNotifications()

  // Restore persisted locale
  const storedLocale = localStorage.getItem(LOCALE_STORAGE_KEY)
  if (storedLocale && (storedLocale === 'en' || storedLocale === 'fr')) {
    locale.value = storedLocale
    selectedLocale.value = storedLocale
  } else {
    selectedLocale.value = locale.value
  }
})
</script>
