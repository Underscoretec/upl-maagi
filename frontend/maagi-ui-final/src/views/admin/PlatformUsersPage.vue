<script setup lang="ts">
import { useTranslation } from 'i18next-vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useRouter } from 'vue-router'

const { t } = useTranslation()
const router = useRouter()

const breadcrumbItems = [
  { label: 'Users', path: '' },
]
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="$t('users.title')"
      description="Platform user management. View and manage users across organizations."
      :breadcrumbs="breadcrumbItems"
    />
    <div class="rounded-lg border border-border bg-card p-8 text-center">
      <p class="text-muted-foreground mb-4">
        Cross-tenant user list and management can be wired here (e.g. GET /api/v1/users). For now use Roles to manage permissions.
      </p>
      <button
        type="button"
        class="text-sm font-medium text-primary hover:underline"
        @click="router.push({ name: 'roles-list' })"
      >
        {{ t('admin.roles.navLabel', 'Roles') }} →
      </button>
    </div>
  </div>
</template>
