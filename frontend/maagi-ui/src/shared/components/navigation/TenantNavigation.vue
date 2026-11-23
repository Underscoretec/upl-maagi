<template>
  <div class="space-y-1">
    <!-- My Home Dashboard -->
    <router-link
      :to="{ name: 'tenant-dashboard' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'tenant-dashboard' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myHomeDashboard') }}
    </router-link>

    <!-- Quick Actions - Always Expanded -->
    <div class="space-y-1">
      <div class="text-xs font-semibold text-primary-600 uppercase tracking-wider px-2 py-1 bg-primary-50 rounded">
        {{ $t('navigation.quickActions') }}
      </div>

      <NavItem 
        :to="{ name: 'pay-rent' }"
        route-name="pay-rent"
        :label="$t('navigation.payRent')"
        emoji="💳"
        badge-color="green"
      />
      
      <NavItem 
        :to="{ name: 'submit-maintenance' }"
        route-name="submit-maintenance"
        :label="$t('navigation.submitMaintenanceRequest')"
        emoji="🔧"
      />
      
      <NavItem 
        :to="{ name: 'upload-document' }"
        route-name="upload-document"
        :label="$t('navigation.uploadDocument')"
        emoji="📄"
      />
      
      <NavItem 
        :to="{ name: 'tenant-notifications' }"
        route-name="tenant-notifications"
        :label="$t('navigation.viewNotifications')"
        emoji="🔔"
        :badge="notificationCount > 0 ? notificationCount : undefined"
        badge-color="red"
      />
      
      <NavItem 
        :to="{ name: 'contact-manager' }"
        route-name="contact-manager"
        :label="$t('navigation.contactPropertyManager')"
        emoji="📞"
      />
    </div>

    <!-- Rent & Payments -->
    <CollapsibleSection 
      :title="$t('navigation.rentPayments')"
      :is-expanded="expandedSections.payments"
      @toggle="toggleSection('payments')"
    >
      <template #icon>
        <CurrencyDollarIcon class="mr-3 h-5 w-5 flex-shrink-0 text-green-600" />
      </template>

      <NavItem 
        :to="{ name: 'make-payment' }"
        route-name="make-payment"
        :label="$t('navigation.makePayment')"
        icon="CurrencyDollarIcon"
      />
      
      <NavItem 
        :to="{ name: 'payment-history' }"
        route-name="payment-history"
        :label="$t('navigation.paymentHistory')"
        icon="ClipboardDocumentListIcon"
      />
      
      <NavItem 
        :to="{ name: 'lease-balance' }"
        route-name="lease-balance"
        :label="$t('navigation.leaseBalance')"
        icon="ChartBarIcon"
      />
      
      <NavItem 
        :to="{ name: 'payment-methods' }"
        route-name="payment-methods"
        :label="$t('navigation.paymentMethods')"
        icon="CreditCardIcon"
      />
    </CollapsibleSection>

    <!-- My Rental Property -->
    <CollapsibleSection 
      :title="$t('navigation.myRentalProperty')"
      :is-expanded="expandedSections.property"
      @toggle="toggleSection('property')"
    >
      <template #icon>
        <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0 text-blue-600" />
      </template>

      <NavItem 
        :to="{ name: 'property-details' }"
        route-name="property-details"
        :label="$t('navigation.propertyDetails')"
        icon="BuildingOfficeIcon"
      />
      
      <NavItem 
        :to="{ name: 'lease-information' }"
        route-name="lease-information"
        :label="$t('navigation.leaseInformation')"
        icon="DocumentTextIcon"
      />
      
      <NavItem 
        :to="{ name: 'property-handbook' }"
        route-name="property-handbook"
        :label="$t('navigation.propertyHandbook')"
        icon="BookOpenIcon"
      />
    </CollapsibleSection>

    <!-- My Documents -->
    <CollapsibleSection 
      :title="$t('navigation.myDocuments')"
      :is-expanded="expandedSections.documents"
      @toggle="toggleSection('documents')"
    >
      <template #icon>
        <DocumentIcon class="mr-3 h-5 w-5 flex-shrink-0 text-gray-600" />
      </template>

      <NavItem 
        :to="{ name: 'lease-agreement' }"
        route-name="lease-agreement"
        :label="$t('navigation.leaseAgreement')"
        icon="DocumentTextIcon"
      />
      
      <NavItem 
        :to="{ name: 'uploaded-documents' }"
        route-name="uploaded-documents"
        :label="$t('navigation.uploadedDocuments')"
        icon="FolderIcon"
      />
      
      <NavItem 
        :to="{ name: 'property-documents' }"
        route-name="property-documents"
        :label="$t('navigation.propertyDocuments')"
        icon="ArchiveBoxIcon"
      />
    </CollapsibleSection>

    <!-- Notifications & Updates -->
    <CollapsibleSection 
      :title="$t('navigation.notificationsUpdates')"
      :is-expanded="expandedSections.notifications"
      @toggle="toggleSection('notifications')"
    >
      <template #icon>
        <BellIcon class="mr-3 h-5 w-5 flex-shrink-0 text-yellow-600" />
      </template>

      <NavItem 
        :to="{ name: 'maintenance-status' }"
        route-name="maintenance-status"
        :label="$t('navigation.maintenanceStatus')"
        icon="WrenchScrewdriverIcon"
        :badge="maintenanceCount > 0 ? maintenanceCount : undefined"
        badge-color="blue"
      />
      
      <NavItem 
        :to="{ name: 'property-notices' }"
        route-name="property-notices"
        :label="$t('navigation.propertyNotices')"
        icon="SpeakerWaveIcon"
      />
      
      <NavItem 
        :to="{ name: 'communication-history' }"
        route-name="communication-history"
        :label="$t('navigation.communicationHistory')"
        icon="ChatBubbleLeftIcon"
      />
    </CollapsibleSection>

    <!-- My Profile -->
    <router-link
      :to="{ name: 'tenant-profile' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'tenant-profile' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <UserIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myProfile') }}
    </router-link>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  HomeIcon,
  CurrencyDollarIcon,
  BuildingOfficeIcon,
  DocumentIcon,
  BellIcon,
  UserIcon
} from '@heroicons/vue/24/outline'
import CollapsibleSection from '../CollapsibleSection.vue'
import NavItem from '../NavItem.vue'

const route = useRoute()
const { t } = useI18n()

const currentRouteName = computed(() => route.name as string)

// Mock notification/maintenance counts - would come from API in real app
const notificationCount = ref(3)
const maintenanceCount = ref(1)

const expandedSections = ref({
  payments: true,
  property: false,
  documents: false,
  notifications: true
})

const toggleSection = (section: string) => {
  expandedSections.value[section] = !expandedSections.value[section]
}
</script>