<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { currencySymbol } from '@/lib/format'

/** A currency as the app's amounts show it ("F CFA" for XOF), for the unit next to an amount input. */
const props = defineProps<{ currency: string }>()
const { locale } = useI18n()
const text = computed(() => currencySymbol(props.currency, locale.value))
</script>

<template>{{ text }}</template>
