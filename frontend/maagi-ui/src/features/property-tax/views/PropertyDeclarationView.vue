<!--
  PropertyDeclarationView — one property declaration (property tax redesign P1.3): where it stands in the workflow,
  the next step to take (review, prepare, mark ready, the owner's approval, the filing at the tax office, the
  acknowledgement), its deadlines (statutory, kept apart from the agency's internal targets), the form filled from
  the agency's data (taxpayer, parcel, lease rows annualised, rows the agent leaves out) and the declaration fee.
-->
<template>
  <div class="mx-auto w-full min-w-0 max-w-[1400px] space-y-6 px-4 py-6 sm:px-6 lg:px-8" data-testid="property-declaration">
    <div v-if="loading" class="space-y-3" aria-hidden="true">
      <div class="h-8 w-72 animate-pulse rounded-lg bg-surface-muted" />
      <div class="h-40 animate-pulse rounded-xl bg-surface-muted" />
    </div>
    <div v-else-if="loadError || !d" class="rounded-xl border border-danger-200 bg-danger-50 p-4 text-small text-danger-700" role="alert">{{ t('tax.declarations.loadErrorOne') }}</div>

    <template v-else>
      <DsPageHeader :title="titledName(d.owner.name, d.owner.salutation, t)">
        <template #eyebrow>
          <span class="flex flex-wrap items-center gap-x-1.5">
          <router-link :to="{ name: 'property-tax-declarations', query: { year: d.fiscal_year } }" class="inline-flex items-center gap-1 hover:text-ink">
            <ArrowLeftIcon class="h-3.5 w-3.5" aria-hidden="true" />{{ t('tax.declarations.backToList') }}
          </router-link>
          <span aria-hidden="true">·</span><span>{{ t('tax.declarations.headline', { kind: t(`tax.declarations.kind.${d.kind}`), year: d.fiscal_year }) }}</span>
          </span>
        </template>
        <template #actions>
          <DsBadge v-if="d.deadline_state !== 'on_track'" :tone="deadlineTone(d)" dot>{{ t(`tax.declarations.deadline.${d.deadline_state}`) }}</DsBadge>
          <DsBadge :tone="statusTone(d.status)" data-testid="property-declaration-status">{{ t(`tax.declarations.status.${d.status}`) }}</DsBadge>
        </template>
      </DsPageHeader>
      <p class="-mt-4 flex flex-wrap gap-x-2 text-body text-secondary-500">
        <router-link :to="{ name: 'property-tax-file', params: { id: d.dossier_id } }" class="font-medium text-primary-700 hover:underline">{{ d.asset_label }}</router-link>
        <span v-if="d.asset_authority_reference">· {{ d.asset_authority_reference }}</span>
        <span>· {{ categoryLabel(d.declaration_category) }}</span>
        <router-link :to="{ name: 'owner-tax-summary', params: { ownerCode: d.owner.id }, query: { year: d.fiscal_year } }" class="text-primary-700 hover:underline">
          · {{ t('tax.declarations.ownerTaxStatus') }}
        </router-link>
      </p>

      <!-- Progress -->
      <ol v-if="d.status !== 'cancelled'" class="flex flex-wrap gap-2" :aria-label="t('tax.declarations.progress')" data-testid="property-declaration-steps">
        <li
          v-for="(s, i) in steps"
          :key="s"
          class="inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-caption"
          :class="i < current ? 'bg-success-50 text-success-700' : i === current ? 'bg-primary-600 text-white' : 'bg-surface-muted text-secondary-500'"
          :aria-current="i === current ? 'step' : undefined"
        >
          <CheckIcon v-if="i < current" class="h-3.5 w-3.5" aria-hidden="true" />
          {{ i === current && d.status === 'no_filing_required' ? t('tax.declarations.status.no_filing_required') : t(`tax.declarations.step.${s}`) }}
        </li>
      </ol>

      <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <!-- Next step -->
        <DsCard :title="closed ? t('tax.declarations.outcome') : t('tax.declarations.nextStep')" class="lg:col-span-2" data-testid="property-declaration-next">
          <div class="space-y-4">
            <template v-if="can('record_review')">
              <p class="text-body text-secondary-700">{{ t('tax.declarations.review.help') }}</p>
              <DsField v-slot="{ id }" :label="t('tax.declarations.review.note')">
                <textarea :id="id" v-model="note" rows="2" class="w-full rounded-lg border-line text-body text-ink focus:border-primary-500 focus:ring-primary-500/30" :placeholder="t('tax.declarations.review.notePlaceholder')" />
              </DsField>
              <div class="flex flex-wrap gap-2">
                <DsButton :loading="acting" data-testid="property-declaration-review-required" @click="act({ action: 'record_review', outcome: 'declaration_required', note })">{{ t('tax.declarations.review.required') }}</DsButton>
                <DsButton variant="secondary" :loading="acting" data-testid="property-declaration-review-none" @click="act({ action: 'record_review', outcome: 'annual_review_only', note })">{{ t('tax.declarations.review.none') }}</DsButton>
              </div>
            </template>

            <template v-else-if="d.status === 'declaration_required'">
              <p class="text-body text-secondary-700">{{ t('tax.declarations.prepare.help', { year: d.fiscal_year - 1 }) }}</p>
              <DsButton :loading="acting" data-testid="property-declaration-prepare" @click="act({ action: 'prepare' })">{{ t('tax.declarations.prepare.button') }}</DsButton>
            </template>

            <template v-else-if="d.status === 'in_preparation'">
              <p class="text-body text-secondary-700">{{ t('tax.declarations.ready.help') }}</p>
              <div class="flex flex-wrap gap-2">
                <DsButton :loading="acting" data-testid="property-declaration-mark-ready" @click="act({ action: 'mark_ready' })">
                  {{ d.requires_owner_approval ? t('tax.declarations.ready.toOwner') : t('tax.declarations.ready.button') }}
                </DsButton>
                <DsButton variant="secondary" :loading="acting" data-testid="property-declaration-refresh" @click="act({ action: 'prepare' })">{{ t('tax.declarations.prepare.refresh') }}</DsButton>
              </div>
            </template>

            <template v-else-if="can('record_approval')">
              <p class="text-body text-secondary-700">{{ t('tax.declarations.approval.help') }}</p>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <DsField :label="t('tax.declarations.approval.date')">
                  <DsInput v-model="date" type="date" data-testid="property-declaration-approval-date" />
                </DsField>
                <DsField v-slot="{ id }" :label="t('tax.declarations.fileLabel')">
                  <input :id="id" type="file" class="block w-full text-small text-secondary-700 file:mr-3 file:rounded-lg file:border-0 file:bg-surface-muted file:px-3 file:py-2 file:text-small file:font-medium" accept="application/pdf,image/*" @change="pick" />
                </DsField>
              </div>
              <DsField v-slot="{ id }" :label="t('tax.declarations.approval.notePlaceholder')">
                <textarea :id="id" v-model="note" rows="2" class="w-full rounded-lg border-line text-body text-ink focus:border-primary-500 focus:ring-primary-500/30" />
              </DsField>
              <div class="flex flex-wrap gap-2">
                <DsButton :loading="acting" data-testid="property-declaration-approved" @click="withFile((file_id) => act({ action: 'record_approval', approved: true, date, note, file_id }))">{{ t('tax.declarations.approval.approved') }}</DsButton>
                <DsButton variant="secondary" :loading="acting" data-testid="property-declaration-corrections" @click="act({ action: 'record_approval', approved: false, note })">{{ t('tax.declarations.approval.corrections') }}</DsButton>
              </div>
            </template>

            <template v-else-if="can('submit')">
              <p class="text-body text-secondary-700">{{ d.fee.total ? t('tax.declarations.submit.helpFee', { fee: money(d.fee.total) }) : t('tax.declarations.submit.help') }}</p>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <DsField :label="t('tax.declarations.submit.date')">
                  <DsInput v-model="date" type="date" data-testid="property-declaration-submit-date" />
                </DsField>
                <DsField :label="t('tax.declarations.submit.reference')">
                  <DsInput v-model="reference" data-testid="property-declaration-submit-reference" />
                </DsField>
              </div>
              <DsButton :loading="acting" data-testid="property-declaration-submit" @click="act({ action: 'submit', date, reference, method: 'paper' })">{{ t('tax.declarations.submit.button') }}</DsButton>
            </template>

            <template v-else-if="can('acknowledge')">
              <p class="text-body text-secondary-700">{{ t('tax.declarations.ack.help') }}</p>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
                <DsField :label="t('tax.declarations.ack.date')">
                  <DsInput v-model="date" type="date" data-testid="property-declaration-ack-date" />
                </DsField>
                <DsField :label="t('tax.declarations.ack.reference')">
                  <DsInput v-model="reference" />
                </DsField>
                <DsField v-slot="{ id }" :label="t('tax.declarations.ack.file')">
                  <input :id="id" type="file" class="block w-full text-small text-secondary-700 file:mr-3 file:rounded-lg file:border-0 file:bg-surface-muted file:px-3 file:py-2 file:text-small file:font-medium" accept="application/pdf,image/*" @change="pick" />
                </DsField>
              </div>
              <DsButton :loading="acting" data-testid="property-declaration-acknowledge" @click="withFile((file_id) => act({ action: 'acknowledge', date, reference, file_id }))">{{ t('tax.declarations.ack.button') }}</DsButton>
            </template>

            <div v-else class="space-y-1 text-body text-secondary-700" data-testid="property-declaration-closed">
              <p v-if="d.status === 'cancelled'">{{ t('tax.declarations.cancelledBecause', { reason: d.cancelled_reason }) }}</p>
              <p v-if="d.status === 'no_filing_required'">{{ t('tax.declarations.closed.noFiling') }}</p>
              <p v-if="d.submitted_on">{{ t('tax.declarations.closed.filed', { date: formatCalendarDate(d.submitted_on), reference: d.submission_reference || '—' }) }}</p>
              <p v-if="d.acknowledged_on">{{ t('tax.declarations.closed.acknowledged', { date: formatCalendarDate(d.acknowledged_on), reference: d.acknowledgement_reference || '—' }) }}</p>
              <p v-if="d.review_note">{{ t('tax.declarations.closed.reviewNote', { note: d.review_note }) }}</p>
            </div>
          </div>

          <template v-if="canManage && (can('set_owner_approval') || can('cancel'))" #footer>
            <div class="flex flex-wrap items-center justify-between gap-3">
              <label v-if="can('set_owner_approval')" class="flex items-center gap-2 text-small text-secondary-700">
                <input
                  type="checkbox"
                  :checked="d.requires_owner_approval"
                  class="h-5 w-5 rounded border-line-strong text-primary-600 focus:ring-primary-500"
                  data-testid="property-declaration-owner-approval"
                  @change="act({ action: 'set_owner_approval', requires_owner_approval: ($event.target as HTMLInputElement).checked })"
                />
                {{ t('tax.declarations.ownerApprovalToggle') }}
              </label>
              <DsButton v-if="can('cancel')" variant="ghost" size="sm" class="ml-auto" data-testid="property-declaration-cancel" @click="cancel">{{ t('tax.declarations.cancel') }}</DsButton>
            </div>
          </template>
        </DsCard>

        <!-- Deadlines -->
        <DsCard :title="t('tax.declarations.deadlines')" data-testid="property-declaration-deadlines">
          <div class="space-y-5 text-small">
            <div>
              <p class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.statutory') }}</p>
              <p v-if="d.statutory_due_date" class="mt-1 text-card-title tabular-nums" :class="d.deadline_state === 'legally_overdue' ? 'text-danger-700' : 'text-ink'">{{ formatCalendarDate(d.statutory_due_date) }}</p>
              <p v-else class="mt-1 text-secondary-500">{{ t('tax.declarations.noStatutoryLong') }}</p>
              <div v-if="canManage && can('set_statutory_due_date')" class="mt-2 flex items-center gap-2">
                <DsInput v-model="statutory" type="date" size="sm" :aria-label="t('tax.declarations.statutory')" data-testid="property-declaration-statutory" />
                <DsButton size="sm" variant="secondary" :disabled="statutory === (d.statutory_due_date ?? '').slice(0, 10)" @click="act({ action: 'set_statutory_due_date', date: statutory })">{{ t('tax.declarations.save') }}</DsButton>
              </div>
            </div>
            <div>
              <p class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.internalTargets') }}</p>
              <dl v-if="shownTargets.length" class="mt-1 divide-y divide-line">
                <div v-for="k in shownTargets" :key="k" class="flex justify-between gap-3 py-1.5">
                  <dt class="text-secondary-700">{{ t(`tax.declarations.target.${k}`) }}</dt>
                  <dd class="tabular-nums" :class="isNextTarget(k) && d.deadline_state === 'past_internal_target' ? 'font-medium text-warning-700' : 'text-ink'">{{ formatCalendarDate(d.internal_targets[k]!) }}</dd>
                </div>
              </dl>
              <p v-else class="mt-1 text-secondary-500">—</p>
            </div>
            <div v-if="d.trigger">
              <p class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.trigger') }}</p>
              <p class="mt-1 text-ink">{{ triggerLabel(d.trigger) }}<template v-if="d.discovery_date"> · {{ t('tax.declarations.discovered', { date: formatCalendarDate(d.discovery_date) }) }}</template></p>
              <p v-if="d.trigger_note" class="text-secondary-700">{{ d.trigger_note }}</p>
            </div>
          </div>
        </DsCard>
      </div>

      <!-- The form -->
      <DsCard
        v-if="d.form"
        :title="t('tax.declarations.form.title')"
        :subtitle="t('tax.declarations.form.preparedAt', { date: formatCalendarDate(d.form_prepared_at!) })"
        padding="none"
        data-testid="property-declaration-form"
      >
        <div class="grid grid-cols-1 gap-6 p-5 md:grid-cols-2">
          <div class="text-small">
            <h3 class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.form.taxpayer') }}</h3>
            <p class="mt-1 font-medium text-ink">{{ titledName(d.form.taxpayer.name, d.form.taxpayer.salutation, t) }}</p>
            <p :class="d.form.taxpayer.has_account_number ? 'text-secondary-700' : 'text-warning-700'">
              {{ d.form.taxpayer.has_account_number ? t('tax.declarations.form.account', { last4: d.form.taxpayer.account_number_last4 }) : t('tax.declarations.form.noAccount') }}
            </p>
            <p v-if="d.form.taxpayer.address || d.form.taxpayer.city" class="text-secondary-700">{{ [d.form.taxpayer.address, d.form.taxpayer.city].filter(Boolean).join(', ') }}</p>
            <p v-if="d.form.taxpayer.phone" class="text-secondary-700">{{ d.form.taxpayer.phone }}</p>
          </div>
          <div class="text-small">
            <h3 class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.form.parcel') }}</h3>
            <p class="mt-1 font-medium text-ink">{{ d.form.asset_label }}<template v-if="d.form.cadastral_reference"> · {{ d.form.cadastral_reference }}</template></p>
            <ul class="text-secondary-700">
              <li v-for="p in d.form.properties" :key="p.property_id">
                {{ p.title }}<template v-if="placeOf(p)"> — {{ placeOf(p) }}</template>
              </li>
            </ul>
          </div>
        </div>

        <div class="border-t border-line">
          <h3 class="px-5 pt-4 text-card-title text-ink">{{ t('tax.declarations.form.leases', { year: d.form.reference_year }) }}</h3>
          <p v-if="!d.form.leases.length" class="px-5 pb-4 pt-1 text-small text-secondary-500">{{ t('tax.declarations.form.noLeases') }}</p>
          <div v-else class="mt-2 overflow-x-auto">
            <table class="w-full text-small">
              <thead class="bg-surface-muted text-left text-caption uppercase tracking-wide text-secondary-500">
                <tr>
                  <th scope="col" class="px-5 py-2">{{ t('tax.declarations.form.renter') }}</th>
                  <th scope="col" class="px-4 py-2">{{ t('tax.declarations.form.period') }}</th>
                  <th scope="col" class="px-4 py-2 text-right">{{ t('tax.declarations.form.monthlyIn', { currency: symbol }) }}</th>
                  <th scope="col" class="px-4 py-2 text-right">{{ t('tax.declarations.form.annualIn', { currency: symbol }) }}</th>
                  <th scope="col" class="px-5 py-2 text-right">{{ t('tax.declarations.form.onForm') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="l in d.form.leases" :key="l.lease_id" class="border-t border-line" :class="l.included ? 'text-ink' : 'text-secondary-400'" :data-testid="`property-declaration-lease-${l.lease_id}`">
                  <td class="px-5 py-2.5">
                    {{ l.renter_name || '—' }}<span v-if="l.unit" class="text-secondary-500"> · {{ l.unit }}</span>
                    <span v-if="!l.included && l.exclude_reason" class="block text-caption font-normal">{{ t('tax.declarations.form.leftOut', { reason: l.exclude_reason }) }}</span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-2.5 tabular-nums">
                    {{ l.start_date ? formatCalendarDate(l.start_date) : '' }} – {{ l.end_date ? formatCalendarDate(l.end_date) : '' }}
                    <span class="block text-caption font-normal text-secondary-500">{{ t('tax.declarations.form.months', { count: l.months_in_year }, l.months_in_year) }}</span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-2.5 text-right tabular-nums">{{ amount(l.monthly_rent) }}</td>
                  <td class="whitespace-nowrap px-4 py-2.5 text-right tabular-nums">{{ amount(l.annual_rent) }}</td>
                  <td class="px-5 py-2.5 text-right">
                    <input
                      type="checkbox"
                      :checked="l.included"
                      :disabled="!canManage || !can('set_lease') || acting"
                      class="h-5 w-5 rounded border-line-strong text-primary-600 focus:ring-primary-500 disabled:opacity-50"
                      :aria-label="t('tax.declarations.form.onForm')"
                      :data-testid="`property-declaration-lease-toggle-${l.lease_id}`"
                      @change="toggleLease(l.lease_id, ($event.target as HTMLInputElement).checked)"
                    />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <dl class="grid grid-cols-2 gap-4 border-t border-line p-5 text-small sm:grid-cols-4" data-testid="property-declaration-fee">
          <div>
            <dt class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.form.rentalValue') }}</dt>
            <dd class="mt-1 text-card-title tabular-nums text-ink">{{ money(d.annual_rental_value) }}</dd>
          </div>
          <div>
            <dt class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.fee.scale') }}</dt>
            <dd class="mt-1 tabular-nums text-ink">{{ money(d.fee.scale) }}</dd>
          </div>
          <div>
            <dt class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.fee.charged') }}</dt>
            <dd class="mt-1 tabular-nums text-ink">{{ t('tax.declarations.fee.breakdown', { excl: money(d.fee.excl_vat), vat: money(d.fee.vat) }) }}</dd>
          </div>
          <div>
            <dt class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.declarations.fee.total') }}</dt>
            <dd class="mt-1 text-card-title tabular-nums text-ink" data-testid="property-declaration-fee-total">{{ money(d.fee.total) }}</dd>
            <dd v-if="d.fee_charged_at" class="mt-0.5"><DsBadge tone="success" size="sm">{{ t('tax.declarations.fee.chargedOn', { date: formatCalendarDate(d.fee_charged_at) }) }}</DsBadge></dd>
            <dd v-else-if="d.fee.policy === 'waived'" class="mt-0.5 text-caption font-normal text-secondary-500">{{ t('tax.declarations.fee.waived') }}</dd>
          </div>
        </dl>
      </DsCard>

      <!-- Notes -->
      <DsCard :title="t('tax.declarations.notes')">
        <DsField v-slot="{ id }" :label="t('tax.declarations.notes')" class="[&>label]:sr-only">
          <textarea :id="id" v-model="notes" rows="2" class="w-full rounded-lg border-line text-body text-ink focus:border-primary-500 focus:ring-primary-500/30 disabled:bg-surface-muted" :disabled="!canManage || !can('notes')" />
        </DsField>
        <DsButton v-if="canManage && can('notes')" size="sm" variant="secondary" class="mt-3" :disabled="notes === (d.notes ?? '')" @click="act({ action: 'notes', note: notes })">{{ t('tax.declarations.save') }}</DsButton>
      </DsCard>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { DsBadge, DsButton, DsCard, DsField, DsInput, DsPageHeader } from '@/shared/components/ds'
import {
  getDeclaration,
  updateDeclaration,
  type Declaration,
  type DeclarationAction,
  type DeclarationFormProperty,
  type UpdateDeclaration
} from '@/services/propertyDeclarationApi'
import { uploadFile } from '@/services/fileUploadService'
import { useToast } from '@/composables/useToast'
import { promptDialog } from '@/composables/useConfirmDialog'
import { currencySymbol, formatAmount, formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { useSupplementaryTriggers } from '../composables/useSupplementaryTriggers'
import { taxApiError } from '../utils/taxApiError'
import { deadlineTone, statusTone, stepIndex, stepsFor } from '../utils/declarations'

const { t, te } = useI18n()
const route = useRoute()
const toast = useToast()
const { canManageTax: canManage } = useTaxPermissions()

const TARGET_KEYS = ['review', 'preparation', 'approval', 'filing'] as const
const UPLOAD = { entityType: 'tax_declaration', category: 'financial_document' }

const d = ref<Declaration | null>(null)
const loading = ref(true)
const loadError = ref(false)
const acting = ref(false)
const note = ref('')
const notes = ref('')
const reference = ref('')
const statutory = ref('')
const date = ref(new Date().toISOString().slice(0, 10))
const picked = ref<File | null>(null)

const steps = computed(() => (d.value ? stepsFor(d.value) : []))
const current = computed(() => (d.value ? stepIndex(d.value) : 0))
const can = (a: DeclarationAction) => canManage.value && !!d.value?.actions.includes(a)
const money = (minor: number) => {
  const c = d.value?.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, c), c)
}
const amount = (minor: number) => {
  const c = d.value?.currency || 'XOF'
  return formatAmount(fromMinorUnits(minor, c), c)
}
const symbol = computed(() => currencySymbol(d.value?.currency || 'XOF'))
const closed = computed(() => !!d.value && ['cancelled', 'no_filing_required', 'acknowledged'].includes(d.value.status))
const shownTargets = computed(() => TARGET_KEYS.filter((k) => !!d.value?.internal_targets[k]))
const isNextTarget = (k: (typeof TARGET_KEYS)[number]) => !!d.value?.next_target && d.value.internal_targets[k] === d.value.next_target
const categoryLabel = (code: string) => (code && te(`tax.declarations.categories.${code}`) ? t(`tax.declarations.categories.${code}`) : t('tax.declarations.categories.unclassified'))
const { labelOf: triggerLabel, load: loadTriggers } = useSupplementaryTriggers()
const placeOf = (p: DeclarationFormProperty) =>
  [p.address, p.neighborhood, p.district || p.municipality, p.lot_number && t('tax.declarations.form.lot', { lot: p.lot_number }), p.block && t('tax.declarations.form.block', { block: p.block })]
    .filter(Boolean)
    .join(', ')

function sync(x: Declaration): void {
  d.value = x
  notes.value = x.notes ?? ''
  statutory.value = (x.statutory_due_date ?? '').slice(0, 10)
}

function errorMessage(err: unknown): string {
  const { code } = taxApiError(err)
  const key = code ? `tax.declarations.errors.${code.replace(/\./g, '_')}` : ''
  return key && te(key) ? t(key) : t('tax.declarations.actionError')
}

async function act(body: UpdateDeclaration): Promise<void> {
  if (!d.value) return
  acting.value = true
  try {
    sync(await updateDeclaration(d.value.id, body))
    note.value = ''
    reference.value = ''
    picked.value = null
    toast.success(t('tax.declarations.saved'))
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

function pick(e: Event): void {
  picked.value = (e.target as HTMLInputElement).files?.[0] ?? null
}

async function withFile(fn: (fileId?: string) => Promise<void>): Promise<void> {
  if (!picked.value) return fn(undefined)
  acting.value = true
  try {
    const { id } = await uploadFile(picked.value, { ...UPLOAD, entityId: d.value?.id })
    acting.value = false
    await fn(id)
  } catch (err) {
    acting.value = false
    toast.error(errorMessage(err))
  }
}

async function toggleLease(leaseId: string, included: boolean): Promise<void> {
  if (included) return act({ action: 'set_lease', lease_id: leaseId, included })
  const reason = await promptDialog({ message: t('tax.declarations.form.leaveOutPrompt'), inputLabel: t('tax.declarations.form.reason'), required: true })
  if (!reason) {
    if (d.value) d.value = { ...d.value }
    return
  }
  await act({ action: 'set_lease', lease_id: leaseId, included, reason })
}

async function cancel(): Promise<void> {
  const reason = await promptDialog({
    title: t('tax.declarations.cancelTitle'),
    message: t('tax.declarations.cancelPrompt'),
    inputLabel: t('tax.declarations.form.reason'),
    required: true,
    tone: 'danger',
    confirmLabel: t('tax.declarations.cancel')
  })
  if (!reason) return
  await act({ action: 'cancel', reason })
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    sync(await getDeclaration(String(route.params.id)))
    if (d.value?.trigger) void loadTriggers(d.value.fiscal_year)
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

watch(() => route.params.id, () => void load())
onMounted(load)
</script>
