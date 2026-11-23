<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import Icon from '@/components/ui/Icon.vue'
import { userManagementApi, type BackendUser } from '@/services/userManagementApi'
import { useTranslation } from 'i18next-vue'
const { t } = useTranslation()

const route = useRoute()
const router = useRouter()
const id = computed(() => route.params.id as string)
const user = ref<BackendUser | null>(null)
const loading = ref(true)
const error = ref('')
const showActionsDropdown = ref(false)
const actionsDropdownRef = ref<HTMLElement | null>(null)

const breadcrumbItems = computed(() => [
  { label: 'Agency Operations', to: { name: 'agency-operations' } },
  { label: 'Team members', to: { name: 'agency-operations', query: { tab: 'team-members' } } },
  { label: user.value ? `${user.value.first_name} ${user.value.last_name}` : 'User', to: { name: 'users-detail', params: { id: id.value } } },
])

function handleActionsClickOutside(event: MouseEvent) {
  if (actionsDropdownRef.value && !actionsDropdownRef.value.contains(event.target as Node)) {
    showActionsDropdown.value = false
  }
}

onMounted(async () => {
  try {
    user.value = await userManagementApi.getUser(id.value)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load user'
  } finally {
    loading.value = false
  }
  document.addEventListener('click', handleActionsClickOutside)
})
onUnmounted(() => {
  document.removeEventListener('click', handleActionsClickOutside)
})

function handleBack() {
  router.push({ name: 'agency-operations', query: { tab: 'team-members' } })
}

function handleEdit() {
  showActionsDropdown.value = false
  router.push({ name: 'users-edit', params: { id: id.value } })
}

function getStatusBadgeClass(status: string) {
  const s = (status ?? '').toLowerCase()
  const map: Record<string, string> = {
    active: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    pending: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    inactive: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300',
    suspended: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  }
  return map[s] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300'
}

function displayRole(u: BackendUser): string {
  if (u.primary_role) return u.primary_role
  const r = u.roles
  if (Array.isArray(r) && r.length) return typeof r[0] === 'string' ? r[0] : (r[0] as { name?: string })?.name ?? '—'
  return '—'
}

function rolesList(u: BackendUser): string[] {
  const r = u.roles
  if (!Array.isArray(r)) return []
  return r.map((x) => (typeof x === 'string' ? x : (x as { name?: string })?.name ?? '')).filter(Boolean)
}

function formatDate(iso: string | undefined): string {
  if (!iso) return '—'
  try {
    const d = new Date(iso)
    return d.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
  } catch {
    return iso
  }
}

function formatUiProfile(profile: string | undefined): string {
  if (!profile) return '—'
  return profile
    .split('_')
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
    .join(' ')
}

function preferredLanguageLabel(lang: string | undefined): string {
  if (!lang) return '—'
  if (lang === 'fr') return 'French'
  if (lang === 'en') return 'English'
  return lang
}

const userIdShort = computed(() => user.value?.id?.slice(-8) ?? '')

async function copyUserId() {
  if (!user.value?.id) return
  try {
    await navigator.clipboard.writeText(user.value.id)
    // toast optional if you have it
  } catch {
    // ignore
  }
}
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="user ? `${user.first_name} ${user.last_name}` : 'User'"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <div ref="actionsDropdownRef" class="relative inline-block">
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 text-sm font-semibold shadow-sm transition-colors"
            @click.stop="showActionsDropdown = !showActionsDropdown"
          >
            <Icon icon="mdi:dots-horizontal" :size="18" />
            <span>{{ t('common.labels.actions', 'Actions') }}</span>
            <Icon
              icon="mdi:chevron-down"
              :size="16"
              :class="showActionsDropdown ? 'rotate-180 transition-transform' : 'transition-transform'"
            />
          </button>
          <Transition
            enter-active-class="transition ease-out duration-100"
            enter-from-class="opacity-0 scale-95"
            enter-to-class="opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75"
            leave-from-class="opacity-100 scale-100"
            leave-to-class="opacity-0 scale-95"
          >
            <div
              v-show="showActionsDropdown"
              class="absolute right-0 mt-2 w-56 rounded-lg border border-border bg-card shadow-lg z-50 py-1"
            >
              <button
                type="button"
                class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm text-left text-foreground hover:bg-accent cursor-pointer transition-colors"
                @click="handleEdit"
              >
                <Icon icon="mdi:pencil" :size="16" class="shrink-0" />
                <span>{{ $t('users.editUser') }}</span>
              </button>
            </div>
          </Transition>
        </div>
      </template>
    </PageHeader>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center min-h-[60vh]">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary" />
    </div>

    <!-- Error -->
    <div v-else-if="error" class="p-4 bg-red-50 text-red-700 rounded-lg border border-red-100">
      {{ error }}
    </div>

    <!-- User Detail -->
    <div v-else-if="user" class="max-w-7xl mx-auto">
      <!-- Unified Summary Card: title row + 4-column swimlanes (like Renter detail) -->
      <div class="bg-white dark:bg-card shadow-sm rounded-xl overflow-hidden mb-6 border border-slate-200 dark:border-slate-700">
        <!-- Title row: name + copyable ID pill + Status + Role/Dashboard badges -->
        <div class="p-6 border-b border-slate-200/60 dark:border-slate-700/60">
          <div class="flex flex-wrap items-center gap-3">
            <h1 class="text-xl font-semibold text-foreground">
              {{ user.first_name }} {{ user.last_name }}
            </h1>
            <button
              type="button"
              :title="$t('users.copyUserId')"
              class="group inline-flex items-center gap-1.5 font-mono text-sm text-slate-400 bg-slate-50 dark:bg-slate-800/60 hover:bg-slate-100 dark:hover:bg-slate-800 px-2.5 py-1 rounded-md border border-slate-200/60 dark:border-slate-700/60 transition-colors tabular-nums"
              @click="copyUserId"
            >
              <span>{{ userIdShort }}</span>
              <Icon icon="mdi:content-copy" :size="14" class="opacity-0 group-hover:opacity-100 transition-opacity shrink-0" />
            </button>
            <span
              :class="['px-3 py-1 rounded-full text-xs font-medium', getStatusBadgeClass(user.status ?? '')]"
            >
              {{ user.status ?? '—' }}
            </span>
            <span class="px-3 py-1 rounded-full text-xs font-medium bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300">
              {{ displayRole(user) }}
            </span>
            <span v-if="user.ui_profile" class="px-3 py-1 rounded-full text-xs font-medium bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300">
              {{ formatUiProfile(user.ui_profile) }}
            </span>
          </div>
          <p class="text-sm text-slate-500 mt-1">{{ user.email }}</p>
        </div>

        <!-- Two-tone header strip: 4 swimlanes -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 border-b border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30">
          <div class="flex items-center gap-2 px-6 py-4 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <Icon icon="mdi:email-outline" :size="16" class="text-primary dark:text-primary-500 shrink-0" />
            <h3 class="text-sm font-semibold text-foreground">{{ t('common.labels.contact', 'Contact') }}</h3>
          </div>
          <div class="flex items-center gap-2 px-6 py-4 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <Icon icon="mdi:account-outline" :size="16" class="text-primary dark:text-primary-500 shrink-0" />
            <h3 class="text-sm font-semibold text-foreground">{{ t('common.labels.profile', 'Profile') }}</h3>
          </div>
          <div class="flex items-center gap-2 px-6 py-4 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <Icon icon="mdi:briefcase-outline" :size="16" class="text-primary dark:text-primary-500 shrink-0" />
            <h3 class="text-sm font-semibold text-foreground">{{ t('common.labels.account', 'Account') }}</h3>
          </div>
          <div class="flex items-center gap-2 px-6 py-4 min-w-0">
            <Icon icon="mdi:clock-outline" :size="16" class="text-primary dark:text-primary-500 shrink-0" />
            <h3 class="text-sm font-semibold text-foreground">{{ t('common.labels.activity', 'Activity') }}</h3>
          </div>
        </div>

        <!-- Data row: 4 columns -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4">
          <!-- Contact -->
          <div class="p-6 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <div class="space-y-2 text-sm">
              <div>
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.email', 'Email') }}</p>
                <p class="font-medium text-foreground mt-0.5 truncate">{{ user.email || '—' }}</p>
              </div>
              <div>
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.phone', 'Phone') }}</p>
                <p class="text-foreground mt-0.5">{{ user.phone || '—' }}</p>
              </div>
            </div>
          </div>
          <!-- Profile -->
          <div class="p-6 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <div class="space-y-2 text-sm">
              <div>
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('users.primaryRole') }}</p>
                <p class="text-foreground mt-0.5">{{ displayRole(user) }}</p>
              </div>
              <div v-if="rolesList(user).length > 1">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('users.allRoles') }}</p>
                <p class="text-foreground mt-0.5 text-xs">{{ rolesList(user).join(', ') }}</p>
              </div>
              <div>
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.status', 'Status') }}</p>
                <p class="mt-0.5">
                  <span :class="['inline-flex px-2 py-0.5 rounded text-xs font-medium', getStatusBadgeClass(user.status ?? '')]">
                    {{ user.status ?? '—' }}
                  </span>
                </p>
              </div>
              <div v-if="user.ui_profile">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.dashboard', 'Dashboard') }}</p>
                <p class="text-foreground mt-0.5">{{ formatUiProfile(user.ui_profile) }}</p>
              </div>
            </div>
          </div>
          <!-- Account -->
          <div class="p-6 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <div class="space-y-2 text-sm">
              <div v-if="user.user_type">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('users.userType') }}</p>
                <p class="text-foreground mt-0.5">{{ user.user_type }}</p>
              </div>
              <div>
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('users.preferredLanguage') }}</p>
                <p class="text-foreground mt-0.5">{{ preferredLanguageLabel(user.preferred_language) }}</p>
              </div>
            </div>
          </div>
          <!-- Activity -->
          <div class="p-6 min-w-0">
            <div class="space-y-2 text-sm">
              <div v-if="user.last_login_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('users.lastLogin') }}</p>
                <p class="text-foreground mt-0.5">{{ formatDate(user.last_login_at) }}</p>
              </div>
              <div v-if="user.email_verified_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('users.emailVerified') }}</p>
                <p class="text-foreground mt-0.5">{{ formatDate(user.email_verified_at) }}</p>
              </div>
              <div v-if="user.created_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.created', 'Created') }}</p>
                <p class="text-foreground mt-0.5">{{ formatDate(user.created_at) }}</p>
              </div>
              <div v-if="user.updated_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.updated', 'Updated') }}</p>
                <p class="text-foreground mt-0.5">{{ formatDate(user.updated_at) }}</p>
              </div>
              <template v-if="!user.last_login_at && !user.email_verified_at && !user.created_at && !user.updated_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ t('common.labels.activity', 'Activity') }}</p>
                <p class="text-foreground mt-0.5">—</p>
              </template>
            </div>
          </div>
        </div>
      </div>
    </div>
    </div>
  </div>
</template>
