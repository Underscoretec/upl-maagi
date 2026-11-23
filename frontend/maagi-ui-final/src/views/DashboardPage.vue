<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import InsightsCard from '@/components/dashboard/InsightsCard.vue'
import ListingsSection from '@/components/dashboard/ListingsSection.vue'
import UpcomingSchedulesWidget from '@/components/dashboard/UpcomingSchedulesWidget.vue'
import { dashboardApi, type DashboardKPI } from '@/services/dashboardApi'
import { useDashboardRealtime } from '@/composables/useDashboardRealtime'
import { Clock, Home, Users, Wrench, UserPlus, Key, Building2 } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import PageHeader from '@/components/ui/PageHeader.vue'

const { t } = useTranslation()

const kpis = ref<DashboardKPI>({
  propertyOwners: 0,
  managedProperties: 0,
  rentedProperties: 0,
  availableProperties: 0,
  maintenanceRequests: 0,
  prospects: 0,
  activeLeases: 0,
})

const isLoading = ref(true)

// Setup realtime updates
const dashboardRealtime = useDashboardRealtime()
let unsubscribe: (() => void) | null = null

const loadKPIs = async () => {
  isLoading.value = true
  try {
    const apiKPIs = await dashboardApi.getKPIs()
    kpis.value = apiKPIs

    // Also trigger initial refresh in realtime composable
    await dashboardRealtime.refreshKPIs()
  } catch (error) {
    console.error('Failed to load dashboard KPIs:', error)
  } finally {
    isLoading.value = false
  }
}

onMounted(async () => {
  // Load initial KPIs
  await loadKPIs()

  // Subscribe to realtime updates (both event bus and WebSocket)
  unsubscribe = dashboardRealtime.subscribe((updatedKPIs) => {
    kpis.value = updatedKPIs
  })

  // Also watch reactive KPIs directly for immediate updates
  // This ensures we get instant updates even before API refresh completes
})

onUnmounted(() => {
  if (unsubscribe) {
    unsubscribe()
  }
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
      <!-- Overview Section -->
      <div class="mb-8">
        <PageHeader
          :title="t('features.dashboard.overview')"
          :breadcrumbs="[{ label: t('features.dashboard.overview', 'Dashboard') }]"
        />

        <!-- Main KPIs Card -->
        <Card class="mb-6 !rounded-xl">
          <CardContent class="p-6">
            <div class="flex flex-col sm:flex-row items-center justify-around">
              <!-- Managed Properties -->
              <div
                class="flex-1 pr-4 sm:border-r border-border pb-4 sm:pb-0 w-full sm:w-auto mb-4 sm:mb-0"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <Skeleton v-if="isLoading" class="h-10 w-20 mb-2" />
                    <p v-else class="text-4xl font-bold text-foreground">
                      {{ kpis.managedProperties }}
                    </p>
                    <Skeleton v-if="isLoading" class="h-4 w-32" />
                    <p v-else class="text-sm text-muted-foreground">
                      {{ t('features.dashboard.managedProperties') }}
                    </p>
                  </div>
                  <div class="ml-4">
                    <div class="w-10 h-10 bg-primary/10 rounded flex items-center justify-center">
                      <Building2 class="h-6 w-6 text-primary" />
                    </div>
                  </div>
                </div>
              </div>

              <!-- Rented Properties -->
              <div class="flex-1 pl-4 pt-4 sm:pt-0 w-full sm:w-auto">
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <Skeleton v-if="isLoading" class="h-10 w-20 mb-2" />
                    <p v-else class="text-4xl font-bold text-foreground">
                      {{ kpis.rentedProperties }}
                    </p>
                    <Skeleton v-if="isLoading" class="h-4 w-32" />
                    <p v-else class="text-sm text-muted-foreground">{{ t('features.dashboard.propertiesRented', 'Biens louées') }}</p>
                  </div>
                  <div class="ml-4">
                    <div class="w-10 h-10 bg-primary-100 dark:bg-primary-700/20 rounded flex items-center justify-center">
                      <Key class="h-6 w-6 text-primary dark:text-primary-400" />
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        <!-- Additional KPI Cards Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <!-- Available Properties -->
          <Card>
            <CardContent class="p-6">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <Skeleton v-if="isLoading" class="h-10 w-20 mb-2" />
                  <p v-else class="text-4xl font-bold text-foreground">
                    {{ kpis.availableProperties }}
                  </p>
                  <Skeleton v-if="isLoading" class="h-4 w-32" />
                  <p v-else class="text-sm text-muted-foreground">
                    {{ t('features.dashboard.availableProperties', 'Available Properties') }}
                  </p>
                </div>
                <div class="ml-4">
                  <div class="w-10 h-10 bg-accent/20 rounded flex items-center justify-center">
                    <Home class="h-6 w-6 text-accent-foreground" />
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Property Owners -->
          <Card>
            <CardContent class="p-6">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <Skeleton v-if="isLoading" class="h-10 w-20 mb-2" />
                  <p v-else class="text-4xl font-bold text-foreground">
                    {{ kpis.propertyOwners }}
                  </p>
                  <Skeleton v-if="isLoading" class="h-4 w-32" />
                  <p v-else class="text-sm text-muted-foreground">
                    {{ t('features.dashboard.propertyOwners') }}
                  </p>
                </div>
                <div class="ml-4">
                  <div class="w-10 h-10 bg-secondary/20 rounded flex items-center justify-center">
                    <Users class="h-6 w-6 text-secondary-foreground" />
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Prospects -->
          <Card>
            <CardContent class="p-6">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <Skeleton v-if="isLoading" class="h-10 w-20 mb-2" />
                  <p v-else class="text-4xl font-bold text-foreground">
                    {{ kpis.prospects }}
                  </p>
                  <Skeleton v-if="isLoading" class="h-4 w-32" />
                  <p v-else class="text-sm text-muted-foreground">
                    {{ t('features.dashboard.prospects', 'Prospects') }}
                  </p>
                </div>
                <div class="ml-4">
                  <div class="w-10 h-10 bg-primary-100 dark:bg-primary-700/20 rounded flex items-center justify-center">
                    <UserPlus class="h-6 w-6 text-primary dark:text-primary-400" />
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Maintenance Requests -->
          <Card>
            <CardContent class="p-6">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <Skeleton v-if="isLoading" class="h-10 w-20 mb-2" />
                  <p v-else class="text-4xl font-bold text-foreground">
                    {{ kpis.maintenanceRequests }}
                  </p>
                  <Skeleton v-if="isLoading" class="h-4 w-32" />
                  <p v-else class="text-sm text-muted-foreground">
                    {{ t('features.dashboard.maintenanceRequests') }}
                  </p>
                </div>
                <div class="ml-4">
                  <div class="w-10 h-10 bg-destructive/10 rounded flex items-center justify-center">
                    <Wrench class="h-6 w-6 text-destructive" />
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>

      <!-- Main Content: Insights and Listings -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Insights Section -->
        <div class="lg:col-span-2">
          <InsightsCard />
        </div>

        <!-- Listings Section -->
        <div class="space-y-6">
          <ListingsSection />
          <UpcomingSchedulesWidget />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped></style>
