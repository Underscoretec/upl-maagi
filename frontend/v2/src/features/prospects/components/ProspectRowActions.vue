<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowRight, Ellipsis, Eye, Pencil, RotateCcw, X } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Spinner } from '@/components/ui/spinner'
import { getProspectTransitions, prospectKeys } from '../api'
import { offeredActions, prospectEnumLabel, prospectName } from '../display'
import type { ApiProspect } from '../types'

/**
 * A prospect row's actions, as in the old app: open it (eye), and a menu with
 * Edit and what the workflow allows next (GET /prospects/:id/transitions,
 * read when the menu opens: the same steps as on the prospect's page), then
 * reopen and reject.
 */
const props = defineProps<{ prospect: ApiProspect; busy?: boolean }>()
const emit = defineEmits<{ edit: []; step: [action: string]; reject: [] }>()

const { t, te } = useI18n()
const name = computed(() => prospectName(t, te, props.prospect))
const menuOpen = ref(false)

const transitions = useQuery({
  queryKey: computed(() => prospectKeys.transitions(props.prospect.id)),
  queryFn: ({ signal }) => getProspectTransitions(props.prospect.id, signal),
  enabled: menuOpen,
})
const offered = computed(() =>
  transitions.data.value ? offeredActions(transitions.data.value) : null,
)
const label = (action: string) => prospectEnumLabel(t, te, 'actions', action)
</script>

<template>
  <div class="flex items-center justify-end gap-1.5 pr-2">
    <Button
      variant="outline"
      size="icon-sm"
      as-child
      :aria-label="t('prospects.table.view', { name })"
    >
      <RouterLink
        :to="{ name: 'agency.prospects.view', params: { id: prospect.id } }"
        :data-testid="`prospect-view-${prospect.id}`"
      >
        <Eye />
      </RouterLink>
    </Button>
    <DropdownMenu v-model:open="menuOpen">
      <DropdownMenuTrigger as-child>
        <Button
          variant="outline"
          size="icon-sm"
          :disabled="busy"
          :aria-label="t('prospects.table.actionsOf', { name })"
          :data-testid="`prospect-actions-${prospect.id}`"
        >
          <Spinner v-if="busy" />
          <Ellipsis v-else />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="min-w-52">
        <DropdownMenuItem data-testid="prospect-row-edit" @select="emit('edit')">
          <Pencil />
          {{ t('prospects.actions.edit') }}
        </DropdownMenuItem>

        <DropdownMenuItem v-if="transitions.isPending.value" disabled>
          <Spinner />
          {{ t('prospects.table.loadingSteps') }}
        </DropdownMenuItem>
        <DropdownMenuItem
          v-else-if="transitions.isError.value && !offered"
          data-testid="prospect-row-steps-retry"
          @select.prevent="transitions.refetch()"
        >
          <RotateCcw />
          {{ t('prospects.table.stepsError') }}
        </DropdownMenuItem>
        <template v-else-if="offered">
          <DropdownMenuSeparator v-if="offered.steps.length || offered.reopen" />
          <DropdownMenuItem
            v-for="step in offered.steps"
            :key="step"
            :data-testid="`prospect-row-step-${step}`"
            @select="emit('step', step)"
          >
            <ArrowRight />
            {{ label(step) }}
          </DropdownMenuItem>
          <DropdownMenuItem
            v-if="offered.reopen"
            data-testid="prospect-row-step-reopen"
            @select="emit('step', 'reopen')"
          >
            <RotateCcw />
            {{ t('prospects.actions.reopen') }}
          </DropdownMenuItem>
          <template v-if="offered.reject">
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              data-testid="prospect-row-reject"
              @select="emit('reject')"
            >
              <X />
              {{ t('prospects.actions.reject') }}
            </DropdownMenuItem>
          </template>
        </template>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
