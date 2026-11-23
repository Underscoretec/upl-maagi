<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('settings.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('settings.subtitle') }}
      </p>
    </div>

    <div class="lg:grid lg:grid-cols-12 lg:gap-x-5">
      <!-- Settings Navigation -->
      <aside class="py-6 px-2 sm:px-6 lg:py-0 lg:px-0 lg:col-span-3">
        <nav class="space-y-1">
          <button
            v-for="group in settingsGroups"
            :key="group.id"
            @click="activeGroup = group.id"
            :class="[
              activeGroup === group.id
                ? 'bg-primary-50 border-primary-500 text-primary-700 hover:bg-primary-50 hover:text-primary-700'
                : 'border-transparent text-gray-900 hover:bg-gray-50 hover:text-gray-900',
              'group border-l-4 px-3 py-2 flex items-center text-sm font-medium w-full text-left'
            ]"
          >
            <component 
              :is="getIcon(group.icon)" 
              :class="[
                activeGroup === group.id ? 'text-primary-500' : 'text-gray-400 group-hover:text-gray-500',
                'flex-shrink-0 -ml-1 mr-3 h-6 w-6'
              ]"
            />
            <span class="truncate">{{ groupLabel(group) }}</span>
          </button>
        </nav>
      </aside>

      <!-- Settings Content -->
      <div class="space-y-6 sm:px-6 lg:px-0 lg:col-span-9">
        <!-- Profile Settings -->
        <div v-if="activeGroup === 'profile'" class="space-y-6">
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:p-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">{{ $t('settings.profile.heading') }}</h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('settings.profile.description') }}
              </p>

              <form @submit.prevent="saveUserSettings" class="mt-6 space-y-6">
                <div class="grid grid-cols-1 gap-y-6 gap-x-4 sm:grid-cols-6">
                  <div class="sm:col-span-3">
                    <label for="firstName" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.firstName') }}</label>
                    <input
                      id="firstName"
                      v-model="userSettings.profile.firstName"
                      type="text"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    />
                  </div>

                  <div class="sm:col-span-3">
                    <label for="lastName" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.lastName') }}</label>
                    <input
                      id="lastName"
                      v-model="userSettings.profile.lastName"
                      type="text"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    />
                  </div>

                  <div class="sm:col-span-4">
                    <label for="email" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.email') }}</label>
                    <input
                      id="email"
                      v-model="userSettings.profile.email"
                      type="email"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    />
                  </div>

                  <div class="sm:col-span-3">
                    <label for="phone" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.phone') }}</label>
                    <input
                      id="phone"
                      v-model="userSettings.profile.phone"
                      type="tel"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    />
                  </div>

                  <div class="sm:col-span-3">
                    <label for="timezone" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.timezone.label') }}</label>
                    <select
                      id="timezone"
                      v-model="userSettings.profile.timezone"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option value="America/New_York">{{ $t('settings.profile.timezone.options.eastern') }}</option>
                      <option value="America/Chicago">{{ $t('settings.profile.timezone.options.central') }}</option>
                      <option value="America/Denver">{{ $t('settings.profile.timezone.options.mountain') }}</option>
                      <option value="America/Los_Angeles">{{ $t('settings.profile.timezone.options.pacific') }}</option>
                      <option value="UTC">{{ $t('settings.profile.timezone.options.utc') }}</option>
                    </select>
                  </div>

                  <div class="sm:col-span-3">
                    <label for="language" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.language.label') }}</label>
                    <select
                      id="language"
                      v-model="userSettings.profile.language"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option value="en">{{ $t('settings.profile.language.options.en') }}</option>
                      <option value="fr">{{ $t('settings.profile.language.options.fr') }}</option>
                      <option value="de">{{ $t('settings.profile.language.options.de') }}</option>
                    </select>
                  </div>

                  <div class="sm:col-span-6">
                    <label for="bio" class="block text-sm font-medium text-gray-700">{{ $t('settings.profile.bio.label') }}</label>
                    <textarea
                      id="bio"
                      v-model="userSettings.profile.bio"
                      rows="3"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                      :placeholder="$t('settings.profile.bio.placeholder')"
                    ></textarea>
                  </div>
                </div>

                <div class="flex justify-end">
                  <button
                    type="submit"
                    :disabled="saving"
                    class="ml-3 inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
                  >
                    {{ saving ? $t('settings.actions.saving') : $t('settings.actions.save') }}
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>

        <!-- Notification Settings -->
        <div v-if="activeGroup === 'notifications'" class="space-y-6">
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:p-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">{{ $t('settings.notifications.heading') }}</h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('settings.notifications.description') }}
              </p>

              <form @submit.prevent="saveUserSettings" class="mt-6 space-y-6">
                <!-- Email Notifications -->
                <div>
                  <h4 class="text-base font-medium text-gray-900">{{ $t('settings.notifications.email.heading') }}</h4>
                  <div class="mt-4 space-y-4">
                    <div class="flex items-start">
                      <div class="flex items-center h-5">
                        <input
                          id="email-enabled"
                          v-model="userSettings.notifications.email.enabled"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                      </div>
                      <div class="ml-3 text-sm">
                        <label for="email-enabled" class="font-medium text-gray-700">{{ $t('settings.notifications.email.enableLabel') }}</label>
                        <p class="text-gray-500">{{ $t('settings.notifications.email.enableDescription') }}</p>
                      </div>
                    </div>

                    <div v-if="userSettings.notifications.email.enabled" class="ml-7 space-y-3">
                      <div class="flex items-center">
                        <input
                          id="email-property"
                          v-model="userSettings.notifications.email.propertyUpdates"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                        <label for="email-property" class="ml-3 text-sm text-gray-700">{{ $t('settings.notifications.email.propertyUpdates') }}</label>
                      </div>
                      <div class="flex items-center">
                        <input
                          id="email-system"
                          v-model="userSettings.notifications.email.systemAlerts"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                        <label for="email-system" class="ml-3 text-sm text-gray-700">{{ $t('settings.notifications.email.systemAlerts') }}</label>
                      </div>
                      <div class="flex items-center">
                        <input
                          id="email-maintenance"
                          v-model="userSettings.notifications.email.maintenanceNotifications"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                        <label for="email-maintenance" class="ml-3 text-sm text-gray-700">{{ $t('settings.notifications.email.maintenanceNotifications') }}</label>
                      </div>
                      <div class="flex items-center">
                        <input
                          id="email-reports"
                          v-model="userSettings.notifications.email.financialReports"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                        <label for="email-reports" class="ml-3 text-sm text-gray-700">{{ $t('settings.notifications.email.financialReports') }}</label>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Push Notifications -->
                <div>
                  <h4 class="text-base font-medium text-gray-900">{{ $t('settings.notifications.push.heading') }}</h4>
                  <div class="mt-4 space-y-4">
                    <div class="flex items-start">
                      <div class="flex items-center h-5">
                        <input
                          id="push-enabled"
                          v-model="userSettings.notifications.push.enabled"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                      </div>
                      <div class="ml-3 text-sm">
                        <label for="push-enabled" class="font-medium text-gray-700">{{ $t('settings.notifications.push.enableLabel') }}</label>
                        <p class="text-gray-500">{{ $t('settings.notifications.push.enableDescription') }}</p>
                      </div>
                    </div>

                    <div v-if="userSettings.notifications.push.enabled" class="ml-7 space-y-3">
                      <div class="flex items-center">
                        <input
                          id="push-property"
                          v-model="userSettings.notifications.push.propertyUpdates"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                        <label for="push-property" class="ml-3 text-sm text-gray-700">{{ $t('settings.notifications.push.propertyUpdates') }}</label>
                      </div>
                      <div class="flex items-center">
                        <input
                          id="push-system"
                          v-model="userSettings.notifications.push.systemAlerts"
                          type="checkbox"
                          class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                        />
                        <label for="push-system" class="ml-3 text-sm text-gray-700">{{ $t('settings.notifications.push.systemAlerts') }}</label>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="flex justify-end">
                  <button
                    type="submit"
                    :disabled="saving"
                    class="ml-3 inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
                  >
                    {{ saving ? $t('settings.actions.saving') : $t('settings.actions.save') }}
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>

        <!-- Security Settings -->
        <div v-if="activeGroup === 'security'" class="space-y-6">
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:p-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">{{ $t('settings.security.heading') }}</h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('settings.security.description') }}
              </p>

              <form @submit.prevent="saveUserSettings" class="mt-6 space-y-6">
                <div class="space-y-4">
                  <div class="flex items-start">
                    <div class="flex items-center h-5">
                      <input
                        id="two-factor"
                        v-model="userSettings.security.twoFactorAuthentication"
                        type="checkbox"
                        class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                      />
                    </div>
                    <div class="ml-3 text-sm">
                      <label for="two-factor" class="font-medium text-gray-700">{{ $t('settings.security.twoFactor.label') }}</label>
                      <p class="text-gray-500">{{ $t('settings.security.twoFactor.description') }}</p>
                    </div>
                  </div>

                  <div class="flex items-start">
                    <div class="flex items-center h-5">
                      <input
                        id="login-notifications"
                        v-model="userSettings.security.loginNotifications"
                        type="checkbox"
                        class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                      />
                    </div>
                    <div class="ml-3 text-sm">
                      <label for="login-notifications" class="font-medium text-gray-700">{{ $t('settings.security.loginNotifications.label') }}</label>
                      <p class="text-gray-500">{{ $t('settings.security.loginNotifications.description') }}</p>
                    </div>
                  </div>

                  <div>
                    <label for="session-timeout" class="block text-sm font-medium text-gray-700">{{ $t('settings.security.sessionTimeout.label') }}</label>
                    <select
                      id="session-timeout"
                      v-model="userSettings.security.sessionTimeout"
                      class="mt-1 block w-full max-w-xs border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option :value="15">{{ $t('settings.security.sessionTimeout.options.min15') }}</option>
                      <option :value="30">{{ $t('settings.security.sessionTimeout.options.min30') }}</option>
                      <option :value="60">{{ $t('settings.security.sessionTimeout.options.hour1') }}</option>
                      <option :value="120">{{ $t('settings.security.sessionTimeout.options.hour2') }}</option>
                      <option :value="480">{{ $t('settings.security.sessionTimeout.options.hour8') }}</option>
                    </select>
                    <p class="mt-1 text-sm text-gray-500">{{ $t('settings.security.sessionTimeout.description') }}</p>
                  </div>
                </div>

                <div class="flex justify-end">
                  <button
                    type="submit"
                    :disabled="saving"
                    class="ml-3 inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
                  >
                    {{ saving ? $t('settings.actions.saving') : $t('settings.actions.save') }}
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>

        <!-- Privacy Settings -->
        <div v-if="activeGroup === 'privacy'" class="space-y-6">
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:p-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">{{ $t('settings.privacy.heading') }}</h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('settings.privacy.description') }}
              </p>

              <form @submit.prevent="saveUserSettings" class="mt-6 space-y-6">
                <div class="space-y-4">
                  <div>
                    <label for="profile-visibility" class="block text-sm font-medium text-gray-700">{{ $t('settings.privacy.profileVisibility.label') }}</label>
                    <select
                      id="profile-visibility"
                      v-model="userSettings.privacy.profileVisibility"
                      class="mt-1 block w-full max-w-xs border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                    >
                      <option value="public">{{ $t('settings.privacy.profileVisibility.options.public') }}</option>
                      <option value="team">{{ $t('settings.privacy.profileVisibility.options.team') }}</option>
                      <option value="private">{{ $t('settings.privacy.profileVisibility.options.private') }}</option>
                    </select>
                    <p class="mt-1 text-sm text-gray-500">{{ $t('settings.privacy.profileVisibility.description') }}</p>
                  </div>

                  <div class="flex items-start">
                    <div class="flex items-center h-5">
                      <input
                        id="activity-tracking"
                        v-model="userSettings.privacy.activityTracking"
                        type="checkbox"
                        class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                      />
                    </div>
                    <div class="ml-3 text-sm">
                      <label for="activity-tracking" class="font-medium text-gray-700">{{ $t('settings.privacy.activityTracking.label') }}</label>
                      <p class="text-gray-500">{{ $t('settings.privacy.activityTracking.description') }}</p>
                    </div>
                  </div>

                  <div class="flex items-start">
                    <div class="flex items-center h-5">
                      <input
                        id="data-sharing"
                        v-model="userSettings.privacy.dataSharing"
                        type="checkbox"
                        class="focus:ring-primary-500 h-4 w-4 text-primary-600 border-gray-300 rounded"
                      />
                    </div>
                    <div class="ml-3 text-sm">
                      <label for="data-sharing" class="font-medium text-gray-700">{{ $t('settings.privacy.dataSharing.label') }}</label>
                      <p class="text-gray-500">{{ $t('settings.privacy.dataSharing.description') }}</p>
                    </div>
                  </div>
                </div>

                <div class="flex justify-end">
                  <button
                    type="submit"
                    :disabled="saving"
                    class="ml-3 inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
                  >
                    {{ saving ? $t('settings.actions.saving') : $t('settings.actions.save') }}
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>

        <!-- Coming Soon for other sections -->
        <div v-if="!['profile', 'notifications', 'security', 'privacy'].includes(activeGroup)" class="bg-white shadow rounded-lg">
          <div class="px-4 py-5 sm:p-6 text-center">
            <CogIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-2 text-sm font-medium text-gray-900">{{ getCurrentGroupName }}</h3>
            <p class="mt-1 text-sm text-gray-500">{{ $t('settings.comingSoon') }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Success Message -->
    <div
      v-if="showSuccess"
      class="fixed bottom-4 right-4 bg-green-50 border border-green-200 rounded-md p-4 shadow-lg"
    >
      <div class="flex">
        <CheckCircleIcon class="h-5 w-5 text-green-400" />
        <div class="ml-3">
          <p class="text-sm text-green-800">{{ $t('settings.success') }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CogIcon,
  UserIcon,
  BellIcon,
  ShieldCheckIcon,
  EyeIcon,
  PuzzlePieceIcon,
  BuildingOfficeIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import { SettingsService } from '@/services/settingsService'
import type { UserSettings, SettingsGroup } from '@/types/settings'
import { useAuthStore } from '@/stores/auth'
import { setLocale } from '@/i18n/enhancedI18n'

const { t } = useI18n()
const authStore = useAuthStore()

// State
const activeGroup = ref('profile')
const userSettings = ref<UserSettings>({
  profile: {
    firstName: '',
    lastName: '',
    email: '',
    phone: '',
    timezone: '',
    language: '',
    bio: ''
  },
  notifications: {
    email: {
      enabled: true,
      propertyUpdates: true,
      systemAlerts: true,
      maintenanceNotifications: true,
      financialReports: false,
      marketing: false
    },
    sms: {
      enabled: false,
      emergencyOnly: true,
      systemAlerts: true
    },
    push: {
      enabled: true,
      propertyUpdates: true,
      systemAlerts: true,
      maintenanceNotifications: true,
      financialReports: false,
      marketing: false
    }
  },
  security: {
    twoFactorAuthentication: false,
    sessionTimeout: 30,
    loginNotifications: true,
    passwordReminder: true,
    securityAlerts: true
  },
  privacy: {
    profileVisibility: 'private',
    activityTracking: false,
    dataSharing: false,
    analyticsCollection: true
  }
} as UserSettings)
const settingsGroups = ref<SettingsGroup[]>([])
const saving = ref(false)
const showSuccess = ref(false)

// Computed
const getCurrentGroupName = computed(() => {
  const group = settingsGroups.value.find(g => g.id === activeGroup.value)
  return group ? groupLabel(group) : t('settings.title')
})

// Methods
// Settings groups are fetched from SettingsService (API/mock data), so their
// `name` isn't translatable at the source. Known group ids (profile,
// notifications, security, privacy) resolve to i18n keys here; any other id
// falls back to the raw name from the service.
const groupLabel = (group: SettingsGroup) => {
  const key = `settings.tabs.${group.id}`
  const translated = t(key)
  return translated !== key ? translated : group.name
}

const getIcon = (iconName: string) => {
  const icons: Record<string, any> = {
    user: UserIcon,
    bell: BellIcon,
    shield: ShieldCheckIcon,
    eye: EyeIcon,
    cog: CogIcon,
    puzzle: PuzzlePieceIcon,
    building: BuildingOfficeIcon
  }
  return icons[iconName] || CogIcon
}

const loadSettings = async () => {
  try {
    const [groups, user] = await Promise.all([
      SettingsService.getSettingsGroups(),
      SettingsService.getUserSettings()
    ])
    
    settingsGroups.value = groups.filter(group => !group.adminOnly) // Only show user settings for now
    userSettings.value = user
    // Profile section reflects the REAL signed-in user (name/email/phone/language)
    // — not the service's mock. Notifications/security/privacy stay service-backed.
    const u = authStore.user
    if (u) {
      userSettings.value.profile = {
        ...userSettings.value.profile,
        firstName: u.firstName || '',
        lastName: u.lastName || '',
        email: u.email || '',
        phone: (u as { phone?: string }).phone || '',
        language: (u as { preferredLanguage?: string }).preferredLanguage || 'en',
        bio: (u as { bio?: string }).bio || '', // no backend bio field yet — don't show mock text
      }
    }
  } catch (error) {
    console.error('Failed to load settings:', error)
  }
}

const saveUserSettings = async () => {
  saving.value = true
  try {
    // Persist the real profile fields to the account (PUT /users/profile).
    const p = userSettings.value.profile
    await authStore.updateProfile({
      first_name: p.firstName,
      last_name: p.lastName,
      phone: p.phone,
      preferred_language: p.language,
    } as Record<string, unknown>)
    // Apply the chosen language to the UI immediately.
    if (p.language === 'en' || p.language === 'fr') setLocale(p.language)
    // Non-profile preferences (notifications/security/privacy) remain
    // service-backed for now.
    await SettingsService.updateUserSettings(userSettings.value)
    showSuccess.value = true
    setTimeout(() => {
      showSuccess.value = false
    }, 3000)
  } catch (error) {
    console.error('Failed to save settings:', error)
  } finally {
    saving.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadSettings()
})
</script>