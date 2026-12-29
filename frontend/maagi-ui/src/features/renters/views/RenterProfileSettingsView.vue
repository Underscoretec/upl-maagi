<template>
  <div class="p-6 max-w-4xl mx-auto">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('renter.profile.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.profile.subtitle') }}
      </p>
    </div>

    <!-- Tab Navigation -->
    <div class="border-b border-gray-200 mb-6">
      <nav class="-mb-px flex space-x-8">
        <button
          @click="activeTab = 'profile'"
          :class="[
            'py-2 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
            activeTab === 'profile'
              ? 'border-blue-500 text-blue-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
        >
          {{ $t('common.nav.myProfile') }}
        </button>
        <button
          @click="activeTab = 'preferences'"
          :class="[
            'py-2 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
            activeTab === 'preferences'
              ? 'border-blue-500 text-blue-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
        >
          {{ $t('common.nav.preferences') }}
        </button>
      </nav>
    </div>

    <!-- Profile Tab -->
    <div v-show="activeTab === 'profile'">
      <!-- Loading -->
      <div v-if="isLoading" class="space-y-6">
        <div class="card p-6 animate-pulse">
          <div class="flex items-center space-x-4 mb-6">
            <div class="h-16 w-16 rounded-full bg-gray-200"></div>
            <div class="space-y-2">
              <div class="h-5 bg-gray-200 rounded w-48"></div>
              <div class="h-4 bg-gray-200 rounded w-32"></div>
            </div>
          </div>
          <div class="space-y-3">
            <div class="h-4 bg-gray-200 rounded w-full"></div>
            <div class="h-4 bg-gray-200 rounded w-3/4"></div>
            <div class="h-4 bg-gray-200 rounded w-1/2"></div>
          </div>
        </div>
      </div>

      <!-- Error -->
      <div v-else-if="error" class="card p-6">
        <div class="flex items-center space-x-3 text-red-600">
          <ExclamationTriangleIcon class="h-5 w-5" />
          <p class="text-sm">{{ error }}</p>
        </div>
        <button
          @click="fetchProfile"
          class="mt-3 text-sm text-blue-600 hover:text-blue-500"
        >
          {{ $t('common.retry', 'Retry') }}
        </button>
      </div>

      <!-- Profile Content -->
      <div v-else-if="profile" class="space-y-6">
        <!-- Profile Header Card -->
        <div class="card p-6">
          <div class="flex items-center space-x-4">
            <div class="h-16 w-16 rounded-full bg-blue-100 flex items-center justify-center">
              <UserIcon class="h-8 w-8 text-blue-600" />
            </div>
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ titledPartyName(profile, t) }}
              </h2>
              <p class="text-sm text-gray-500">{{ profile.email }}</p>
              <div class="flex items-center gap-2 mt-1">
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                  :class="profile.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'"
                >
                  {{ $t(`renter.status.${profile.status}`, profile.status) }}
                </span>
                <span
                  v-if="profile.verification_status"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                  :class="profile.verification_status === 'verified' ? 'bg-blue-100 text-blue-800' : 'bg-yellow-100 text-yellow-800'"
                >
                  {{ $t(`renter.verification.${profile.verification_status}`, profile.verification_status) }}
                </span>
                <span
                  v-if="profile.renter_code"
                  class="text-xs text-gray-400"
                >
                  #{{ profile.renter_code }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Personal Information -->
        <div class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('renter.profile.personalInfo') }}</h3>
          </div>
          <div class="p-6">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.profile.firstName', 'First Name') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.first_name || '-' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.profile.lastName', 'Last Name') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.last_name || '-' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.email') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.email || '-' }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.phone') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.phone || '-' }}</dd>
              </div>
              <div v-if="profile.secondary_phone">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.secondaryPhone') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.secondary_phone }}</dd>
              </div>
              <div v-if="profile.date_of_birth">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.dateOfBirth') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ formatDate(profile.date_of_birth) }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.renterType') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ $t(partyCategoryLabelKey(profile.renter_type)) }}</dd>
              </div>
              <div v-if="profile.company_name">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.profile.companyName', 'Company Name') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.company_name }}</dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- Identity Information -->
        <div v-if="profile.id_type || profile.id_number" class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('renter.details.identityInfo') }}</h3>
          </div>
          <div class="p-6">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
              <div v-if="profile.id_type">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.idType') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.id_type }}</dd>
              </div>
              <div v-if="profile.id_number">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.idNumber') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ maskIdNumber(profile.id_number) }}</dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- Employment Information -->
        <div v-if="profile.employer_name || profile.job_title || profile.monthly_income" class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('renter.details.employmentInfo') }}</h3>
          </div>
          <div class="p-6">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
              <div v-if="profile.employer_name">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.employer') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.employer_name }}</dd>
              </div>
              <div v-if="profile.job_title">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.jobTitle') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.job_title }}</dd>
              </div>
              <div v-if="profile.monthly_income">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.monthlyIncome') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">
                  {{ formatCurrency(profile.monthly_income, profile.income_currency) }}
                </dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- Emergency Contact -->
        <div v-if="profile.emergency_contact_name || profile.emergency_contact_phone" class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('renter.details.emergencyContact') }}</h3>
          </div>
          <div class="p-6">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
              <div v-if="profile.emergency_contact_name">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.name') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.emergency_contact_name }}</dd>
              </div>
              <div v-if="profile.emergency_contact_phone">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.phone') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">
                  <a :href="`tel:${profile.emergency_contact_phone}`" class="text-blue-600 hover:text-blue-500">
                    {{ profile.emergency_contact_phone }}
                  </a>
                </dd>
              </div>
              <div v-if="profile.emergency_contact_relationship">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.relationship') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ profile.emergency_contact_relationship }}</dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- Account Information -->
        <div class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('renter.details.systemInfo') }}</h3>
          </div>
          <div class="p-6">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
              <div v-if="profile.renter_code">
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.renterId') }}</dt>
                <dd class="mt-1 text-sm text-gray-900 font-mono text-xs">{{ profile.renter_code }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.created') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ formatDate(profile.created_at) }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">{{ $t('renter.details.lastUpdated') }}</dt>
                <dd class="mt-1 text-sm text-gray-900">{{ formatDate(profile.updated_at) }}</dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <!-- Empty state fallback -->
      <div v-else class="card p-6">
        <div class="text-center py-12">
          <UserIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('renter.profile.personalInfo') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ $t('renter.profile.noProfileData', 'No profile data available') }}</p>
        </div>
      </div>
    </div>

    <!-- Preferences Tab -->
    <div v-show="activeTab === 'preferences'" class="space-y-6">
      <!-- Communication Preferences -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">
            {{ $t('renter.preferences.communication.title') }}
          </h2>
        </div>
        <div class="p-6 space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-900">
                {{ $t('renter.preferences.communication.emailNotifications') }}
              </label>
              <p class="text-sm text-gray-500">
                {{ $t('renter.preferences.communication.emailDesc') }}
              </p>
            </div>
            <input type="checkbox" class="toggle" v-model="preferences.emailNotifications">
          </div>

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-900">
                {{ $t('renter.preferences.communication.smsNotifications') }}
              </label>
              <p class="text-sm text-gray-500">
                {{ $t('renter.preferences.communication.smsDesc') }}
              </p>
            </div>
            <input type="checkbox" class="toggle" v-model="preferences.smsNotifications">
          </div>
        </div>
      </div>

      <!-- Payment Preferences -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">
            {{ $t('renter.preferences.payment.title') }}
          </h2>
        </div>
        <div class="p-6 space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-900">
                {{ $t('renter.preferences.payment.autoPayReminders') }}
              </label>
              <p class="text-sm text-gray-500">
                {{ $t('renter.preferences.payment.autoPayDesc') }}
              </p>
            </div>
            <input type="checkbox" class="toggle" v-model="preferences.autoPayReminders">
          </div>
        </div>
      </div>

      <!-- Maintenance Preferences -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">
            {{ $t('renter.preferences.maintenance.title') }}
          </h2>
        </div>
        <div class="p-6 space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-900">
                {{ $t('renter.preferences.maintenance.updates') }}
              </label>
              <p class="text-sm text-gray-500">
                {{ $t('renter.preferences.maintenance.updatesDesc') }}
              </p>
            </div>
            <input type="checkbox" class="toggle" v-model="preferences.maintenanceUpdates">
          </div>
        </div>
      </div>

      <!-- Save Button -->
      <div class="flex justify-end">
        <button
          class="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500"
          @click="savePreferences"
        >
          {{ $t('common.save') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { UserIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { formatCalendarDate } from '@/utils/date'
import { partyCategoryLabelKey } from '@/utils/partyCategory'
import { renterService } from '@/services/renterService'

const { t } = useI18n()

// Active tab
const activeTab = ref<'profile' | 'preferences'>('profile')

// Profile state
const profile = ref<any>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

// Preferences state
const preferences = reactive({
  emailNotifications: true,
  smsNotifications: false,
  autoPayReminders: true,
  maintenanceUpdates: true
})

// Fetch profile data
const fetchProfile = async () => {
  isLoading.value = true
  error.value = null
  try {
    profile.value = await renterService.getMyProfile()
  } catch (err: any) {
    console.error('Failed to fetch profile:', err)
    error.value = err.message || 'Failed to load profile'
  } finally {
    isLoading.value = false
  }
}

// Format date
const formatDate = (dateString: string) => {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'long', day: 'numeric' } })
}

// Format currency
const formatCurrency = (amount: number, currency?: string) => {
  return new Intl.NumberFormat(undefined, {
    style: 'currency',
    currency: currency || 'XOF',
    maximumFractionDigits: 0
  }).format(amount)
}

// Mask ID number for privacy
const maskIdNumber = (idNumber: string) => {
  if (idNumber.length <= 4) return idNumber
  return '*'.repeat(idNumber.length - 4) + idNumber.slice(-4)
}

// Methods
const savePreferences = () => {
  console.log('Saving preferences...', preferences)
}

onMounted(() => {
  fetchProfile()
})
</script>

<style scoped>
.toggle {
  @apply relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent bg-gray-200 transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}

.toggle:checked {
  @apply bg-blue-600;
}

.toggle::after {
  content: '';
  @apply pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out;
}

.toggle:checked::after {
  @apply translate-x-5;
}
</style>