<template>
  <DsDialog :open="!!outcome" :close-label="t('common.close')" :title="title" testid="owner-bulk-result" @close="emit('close')">
    <div v-if="outcome" class="space-y-4 text-sm" data-testid="bulk-result">
      <p class="text-base font-semibold text-gray-900" data-testid="bulk-result-summary">
        {{ t('ownerDirectory.result.summary', { done: outcome.succeeded.length, skipped: outcome.skipped.length, failed: outcome.failed.length }) }}
      </p>
      <section v-if="outcome.skipped.length" data-testid="bulk-result-skipped">
        <h3 class="font-semibold text-gray-900">{{ t('ownerDirectory.result.skipped', { count: outcome.skipped.length }) }}</h3>
        <ul class="mt-1 space-y-0.5 text-gray-700">
          <li v-for="s in outcome.skipped" :key="s.owner.id" class="break-words">{{ nameOf(s.owner) }} · {{ t(`ownerDirectory.reasons.${s.reason}`) }}</li>
        </ul>
      </section>
      <section v-if="outcome.failed.length" data-testid="bulk-result-failed">
        <h3 class="font-semibold text-red-700">{{ t('ownerDirectory.result.failed', { count: outcome.failed.length }) }}</h3>
        <ul class="mt-1 space-y-0.5 text-gray-700">
          <li v-for="s in outcome.failed" :key="s.owner.id" class="break-words">{{ nameOf(s.owner) }} · {{ t(`ownerDirectory.reasons.${s.reason}`) }}</li>
        </ul>
        <p class="mt-2 text-gray-500">{{ t('ownerDirectory.result.keptSelected') }}</p>
      </section>
    </div>
    <template #footer>
      <DsButton data-testid="bulk-result-close" @click="emit('close')">{{ t('common.close') }}</DsButton>
    </template>
  </DsDialog>
</template>

<script setup lang="ts">
/** What a bulk action did: succeeded, skipped (with the reason) and failed (kept selected). */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ownerDisplayName } from '@/shared/utils/ownerIdentity'
import type { BulkOutcome } from '../../composables/useOwnerBulkActions'
import type { DirectoryOwner } from '../../utils/ownerDirectory'
import { DsButton, DsDialog } from '@/shared/components/ds'

const props = defineProps<{ outcome: BulkOutcome | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const { t } = useI18n()
const title = computed(() => (props.outcome ? t(`ownerDirectory.result.title.${props.outcome.action}`) : ''))
const nameOf = (o: DirectoryOwner) => ownerDisplayName(o)
</script>
