<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'

/**
 * A party code (renter, owner) shown as a chip under a name: clicking it
 * copies the code. Same look as the Renters list.
 */
const props = defineProps<{ code: string }>()

const { t } = useI18n()
const toast = useToast()

async function copy() {
  try {
    await navigator.clipboard.writeText(props.code)
    toast.success(t('common.copiedToClipboard'))
  } catch {
    toast.error(t('common.copyFailed'))
  }
}
</script>

<template>
  <button
    type="button"
    class="mt-0.5 inline-flex items-center rounded bg-primary-50 px-2 py-0.5 font-mono text-xs text-primary-700 transition-colors hover:bg-primary-100"
    :title="t('common.clickToCopy')"
    @click.stop="copy"
  >
    {{ code }}
  </button>
</template>
