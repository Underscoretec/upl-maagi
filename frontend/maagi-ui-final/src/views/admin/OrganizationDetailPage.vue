<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Icon from '@/components/ui/Icon.vue'
import { getOrganization, deleteOrganization, type OrganizationDetail } from '@/services/tenantApi'
import { useToast } from '@/composables/useToast'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const id = computed(() => route.params.id as string)
const organization = ref<OrganizationDetail | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)
const showActions = ref(false)
const isDeleting = ref(false)
const showDeleteModal = ref(false)
const deleteReason = ref('')

onMounted(async () => {
  try {
    organization.value = await getOrganization(id.value)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load organization'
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

function goEdit() {
  router.push({ name: 'organizations-edit', params: { id: id.value } })
}

function goBack() {
  router.push({ name: 'organizations-list' })
}

async function confirmDelete() {
  if (!deleteReason.value.trim()) {
    toast.error({ key: 'admin.organizations.deleteReason', fallback: 'Please provide a reason.' })
    return
  }
  isDeleting.value = true
  try {
    await deleteOrganization(id.value, deleteReason.value.trim())
    toast.success({ key: 'toasts.organizationDeleted', fallback: 'Organization deleted' })
    router.push({ name: 'organizations-list' })
  } catch (e) {
    toast.error({ key: 'toasts.organizationDeleteFailed', fallback: (e as Error)?.message ?? 'Failed to delete' })
  } finally {
    isDeleting.value = false
    showDeleteModal.value = false
    deleteReason.value = ''
  }
}

const breadcrumbItems = computed(() => [
  { label: t('admin.organizations.navLabel', 'Organizations'), to: { name: 'organizations-list' } },
  { label: organization.value?.name ?? id.value, path: '' },
])
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="organization?.name ?? id"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <template v-if="organization">
          <Button variant="outline" size="sm" @click="goEdit">
            {{ t('admin.organizations.edit', 'Edit organization') }}
          </Button>
          <Button variant="outline" size="sm" class="text-red-600 hover:bg-red-50 dark:text-red-400" @click="showDeleteModal = true">
            {{ t('admin.organizations.delete', 'Delete organization') }}
          </Button>
        </template>
      </template>
    </PageHeader>

    <div v-if="loading" class="py-12 text-center text-muted-foreground">
      {{ t('common.loading', 'Loading...') }}
    </div>
    <div v-else-if="error" class="rounded-lg border border-red-200 bg-red-50 dark:bg-red-950/30 p-4 text-sm text-red-800 dark:text-red-200">
      {{ error }}
    </div>

    <template v-else-if="organization">
      <div class="rounded-lg border border-border bg-card overflow-hidden">
        <div class="p-6 border-b border-border">
          <p v-if="organization.slug" class="text-sm font-mono text-muted-foreground mt-1">{{ organization.slug }}</p>
          <div class="flex flex-wrap gap-2 mt-3">
            <span
              :class="organization.status === 'active' ? 'bg-primary-100 text-primary-700 dark:bg-primary-700/40 dark:text-primary-300' : 'bg-muted text-muted-foreground'"
              class="inline-flex px-2 py-0.5 rounded text-xs font-medium"
            >
              {{ organization.status ?? '—' }}
            </span>
            <span v-if="organization.agency_type" class="inline-flex px-2 py-0.5 rounded text-xs font-medium bg-muted text-muted-foreground">
              {{ organization.agency_type }}
            </span>
          </div>
        </div>
        <dl class="grid grid-cols-1 sm:grid-cols-2 gap-4 p-6">
          <div>
            <dt class="text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('admin.organizations.domain', 'Domain') }}</dt>
            <dd class="mt-1 text-sm text-foreground">{{ organization.domain || '—' }}</dd>
          </div>
          <div>
            <dt class="text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('admin.organizations.plan', 'Plan') }}</dt>
            <dd class="mt-1 text-sm text-foreground">{{ organization.subscription?.plan_name || organization.subscription?.status || '—' }}</dd>
          </div>
          <div>
            <dt class="text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('admin.organizations.createdAt', 'Created') }}</dt>
            <dd class="mt-1 text-sm text-foreground">{{ formatDate(organization.created_at) }}</dd>
          </div>
          <div>
            <dt class="text-xs font-semibold text-muted-foreground uppercase tracking-wider">{{ t('admin.organizations.updatedAt', 'Updated') }}</dt>
            <dd class="mt-1 text-sm text-foreground">{{ formatDate(organization.updated_at) }}</dd>
          </div>
        </dl>
      </div>
    </template>

    <!-- Delete confirmation modal -->
    <Teleport to="body">
      <div
        v-show="showDeleteModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
        @click.self="showDeleteModal = false"
      >
        <div class="bg-card border border-border rounded-xl shadow-xl max-w-md w-full p-6">
          <h3 class="text-lg font-semibold text-foreground mb-2">{{ t('admin.organizations.delete', 'Delete organization') }}</h3>
          <p class="text-sm text-muted-foreground mb-4">{{ t('admin.organizations.deleteConfirm', 'Are you sure you want to delete this organization? This action cannot be undone.') }}</p>
          <label class="block text-sm font-medium text-foreground mb-1">{{ t('admin.organizations.deleteReason', 'Reason (required)') }}</label>
          <textarea
            v-model="deleteReason"
            rows="2"
            class="w-full px-3 py-2 border border-border rounded-lg text-sm bg-background text-foreground mb-4"
            :placeholder="t('admin.organizations.deleteReason', 'Reason (required)')"
          />
          <div class="flex justify-end gap-2">
            <Button variant="outline" size="sm" :disabled="isDeleting" @click="showDeleteModal = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </Button>
            <Button variant="destructive" size="sm" :disabled="isDeleting || !deleteReason.trim()" @click="confirmDelete">
              {{ isDeleting ? t('common.loading', 'Loading...') : t('admin.organizations.delete', 'Delete organization') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>
    </div>
  </div>
</template>
