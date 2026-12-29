<template>
  <span v-if="kind === 'engagements'" class="flex flex-wrap gap-1" data-testid="engagement-pills">
    <template v-if="types.length">
      <DsPill v-for="t in types" :key="t" tone="info" size="sm" :data-testid="`engagement-${t}`">{{ $t(`ownerDirectory.filters.chips.engagement.${t}`) }}</DsPill>
    </template>
    <DsPill v-else tone="neutral" size="sm" data-testid="engagement-none">{{ $t('ownerDirectory.profile.none') }}</DsPill>
  </span>
  <DsPill v-else-if="kind === 'tax'" :tone="tax.tone" size="sm" data-testid="tax-profile-pill">{{ $t(`ownerDirectory.profile.tax.${tax.key}`) }}</DsPill>
  <DsPill v-else :tone="owner.has_payout_account ? 'success' : 'neutral'" size="sm" data-testid="payout-pill">
    {{ owner.has_payout_account ? $t('ownerDirectory.profile.payout.configured') : $t('ownerDirectory.profile.payout.missing') }}
  </DsPill>
</template>

<script setup lang="ts">
/** The engagement types, tax profile state or payout account state of an owner, read from the list row. */
import { computed } from 'vue'
import { DsPill } from '@/shared/components/ds'
import { engagementTypesOf, taxProfileTone, type DirectoryOwner } from '../../utils/ownerDirectory'

const props = defineProps<{ owner: DirectoryOwner; kind: 'engagements' | 'tax' | 'payout' }>()
const types = computed(() => engagementTypesOf(props.owner))
const tax = computed(() => taxProfileTone(props.owner.tax_profile_state))
</script>
