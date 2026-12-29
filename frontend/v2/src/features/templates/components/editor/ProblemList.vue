<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import type { TemplateProblem } from '../../render/safety'

/** What the backend would refuse when making a document (screen state, not a result). */
defineProps<{ problems: TemplateProblem[] }>()
const { t } = useI18n()

function describe(problem: TemplateProblem): string {
  switch (problem.kind) {
    case 'braces':
      return t('templates.problems.braces', { open: problem.open, close: problem.close })
    case 'unclosedTag':
      return t('templates.problems.unclosedTag', { tag: `<${problem.tag}>` })
    case 'blockedText':
      return t('templates.problems.blockedText', { text: problem.text })
    case 'blockedHelper':
      return t('templates.problems.blockedHelper', { helper: problem.helper })
  }
}
</script>

<template>
  <Alert v-if="problems.length" variant="destructive" data-testid="template-problems">
    <CircleAlert />
    <AlertTitle>{{ t('templates.problems.title') }}</AlertTitle>
    <AlertDescription>
      <ul class="list-disc pl-4">
        <li v-for="(problem, index) in problems" :key="index" class="break-words">
          {{ describe(problem) }}
        </li>
      </ul>
    </AlertDescription>
  </Alert>
</template>
