<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { LOCALE_NAMES, SUPPORTED_LOCALES, type Locale } from '@/i18n'

const route = useRoute()
const router = useRouter()
const { t, locale: current } = useI18n()

// Swap only the :locale param; the rest of the path, the query and the hash stay.
function switchTo(locale: Locale) {
  if (locale === current.value) return
  router.push({
    name: route.name,
    params: { ...route.params, locale },
    query: route.query,
    hash: route.hash,
  })
}
</script>

<template>
  <div role="group" :aria-label="t('common.language')" class="inline-flex gap-1">
    <Button
      v-for="locale in SUPPORTED_LOCALES"
      :key="locale"
      size="sm"
      :variant="locale === current ? 'default' : 'ghost'"
      :lang="locale"
      :aria-pressed="locale === current"
      :title="LOCALE_NAMES[locale]"
      @click="switchTo(locale)"
    >
      {{ locale.toUpperCase() }}
    </Button>
  </div>
</template>
