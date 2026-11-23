<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { userManagementApi } from '@/services/userManagementApi'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const { t } = useTranslation()
const toast = useToast()
const loading = ref(false)
const form = ref({
  email: '',
  first_name: '',
  last_name: '',
  phone: '',
  user_type: 'manager',
  send_invitation: true,
})

async function submit() {
  if (!form.value.email?.trim() || !form.value.first_name?.trim() || !form.value.last_name?.trim()) return
  loading.value = true
  try {
    await userManagementApi.createUser({
      email: form.value.email.trim(),
      first_name: form.value.first_name.trim(),
      last_name: form.value.last_name.trim(),
      phone: form.value.phone?.trim() || undefined,
      user_type: form.value.user_type,
      send_invitation: form.value.send_invitation,
    })
    toast.success({ key: 'toasts.userCreated', fallback: 'User created' })
    router.push({ name: 'agency-operations', query: { tab: 'team-members' } })
  } catch (e) {
    toast.error({ key: 'toasts.userCreateFailed', fallback: (e as Error)?.message ?? 'Failed' })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="">
    <PageHeader
      :title="t('users.create.title', 'Create user')"
      :description="t('users.create.description', 'Add a team member')"
      :breadcrumbs="[
        { label: t('users.breadcrumb.agencyOperations', 'Agency Operations'), path: '/agency-operations' },
        { label: t('users.breadcrumb.teamMembers', 'Team members'), path: '/agency-operations?tab=team-members' },
        { label: t('users.create.breadcrumb', 'Create user') },
      ]"
    />

    <div class="max-w-2xl pb-32">
      <!-- Single card with section dividers (lease/edit consistency) -->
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
                  {{ t('users.fields.email', 'Email') }} *
                </label>
                <input
                  v-model="form.email"
                  type="email"
                  required
                  placeholder="email@example.com"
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
              {{ t('users.create.accountHint', 'User type and invitation.') }}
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
              <div class="flex items-center gap-2 sm:col-span-2 pt-1">
                <input
                  v-model="form.send_invitation"
                  type="checkbox"
                  id="invite"
                  class="rounded border-zinc-200 text-primary focus:ring-primary/20 h-4 w-4"
                />
                <label for="invite" class="text-sm text-zinc-500">{{ t('users.create.sendInvitation', 'Send invitation email') }}</label>
              </div>
            </div>
          </div>
        </div>
      </form>

      <FormFixedFooter
        :left-label="t('common.buttons.cancel', 'Cancel')"
        :right-label="t('users.create.submit', 'Create user')"
        :right-loading-label="t('users.create.creating', 'Creating…')"
        :right-loading="loading"
        :right-disabled="loading || !form.email?.trim() || !form.first_name?.trim() || !form.last_name?.trim()"
        @left-click="router.push({ name: 'agency-operations', query: { tab: 'team-members' } })"
        @right-click="submit"
      />
    </div>
  </div>
</template>
