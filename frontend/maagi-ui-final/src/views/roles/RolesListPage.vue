<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import { roleService, type Role } from '@/services/roleService'
import { Plus, ChevronRight, Loader2, Shield } from 'lucide-vue-next'

const router = useRouter()
const roles = ref<Role[]>([])
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    roles.value = await roleService.listRoles()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load roles'
    roles.value = []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="$t('roles.title')"
      :description="$t('roles.subtitle', { defaultValue: 'Manage roles and permissions' })"
      :count="roles.length"
      :breadcrumbs="[{ label: $t('roles.title') }]"
    >
      <template #actions>
        <button
          type="button"
          @click="router.push({ name: 'permissions-matrix' })"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-lg border border-zinc-200 bg-white text-sm font-medium text-zinc-900 hover:bg-zinc-50"
        >
          {{ $t('roles.permissionsMatrix') }}
        </button>
        <button
          type="button"
          @click="router.push({ name: 'roles-create' })"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary text-white text-sm font-medium hover:bg-primary-700"
        >
          <Plus class="w-4 h-4" />
          {{ $t('roles.addRole') }}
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
      v-else-if="!roles.length"
      class="flex flex-col items-center justify-center min-h-[320px] text-center"
    >
      <div class="w-14 h-14 rounded-full bg-zinc-100 flex items-center justify-center mb-4">
        <Shield class="w-7 h-7 text-zinc-400" />
      </div>
      <p class="text-zinc-900 font-medium mb-1">{{ $t('common.noRolesFound') }}</p>
      <p class="text-sm text-zinc-500 mb-4">{{ $t('common.createRolesToDefine') }}</p>
      <button
        type="button"
        @click="router.push({ name: 'roles-create' })"
        class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary text-white text-sm font-medium hover:bg-zinc-900"
      >
        <Plus class="w-4 h-4" />
        {{ $t('roles.addRole') }}
      </button>
    </div>
    <div
      v-else
      class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden"
    >
      <ul class="divide-y divide-zinc-100 dark:divide-slate-700">
        <li
          v-for="r in roles"
          :key="r.id"
          class="flex items-center gap-4 px-6 py-4 hover:bg-zinc-50 dark:hover:bg-slate-800/50 transition-colors cursor-pointer"
          @click="router.push({ name: 'roles-detail', params: { id: r.id } })"
        >
          <div class="flex-1 min-w-0">
            <p class="font-medium text-zinc-900 dark:text-foreground">{{ r.name }}</p>
            <p class="text-sm text-zinc-500 dark:text-muted-foreground truncate">{{ r.description ?? '—' }}</p>
          </div>
          <span v-if="r.slug" class="text-xs font-mono text-zinc-500 dark:text-muted-foreground bg-zinc-100 dark:bg-slate-800 px-2 py-0.5 rounded">
            {{ r.slug }}
          </span>
          <span class="text-sm text-zinc-500 dark:text-muted-foreground shrink-0">{{ r.user_count ?? 0 }} {{ $t('common.labels.users', { defaultValue: 'users' }) }}</span>
          <ChevronRight class="w-5 h-5 text-zinc-400 shrink-0" aria-hidden />
        </li>
      </ul>
    </div>
  </div>
</template>
