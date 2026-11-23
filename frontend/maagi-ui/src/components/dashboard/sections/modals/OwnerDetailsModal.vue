<template>
  <teleport to="body">
    <div class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div class="relative top-10 mx-auto p-5 border w-11/12 md:w-4/5 lg:w-3/4 xl:w-2/3 shadow-lg rounded-md bg-white max-h-screen overflow-y-auto">
        <div class="mt-3">
          <!-- Header -->
          <div class="flex items-center justify-between pb-4 border-b border-gray-200">
            <div class="flex items-center space-x-3">
              <div class="h-12 w-12 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center">
                <span class="text-white font-medium">
                  {{ getOwnerInitials(owner) }}
                </span>
              </div>
              <div>
                <h3 class="text-lg font-medium text-gray-900">
                  {{ owner.name }}
                </h3>
                <div class="flex items-center space-x-2 mt-1">
                  <OwnerStatusBadge :status="owner.status" />
                  <VerificationBadge :status="owner.verification_status" />
                </div>
              </div>
            </div>
            <button
              @click="$emit('close')"
              class="text-gray-400 hover:text-gray-600 transition-colors"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <!-- Content Tabs -->
          <div class="mt-6">
            <nav class="flex space-x-8 border-b border-gray-200">
              <button
                v-for="tab in tabs"
                :key="tab.id"
                @click="activeTab = tab.id"
                :class="[
                  'py-2 px-1 border-b-2 font-medium text-sm transition-colors',
                  activeTab === tab.id
                    ? 'border-blue-500 text-blue-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                ]"
              >
                {{ t(tab.label) }}
              </button>
            </nav>

            <div class="mt-6">
              <!-- Overview Tab -->
              <div v-if="activeTab === 'overview'" class="space-y-6">
                <!-- Stats Grid -->
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
                  <div class="bg-blue-50 rounded-lg p-4 text-center">
                    <div class="text-2xl font-bold text-blue-600">{{ owner.propertyCount }}</div>
                    <div class="text-sm text-blue-600">{{ t('propertyOwners.stats.properties') }}</div>
                  </div>
                  <div class="bg-green-50 rounded-lg p-4 text-center">
                    <div class="text-2xl font-bold text-green-600">{{ formatCurrency(owner.monthlyRevenue) }}</div>
                    <div class="text-sm text-green-600">{{ t('propertyOwners.stats.revenue') }}</div>
                  </div>
                  <div class="bg-purple-50 rounded-lg p-4 text-center">
                    <div class="text-2xl font-bold text-purple-600">{{ owner.rentedCount }}</div>
                    <div class="text-sm text-purple-600">{{ t('propertyOwners.stats.rented') }}</div>
                  </div>
                  <div class="bg-orange-50 rounded-lg p-4 text-center">
                    <div class="text-2xl font-bold text-orange-600">{{ owner.vacantCount }}</div>
                    <div class="text-sm text-orange-600">{{ t('propertyOwners.stats.vacant') }}</div>
                  </div>
                </div>

                <!-- Owner Information -->
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
                  <!-- Personal/Company Info -->
                  <div class="bg-white border border-gray-200 rounded-lg p-6">
                    <h4 class="text-lg font-medium text-gray-900 mb-4 flex items-center">
                      <UserIcon class="h-5 w-5 mr-2" />
                      {{ t('propertyOwners.details.personalInfo') }}
                    </h4>
                    <dl class="space-y-3">
                      <div v-if="owner.owner_type === 'individual'">
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.form.fullName') }}</dt>
                        <dd class="text-sm text-gray-900">{{ owner.first_name }} {{ owner.last_name }}</dd>
                      </div>
                      <div v-if="owner.owner_type === 'corporate'">
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.form.companyName') }}</dt>
                        <dd class="text-sm text-gray-900">{{ owner.company_name }}</dd>
                      </div>
                      <div v-if="owner.manager_name">
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.form.managerName') }}</dt>
                        <dd class="text-sm text-gray-900">{{ owner.manager_name }}</dd>
                      </div>
                      <div>
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.form.ownerType') }}</dt>
                        <dd class="text-sm text-gray-900">
                          {{ owner.owner_type === 'individual' ? t('common.individual') : t('common.corporate') }}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.details.memberSince') }}</dt>
                        <dd class="text-sm text-gray-900">{{ formatDate(owner.created_at) }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Contact Info -->
                  <div class="bg-white border border-gray-200 rounded-lg p-6">
                    <h4 class="text-lg font-medium text-gray-900 mb-4 flex items-center">
                      <EnvelopeIcon class="h-5 w-5 mr-2" />
                      {{ t('propertyOwners.details.contactInfo') }}
                    </h4>
                    <dl class="space-y-3">
                      <div>
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.form.email') }}</dt>
                        <dd class="text-sm text-gray-900">
                          <a :href="`mailto:${owner.email}`" class="text-blue-600 hover:text-blue-500">
                            {{ owner.email }}
                          </a>
                        </dd>
                      </div>
                      <div v-if="owner.phone">
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.form.phone') }}</dt>
                        <dd class="text-sm text-gray-900">
                          <a :href="`tel:${owner.phone}`" class="text-blue-600 hover:text-blue-500">
                            {{ owner.phone }}
                          </a>
                        </dd>
                      </div>
                      <div v-if="owner.secondaryPhone">
                        <dt class="text-sm font-medium text-gray-500">{{ t('common.secondaryPhone') }}</dt>
                        <dd class="text-sm text-gray-900">
                          <a :href="`tel:${owner.secondaryPhone}`" class="text-blue-600 hover:text-blue-500">
                            {{ owner.secondaryPhone }}
                          </a>
                        </dd>
                      </div>
                      <div>
                        <dt class="text-sm font-medium text-gray-500">{{ t('propertyOwners.details.lastActivity') }}</dt>
                        <dd class="text-sm text-gray-900">{{ formatRelativeTime(owner.lastActivity) }}</dd>
                      </div>
                    </dl>
                  </div>
                </div>

                <!-- Alert Indicators -->
                <div v-if="owner.alertCount > 0 || owner.issueCount > 0" class="bg-amber-50 border border-amber-200 rounded-lg p-4">
                  <div class="flex items-center">
                    <ExclamationTriangleIcon class="h-5 w-5 text-amber-400 mr-2" />
                    <h4 class="text-sm font-medium text-amber-800">{{ t('propertyOwners.details.attentionRequired') }}</h4>
                  </div>
                  <div class="mt-2 flex space-x-4">
                    <div v-if="owner.alertCount > 0" class="flex items-center">
                      <SmartBadge :count="owner.alertCount" variant="warning" size="sm" class="mr-2" />
                      <span class="text-sm text-amber-700">{{ t('propertyOwners.badges.alerts') }}</span>
                    </div>
                    <div v-if="owner.issueCount > 0" class="flex items-center">
                      <SmartBadge :count="owner.issueCount" variant="error" size="sm" class="mr-2" />
                      <span class="text-sm text-red-700">{{ t('propertyOwners.badges.issues') }}</span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Properties Tab -->
              <div v-else-if="activeTab === 'properties'" class="space-y-4">
                <div class="flex justify-between items-center">
                  <h4 class="text-lg font-medium text-gray-900">
                    {{ t('propertyOwners.details.properties') }}
                  </h4>
                  <button class="btn btn-outline btn-sm">
                    {{ t('propertyOwners.actions.addProperty') }}
                  </button>
                </div>
                
                <!-- Properties will be loaded here -->
                <div class="text-center py-8 text-gray-500">
                  <BuildingOfficeIcon class="h-12 w-12 mx-auto mb-4 text-gray-400" />
                  <p>{{ t('propertyOwners.details.propertiesLoading') }}</p>
                </div>
              </div>

              <!-- Financial Tab -->
              <div v-else-if="activeTab === 'financial'" class="space-y-4">
                <h4 class="text-lg font-medium text-gray-900">
                  {{ t('propertyOwners.details.financialOverview') }}
                </h4>
                
                <!-- Financial summary will be loaded here -->
                <div class="text-center py-8 text-gray-500">
                  <BanknotesIcon class="h-12 w-12 mx-auto mb-4 text-gray-400" />
                  <p>{{ t('propertyOwners.details.financialLoading') }}</p>
                </div>
              </div>

              <!-- History Tab -->
              <div v-else-if="activeTab === 'history'" class="space-y-4">
                <h4 class="text-lg font-medium text-gray-900">
                  {{ t('propertyOwners.details.activityHistory') }}
                </h4>
                
                <!-- Activity timeline will be loaded here -->
                <div class="text-center py-8 text-gray-500">
                  <ClockIcon class="h-12 w-12 mx-auto mb-4 text-gray-400" />
                  <p>{{ t('propertyOwners.details.historyLoading') }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="flex justify-end space-x-3 pt-6 border-t border-gray-200 mt-8">
            <button
              @click="$emit('close')"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              {{ t('common.actions.close') }}
            </button>
            <button
              @click="handleEdit"
              class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              {{ t('common.actions.edit') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { OwnerSelectorItem } from '@/types/owner'
import {
  XMarkIcon,
  UserIcon,
  EnvelopeIcon,
  ExclamationTriangleIcon,
  BuildingOfficeIcon,
  BanknotesIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import OwnerStatusBadge from '../components/OwnerStatusBadge.vue'
import VerificationBadge from '../components/VerificationBadge.vue'
import SmartBadge from '../../SmartBadge.vue'

interface Props {
  owner: OwnerSelectorItem
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  updated: [owner: OwnerSelectorItem]
}>()

const { t } = useRoleAwareI18n()

// Tab state
const activeTab = ref('overview')

const tabs = [
  { id: 'overview', label: 'propertyOwners.tabs.overview' },
  { id: 'properties', label: 'propertyOwners.tabs.properties' },
  { id: 'financial', label: 'propertyOwners.tabs.financial' },
  { id: 'history', label: 'propertyOwners.tabs.history' }
]

// Methods
const getOwnerInitials = (owner: OwnerSelectorItem): string => {
  if (owner.owner_type === 'corporate' && owner.company_name) {
    return owner.company_name.split(' ').map(w => w[0]).join('').toUpperCase().slice(0, 2)
  }
  const firstName = owner.first_name || ''
  const lastName = owner.last_name || ''
  return `${firstName[0] || ''}${lastName[0] || ''}`.toUpperCase() || 'O'
}

const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'long', day: 'numeric' } })
}

const formatRelativeTime = (date: Date): string => {
  const now = new Date()
  const diffInMs = now.getTime() - date.getTime()
  const diffInDays = Math.floor(diffInMs / (1000 * 60 * 60 * 24))

  if (diffInDays === 0) {
    const diffInHours = Math.floor(diffInMs / (1000 * 60 * 60))
    if (diffInHours === 0) {
      const diffInMinutes = Math.floor(diffInMs / (1000 * 60))
      return t('common.time.minutesAgo', { minutes: diffInMinutes })
    }
    return t('common.time.hoursAgo', { hours: diffInHours })
  } else if (diffInDays === 1) {
    return t('common.time.yesterday')
  } else if (diffInDays < 7) {
    return t('common.time.daysAgo', { days: diffInDays })
  } else {
    return formatDate(date.toISOString())
  }
}

const handleEdit = () => {
  // TODO: Implement edit functionality
  console.log('Edit owner:', props.owner.id)
}
</script>

<style scoped>
.btn {
  @apply px-3 py-1 rounded font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-blue-500;
}

.btn-sm {
  @apply text-sm;
}
</style>