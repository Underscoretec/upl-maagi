<template>
  <DsDialog :open="open" :close-label="t('common.close')" :title="t('ownerDirectory.group.title')" :subtitle="t('ownerDirectory.group.subtitle', { count: owners.length }, owners.length)" testid="owner-group-dialog" @close="emit('close')">
    <p v-if="loading" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
    <p v-else-if="failed" class="text-sm text-red-600" role="alert">{{ t('ownerDirectory.group.loadFailed') }}</p>
    <p v-else-if="groups.length === 0" class="text-sm text-gray-600" data-testid="group-none">{{ t('ownerDirectory.group.none') }}</p>
    <div v-else>
      <label id="groupPickLabel" class="label">{{ t('ownerDirectory.group.pick') }}</label>
      <SelectMenu v-model="groupId" :options="options" :placeholder="t('ownerDirectory.group.placeholder')" aria-labelledby="groupPickLabel" data-testid="group-select" />
    </div>
    <template #footer>
      <DsButton variant="secondary" @click="emit('close')">{{ t('common.cancel') }}</DsButton>
      <DsButton :disabled="!groupId" data-testid="group-submit" @click="emit('submit', groupId)">{{ t('ownerDirectory.group.submit') }}</DsButton>
    </template>
  </DsDialog>
</template>

<script setup lang="ts">
/** Add to group: choose one of the agency's owner groups. */
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { ownerDirectoryApi, type OwnerGroupLite } from '@/services/ownerDirectoryApi'
import type { DirectoryOwner } from '../../utils/ownerDirectory'
import { DsButton, DsDialog } from '@/shared/components/ds'

const props = defineProps<{ open: boolean; owners: DirectoryOwner[] }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'submit', groupId: string): void }>()

const { t } = useI18n()
const groups = ref<OwnerGroupLite[]>([])
const groupId = ref('')
const loading = ref(false)
const failed = ref(false)
const options = computed(() => groups.value.map((g) => ({ value: g.id, label: g.name })))

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) return
    groupId.value = ''
    failed.value = false
    loading.value = true
    try {
      groups.value = (await ownerDirectoryApi.listGroups()) ?? []
    } catch {
      groups.value = []
      failed.value = true
    } finally {
      loading.value = false
    }
  },
)
</script>
