<script setup lang="ts">
import { Check, Copy } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

/** An icon-only copy button for a value shown next to it (email, phone…). */
const props = defineProps<{ value: string }>()

const { t } = useI18n()
const { copy, copied } = useClipboard({ legacy: true, copiedDuring: 1500 })
</script>

<template>
  <button
    type="button"
    class="inline-grid size-6 shrink-0 place-items-center rounded-md border text-muted-foreground transition-colors hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    :aria-label="t('common.copy.label', { value: props.value })"
    :title="t('common.copy.label', { value: props.value })"
    @click.stop="copy(props.value)"
  >
    <Check v-if="copied" class="size-3.5 text-success" aria-hidden="true" />
    <Copy v-else class="size-3.5" aria-hidden="true" />
    <span class="sr-only" aria-live="polite">{{ copied ? t('common.copy.copied') : '' }}</span>
  </button>
</template>
