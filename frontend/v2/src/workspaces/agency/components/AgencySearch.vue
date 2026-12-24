<script setup lang="ts">
import { computed } from 'vue'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { useAuthStore } from '@/features/auth/store'
import {
  AGENCY_NAV,
  AGENCY_NAV_FOOTER,
  agencyRouteName,
  sectionPages,
  visibleNav,
  type NavPage,
} from '../navigation'

/**
 * ⌘K / Ctrl+K: jump to any page the user may open. Searching owners,
 * properties and engagements joins here once their APIs exist.
 */
const open = defineModel<boolean>('open', { default: false })

const { t } = useI18n()
const router = useRouter()
const auth = useAuthStore()

const groups = computed(() =>
  visibleNav([...AGENCY_NAV, ...AGENCY_NAV_FOOTER], auth.can, auth.isAgencyAdmin).map((section) => ({
    id: section.id,
    icon: section.icon,
    pages: sectionPages(section),
  })),
)

useEventListener('keydown', (event: KeyboardEvent) => {
  if (event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey)) {
    event.preventDefault()
    open.value = !open.value
  }
})

function go(page: NavPage) {
  open.value = false
  void router.push({ name: agencyRouteName(page) })
}
</script>

<template>
  <CommandDialog
    v-model:open="open"
    :title="t('agency.search.title')"
    :description="t('agency.search.description')"
  >
    <CommandInput :placeholder="t('agency.search.placeholder')" />
    <CommandList>
      <CommandEmpty>{{ t('agency.search.empty') }}</CommandEmpty>
      <CommandGroup
        v-for="group in groups"
        :key="group.id"
        :heading="t(`agency.nav.sections.${group.id}`)"
      >
        <CommandItem
          v-for="page in group.pages"
          :key="page.id"
          :value="`${t(`agency.nav.sections.${group.id}`)} ${t(`agency.nav.pages.${page.id}`)}`"
          @select="go(page)"
        >
          <component :is="group.icon" />
          {{ t(`agency.nav.pages.${page.id}`) }}
        </CommandItem>
      </CommandGroup>
    </CommandList>
  </CommandDialog>
</template>
