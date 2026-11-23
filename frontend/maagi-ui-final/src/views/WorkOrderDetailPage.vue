<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { maintenanceApi, type WorkOrder } from '@/services/maintenanceApi'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import PageHeader from '@/components/ui/PageHeader.vue'
import { ArrowLeft, Calendar, User, MapPin, AlertCircle, CheckCircle, Clock } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { toast } from '@/utils/toast'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const workOrder = ref<WorkOrder | null>(null)
const property = ref<Property | null>(null)
const isLoading = ref(true)

const workOrderId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('features.navigation.maintenance', 'Maintenance'), path: '/maintenance' },
  { label: t('maintenance.workOrders.title', 'Work Orders'), path: '/maintenance/work-orders' },
  { label: workOrder.value?.title || 'Work Order Details' },
])

const formatDate = (dateString?: string) => {
  if (!dateString) return 'N/A'
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const formatCurrency = (amount?: number) => {
  if (!amount) return 'N/A'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return `${f} FCFA`
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    pending: 'bg-muted text-muted-foreground',
    scheduled: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    in_progress: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    completed: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-destructive/10 text-destructive',
    suspended: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.pending
}

const getStatusLabel = (status: string) => {
  const labels: Record<string, string> = {
    pending: t('maintenance.workOrders.status.pending', 'Pending'),
    scheduled: t('maintenance.workOrders.status.scheduled', 'Scheduled'),
    in_progress: t('maintenance.workOrders.status.inProgress', 'In Progress'),
    completed: t('maintenance.workOrders.status.completed', 'Completed'),
    cancelled: t('maintenance.workOrders.status.cancelled', 'Cancelled'),
    suspended: t('maintenance.workOrders.status.suspended', 'Suspended'),
  }
  return labels[status] || status
}

const getPriorityBadgeClass = (priority: string) => {
  const priorityClasses = {
    low: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    medium: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    high: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
    emergency: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  }
  return priorityClasses[priority as keyof typeof priorityClasses] || priorityClasses.medium
}

const getPriorityLabel = (priority: string) => {
  const labels: Record<string, string> = {
    low: t('maintenance.workOrders.priority.low', 'Low'),
    medium: t('maintenance.workOrders.priority.medium', 'Medium'),
    high: t('maintenance.workOrders.priority.high', 'High'),
    emergency: t('maintenance.workOrders.priority.emergency', 'Emergency'),
  }
  return labels[priority] || priority
}

const loadWorkOrder = async () => {
  isLoading.value = true
  try {
    const order = await maintenanceApi.getWorkOrder(workOrderId.value)
    workOrder.value = order

    // Load property
    if (order.property_id) {
      try {
        const propertyData = await propertyApi.getPropertyById(order.property_id)
        property.value = propertyData
      } catch (error) {
        console.error('Failed to load property:', error)
      }
    }
  } catch (error) {
    console.error('Failed to load work order:', error)
    toast.error({
      key: 'toasts.maintenance.loadWorkOrderFailed',
      fallback: 'Failed to load work order',
    })
  } finally {
    isLoading.value = false
  }
}

const viewMaintenanceRequest = () => {
  if (workOrder.value?.request_id) {
    router.push(`/maintenance/requests/${workOrder.value.request_id}`)
  }
}

onMounted(() => {
  loadWorkOrder()
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-300 border-t-primary"></div>
    </div>

    <!-- Work Order Details -->
    <div v-else-if="workOrder" class="space-y-6">
      <!-- Header -->
      <PageHeader
        :title="workOrder.title || 'Work Order Details'"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <div class="flex items-center gap-2">
            <span
              :class="[
                'px-3 py-1 rounded-full text-sm font-medium',
                getStatusBadgeClass(workOrder.status),
              ]"
            >
              {{ getStatusLabel(workOrder.status) }}
            </span>
            <span
              :class="[
                'px-3 py-1 rounded-full text-sm font-medium',
                getPriorityBadgeClass(workOrder.priority),
              ]"
            >
              {{ getPriorityLabel(workOrder.priority) }}
            </span>
          </div>
        </template>
      </PageHeader>

      <!-- Main Content -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left Column -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Description -->
          <div class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <h2 class="text-lg font-semibold text-foreground mb-4">
              {{ t('common.description', 'Description') }}
            </h2>
            <p class="text-muted-foreground whitespace-pre-wrap">{{ workOrder.description }}</p>
          </div>

          <!-- Notes -->
          <div v-if="workOrder.notes" class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <h2 class="text-lg font-semibold text-foreground mb-4">
              {{ t('common.notes', 'Notes') }}
            </h2>
            <p class="text-muted-foreground whitespace-pre-wrap">{{ workOrder.notes }}</p>
          </div>
        </div>

        <!-- Right Column -->
        <div class="space-y-6">
          <!-- Details Card -->
          <div class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <h2 class="text-lg font-semibold text-foreground mb-4">
              {{ t('common.details', 'Details') }}
            </h2>
            <div class="space-y-4">
              <div v-if="property" class="flex items-start gap-3">
                <MapPin class="w-5 h-5 text-muted-foreground mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-foreground">{{ property.title }}</div>
                  <div class="text-xs text-muted-foreground">{{ property.address?.street }}, {{ property.city }}</div>
                </div>
              </div>
              <div v-if="workOrder.contractor_id" class="flex items-center gap-3">
                <User class="w-5 h-5 text-muted-foreground" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('maintenance.workOrders.contractor', 'Contractor') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ workOrder.contractor_id }}</div>
                </div>
              </div>
              <div v-if="workOrder.scheduled_date" class="flex items-center gap-3">
                <Calendar class="w-5 h-5 text-muted-foreground" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('maintenance.workOrders.scheduled', 'Scheduled') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatDate(workOrder.scheduled_date) }}</div>
                </div>
              </div>
              <div v-if="workOrder.budget" class="flex items-center gap-3">
                <Icon icon="mdi:currency-usd" :size="20" class="text-muted-foreground" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('maintenance.workOrders.budget', 'Budget') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatCurrency(workOrder.budget) }}</div>
                </div>
              </div>
              <div v-if="workOrder.actual_cost" class="flex items-center gap-3">
                <Icon icon="mdi:receipt" :size="20" class="text-muted-foreground" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('maintenance.workOrders.actualCost', 'Actual Cost') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatCurrency(workOrder.actual_cost) }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- Timeline Card -->
          <div class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <h2 class="text-lg font-semibold text-foreground mb-4">
              {{ t('common.timeline', 'Timeline') }}
            </h2>
            <div class="space-y-4">
              <div class="flex items-start gap-3">
                <Clock class="w-5 h-5 text-muted-foreground mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('common.created', 'Created') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatDate(workOrder.created_at) }}</div>
                </div>
              </div>
              <div v-if="workOrder.started_date" class="flex items-start gap-3">
                <AlertCircle class="w-5 h-5 text-muted-foreground mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('maintenance.workOrders.started', 'Started') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatDate(workOrder.started_date) }}</div>
                </div>
              </div>
              <div v-if="workOrder.completed_date" class="flex items-start gap-3">
                <CheckCircle class="w-5 h-5 text-muted-foreground mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('maintenance.workOrders.status.completed', 'Completed') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatDate(workOrder.completed_date) }}</div>
                </div>
              </div>
              <div class="flex items-start gap-3">
                <Clock class="w-5 h-5 text-muted-foreground mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-foreground">
                    {{ t('common.updated', 'Last Updated') }}
                  </div>
                  <div class="text-xs text-muted-foreground">{{ formatDate(workOrder.updated_at) }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div v-if="workOrder.request_id" class="bg-card border border-zinc-200/60 rounded-lg p-6">
            <button
              @click="viewMaintenanceRequest"
              class="w-full inline-flex items-center justify-center gap-2 px-4 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
            >
              <AlertCircle class="w-4 h-4" />
              {{ t('maintenance.workOrders.viewRequest', 'View Maintenance Request') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Not Found -->
    <div v-else class="text-center py-12">
      <h2 class="text-xl font-semibold text-foreground mb-2">
        {{ t('maintenance.workOrders.notFound', 'Work Order Not Found') }}
      </h2>
      <p class="text-muted-foreground mb-4">
        {{ t('maintenance.workOrders.notFoundMessage', 'The work order you\'re looking for doesn\'t exist.') }}
      </p>
      <button
        @click="router.push('/maintenance/work-orders')"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
      >
        <ArrowLeft class="w-4 h-4" />
        {{ t('common.back', 'Back to Work Orders') }}
      </button>
    </div>
    </div>
  </div>
</template>







