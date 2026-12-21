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
                {{ t('engagements.engagement') }} {{ currentEngagement.reference || '#' + currentEngagement.id?.slice(-8).toUpperCase() }}
              </h1>
              <EngagementStatusBadge :status="currentEngagement.status" />
              <span v-if="currentEngagement.status === 'scheduled' && currentEngagement.start_date" class="text-sm text-blue-700" data-testid="starts-on">
                {{ t('engagements.detail.startsOn', { date: formatDate(currentEngagement.start_date) }) }}
              </span>
              <EngagementTypeBadge :type="currentEngagement.engagement_type" />
            </div>
            <p class="mt-1 text-sm text-gray-500" data-testid="commission-summary">
              {{ t('engagements.types.' + currentEngagement.engagement_type) }} · {{ commissionSummary(currentEngagement) }}
            </p>
          </div>
        </div>

        <!-- Quick Actions (icon buttons; the label is the accessible name and the tooltip) -->
        <div class="flex flex-wrap items-center gap-1" role="toolbar" :aria-label="t('engagements.detail.actions')">
          <IconAction
            v-if="canActivate && !flow.confirming.value"
            :label="t(flow.primaryLabelKey.value)"
            solid
            :disabled="isUpdating"
            data-testid="activate"
            @click="handleActivate"
          >
            <PlayIcon class="h-5 w-5" aria-hidden="true" />
          </IconAction>
          <IconAction
            v-if="currentEngagement.status === 'scheduled'"
            :label="t('engagements.actions.unschedule')"
            :disabled="isUpdating"
            data-testid="unschedule"
            @click="handleUnschedule"
          >
            <ClockIcon class="h-5 w-5" aria-hidden="true" />
          </IconAction>
          <IconAction v-if="canPause" :label="t('engagements.actions.pause')" tone="warning" :disabled="isUpdating" data-testid="pause" @click="handlePause">
            <PauseIcon class="h-5 w-5" aria-hidden="true" />
          </IconAction>
          <IconAction v-if="currentEngagement.status !== 'closed'" :label="t('common.edit')" data-testid="edit" @click="handleEdit">
            <PencilIcon class="h-5 w-5" aria-hidden="true" />
          </IconAction>
          <IconAction v-if="canClose" :label="t('engagements.actions.close')" tone="danger" :disabled="isUpdating" data-testid="close" @click="handleClose">
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </IconAction>
        </div>
      </div>

      <!-- Handover notice (activate / schedule) -->
      <ActivationNotice
        v-if="canActivate"
        class="mb-6 block"
        :decision="flow.decision.value"
        :confirming="flow.confirming.value"
        :busy="isUpdating"
        @confirm="handleActivate"
        @cancel="flow.reset()"
      />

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
                {{ titledName(currentEngagement.owner_name, currentEngagement.owner_salutation, t) || currentEngagement.owner_id.slice(-8) }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Engagement information -->
      <div class="bg-white rounded-lg border p-5 mb-6">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">{{ t('engagements.detail.engagementInformation') }}</h2>
        <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-8 gap-y-3 max-w-3xl">
          <div v-if="currentEngagement.reference" class="flex justify-between gap-4">
            <dt class="text-sm text-gray-500">{{ t('engagements.table.reference') }}</dt>
            <dd class="text-sm font-mono font-medium text-gray-900">{{ currentEngagement.reference }}</dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="text-sm text-gray-500">{{ t('engagements.type') }}</dt>
            <dd><EngagementTypeBadge :type="currentEngagement.engagement_type" /></dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="text-sm text-gray-500">{{ t('engagements.startDate') }}</dt>
            <dd class="text-sm font-medium text-gray-900">{{ currentEngagement.start_date ? formatDate(currentEngagement.start_date) : t('engagements.noStartDate') }}</dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="text-sm text-gray-500">{{ t('engagements.endDate') }}</dt>
            <dd class="text-sm font-medium text-gray-900">{{ currentEngagement.end_date ? formatDate(currentEngagement.end_date) : t('engagements.openEnded') }}</dd>
          </div>
        </dl>
        <div v-if="currentEngagement.notes" class="mt-4">
          <p class="text-sm text-gray-500 mb-1">{{ t('engagements.notes') }}</p>
          <p class="text-sm text-gray-900 bg-gray-50 rounded-md p-3">{{ currentEngagement.notes }}</p>
        </div>
      </div>

      <EngagementDetailSections
        :engagement="currentEngagement"
        :siblings="siblings"
        :lease-overrides="leaseOverrides"
        :rules="rules"
        :leases="leases"
        :own-rate-lease-ids="ownRateLeaseIds"
        :today="today"
      />
    </div>
    <CloseEngagementDialog :engagement="closeDialogOpen ? currentEngagement : null" :busy="isUpdating" @confirm="runClose" @cancel="closeDialogOpen = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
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
  ClockIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import EngagementStatusBadge from '../components/EngagementStatusBadge.vue'
import EngagementTypeBadge from '../components/EngagementTypeBadge.vue'
import ActivationNotice from '../components/ActivationNotice.vue'
import IconAction from '../components/IconAction.vue'
import CloseEngagementDialog from '../components/CloseEngagementDialog.vue'
import EngagementDetailSections, { type DetailLease } from '../components/EngagementDetailSections.vue'
import { commissionRuleApi, type CommissionRule } from '@/services/commissionRuleApi'
import { leaseApi } from '@/services/leaseApi'
import { todayInputValue, isRuleInEffect } from '@/features/commissions/commissionDisplay'
import { useActivationFlow } from '../composables/useActivationFlow'
import { engagementApi } from '@/services/engagementApi'
import { useEngagementStore } from '@/stores/engagementStore'
import type { Engagement } from '@/types/engagement'
import { useEngagement } from '../composables/useEngagement'
import { useEngagementNavigation } from '../composables/useEngagementNavigation'

const { t } = useI18n()
const route = useRoute()
const store = useEngagementStore()

const {
  currentEngagement,
  isLoading,
  isUpdating,
  error,
  fetchEngagement,
  activateEngagement,
  unscheduleEngagement,
  pauseEngagement,
  closeEngagement,
  formatDate,
  commissionSummary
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
  return !!currentEngagement.value && ['draft', 'paused'].includes(currentEngagement.value.status)
})

// Other engagements of the property, to know whether activating hands over from an active one.
const siblings = ref<Engagement[]>([])
const flow = useActivationFlow({
  id: computed(() => currentEngagement.value?.id),
  engagementType: computed(() => currentEngagement.value?.engagement_type),
  startDate: computed(() => currentEngagement.value?.start_date || ''),
  siblings
})

const leaseOverrides = ref(0)
const rules = ref<CommissionRule[]>([])
const leases = ref<DetailLease[]>([])
const ownRateLeaseIds = ref<string[]>([])
const today = todayInputValue()

/** Everything the detail sections show besides the engagement itself; each part degrades on its own. */
async function loadSiblings() {
  const current = currentEngagement.value
  siblings.value = []
  leaseOverrides.value = 0
  rules.value = []
  leases.value = []
  ownRateLeaseIds.value = []
  if (!current) return

  const [byProperty, history, leaseList] = await Promise.allSettled([
    engagementApi.getPropertiesWithEngagements({ property_id: current.property_id, page_size: 1 }),
    commissionRuleApi.list({ scope: 'engagement', scopeId: current.id, includeExpired: true }),
    current.engagement_type === 'rental'
      ? leaseApi.getLeases({ propertyId: current.property_id, status: 'active', limit: 100 })
      : Promise.resolve(null)
  ])

  if (byProperty.status === 'fulfilled') {
    const item = byProperty.value.items.find(i => i.property_id === current.property_id) ?? byProperty.value.items[0]
    siblings.value = item?.engagements ?? []
    leaseOverrides.value = item?.lease_overrides ?? 0
  } else {
    try {
      siblings.value = (await engagementApi.getEngagements({ property_id: current.property_id, limit: 100, page: 1 })).engagements
    } catch {
      siblings.value = []
    }
  }
  if (history.status === 'fulfilled') rules.value = history.value
  if (leaseList.status === 'fulfilled' && leaseList.value) {
    leases.value = leaseList.value.leases
      .filter(l => (l.rentAmount ?? 0) > 0)
      .map(l => ({
        id: l.id,
        label: [l.unitNumber, l.renterName || l.tenantName].filter(Boolean).join(' · ') || l.leaseNumber || l.id,
        rent: l.rentAmount
      }))
    if (leaseOverrides.value > 0 && leases.value.length > 0) await loadOwnRateLeases()
  }
}

/** Which of the property's leases carry their own in-force rate, so the estimate can leave them out. */
async function loadOwnRateLeases() {
  try {
    const ids = new Set(leases.value.map(l => l.id))
    const leaseRules = await commissionRuleApi.list({ scope: 'lease' })
    ownRateLeaseIds.value = leaseRules
      .filter(r => r.kind === 'management' && r.scopeId && ids.has(r.scopeId) && isRuleInEffect(r))
      .map(r => r.scopeId as string)
  } catch {
    ownRateLeaseIds.value = []
  }
}

const canPause = computed(() => {
  return currentEngagement.value && currentEngagement.value.status === 'active'
})

const canClose = computed(() => {
  return currentEngagement.value && currentEngagement.value.status !== 'closed'
})

async function loadEngagement() {
  const id = route.params.id as string
  if (!id) return
  flow.reset()
  try {
    await fetchEngagement(id)
  } catch {
    return // the error state is shown by the template
  }
  await loadSiblings()
}

async function handleActivate() {
  const current = currentEngagement.value
  if (!current || !flow.proceed()) return
  try {
    await activateEngagement(current.id, { replaceActive: flow.replaceActive.value, silentErrors: true })
    flow.reset()
    await loadSiblings()
  } catch (err) {
    flow.handleError(err)
  }
}

async function handleUnschedule() {
  if (currentEngagement.value) await unscheduleEngagement(currentEngagement.value.id).catch(() => undefined)
}

async function handlePause() {
  if (currentEngagement.value) await pauseEngagement(currentEngagement.value.id).catch(() => undefined)
}

const closeDialogOpen = ref(false)

function handleClose() {
  if (currentEngagement.value) closeDialogOpen.value = true
}

async function runClose(endDate: string | undefined) {
  if (!currentEngagement.value) return
  try {
    await closeEngagement(currentEngagement.value.id, endDate)
    closeDialogOpen.value = false
  } catch {
    /* a translated toast was already shown; the dialog stays open to pick another date */
  }
}

function handleEdit() {
  if (currentEngagement.value) navigateToEngagementEdit(currentEngagement.value.id)
}

onMounted(async () => {
  await loadEngagement()
})

// Any mutation (here or elsewhere) refreshes the detail: the engagement, its siblings, leases and history.
watch(() => store.mutationVersion, () => {
  if (route.params.id) loadEngagement()
})

watch(() => route.params.id, (newId) => {
  if (newId) loadEngagement()
})
</script>
