<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import PartyPanel from '../components/PartyPanel.vue'
import StaffPanel from '../components/StaffPanel.vue'

/** Operations → Team and invitations: staff, owners, renters and vendors. */
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const TABS = ['staff', 'owners', 'renters', 'vendors'] as const
type Tab = (typeof TABS)[number]

/** The open tab puts its toolbar here, beside the tab bar, and its figures above. */
const actions = shallowRef<HTMLElement | null>(null)
const summary = shallowRef<HTMLElement | null>(null)

/** In the URL (?tab=owners), as the old app's links were. */
const tab = computed<Tab>({
  get: () => TABS.find((name) => name === route.query.tab) ?? 'staff',
  // Another tab starts clean: its filters and page are its own.
  set: (name) => void router.replace({ query: name === 'staff' ? {} : { tab: name } }),
})
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2">
    <!-- Not shown, but the page keeps its heading for screen readers. -->
    <h1 class="sr-only">{{ t('team.title') }}</h1>

    <div ref="summary" class="empty:hidden" />

    <Tabs v-model="tab" class="min-w-0 gap-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <TabsList
          class="max-w-full justify-start overflow-x-auto overflow-y-hidden [scrollbar-width:none]"
          :aria-label="t('team.tabs.label')"
        >
          <TabsTrigger v-for="name in TABS" :key="name" :value="name" :data-testid="`tab-${name}`">
            {{ t(`team.tabs.${name}`) }}
          </TabsTrigger>
        </TabsList>
        <div ref="actions" class="ml-auto min-w-0" />
      </div>
      <TabsContent value="staff"><StaffPanel :actions="actions" :summary="summary" /></TabsContent>
      <TabsContent value="owners"><PartyPanel party="owner" :actions="actions" /></TabsContent>
      <TabsContent value="renters"><PartyPanel party="renter" :actions="actions" /></TabsContent>
      <TabsContent value="vendors"><PartyPanel party="vendor" :actions="actions" /></TabsContent>
    </Tabs>
  </div>
</template>
