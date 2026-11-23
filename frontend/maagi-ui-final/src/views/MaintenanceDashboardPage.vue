<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  AlertTriangle,
  CheckCircle2,
  Clock3,
  RefreshCw,
  Wrench,
} from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import { maintenanceApi, type MaintenanceRequest } from '@/services/maintenanceApi'

const { t } = useTranslation()
const router = useRouter()

const isLoading = ref(false)
const requests = ref<MaintenanceRequest[]>([])
const error = ref('')

async function refresh() {
  isLoading.value = true
  error.value = ''
  try {
    const res = await maintenanceApi.listRequests({ page: 1, page_size: 200 })
    requests.value = Array.isArray(res.requests) ? res.requests : []
  } catch (e) {
    error.value =
      e instanceof Error
        ? e.message
        : t('maintenance.dashboard.loadError', 'Failed to load maintenance dashboard')
    requests.value = []
  } finally {
    isLoading.value = false
  }
}

const breadcrumbItems = computed(() => [
  { label: t('maintenance.title', 'Maintenance'), path: '/maintenance/dashboard' },
  { label: t('maintenance.dashboard.title', 'Dashboard') },
])

const openRequests = computed(() =>
  requests.value.filter((r) => !['completed', 'cancelled', 'rejected'].includes(r.status)).length,
)
const inProgressRequests = computed(() =>
  requests.value.filter((r) => ['assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up'].includes(r.status))
    .length,
)
const completedRequests = computed(
  () => requests.value.filter((r) => r.status === 'completed').length,
)
const emergencyRequests = computed(
  () => requests.value.filter((r) => r.priority === 'emergency').length,
)
const overdueRequests = computed(
  () =>
    requests.value.filter(
      (r) => Boolean(r.is_overdue) || (r.status === 'in_progress' && Boolean(r.requested_date)),
    ).length,
)

const categoryDistribution = computed(() => {
  const bucket: Record<string, number> = {}
  requests.value.forEach((request) => {
    const key = request.category || 'general'
    bucket[key] = (bucket[key] || 0) + 1
  })
  return Object.entries(bucket)
    .map(([category, count]) => ({ category, count }))
    .sort((a, b) => b.count - a.count)
    .slice(0, 6)
})

const recentActivity = computed(() =>
  [...requests.value]
    .sort((a, b) => new Date(b.updated_at || b.created_at).getTime() - new Date(a.updated_at || a.created_at).getTime())
    .slice(0, 6),
)



onMounted(refresh)
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <PageHeader
        :title="t('maintenance.dashboard.title', 'Maintenance Dashboard')"
        :description="t('maintenance.dashboard.subtitle', 'Monitor request health, urgency, and execution.')"
        :breadcrumbs="breadcrumbItems"
      />
      <header
        class="bg-gradient-to-br from-slate-950 via-slate-900 to-zinc-900 rounded-[2rem] p-8 text-white shadow-2xl relative overflow-hidden ring-1 ring-white/10"
      >
        <div class="absolute -top-24 -right-24 w-64 h-64 bg-primary-500 rounded-full mix-blend-screen filter blur-[100px] opacity-20"></div>

        <div class="flex flex-wrap items-start justify-between gap-4 mb-8 relative z-10">
          <div>
            <h1 class="text-2xl font-bold tracking-tight text-white">
              {{ t('maintenance.dashboard.title', 'Maintenance Dashboard') }}
            </h1>
            <p class="text-sm text-slate-400 mt-1">
              {{ t('maintenance.dashboard.subtitle', 'Monitor request health, urgency, and execution.') }}
            </p>
          </div>
          <button
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-white text-slate-900 text-xs font-semibold hover:bg-white/90 transition-colors"
            @click="router.push({ name: 'maintenance-request-create' })"
          >
            <Wrench class="w-3.5 h-3.5" />
            {{ t('maintenance.list.create', 'Create request') }}
          </button>
        </div>

        <div class="grid grid-cols-2 md:grid-cols-5 gap-6 relative z-10">
          <div class="space-y-1">
            <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">
              {{ t('maintenance.dashboard.kpis.open', 'Open') }}
            </p>
            <h3 class="text-3xl font-bold tracking-tighter text-white">{{ openRequests }}</h3>
          </div>
          <div class="space-y-1">
            <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">
              {{ t('maintenance.dashboard.kpis.inProgress', 'In Progress') }}
            </p>
            <h3 class="text-3xl font-bold tracking-tighter text-white">{{ inProgressRequests }}</h3>
          </div>
          <div class="space-y-1">
            <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">
              {{ t('maintenance.dashboard.kpis.completed', 'Completed') }}
            </p>
            <h3 class="text-3xl font-bold tracking-tighter text-white">{{ completedRequests }}</h3>
          </div>
          <div class="space-y-1">
            <p class="text-[10px] font-medium text-yellow-500/80 uppercase tracking-widest">
              {{ t('maintenance.dashboard.kpis.emergency', 'Emergency') }}
            </p>
            <h3 class="text-3xl font-bold tracking-tight text-yellow-500">{{ emergencyRequests }}</h3>
          </div>
          <div class="space-y-1">
            <p class="text-[10px] font-medium text-red-400/80 uppercase tracking-widest">
              {{ t('maintenance.dashboard.kpis.overdue', 'Overdue') }}
            </p>
            <h3 class="text-3xl font-bold tracking-tight text-red-400">{{ overdueRequests }}</h3>
          </div>
        </div>
      </header>

      <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 p-4 text-red-700 text-sm">
        {{ error }}
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <section>
          <div class="flex items-center gap-3 mb-5 px-1">
            <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
            <h2 class="text-xl font-extrabold tracking-tight">
              {{ t('maintenance.dashboard.quickActions.title', 'Quick actions') }}
            </h2>
          </div>
          <div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-card p-6 shadow-sm">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <button class="text-left rounded-xl border p-3 hover:bg-muted/50" @click="router.push({ name: 'maintenance-requests' })">
                <p class="font-semibold text-sm">{{ t('maintenance.dashboard.quickActions.allRequests', 'All requests') }}</p>
                <p class="text-xs text-muted-foreground">
                  {{ t('maintenance.dashboard.quickActions.allRequestsHint', 'Review and process requests') }}
                </p>
              </button>
              <button class="text-left rounded-xl border p-3 hover:bg-muted/50" @click="router.push({ name: 'maintenance-requests', query: { status: 'submitted' } })">
                <p class="font-semibold text-sm">{{ t('maintenance.dashboard.quickActions.pendingApprovals', 'Pending approvals') }}</p>
                <p class="text-xs text-muted-foreground">
                  {{ t('maintenance.dashboard.quickActions.pendingApprovalsHint', 'New requests requiring review') }}
                </p>
              </button>
              <button class="text-left rounded-xl border p-3 hover:bg-muted/50" @click="router.push({ name: 'maintenance-requests', query: { priority: 'emergency' } })">
                <p class="font-semibold text-sm">{{ t('maintenance.dashboard.quickActions.emergencyQueue', 'Emergency queue') }}</p>
                <p class="text-xs text-muted-foreground">
                  {{ t('maintenance.dashboard.quickActions.emergencyQueueHint', 'Prioritize urgent interventions') }}
                </p>
              </button>
              <button class="text-left rounded-xl border p-3 hover:bg-muted/50" @click="router.push({ name: 'maintenance-contractors' })">
                <p class="font-semibold text-sm">{{ t('maintenance.dashboard.quickActions.contractors', 'Contractors') }}</p>
                <p class="text-xs text-muted-foreground">
                  {{ t('maintenance.dashboard.quickActions.contractorsHint', 'Manage vendors and assignments') }}
                </p>
              </button>
            </div>
          </div>
        </section>

        <section>
          <div class="flex items-center gap-3 mb-5 px-1">
            <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
            <h2 class="text-xl font-extrabold tracking-tight">
              {{ t('maintenance.dashboard.topCategories.title', 'Top categories') }}
            </h2>
          </div>
          <div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-card p-6 shadow-sm">
            <div class="flex items-center justify-between mb-4">
              <p class="text-[10px] font-bold uppercase tracking-[0.2em] text-slate-400">
                {{ t('maintenance.dashboard.topCategories.distribution', 'Distribution') }}
              </p>
              <AlertTriangle class="w-5 h-5 text-slate-500" />
            </div>
            <div v-if="categoryDistribution.length" class="space-y-3">
              <div v-for="item in categoryDistribution" :key="item.category" class="flex items-center justify-between">
                <p class="text-sm capitalize text-foreground">{{ item.category.replace('_', ' ') }}</p>
                <span class="text-xs font-semibold rounded-full bg-slate-100 px-2 py-1">{{ item.count }}</span>
              </div>
            </div>
            <p v-else class="text-sm text-muted-foreground">
              {{ t('maintenance.dashboard.topCategories.empty', 'No category data available.') }}
            </p>
          </div>
        </section>
      </div>

      <section>
        <div class="flex items-center gap-3 mb-5 px-1">
          <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
          <h2 class="text-xl font-extrabold tracking-tight">
            {{ t('maintenance.dashboard.recentActivity.title', 'Recent activity') }}
          </h2>
        </div>
        <div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-card p-6 shadow-sm">
          <div class="flex items-center justify-between mb-4">
            <p class="text-[10px] font-bold uppercase tracking-[0.2em] text-slate-400">
              {{ t('maintenance.dashboard.recentActivity.latestUpdates', 'Latest updates') }}
            </p>
            <Clock3 class="w-5 h-5 text-slate-500" />
          </div>
          <div v-if="recentActivity.length" class="space-y-3">
            <button
              v-for="entry in recentActivity"
              :key="entry.id"
              class="w-full text-left rounded-xl border border-slate-100 p-3 hover:bg-muted/50"
              @click="router.push({ name: 'maintenance-request-detail', params: { id: entry.id } })"
            >
              <div class="flex items-start justify-between gap-3">
                <div>
                  <p class="font-semibold text-sm">{{ entry.title }}</p>
                  <p class="text-xs text-muted-foreground mt-0.5">
                    {{ entry.status }} · {{ entry.priority }}
                  </p>
                </div>
                <CheckCircle2 class="w-4 h-4 text-slate-400 mt-0.5" />
              </div>
            </button>
          </div>
          <p v-else class="text-sm text-muted-foreground">
            {{ t('maintenance.dashboard.recentActivity.empty', 'No recent activity yet.') }}
          </p>
        </div>
      </section>
    </div>
  </div>
</template>
