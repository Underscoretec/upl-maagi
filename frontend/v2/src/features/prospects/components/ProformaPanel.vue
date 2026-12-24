<script setup lang="ts">
import { computed, ref } from 'vue'
import { TriangleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate, formatMoney } from '@/lib/format'
import { actOnProforma, decideProforma, runProspectTransition } from '../api'
import type { ProformaStep, ProformaStepValues } from '../schema'
import type { ApiProforma, ApiProformaDiffLine, ProformaStatus } from '../types'
import ProformaStepDialog from './ProformaStepDialog.vue'

/**
 * Where the negotiation stands: the current proforma version, what differs
 * from the agency's terms, and the steps that can follow. Each step answers
 * with the new proforma (`changed`); creating the lease ends here (`leaseCreated`).
 */
const props = defineProps<{
  prospectId: string
  proforma: ApiProforma
  currency: string
  /** leases:approve_terms: may approve or reject terms waiting for approval. */
  canApprove: boolean
  /** The form has unsaved changes: sending waits for a save. */
  dirty?: boolean
  /** The prospect is still approved: an agreed proforma can become the lease. */
  canCreateLease: boolean
}>()
const emit = defineEmits<{ changed: [ApiProforma]; leaseCreated: [] }>()

const { t, locale } = useI18n()
const current = computed(() => props.proforma.current ?? null)
const status = computed<ProformaStatus | null>(() => current.value?.status ?? null)

const STATUS_VARIANT: Record<
  ProformaStatus,
  'muted' | 'info' | 'warning' | 'success' | 'destructive'
> = {
  draft: 'muted',
  issued: 'info',
  pending_approval: 'warning',
  agreed: 'success',
  superseded: 'muted',
  expired: 'destructive',
  withdrawn: 'muted',
}

/** What differs from the agency's terms: the live check while open, else what the approver saw. */
const diff = computed<ApiProformaDiffLine[]>(
  () => props.proforma.approval?.diff ?? current.value?.approval?.diff ?? [],
)
const needsApproval = computed(() => !!props.proforma.approval?.required)

const steps = computed<ProformaStep[]>(() => {
  switch (status.value) {
    case 'issued':
      return ['accept', 'extend', 'revise', 'withdraw']
    case 'pending_approval':
      return [
        ...(props.canApprove ? (['approve', 'reject'] as const) : []),
        'extend',
        'revise',
        'withdraw',
      ]
    case 'agreed':
      return props.canCreateLease ? ['create_lease', 'revise', 'withdraw'] : []
    case 'draft':
      return ['withdraw']
    default:
      return []
  }
})
const primary = computed(() => steps.value[0])

const step = ref<ProformaStep>('accept')
const dialogOpen = ref(false)
function start(s: ProformaStep) {
  step.value = s
  dialogOpen.value = true
}

async function run(values: ProformaStepValues) {
  const id = props.prospectId
  const s = step.value
  if (s === 'create_lease') {
    await runProspectTransition(id, 'create_lease')
    emit('leaseCreated')
    return
  }
  const view =
    s === 'approve' || s === 'reject'
      ? await decideProforma(
          id,
          current.value!.version,
          s === 'approve' ? 'approved' : 'rejected',
          values.text,
        )
      : await actOnProforma(id, s, {
          justification: s === 'accept' ? values.text : undefined,
          validUntil: s === 'extend' ? values.valid_until : undefined,
          reason: s === 'extend' ? values.text : undefined,
        })
  emit('changed', view)
}

const money = (amount: number | null | undefined) =>
  amount == null ? '—' : formatMoney({ amount, currency: props.currency }, locale.value)
const day = (iso?: string | null) => (iso ? formatDate(iso, locale.value) : '')
const older = computed(() => props.proforma.history.filter((v) => v.id !== current.value?.id))
/**
 * The version before this draft, when the owner rejected it: the rejection
 * opens a new draft, so the reason is on the old version.
 */
const rejected = computed(() => {
  if (status.value !== 'draft') return null
  const before = older.value.find((v) => v.version === current.value!.version - 1)
  return before?.approval?.decision === 'rejected' ? before : null
})
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="proforma-panel">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-base">
          {{
            current
              ? t('prospects.proforma.version', { n: current.version })
              : t('prospects.proforma.title')
          }}
        </h2>
        <Badge v-if="status" :variant="STATUS_VARIANT[status]" data-testid="proforma-status">
          {{ t(`prospects.proforma.statuses.${status}`) }}
        </Badge>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 text-sm sm:px-6">
      <p class="text-muted-foreground" data-testid="proforma-hint">
        {{ t(`prospects.proforma.hints.${status ?? 'none'}`, { days: proforma.validity_days }) }}
      </p>

      <div
        v-if="rejected"
        class="grid gap-1 rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2"
        role="note"
        data-testid="proforma-rejected"
      >
        <p class="font-medium">
          {{ t('prospects.proforma.rejectedTitle', { n: rejected.version }) }}
        </p>
        <p v-if="rejected.approval?.note" class="whitespace-pre-line">
          {{ rejected.approval.note }}
        </p>
      </div>

      <dl v-if="current" class="grid grid-cols-2 gap-x-4 gap-y-2">
        <template v-if="current.issued_at">
          <dt class="text-muted-foreground">{{ t('prospects.proforma.fields.issuedAt') }}</dt>
          <dd class="text-right tabular-nums">{{ day(current.issued_at) }}</dd>
        </template>
        <template v-if="current.valid_until && status !== 'agreed'">
          <dt class="text-muted-foreground">{{ t('prospects.proforma.fields.validUntil') }}</dt>
          <dd class="text-right tabular-nums" data-testid="proforma-valid-until-value">
            {{ day(current.valid_until) }}
          </dd>
        </template>
        <template v-if="current.agreed_at">
          <dt class="text-muted-foreground">{{ t('prospects.proforma.fields.agreedAt') }}</dt>
          <dd class="text-right tabular-nums">{{ day(current.agreed_at) }}</dd>
        </template>
        <template v-if="current.total_minor != null">
          <dt class="text-muted-foreground">{{ t('prospects.proforma.fields.total') }}</dt>
          <dd class="text-right font-medium tabular-nums">{{ money(current.total_minor) }}</dd>
        </template>
      </dl>

      <p v-if="current?.justification" class="rounded-md bg-muted px-3 py-2">
        <span class="text-muted-foreground"
          >{{ t('prospects.proforma.fields.justification') }}:</span
        >
        {{ current.justification }}
      </p>
      <p v-if="current?.approval?.note" class="rounded-md bg-muted px-3 py-2">
        <span class="text-muted-foreground">{{ t('prospects.proforma.fields.note') }}:</span>
        {{ current.approval.note }}
      </p>

      <div
        v-if="needsApproval && (status === 'draft' || status === 'issued')"
        class="flex gap-2 rounded-md border border-warning/40 bg-warning/10 px-3 py-2"
        role="note"
        data-testid="proforma-needs-approval"
      >
        <TriangleAlert class="mt-0.5 size-4 shrink-0 text-warning" aria-hidden="true" />
        {{ t('prospects.proforma.needsApproval') }}
      </div>

      <div v-if="diff.length" class="grid gap-2">
        <h3 class="font-medium">{{ t('prospects.proforma.diffTitle') }}</h3>
        <Table data-testid="proforma-diff">
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('prospects.proforma.diff.line') }}</TableHead>
              <TableHead class="text-right">{{ t('prospects.proforma.diff.default') }}</TableHead>
              <TableHead class="text-right">{{ t('prospects.proforma.diff.proposed') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="line in diff" :key="`${line.section}-${line.code}`">
              <TableCell class="whitespace-normal">{{ line.label || line.code }}</TableCell>
              <TableCell class="text-right tabular-nums">{{ money(line.default) }}</TableCell>
              <TableCell class="text-right font-medium tabular-nums">
                {{ money(line.proposed) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <div v-if="steps.length" class="flex flex-wrap gap-2">
        <Button
          v-for="s in steps"
          :key="s"
          size="sm"
          class="rounded-full"
          :variant="
            s === primary ? 'default' : s === 'withdraw' || s === 'reject' ? 'ghost' : 'outline'
          "
          :disabled="dirty && s !== 'withdraw'"
          :data-testid="`proforma-${s}`"
          @click="start(s)"
        >
          {{ t(`prospects.proforma.actions.${s}`) }}
        </Button>
      </div>

      <Collapsible v-if="older.length">
        <CollapsibleTrigger as-child>
          <Button variant="link" size="sm" class="h-auto px-0">
            {{ t('prospects.proforma.history', older.length) }}
          </Button>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <ul class="mt-2 divide-y rounded-lg border">
            <li
              v-for="v in older"
              :key="v.id"
              class="flex flex-wrap items-center justify-between gap-2 px-3 py-2"
            >
              <span>{{ t('prospects.proforma.version', { n: v.version }) }}</span>
              <span class="flex items-center gap-2 text-muted-foreground tabular-nums">
                {{ day(v.issued_at ?? v.created_at) }}
                <Badge :variant="STATUS_VARIANT[v.status]">
                  {{ t(`prospects.proforma.statuses.${v.status}`) }}
                </Badge>
              </span>
              <p v-if="v.approval?.note" class="w-full text-muted-foreground">
                <template v-if="v.approval.decision === 'rejected'">
                  {{ t('prospects.proforma.rejectedBy') }}:
                </template>
                {{ v.approval.note }}
              </p>
            </li>
          </ul>
        </CollapsibleContent>
      </Collapsible>
    </CardContent>

    <ProformaStepDialog
      v-model:open="dialogOpen"
      :step="step"
      :justification-required="needsApproval"
      :valid-until="current?.valid_until"
      :run="run"
    />
  </Card>
</template>
