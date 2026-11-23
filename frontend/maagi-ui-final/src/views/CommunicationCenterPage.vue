<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import { announcementsApi, type AnnouncementItem } from '@/services/announcementsApi'
import { Bell, MessageSquare, Megaphone, ChevronRight } from 'lucide-vue-next'

const router = useRouter()
const announcements = ref<AnnouncementItem[]>([])
const announcementsLoading = ref(true)

async function loadAnnouncements() {
  announcementsLoading.value = true
  try {
    const res = await announcementsApi.listAnnouncements({ page: 1, page_size: 5 })
    announcements.value = res.announcements ?? []
  } catch {
    announcements.value = []
  } finally {
    announcementsLoading.value = false
  }
}

function formatDate(dateString: string): string {
  if (!dateString) return '—'
  const d = new Date(dateString)
  if (Number.isNaN(d.getTime())) return dateString
  return d.toLocaleDateString(undefined, { dateStyle: 'medium' })
}

function truncate(text: string, maxLen: number): string {
  if (!text) return ''
  const stripped = text.replace(/\s+/g, ' ').trim()
  if (stripped.length <= maxLen) return stripped
  return stripped.slice(0, maxLen) + '…'
}

onMounted(() => loadAnnouncements())
</script>

<template>
  <div class="">
    <div class="max-w-[1920px] mx-auto">
      <PageHeader
        :title="$t('communication.title')"
        description="Notifications, messages, and announcements"
        :breadcrumbs="[{ label: 'Communication' }]"
      />

      <div class="grid grid-cols-12 gap-6">
        <!-- Notifications card -->
        <div
          class="col-span-12 sm:col-span-6 lg:col-span-4 bg-white border border-zinc-100 rounded-xl p-6 shadow-sm cursor-pointer hover:bg-zinc-50 transition-colors"
          role="button"
          tabindex="0"
          @click="router.push({ name: 'notification-center' })"
          @keydown.enter="router.push({ name: 'notification-center' })"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-full bg-primary-50 flex items-center justify-center shrink-0">
                <Bell class="h-4 w-4 text-primary stroke-[1.5]" />
              </div>
              <div>
                <p class="font-semibold text-zinc-900">{{ $t('communication.notifications') }}</p>
                <p class="text-sm text-zinc-500">{{ $t('communication.notificationsDescription') }}</p>
              </div>
            </div>
            <ChevronRight class="h-5 w-5 text-zinc-400 shrink-0" />
          </div>
        </div>

        <!-- Messages card (coming soon) -->
        <div
          class="col-span-12 sm:col-span-6 lg:col-span-4 bg-white border border-zinc-100 rounded-xl p-6 shadow-sm opacity-90"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-full bg-zinc-200 flex items-center justify-center shrink-0">
                <MessageSquare class="h-4 w-4 text-zinc-500 stroke-[1.5]" />
              </div>
              <div>
                <p class="font-semibold text-zinc-900">{{ $t('communication.messages') }}</p>
                <p class="text-sm text-zinc-500">{{ $t('communication.messagesDescription') }}</p>
              </div>
            </div>
            <span class="text-xs font-medium text-zinc-400 shrink-0">{{ $t('common.comingSoon') }}</span>
          </div>
        </div>

        <!-- Announcements card - recent list -->
        <div
          class="col-span-12 lg:col-span-4 bg-white border border-zinc-100 rounded-xl p-6 shadow-sm"
        >
          <div class="flex items-center gap-2 mb-4">
            <div class="w-9 h-9 rounded-full bg-primary-50 flex items-center justify-center shrink-0">
              <Megaphone class="h-4 w-4 text-primary stroke-[1.5]" />
            </div>
            <h2 class="text-sm font-semibold text-zinc-900">{{ $t('communication.recentAnnouncements') }}</h2>
          </div>
          <div v-if="announcementsLoading" class="space-y-3">
            <div v-for="i in 3" :key="i" class="animate-pulse">
              <div class="h-4 w-3/4 bg-zinc-200 rounded mb-2"></div>
              <div class="h-3 w-full bg-zinc-200 rounded"></div>
            </div>
          </div>
          <div v-else-if="!announcements.length" class="text-sm text-zinc-500 py-2">
            {{ $t('communication.noAnnouncements') }}
          </div>
          <ul v-else class="space-y-3">
            <li
              v-for="a in announcements"
              :key="a.id"
              class="border-b border-zinc-100 pb-3 last:border-0 last:pb-0"
            >
              <p class="font-medium text-zinc-900 text-sm">{{ a.title }}</p>
              <p class="text-xs text-zinc-500 mt-0.5">{{ truncate(a.content, 80) }}</p>
              <p class="text-xs text-zinc-400 mt-1">{{ formatDate(a.created_at) }}</p>
            </li>
          </ul>
        </div>

      </div>
    </div>
  </div>
</template>
