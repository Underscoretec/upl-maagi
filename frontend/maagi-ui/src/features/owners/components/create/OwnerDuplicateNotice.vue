<template>
  <div
    v-if="matches.length"
    class="mt-2 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
    role="status"
    :data-testid="`owner-duplicate-${kind}`"
  >
    <ExclamationTriangleIcon class="mt-0.5 h-5 w-5 flex-none text-amber-600" aria-hidden="true" />
    <div class="min-w-0">
      <p class="font-medium">{{ t('owner.create.wizard.duplicates.title') }}</p>
      <p class="mt-0.5">
        {{ t(`owner.create.wizard.duplicates.${kind}`) }}
      </p>
      <ul class="mt-1 space-y-0.5">
        <li v-for="m in matches" :key="m.id">
          <router-link
            :to="{ name: 'owners-detail', params: { id: m.id } }"
            target="_blank"
            rel="noopener"
            class="font-medium text-primary-700 underline hover:text-primary-800"
            :data-testid="`owner-duplicate-link-${m.id}`"
          >
            {{ t('owner.create.wizard.duplicates.open', { name: m.name }) }}
          </router-link>
        </li>
      </ul>
      <p class="mt-1 text-xs text-amber-800">{{ t('owner.create.wizard.duplicates.note') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import type { DuplicateMatch } from '../../composables/useOwnerDuplicates'

defineProps<{ matches: DuplicateMatch[]; kind: 'email' | 'phone' }>()
const { t } = useI18n()
</script>
