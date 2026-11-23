<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import PageHeader from '@/components/ui/PageHeader.vue'
import { User, Palette, ChevronRight } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useTranslation } from 'i18next-vue'

const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'

const router = useRouter()
const authStore = useAuthStore()
const { isAgencyRole } = useRolePermissions()
const { t } = useTranslation()

const showBrandSettings = computed(() => {
  const user = authStore.user
  if (!user) return false
  const tenantId = user.tenantId ?? (user as { tenant_id?: string }).tenant_id ?? ''
  if (!tenantId) return false
  if (String(tenantId).toLowerCase() === SYSTEM_TENANT_ID.toLowerCase()) return false
  return isAgencyRole.value
})

const settingsLinks = computed(() => {
  const links = [
    {
      id: 'profile',
      label: t('common.settings.profile.label', 'Profile'),
      description: t('common.settings.profile.description', 'Manage your account and preferences'),
      icon: User,
      route: { name: 'profile' },
    },
    {
      id: 'branding',
      label: t('common.settings.branding.label', 'Branding'),
      description: t('common.settings.branding.description', 'Logo, colors, and document branding'),
      icon: Palette,
      route: { name: 'branding' },
    },
  ]
  return showBrandSettings.value ? links : links.filter((l) => l.id !== 'branding')
})

function goTo(route: { name: string }) {
  router.push(route)
}
</script>

<template>
  <div class="">
    <div class="max-w-[1920px] mx-auto">
      <PageHeader
        :title="t('common.settings.title', 'Settings')"
        :description="t('common.settings.subtitle', 'Manage your account and branding')"
        :breadcrumbs="[{ label: t('common.settings.title', 'Settings') }]"
      />

      <div class="grid grid-cols-12 gap-6">
        <div
          class="col-span-12 md:col-span-8 lg:col-span-6 bg-white border border-zinc-100 rounded-xl shadow-sm overflow-hidden"
        >
          <ul class="divide-y divide-zinc-100">
            <li v-for="item in settingsLinks" :key="item.id">
              <button
                type="button"
                @click="goTo(item.route)"
                class="w-full flex items-center gap-4 px-6 py-4 text-left hover:bg-zinc-50 transition-colors focus:outline-none focus:ring-2 focus:ring-primary focus:ring-inset"
              >
                <div
                  class="w-10 h-10 rounded-xl bg-primary-50 flex items-center justify-center shrink-0"
                  aria-hidden
                >
                  <component
                    :is="item.icon"
                    class="w-5 h-5 text-primary"
                    stroke-width="1.5"
                  />
                </div>
                <div class="flex-1 min-w-0">
                  <span class="block font-medium text-zinc-900">{{ item.label }}</span>
                  <span class="block text-sm text-zinc-500 mt-0.5">{{ item.description }}</span>
                </div>
                <ChevronRight class="w-5 h-5 text-zinc-400 shrink-0" aria-hidden />
              </button>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>
