<script setup lang="ts">
import { Check, Copy } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

/** An identifier (owner code, property code…) shown as "# P-EHND6" with a copy button. */
const props = defineProps<{ value: string }>()

const { t } = useI18n()
const { copy, copied } = useClipboard({ legacy: true, copiedDuring: 1500 })
</script>

<template>
  <button
    type="button"
    class="inline-flex h-6 items-center gap-1.5 rounded-md bg-muted px-2 font-mono text-xs text-foreground transition-colors hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    :aria-label="t('common.copy.label', { value: props.value })"
    :title="t('common.copy.label', { value: props.value })"
    @click.stop="copy(props.value)"
  >
    <span aria-hidden="true" class="text-muted-foreground">#</span>
    {{ props.value }}
    <Check v-if="copied" class="size-3.5 text-success" aria-hidden="true" />
    <Copy v-else class="size-3.5 text-muted-foreground" aria-hidden="true" />
    <span class="sr-only" aria-live="polite">{{ copied ? t('common.copy.copied') : '' }}</span>
  </button>
</template>
