<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import EngagementForm from '../components/EngagementForm.vue'
import { ENGAGEMENT_TYPES, type EngagementType } from '../types'

/**
 * Portfolio → Engagements → New engagement. ?property_id= and ?type= start it
 * on a property and service (the property page's "Add Another Engagement").
 * ?owner_id= (the owner page) offers only that owner's properties.
 */
const route = useRoute()

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const initial = computed(() => {
  const propertyId = first(route.query.property_id)
  const type = first(route.query.type)
  return {
    ...(typeof propertyId === 'string' && propertyId ? { property_id: propertyId } : {}),
    ...((ENGAGEMENT_TYPES as readonly unknown[]).includes(type)
      ? { engagement_type: type as EngagementType }
      : {}),
  }
})
const ownerId = computed(() => {
  const id = first(route.query.owner_id)
  return typeof id === 'string' && id ? id : undefined
})
</script>

<template>
  <EngagementForm :initial="initial" :owner-id="ownerId" />
</template>
