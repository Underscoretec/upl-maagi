<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar, CheckCircle, XCircle, FileText, Mail, MessageSquare, Clock, UserCheck } from 'lucide-vue-next'

interface Activity {
  id: string
  type: 'visit_scheduled' | 'visit_completed' | 'visit_cancelled' | 'application_submitted' | 'interview_scheduled' | 'interview_completed' | 'report_generated' | 'notification_sent' | 'approved' | 'rejected' | 'lease_created' | 'payment_received' | 'converted_to_renter' | 'delivery_scheduled' | 'delivery_completed'
  title: string
  description?: string
  timestamp: string
  performed_by?: string
  metadata?: Record<string, any>
}

interface Props {
  activities: Activity[]
  prospectStatus: string
}

const props = defineProps<Props>()
const { t } = useTranslation()

const sortedActivities = computed(() => {
  return [...props.activities].sort((a, b) => 
    new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
  )
})

const getActivityIcon = (type: Activity['type']) => {
  const icons = {
    visit_scheduled: Calendar,
    visit_completed: CheckCircle,
    visit_cancelled: XCircle,
    application_submitted: FileText,
    interview_scheduled: Calendar,
    interview_completed: CheckCircle,
    report_generated: FileText,
    notification_sent: Mail,
    approved: CheckCircle,
    rejected: XCircle,
    lease_created: FileText,
    payment_received: CheckCircle,
    converted_to_renter: UserCheck,
    delivery_scheduled: Calendar,
    delivery_completed: CheckCircle,
  }
  return icons[type] || Clock
}

const getActivityColor = (type: Activity['type']) => {
  if (type.includes('cancelled') || type === 'rejected') {
    return 'text-red-500 bg-red-50 dark:bg-red-900/20'
  }
  if (type.includes('completed') || type === 'approved' || type === 'converted_to_renter' || type === 'payment_received') {
    return 'text-primary-500 bg-primary-50 dark:bg-primary-700/20'
  }
  if (type.includes('scheduled')) {
    return 'text-primary-500 bg-primary-50 dark:bg-primary-700/20'
  }
  return 'text-muted-foreground bg-muted'
}

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center gap-2 mb-4">
      <Clock class="w-5 h-5 text-muted-foreground" />
      <h3 class="font-semibold text-foreground">
        {{ t('prospects.activities.title', 'Activity Timeline') }}
      </h3>
    </div>

    <div v-if="sortedActivities.length === 0" class="text-center py-8 text-muted-foreground">
      <p>{{ t('prospects.activities.empty', 'No activities recorded yet') }}</p>
    </div>

    <div v-else class="relative">
      <!-- Timeline line -->
      <div class="absolute left-4 top-0 bottom-0 w-0.5 bg-border"></div>

      <div class="space-y-6">
        <div
          v-for="activity in sortedActivities"
          :key="activity.id"
          class="relative flex gap-4"
        >
          <!-- Icon -->
          <div
            :class="[
              'flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center border-2 border-background',
              getActivityColor(activity.type),
            ]"
          >
            <component :is="getActivityIcon(activity.type)" class="w-4 h-4" />
          </div>

          <!-- Content -->
          <div class="flex-1 pb-6">
            <div class="bg-card border border-border rounded-2xl p-4">
              <div class="flex items-start justify-between mb-2">
                <h4 class="font-medium text-foreground">{{ activity.title }}</h4>
                <span class="text-xs text-muted-foreground">{{ formatDate(activity.timestamp) }}</span>
              </div>
              <p v-if="activity.description" class="text-sm text-muted-foreground mb-2">
                {{ activity.description }}
              </p>
              <div v-if="activity.performed_by" class="text-xs text-muted-foreground">
                {{ t('prospects.activities.performedBy', 'Performed by') }}: {{ activity.performed_by }}
              </div>
              <div v-if="activity.metadata && Object.keys(activity.metadata).length > 0" class="mt-2 text-xs text-muted-foreground">
                <div v-for="(value, key) in activity.metadata" :key="key" class="flex gap-2">
                  <span class="font-medium">{{ key }}:</span>
                  <span>{{ value }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

