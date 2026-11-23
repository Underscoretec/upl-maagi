<template>
  <div class="p-6">
    <CreateLeaseForm
      :mode="prospectId ? 'prospect' : 'direct'"
      :property-id="propertyId"
      :unit-id="unitId"
      :renter-id="renterId"
      :prospect-id="prospectId"
      :submitting="isSubmitting"
      @submit="onSubmit"
      @cancel="onCancel"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import CreateLeaseForm from '../components/CreateLeaseForm.vue'
import { useLeaseStore } from '@/stores/leaseStore'
import { useToast } from '@/composables/useToast'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import type { CreateLeaseRequest } from '@/types/lease'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const leaseStore = useLeaseStore()
const toast = useToast()
const isSubmitting = ref(false)

async function onSubmit(payload: CreateLeaseRequest) {
  if (isSubmitting.value) return
  isSubmitting.value = true
  try {
    await leaseStore.createLease(payload)
    toast.success(t('leases.messages.createSuccess'))
    router.push({ name: 'leases' })
  } catch (error) {
    console.error('Failed to create lease:', error)
    toast.error(apiErrorMessage(error, t, 'leases.errors.createFailed'))
  } finally {
    isSubmitting.value = false
  }
}

function onCancel() {
  router.push({ name: 'leases' })
}

// Get propertyId, unitId, and renterId from route query if provided (for creating lease from property/unit/renter context)
const propertyId = computed(() => {
  const id = route.query.propertyId
  return typeof id === 'string' ? id : undefined
})

const unitId = computed(() => {
  const id = route.query.unitId
  return typeof id === 'string' ? id : undefined
})

const renterId = computed(() => {
  const id = route.query.renterId
  return typeof id === 'string' ? id : undefined
})

// Approved-prospect entry point: /leases/create?prospect_id=… opens the form
// in the prospect flow. Accept prospect_id or prospectId.
const prospectId = computed(() => {
  const id = route.query.prospect_id ?? route.query.prospectId
  return typeof id === 'string' ? id : undefined
})
</script>
