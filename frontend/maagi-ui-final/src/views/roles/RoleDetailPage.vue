<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import Icon from '@/components/ui/Icon.vue'
import { roleService, type Role } from '@/services/roleService'
import { useToast } from '@/composables/useToast'
import { customConfirm } from '@/utils/confirm'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const id = computed(() => route.params.id as string)
const role = ref<Role | null>(null)
const loading = ref(true)
const error = ref('')
const showActionsDropdown = ref(false)
const actionsDropdownRef = ref<HTMLElement | null>(null)
const isDeleting = ref(false)

const breadcrumbItems = computed(() => [
  { label: 'Roles', to: { name: 'roles-list' } },
  { label: role.value?.name ?? 'Role', to: { name: 'roles-detail', params: { id: id.value } } },
])

function handleActionsClickOutside(event: MouseEvent) {
  if (actionsDropdownRef.value && !actionsDropdownRef.value.contains(event.target as Node)) {
    showActionsDropdown.value = false
  }
}

onMounted(async () => {
  try {
    role.value = await roleService.getRole(id.value)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load role'
  } finally {
    loading.value = false
  }
  document.addEventListener('click', handleActionsClickOutside)
})
onUnmounted(() => {
  document.removeEventListener('click', handleActionsClickOutside)
})

function handleBack() {
  router.push({ name: 'roles-list' })
}

function handleEdit() {
  showActionsDropdown.value = false
  router.push({ name: 'roles-edit', params: { id: id.value } })
}

async function handleDelete() {
  if (!role.value || role.value.is_system) return
  showActionsDropdown.value = false
  const confirmed = await customConfirm(
    'Are you sure you want to delete this role? Users with this role will need to be reassigned.',
    { title: 'Delete role', type: 'danger', confirmText: 'Delete', cancelText: 'Cancel' },
  )
  if (!confirmed) return
  isDeleting.value = true
  try {
    await roleService.deleteRole(id.value)
    toast.success({ key: 'toasts.roleDeleted', fallback: 'Role deleted' })
    router.push({ name: 'roles-list' })
  } catch (e) {
    toast.error({ key: 'toasts.roleDeleteFailed', fallback: (e as Error)?.message ?? 'Failed to delete' })
  } finally {
    isDeleting.value = false
  }
}

const roleIdShort = computed(() => role.value?.id?.slice(-8) ?? '')

function formatDate(iso: string | undefined): string {
  if (!iso) return '—'
  try {
    const d = new Date(iso)
    return d.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
  } catch {
    return iso
  }
}
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="role?.name ?? 'Role'"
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
            <span>{{ $t('common.labels.actions', { defaultValue: 'Actions' }) }}</span>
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
                <span>{{ $t('roles.editRole') }}</span>
              </button>
              <button
                v-if="role && !role.is_system"
                type="button"
                :disabled="isDeleting"
                class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm text-left text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20 cursor-pointer transition-colors disabled:opacity-50"
                @click="handleDelete"
              >
                <Icon icon="mdi:delete-outline" :size="16" class="shrink-0" />
                <span>{{ isDeleting ? 'Deleting…' : 'Delete role' }}</span>
              </button>
            </div>
          </Transition>
        </div>
      </template>
    </PageHeader>

    <div v-if="loading" class="flex items-center justify-center min-h-[60vh]">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary" />
    </div>
    <div v-else-if="error" class="p-4 bg-red-50 text-red-700 rounded-lg border border-red-100">
      {{ error }}
    </div>

    <div v-else-if="role" class="max-w-4xl mx-auto">
      <div class="bg-white dark:bg-card shadow-sm rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700">
        <div class="p-6 border-b border-slate-200/60 dark:border-slate-700/60">
          <div class="flex flex-wrap items-center gap-3">
            <h1 class="text-xl font-semibold text-foreground">{{ role.name }}</h1>
            <span
              v-if="role.id"
              class="group inline-flex items-center gap-1.5 font-mono text-sm text-slate-400 bg-slate-50 dark:bg-slate-800/60 px-2.5 py-1 rounded-md border border-slate-200/60 dark:border-slate-700/60 tabular-nums"
            >
              {{ roleIdShort }}
            </span>
            <span class="px-3 py-1 rounded-full text-xs font-medium bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300">
              {{ role.user_count ?? 0 }} {{ $t('common.labels.users', { defaultValue: 'users' }) }}
            </span>
            <span v-if="role.is_system" class="px-3 py-1 rounded-full text-xs font-medium bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-300">
              {{ $t('roles.systemRole') }}
            </span>
          </div>
          <p v-if="role.slug" class="text-sm text-slate-500 mt-1 font-mono">{{ role.slug }}</p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 border-b border-slate-100 dark:border-slate-700/60 bg-slate-50/50 dark:bg-slate-800/30">
          <div class="flex items-center gap-2 px-6 py-4 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <Icon icon="mdi:information-outline" :size="16" class="text-primary dark:text-primary-500 shrink-0" />
            <h3 class="text-sm font-semibold text-foreground">{{ $t('common.labels.details', { defaultValue: 'Details' }) }}</h3>
          </div>
          <div class="flex items-center gap-2 px-6 py-4 min-w-0">
            <Icon icon="mdi:shield-account-outline" :size="16" class="text-primary dark:text-primary-500 shrink-0" />
            <h3 class="text-sm font-semibold text-foreground">{{ $t('common.permissions') }}</h3>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2">
          <div class="p-6 border-r border-slate-100 dark:border-slate-700/60 min-w-0">
            <div class="space-y-2 text-sm">
              <div>
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.description') }}</p>
                <p class="text-foreground mt-0.5">{{ role.description || '—' }}</p>
              </div>
              <div v-if="role.category">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.category') }}</p>
                <p class="text-foreground mt-0.5">{{ role.category }}</p>
              </div>
              <div v-if="role.ui_profile">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.uiProfile') }}</p>
                <p class="text-foreground mt-0.5">{{ role.ui_profile }}</p>
              </div>
              <div v-if="role.organization_level != null">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.organizationLevel') }}</p>
                <p class="text-foreground mt-0.5">{{ role.organization_level }}</p>
              </div>
              <div v-if="role.created_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.created') }}</p>
                <p class="text-foreground mt-0.5">{{ formatDate(role.created_at) }}</p>
              </div>
              <div v-if="role.updated_at">
                <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.updated') }}</p>
                <p class="text-foreground mt-0.5">{{ formatDate(role.updated_at) }}</p>
              </div>
            </div>
          </div>
          <div class="p-6 min-w-0">
            <div class="space-y-2 text-sm">
              <p class="text-[10px] font-bold text-slate-400 uppercase tracking-widest">{{ $t('common.permissions') }}</p>
              <ul v-if="role.permissions?.length" class="mt-0.5 space-y-1.5 list-none text-foreground">
                <li v-for="p in role.permissions" :key="p.id" class="flex flex-col gap-0.5">
                  <span class="font-medium">{{ p.name }}</span>
                  <span v-if="p.slug || p.description" class="text-xs text-muted-foreground">
                    {{ p.slug }}{{ p.slug && p.description ? ' · ' : '' }}{{ p.description || '' }}
                  </span>
                </li>
              </ul>
              <p v-else class="text-foreground mt-0.5">—</p>
            </div>
          </div>
        </div>
      </div>
    </div>
    </div>
  </div>
</template>
