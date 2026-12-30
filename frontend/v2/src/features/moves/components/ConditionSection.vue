<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { CircleAlert, PenLine } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { formatDate } from '@/lib/format'
import { conditionKeys, getInspectionTemplate } from '../condition'
import { moveLoadErrorKey } from '../errors'
import {
  REPORT_KINDS,
  SIGNER_ROLES,
  type MoveDetail,
  type ReportKind,
  type SignerRole,
} from '../types'
import ConditionComparison from './ConditionComparison.vue'
import ConditionForm from './ConditionForm.vue'
import SignDialog from './SignDialog.vue'

/** The handover's condition reports: checklist, the two signatures and, on a move-out, the comparison. */
const props = defineProps<{ move: MoveDetail; renter: string }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()

const { t, locale } = useI18n()
const auth = useAuthStore()

const template = useQuery({
  queryKey: conditionKeys.template(),
  queryFn: ({ signal }) => getInspectionTemplate(signal),
})

const kind = ref<ReportKind>(props.move.direction === 'move_out' ? 'exit' : 'entry')
const report = (of: ReportKind) => props.move.reports.find((item) => item.kind === of)
/** Ratings are recorded while the handover is under way. */
const editable = computed(
  () => auth.can('move:manage') && ['in_progress', 'inspection_done'].includes(props.move.status),
)

// Both forms stay, so switching between them loses nothing.
const opened = reactive(new Set<ReportKind>([kind.value]))
function show(next: ReportKind) {
  opened.add(next)
  kind.value = next
}
const dirty = reactive<Record<ReportKind, boolean>>({ entry: false, exit: false })
watch(
  () => dirty.entry || dirty.exit,
  (value) => emit('dirty', value),
)

const signing = ref<SignerRole | null>(null)
const current = computed(() => report(kind.value))
const signature = (role: SignerRole) => current.value?.signatures.find((s) => s.role === role)
const signed = computed(() => SIGNER_ROLES.filter((role) => signature(role)).length)
</script>

<template>
  <section class="grid gap-3" data-testid="condition-section">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h3 class="flex items-center gap-2 text-sm font-semibold">
        {{ t('moves.condition.title') }}
        <Badge v-if="signed" :variant="signed === 2 ? 'tag-success' : 'tag-warning'">
          {{ t(`moves.condition.${signed === 2 ? 'signed' : 'partlySigned'}`) }}
        </Badge>
      </h3>
      <div class="flex gap-2" role="group" :aria-label="t('moves.condition.title')">
        <ToolbarButton
          v-for="option in REPORT_KINDS"
          :key="option"
          :variant="kind === option ? 'default' : 'outline'"
          :aria-pressed="kind === option"
          :data-testid="`condition-kind-${option}`"
          @click="show(option)"
        >
          {{ t(`moves.condition.kinds.${option}`) }}
        </ToolbarButton>
      </div>
    </div>

    <Skeleton v-if="template.isPending.value" class="h-40" />
    <Alert
      v-else-if="!template.data.value"
      variant="destructive"
      role="alert"
      data-testid="template-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{
          t(
            moveLoadErrorKey(template.error.value) === 'moves.errors.forbidden'
              ? 'moves.errors.forbidden'
              : 'moves.condition.templateFailed',
          )
        }}
        <Button variant="outline" size="sm" @click="template.refetch()">{{
          t('common.retry')
        }}</Button>
      </AlertDescription>
    </Alert>
    <template v-else>
      <p v-if="editable && signed" class="text-xs text-warning">
        {{ t('moves.condition.signedNote') }}
      </p>
      <template v-for="option in REPORT_KINDS" :key="option">
        <ConditionForm
          v-if="opened.has(option)"
          v-show="kind === option"
          :move-id="move.id"
          :kind="option"
          :template="template.data.value"
          :report="report(option)"
          :editable="editable"
          @dirty="dirty[option] = $event"
        />
      </template>

      <div class="grid gap-2 sm:grid-cols-2">
        <div
          v-for="role in SIGNER_ROLES"
          :key="role"
          class="grid gap-1 rounded-xl border p-3 text-sm"
          :data-testid="`signature-${role}`"
        >
          <p class="text-xs text-muted-foreground">{{ t(`moves.condition.roles.${role}`) }}</p>
          <template v-if="signature(role)">
            <p class="font-medium wrap-anywhere">{{ signature(role)!.name || '—' }}</p>
            <p class="text-xs text-success">
              {{
                t('moves.condition.signedOn', {
                  date: formatDate(signature(role)!.signedAt, locale) || '—',
                })
              }}
            </p>
          </template>
          <template v-else-if="auth.can('move:manage')">
            <Button
              variant="outline"
              size="sm"
              class="justify-self-start"
              :disabled="!current || dirty[kind]"
              :data-testid="`sign-${role}`"
              @click="signing = role"
            >
              <PenLine aria-hidden="true" />{{ t('moves.condition.sign.confirm') }}
            </Button>
            <p v-if="!current || dirty[kind]" class="text-xs text-muted-foreground">
              {{ t('moves.condition.saveFirst') }}
            </p>
          </template>
          <p v-else class="text-muted-foreground">{{ t('moves.condition.notSigned') }}</p>
        </div>
      </div>

      <ConditionComparison
        v-if="move.direction === 'move_out' && move.leaseId"
        :lease-id="move.leaseId"
        :template="template.data.value"
        :exit="report('exit')"
      />
    </template>

    <SignDialog
      v-if="signing"
      :move-id="move.id"
      :kind="kind"
      :role="signing"
      :name="signing === 'renter' ? renter : ''"
      @close="signing = null"
    />
  </section>
</template>
