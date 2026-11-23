<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { notificationApi, type NotificationItem } from '@/services/notificationApi'
import PageHeader from '@/components/ui/PageHeader.vue'
import { Bell, Check, CheckCheck } from 'lucide-vue-next'

const { t } = useTranslation()

type FilterKey = 'all' | 'unread' | 'read'
const filterTabs = computed((): { value: FilterKey; label: string }[] => [
  { value: 'all', label: t('common.notifications.all', 'All') },
  { value: 'unread', label: t('common.notifications.unread', 'Unread') },
  { value: 'read', label: t('common.notifications.read', 'Read') },
])

const notifications = ref<NotificationItem[]>([])
const unreadCount = ref(0)
const loading = ref(true)
const error = ref('')
const activeFilter = ref<FilterKey>('all')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await notificationApi.getNotifications({ limit: 50 })
    notifications.value = res.notifications ?? []
    unreadCount.value = res.unread_count ?? 0
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('common.notifications.loadFailed', 'Failed to load notifications')
    notifications.value = []
  } finally {
    loading.value = false
  }
}

async function markOneRead(id: string) {
  try {
    await notificationApi.markAsRead(id)
    await load()
  } catch {
    // ignore
  }
}

async function markAllRead() {
  try {
    await notificationApi.markAllAsRead()
    await load()
  } catch {
    // ignore
  }
}

const filteredNotifications = computed(() => {
  const list = notifications.value
  if (activeFilter.value === 'unread') return list.filter((n) => !n.read_at)
  if (activeFilter.value === 'read') return list.filter((n) => n.read_at)
  return list
})

const unreadInList = computed(() => notifications.value.filter((n) => !n.read_at).length)
const readInList = computed(() => notifications.value.filter((n) => n.read_at).length)

function formatDate(dateString: string): string {
  if (!dateString) return '—'
  const d = new Date(dateString)
  if (Number.isNaN(d.getTime())) return dateString
  const now = new Date()
  const diffMs = now.getTime() - d.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)
  if (diffMins < 1) return t('common.notifications.justNow', 'Just now')
  if (diffMins < 60) return t('common.notifications.minutesAgo', '{{count}}m ago', { count: diffMins })
  if (diffHours < 24) return t('common.notifications.hoursAgo', '{{count}}h ago', { count: diffHours })
  if (diffDays < 7) return t('common.notifications.daysAgo', '{{count}}d ago', { count: diffDays })
  return d.toLocaleDateString(undefined, { dateStyle: 'medium' })
}

onMounted(() => load())
</script>

<template>
  <div class="">
    <div class="max-w-[1920px] mx-auto">
      <PageHeader
        :title="t('common.notifications.title', 'Notifications')"
        :description="unreadCount ? t('common.notifications.unreadCount', '{{count}} unread', { count: unreadCount }) : t('common.notifications.allCaughtUp', 'All caught up')"
        :breadcrumbs="[{ label: t('common.notifications.title', 'Notifications') }]"
      >
        <template #actions>
          <button
            v-if="unreadCount > 0"
            type="button"
            @click="markAllRead"
            class="inline-flex items-center gap-2 h-10 px-4 rounded-md border border-zinc-200 bg-white text-sm font-medium text-zinc-600 hover:bg-zinc-50 focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-1"
          >
            <CheckCheck class="h-4 w-4 text-primary stroke-[1.5]" />
            {{ t('common.notifications.markAllRead', 'Mark all as read') }}
          </button>
        </template>
      </PageHeader>

      <div class="grid grid-cols-12 gap-6">
        <!-- Filter tabs + list card -->
        <div class="col-span-12 bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden">
          <!-- Tabs -->
          <div class="flex border-b border-zinc-100 px-6">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              type="button"
              @click="activeFilter = tab.value"
              :class="[
                'px-4 py-3 text-sm font-medium border-b-2 -mb-px transition-colors',
                activeFilter === tab.value
                  ? 'border-primary text-primary'
                  : 'border-transparent text-zinc-500 hover:text-zinc-900 hover:border-zinc-200',
              ]"
            >
              {{ tab.label }}
              <span
                v-if="tab.value === 'all' && notifications.length"
                class="ml-1.5 text-xs text-zinc-500 font-normal"
              >
                ({{ notifications.length }})
              </span>
              <span
                v-if="tab.value === 'unread' && unreadInList > 0"
                class="ml-1.5 text-xs text-zinc-500 font-normal"
              >
                ({{ unreadInList }})
              </span>
              <span
                v-if="tab.value === 'read' && readInList > 0"
                class="ml-1.5 text-xs text-zinc-500 font-normal"
              >
                ({{ readInList }})
              </span>
            </button>
          </div>

          <!-- Content -->
          <div class="p-6">
            <div v-if="loading" class="space-y-3">
              <div
                v-for="i in 5"
                :key="i"
                class="animate-pulse flex items-start gap-3 py-3"
              >
                <div class="h-10 w-10 rounded-full bg-zinc-200 shrink-0"></div>
                <div class="flex-1 min-w-0">
                  <div class="h-4 w-48 bg-zinc-200 rounded mb-2"></div>
                  <div class="h-3 w-full max-w-sm bg-zinc-200 rounded"></div>
                  <div class="h-3 w-24 bg-zinc-200 rounded mt-2"></div>
                </div>
              </div>
            </div>

            <div
              v-else-if="error"
              class="py-8 px-4 rounded-lg bg-red-50 border border-red-100 text-red-700 text-sm"
            >
              {{ error }}
            </div>

            <div
              v-else-if="!filteredNotifications.length"
              class="flex flex-col items-center justify-center py-12 text-zinc-500"
            >
              <Bell class="w-12 h-12 opacity-50 mb-3" />
              <p class="text-sm font-medium text-zinc-600">
                {{ activeFilter === 'unread' ? t('common.notifications.emptyUnread', 'No unread notifications') : activeFilter === 'read' ? t('common.notifications.emptyRead', 'No read notifications') : t('common.notifications.empty', 'No notifications yet') }}
              </p>
            </div>

            <ul v-else class="divide-y divide-zinc-100">
              <li
                v-for="n in filteredNotifications"
                :key="n.id"
                :class="[
                  'flex items-start gap-3 py-4 first:pt-0 last:pb-0',
                  !n.read_at ? 'bg-[#F0F9FF]/50 -mx-2 px-4 rounded-lg' : '',
                ]"
              >
                <div class="flex-1 min-w-0">
                  <p class="font-medium text-zinc-900">{{ n.title }}</p>
                  <p class="text-sm text-zinc-600 mt-0.5">{{ n.message }}</p>
                  <p class="text-xs text-zinc-400 mt-1">{{ formatDate(n.created_at) }}</p>
                </div>
                <button
                  v-if="!n.read_at"
                  type="button"
                  @click="markOneRead(n.id)"
                  class="shrink-0 p-2 rounded-lg text-primary hover:bg-primary-50 focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-1"
                  :title="t('common.notifications.markAsRead', 'Mark as read')"
                >
                  <Check class="h-4 w-4 stroke-[1.5]" />
                </button>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
