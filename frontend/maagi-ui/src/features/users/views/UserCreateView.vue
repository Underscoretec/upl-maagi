<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8">
      <div class="flex items-center space-x-4">
        <button
          @click="$router.go(-1)"
          class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
        >
          <ArrowLeftIcon class="h-5 w-5" />
        </button>
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('users.createNewUser') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ t('users.addUserToSystem') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Form -->
    <form @submit.prevent="handleSubmit" class="space-y-8">
      <!-- Basic Information -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ t('users.basicInformation') }}</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label for="firstName" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('auth.firstName') }} *
            </label>
            <input
              id="firstName"
              v-model="form.firstName"
              type="text"
              required
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              :class="{ 'border-red-300': errors.firstName }"
            />
            <p v-if="errors.firstName" class="mt-1 text-sm text-red-600">{{ errors.firstName }}</p>
          </div>

          <div>
            <label for="lastName" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('auth.lastName') }} *
            </label>
            <input
              id="lastName"
              v-model="form.lastName"
              type="text"
              required
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              :class="{ 'border-red-300': errors.lastName }"
            />
            <p v-if="errors.lastName" class="mt-1 text-sm text-red-600">{{ errors.lastName }}</p>
          </div>

          <div>
            <label for="email" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('auth.email') }} *
            </label>
            <input
              id="email"
              v-model="form.email"
              type="email"
              required
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              :class="{ 'border-red-300': errors.email }"
            />
            <p v-if="errors.email" class="mt-1 text-sm text-red-600">{{ errors.email }}</p>
          </div>

          <div>
            <label for="phone" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('auth.phone') }}
            </label>
            <input
              id="phone"
              v-model="form.phone"
              type="tel"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>

          <div>
            <label for="userType" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.userType') }} *
            </label>
            <select
              id="userType"
              v-model="form.userType"
              required
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              :class="{ 'border-red-300': errors.userType }"
            >
              <option value="">{{ t('users.selectUserType') }}</option>
              <option value="admin">{{ t('users.userTypes.admin') }}</option>
              <option value="manager">{{ t('users.userTypes.manager') }}</option>
              <option value="owner">{{ t('users.userTypes.owner') }}</option>
              <option value="tenant">{{ t('users.userTypes.tenant') }}</option>
            </select>
            <p v-if="errors.userType" class="mt-1 text-sm text-red-600">{{ errors.userType }}</p>
          </div>
        </div>
      </div>

      <!-- Role Assignment -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ t('users.roleAssignment') }}</h2>
        <div class="space-y-4">
          <div v-if="availableRoles.length === 0" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
            <p class="mt-2 text-sm text-gray-500">{{ t('users.loadingRoles') }}</p>
          </div>
          <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            <div
              v-for="role in availableRoles"
              :key="role.id"
              class="relative flex items-start p-4 border rounded-lg cursor-pointer hover:bg-gray-50"
              :class="{
                'border-primary-500 bg-primary-50': form.roleIds.includes(role.id),
                'border-gray-300': !form.roleIds.includes(role.id)
              }"
              @click="toggleRole(role.id, $event)"
            >
              <div class="flex items-center h-5">
                <input
                  :id="`role-${role.id}`"
                  type="checkbox"
                  :checked="form.roleIds.includes(role.id)"
                  @change="toggleRole(role.id, $event)"
                  @click.stop
                  class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                />
              </div>
              <div class="ml-3 flex-1">
                <label :for="`role-${role.id}`" class="font-medium text-gray-900 cursor-pointer">
                  {{ role.name }}
                </label>
                <p class="text-sm text-gray-500">{{ role.description }}</p>
                <div class="mt-2">
                  <span
                    class="inline-flex px-2 py-1 text-xs font-medium rounded-md"
                    :style="{ backgroundColor: role.color + '20', color: role.color }"
                  >
                    {{ t('users.userCount', role.userCount) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
          <p v-if="errors.roleIds" class="text-sm text-red-600">{{ errors.roleIds }}</p>
        </div>
      </div>

      <!-- Profile Information -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ t('users.profileInformation') }}</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div class="md:col-span-2">
            <label for="bio" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.bio') }}
            </label>
            <textarea
              id="bio"
              v-model="form.profile!.bio"
              rows="3"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
:placeholder="t('users.placeholders.bio')"
            ></textarea>
          </div>

          <div>
            <label for="website" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.website') }}
            </label>
            <input
              id="website"
              v-model="form.profile!.website"
              type="url"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
:placeholder="t('users.placeholders.website')"
            />
          </div>

          <div>
            <label for="linkedin" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.linkedin') }}
            </label>
            <input
              id="linkedin"
              v-model="form.profile!.socialLinks!.linkedin"
              type="url"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
:placeholder="t('users.placeholders.linkedin')"
            />
          </div>
        </div>
      </div>

      <!-- Address Information -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ t('users.addressInformation') }}</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div class="md:col-span-2">
            <label for="street" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.street') }}
            </label>
            <input
              id="street"
              v-model="form.profile!.address!.street"
              type="text"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>

          <div>
            <label for="city" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('property.city') }}
            </label>
            <input
              id="city"
              v-model="form.profile!.address!.city"
              type="text"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>

          <div>
            <label for="state" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.stateProvince') }}
            </label>
            <input
              id="state"
              v-model="form.profile!.address!.state"
              type="text"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>

          <div>
            <label for="postalCode" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('property.postalCode') }}
            </label>
            <input
              id="postalCode"
              v-model="form.profile!.address!.postalCode"
              type="text"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>

          <div>
            <label for="country" class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('users.country') }}
            </label>
            <input
              id="country"
              v-model="form.profile!.address!.country"
              type="text"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
        </div>
      </div>

      <!-- Notification Preferences -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ t('users.notificationPreferences') }}</h2>
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ t('users.notifications.email') }}</div>
              <div class="text-sm text-gray-500">{{ t('users.emailNotificationDesc') }}</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="form.notifications!.email"
                type="checkbox"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ t('users.notifications.sms') }}</div>
              <div class="text-sm text-gray-500">{{ t('users.smsNotificationDesc') }}</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="form.notifications!.sms"
                type="checkbox"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ t('users.notifications.push') }}</div>
              <div class="text-sm text-gray-500">{{ t('users.pushNotificationDesc') }}</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="form.notifications!.push"
                type="checkbox"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ t('users.notifications.marketing') }}</div>
              <div class="text-sm text-gray-500">{{ t('users.marketingNotificationDesc') }}</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="form.notifications!.marketing"
                type="checkbox"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>

          <div class="flex items-center justify-between">
            <div>
              <div class="text-sm font-medium text-gray-900">{{ t('users.notifications.security') }}</div>
              <div class="text-sm text-gray-500">{{ t('users.securityNotificationDesc') }}</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="form.notifications!.security"
                type="checkbox"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
            </label>
          </div>
        </div>
      </div>

      <!-- Additional Options -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ t('users.additionalOptions') }}</h2>
        <div class="space-y-4">
          <div class="flex items-center">
            <input
              id="sendInvitation"
              v-model="form.sendInvitation"
              type="checkbox"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <label for="sendInvitation" class="ml-2 text-sm text-gray-700">
              {{ t('users.sendInvitationEmail') }}
            </label>
          </div>
        </div>
      </div>

      <!-- Form Actions -->
      <div class="flex items-center justify-end space-x-4 pt-6">
        <button
          type="button"
          @click="$router.go(-1)"
          class="px-6 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          {{ t('users.common.cancel') }}
        </button>
        <button
          type="submit"
          :disabled="submitting"
          class="px-6 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="submitting" class="flex items-center">
            <svg class="animate-spin -ml-1 mr-3 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ t('users.create.creating') }}
          </span>
          <span v-else>{{ t('users.create.submit') }}</span>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { UserService } from '@/services/userService'
import type { CreateUserRequest, Role } from '@/types/user'

const router = useRouter()
const { t } = useI18n()

// Form data
const form = reactive<CreateUserRequest & { sendInvitation: boolean }>({
  email: '',
  firstName: '',
  lastName: '',
  phone: '',
  userType: '',
  roleIds: [],
  profile: {
    bio: '',
    website: '',
    socialLinks: {
      linkedin: '',
      twitter: ''
    },
    address: {
      street: '',
      city: '',
      state: '',
      postalCode: '',
      country: ''
    }
  },
  notifications: {
    email: true,
    sms: false,
    push: true,
    marketing: false,
    security: true
  },
  sendInvitation: true
})

// State
const submitting = ref(false)
const availableRoles = ref<Role[]>([])
const errors = ref<Record<string, string>>({})

// Methods
const loadRoles = async () => {
  try {
    availableRoles.value = await UserService.getRoles()
  } catch (error) {
    console.error('Failed to load roles:', error)
  }
}

const toggleRole = (roleId: string, event?: Event) => {
  // Prevent event from bubbling up
  if (event) {
    event.stopPropagation()
  }
  
  const index = form.roleIds.indexOf(roleId)
  if (index > -1) {
    form.roleIds.splice(index, 1)
  } else {
    form.roleIds.push(roleId)
  }
}

const validateForm = (): boolean => {
  errors.value = {}

  if (!form.firstName.trim()) {
    errors.value.firstName = 'First name is required'
  }

  if (!form.lastName.trim()) {
    errors.value.lastName = 'Last name is required'
  }

  if (!form.email.trim()) {
    errors.value.email = 'Email is required'
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errors.value.email = 'Please enter a valid email address'
  }

  if (!form.userType) {
    errors.value.userType = 'User type is required'
  }

  if (form.roleIds.length === 0) {
    errors.value.roleIds = 'At least one role must be selected'
  }

  return Object.keys(errors.value).length === 0
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  submitting.value = true
  try {
    const userData: CreateUserRequest = {
      email: form.email,
      firstName: form.firstName,
      lastName: form.lastName,
      phone: form.phone || undefined,
      userType: form.userType,
      roleIds: form.roleIds,
      profile: form.profile,
      notifications: form.notifications,
      sendInvitation: form.sendInvitation
    }

    await UserService.createUser(userData)
    router.push({ name: 'users-list' })
  } catch (error) {
    console.error('Failed to create user:', error)
    // Handle error appropriately
  } finally {
    submitting.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadRoles()
})
</script>