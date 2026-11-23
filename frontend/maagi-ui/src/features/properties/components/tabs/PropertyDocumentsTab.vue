<template>
  <EntityDocumentBrowser
    entity-type="property"
    :entity-id="property.id"
    :show-delete="true"
    :exclude-categories="['property_image']"
  />
</template>

<script setup lang="ts">
import EntityDocumentBrowser from '@/features/documents/components/EntityDocumentBrowser.vue'
import type { Property } from '@/types/property'

defineProps<{
  property: Property
}>()
</script>
