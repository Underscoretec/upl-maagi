<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  AlarmClock,
  ArrowUpRight,
  Check,
  Clock,
  Ellipsis,
  LoaderCircle,
  Play,
  UsersRound,
  XCircle,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { WorkRow, WorkAction } from '../rows'

/** What can be done with a row: open its record, and act on it when it is a task. */
const props = defineProps<{ row: WorkRow; canWrite: boolean; busy?: boolean }>()
const emit = defineEmits<{ action: [action: WorkAction] }>()

const { t } = useI18n()

// A busy button stays focusable: disabled, it would drop the keyboard focus the
// closing menu gives back to it. It only refuses to open.
const open = ref(false)
const setOpen = (value: boolean) => {
  open.value = value && !props.busy
}
const item = computed(() => props.row.item)
const startable = computed(() => ['open', 'snoozed'].includes(item.value.status))
const openKey = computed(() => (item.value.source === 'maintenance' ? 'open' : 'review'))
</script>

<template>
  <div class="flex flex-wrap items-center justify-end gap-1">
    <Button v-if="row.link" variant="outline" size="sm" shape="pill" as-child>
      <RouterLink
        :to="row.link"
        :aria-label="t(`myWork.actions.${openKey}Of`, { title: row.title })"
        data-testid="work-open"
      >
        {{ t(`myWork.actions.${openKey}`) }}<ArrowUpRight aria-hidden="true" />
      </RouterLink>
    </Button>
    <DropdownMenu v-if="item.editable && canWrite" :open="open" @update:open="setOpen">
      <DropdownMenuTrigger as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          :aria-disabled="busy || undefined"
          :aria-busy="busy || undefined"
          :aria-label="t('myWork.actions.label', { title: row.title })"
          data-testid="work-menu"
          :data-row="row.item.id"
        >
          <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
          <Ellipsis v-else aria-hidden="true" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="w-auto min-w-44">
        <DropdownMenuItem
          v-if="startable"
          data-testid="work-start"
          @select="emit('action', 'start')"
        >
          <Play />{{ t('myWork.actions.start') }}
        </DropdownMenuItem>
        <DropdownMenuItem data-testid="work-complete" @select="emit('action', 'complete')">
          <Check />{{ t('myWork.actions.complete') }}
        </DropdownMenuItem>
        <DropdownMenuItem data-testid="work-reassign" @select="emit('action', 'reassign')">
          <UsersRound />{{ t('myWork.actions.reassign') }}
        </DropdownMenuItem>
        <DropdownMenuItem
          v-if="item.source === 'task'"
          data-testid="work-time"
          @select="emit('action', 'time')"
        >
          <Clock />{{ t('myWork.actions.time') }}
        </DropdownMenuItem>
        <DropdownMenuItem data-testid="work-snooze" @select="emit('action', 'snooze')">
          <AlarmClock />{{ t('myWork.actions.snooze') }}
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          variant="destructive"
          data-testid="work-cancel"
          @select="emit('action', 'cancel')"
        >
          <XCircle />{{ t('myWork.actions.cancel') }}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
