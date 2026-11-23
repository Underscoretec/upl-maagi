<template>
  <div class="p-6">
    <LeaseCreationWizard
      v-if="leaseId"
      :lease-id="leaseId"
    />
    <div v-else class="text-center py-12">
      <p class="text-gray-600">{{ t('leases.errors.invalidLeaseId') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import LeaseCreationWizard from '../components/LeaseCreationWizard.vue'

const { t } = useI18n()
const route = useRoute()

// Get leaseId from route params
const leaseId = computed(() => {
  const id = route.params.id
  return typeof id === 'string' ? id : undefined
})
</script>
