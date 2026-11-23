<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { createOrganizationExpress, type CreateOrganizationExpressPayload } from '@/services/tenantApi'
import { useToast } from '@/composables/useToast'

const { t } = useTranslation()
const router = useRouter()
const toast = useToast()
const loading = ref(false)
const form = ref<CreateOrganizationExpressPayload>({
  organization_name: '',
  admin_email: '',
  admin_first_name: '',
  admin_last_name: '',
  plan_type: 'starter',
  agency_type: 'independent_agency',
  timezone: '',
  currency: 'XOF',
  language: 'en',
})

async function submit() {
  if (!form.value.organization_name?.trim() || !form.value.admin_email?.trim()) return
  loading.value = true
  try {
    const res = await createOrganizationExpress({
      ...form.value,
      organization_name: form.value.organization_name.trim(),
      admin_email: form.value.admin_email.trim(),
      admin_first_name: form.value.admin_first_name || undefined,
      admin_last_name: form.value.admin_last_name || undefined,
      domain: form.value.domain || undefined,
      timezone: form.value.timezone || undefined,
      currency: form.value.currency || undefined,
      language: form.value.language || undefined,
    })
    toast.success({ key: 'toasts.organizationCreated', fallback: 'Organization created' })
    router.push({ name: 'organizations-detail', params: { id: res.tenant_id } })
  } catch (e) {
    toast.error({ key: 'toasts.organizationCreateFailed', fallback: (e as Error)?.message ?? 'Failed to create' })
  } finally {
    loading.value = false
  }
}

const breadcrumbItems = [
  { label: t('admin.organizations.navLabel', 'Organizations'), to: { name: 'organizations-list' } },
  { label: t('admin.organizations.create', 'Add organization'), path: '' },
]
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('admin.organizations.create', 'Add organization')"
      :description="t('admin.organizations.createSubtitle', 'Create a new organization (tenant) with an admin user.')"
      :breadcrumbs="breadcrumbItems"
    />

    <div class="max-w-2xl pb-32">
      <form @submit.prevent="submit" class="space-y-0">
        <div class="rounded-lg border border-border bg-card overflow-hidden">
          <div class="px-6 py-5 border-b border-border">
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-4">{{ t('admin.organizations.detail', 'Organization details') }}</h2>
            <div class="grid grid-cols-1 gap-5">
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ t('admin.organizations.name', 'Name') }} *</label>
                <input
                  v-model="form.organization_name"
                  type="text"
                  required
                  class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ t('admin.organizations.domain', 'Domain') }}</label>
                <input v-model="form.domain" type="text" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background" />
              </div>
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ t('admin.organizations.agencyType', 'Agency type') }}</label>
                <select v-model="form.agency_type" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background">
                  <option value="independent_agency">{{ $t('admin.independentAgency') }}</option>
                  <option value="franchise">Franchise</option>
                  <option value="network">Network</option>
                  <option value="brokerage">Brokerage</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ $t('admin.plan') }}</label>
                <select v-model="form.plan_type" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background">
                  <option value="starter">Starter</option>
                  <option value="pro">Pro</option>
                  <option value="enterprise">{{ $t('admin.enterprise') }}</option>
                </select>
              </div>
            </div>
          </div>
          <div class="px-6 py-5 border-b border-border">
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-4">{{ t('admin.organizations.adminUser', 'Admin user') }}</h2>
            <div class="grid grid-cols-1 gap-5">
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ $t('admin.adminEmail') }}</label>
                <input v-model="form.admin_email" type="email" required class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background" />
              </div>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ $t('common.firstName') }}</label>
                  <input v-model="form.admin_first_name" type="text" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ $t('common.lastName') }}</label>
                  <input v-model="form.admin_last_name" type="text" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background" />
                </div>
              </div>
            </div>
          </div>
          <div class="px-6 py-5">
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-4">Settings</h2>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">Timezone</label>
                <input v-model="form.timezone" type="text" :placeholder="$t('admin.timezonePlaceholder')" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background" />
              </div>
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">Currency</label>
                <input v-model="form.currency" type="text" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background" />
              </div>
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">Language</label>
                <select v-model="form.language" class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background">
                  <option value="en">English</option>
                  <option value="fr">French</option>
                </select>
              </div>
            </div>
          </div>
        </div>
      </form>

      <FormFixedFooter
        :left-label="t('common.buttons.cancel', 'Cancel')"
        :right-label="t('admin.organizations.create', 'Add organization')"
        right-loading-label="Creating…"
        :right-loading="loading"
        :right-disabled="loading || !form.organization_name?.trim() || !form.admin_email?.trim()"
        @left-click="router.push({ name: 'organizations-list' })"
        @right-click="submit"
      />
    </div>
  </div>
</template>
