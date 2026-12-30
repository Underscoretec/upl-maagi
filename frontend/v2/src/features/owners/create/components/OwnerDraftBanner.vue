<script setup lang="ts">
import { computed } from 'vue'
import { FileClock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { formatRelativeTime } from '@/lib/format'

/** An unfinished owner saved on this device: resume it or throw it away. */
const props = defineProps<{ savedAt: string }>()
const emit = defineEmits<{ resume: []; discard: [] }>()

const { t, locale } = useI18n()
const when = computed(() => formatRelativeTime(props.savedAt, locale.value))
</script>

<template>
  <Alert data-testid="owner-draft-banner">
    <FileClock />
    <AlertTitle>{{ t('owners.wizard.draft.title') }}</AlertTitle>
    <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
      <span>{{ t('owners.wizard.draft.body', { when }) }}</span>
      <span class="flex gap-2">
        <Button type="button" variant="outline" size="sm" data-testid="owner-draft-discard" @click="emit('discard')">
          {{ t('owners.wizard.draft.discard') }}
        </Button>
        <Button type="button" size="sm" data-testid="owner-draft-resume" @click="emit('resume')">
          {{ t('owners.wizard.draft.resume') }}
        </Button>
      </span>
    </AlertDescription>
  </Alert>
</template>
