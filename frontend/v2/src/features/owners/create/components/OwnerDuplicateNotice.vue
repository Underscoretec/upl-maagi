<script setup lang="ts">
import { ExternalLink, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import type { DuplicateMatch } from '../composables/useOwnerDuplicates'

/**
 * Another owner of the agency already uses this email or phone (maagi-ui's
 * OwnerDuplicateNotice). A reminder only: the owner can still be created.
 * The match opens in a new tab so the wizard keeps what was typed.
 */
defineProps<{ kind: 'email' | 'phone'; matches: DuplicateMatch[] }>()

const { t } = useI18n()
const router = useRouter()
const href = (id: string) => router.resolve({ name: 'agency.owners.detail', params: { id } }).href
</script>

<template>
  <Alert v-if="matches.length" :data-testid="`owner-duplicate-${kind}`">
    <Users />
    <AlertTitle>{{ t('owners.wizard.duplicates.title') }}</AlertTitle>
    <AlertDescription class="grid gap-1.5">
      <p>{{ t(`owners.wizard.duplicates.${kind}`) }}</p>
      <ul class="grid gap-1">
        <li v-for="match in matches" :key="match.id">
          <a
            :href="href(match.id)"
            target="_blank"
            rel="noopener"
            class="inline-flex items-center gap-1 font-medium text-foreground underline-offset-4 hover:underline"
          >
            {{ t('owners.wizard.duplicates.open', { name: match.name }) }}
            <ExternalLink class="size-3.5" aria-hidden="true" />
            <span class="sr-only">{{ t('owners.wizard.duplicates.newTab') }}</span>
          </a>
        </li>
      </ul>
      <p class="text-xs">{{ t('owners.wizard.duplicates.note') }}</p>
    </AlertDescription>
  </Alert>
</template>
