<script setup lang="ts">
/**
 * Renter maintenance history: lists only the current renter's requests.
 * TEMPORARY: Uses client-side filtering by requestor_id / reported_by because the backend
 * does not yet accept requestor_id on GET /maintenance/requests. When the backend adds
 * requestor_id query support, pass requestor_id: authStore.user?.id in listRequests() and
 * remove the client-side filter below for better performance and correct pagination.
 */
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useAuthStore } from '@/stores/auth'
import { maintenanceApi, type MaintenanceRequest } from '@/services/maintenanceApi'
import { Wrench, Plus, Calendar, AlertCircle } from 'lucide-vue-next'

const { t } = useTranslation()
const router = useRouter()
const authStore = useAuthStore()

const requests = ref<MaintenanceRequest[]>([])
const totalFromApi = ref(0)
const isLoading = ref(true)
const currentPage = ref(1)
const pageSize = ref(20)
const currentUserId = computed(() => authStore.user?.id ?? '')

const breadcrumbItems = computed(() => [
  { label: t('renters.dashboard.title', 'Home'), path: '/renter-dashboard' },
  { label: t('renters.maintenance.history', 'Maintenance history') },
])

async function loadRequests() {
  isLoading.value = true
  try {
    const res = await maintenanceApi.listRequests({
      page: currentPage.value,
      page_size: pageSize.value,
    })
    const all = res.requests || []
    totalFromApi.value = res.total ?? all.length
    // TEMPORARY: client-side filter until backend supports requestor_id query param.
    const myId = currentUserId.value
    requests.value = myId
      ? all.filter(
          (r) =>
            (r.requestor_id && r.requestor_id === myId) ||
            (r.reported_by && r.reported_by === myId),
        )
      : []
  } catch (e) {
    console.error('Failed to load maintenance requests:', e)
    requests.value = []
  } finally {
    isLoading.value = false
  }
}

const formatDate = (dateStr: string | undefined) => {
  if (!dateStr) return '—'
  return new Date(dateStr).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

const statusClass = (status: string) => {
  const map: Record<string, string> = {
    pending: 'bg-muted text-muted-foreground',
    approved: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    rejected: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-300',
    assigned: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    in_progress: 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-300',
    completed: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-zinc-100 text-zinc-600 dark:bg-zinc-700 dark:text-zinc-400',
  }
  return map[status] ?? 'bg-muted text-muted-foreground'
}

function openDetail(id: string) {
  router.push({ name: 'maintenance-request-detail', params: { id } })
}

onMounted(() => {
  loadRequests()
})
</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Page header: normal design -->
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">{{ t('renters.maintenance.history', 'Maintenance history') }}</h1>
          <p class="text-sm text-zinc-500 mt-1">{{ t('renters.maintenance.historyDescription', 'Your maintenance requests and their status') }}</p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-2xl border border-zinc-200 bg-white text-sm font-medium text-zinc-700 hover:bg-zinc-50 transition-colors"
          @click="router.push({ name: 'renter-maintenance-request-create' })"
        >
          <Plus class="w-4 h-4" />
          {{ t('renters.maintenance.newRequest', 'New request') }}
        </button>
      </div>

      <div v-if="isLoading" class="flex justify-center py-16">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-slate-200 border-t-primary-500" />
      </div>

      <div v-else-if="requests.length === 0" class="bg-primary-50/30 rounded-3xl p-8 border border-primary-100">
        <div class="text-center py-12 rounded-2xl bg-white/60 border border-primary-100">
          <Wrench class="w-16 h-16 text-slate-400 mx-auto mb-4" />
          <p class="text-sm font-bold text-slate-600 mb-6">{{ t('renters.maintenance.noRequests', 'You have not submitted any maintenance requests.') }}</p>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-6 py-3 rounded-2xl font-bold text-sm text-white transition-colors"
            style="background-color: var(--color-primary);"
            @click="router.push({ name: 'renter-maintenance-request-create' })"
          >
            <Plus class="w-4 h-4" />
            {{ t('renters.maintenance.newRequest', 'New request') }}
          </button>
        </div>
      </div>

      <div v-else class="bg-primary-50/30 rounded-3xl p-8 border border-primary-100">
        <div class="flex items-center gap-3 mb-6 px-2">
          <div class="w-px h-5 bg-slate-200 rounded-full" aria-hidden="true" />
          <h2 class="text-xl font-extrabold tracking-tight text-foreground">{{ t('renters.maintenance.history', 'Maintenance history') }}</h2>
        </div>
        <div class="space-y-6">
          <button
            v-for="req in requests"
            :key="req.id"
            type="button"
            class="w-full flex items-center justify-between p-5 bg-white rounded-2xl border border-primary-100 hover:bg-white/80 transition-colors text-left"
            @click="openDetail(req.id)"
          >
            <div class="flex items-center gap-4 min-w-0">
              <div
                class="w-12 h-12 rounded-xl flex items-center justify-center shrink-0"
                :class="req.priority === 'emergency' ? 'bg-rose-100 text-rose-600' : req.priority === 'high' ? 'bg-amber-100 text-amber-600' : 'bg-primary-100 text-primary'"
              >
                <Wrench class="w-6 h-6" />
              </div>
              <div class="min-w-0">
                <p class="font-extrabold text-slate-700 truncate">{{ req.title }}</p>
                <p class="text-[10px] font-bold text-slate-500 uppercase mt-0.5">{{ formatDate(req.requested_at || req.requested_date || req.created_at) }} · {{ req.status }}</p>
              </div>
            </div>
            <span
              :class="['px-2.5 py-1 rounded-full text-[10px] font-bold uppercase shrink-0', statusClass(req.status)]"
            >
              {{ req.status }}
            </span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
