<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { Ban, CircleCheck, CirclePause, RefreshCw, type LucideIcon } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Button } from '@/components/ui/button'
import { useToast } from '@/composables/useToast'
import { resendInvitation, revokeInvitation, teamKeys, updateMember } from '../api'
import { bulkTargets, BULK_ACTIONS, type BulkAction } from '../members'
import type { TeamMember } from '../types'

/** What can be done to the ticked rows. Each action is confirmed, then sent one by one. */
const props = defineProps<{
  selected: TeamMember[]
  /** Everyone, to know the active owners. */
  members: TeamMember[]
  locks: ReadonlyMap<string, unknown>
}>()
/** The keys still ticked afterwards: those that failed. */
const emit = defineEmits<{ done: [keys: string[]] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const ICONS: Record<BulkAction, LucideIcon> = {
  activate: CircleCheck,
  deactivate: CirclePause,
  resend: RefreshCw,
  revoke: Ban,
}
const SEND: Record<BulkAction, (member: TeamMember) => Promise<unknown>> = {
  activate: (member) => updateMember(member.id, { status: 'active' }),
  deactivate: (member) => updateMember(member.id, { status: 'inactive' }),
  resend: (member) => resendInvitation(member.id),
  revoke: (member) => revokeInvitation(member.id),
}

const targets = computed(
  () =>
    new Map(
      BULK_ACTIONS.map((action) => [
        action,
        bulkTargets(action, props.selected, props.members, props.locks),
      ]),
    ),
)
/** Fixed when asked, so a reload cannot change what is confirmed. */
const asked = shallowRef<{ action: BulkAction; members: TeamMember[] } | null>(null)
const open = ref(false)
const pending = ref(false)

function ask(action: BulkAction) {
  asked.value = { action, members: targets.value.get(action) ?? [] }
  open.value = true
}

async function confirm() {
  const current = asked.value
  if (!current || pending.value) return
  pending.value = true
  const failed: TeamMember[] = []
  // One at a time: the server limits how fast it may be asked.
  for (const member of current.members) {
    try {
      await SEND[current.action](member)
    } catch {
      failed.push(member)
    }
  }
  const done = current.members.length - failed.length
  if (done) toast.success(t(`team.bulk.${current.action}.done`, done))
  if (failed.length) {
    const names = failed.map((member) => member.name).join(', ')
    toast.error(`${t('team.bulk.failed', failed.length)} ${names}.`)
  }
  await queryClient.invalidateQueries({ queryKey: teamKeys.all })
  pending.value = false
  open.value = false
  emit(
    'done',
    failed.map((member) => member.key),
  )
}
</script>

<template>
  <div
    v-if="selected.length || open"
    class="flex flex-wrap items-center gap-2 rounded-xl border bg-muted/50 px-3 py-2 text-sm"
    data-testid="team-bulk"
  >
    <p class="mr-auto" aria-live="polite">{{ t('team.bulk.selected', selected.length) }}</p>
    <template v-for="action in BULK_ACTIONS" :key="action">
      <Button
        v-if="targets.get(action)?.length"
        :variant="action === 'revoke' ? 'destructive' : 'outline'"
        size="sm"
        :disabled="pending"
        :data-testid="`bulk-${action}`"
        @click="ask(action)"
      >
        <component :is="ICONS[action]" />
        {{ t(`team.bulk.${action}.action`) }} ({{ targets.get(action)?.length }})
      </Button>
    </template>
  </div>
  <ConfirmActionDialog
    :open="open"
    :title="asked ? t(`team.bulk.${asked.action}.title`, asked.members.length) : ''"
    :description="
      asked
        ? t(`team.bulk.${asked.action}.description`, {
            names: asked.members.map((member) => member.name).join(', '),
          })
        : ''
    "
    :confirm-label="asked ? t(`team.bulk.${asked.action}.action`) : ''"
    :destructive="asked?.action === 'deactivate' || asked?.action === 'revoke'"
    :pending="pending"
    @confirm="confirm"
    @cancel="open = false"
  />
</template>
