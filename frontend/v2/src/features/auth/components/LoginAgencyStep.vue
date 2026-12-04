<script setup lang="ts">
import { Building, ChevronRight, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import type { ApiTenantOption } from '../types'

defineProps<{ agencies: ApiTenantOption[]; busyId: string | null }>()
const emit = defineEmits<{ select: [agency: ApiTenantOption]; back: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="grid gap-3">
    <p class="text-sm text-muted-foreground">{{ t('auth.login.agencyHint') }}</p>

    <ul class="grid gap-2" :aria-label="t('auth.login.agencyTitle')">
      <li v-for="agency in agencies" :key="agency.tenant_id">
        <button
          type="button"
          class="flex w-full items-center gap-3 rounded-lg border bg-card p-3 text-left transition-colors hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none disabled:opacity-60"
          :disabled="busyId !== null"
          @click="emit('select', agency)"
        >
          <span class="flex size-9 shrink-0 items-center justify-center rounded-md bg-muted">
            <Building class="size-4" />
          </span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-sm font-medium">
              {{ agency.tenant_name || t('auth.login.unnamedAgency') }}
            </span>
            <span v-if="agency.user_role" class="block truncate text-xs text-muted-foreground">
              {{ agency.user_role }}
            </span>
          </span>
          <LoaderCircle v-if="busyId === agency.tenant_id" class="size-4 animate-spin" />
          <ChevronRight v-else class="size-4 text-muted-foreground" />
        </button>
      </li>
    </ul>

    <Button type="button" variant="ghost" :disabled="busyId !== null" @click="emit('back')">
      {{ t('auth.login.back') }}
    </Button>
  </div>
</template>
