<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import { importApi, type ImportJob, type ImportJobStatus } from '@/services/importApi'
import { History, Upload } from 'lucide-vue-next'

const router = useRouter()
const jobs = ref<ImportJob[]>([])
const total = ref(0)
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    const res = await importApi.listImportJobs({ limit: 50 })
    jobs.value = res.jobs ?? []
    total.value = res.total ?? jobs.value.length
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load import history'
    jobs.value = []
  } finally {
    loading.value = false
  }
})

function formatDate(iso: string | undefined): string {
  if (!iso) return '—'
  try {
    const d = new Date(iso)
    return d.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
  } catch {
    return iso
  }
}

function getStatusBadgeClass(status: ImportJobStatus | string | undefined): string {
  const s = (status ?? '').toLowerCase()
  const map: Record<string, string> = {
    pending: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200',
    processing: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-200',
    completed: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-200',
    failed: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-200',
    cancelled: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300',
  }
  return map[s] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300'
}

function getProgress(job: ImportJob): number {
  const totalRows = job.total_rows ?? 0
  if (totalRows === 0) return 0
  const processed = job.processed_records ?? 0
  return Math.round((processed / totalRows) * 100)
}
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="$t('roles.importHistory')"
      description="Past bulk import jobs"
      :count="total"
      :breadcrumbs="[{ label: 'Import history' }]"
    >
      <template #actions>
        <button
          type="button"
          @click="router.push({ name: 'bulk-import' })"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary text-white text-sm font-medium hover:bg-primary-700"
        >
          <Upload class="w-4 h-4" />
          {{ $t('common.newImport') }}
        </button>
      </template>
    </PageHeader>

    <div v-if="loading" class="flex items-center justify-center min-h-[200px]">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary" />
    </div>
    <div v-else-if="error" class="p-4 bg-red-50 text-red-700 rounded-lg border border-red-100">
      {{ error }}
    </div>
    <div
      v-else-if="!jobs.length"
      class="flex flex-col items-center justify-center min-h-[320px] text-center"
    >
      <div class="w-14 h-14 rounded-full bg-zinc-100 flex items-center justify-center mb-4">
        <History class="w-7 h-7 text-zinc-400" />
      </div>
      <p class="text-zinc-900 font-medium mb-1">{{ $t('common.noImportJobs') }}</p>
      <p class="text-sm text-zinc-500 mb-4">{{ $t('common.startBulkImportHint') }}</p>
      <button
        type="button"
        @click="router.push({ name: 'bulk-import' })"
        class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary text-white text-sm font-medium hover:bg-zinc-900"
      >
        <Upload class="w-4 h-4" />
        {{ $t('common.goToBulkImport') }}
      </button>
    </div>
    <div
      v-else
      class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden"
    >
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-zinc-100 dark:divide-slate-700">
          <thead class="bg-zinc-50 dark:bg-slate-800/50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider">
                Date
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider">
                Type
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider">
                File
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider">
                Status
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider">
                Records
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider">
                Progress
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-zinc-100 dark:divide-slate-700">
            <tr
              v-for="job in jobs"
              :key="job.id"
              class="hover:bg-zinc-50 dark:hover:bg-slate-800/30 transition-colors"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground">
                {{ formatDate(job.created_at) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-200">
                  {{ job.type ?? '—' }}
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-foreground max-w-xs truncate" :title="job.file_name">
                {{ job.file_name ?? '—' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', getStatusBadgeClass(job.status)]"
                >
                  {{ job.status ?? '—' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-foreground">
                <span v-if="job.successful_records != null" class="text-green-600 dark:text-green-400">✓ {{ job.successful_records }}</span>
                <span v-if="job.failed_records != null && job.failed_records > 0" class="ml-2 text-red-600 dark:text-red-400">✗ {{ job.failed_records }}</span>
                <span v-if="job.successful_records == null && job.failed_records == null">{{ job.total_rows ?? 0 }} rows</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center gap-2">
                  <div class="w-16 h-1.5 bg-zinc-200 dark:bg-slate-700 rounded-full overflow-hidden">
                    <div
                      class="h-full rounded-full transition-all"
                      :class="job.status === 'completed' ? 'bg-green-600' : job.status === 'failed' ? 'bg-red-600' : 'bg-primary'"
                      :style="{ width: `${getProgress(job)}%` }"
                    />
                  </div>
                  <span class="text-xs text-muted-foreground">{{ getProgress(job) }}%</span>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
