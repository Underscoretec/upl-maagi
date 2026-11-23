<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import ProspectCalendar from '@/components/prospects/ProspectCalendar.vue'
import CalendarScheduleModal from '@/components/prospects/CalendarScheduleModal.vue'
import type { DateSelectArg, EventClickArg } from '@fullcalendar/core'
import { ArrowLeft, ChevronDown, CalendarCheck, UserRoundCheck, Truck } from 'lucide-vue-next'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import { toast } from '@/utils/toast'

interface ScheduledActivity {
  id: string
  title: string
  start: string
  end?: string
  type: 'visit' | 'interview' | 'delivery'
  prospectId: string
  propertyId?: string
  status?: 'scheduled' | 'completed' | 'cancelled'
}

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const prospectId = computed(() => route.params.id as string)
const activities = ref<ScheduledActivity[]>([])
const isLoading = ref(true)

const showScheduleModal = ref(false)
const selectedActivityType = ref<'visit' | 'interview' | 'delivery'>('visit')
const selectedDateInfo = ref<DateSelectArg | null>(null)

const isActionsOpen = ref(false)
const actionsRef = ref<HTMLElement | null>(null)

const actionItems = computed(() => [
  {
    id: 'visit',
    label: t('prospects.actions.scheduleVisit', 'Schedule Visit'),
    icon: CalendarCheck,
    onClick: () => handleScheduleVisit(),
  },
  {
    id: 'interview',
    label: t('prospects.actions.scheduleInterview', 'Schedule Interview'),
    icon: UserRoundCheck,
    onClick: () => handleScheduleInterview(),
  },
  {
    id: 'delivery',
    label: t('prospects.actions.scheduleDelivery', 'Schedule Delivery'),
    icon: Truck,
    onClick: () => handleScheduleDelivery(),
  },
])

const toggleActions = () => {
  isActionsOpen.value = !isActionsOpen.value
}

const handleActionSelect = (onClick: () => void) => {
  isActionsOpen.value = false
  onClick()
}

const handleClickOutside = (event: MouseEvent) => {
  if (actionsRef.value && !actionsRef.value.contains(event.target as Node)) {
    isActionsOpen.value = false
  }
}

const breadcrumbItems = computed(() => [
  {
    label: t('prospects.list.title', 'Prospect Management'),
    path: '/prospect-management',
  },
  {
    label: t('prospects.detail.title', 'Prospect Details'),
    path: `/prospect-management/${prospectId.value}`,
  },
  { label: t('prospects.calendar.title', 'Schedule Calendar') },
])

const loadActivities = async () => {
  isLoading.value = true
  try {
    // TODO: Fetch activities from API
    // const response = await prospectApi.getScheduledActivities(prospectId.value)
    // activities.value = response.data.activities || []
    activities.value = []
  } catch (error) {
    console.error('Failed to load activities:', error)
    toast.error({
      key: 'toasts.prospect.loadActivitiesFailed',
      fallback: 'Failed to load scheduled activities',
    }, { timeout: 5000 })
  } finally {
    isLoading.value = false
  }
}

const handleDateSelect = (selectInfo: DateSelectArg) => {
  selectedDateInfo.value = selectInfo
  // Determine activity type based on prospect status or default to visit
  selectedActivityType.value = 'visit'
  showScheduleModal.value = true
}

const handleEventClick = (clickInfo: EventClickArg) => {
  const activity = clickInfo.event.extendedProps
  toast.info({
    key: 'toasts.prospect.eventClicked',
    fallback: `Activity: ${clickInfo.event.title}`,
  }, { timeout: 3000 })

  // TODO: Show activity details or allow editing
}

const handleActivityScheduled = async (data: { scheduled_at: string; notes?: string }) => {
  // TODO: Call API to schedule activity
  await loadActivities()
  showScheduleModal.value = false
  selectedDateInfo.value = null

  toast.success({
    key: 'toasts.prospect.activityScheduled',
    fallback: 'Activity scheduled successfully',
  }, { timeout: 3000 })
}

const handleScheduleVisit = () => {
  selectedActivityType.value = 'visit'
  showScheduleModal.value = true
}

const handleScheduleInterview = () => {
  selectedActivityType.value = 'interview'
  showScheduleModal.value = true
}

const handleScheduleDelivery = () => {
  selectedActivityType.value = 'delivery'
  showScheduleModal.value = true
}

onMounted(() => {
  loadActivities()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <!-- Breadcrumb -->
    <Breadcrumb :items="breadcrumbItems" class="mb-4" />

    <!-- Back link -->
    <button
      @click="router.push(`/prospect-management/${prospectId}`)"
      class="inline-flex items-center gap-2 text-sm text-zinc-600 hover:text-zinc-900 transition-colors font-sans mb-4"
    >
      <ArrowLeft class="w-4 h-4" />
      {{ t('common.buttons.back', 'Back') }}
    </button>

    <!-- Header row: title + single actions dropdown -->
    <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4 mb-6">
      <PageTitle
        :title="t('prospects.calendar.title', 'Schedule Calendar')"
        :description="t('prospects.calendar.subtitle', 'View and manage scheduled activities for this prospect')"
        size="lg"
      />

      <div ref="actionsRef" class="relative shrink-0">
        <button
          @click.stop="toggleActions"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium font-sans shadow-sm focus:outline-none focus:ring-2 focus:ring-primary/40 focus:ring-offset-1"
          :aria-expanded="isActionsOpen"
          aria-haspopup="menu"
        >
          {{ t('common.buttons.actions', 'Actions') }}
          <ChevronDown
            :class="['w-4 h-4 transition-transform', isActionsOpen && 'rotate-180']"
          />
        </button>

        <Transition
          enter-active-class="transition ease-out duration-150"
          enter-from-class="opacity-0 scale-95 -translate-y-1"
          enter-to-class="opacity-100 scale-100 translate-y-0"
          leave-active-class="transition ease-in duration-100"
          leave-from-class="opacity-100 scale-100"
          leave-to-class="opacity-0 scale-95"
        >
          <div
            v-if="isActionsOpen"
            role="menu"
            class="absolute right-0 mt-2 min-w-[220px] rounded-lg border border-zinc-200 bg-white shadow-lg py-1 z-20"
          >
            <button
              v-for="item in actionItems"
              :key="item.id"
              role="menuitem"
              @click="handleActionSelect(item.onClick)"
              class="w-full flex items-center gap-2.5 px-3 py-2 text-sm font-medium text-zinc-900 hover:bg-primary/5 hover:text-primary transition-colors"
            >
              <component :is="item.icon" class="w-4 h-4 text-primary" />
              <span class="flex-1 text-left">{{ item.label }}</span>
            </button>
          </div>
        </Transition>
      </div>
    </div>

    <!-- Calendar View -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary"></div>
    </div>

    <ProspectCalendar
      v-else
      :prospect-id="prospectId"
      :activities="activities"
      :on-date-select="handleDateSelect"
      :on-event-click="handleEventClick"
      initial-view="timeGridWeek"
      :selectable="true"
    />

    <!-- Schedule Activity Modal (Calendar-based) -->
    <CalendarScheduleModal
      :isOpen="showScheduleModal"
      :prospectId="prospectId"
      :activityType="selectedActivityType"
      :existingActivities="activities"
      @close="showScheduleModal = false; selectedDateInfo = null"
      @success="(data) => handleActivityScheduled({ scheduled_at: data.scheduled_at, notes: data.notes })"
    />
  </div>
</template>

