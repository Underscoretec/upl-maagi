<template>
  <DsDrawer :model-value="open && !!owner" :title="$t('ownerDirectory.quick.title')" :close-label="t('common.close')" @close="emit('close')">
    <div data-testid="owner-quick-view">
    <div v-if="owner" class="space-y-5">
      <div class="flex items-start justify-between gap-3">
        <OwnerIdentity :owner="owner" size="md" />
        <OwnerStatusBadge :active="active" />
      </div>

      <OwnerTypePill :code="owner.owner_type" :label="typeLabel(owner.owner_type)" />
      <OwnerFacts :owner="owner" :category-label="categoryLabel" />
    </div>

    </div>
    <template #footer>
      <DsButton v-if="owner && canEdit" variant="secondary" class="flex-1" @click="go('owners-edit')">{{ $t('ownerDirectory.menu.edit') }}</DsButton>
      <DsButton v-if="owner" class="flex-1" data-testid="quick-open-full" @click="go('owners-detail')">{{ $t('ownerDirectory.quick.openFull') }}</DsButton>
    </template>
  </DsDrawer>
</template>

<script setup lang="ts">
/** Quick view of one owner from the list row: identity, contacts, address, status; no extra request. */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import OwnerIdentity from '@/shared/components/OwnerIdentity.vue'
import type { DirectoryOwner } from '../../utils/ownerDirectory'
import { DsButton, DsDrawer } from '@/shared/components/ds'
import OwnerFacts from './OwnerFacts.vue'
import OwnerStatusBadge from './OwnerStatusBadge.vue'
import OwnerTypePill from './OwnerTypePill.vue'

const props = defineProps<{
  open: boolean
  owner: DirectoryOwner | null
  categoryLabel: (code?: string | null) => string
  typeLabel: (code?: string | null) => string
  canEdit: boolean
}>()
const emit = defineEmits<{ (e: 'close'): void }>()

const router = useRouter()
const { t } = useI18n()
function go(name: string) {
  if (props.owner) router.push({ name, params: { id: props.owner.id } })
}
const active = computed(() => (props.owner?.status ?? 'active') === 'active')
</script>
