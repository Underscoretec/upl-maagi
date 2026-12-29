<template>
  <DsBadge :tone="active ? 'success' : 'neutral'" dot data-testid="owner-status">
    {{ active ? t('ownerDirectory.status.active') : t('ownerDirectory.status.inactive') }}
  </DsBadge>
</template>

<script setup lang="ts">
/** Active / Inactive badge, the same in the list, the quick view and the owner page. */
import { useI18n } from 'vue-i18n'
import { DsBadge } from '@/shared/components/ds'

defineProps<{ active: boolean }>()
const { t } = useI18n()
</script>
