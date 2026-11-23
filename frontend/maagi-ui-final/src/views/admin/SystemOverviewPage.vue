<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableEmpty,
} from '@/components/ui/table'
import { Skeleton } from '@/components/ui/skeleton'
import { getHealthNoAuth } from '@/services/systemOverviewApi'
import type { HealthStatus } from '@/services/systemOverviewApi'
import { renterApi } from '@/services/renterApi'
import type { Renter } from '@/types/renter'

const { t } = useTranslation()
const router = useRouter()

const renters = ref<Renter[]>([])
const rentersTotal = ref(0)
const rentersLoading = ref(true)
const rentersError = ref<string | null>(null)

const health = ref<HealthStatus>({})
const healthLoading = ref(true)

const loadRenters = async () => {
  rentersLoading.value = true
  rentersError.value = null
  try {
    const response = await renterApi.getRenters({ page: 1, page_size: 10 })
    renters.value = response.data?.renters ?? []
    rentersTotal.value = response.data?.total ?? 0
  } catch (e) {
    rentersError.value = e instanceof Error ? e.message : 'Failed to load renters'
    renters.value = []
    rentersTotal.value = 0
  } finally {
    rentersLoading.value = false
  }
}

const loadHealth = async () => {
  healthLoading.value = true
  try {
    health.value = await getHealthNoAuth()
  } catch {
    health.value = { status: 'unhealthy' }
  } finally {
    healthLoading.value = false
  }
}

const healthStatusLabel = (status: string | undefined): string => {
  if (!status) return t('admin.systemOverview.healthUnknown', 'Unknown')
  switch (status.toLowerCase()) {
    case 'healthy':
      return t('admin.systemOverview.healthHealthy', 'Healthy')
    case 'degraded':
      return t('admin.systemOverview.healthDegraded', 'Degraded')
    case 'unhealthy':
    default:
      return t('admin.systemOverview.healthUnhealthy', 'Unhealthy')
  }
}

const healthStatusClass = (status: string | undefined): string => {
  if (!status) return 'bg-slate-100 text-slate-600'
  switch (status.toLowerCase()) {
    case 'healthy':
      return 'bg-primary-100 text-primary-700'
    case 'degraded':
      return 'bg-amber-100 text-amber-800'
    default:
      return 'bg-red-100 text-red-800'
  }
}

const renterDisplayName = (r: Renter): string => {
  if (r.full_name) return r.full_name
  return [r.first_name, r.last_name].filter(Boolean).join(' ') || r.email || r.id
}

onMounted(() => {
  loadRenters()
  loadHealth()
})
</script>

<template>
  <div class="max-w-6xl">
    <PageHeader
      :title="t('admin.systemOverview.title', 'System overview')"
      :description="t('admin.systemOverview.subtitle', 'Platform health and usage')"
      :breadcrumbs="[{ label: t('admin.systemOverview.title', 'System overview') }]"
    />

    <!-- KPI cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mt-6">
      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-sm font-medium text-slate-600">
            {{ t('admin.systemOverview.renters', 'Renters') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div v-if="rentersLoading" class="h-8 flex items-center">
            <Skeleton class="h-8 w-16" />
          </div>
          <p v-else class="text-2xl font-semibold">{{ rentersTotal }}</p>
        </CardContent>
      </Card>

      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-sm font-medium text-slate-600">
            {{ t('admin.systemOverview.platformHealth', 'Platform health') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div v-if="healthLoading" class="h-8 flex items-center">
            <Skeleton class="h-8 w-20" />
          </div>
          <span
            v-else
            class="inline-flex items-center rounded-full px-2.5 py-0.5 text-sm font-medium"
            :class="healthStatusClass(health.status)"
          >
            {{ healthStatusLabel(health.status) }}
          </span>
        </CardContent>
      </Card>

      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-sm font-medium text-slate-600">
            {{ t('admin.systemOverview.platformUsers', 'Platform users') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-slate-500 text-sm">{{ t('admin.systemOverview.comingSoon', 'Coming soon') }}</p>
        </CardContent>
      </Card>

      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-sm font-medium text-slate-600">
            {{ t('admin.systemOverview.auditActivity', 'System audit activity') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-slate-500 text-sm">{{ t('admin.systemOverview.comingSoon', 'Coming soon') }}</p>
        </CardContent>
      </Card>
    </div>

    <!-- Renters list (GET /rental/renters per RENTAL_API_FRONTEND_FLOWS_AUDIT.md) -->
    <Card class="mt-6">
      <CardHeader class="flex flex-row items-center justify-between space-y-0 pb-2">
        <CardTitle>{{ t('admin.systemOverview.rentersList', 'Renters') }}</CardTitle>
      </CardHeader>
      <CardContent>
        <div v-if="rentersError" class="text-sm text-red-600 py-4">
          {{ rentersError }}
        </div>
        <div v-else-if="rentersLoading" class="space-y-2 py-4">
          <Skeleton class="h-10 w-full" />
          <Skeleton class="h-10 w-full" />
          <Skeleton class="h-10 w-full" />
        </div>
        <Table v-else>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('admin.systemOverview.tableName', 'Name') }}</TableHead>
              <TableHead>{{ t('admin.systemOverview.tableEmail', 'Email') }}</TableHead>
              <TableHead>{{ t('admin.systemOverview.tableStatus', 'Status') }}</TableHead>
              <TableHead>{{ t('admin.systemOverview.tableVerification', 'Verification') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="renters.length === 0" :colspan="4">
              {{ t('admin.systemOverview.noRenters', 'No renters found') }}
            </TableEmpty>
            <TableRow v-for="renter in renters" :key="renter.id">
              <TableCell class="font-medium">{{ renterDisplayName(renter) }}</TableCell>
              <TableCell class="text-slate-600">{{ renter.email || '—' }}</TableCell>
              <TableCell>
                <span
                  class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium"
                  :class="
                    renter.status === 'active'
                      ? 'bg-primary-100 text-primary-700'
                      : 'bg-slate-100 text-slate-600'
                  "
                >
                  {{ renter.status }}
                </span>
              </TableCell>
              <TableCell class="text-slate-600">{{ renter.verification_status ?? '—' }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <!-- Quick links -->
    <Card class="mt-6">
      <CardHeader class="pb-2">
        <CardTitle class="text-base">{{ t('admin.systemOverview.quickLinks', 'Quick links') }}</CardTitle>
      </CardHeader>
      <CardContent class="flex flex-wrap gap-3">
        <button  class="bg-primary-700 text-white px-4 py-2 rounded-lg hover:bg-primary-700/90 shadow-sm active:scale-95"
          @click="router.push({ name: 'audit-trail' })">
          {{ t('admin.systemOverview.auditTrail', 'Audit trail') }}
        </Button>
        <button
          class="bg-primary-700 text-white px-4 py-2 rounded-lg hover:bg-primary-700/90 shadow-sm active:scale-95"
          @click="router.push({ name: 'import-history' })">
          {{ t('admin.systemOverview.importHistory', 'Import history') }}
        </Button>
        <button
          class="bg-primary-700 text-white px-4 py-2 rounded-lg hover:bg-primary-700/90 shadow-sm active:scale-95"
          @click="router.push({ name: 'bulk-import' })">
          {{ t('admin.systemOverview.bulkImport', 'Bulk import') }}
        </Button>
      </CardContent>
    </Card>
  </div>
</template>
