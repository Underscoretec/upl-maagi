<template>
  <div class="space-y-3">
    <!-- Operations Center Widget -->
    <div class="px-2 pt-2">
      <OperationsCenterWidget />
    </div>

    <!-- Quick Actions Section -->
    <div class="px-2">
      <QuickActionsSection />
    </div>

    <!-- Divider -->
    <div class="border-t border-gray-200 my-2"></div>

    <!-- Tenant Management Section -->
    <CollapsibleSection
      :title="t('admin.navigation.sections.tenantManagement')"
      :is-expanded="expandedSections.tenantManagement"
      @toggle="toggleSection('tenantManagement')"
    >
      <template #icon>
        <BuildingOffice2Icon class="mr-3 h-5 w-5 flex-shrink-0 text-gray-400" />
      </template>

      <NavItem
        :to="{ name: 'tenants-list' }"
        route-name="tenants-list"
        :label="t('admin.navigation.tenantManagement.overview')"
        icon="RectangleStackIcon"
      />

      <NavItem
        :to="{ name: 'tenant-operations-center' }"
        route-name="tenant-operations-center"
        :label="t('admin.navigation.tenantManagement.quickSetup')"
        icon="BoltIcon"
      />

      <NavItem
        :to="{ name: 'tenant-health-monitoring' }"
        route-name="tenant-health-monitoring"
        :label="t('admin.navigation.tenantManagement.healthMonitoring')"
        icon="HeartIcon"
      />

      <NavItem
        :to="{ name: 'tenant-analytics' }"
        route-name="tenant-analytics"
        :label="t('admin.navigation.tenantManagement.usageAnalytics')"
        icon="ChartBarIcon"
      />
    </CollapsibleSection>

    <!-- User Administration Section -->
    <CollapsibleSection
      :title="t('admin.navigation.sections.userAdministration')"
      :is-expanded="expandedSections.userAdmin"
      @toggle="toggleSection('userAdmin')"
    >
      <template #icon>
        <UsersIcon class="mr-3 h-5 w-5 flex-shrink-0 text-gray-400" />
      </template>

      <NavItem
        :to="{ name: 'system-users' }"
        route-name="system-users"
        :label="t('admin.navigation.userAdministration.userManagement')"
        icon="UsersIcon"
      />

      <NavItem
        :to="{ name: 'system-roles' }"
        route-name="system-roles"
        :label="t('admin.navigation.userAdministration.rolePermissions')"
        icon="ShieldCheckIcon"
      />

      <NavItem
        :to="{ name: 'tenant-statistics' }"
        route-name="tenant-statistics"
        :label="t('admin.navigation.userAdministration.userAnalytics')"
        icon="ChartBarIcon"
      />

      <NavItem
        :to="{ name: 'access-audit' }"
        route-name="access-audit"
        :label="t('admin.navigation.userAdministration.accessAudit')"
        icon="ClipboardDocumentListIcon"
      />
    </CollapsibleSection>

    <!-- Security & Compliance Section -->
    <CollapsibleSection
      :title="t('admin.navigation.sections.securityCompliance')"
      :is-expanded="expandedSections.security"
      @toggle="toggleSection('security')"
    >
      <template #icon>
        <ShieldCheckIcon class="mr-3 h-5 w-5 flex-shrink-0 text-gray-400" />
      </template>

      <NavItem
        :to="{ name: 'security-center' }"
        route-name="security-center"
        :label="t('admin.navigation.securityCompliance.securityDashboard')"
        icon="ShieldCheckIcon"
      />

      <NavItem
        :to="{ name: 'access-audit' }"
        route-name="access-audit"
        :label="t('admin.navigation.securityCompliance.auditTrail')"
        icon="ClipboardDocumentListIcon"
      />
    </CollapsibleSection>

    <!-- System Administration Section -->
    <CollapsibleSection
      :title="t('admin.navigation.sections.systemAdministration')"
      :is-expanded="expandedSections.systemAdmin"
      @toggle="toggleSection('systemAdmin')"
    >
      <template #icon>
        <Cog6ToothIcon class="mr-3 h-5 w-5 flex-shrink-0 text-gray-400" />
      </template>

      <NavItem
        :to="{ name: 'platform-config' }"
        route-name="platform-config"
        :label="t('admin.navigation.systemAdministration.platformSettings')"
        icon="Cog6ToothIcon"
      />

      <NavItem
        :to="{ name: 'system-overview' }"
        route-name="system-overview"
        :label="t('admin.navigation.systemAdministration.systemOverview')"
        icon="ChartBarIcon"
      />

      <NavItem
        :to="{ name: 'system-performance' }"
        route-name="system-performance"
        :label="t('admin.navigation.systemAdministration.performanceMonitoring')"
        icon="CpuChipIcon"
      />

      <NavItem
        :to="{ name: 'system-reports' }"
        route-name="system-reports"
        :label="t('admin.navigation.systemAdministration.systemReports')"
        icon="DocumentChartBarIcon"
      />

      <NavItem
        :to="{ name: 'workflow-definitions' }"
        route-name="workflow-definitions"
        :label="t('admin.navigation.systemAdministration.workflowDefinitions')"
        icon="AdjustmentsHorizontalIcon"
      />

      <NavItem
        :to="{ name: 'schedules' }"
        route-name="schedules"
        :label="t('admin.navigation.systemAdministration.schedules')"
        icon="ClockIcon"
      />
    </CollapsibleSection>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ChartBarIcon,
  UsersIcon,
  ShieldCheckIcon,
  BuildingOffice2Icon,
  Cog6ToothIcon,
  DocumentChartBarIcon,
  ClipboardDocumentListIcon,
  HeartIcon,
  CpuChipIcon,
  RectangleStackIcon,
  BoltIcon,
  ClockIcon,
  AdjustmentsHorizontalIcon
} from '@heroicons/vue/24/outline'
import CollapsibleSection from '../CollapsibleSection.vue'
import NavItem from '../NavItem.vue'
import OperationsCenterWidget from '@/features/admin/components/OperationsCenterWidget.vue'
import QuickActionsSection from '@/features/admin/components/QuickActionsSection.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n() // Force reload

const currentRouteName = computed(() => route.name as string)

const expandedSections = ref({
  tenantManagement: true,
  userAdmin: true,
  security: false,
  systemAdmin: false
})

const toggleSection = (section: string) => {
  expandedSections.value[section] = !expandedSections.value[section]
}
</script>