<template>
  <div class="enhanced-renter-navigation space-y-2">
    <!-- Dashboard Home -->
    <NavigationItem 
      :to="{ name: 'renter-dashboard' }"
      :icon="HomeIcon"
      :label="$t('common.nav.dashboard')"
    />

    <!-- Pillar 1: Rent Payment -->
    <NavigationSection 
      :title="$t('renter.pillars.rentPayment')"
      :icon="CurrencyDollarIcon"
      icon-color="text-green-600"
      section-id="payment"
      :default-expanded="true"
    >
      <NavigationItem 
        :to="{ name: 'renter-payment-dashboard' }"
        :icon="CreditCardIcon"
        :label="$t('renter.payment.payRent')"
      />
      <NavigationItem 
        :to="{ name: 'renter-payment-history' }"
        :icon="ClockIcon"
        :label="$t('renter.payment.paymentHistory')"
      />
      <NavigationItem 
        :to="{ name: 'renter-payment-methods' }"
        :icon="BanknotesIcon"
        :label="$t('renter.payment.paymentMethods')"
      />
      <NavigationItem 
        :to="{ name: 'renter-lease-balance' }"
        :icon="ScaleIcon"
        :label="$t('renter.payment.leaseBalance')"
      />
    </NavigationSection>

    <!-- Pillar 2: Maintenance / Support -->
    <NavigationSection 
      :title="$t('renter.pillars.maintenanceSupport')"
      :icon="WrenchScrewdriverIcon"
      icon-color="text-orange-600"
      section-id="maintenance"
      :default-expanded="true"
    >
      <NavigationItem 
        :to="{ name: 'renter-maintenance' }"
        :icon="ChartBarIcon"
        :label="$t('renter.maintenance.overview')"
      />
      <NavigationItem 
        :to="{ name: 'renter-maintenance-request' }"
        :icon="PlusIcon"
        :label="$t('renter.maintenance.submitRequest')"
      />
      <NavigationItem 
        :to="{ name: 'renter-emergency-contact' }"
        :icon="ExclamationTriangleIcon"
        :label="$t('renter.maintenance.emergencyContact')"
      />
    </NavigationSection>

    <!-- Pillar 3: Communication / Notifications -->
    <NavigationSection 
      :title="$t('renter.pillars.communication')"
      :icon="ChatBubbleLeftRightIcon"
      icon-color="text-blue-600"
      section-id="communication"
      :default-expanded="false"
    >
      <NavigationItem 
        :to="{ name: 'renter-notifications' }"
        :icon="BellIcon"
        :label="$t('renter.communication.notifications')"
      />
      <NavigationItem 
        :to="{ name: 'renter-messages' }"
        :icon="InboxIcon"
        :label="$t('renter.communication.messages')"
      />
      <NavigationItem 
        :to="{ name: 'renter-contact-manager' }"
        :icon="UserGroupIcon"
        :label="$t('renter.communication.contactManager')"
      />
      <NavigationItem 
        :to="{ name: 'renter-announcements' }"
        :icon="SpeakerWaveIcon"
        :label="$t('renter.communication.announcements')"
      />
    </NavigationSection>

    <!-- Pillar 4: Documentation / Archiving -->
    <NavigationSection 
      :title="$t('renter.pillars.documentation')"
      :icon="DocumentDuplicateIcon"
      icon-color="text-purple-600"
      section-id="documents"
      :default-expanded="false"
    >
      <NavigationItem 
        :to="{ name: 'renter-lease-agreement' }"
        :icon="DocumentTextIcon"
        :label="$t('renter.documents.leaseAgreement')"
      />
      <NavigationItem 
        :to="{ name: 'renter-property-documents' }"
        :icon="FolderOpenIcon"
        :label="$t('renter.documents.propertyDocuments')"
      />
      <NavigationItem 
        :to="{ name: 'renter-upload-documents' }"
        :icon="ArrowUpTrayIcon"
        :label="$t('renter.documents.uploadDocuments')"
      />
      <NavigationItem 
        :to="{ name: 'renter-statements' }"
        :icon="ReceiptPercentIcon"
        :label="$t('renter.documents.statements')"
      />
      <NavigationItem 
        :to="{ name: 'renter-receipts' }"
        :icon="ReceiptRefundIcon"
        :label="$t('renter.documents.receipts')"
      />
    </NavigationSection>

    <!-- Pillar 5: Lease Lifecycle -->
    <NavigationSection 
      :title="$t('renter.pillars.leaseLifecycle')"
      :icon="ArrowPathIcon"
      icon-color="text-indigo-600"
      section-id="lifecycle"
      :default-expanded="false"
    >
      <NavigationItem 
        :to="{ name: 'renter-lease-overview' }"
        :icon="ClipboardDocumentCheckIcon"
        :label="$t('renter.lifecycle.leaseOverview')"
      />
      <NavigationItem 
        :to="{ name: 'renter-renewal-options' }"
        :icon="ArrowPathRoundedSquareIcon"
        :label="$t('renter.lifecycle.renewalOptions')"
      />
      <NavigationItem 
        :to="{ name: 'renter-move-in-checklist' }"
        :icon="CheckCircleIcon"
        :label="$t('renter.lifecycle.moveInChecklist')"
      />
      <NavigationItem 
        :to="{ name: 'renter-move-out-process' }"
        :icon="TruckIcon"
        :label="$t('renter.lifecycle.moveOutProcess')"
      />
      <NavigationItem 
        :to="{ name: 'renter-lease-modifications' }"
        :icon="PencilSquareIcon"
        :label="$t('renter.lifecycle.leaseModifications')"
      />
    </NavigationSection>

    <!-- Profile & Settings -->
    <div class="pt-4 border-t border-gray-200">
      <NavigationItem 
        :to="{ name: 'renter-profile' }"
        :icon="UserIcon"
        :label="$t('renter.profile.profileSettings')"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { 
  HomeIcon,
  CurrencyDollarIcon,
  CreditCardIcon,
  ClockIcon,
  BanknotesIcon,
  ScaleIcon,
  WrenchScrewdriverIcon,
  ChartBarIcon,
  PlusIcon,
  ExclamationTriangleIcon,
  ChatBubbleLeftRightIcon,
  BellIcon,
  InboxIcon,
  UserGroupIcon,
  SpeakerWaveIcon,
  DocumentDuplicateIcon,
  DocumentTextIcon,
  FolderOpenIcon,
  ArrowUpTrayIcon,
  ReceiptPercentIcon,
  ReceiptRefundIcon,
  ArrowPathIcon,
  ClipboardDocumentCheckIcon,
  ArrowPathRoundedSquareIcon,
  CheckCircleIcon,
  TruckIcon,
  PencilSquareIcon,
  UserIcon,
  CogIcon
} from '@heroicons/vue/24/outline'

// Import navigation components
import NavigationSection from '@/features/renters/components/navigation/NavigationSection.vue'
import NavigationItem from '@/features/renters/components/navigation/NavigationItem.vue'
</script>

<style scoped>
.enhanced-renter-navigation {
  @apply space-y-2 px-2;
}

/* Priority styling */
[priority="urgent"] {
  @apply ring-2 ring-red-500 ring-offset-1;
}

[priority="high"] {
  @apply ring-1 ring-blue-400;
}

[priority="medium"] {
  @apply border-l-4 border-yellow-400;
}
</style>