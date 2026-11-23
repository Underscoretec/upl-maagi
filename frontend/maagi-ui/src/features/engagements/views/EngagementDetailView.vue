<template>
  <div class="p-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error || !currentEngagement" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ t('engagements.errors.fetchOneFailed') }}</p>
      <div class="flex justify-center gap-4">
        <button @click="loadEngagement" class="btn-outline">
          {{ t('common.retry') }}
        </button>
        <button @click="goBack" class="btn-outline">
          {{ t('common.back') }}
        </button>
      </div>
    </div>

    <!-- Engagement Detail -->
    <div v-else>
      <!-- Breadcrumb Navigation -->
      <nav class="mb-6">
        <ol class="flex items-center space-x-2 text-sm">
          <li v-for="(crumb, index) in breadcrumbs" :key="index" class="flex items-center">
            <router-link
              v-if="crumb.to && !crumb.current"
              :to="crumb.to"
              class="text-primary-600 hover:text-primary-700"
            >
              {{ crumb.label }}
            </router-link>
            <span v-else class="text-gray-500" :class="{ 'font-medium text-gray-900': crumb.current }">
              {{ crumb.label }}
            </span>
            <ChevronRightIcon v-if="index < breadcrumbs.length - 1" class="h-4 w-4 mx-2 text-gray-400" />
          </li>
        </ol>
      </nav>

      <!-- Page Header -->
      <div class="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-4 mb-6">
        <div class="flex items-start gap-4">
          <button
            @click="goBack"
            class="p-2 rounded-lg hover:bg-gray-100"
            :aria-label="t('common.back')"
          >
            <ArrowLeftIcon class="h-6 w-6 text-gray-600" />
          </button>
          <div>
            <div class="flex items-center gap-3">
              <h1 class="text-2xl font-bold text-gray-900">
                {{ t('engagements.engagement') }} #{{ currentEngagement.id?.slice(-8).toUpperCase() }}
              </h1>
              <EngagementStatusBadge :status="currentEngagement.status" />
              <EngagementTypeBadge :type="currentEngagement.engagement_type" />
            </div>
            <p class="mt-1 text-sm text-gray-500">
              {{ t('engagements.types.' + currentEngagement.engagement_type) }} engagement
            </p>
          </div>
        </div>

        <!-- Quick Actions -->
        <div class="flex flex-wrap gap-2">
          <button
            v-if="canActivate"
            @click="handleActivate"
            class="btn-primary flex items-center gap-2"
            :disabled="isUpdating"
          >
            <PlayIcon class="h-5 w-5" />
            {{ t('engagements.actions.activate') }}
          </button>
          <button
            v-if="canPause"
            @click="handlePause"
            class="btn-outline flex items-center gap-2 text-yellow-600 border-yellow-300 hover:bg-yellow-50"
            :disabled="isUpdating"
          >
            <PauseIcon class="h-5 w-5" />
            {{ t('engagements.actions.pause') }}
          </button>
          <button
            @click="handleEdit"
            class="btn-outline flex items-center gap-2"
            v-if="currentEngagement.status !== 'closed'"
          >
            <PencilIcon class="h-5 w-5" />
            {{ t('common.edit') }}
          </button>
          <button
            v-if="canClose"
            @click="handleClose"
            class="btn-outline flex items-center gap-2 text-red-600 border-red-300 hover:bg-red-50"
            :disabled="isUpdating"
          >
            <XMarkIcon class="h-5 w-5" />
            {{ t('engagements.actions.close') }}
          </button>
        </div>
      </div>

      <!-- Quick Navigation Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
        <!-- Property Card -->
        <div
          class="bg-white rounded-lg border p-4 hover:shadow-md transition-all cursor-pointer"
          @click="navigateToProperty(currentEngagement.property_id)"
        >
          <div class="flex items-center gap-3">
            <div class="p-2 bg-blue-100 rounded-lg">
              <BuildingOfficeIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-xs text-gray-500">{{ t('engagements.property') }}</p>
              <p class="font-medium text-gray-900 truncate">
                {{ currentEngagement.property_title || currentEngagement.property_id.slice(-8) }}
              </p>
            </div>
            <ChevronRightIcon class="h-5 w-5 text-gray-400" />
          </div>
        </div>

        <!-- Owner Card -->
        <div class="bg-white rounded-lg border p-4">
          <div class="flex items-center gap-3">
            <div class="p-2 bg-green-100 rounded-lg">
              <UserIcon class="h-6 w-6 text-green-600" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-xs text-gray-500">{{ t('engagements.owner') }}</p>
              <p class="font-medium text-gray-900 truncate">
                {{ currentEngagement.owner_name || currentEngagement.owner_id.slice(-8) }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Detail Sections -->
      <div class="bg-white rounded-lg border">
        <div class="p-6">
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Engagement Information -->
            <div>
              <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('engagements.detail.engagementInformation') }}</h3>
              <dl class="space-y-4">
                <div class="flex justify-between">
                  <dt class="text-sm text-gray-500">{{ t('engagements.type') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">
                    <EngagementTypeBadge :type="currentEngagement.engagement_type" />
                  </dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-gray-500">{{ t('engagements.startDate') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ formatDate(currentEngagement.start_date) }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-gray-500">{{ t('engagements.endDate') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ formatDate(currentEngagement.end_date) }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-gray-500">{{ t('engagements.commissionRate') }}</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ formatCommission(currentEngagement.commission_rate) }}</dd>
                </div>
              </dl>
            </div>

            <!-- Additional Information -->
            <div>
              <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('engagements.detail.additionalInfo') }}</h3>
              <dl class="space-y-4">
                <div v-if="currentEngagement.notes">
                  <dt class="text-sm text-gray-500 mb-1">{{ t('engagements.notes') }}</dt>
                  <dd class="text-sm text-gray-900 bg-gray-50 rounded-md p-3">{{ currentEngagement.notes }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-gray-500">Created</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ formatDate(currentEngagement.created_at) }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-gray-500">Updated</dt>
                  <dd class="text-sm font-medium text-gray-900">{{ formatDate(currentEngagement.updated_at) }}</dd>
                </div>
              </dl>

              <!-- Metadata -->
              <div v-if="currentEngagement.metadata && Object.keys(currentEngagement.metadata).length > 0" class="mt-6">
                <h4 class="text-sm font-medium text-gray-500 mb-2">{{ t('engagements.metadata') }}</h4>
                <pre class="text-xs bg-gray-50 rounded-md p-3 overflow-auto">{{ JSON.stringify(currentEngagement.metadata, null, 2) }}</pre>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import {
  ArrowLeftIcon,
  PencilIcon,
  ChevronRightIcon,
  ExclamationTriangleIcon,
  BuildingOfficeIcon,
  UserIcon,
  PlayIcon,
  PauseIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import EngagementStatusBadge from '../components/EngagementStatusBadge.vue'
import EngagementTypeBadge from '../components/EngagementTypeBadge.vue'
import { useEngagement } from '../composables/useEngagement'
import { useEngagementNavigation } from '../composables/useEngagementNavigation'

const { t } = useI18n()
const route = useRoute()

const {
  currentEngagement,
  isLoading,
  isUpdating,
  error,
  fetchEngagement,
  activateEngagement,
  pauseEngagement,
  closeEngagement,
  formatDate,
  formatCommission
} = useEngagement()

const {
  navigateToProperty,
  navigateToEngagementEdit,
  generateBreadcrumbs,
  goBack
} = useEngagementNavigation()

const breadcrumbs = computed(() => {
  return generateBreadcrumbs(currentEngagement.value)
})

const canActivate = computed(() => {
  return currentEngagement.value && ['draft', 'paused'].includes(currentEngagement.value.status)
})

const canPause = computed(() => {
  return currentEngagement.value && currentEngagement.value.status === 'active'
})

const canClose = computed(() => {
  return currentEngagement.value && currentEngagement.value.status !== 'closed'
})

async function loadEngagement() {
  const id = route.params.id as string
  if (id) await fetchEngagement(id)
}

async function handleActivate() {
  if (currentEngagement.value) await activateEngagement(currentEngagement.value.id)
}

async function handlePause() {
  if (currentEngagement.value) await pauseEngagement(currentEngagement.value.id)
}

async function handleClose() {
  if (currentEngagement.value) await closeEngagement(currentEngagement.value.id)
}

function handleEdit() {
  if (currentEngagement.value) navigateToEngagementEdit(currentEngagement.value.id)
}

onMounted(async () => {
  await loadEngagement()
})

watch(() => route.params.id, (newId) => {
  if (newId) loadEngagement()
})
</script>
