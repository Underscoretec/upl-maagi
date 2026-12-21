<!--
  OwnerStatementPreviewView — full-page statement preview for one owner, opened
  from Finance › Statements › Owners (?start=&end= as YYYY-MM-DD).
-->
<template>
  <PermissionGuard requires-permission="agency_financials:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <div class="mb-6 flex items-center gap-4">
          <button type="button" class="text-gray-400 hover:text-gray-600" :aria-label="t('ownerStatements.preview.back')" @click="router.back()">
            <ArrowLeftIcon class="h-6 w-6" />
          </button>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ ownerName || t('ownerStatements.preview.title') }}</h1>
            <p class="text-sm text-gray-600">{{ t('ownerStatements.preview.title') }}</p>
          </div>
        </div>
        <OwnerStatementPreview
          :owner-id="ownerId"
          :initial-start="typeof route.query.start === 'string' ? route.query.start : undefined"
          :initial-end="typeof route.query.end === 'string' ? route.query.end : undefined"
          autoload
          @range="syncQuery"
        />
      </div>
    </div>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import OwnerStatementPreview from '@/features/owners/components/statements/OwnerStatementPreview.vue'
import { useOwnerStore } from '@/stores/owner'
import type { PreviewRange } from '@/services/ownerStatementsService'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const ownerStore = useOwnerStore()
const ownerId = computed(() => String(route.params.id))
const ownerName = ref('')

function syncQuery(range: PreviewRange) {
  router.replace({ query: { ...route.query, start: range.start, end: range.end } })
}

onMounted(async () => {
  const owner = await ownerStore.getOwnerById(ownerId.value)
  if (owner) ownerName.value = titledPartyName(owner, t)
})
</script>
