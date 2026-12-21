<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('owner.advances.page.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">{{ t('owner.advances.page.subtitle') }}</p>
      </div>
      <button v-if="canCreate" type="button" class="btn btn-primary inline-flex shrink-0 items-center gap-1.5 text-sm" data-testid="new-advance-btn" @click="picking = true">
        <PlusIcon class="h-4 w-4" aria-hidden="true" />
        {{ t('owner.advances.new.button') }}
      </button>
    </div>

    <AdvancesTab ref="advancesTab" />

    <NewAdvanceOwnerPicker v-if="picking" @close="picking = false" @chosen="onOwnerChosen" />
    <RecordAdvanceDialog
      v-if="chosenOwner"
      :owner-id="chosenOwner.ownerId"
      :currency="chosenOwner.currency || undefined"
      @close="chosenOwner = null"
      @created="onAdvanceCreated"
    />
  </div>
</template>

<script setup lang="ts">
/**
 * Owner advances: money advanced to owners and what is still to recover. New advance picks the
 * owner, then opens the same advance dialog as the owner's page. Imported statement lines to sort
 * out are in Payment Center › Approvals and exceptions; old links to the review tab go there.
 */
import { computed, onBeforeMount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { PlusIcon } from '@heroicons/vue/24/outline'
import AdvancesTab from '@/features/financial/components/advances/AdvancesTab.vue'
import NewAdvanceOwnerPicker from '@/features/financial/components/advances/NewAdvanceOwnerPicker.vue'
import RecordAdvanceDialog from '@/features/owners/components/RecordAdvanceDialog.vue'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { hasPermission } = useRolePermissions()
const canCreate = computed(() => hasPermission('financial', 'create'))

const picking = ref(false)
const chosenOwner = ref<{ ownerId: string; currency: string } | null>(null)
const advancesTab = ref<{ reload: () => Promise<void> } | null>(null)

function onOwnerChosen(owner: { ownerId: string; currency: string }) {
  picking.value = false
  chosenOwner.value = owner
}

async function onAdvanceCreated() {
  chosenOwner.value = null
  await advancesTab.value?.reload()
}

onBeforeMount(() => {
  if (route.query.tab === 'review') void router.replace({ name: 'payment-center', query: { tab: 'approvals' } })
})
</script>
