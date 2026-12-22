<script setup lang="ts">
import { computed } from 'vue'
import { Building2 } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Skeleton } from '@/components/ui/skeleton'
import { getProperty, propertyKeys } from '@/features/properties/api'
import { propertyAddress } from '@/features/properties/display'

/** One property the prospect wants, by name and place, linking to its page. */
const props = defineProps<{ id: string }>()

const { t } = useI18n()

const {
  data: property,
  isPending,
  isError,
} = useQuery({
  queryKey: computed(() => propertyKeys.detail(props.id)),
  queryFn: ({ signal }) => getProperty(props.id, signal),
})
</script>

<template>
  <div class="flex min-w-0 items-start gap-3" data-testid="prospect-property">
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <Building2 class="size-4" />
    </span>
    <div v-if="isPending" class="grid flex-1 gap-1.5 pt-0.5">
      <Skeleton class="h-4 w-40" />
      <Skeleton class="h-3 w-56" />
    </div>
    <p v-else-if="isError || !property" class="pt-2 text-sm text-muted-foreground">
      {{ t('prospects.detail.propertyUnavailable') }}
    </p>
    <div v-else class="grid min-w-0 gap-0.5">
      <RouterLink
        :to="{ name: 'agency.properties.view', params: { id: property.id } }"
        class="truncate text-sm font-medium underline-offset-4 hover:underline"
      >
        {{ property.title || t('prospects.form.untitledProperty') }}
      </RouterLink>
      <span class="truncate text-xs text-muted-foreground">{{ propertyAddress(property) }}</span>
    </div>
  </div>
</template>
