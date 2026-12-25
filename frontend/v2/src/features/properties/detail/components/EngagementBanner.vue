<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { ENGAGEMENT_TYPES, type ApiEngagement } from '../api'

/**
 * "Add Another Engagement" (the mockup's yellow call-out): the engagement
 * types (rental, sales, tax) the property does not have yet, closed ones not
 * counting, as buttons on the right. Hidden when it has them all. Each button
 * opens the new engagement form on this property and service.
 */
const props = defineProps<{ propertyId: string; engagements: ApiEngagement[] }>()

const { t } = useI18n()

const missing = computed(() =>
  ENGAGEMENT_TYPES.filter(
    (type) => !props.engagements.some((e) => e.engagement_type === type && e.status !== 'closed'),
  ),
)
</script>

<template>
  <section
    v-if="missing.length > 0"
    class="flex flex-col gap-3 rounded-xl border border-notice-border bg-notice px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
    data-testid="engagement-banner"
  >
    <div class="grid min-w-0 gap-0.5">
      <h2 class="text-sm font-semibold">
        {{
          t(
            missing.length < ENGAGEMENT_TYPES.length
              ? 'properties.detail.engagement.title'
              : 'properties.detail.engagement.firstTitle',
          )
        }}
      </h2>
      <p class="text-xs text-foreground/80">{{ t('properties.detail.engagement.description') }}</p>
    </div>
    <div class="flex shrink-0 flex-wrap gap-2">
      <Button
        v-for="type in missing"
        :key="type"
        size="sm"
        class="h-8 rounded-full bg-foreground px-4 text-xs text-background hover:bg-foreground/85"
        as-child
      >
        <RouterLink
          :to="{ name: 'agency.engagements.new', query: { property_id: propertyId, type } }"
          :aria-label="
            t('properties.detail.engagement.add', {
              type: t(`properties.detail.engagementTypes.${type}`),
            })
          "
        >
          {{ t(`properties.detail.engagementTypes.${type}`) }}
        </RouterLink>
      </Button>
    </div>
  </section>
</template>
