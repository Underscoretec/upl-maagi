<template>
  <div class="owner-portal-home p-6">
    <!-- Header Section -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.portal.home') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('owner.portal.welcome') }}, {{ userFullName }}
      </p>
    </div>

    <!-- Overview Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Properties -->
      <div class="card p-6 bg-blue-50 border border-blue-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <BuildingOfficeIcon class="h-10 w-10 text-blue-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.totalProperties') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ totalProperties }}</p>
          </div>
        </div>
      </div>

      <!-- Active Leases -->
      <div class="card p-6 bg-green-50 border border-green-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <DocumentTextIcon class="h-10 w-10 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.activeLeases') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ activeLeases }}</p>
          </div>
        </div>
      </div>

      <!-- Monthly Income -->
      <div class="card p-6 bg-purple-50 border border-purple-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CurrencyDollarIcon class="h-10 w-10 text-purple-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.monthlyIncome') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ formatMoney(monthlyIncome) }}</p>
          </div>
        </div>
      </div>

      <!-- Unread Messages -->
      <div
        class="card p-6 cursor-pointer hover:shadow-md transition-shadow"
        :class="hasUnreadMessages ? 'bg-orange-50 border border-orange-200' : 'bg-gray-50'"
        @click="navigateToMessages"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ChatBubbleLeftIcon class="h-10 w-10" :class="hasUnreadMessages ? 'text-orange-600' : 'text-gray-400'" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.unreadMessages') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ unreadCount }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Alert for Overdue Payments -->
    <div v-if="hasOverduePayments" class="mb-8 bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <div class="flex-shrink-0">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        </div>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">
            {{ $t('owner.portal.stats.overduePayments') }}
          </h3>
          <div class="mt-2 text-sm text-red-700">
            <p>{{ $t('owner.portal.overduePaymentsMessage', { count: overduePayments?.length || 0 }) }} {{ formatMoney(totalOverdueAmount) }}</p>
          </div>
          <div class="mt-4">
            <router-link
              :to="{ name: 'owner-portal-payments', query: { status: 'overdue' } }"
              class="btn-sm btn-primary"
            >
              {{ $t('owner.portal.viewOverduePayments') }}
            </router-link>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
      <!-- Payment Status Section -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-semibold text-gray-900">{{ $t('owner.portal.paymentsTitle') }}</h2>
            <router-link
              :to="{ name: 'owner-portal-payments' }"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ $t('owner.portal.viewAll') }}
            </router-link>
          </div>
        </div>
        <div class="p-6">
          <!-- Loading State -->
          <div v-if="paymentsLoading" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            <p class="text-gray-500 mt-2">{{ $t('owner.portal.loading') }}</p>
          </div>

          <!-- Payment List -->
          <div v-else-if="payments && payments.length > 0" class="space-y-4">
            <div
              v-for="payment in payments.slice(0, 5)"
              :key="payment.id"
              class="flex items-center justify-between p-3 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors"
            >
              <div class="flex-1">
                <p class="text-sm font-medium text-gray-900">{{ payment.property_address }}</p>
                <p class="text-xs text-gray-500">{{ $t('owner.portal.renter') }}: {{ titledName(payment.renter_display_name ?? payment.tenant_display_name, payment.renter_salutation, t) }} - {{ payment.month_year }}</p>
              </div>
              <div class="text-right">
                <p class="text-sm font-semibold text-gray-900">{{ formatMoney(payment.monthly_rent.amount) }}</p>
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getPaymentStatusBadge(payment.payment_status)"
                >
                  {{ $t(`owner.portal.paymentStatuses.${payment.payment_status}`) }}
                </span>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-else class="text-center py-8">
            <CurrencyDollarIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
            <h3 class="text-sm font-medium text-gray-900 mb-1">{{ $t('owner.portal.noPayments') }}</h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.noPaymentsDesc') }}</p>
          </div>
        </div>
      </div>

      <!-- Recent Activity Section -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-semibold text-gray-900">{{ $t('owner.portal.activitiesTitle') }}</h2>
            <router-link
              :to="{ name: 'owner-portal-home' }"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ $t('owner.portal.viewAll') }}
            </router-link>
          </div>
        </div>
        <div class="p-6">
          <!-- Loading State -->
          <div v-if="activitiesLoading" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            <p class="text-gray-500 mt-2">{{ $t('owner.portal.loading') }}</p>
          </div>

          <!-- Activity Timeline -->
          <div v-else-if="recentActivities && recentActivities.length > 0" class="flow-root">
            <ul class="-mb-8">
              <li v-for="(activity, index) in recentActivities.slice(0, 5)" :key="activity.id">
                <div class="relative pb-8" :class="{ 'pb-0': index === (recentActivities?.length || 0) - 1 }">
                  <span
                    v-if="index !== (recentActivities?.length || 0) - 1"
                    class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                    aria-hidden="true"
                  />
                  <div class="relative flex space-x-3">
                    <div>
                      <span
                        class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                        :class="getActivityIconBg(activity.severity)"
                      >
                        <component :is="getActivityIcon(activity.activity_type)" class="h-5 w-5 text-white" />
                      </span>
                    </div>
                    <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                      <div>
                        <p class="text-sm font-medium text-gray-900">{{ activity.activity_title }}</p>
                        <p class="text-sm text-gray-500">{{ activity.activity_description }}</p>
                      </div>
                      <div class="whitespace-nowrap text-right text-xs text-gray-500">
                        {{ formatRelativeTime(activity.created_at) }}
                      </div>
                    </div>
                  </div>
                </div>
              </li>
            </ul>
          </div>

          <!-- Empty State -->
          <div v-else class="text-center py-8">
            <ClipboardDocumentListIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
            <h3 class="text-sm font-medium text-gray-900 mb-1">{{ $t('owner.portal.noActivities') }}</h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.noActivitiesDesc') }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Documents & Messages Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Recent Documents -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-semibold text-gray-900">{{ $t('owner.portal.documentsTitle') }}</h2>
            <router-link
              :to="{ name: 'owner-documents' }"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ $t('owner.portal.viewAll') }}
            </router-link>
          </div>
        </div>
        <div class="p-6">
          <!-- Loading State -->
          <div v-if="documentsLoading" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            <p class="text-gray-500 mt-2">{{ $t('owner.portal.loading') }}</p>
          </div>

          <!-- Document List -->
          <div v-else-if="documents && documents.length > 0" class="space-y-3">
            <div
              v-for="doc in documents.slice(0, 5)"
              :key="doc.id"
              class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors cursor-pointer"
              @click="viewDocument(doc)"
            >
              <FolderIcon class="h-8 w-8 text-gray-400" />
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-gray-900 truncate">{{ doc.document_title }}</p>
                <p class="text-xs text-gray-500">{{ $t(`owner.portal.documentTypes.${doc.document_type}`) }}</p>
              </div>
              <div class="text-right">
                <p class="text-xs text-gray-500">{{ formatDate(doc.upload_date) }}</p>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-else class="text-center py-8">
            <FolderIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
            <h3 class="text-sm font-medium text-gray-900 mb-1">{{ $t('owner.portal.noDocuments') }}</h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.noDocumentsDesc') }}</p>
          </div>
        </div>
      </div>

      <!-- Messages Section -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-semibold text-gray-900">{{ $t('owner.portal.messagesTitle') }}</h2>
            <button
              @click="openMessageComposer"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ $t('owner.portal.sendMessageToAgency') }}
            </button>
          </div>
        </div>
        <div class="p-6">
          <!-- Loading State -->
          <div v-if="messagesLoading" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            <p class="text-gray-500 mt-2">{{ $t('owner.portal.loading') }}</p>
          </div>

          <!-- Message List -->
          <div v-else-if="messages && messages.length > 0" class="space-y-3">
            <div
              v-for="message in messages.slice(0, 5)"
              :key="message.id"
              class="p-3 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors cursor-pointer"
              :class="{ 'bg-blue-50 border-l-4 border-blue-500': !message.is_read }"
              @click="viewMessage(message)"
            >
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <p class="text-sm font-medium text-gray-900">{{ message.topic }}</p>
                  <p class="text-xs text-gray-500 mt-1 line-clamp-2">{{ message.message_text }}</p>
                </div>
                <div class="ml-3">
                  <p class="text-xs text-gray-500">{{ formatRelativeTime(message.created_at) }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-else class="text-center py-8">
            <ChatBubbleLeftIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
            <h3 class="text-sm font-medium text-gray-900 mb-1">{{ $t('owner.portal.noMessages') }}</h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.noMessagesDesc') }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  BuildingOfficeIcon,
  DocumentTextIcon,
  CurrencyDollarIcon,
  ChatBubbleLeftIcon,
  ExclamationTriangleIcon,
  ClipboardDocumentListIcon,
  FolderIcon,
  CheckCircleIcon,
  BellIcon,
  WrenchScrewdriverIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import type { LegalDocument, OwnerMessage, ActivityType, ActivitySeverity } from '@/types/ownerPortal'
import { formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()

// Use the Owner Portal composable
const {
  home,
  homeLoading,
  fetchHome,

  payments,
  overduePayments,
  paymentsLoading,
  hasOverduePayments,
  totalOverdueAmount,
  fetchPayments,
  fetchOverduePayments,

  documents,
  documentsLoading,
  fetchDocuments,

  messages,
  unreadCount,
  messagesLoading,
  hasUnreadMessages,
  fetchMessages,
  fetchUnreadMessageCount,

  recentActivities,
  activitiesLoading,
  fetchRecentActivities,

  formatMoney
} = useOwnerPortal()

// Computed properties from home dashboard
const totalProperties = computed(() => home.value?.owner_profile.total_properties || 0)
const activeLeases = computed(() => home.value?.alerts.overdue_payments || 0) // TODO: Get actual active leases count from backend
const monthlyIncome = computed(() => home.value?.financial_summary.current_balance.amount || 0)
const totalPaidAmount = computed(() => home.value?.financial_summary.current_balance.amount || 0)

// Computed Properties
const userFullName = computed(() => authStore.userFullName || 'Owner')

// Payment Status Badge Styling
const getPaymentStatusBadge = (status: string) => {
  const badgeMap: Record<string, string> = {
    paid: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-orange-100 text-orange-800'
  }
  return badgeMap[status] || 'bg-gray-100 text-gray-800'
}

// Activity Icon Mapping
const getActivityIcon = (type: ActivityType) => {
  const iconMap: Record<ActivityType, any> = {
    payment: CurrencyDollarIcon,
    document: FolderIcon,
    message: ChatBubbleLeftIcon,
    maintenance: WrenchScrewdriverIcon,
    lease: DocumentTextIcon,
    property: BuildingOfficeIcon,
    tax: ClipboardDocumentListIcon,
    alert: BellIcon
  }
  return iconMap[type] || InformationCircleIcon
}

// Activity Icon Background
const getActivityIconBg = (severity: ActivitySeverity) => {
  const bgMap: Record<ActivitySeverity, string> = {
    info: 'bg-blue-500',
    warning: 'bg-yellow-500',
    error: 'bg-red-500',
    success: 'bg-green-500'
  }
  return bgMap[severity] || 'bg-gray-500'
}

// Date Formatting
const formatDate = (dateString: string) => {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

const formatRelativeTime = (dateString: string) => {
  const date = new Date(dateString)
  const now = new Date()
  const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000)

  if (diffInSeconds < 60) return 'Just now'
  if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}m ago`
  if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}h ago`
  if (diffInSeconds < 604800) return `${Math.floor(diffInSeconds / 86400)}d ago`
  return formatDate(dateString)
}

// Navigation Methods
const navigateToMessages = () => {
  router.push({ name: 'owner-messages' })
}

const viewDocument = (doc: LegalDocument) => {
  // Open document in new tab or modal
  window.open(doc.file_url, '_blank')
}

const viewMessage = (message: OwnerMessage) => {
  // Navigate to messages view - message detail could be implemented later
  router.push({ name: 'owner-messages' })
}

const openMessageComposer = () => {
  // Navigate to messages view which has a compose modal
  router.push({ name: 'owner-messages' })
}

// Data Fetching
onMounted(async () => {
  // Fetch all dashboard data in parallel
  await Promise.all([
    fetchHome(),
    fetchPayments({ limit: 5 }),
    fetchOverduePayments(),
    fetchDocuments({ limit: 5 }),
    fetchMessages({ limit: 5 }),
    fetchRecentActivities(),
    fetchUnreadMessageCount()
  ])
})
</script>

<style scoped>
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
