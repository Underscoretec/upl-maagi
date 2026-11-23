<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageTitle from '@/components/ui/PageTitle.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import { roleService, type Role, type RolePermission } from '@/services/roleService'
import { Loader2, Shield, ArrowLeft } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'

const router = useRouter()
const roles = ref<Role[]>([])
const rolePermissionsMap = ref<Record<string, RolePermission[]>>({})
const loading = ref(true)
const error = ref('')

/** All unique permission slugs across all roles, sorted (resource:action). */
const allPermissionSlugs = computed(() => {
  const set = new Set<string>()
  Object.values(rolePermissionsMap.value).forEach((perms) => {
    perms.forEach((p) => {
      const slug = p.slug ?? `${p.resource ?? 'unknown'}:${p.action ?? 'unknown'}`
      set.add(slug)
    })
  })
  return Array.from(set).sort()
})

/** Permission slugs grouped by resource for display. */
const permissionsByResource = computed(() => {
  const byResource: Record<string, string[]> = {}
  allPermissionSlugs.value.forEach((slug) => {
    const resource = slug.split(':')[0] ?? 'other'
    if (!byResource[resource]) byResource[resource] = []
    byResource[resource].push(slug)
  })
  Object.keys(byResource).forEach((r) => (byResource[r] ?? []).sort())
  return byResource
})

function hasPermission(roleId: string, slug: string): boolean {
  const perms = rolePermissionsMap.value[roleId] ?? []
  return perms.some((p) => (p.slug ?? `${p.resource}:${p.action}`) === slug)
}

onMounted(async () => {
  try {
    roles.value = await roleService.listRoles()
    const map: Record<string, RolePermission[]> = {}
    await Promise.all(
      roles.value.map(async (role) => {
        try {
          map[role.id] = await roleService.getRolePermissions(role.id)
        } catch {
          map[role.id] = []
        }
      }),
    )
    rolePermissionsMap.value = map
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load roles and permissions'
    roles.value = []
  } finally {
    loading.value = false
  }
})

function goToRole(roleId: string) {
  router.push({ name: 'roles-detail', params: { id: roleId } })
}
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <Breadcrumb
      :items="[
        { label: $t('roles.title'), to: { name: 'roles-list' } },
        { label: $t('roles.permissionsMatrix'), to: { name: 'permissions-matrix' } },
      ]"
    />

    <div class="flex flex-wrap items-center justify-between gap-4 mt-2 mb-6">
      <PageTitle
        :title="$t('roles.permissionsMatrix')"
        :subtitle="$t('roles.permissionsMatrixSubtitle')"
      />
      <button
        type="button"
        @click="router.push({ name: 'roles-list' })"
        class="inline-flex items-center gap-2 h-10 px-4 rounded-lg border border-zinc-200 dark:border-slate-600 bg-white dark:bg-slate-900 text-sm font-medium text-foreground hover:bg-zinc-50 dark:hover:bg-slate-800"
      >
        <ArrowLeft class="w-4 h-4" />
        {{ $t('roles.backToRoles') }}
      </button>
    </div>

    <div v-if="loading" class="flex items-center justify-center min-h-[280px]">
      <div class="flex flex-col items-center gap-3">
        <Loader2 class="w-10 h-10 animate-spin text-primary" />
        <p class="text-sm text-muted-foreground">{{ $t('common.loadingRolesPermissions') }}</p>
      </div>
    </div>

    <div v-else-if="error" class="p-4 bg-red-50 dark:bg-red-950/30 text-red-700 dark:text-red-300 rounded-lg border border-red-100 dark:border-red-900">
      {{ error }}
    </div>

    <div
      v-else-if="!roles.length"
      class="flex flex-col items-center justify-center min-h-[320px] text-center"
    >
      <div class="w-14 h-14 rounded-full bg-muted flex items-center justify-center mb-4">
        <Shield class="w-7 h-7 text-muted-foreground" />
      </div>
      <p class="font-medium text-foreground mb-1">{{ $t('common.noRolesFoundMatrix') }}</p>
      <p class="text-sm text-muted-foreground mb-4">{{ $t('common.createRolesFirst') }}</p>
      <button
        type="button"
        @click="router.push({ name: 'roles-list' })"
        class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary text-primary-foreground text-sm font-medium"
      >
        {{ $t('roles.viewRoles') }}
      </button>
    </div>

    <div v-else class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full min-w-[800px] text-sm">
          <thead>
            <tr class="border-b border-zinc-200 dark:border-slate-700 bg-zinc-50 dark:bg-slate-800/50">
              <th class="text-left py-3 px-4 font-semibold text-foreground sticky left-0 bg-zinc-50 dark:bg-slate-800/50 z-10 w-48">
                {{ $t('common.permissions') }}
              </th>
              <th
                v-for="role in roles"
                :key="role.id"
                class="text-center py-3 px-3 font-semibold text-foreground min-w-[120px]"
              >
                <button
                  type="button"
                  @click="goToRole(role.id)"
                  class="inline-flex flex-col items-center gap-0.5 hover:underline focus:outline-none focus:ring-2 focus:ring-primary/20 rounded"
                >
                  <span class="font-medium">{{ role.name }}</span>
                  <span class="text-xs text-muted-foreground font-normal">{{ role.slug ?? role.id?.slice(0, 8) }}</span>
                </button>
              </th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(slugs, resource) in permissionsByResource" :key="resource">
              <tr class="border-b border-zinc-200 dark:border-slate-700/50 bg-slate-50/50 dark:bg-slate-800/30">
                <td
                  colspan="100"
                  class="py-1.5 px-4 text-xs font-semibold uppercase tracking-wider text-muted-foreground"
                >
                  {{ resource }}
                </td>
              </tr>
              <tr
                v-for="slug in slugs"
                :key="slug"
                class="border-b border-zinc-200 dark:border-slate-700/50 hover:bg-zinc-50 dark:hover:bg-slate-800/30"
              >
                <td class="py-2 px-4 text-foreground sticky left-0 bg-inherit z-10 font-mono text-xs">
                  {{ slug }}
                </td>
                <td
                  v-for="role in roles"
                  :key="role.id"
                  class="text-center py-2 px-3"
                >
                  <span
                    v-if="hasPermission(role.id, slug)"
                    class="inline-flex items-center justify-center w-6 h-6 rounded-full bg-primary/15 text-primary"
                    :title="$t('common.hasPermission')"
                  >
                    <Icon icon="mdi:check" :size="14" />
                  </span>
                  <span v-else class="text-muted-foreground/40">—</span>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
      <p class="p-4 text-xs text-muted-foreground border-t border-zinc-200 dark:border-slate-700">
        {{ $t('roles.permissionsMatrixHint') }}
      </p>
    </div>
  </div>
</template>
