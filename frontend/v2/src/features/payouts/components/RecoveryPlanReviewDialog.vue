<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Info, LoaderCircle } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { listOwnerRecoveryPlans, ownerKeys, runRecoveryPlanAction } from '@/features/owners/api'
import { ownerErrorKey } from '@/features/owners/composables/useOwnerDetails'
import { recoveryPlanStatusVariant } from '@/features/owners/display'
import { planActionSchema } from '@/features/owners/schemas'
import { formatDate, formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import type { ApiException } from '../types'

/**
 * A recovery plan waiting for the agency owner, from the queue: its schedule,
 * and approve or reject it (old app: the RecoveryPlanPanel review). The plan
 * is read from GET /owner-recovery-plans?owner_id= (the owner page's own
 * list, so both stay in step); PATCH /owner-recovery-plans/{id} decides it
 * (financial:update, and financial:advance_approve, checked per request).
 * Rejecting takes an optional reason. Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  item: ApiException
  name: string
  /** financial:advance_approve: the user may decide. */
  canDecide: boolean
}>()
const emit = defineEmits<{ done: [action: 'approve' | 'reject'] }>()

const { t, locale } = useI18n()
const queryClient = useQueryClient()

const plans = useQuery({
  queryKey: ownerKeys.recoveryPlans(props.item.payee_id),
  queryFn: ({ signal }) => listOwnerRecoveryPlans(props.item.payee_id, signal),
})
const plan = computed(() => (plans.data.value ?? []).find((p) => p.id === props.item.entity_id))
const money = (amount: number) =>
  formatMoney({ amount, currency: plan.value?.currency || props.item.currency }, locale.value)
const decidable = computed(() => props.canDecide && plan.value?.status === 'requested')

/** Reject asks for its reason in the same window. */
const rejecting = ref(false)
const { handleSubmit } = useForm({
  validationSchema: toTypedSchema(planActionSchema),
  initialValues: { reason: '' },
})

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: (vars: { action: 'approve' | 'reject'; reason: string }) =>
    runRecoveryPlanAction(props.item.entity_id, vars.action, vars.reason),
  onSuccess: async (_data, { action }) => {
    await queryClient.invalidateQueries({ queryKey: ownerKeys.recoveryPlans(props.item.payee_id) })
    emit('done', action)
    open.value = false
  },
  onError: (e) => {
    error.value = ownerErrorKey(e, 'plan')
  },
})
const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
function approve() {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate({ action: 'approve', reason: '' })
}
const onReject = handleSubmit(({ reason }) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate({ action: 'reject', reason })
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="plan-review-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('owners.disbursements.plan.title') }} · {{ name }}</DialogTitle>
        <DialogDescription>{{ t('owners.disbursements.plan.description') }}</DialogDescription>
      </DialogHeader>

      <div class="grid max-h-[60vh] auto-rows-max gap-4 overflow-y-auto">
        <Alert v-if="error" variant="destructive" role="alert" data-testid="plan-review-error">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>

        <div v-if="plans.isPending.value" class="grid gap-2">
          <Skeleton class="h-5 w-56" /><Skeleton class="h-24 w-full" />
        </div>
        <Alert
          v-else-if="plans.isError.value || !plan"
          variant="destructive"
          role="alert"
          data-testid="plan-review-missing"
        >
          <CircleAlert />
          <AlertDescription>{{ t('payouts.approvals.plan.missing') }}</AlertDescription>
        </Alert>

        <template v-else>
          <div class="grid gap-1 text-sm" data-testid="plan-review-summary">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-medium tabular-nums">{{
                t(
                  'payouts.approvals.plan.summary',
                  { amount: money(plan.total), count: plan.instalments_total },
                  plan.instalments_total,
                )
              }}</span>
              <Badge :variant="recoveryPlanStatusVariant(plan.status)">
                {{ t(`owners.disbursements.plan.statuses.${plan.status}`) }}
              </Badge>
            </div>
            <p class="text-xs text-muted-foreground">
              <template v-if="plan.agreement_ref">
                {{ t('owners.disbursements.plan.reference', { ref: plan.agreement_ref }) }} ·
              </template>
              {{
                t('payouts.approvals.plan.proposedOn', {
                  date: formatDate(plan.created_at, locale),
                })
              }}
            </p>
            <p v-if="plan.notes" class="text-xs text-muted-foreground">{{ plan.notes }}</p>
          </div>

          <Alert
            v-if="plan.debt > plan.total"
            class="border-info/30 bg-info/10 *:[svg]:text-info"
            data-testid="plan-review-rest"
          >
            <Info />
            <AlertDescription class="text-foreground">
              {{
                t('payouts.approvals.plan.restDueNow', {
                  owed: money(plan.debt),
                  amount: money(plan.debt - plan.total),
                })
              }}
            </AlertDescription>
          </Alert>

          <div class="overflow-hidden rounded-lg border">
            <Table
              :aria-label="t('payouts.approvals.plan.schedule')"
              data-testid="plan-review-schedule"
            >
              <TableHeader class="bg-muted/50">
                <TableRow class="hover:bg-transparent">
                  <TableHead scope="col" class="w-12 pl-3 text-muted-foreground">#</TableHead>
                  <TableHead scope="col" class="text-muted-foreground">
                    {{ t('payouts.approvals.plan.dueOn') }}
                  </TableHead>
                  <TableHead scope="col" class="pr-3 text-right text-muted-foreground">
                    {{ t('payouts.approvals.table.amount') }}
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="i in plan.instalments" :key="i.seq">
                  <TableCell class="pl-3 text-muted-foreground tabular-nums">{{ i.seq }}</TableCell>
                  <TableCell>
                    {{ formatDate(i.due_on, locale) }}
                    <span v-if="i.due" class="ml-1 text-xs text-warning">
                      · {{ t('payouts.approvals.plan.fallenDue') }}
                    </span>
                  </TableCell>
                  <TableCell class="pr-3 text-right tabular-nums">{{ money(i.amount) }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <form
            v-if="rejecting"
            id="plan-reject-form"
            novalidate
            data-testid="plan-reject-form"
            @submit="onReject"
          >
            <FormField v-slot="{ componentField }" name="reason">
              <FormItem>
                <FormLabel>{{ t('owners.disbursements.plan.confirm.reason') }}</FormLabel>
                <FormControl>
                  <Textarea
                    rows="2"
                    maxlength="500"
                    data-testid="plan-reject-reason"
                    v-bind="componentField"
                  />
                </FormControl>
                <p class="text-xs text-muted-foreground">
                  {{ t('owners.disbursements.plan.confirm.reject') }}
                </p>
                <FormMessage />
              </FormItem>
            </FormField>
          </form>
        </template>
      </div>

      <DialogFooter>
        <template v-if="rejecting">
          <Button
            variant="outline"
            shape="pill"
            class="px-5"
            :disabled="mutation.isPending.value"
            @click="rejecting = false"
          >
            {{ t('payouts.approvals.plan.back') }}
          </Button>
          <Button
            type="submit"
            form="plan-reject-form"
            variant="destructive"
            shape="pill"
            class="px-5"
            :disabled="mutation.isPending.value"
            data-testid="plan-review-reject-confirm"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('payouts.approvals.plan.rejectSubmit') }}
          </Button>
        </template>
        <template v-else>
          <Button
            variant="outline"
            shape="pill"
            class="px-5"
            :disabled="mutation.isPending.value"
            @click="open = false"
          >
            {{ t('payouts.approvals.plan.close') }}
          </Button>
          <template v-if="decidable">
            <Button
              variant="outline"
              shape="pill"
              class="px-5 text-destructive"
              :disabled="mutation.isPending.value"
              data-testid="plan-review-reject"
              @click="rejecting = true"
            >
              {{ t('owners.disbursements.plan.actions.reject') }}
            </Button>
            <Button
              shape="pill"
              class="px-5"
              :disabled="mutation.isPending.value"
              data-testid="plan-review-approve"
              @click="approve"
            >
              <LoaderCircle
                v-if="mutation.isPending.value"
                class="animate-spin"
                aria-hidden="true"
              />
              {{ t('payouts.approvals.plan.approveSubmit') }}
            </Button>
          </template>
        </template>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
