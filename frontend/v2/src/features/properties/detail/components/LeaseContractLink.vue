<script setup lang="ts">
import { FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { leaseContract } from '../lease'
import type { ApiLease } from '../api'

/**
 * A lease's contract: a link (new tab) when its address is a safe https://
 * one, "On file" when there is a contract without such a link, a dash when
 * there is none.
 */
const props = defineProps<{ lease: Pick<ApiLease, 'contract_url' | 'signed_contract_url'> }>()

const { t } = useI18n()
const contract = () => leaseContract(props.lease)
</script>

<template>
  <a
    v-if="contract().href"
    :href="contract().href!"
    target="_blank"
    rel="noopener noreferrer"
    class="inline-flex items-center gap-1.5 rounded-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    data-testid="lease-contract-link"
  >
    <FileText class="size-3.5" aria-hidden="true" />
    {{
      contract().signed
        ? t('properties.detail.lease.signedContract')
        : t('properties.detail.lease.contract')
    }}
  </a>
  <span
    v-else-if="contract().onFile"
    class="text-muted-foreground"
    data-testid="lease-contract-onfile"
  >
    {{ t('properties.detail.lease.onFile') }}
  </span>
  <span v-else class="text-muted-foreground">—</span>
</template>
