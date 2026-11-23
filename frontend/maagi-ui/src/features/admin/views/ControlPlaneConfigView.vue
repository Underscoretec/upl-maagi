<template>
  <div class="min-h-screen bg-gray-50" data-testid="control-plane-config">
    <!-- Header -->
    <div class="border-b border-gray-200 bg-white shadow-sm">
      <div class="mx-auto max-w-7xl px-4 py-5 sm:px-6 lg:px-8">
        <div class="flex items-center gap-3">
          <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-primary-600 text-white">
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" d="M7.84 1.804A1 1 0 0 1 8.82 1h2.36a1 1 0 0 1 .98.804l.331 1.652a6.993 6.993 0 0 1 1.929 1.115l1.598-.54a1 1 0 0 1 1.186.447l1.18 2.044a1 1 0 0 1-.205 1.251l-1.267 1.113a7.047 7.047 0 0 1 0 2.228l1.267 1.113a1 1 0 0 1 .206 1.25l-1.18 2.045a1 1 0 0 1-1.187.447l-1.598-.54a6.993 6.993 0 0 1-1.929 1.115l-.33 1.652a1 1 0 0 1-.98.804H8.82a1 1 0 0 1-.98-.804l-.331-1.652a6.993 6.993 0 0 1-1.929-1.115l-1.598.54a1 1 0 0 1-1.186-.447l-1.18-2.044a1 1 0 0 1 .205-1.251l1.267-1.114a7.05 7.05 0 0 1 0-2.227L1.33 7.998a1 1 0 0 1-.206-1.25l1.18-2.045a1 1 0 0 1 1.187-.447l1.598.54A6.992 6.992 0 0 1 7.51 3.456l.33-1.652ZM10 13a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z" clip-rule="evenodd" /></svg>
          </span>
          <div>
            <h1 class="text-xl font-semibold text-gray-900">{{ t('admin.config.title') }}</h1>
            <p class="mt-0.5 max-w-3xl text-sm text-gray-500">{{ t('admin.config.subtitle') }}</p>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-5 border-b border-gray-200">
          <nav class="-mb-px flex gap-6" aria-label="Configuration tabs">
            <button
              v-for="tab in tabs"
              :key="tab.id"
              type="button"
              :data-testid="`config-tab-${tab.id}`"
              class="whitespace-nowrap border-b-2 px-1 pb-3 text-sm font-medium"
              :class="activeTab === tab.id
                ? 'border-primary-600 text-primary-700'
                : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'"
              :aria-current="activeTab === tab.id ? 'page' : undefined"
              @click="setTab(tab.id)"
            >{{ t(tab.labelKey) }}</button>
          </nav>
        </div>
      </div>
    </div>

    <div class="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
      <PlatformKnobsPanel v-show="activeTab === 'platform'" />
      <CountryProfilesPanel v-show="activeTab === 'countries'" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import PlatformKnobsPanel from '@/features/admin/components/PlatformKnobsPanel.vue'
import CountryProfilesPanel from '@/features/admin/components/CountryProfilesPanel.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

type TabId = 'platform' | 'countries'
const tabs: { id: TabId; labelKey: string }[] = [
  { id: 'platform', labelKey: 'admin.config.tabs.platform' },
  { id: 'countries', labelKey: 'admin.config.tabs.countries' },
]

const activeTab = ref<TabId>('platform')

function setTab(id: TabId) {
  activeTab.value = id
  router.replace({ query: { ...route.query, tab: id } }).catch(() => {})
}

onMounted(() => {
  const q = route.query.tab
  if (q === 'countries' || q === 'platform') activeTab.value = q
})
</script>
