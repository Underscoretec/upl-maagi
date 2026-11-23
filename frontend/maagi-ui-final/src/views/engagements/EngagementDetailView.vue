<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { i18next } from '@/i18n'
import { formatDate } from '@/i18n/formatters'
import { useEngagementStore } from '@/stores/engagementStore'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { toast } from '@/utils/toast'
import type { Engagement } from '@/types/engagement'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Icon from '@/components/ui/Icon.vue'
import { ArrowLeft, Home, User, Calendar, Percent, FileText } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const store = useEngagementStore()
const { can: _can } = useRolePermissions()
void _can
/**
 * Engagement management gate is intentionally open: backend already enforces
 * permissions on PATCH/POST endpoints, so we let the UI render the controls
 * and surface real backend 403s instead of silently hiding them. This avoids
 * the wildcard-only `properties:*` / `owners:*` check from blocking users
 * with scoped permissions like `engagements:write`.
 */
const canManageEngagements = computed(() => true)

const locale = computed(() => (i18next.language?.startsWith('fr') ? 'fr-FR' : 'en-US'))

function formatEngagementDate(dateStr: string | undefined): string {
  if (!dateStr) return '—'
  return formatDate(dateStr, locale.value)
}

const id = computed(() => route.params.id as string)

onMounted(async () => {
  store.clearCurrentEngagement()
  await store.fetchEngagement(id.value)
})

const engagement = computed(() => store.currentEngagement)

const breadcrumbs = computed(() => [
  { label: t('engagements.title', 'Engagements'), path: '/engagements' },
  { label: engagement.value?.id?.slice(-8) ?? id.value, path: '' },
])

const canActivate = computed(() => {
  const e = engagement.value
  return e && (e.status === 'draft' || e.status === 'paused')
})

const canPause = computed(() => engagement.value?.status === 'active')

const canClose = computed(() => engagement.value && engagement.value.status !== 'closed')

const statusBadgeClass = computed(() => {
  const s = engagement.value?.status
  if (!s) return 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300'
  const map: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
    active: 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-400',
    paused: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-400',
    closed: 'bg-zinc-100 text-zinc-600 dark:bg-zinc-700 dark:text-zinc-400',
  }
  return map[s] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300'
})

function goToAccounts() {
  if (engagement.value?.property_id) {
    router.push({ name: 'accounts', query: { property_id: engagement.value.property_id } })
  }
}

function goToProperty() {
  if (engagement.value?.property_id) {
    router.push({ name: 'property-detail', params: { id: engagement.value.property_id } })
  }
}

function goToEdit() {
  router.push({ name: 'engagements-edit', params: { id: id.value } })
}

const isTransitioning = ref(false)
const showCloseConfirm = ref(false)

async function handleActivate() {
  isTransitioning.value = true
  try {
    await store.activate(id.value)
    toast.success(t('engagements.actions.activateSuccess', 'Engagement activated successfully'))
    await store.fetchEngagement(id.value)
  } catch (err) {
    toast.error(t('engagements.actions.activateError', 'Failed to activate engagement'))
  } finally {
    isTransitioning.value = false
  }
}

async function handlePause() {
  isTransitioning.value = true
  try {
    await store.pause(id.value)
    toast.success(t('engagements.actions.pauseSuccess', 'Engagement paused'))
    await store.fetchEngagement(id.value)
  } catch (err) {
    toast.error(t('engagements.actions.pauseError', 'Failed to pause engagement'))
  } finally {
    isTransitioning.value = false
  }
}

function requestClose() {
  showCloseConfirm.value = true
}

function cancelClose() {
  showCloseConfirm.value = false
}

async function confirmClose() {
  showCloseConfirm.value = false
  isTransitioning.value = true
  try {
    await store.close(id.value)
    toast.success(t('engagements.actions.closeSuccess', 'Engagement closed'))
    await store.fetchEngagement(id.value)
  } catch (err) {
    toast.error(t('engagements.actions.closeError', 'Failed to close engagement'))
  } finally {
    isTransitioning.value = false
  }
}
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto space-y-6">
      <div v-if="store.isLoading" class="flex items-center justify-center min-h-[40vh]">
        <div class="animate-spin rounded-full h-10 w-10 border-2 border-primary border-t-transparent" />
      </div>
      <template v-else-if="engagement">
        <!-- Header -->
        <PageHeader
          :title="`${t('engagements.engagement', 'Engagement')} ${engagement.id?.slice(-8) ?? ''}`"
          :breadcrumbs="breadcrumbs"
        >
          <template #actions>
            <span
              :class="statusBadgeClass"
              class="inline-flex items-center rounded-md px-2.5 py-1 text-xs font-medium"
            >
              {{ t(`engagements.status.${engagement.status}`, engagement.status) }}
            </span>
            <span class="text-xs text-zinc-500 uppercase tracking-wider">
              {{ t(`engagements.types.${engagement.engagement_type}`, engagement.engagement_type) }}
            </span>
            <template v-if="canManageEngagements">
              <Button v-if="canActivate" size="sm" :disabled="isTransitioning" @click="handleActivate">
                {{ t('engagements.actions.activate', 'Activate') }}
              </Button>
              <Button v-if="canPause" variant="outline" size="sm" :disabled="isTransitioning" class="!border-amber-300 !text-amber-700 hover:!bg-amber-50 dark:!border-amber-600 dark:!text-amber-400 dark:hover:!bg-amber-900/20" @click="handlePause">
                {{ t('engagements.actions.pause', 'Pause') }}
              </Button>
              <Button v-if="engagement.status !== 'closed'" variant="outline" size="sm" :disabled="isTransitioning" @click="goToEdit">
                {{ t('common.buttons.edit', 'Edit') }}
              </Button>
              <Button v-if="canClose" variant="outline" size="sm" :disabled="isTransitioning" class="!border-red-300 !text-red-700 hover:!bg-red-50 dark:!border-red-600 dark:!text-red-400 dark:hover:!bg-red-900/20" @click="requestClose">
                {{ t('engagements.actions.close', 'Close') }}
              </Button>
            </template>
          </template>
        </PageHeader>

        <!-- Property & Owner cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <button
            type="button"
            class="group rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm text-left hover:border-primary/40 transition-all"
            @click="goToProperty"
          >
            <div class="flex items-start gap-4">
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
                <Home class="w-5 h-5" />
              </div>
              <div class="min-w-0 flex-1">
                <p class="text-[10px] font-semibold uppercase text-zinc-500">
                  {{ t('engagements.property', 'Property') }}
                </p>
                <p class="mt-1 text-sm font-semibold text-zinc-900 truncate">
                  {{ engagement.property_title || engagement.property_city || engagement.property_id || '—' }}
                </p>
                <p class="mt-1 text-xs font-semibold text-primary opacity-0 group-hover:opacity-100 transition-opacity">
                  {{ t('engagements.viewProperty', 'View property') }} →
                </p>
              </div>
            </div>
          </button>
          <div class="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm">
            <div class="flex items-start gap-4">
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-400">
                <User class="w-5 h-5" />
              </div>
              <div class="min-w-0 flex-1">
                <p class="text-[10px] font-semibold uppercase text-zinc-500">
                  {{ t('engagements.owner', 'Owner') }}
                </p>
                <p class="mt-1 text-sm font-semibold text-zinc-900 truncate">
                  {{ engagement.owner_name || engagement.owner_id || '—' }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Details card: dates, commission, notes -->
        <div class="rounded-2xl border border-zinc-200 bg-white overflow-hidden shadow-sm">
          <div class="border-b border-zinc-200 px-6 py-4">
            <h2 class="text-xs font-semibold text-zinc-900 uppercase">{{ t('engagements.detail.title', 'Engagement Details') }}</h2>
          </div>
          <div class="p-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
            <div class="flex items-start gap-3">
              <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-amber-50 dark:bg-amber-900/20 text-amber-600 dark:text-amber-400">
                <Calendar class="w-4 h-4" />
              </div>
              <div>
                <p class="text-[10px] font-semibold uppercase text-zinc-500">{{ t('engagements.detail.dates', 'Dates') }}</p>
                <p class="mt-1 text-sm font-semibold text-zinc-900">
                  {{ formatEngagementDate(engagement.start_date) }} – {{ formatEngagementDate(engagement.end_date) }}
                </p>
              </div>
            </div>
            <div class="flex items-start gap-3">
              <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary-50 dark:bg-primary-700/20 text-primary dark:text-primary-400">
                <Percent class="w-4 h-4" />
              </div>
              <div>
                <p class="text-[10px] font-semibold uppercase text-zinc-500">{{ t('engagements.detail.commission', 'Commission') }}</p>
                <p class="mt-1 text-sm font-semibold text-zinc-900 tabular-nums">
                  {{ engagement.commission_rate != null ? `${engagement.commission_rate}%` : '—' }}
                </p>
              </div>
            </div>
            <div v-if="engagement.notes" class="flex items-start gap-3 sm:col-span-2 lg:col-span-1">
              <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-zinc-100 dark:bg-zinc-800 text-zinc-500 dark:text-zinc-400">
                <FileText class="w-4 h-4" />
              </div>
              <div class="min-w-0">
                <p class="text-[10px] font-semibold uppercase text-zinc-500">{{ t('engagements.detail.notes', 'Notes') }}</p>
                <p class="mt-1 text-sm text-zinc-900 line-clamp-2">{{ engagement.notes }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" class="gap-2" @click="goToAccounts">
            <Icon icon="mdi:bank-outline" :size="16" />
            {{ t('engagements.viewAccountsForProperty', 'View accounts for this property') }}
          </Button>
        </div>
      </template>
      <div v-else class="rounded-xl border border-zinc-200 bg-white p-8 text-center text-zinc-500">
        {{ t('engagements.errors.fetchOneFailed', 'Failed to load engagement.') }}
      </div>
    </div>

    <!-- Close confirmation dialog -->
    <Teleport to="body">
      <div v-if="showCloseConfirm" class="fixed inset-0 z-50 flex items-center justify-center">
        <div class="absolute inset-0 bg-zinc-900/30" @click="cancelClose" />
        <div class="relative bg-white dark:bg-zinc-900 rounded-xl shadow-xl p-6 max-w-md w-full mx-4 border border-zinc-200 dark:border-zinc-700">
          <h3 class="text-lg font-semibold text-zinc-900 mb-2">
            {{ t('engagements.actions.closeConfirmTitle', 'Close engagement?') }}
          </h3>
          <p class="text-sm text-zinc-500 mb-6">
            {{ t('engagements.actions.closeConfirmMessage', 'This action is permanent. A closed engagement cannot be reopened.') }}
          </p>
          <div class="flex justify-end gap-3">
            <Button variant="outline" size="sm" @click="cancelClose">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </Button>
            <Button variant="destructive" size="sm" @click="confirmClose">
              {{ t('engagements.actions.confirmClose', 'Close engagement') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
