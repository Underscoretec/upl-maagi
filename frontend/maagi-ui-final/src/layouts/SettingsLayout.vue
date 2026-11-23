<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import { User, Palette, GitBranch, Hash } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useTranslation } from 'i18next-vue'

const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'

const route = useRoute()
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
      name: 'profile',
      label: t('common.settings.profile.label', 'Profile'),
      description: t('common.settings.profile.description', 'Manage your account and preferences'),
      icon: User,
      agencyOnly: false,
    },
    {
      id: 'branding',
      name: 'branding',
      label: t('common.settings.branding.label', 'Branding'),
      description: t('common.settings.branding.description', 'Logo, colors, and document branding'),
      icon: Palette,
      agencyOnly: true,
    },
    {
      id: 'workflows',
      name: 'workflow-settings',
      label: t('common.settings.workflows.label', 'Workflows'),
      description: t('common.settings.workflows.description', 'Optional stages for prospects, leases, and maintenance'),
      icon: GitBranch,
      agencyOnly: true,
    },
    {
      id: 'lease-numbering',
      name: 'lease-numbering-settings',
      label: t('common.settings.leaseNumbering.label', 'Lease Numbering'),
      description: t('common.settings.leaseNumbering.description', 'Template used to generate lease numbers'),
      icon: Hash,
      agencyOnly: true,
    },
  ]
  return showBrandSettings.value ? links : links.filter((l) => !l.agencyOnly)
})

function goTo(name: string) {
  router.push({ name })
}

function isActive(item: { name: string }) {
  return route.name === item.name
}
</script>

<template>
  <div class="p-8 min-h-screen">
    <div class="max-w-[1920px] mx-auto">
      <Breadcrumb :items="[{ label: t('common.settings.title', 'Settings'), to: { name: 'settings' } }]" />

      <div class="grid grid-cols-12 gap-6 mt-2">
        <!-- Left: persistent nav -->
        <aside
          class="col-span-12 lg:col-span-4 xl:col-span-3 h-fit bg-white border border-[#F1F5F9] rounded-[12px] shadow-[0_1px_2px_0_rgba(0,0,0,0.05),0_4px_6px_-1px_rgba(0,0,0,0.02)] overflow-hidden"
        >
          <nav class="p-1" aria-label="Settings sections">
            <ul class="space-y-0.5">
              <li v-for="item in settingsLinks" :key="item.id">
                <button
                  type="button"
                  @click="goTo(item.name)"
                  :aria-current="isActive(item) ? 'page' : undefined"
                  :class="[
                    'w-full flex items-center gap-4 px-4 py-3 rounded-lg text-left transition-colors focus:outline-none focus:ring-2 focus:ring-primary focus:ring-inset',
                    isActive(item)
                      ? 'bg-[#E8F0EE] text-primary'
                      : 'hover:bg-[#F8FAFC] text-[#0F172A]',
                  ]"
                >
                  <div
                    :class="[
                      'w-10 h-10 rounded-[10px] flex items-center justify-center shrink-0',
                      isActive(item) ? 'bg-primary text-white' : 'bg-[#E8F0EE] text-primary',
                    ]"
                    aria-hidden
                  >
                    <component
                      :is="item.icon"
                      class="w-5 h-5"
                      stroke-width="1.5"
                    />
                  </div>
                  <div class="flex-1 min-w-0">
                    <span class="block font-medium">{{ item.label }}</span>
                    <span class="block text-xs text-[#64748B] mt-0.5">{{ item.description }}</span>
                  </div>
                </button>
              </li>
            </ul>
          </nav>
        </aside>

        <!-- Right: current section content -->
        <main class="col-span-12 lg:col-span-8 xl:col-span-9 min-w-0">
          <router-view />
        </main>
      </div>
    </div>
  </div>
</template>
