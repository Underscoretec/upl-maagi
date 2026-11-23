<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import { listOrganizations } from '@/services/tenantApi'
import type { OrganizationListItem } from '@/services/tenantApi'

const { t } = useTranslation()
const router = useRouter()
const organizations = ref<OrganizationListItem[]>([])
const total = ref(0)
const page = ref(1)
const limit = ref(20)
const loading = ref(true)
const error = ref<string | null>(null)

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit.value)))

async function load() {
  loading.value = true
  error.value = null
  try {
    const res = await listOrganizations({ page: page.value, limit: limit.value })
    organizations.value = res.organizations
    total.value = res.total
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load organizations'
    organizations.value = []
  } finally {
    loading.value = false
  }
}

onMounted(load)

function setPage(p: number) {
  if (p < 1 || p > totalPages.value) return
  page.value = p
  load()
}

function goToDetail(org: OrganizationListItem) {
  router.push({ name: 'organizations-detail', params: { id: org.id } })
}

function goToCreate() {
  router.push({ name: 'organizations-create' })
}

const breadcrumbItems = computed(() => [
  { label: t('admin.organizations.navLabel', 'Organizations'), path: '' },
])
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('admin.organizations.title', 'Organizations')"
      :description="t('admin.organizations.description', 'Manage platform organizations (agencies).')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button variant="default" size="sm" @click="goToCreate">
          {{ t('admin.organizations.create', 'Add organization') }}
        </Button>
      </template>
    </PageHeader>

    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 dark:bg-red-950/30 dark:border-red-800 p-4 text-sm text-red-800 dark:text-red-200">
      {{ error }}
    </div>

    <div v-else-if="loading" class="py-12 text-center text-muted-foreground">
      {{ t('common.loading', 'Loading...') }}
    </div>

    <div v-else class="rounded-lg border border-border bg-card overflow-hidden">
      <table class="w-full">
        <thead class="bg-muted/50 border-b border-border">
          <tr>
            <th class="text-left py-3 px-4 font-medium text-foreground">{{ t('admin.organizations.name', 'Name') }}</th>
            <th class="text-left py-3 px-4 font-medium text-foreground">{{ t('admin.organizations.slug', 'Slug') }}</th>
            <th class="text-left py-3 px-4 font-medium text-foreground">{{ t('admin.organizations.status', 'Status') }}</th>
            <th class="text-left py-3 px-4 font-medium text-foreground">{{ t('admin.organizations.domain', 'Domain') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="org in organizations"
            :key="org.id"
            class="hover:bg-muted/30 cursor-pointer"
            @click="goToDetail(org)"
          >
            <td class="py-3 px-4 font-medium text-foreground">{{ org.name }}</td>
            <td class="py-3 px-4 text-sm font-mono text-muted-foreground">{{ org.slug ?? '—' }}</td>
            <td class="py-3 px-4">
              <span
                :class="org.status === 'active' ? 'bg-primary-100 text-primary-700 dark:bg-primary-700/40 dark:text-primary-300' : 'bg-muted text-muted-foreground'"
                class="inline-flex px-2 py-0.5 rounded text-xs font-medium"
              >
                {{ org.status ?? '—' }}
              </span>
            </td>
            <td class="py-3 px-4 text-sm text-muted-foreground">{{ org.domain || '—' }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="organizations.length === 0" class="py-12 text-center text-muted-foreground">
        {{ t('admin.organizations.empty', 'No organizations found.') }}
      </div>
      <div v-if="totalPages > 1" class="flex items-center justify-between border-t border-border px-4 py-3">
        <p class="text-sm text-muted-foreground">
          {{ t('admin.organizations.pageSummary', 'Page') }} {{ page }} {{ t('common.of', 'of') }} {{ totalPages }} · {{ total }} {{ t('admin.organizations.items', 'items') }}
        </p>
        <div class="flex gap-2">
          <Button variant="outline" size="sm" :disabled="page <= 1" @click="setPage(page - 1)">
            {{ t('common.buttons.previous', 'Previous') }}
          </Button>
          <Button variant="outline" size="sm" :disabled="page >= totalPages" @click="setPage(page + 1)">
            {{ t('common.buttons.next', 'Next') }}
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
