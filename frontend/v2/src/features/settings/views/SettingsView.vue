<script setup lang="ts">
import { computed, provide, useTemplateRef } from 'vue'
import { FileText, LayoutGrid, Lock, Palette, Workflow } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { DocumentsTab } from '@/features/templates'
import { SETTINGS_ACTIONS } from '../actions'
import BrandTab from '../brand/BrandTab.vue'
import OverviewTab from '../overview/OverviewTab.vue'
import WorkflowsTab from '../workflows/WorkflowsTab.vue'

/** Agency settings (`settings?tab=`), for the agency administrator and owner. */
const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const TABS = [
  { name: 'overview', icon: LayoutGrid },
  { name: 'brand', icon: Palette },
  { name: 'documents', icon: FileText },
  { name: 'workflows', icon: Workflow },
] as const
type Tab = (typeof TABS)[number]['name']

/** In the URL, so a tab can be shared and survives a reload; anything unknown is Overview. */
const tab = computed<Tab>({
  get: () => TABS.find(({ name }) => name === route.query.tab)?.name ?? 'overview',
  set: (name) => void router.replace({ query: name === 'overview' ? {} : { tab: name } }),
})

const actions = useTemplateRef<HTMLElement>('actions')
provide(SETTINGS_ACTIONS, actions)

// The guard checks on arrival; a role can also be taken away while the page is open.
const refused = computed(() => !!auth.user && !auth.isAgencyAdmin)
</script>

<template>
  <Empty v-if="refused" class="border py-16" role="alert" data-testid="settings-no-access">
    <EmptyHeader>
      <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
        <Lock class="size-6" aria-hidden="true" />
      </EmptyMedia>
      <EmptyTitle class="text-base">{{ t('settings.noAccess.title') }}</EmptyTitle>
      <EmptyDescription>{{ t('settings.noAccess.description') }}</EmptyDescription>
    </EmptyHeader>
    <EmptyContent>
      <Button as-child variant="outline" shape="pill">
        <RouterLink :to="{ name: 'agency.home', params: { locale } }">
          {{ t('settings.noAccess.home') }}
        </RouterLink>
      </Button>
    </EmptyContent>
  </Empty>

  <div v-else class="grid grid-cols-1 gap-5 py-2">
    <header class="grid gap-1">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('settings.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('settings.description') }}</p>
    </header>

    <Tabs v-model="tab" class="min-w-0 gap-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <TabsList
          variant="pill"
          class="max-sm:w-full max-sm:overflow-x-auto"
          :aria-label="t('settings.tabs.label')"
        >
          <!-- 44px high on touch screens. -->
          <TabsTrigger
            v-for="{ name, icon } in TABS"
            :key="name"
            :value="name"
            class="min-h-11 px-4 max-sm:flex-1 sm:min-h-9"
            :data-testid="`settings-tab-${name}`"
          >
            <component :is="icon" aria-hidden="true" />
            {{ t(`settings.tabs.${name}`) }}
          </TabsTrigger>
        </TabsList>
        <div ref="actions" class="flex gap-2 max-sm:w-full max-sm:justify-end" />
      </div>

      <TabsContent
        v-for="{ name } in TABS"
        :key="name"
        :value="name"
        :data-testid="`settings-panel-${name}`"
      >
        <OverviewTab v-if="name === 'overview'" />
        <BrandTab v-else-if="name === 'brand'" />
        <DocumentsTab v-else-if="name === 'documents'" />
        <WorkflowsTab v-else />
      </TabsContent>
    </Tabs>
  </div>
</template>
