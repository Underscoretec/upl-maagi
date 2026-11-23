<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { userManagementApi } from '@/services/userManagementApi'
import { useToast } from '@/composables/useToast'
import { Loader2 } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const toast = useToast()
const id = computed(() => route.params.id as string)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const form = ref({
  first_name: '',
  last_name: '',
  phone: '',
  user_type: 'manager',
  status: 'active',
})

onMounted(async () => {
  try {
    const u = await userManagementApi.getUser(id.value)
    form.value = {
      first_name: u.first_name ?? '',
      last_name: u.last_name ?? '',
      phone: u.phone ?? '',
      user_type: (u.user_type as string) ?? 'manager',
      status: (u.status as string) ?? 'active',
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('users.edit.loadError', 'Failed to load user')
  } finally {
    loading.value = false
  }
})

async function submit() {
  saving.value = true
  try {
    await userManagementApi.updateUser(id.value, {
      first_name: form.value.first_name,
      last_name: form.value.last_name,
      phone: form.value.phone || undefined,
      user_type: form.value.user_type,
      status: form.value.status,
    })
    toast.success({ key: 'toasts.userUpdated', fallback: 'User updated' })
    router.push({ name: 'users-detail', params: { id: id.value } })
  } catch (e) {
    toast.error({ key: 'toasts.userUpdateFailed', fallback: (e as Error)?.message ?? 'Failed' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="">
    <PageHeader
      :title="t('users.edit.title', 'Edit user')"
      :description="t('users.edit.description', 'Update user details')"
      :breadcrumbs="[
        { label: t('users.breadcrumb.agencyOperations', 'Agency Operations'), path: '/agency-operations' },
        { label: t('users.breadcrumb.teamMembers', 'Team members'), path: '/agency-operations?tab=team-members' },
        { label: t('users.edit.breadcrumb', 'Edit user') },
      ]"
    >
      <template #actions>
        <button
          type="button"
          @click="router.push({ name: 'users-detail', params: { id } })"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-md border border-zinc-200 bg-white text-sm font-medium text-zinc-600 hover:bg-zinc-50"
        >
          {{ t('common.buttons.back', 'Back') }}
        </button>
      </template>
    </PageHeader>

    <div v-if="error" class="p-4 bg-red-50 text-red-700 rounded-lg border border-red-100 mb-6">
      {{ error }}
    </div>

    <div v-else class="max-w-2xl">
      <form @submit.prevent="submit" class="space-y-0">
        <div class="bg-white border border-zinc-100 rounded-xl shadow-[0_1px_3px_0_rgba(0,0,0,0.06)] overflow-hidden">
          <!-- Profile -->
          <div class="px-6 py-5 border-b border-zinc-100">
            <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-4">
              {{ t('users.sections.profile', 'Profile') }}
            </h2>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
              <div>
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('users.fields.firstName', 'First name') }} *
                </label>
                <input
                  v-model="form.first_name"
                  type="text"
                  required
                  :placeholder="t('users.fields.firstName', 'First name')"
                  class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('users.fields.lastName', 'Last name') }} *
                </label>
                <input
                  v-model="form.last_name"
                  type="text"
                  required
                  :placeholder="t('users.fields.lastName', 'Last name')"
                  class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('users.fields.phone', 'Phone') }}
                </label>
                <input
                  v-model="form.phone"
                  type="tel"
                  placeholder="+1 234 567 8900"
                  class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                />
              </div>
            </div>
          </div>

          <!-- Account -->
          <div class="px-6 py-5 border-b border-zinc-100 bg-zinc-50/50">
            <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
              {{ t('users.sections.account', 'Account') }}
            </h2>
            <p class="text-xs text-zinc-400 mb-4">
              {{ t('users.edit.accountHint', 'User type and status.') }}
            </p>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
              <div>
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('users.fields.userType', 'User type') }}
                </label>
                <select
                  v-model="form.user_type"
                  class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                >
                  <option value="manager">{{ t('users.types.manager', 'Manager') }}</option>
                  <option value="admin">{{ t('users.types.admin', 'Admin') }}</option>
                  <option value="owner">{{ t('users.types.owner', 'Owner') }}</option>
                  <option value="tenant">{{ t('users.types.tenant', 'Tenant') }}</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                  {{ t('users.fields.status', 'Status') }}
                </label>
                <select
                  v-model="form.status"
                  class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                >
                  <option value="active">{{ t('users.statuses.active', 'Active') }}</option>
                  <option value="inactive">{{ t('users.statuses.inactive', 'Inactive') }}</option>
                  <option value="pending">{{ t('users.statuses.pending', 'Pending') }}</option>
                  <option value="suspended">{{ t('users.statuses.suspended', 'Suspended') }}</option>
                </select>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="px-6 py-5 flex items-center gap-2">
            <button
              type="submit"
              :disabled="saving"
              class="inline-flex items-center gap-2 h-10 px-4 rounded-lg bg-primary text-white text-sm font-medium hover:bg-zinc-900 disabled:opacity-50"
            >
              <Loader2 v-if="saving" class="w-4 h-4 animate-spin" />
              {{ saving ? t('common.saving', 'Saving...') : t('common.buttons.save', 'Save') }}
            </button>
            <button
              type="button"
              @click="router.push({ name: 'users-detail', params: { id } })"
              class="inline-flex items-center gap-2 h-10 px-4 rounded-lg border border-zinc-200 bg-white text-sm font-medium text-zinc-600 hover:bg-zinc-50"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>
