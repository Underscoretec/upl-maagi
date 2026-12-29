<template>
  <div class="rounded-lg border border-dashed border-gray-300 bg-gray-50 px-4 py-3 text-sm text-gray-900" data-testid="postal-mailing-label">
    <p v-if="addressee" class="font-semibold" data-testid="postal-mailing-label-addressee">{{ addressee }}</p>
    <p v-for="(line, i) in lines" :key="i" data-testid="postal-mailing-label-line">{{ line }}</p>
    <p v-if="countryName" class="mt-0.5 text-gray-700" data-testid="postal-mailing-label-country">{{ countryName }}</p>
  </div>
</template>

<script setup lang="ts">
/**
 * What the envelope reads: the addressee, the printed lines of the address and the country. The country is
 * the address's own when it is abroad, else the agency's.
 */
import { computed } from 'vue'
import { useCountries } from '@/composables/useCountries'
import { usePhoneDefaults } from '@/composables/usePhoneDefaults'

const props = defineProps<{ addressee?: string; lines: string[]; country?: string | null }>()
const { getByIso, displayName } = useCountries()
const { defaults } = usePhoneDefaults()

const countryName = computed(() => {
  const iso = (props.country || defaults.value.country || '').toUpperCase()
  const c = iso ? getByIso(iso) : undefined
  return c ? displayName(c) : ''
})
</script>
