<script setup lang="ts">
import { ChevronRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { agencyRouteName, sectionPages, type NavPage, type NavSection } from '../navigation'

defineProps<{ sections: NavSection[] }>()

const { t } = useI18n()
const route = useRoute()
const { state, isMobile } = useSidebar()

// A page outside the menu (owners/new) lights up the entry it belongs to.
const isActive = (page: NavPage) => (route.meta.navRoute ?? route.name) === agencyRouteName(page)
const sectionActive = (section: NavSection) => sectionPages(section).some(isActive)
const label = (section: NavSection) => t(`agency.nav.sections.${section.id}`)
</script>

<template>
  <!-- Spacing from the mockup: 36px rows, 4px apart; pages highlighted across the full width. -->
  <SidebarMenu class="gap-1">
    <template v-for="section in sections" :key="section.id">
      <!-- A single page: a plain link. -->
      <SidebarMenuItem v-if="section.page">
        <SidebarMenuButton
          as-child
          class="h-9"
          :tooltip="label(section)"
          :is-active="isActive(section.page)"
        >
          <RouterLink :to="{ name: agencyRouteName(section.page) }">
            <component :is="section.icon" />
            <span>{{ label(section) }}</span>
          </RouterLink>
        </SidebarMenuButton>
      </SidebarMenuItem>

      <!-- Collapsed to icons: the group's pages open in a menu beside the icon. -->
      <SidebarMenuItem v-else-if="state === 'collapsed' && !isMobile">
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <SidebarMenuButton :tooltip="label(section)" :is-active="sectionActive(section)">
              <component :is="section.icon" />
              <span>{{ label(section) }}</span>
            </SidebarMenuButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent side="right" align="start" class="min-w-48">
            <DropdownMenuLabel>{{ label(section) }}</DropdownMenuLabel>
            <DropdownMenuItem v-for="page in section.pages" :key="page.id" as-child>
              <RouterLink
                :to="{ name: agencyRouteName(page) }"
                :aria-current="isActive(page) ? 'page' : undefined"
                :class="isActive(page) && 'font-medium text-sidebar-accent-foreground'"
              >
                {{ t(`agency.nav.pages.${page.id}`) }}
              </RouterLink>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>

      <!-- Expanded: a collapsible group, open when it holds the current page. -->
      <Collapsible v-else as-child :default-open="sectionActive(section)" class="group/collapsible">
        <SidebarMenuItem>
          <CollapsibleTrigger as-child>
            <SidebarMenuButton class="h-9" :tooltip="label(section)">
              <component :is="section.icon" />
              <span>{{ label(section) }}</span>
              <ChevronRight
                class="ml-auto transition-transform duration-200 group-data-[state=open]/collapsible:rotate-90"
              />
            </SidebarMenuButton>
          </CollapsibleTrigger>
          <CollapsibleContent>
            <!-- Full width, text lined up with the section's label (icon + gap = pl-8). -->
            <SidebarMenuSub class="mx-0 mt-1 translate-x-0 border-l-0 px-0">
              <SidebarMenuSubItem v-for="page in section.pages" :key="page.id">
                <SidebarMenuSubButton
                  as-child
                  class="h-9 translate-x-0 pl-8"
                  :is-active="isActive(page)"
                >
                  <RouterLink
                    :to="{ name: agencyRouteName(page) }"
                    :aria-current="isActive(page) ? 'page' : undefined"
                  >
                    <span>{{ t(`agency.nav.pages.${page.id}`) }}</span>
                  </RouterLink>
                </SidebarMenuSubButton>
              </SidebarMenuSubItem>
            </SidebarMenuSub>
          </CollapsibleContent>
        </SidebarMenuItem>
      </Collapsible>
    </template>
  </SidebarMenu>
</template>
