<template>
  <div class="space-y-1">
    <!-- Property Overview -->
    <router-link
      :to="{ name: 'property-overview' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'property-overview' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <HomeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.myOverview') }}
    </router-link>

    <!-- Properties -->
    <CollapsibleSection 
      :title="$t('navigation.properties')"
      :is-expanded="expandedSections.properties"
      @toggle="toggleSection('properties')"
    >
      <template #icon>
        <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0 text-blue-600" />
      </template>

      <NavItem 
        :to="{ name: 'properties-dashboard' }"
        route-name="properties-dashboard"
        :label="$t('navigation.propertiesDashboard')"
        icon="ChartBarIcon"
      />
      
      <NavItem 
        :to="{ name: 'property-performance' }"
        route-name="property-performance"
        :label="$t('navigation.propertyPerformance')"
        icon="TrendingUpIcon"
      />
      
      <NavItem 
        :to="{ name: 'maintenance-overview' }"
        route-name="maintenance-overview"
        :label="$t('navigation.maintenanceOverview')"
        icon="WrenchScrewdriverIcon"
      />
    </CollapsibleSection>

    <!-- Owner Management -->
    <CollapsibleSection 
      :title="$t('navigation.propertyOwnersSection')"
      :is-expanded="expandedSections.owners"
      @toggle="toggleSection('owners')"
    >
      <template #icon>
        <UsersIcon class="mr-3 h-5 w-5 flex-shrink-0 text-green-600" />
      </template>

      <NavItem 
        :to="{ name: 'owners-list' }"
        route-name="owners-list"
        :label="$t('navigation.viewAllOwners')"
        icon="UsersIcon"
      />
      
      <NavItem 
        :to="{ name: 'owners-create' }"
        route-name="owners-create"
        :label="$t('navigation.addOwner')"
        icon="PlusIcon"
      />
      
      <NavItem 
        :to="{ name: 'owner-relationships' }"
        route-name="owner-relationships"
        :label="$t('navigation.ownerAgreements')"
        icon="HandshakeIcon"
      />
    </CollapsibleSection>

    <!-- Limited Financial Access (Read-only) -->
    <router-link
      :to="{ name: 'financial-summary' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'financial-summary' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <EyeIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.statementsReports') }}
    </router-link>

    <!-- Communication Center -->
    <router-link
      :to="{ name: 'communication-center' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'communication-center' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <ChatBubbleLeftRightIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.communication.PROPERTY_DASHBOARD') }}
      <span class="ml-auto inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
        {{ $t('navigation.badges.new') }}
      </span>
    </router-link>

    <!-- Settings -->
    <router-link
      :to="{ name: 'profile-settings' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'profile-settings' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <UserIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.profileSettings') }}
    </router-link>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  HomeIcon,
  BuildingOfficeIcon,
  UsersIcon,
  EyeIcon,
  UserIcon,
  ChatBubbleLeftRightIcon
} from '@heroicons/vue/24/outline'
import CollapsibleSection from '../CollapsibleSection.vue'
import NavItem from '../NavItem.vue'

const props = defineProps<{
  selectedOwner?: any
}>()

const emit = defineEmits<{
  ownerSelected: [owner: any]
}>()

const route = useRoute()
const { t } = useI18n()

const currentRouteName = computed(() => route.name as string)

const expandedSections = ref({
  properties: true,
  owners: false
})

const toggleSection = (section: string) => {
  expandedSections.value[section] = !expandedSections.value[section]
}
</script>