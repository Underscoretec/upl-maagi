<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('owner.advances.page.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ t('owner.advances.page.subtitle') }}</p>
    </div>

    <!-- Tabs -->
    <div class="mb-6 border-b border-gray-200">
      <nav class="-mb-px flex gap-6" role="tablist" :aria-label="t('owner.advances.page.title')">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.value"
          class="whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium"
          :class="
            activeTab === tab.value
              ? 'border-primary-600 text-primary-600'
              : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
          "
          :data-testid="`tab-${tab.value}`"
          @click="setTab(tab.value)"
        >
          {{ tab.label }}
          <span
            v-if="tab.count"
            class="ml-2 rounded-full px-2 py-0.5 text-xs font-semibold"
            :class="activeTab === tab.value ? 'bg-primary-100 text-primary-700' : 'bg-gray-100 text-gray-600'"
            :title="tab.countHint"
            :data-testid="`tab-${tab.value}-count`"
          >
            {{ tab.count }}
          </span>
        </button>
      </nav>
    </div>

    <AdvancesTab v-if="activeTab === 'advances'" @changed="loadCounts" />
    <UnderReviewTab v-else @changed="loadCounts" />
  </div>
</template>

<script setup lang="ts">
/**
 * Owner advances and lines under review, one page with a tab each. The old
 * /financial/under-review address opens the review tab.
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ownerAdvanceApi } from '@/services/ownerAdvanceApi'
import { reviewItemApi } from '@/services/reviewItemApi'
import AdvancesTab from '@/features/financial/components/advances/AdvancesTab.vue'
import UnderReviewTab from '@/features/financial/components/review/UnderReviewTab.vue'

type Tab = 'advances' | 'review'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const activeTab = computed<Tab>(() => (route.query.tab === 'review' ? 'review' : 'advances'))
const requestedCount = ref(0)
const openReviewCount = ref(0)

const tabs = computed(() => [
  {
    value: 'advances' as Tab,
    label: t('owner.advances.page.tabs.advances'),
    count: requestedCount.value,
    countHint: t('owner.advances.page.tabs.awaitingDecision'),
  },
  {
    value: 'review' as Tab,
    label: t('owner.advances.page.tabs.review'),
    count: openReviewCount.value,
    countHint: t('owner.advances.page.tabs.openLines'),
  },
])

function setTab(tab: Tab) {
  if (tab === activeTab.value) return
  router.replace({ query: { ...route.query, tab: tab === 'advances' ? undefined : tab } })
}

async function loadCounts() {
  const [requested, review] = await Promise.allSettled([
    ownerAdvanceApi.listAll({ status: 'requested', page: 1, limit: 1 }),
    reviewItemApi.list({ status: 'open', page: 1, limit: 1 }),
  ])
  requestedCount.value = requested.status === 'fulfilled' ? requested.value.total : 0
  openReviewCount.value = review.status === 'fulfilled' ? review.value.total : 0
}

onMounted(loadCounts)
</script>
