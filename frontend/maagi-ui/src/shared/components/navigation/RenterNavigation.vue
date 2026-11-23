<template>
  <div class="renter-navigation space-y-1">
    <!-- Dashboard (My Home) -->
    <router-link
      :to="{ name: 'renter-dashboard' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[isDashboard ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myHomeDashboard') }}
    </router-link>

    <!-- Messages -->
    <router-link
      :to="{ name: 'renter-messages' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-messages' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
      v-if="hasRoute('renter-messages')"
    >
      <ChatBubbleLeftIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('renter.communication.messages') }}
    </router-link>

    <!-- Notifications -->
    <router-link
      :to="{ name: 'renter-notifications' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-notifications' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
      v-if="hasRoute('renter-notifications')"
    >
      <BellIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('renter.communication.notifications') }}
    </router-link>

    <!-- Announcements -->
    <router-link
      :to="{ name: 'renter-announcements' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-announcements' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
      v-if="hasRoute('renter-announcements')"
    >
      <MegaphoneIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('renter.communication.announcements') }}
    </router-link>

    <!-- My Invoices -->
    <router-link
      :to="{ name: 'renter-invoices' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-invoices' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
      v-if="hasRoute('renter-invoices')"
    >
      <DocumentTextIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myInvoices') }}
    </router-link>

    <!-- My Statements (Avis d'échéance) -->
    <router-link
      :to="{ name: 'renter-statements' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-statements' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
      v-if="hasRoute('renter-statements')"
    >
      <DocumentChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myStatements') }}
    </router-link>

    <!-- My Account Statement (computed cumulative ledger — distinct from
         "My Statements" above, which lists the per-period Rent Notices) -->
    <router-link
      :to="{ name: 'renter-account-statement' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-account-statement' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
      v-if="hasRoute('renter-account-statement')"
    >
      <BanknotesIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('statements.renterPortal.navLabel') }}
    </router-link>

    <!-- My Profile -->
    <router-link
      :to="{ name: 'renter-profile' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'renter-profile' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <UserIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myProfile') }}
    </router-link>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  HomeIcon,
  UserIcon,
  ChatBubbleLeftIcon,
  BellIcon,
  MegaphoneIcon,
  DocumentTextIcon,
  DocumentChartBarIcon,
  BanknotesIcon,
} from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()

const currentRouteName = computed(() => route.name as string)

// Dashboard includes all renter-dashboard-* routes
const isDashboard = computed(() => {
  const name = currentRouteName.value
  return name === 'renter-dashboard' || name?.startsWith('renter-dashboard-')
    || name === 'renter-payment-history'
    || name === 'renter-payment-methods'
    || name === 'renter-maintenance' || name === 'renter-maintenance-request'
    || name === 'renter-maintenance-history'
    || name === 'payment-history' || name === 'lease-information'
})

// Check if a named route exists to avoid navigation errors
const hasRoute = (name: string) => {
  try {
    return router.hasRoute(name)
  } catch {
    return false
  }
}
</script>
