<script setup lang="ts">
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Home, ArrowLeft, ShieldX, LogOut, ExternalLink } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useFeatureFlagsStore } from '@/stores/featureFlags'
import { useRolePermissions, CANONICAL_ROLES } from '@/composables/useRolePermissions'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const featureFlags = useFeatureFlagsStore()
const { t } = useTranslation()
const { can, canAccessSettings, hasRole, isAgencyRole } = useRolePermissions()

const isRenter = computed(() => hasRole([CANONICAL_ROLES.RENTER]))
const isOwner = computed(() => hasRole([CANONICAL_ROLES.PROPERTY_OWNER]))

const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  if (typeof result === 'object' && result !== null) return fallback
  return (result as string) || fallback
}

// Get context from query params (what they tried to access)
const attemptedPath = computed(() => route.query.path as string | undefined)
const errorMessage = computed(() => route.query.message as string | undefined)

// List of pages the user can visit (mirrors sidebar access)
const allowedPages = computed(() => {
  const pages: Array<{ label: string; path: string }> = []

  if (isRenter.value) {
    pages.push({ label: getLabel('features.navigation.dashboard', 'My Dashboard'), path: '/renter-dashboard' })
    pages.push({ label: getLabel('features.navigation.maintenance', 'Maintenance Requests'), path: '/maintenance/requests' })
    return pages
  }

  if (isOwner.value) {
    pages.push({ label: getLabel('features.navigation.dashboard', 'My Dashboard'), path: '/owner-dashboard' })
    pages.push({ label: getLabel('owner.navigation.myProperties', 'My Properties'), path: '/properties' })
    pages.push({ label: getLabel('owner.navigation.financial', 'Financial Statements'), path: '/owner-financial' })
    if (featureFlags.taxModuleEnabled) {
      pages.push({ label: getLabel('owner.navigation.taxCenter', 'Tax Center'), path: '/owner-tax' })
    }
    pages.push({ label: getLabel('features.navigation.maintenance', 'Maintenance Requests'), path: '/maintenance/requests' })
    return pages
  }

  // Agency roles (permission-based)
  if (can('dashboard:read') || can('dashboard:*')) {
    pages.push({ label: getLabel('features.navigation.dashboard', 'Dashboard'), path: '/' })
  }
  if (can('owners:read')) {
    pages.push({ label: getLabel('features.navigation.propertyOwners', 'Property Owners'), path: '/property-owners' })
  }
  if (can('properties:read')) {
    pages.push({ label: getLabel('features.navigation.properties', 'Properties'), path: '/properties' })
  }
  if (can('renters:read')) {
    pages.push({ label: getLabel('features.navigation.renterManagement', 'Renter Management'), path: '/renter-management' })
  }
  if (can('prospects:read')) {
    pages.push({ label: getLabel('features.navigation.prospectManagement', 'Prospect Management'), path: '/prospect-management' })
  }
  if (can('financial:read')) {
    pages.push({ label: getLabel('features.navigation.invoices', 'Invoices'), path: '/documents/invoices' })
  }
  if (can('leases:read')) {
    pages.push({ label: getLabel('features.navigation.leases', 'Leases'), path: '/lease-management' })
  }
  if (can('documents:read')) {
    pages.push({ label: getLabel('features.navigation.documents', 'Documents'), path: '/documents' })
  }
  if (can('maintenance:read')) {
    pages.push({ label: getLabel('features.navigation.maintenance', 'Maintenance'), path: '/maintenance-requests' })
  }
  if (can('schedules:read')) {
    pages.push({ label: getLabel('features.navigation.schedules', 'Schedules'), path: '/schedules' })
  }
  if (can('properties:read') || can('agency:read')) {
    pages.push({ label: getLabel('features.navigation.draftApprovals', 'Draft Approvals'), path: '/draft-approvals' })
  }
  if (isAgencyRole.value) {
    pages.push({ label: getLabel('features.navigation.agencyOperations', 'Agency Operations'), path: '/agency-operations' })
  }
  if (canAccessSettings.value) {
    pages.push({ label: getLabel('pages.permissionDenied.brandSettings', 'Brand Settings'), path: '/settings/branding' })
  }

  return pages
})

const goHome = () => {
  router.push('/')
}

const goBack = () => {
  router.back()
}

const handleLogout = async () => {
  await authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="max-w-3xl mx-auto">
    <!-- 403 Header -->
    <div class="flex items-center gap-4 mb-6">
      <div class="shrink-0 w-14 h-14 rounded-full bg-destructive/10 flex items-center justify-center">
        <ShieldX class="w-8 h-8 text-destructive" />
      </div>
      <div>
        <h1 class="text-2xl font-bold text-foreground">{{ t('pages.permissionDenied.title', 'Access Denied') }}</h1>
        <p class="text-muted-foreground">
          {{ errorMessage || t('pages.permissionDenied.message', "You don't have permission to access this resource.") }}
        </p>
        <p v-if="attemptedPath" class="text-sm text-muted-foreground font-mono mt-1 bg-muted px-2 py-1 rounded inline-block">
          {{ attemptedPath }}
        </p>
      </div>
    </div>

    <!-- Actions -->
    <div class="flex flex-wrap items-center gap-3 mb-8">
      <button
        @click="goBack"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-foreground bg-muted hover:bg-muted/80 rounded-lg transition-colors"
      >
        <ArrowLeft class="w-4 h-4" />
        {{ t('pages.permissionDenied.goBack', 'Go Back') }}
      </button>
      <button
        @click="goHome"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-primary-foreground bg-primary hover:bg-primary/90 rounded-lg transition-colors"
      >
        <Home class="w-4 h-4" />
        {{ t('pages.permissionDenied.dashboard', 'Dashboard') }}
      </button>
      <button
        @click="handleLogout"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-destructive hover:bg-destructive/10 rounded-lg transition-colors border border-destructive/30"
      >
        <LogOut class="w-4 h-4" />
        {{ t('pages.permissionDenied.logOut', 'Log out') }}
      </button>
    </div>

    <!-- Pages you can visit -->
    <div class="border border-border rounded-lg bg-muted/30 p-4">
      <h2 class="text-sm font-semibold text-foreground mb-3 flex items-center gap-2">
        <ExternalLink class="w-4 h-4" />
        {{ t('pages.permissionDenied.pagesYouCanVisit', 'Pages you can visit') }}
      </h2>
      <ul v-if="allowedPages.length > 0" class="space-y-2">
        <li v-for="page in allowedPages" :key="page.path">
          <router-link
            :to="page.path"
            class="text-primary hover:underline font-medium flex items-center gap-2"
          >
            {{ page.label }}
          </router-link>
        </li>
      </ul>
      <p v-else class="text-sm text-muted-foreground">
        {{ t('pages.permissionDenied.noPages', 'No additional pages available for your role. Use Dashboard or log out.') }}
      </p>
    </div>

    <!-- Help Text -->
    <p class="mt-6 text-sm text-muted-foreground">
      {{ t('pages.permissionDenied.helpText', 'If you believe you should have access, contact your administrator or check your role permissions.') }}
    </p>
  </div>
</template>
