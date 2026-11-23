<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('user.profile') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('user.profilePage.subtitle') }}
      </p>
    </div>

    <div class="card p-6">
      <!-- Header block -->
      <div
        class="flex flex-col items-center gap-4 border-b border-gray-200 pb-6 text-center sm:flex-row sm:items-center sm:text-left"
      >
        <div
          class="flex h-20 w-20 flex-shrink-0 items-center justify-center rounded-full bg-primary-600 text-2xl font-semibold text-white"
          aria-hidden="true"
        >
          {{ userInitials }}
        </div>

        <div class="min-w-0 flex-1">
          <h2 class="truncate text-xl font-semibold text-gray-900">{{ fullName }}</h2>
          <p class="truncate text-sm text-gray-500">{{ userEmail }}</p>
          <span
            v-if="roleLabel"
            class="mt-2 inline-flex items-center rounded-full bg-primary-50 px-2.5 py-0.5 text-xs font-medium text-primary-700"
          >
            {{ roleLabel }}
          </span>
        </div>

        <router-link
          :to="{ name: 'settings' }"
          class="btn-outline inline-flex flex-shrink-0 items-center justify-center whitespace-nowrap"
        >
          <PencilSquareIcon class="mr-2 h-4 w-4" aria-hidden="true" />
          {{ $t('user.profilePage.editProfile') }}
        </router-link>
      </div>

      <!-- Details grid -->
      <dl class="mt-6 grid grid-cols-1 gap-x-6 gap-y-6 sm:grid-cols-2">
        <div>
          <dt class="text-sm font-medium text-gray-500">{{ $t('common.email') }}</dt>
          <dd class="mt-1 text-sm text-gray-900">{{ userEmail || $t('common.notSet') }}</dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500">{{ $t('common.phone') }}</dt>
          <dd class="mt-1 text-sm text-gray-900">{{ userPhone || $t('common.notSet') }}</dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500">{{ $t('user.profilePage.accountStatus') }}</dt>
          <dd class="mt-1 text-sm text-gray-900">{{ statusLabel }}</dd>
        </div>

        <div>
          <dt class="text-sm font-medium text-gray-500">{{ $t('common.preferredLanguage') }}</dt>
          <dd class="mt-1 text-sm text-gray-900">{{ languageLabel }}</dd>
        </div>
      </dl>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PencilSquareIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const authStore = useAuthStore()

const fullName = computed(() => authStore.userFullName || authStore.user?.email || '')

const userEmail = computed(() => authStore.user?.email || '')

const userPhone = computed(() => authStore.user?.phone || '')

const roleLabel = computed(() => {
  // Prefer the localized role name (roles.<slug>); fall back to the backend name,
  // then the humanized slug for any role not in the i18n map.
  const slug = authStore.userRole
  const backendName = authStore.primaryRole?.name
  if (slug) {
    const key = `roles.${slug}`
    const translated = t(key)
    if (translated !== key) return translated
  }
  if (backendName) return backendName
  return slug ? String(slug).replace(/_/g, ' ') : ''
})

const statusLabel = computed(() => {
  const status = authStore.user?.status
  if (!status) return t('common.notSet')
  return t(`user.${status}`, status)
})

const languageLabel = computed(() => {
  const lang = authStore.user?.preferredLanguage
  if (lang === 'fr') return t('user.profilePage.language.fr')
  if (lang === 'en') return t('user.profilePage.language.en')
  return t('common.notSet')
})

const userInitials = computed(() => {
  const user = authStore.user
  if (user) {
    const firstName = (user as any).firstName || (user as any).first_name || ''
    const lastName = (user as any).lastName || (user as any).last_name || ''

    if (firstName && lastName) {
      return `${firstName[0]}${lastName[0]}`.toUpperCase()
    }

    if (user.email) {
      return user.email[0].toUpperCase()
    }
  }
  return 'U'
})
</script>
