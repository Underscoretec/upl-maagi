<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { getOrganization, updateOrganization, type OrganizationDetail, type UpdateOrganizationPayload } from '@/services/tenantApi'
import { useToast } from '@/composables/useToast'

const { t } = useTranslation()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const id = computed(() => route.params.id as string)
const loading = ref(true)
const saving = ref(false)
const error = ref<string | null>(null)
const form = ref<UpdateOrganizationPayload>({ name: '' })

onMounted(async () => {
  try {
    const org = await getOrganization(id.value)
    form.value = { name: org.name }
    if (org.company_info) form.value.company_info = org.company_info
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load organization'
  } finally {
    loading.value = false
  }
})

async function submit() {
  if (!form.value.name?.trim()) return
  saving.value = true
  try {
    await updateOrganization(id.value, { name: form.value.name.trim(), company_info: form.value.company_info, settings: form.value.settings })
    toast.success({ key: 'toasts.organizationUpdated', fallback: 'Organization updated' })
    router.push({ name: 'organizations-detail', params: { id: id.value } })
  } catch (e) {
    toast.error({ key: 'toasts.organizationUpdateFailed', fallback: (e as Error)?.message ?? 'Failed to update' })
  } finally {
    saving.value = false
  }
}

const breadcrumbItems = computed(() => [
  { label: t('admin.organizations.navLabel', 'Organizations'), to: { name: 'organizations-list' } },
  { label: t('admin.organizations.edit', 'Edit organization'), to: { name: 'organizations-detail', params: { id: id.value } } },
  { label: t('admin.organizations.edit', 'Edit organization'), path: '' },
])
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('admin.organizations.edit', 'Edit organization')"
      :description="t('admin.organizations.editSubtitle', 'Update organization details.')"
      :breadcrumbs="breadcrumbItems"
    />

    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 dark:bg-red-950/30 p-4 text-sm text-red-800 dark:text-red-200 mb-6">
      {{ error }}
    </div>

    <div v-else class="max-w-2xl pb-32">
      <form @submit.prevent="submit" class="space-y-0">
        <div class="rounded-lg border border-border bg-card overflow-hidden">
          <div class="px-6 py-5">
            <div class="grid grid-cols-1 gap-5">
              <div>
                <label class="block text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1.5">{{ t('admin.organizations.name', 'Name') }} *</label>
                <input
                  v-model="form.name"
                  type="text"
                  required
                  class="w-full h-10 px-3 py-2 border border-border rounded-lg text-sm text-foreground bg-background"
                />
              </div>
            </div>
          </div>
        </div>
      </form>

      <FormFixedFooter
        :left-label="t('admin.organizations.backToDetail', 'Back to details')"
        :right-label="t('common.buttons.save', 'Save')"
        right-loading-label="Saving…"
        :right-loading="saving"
        :right-disabled="saving || !form.name?.trim()"
        @left-click="router.push({ name: 'organizations-detail', params: { id: id } })"
        @right-click="submit"
      />
    </div>
  </div>
</template>
