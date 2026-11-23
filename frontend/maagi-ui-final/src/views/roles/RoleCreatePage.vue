<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { roleService } from '@/services/roleService'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const toast = useToast()
const loading = ref(false)
const form = ref({ name: '', description: '' })

async function submit() {
  if (!form.value.name.trim()) return
  loading.value = true
  try {
    await roleService.createRole({ name: form.value.name.trim(), description: form.value.description?.trim() || undefined })
    toast.success({ key: 'toasts.roleCreated', fallback: 'Role created' })
    router.push({ name: 'roles-list' })
  } catch (e) {
    toast.error({ key: 'toasts.roleCreateFailed', fallback: (e as Error)?.message ?? 'Failed' })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="$t('roles.createRole')"
      description="Add a new role"
      :breadcrumbs="[{ label: 'Roles', path: '/roles' }, { label: 'Create role' }]"
    />

    <div class="max-w-2xl pb-32">
      <form @submit.prevent="submit" class="space-y-0">
        <div class="bg-white dark:bg-card border border-zinc-100 dark:border-slate-700 rounded-xl shadow-sm overflow-hidden">
          <div class="px-6 py-5 border-b border-zinc-100 dark:border-slate-700">
            <h2 class="text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider mb-4">
              {{ $t('common.labels.role', { defaultValue: 'Role' }) }}
            </h2>
            <div class="grid grid-cols-1 gap-5">
              <div>
                <label class="block text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider mb-1.5">
                  {{ $t('roles.name') }}
                </label>
                <input
                  v-model="form.name"
                  type="text"
                  required
                  :placeholder="$t('roles.namePlaceholder')"
                  class="w-full h-10 px-3 py-2 border border-zinc-200 dark:border-slate-600 rounded-lg text-sm text-foreground bg-white dark:bg-slate-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-zinc-500 dark:text-muted-foreground uppercase tracking-wider mb-1.5">
                  {{ $t('common.description') }}
                </label>
                <textarea
                  v-model="form.description"
                  rows="3"
                  :placeholder="$t('roles.descriptionPlaceholder')"
                  class="w-full px-3 py-2 border border-zinc-200 dark:border-slate-600 rounded-lg text-sm text-foreground bg-white dark:bg-slate-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                />
              </div>
            </div>
          </div>
        </div>
      </form>

      <FormFixedFooter
        left-label="Cancel"
        right-label="Create role"
        right-loading-label="Creating…"
        :right-loading="loading"
        :right-disabled="loading || !form.name?.trim()"
        @left-click="router.push({ name: 'roles-list' })"
        @right-click="submit"
      />
    </div>
  </div>
</template>
