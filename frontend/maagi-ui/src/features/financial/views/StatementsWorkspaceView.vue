<!--
  StatementsWorkspaceView — Finance › Statements, one tab per party:
  Owners (each month's owner statements: generate, review, send) and Renters
  (each active lease's account statement). The two are different documents
  with different actions, so there is no combined "All" list.
  See docs/proposals/agency/owner-statement-generation.md.
-->
<template>
  <PermissionGuard requires-permission="agency_financials:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <div class="mb-8">
          <h1 class="text-3xl font-bold text-gray-900">{{ t('statements.workspace.title') }}</h1>
          <p class="mt-2 text-gray-600">{{ t('statements.workspace.subtitle') }}</p>
        </div>

        <div class="mb-6 border-b border-gray-200">
          <nav class="-mb-px flex gap-6" aria-label="Tabs" role="tablist">
            <button
              v-for="tab in tabs"
              :key="tab.value"
              type="button"
              role="tab"
              :aria-selected="activeTab === tab.value"
              :data-testid="`statements-tab-${tab.value}`"
              class="whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium"
              :class="activeTab === tab.value
                ? 'border-primary-600 text-primary-600'
                : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'"
              @click="setTab(tab.value)"
            >
              {{ tab.label }}
            </button>
          </nav>
        </div>

        <OwnerStatementsMonth v-if="activeTab === 'owner'" />
        <RenterStatementsList v-else />
      </div>
    </div>

    <template #fallback>
      <div class="flex min-h-screen items-center justify-center bg-gray-50 px-4">
        <p class="text-gray-600">{{ t('errors.accessDenied', 'Access denied') }}</p>
      </div>
    </template>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import OwnerStatementsMonth from '@/features/owners/components/statements/OwnerStatementsMonth.vue'
import RenterStatementsList from '@/features/financial/components/RenterStatementsList.vue'

type TabValue = 'owner' | 'renter'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// ?tab=renter opens Renters; anything else (including the retired "all") opens Owners.
function tabFromRoute(): TabValue {
  return route.query.tab === 'renter' ? 'renter' : 'owner'
}
const activeTab = ref<TabValue>(tabFromRoute())
watch(() => route.query.tab, () => { activeTab.value = tabFromRoute() })

const tabs = computed(() => [
  { value: 'owner' as TabValue, label: t('statements.workspace.tabs.owners') },
  { value: 'renter' as TabValue, label: t('statements.workspace.tabs.renters') },
])

function setTab(tab: TabValue) {
  activeTab.value = tab
  router.replace({ query: { ...route.query, tab } })
}
</script>
