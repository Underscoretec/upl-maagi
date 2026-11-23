<template>
  <div class="space-y-3">
    <div class="flex items-center gap-2">
      <h3 class="text-sm font-semibold text-foreground">{{ title }}</h3>
      <span class="rounded-full bg-muted px-2 py-1 text-xs text-muted-foreground">
        {{ requiredCount }} {{ t('common.labels.required', 'required') }}
      </span>
    </div>
    <div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
      <div
        v-for="field in fields"
        :key="field.label"
        class="flex items-start gap-2 rounded-md border border-border bg-card px-3 py-2"
      >
        <div
          class="mt-0.5 h-2 w-2 rounded-full"
          :class="field.required ? 'bg-destructive' : 'bg-muted-foreground/50'"
        />
        <div class="space-y-1">
          <p class="text-sm font-medium text-foreground">{{ field.label }}</p>
          <p class="text-xs text-muted-foreground" v-if="field.description">
            {{ field.description }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
const { t } = useTranslation()

const props = defineProps<{
  title: string
  fields: Array<{
    label: string
    required?: boolean
    description?: string
  }>
}>()

const requiredCount = computed(() => props.fields.filter((f) => f.required).length)
</script>
