<script setup lang="ts">
import { Check, Copy } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

/** An identifier (owner code, property code…) shown as "# P-EHND6" with a copy button. */
const props = withDefaults(defineProps<{ value: string; tone?: 'default' | 'info' }>(), {
  tone: 'default',
})

const { t } = useI18n()
const { copy, copied } = useClipboard({ legacy: true, copiedDuring: 1500 })
</script>

<template>
  <button
    type="button"
    class="inline-flex h-6 items-center gap-1.5 rounded-md px-2 font-mono text-xs transition-colors focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    :class="
      tone === 'info'
        ? 'bg-tag-info text-tag-info-foreground hover:bg-tag-info/80'
        : 'bg-muted text-foreground hover:bg-accent'
    "
    :aria-label="t('common.copy.label', { value: props.value })"
    :title="t('common.copy.label', { value: props.value })"
    @click.stop="copy(props.value)"
  >
    <span aria-hidden="true" :class="tone === 'info' ? 'opacity-70' : 'text-muted-foreground'"
      >#</span
    >
    {{ props.value }}
    <Check v-if="copied" class="size-3.5 text-success" aria-hidden="true" />
    <Copy
      v-else
      class="size-3.5"
      :class="tone === 'info' ? 'opacity-70' : 'text-muted-foreground'"
      aria-hidden="true"
    />
    <span class="sr-only" aria-live="polite">{{ copied ? t('common.copy.copied') : '' }}</span>
  </button>
</template>
