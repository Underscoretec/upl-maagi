<script setup lang="ts">
import { FileText, Pencil, Trash2, UserRoundX } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ComingSoonButton from '@/components/ComingSoonButton.vue'
import { Button } from '@/components/ui/button'

/**
 * The page's actions, as in the design. Deactivate has no working API yet
 * (disabled); View statements opens the Statements tab (agency_financials:view); Edit and Delete are live and shown only
 * to users with the permission (the backend checks again).
 */
defineProps<{
  ownerId: string
  canEdit: boolean
  canDelete: boolean
  canViewStatements: boolean
  busy: boolean
}>()
const emit = defineEmits<{ delete: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="flex flex-wrap items-center gap-2" data-testid="owner-actions">
    <Button v-if="canViewStatements" variant="outline" size="sm" shape="pill" as-child>
      <RouterLink
        :to="{
          name: 'agency.owners.detail',
          params: { id: ownerId },
          query: { tab: 'statements' },
        }"
        data-testid="owner-statements"
      >
        <FileText aria-hidden="true" />{{ t('owners.detail.actions.statements') }}
      </RouterLink>
    </Button>
    <Button v-if="canEdit" variant="outline" size="sm" shape="pill" as-child>
      <RouterLink
        :to="{ name: 'agency.owners.edit', params: { id: ownerId } }"
        data-testid="owner-edit"
      >
        <Pencil aria-hidden="true" />{{ t('owners.detail.actions.edit') }}
      </RouterLink>
    </Button>
    <ComingSoonButton v-if="canEdit"
      ><UserRoundX aria-hidden="true" />{{
        t('owners.detail.actions.deactivate')
      }}</ComingSoonButton
    >
    <Button
      v-if="canDelete"
      variant="outline"
      size="sm"
      shape="pill"
      :disabled="busy"
      data-testid="owner-delete"
      @click="emit('delete')"
    >
      <Trash2 aria-hidden="true" />{{ t('owners.detail.actions.delete') }}
    </Button>
  </div>
</template>
