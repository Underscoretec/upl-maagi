<template>
  <EngagementForm :key="engagementId" :engagement-id="engagementId" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import EngagementForm from '../components/EngagementForm.vue'

const route = useRoute()
const engagementId = computed(() => route.params.id as string)
</script>
