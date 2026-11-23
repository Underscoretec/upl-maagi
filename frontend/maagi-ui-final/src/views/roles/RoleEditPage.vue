<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { roleService } from '@/services/roleService'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const id = computed(() => route.params.id as string)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const form = ref({ name: '', description: '' })

onMounted(async () => {
  try {
    const r = await roleService.getRole(id.value)
    form.value = { name: r.name ?? '', description: r.description ?? '' }
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load role'
  } finally {
    loading.value = false
  }
})

async function submit() {
  saving.value = true
  try {
    await roleService.updateRole(id.value, { name: form.value.name.trim(), description: form.value.description?.trim() || undefined })
    toast.success({ key: 'toasts.roleUpdated', fallback: 'Role updated' })
    router.push({ name: 'roles-detail', params: { id: id.value } })
  } catch (e) {
    toast.error({ key: 'toasts.roleUpdateFailed', fallback: (e as Error)?.message ?? 'Failed' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="$t('roles.editRole')"
      description="Update role details"
      :breadcrumbs="[{ label: 'Roles', path: '/roles' }, { label: 'Edit role' }]"
    />

    <div v-if="error" class="p-4 bg-red-50 text-red-700 rounded-lg border border-red-100 mb-6">
      {{ error }}
    </div>

    <div v-else class="max-w-2xl pb-32">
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
        left-label="Back to details"
        right-label="Save"
        right-loading-label="Saving…"
        :right-loading="saving"
        :right-disabled="saving || !form.name?.trim()"
        @left-click="router.push({ name: 'roles-detail', params: { id } })"
        @right-click="submit"
      />
    </div>
  </div>
</template>
