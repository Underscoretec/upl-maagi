<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  SidebarSeparator,
} from '@/components/ui/sidebar'
import { useAuthStore } from '@/features/auth/store'
import { AGENCY_NAV, AGENCY_NAV_FOOTER, visibleNav } from '../navigation'
import AgencyNavMain from './AgencyNavMain.vue'
import AgencyNavUser from './AgencyNavUser.vue'

const { t } = useI18n()
const auth = useAuthStore()

const agencyName = computed(() => auth.user?.agencyName || t('common.appName'))
const sections = computed(() => visibleNav(AGENCY_NAV, auth.can))
const footer = computed(() => visibleNav(AGENCY_NAV_FOOTER, auth.can))
</script>

<template>
  <!-- shadcn sidebar-07: floating, collapses to an icon rail (⌘B / Ctrl+B). -->
  <Sidebar collapsible="icon" variant="floating" :aria-label="t('agency.nav.label')">
    <SidebarHeader>
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton size="lg" as-child :tooltip="agencyName">
            <RouterLink :to="{ name: 'agency.home' }">
              <span
                class="flex aspect-square size-8 items-center justify-center rounded-lg bg-primary font-semibold text-primary-foreground"
                aria-hidden="true"
              >
                {{ agencyName.charAt(0).toUpperCase() }}
              </span>
              <span class="truncate text-base font-semibold" data-testid="agency-name">
                {{ agencyName }}
              </span>
            </RouterLink>
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    </SidebarHeader>

    <SidebarContent>
      <SidebarGroup>
        <AgencyNavMain :sections="sections" />
      </SidebarGroup>
      <SidebarGroup class="mt-auto">
        <AgencyNavMain :sections="footer" />
      </SidebarGroup>
    </SidebarContent>

    <SidebarSeparator class="mx-3 data-[orientation=horizontal]:w-auto" />
    <SidebarFooter>
      <AgencyNavUser />
    </SidebarFooter>
    <SidebarRail />
  </Sidebar>
</template>
