<template>
  <div class="space-y-4" data-testid="approvals-tab">
    <!-- What needs a person, and what is only watched. Each card opens its section. -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <PaymentCenterKpiCard
        :label="t('paymentCenter.approvals.cards.approvals')"
        :value="String(groupCount('approval'))"
        :sub="t('paymentCenter.approvals.cards.approvalsSub')"
        :icon="PencilSquareIcon"
        tone="amber"
        :active="section === 'queue' && groupFilter === 'approval'"
        data-testid="approvals-card-approval"
        @click="showGroup('approval')"
      />
      <PaymentCenterKpiCard
        :label="t('paymentCenter.approvals.cards.exceptions')"
        :value="String(groupCount('exception'))"
        :sub="t('paymentCenter.approvals.cards.exceptionsSub')"
        :icon="ExclamationTriangleIcon"
        tone="red"
        :active="section === 'queue' && groupFilter === 'exception'"
        data-testid="approvals-card-exception"
        @click="showGroup('exception')"
      />
      <PaymentCenterKpiCard
        :label="t('paymentCenter.approvals.cards.mine')"
        :value="String(mineCount)"
        :sub="t('paymentCenter.approvals.cards.mineSub')"
        :icon="UserIcon"
        tone="blue"
        :active="section === 'queue' && handler === 'me'"
        data-testid="approvals-card-mine"
        @click="showMine"
      />
      <PaymentCenterKpiCard
        :label="t('paymentCenter.approvals.cards.receivables')"
        :value="money(owedTotal, owedCurrency)"
        :sub="t('paymentCenter.approvals.cards.receivablesSub', { count: groupCount('monitoring') }, groupCount('monitoring'))"
        :icon="ArrowPathIcon"
        tone="violet"
        :active="section === 'monitoring'"
        data-testid="approvals-card-monitoring"
        @click="setSection('monitoring')"
      />
    </div>

    <!-- Sections: the work queue, what is only monitored, and what was closed. -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <nav class="flex gap-1 rounded-lg bg-gray-100 p-1" :aria-label="t('paymentCenter.approvals.sections.label')">
        <button
          v-for="sec in SECTIONS"
          :key="sec"
          type="button"
          class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
          :class="section === sec ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-600 hover:text-gray-900'"
          :aria-pressed="section === sec"
          :data-testid="`approvals-section-${sec}`"
          @click="setSection(sec)"
        >
          {{ t(`paymentCenter.approvals.sections.${sec}`) }}
          <span class="ml-1 tabular-nums text-gray-500">{{ sectionCount(sec) }}</span>
        </button>
      </nav>
      <div class="flex flex-wrap items-center gap-3">
        <label class="flex items-center gap-2 text-sm text-gray-600" for="approvals-kind">
          {{ t('paymentCenter.approvals.filters.type') }}
          <select id="approvals-kind" v-model="kindFilter" class="rounded-md border-gray-300 py-1.5 pr-8 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500" data-testid="approvals-kind">
            <option value="">{{ t('paymentCenter.approvals.all') }}</option>
            <option v-for="k in sectionKinds" :key="k" :value="k">{{ t(`paymentCenter.approvals.kind.${k}`) }}</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-gray-600" for="approvals-handler">
          {{ t('paymentCenter.approvals.filters.handler') }}
          <select id="approvals-handler" v-model="handler" class="rounded-md border-gray-300 py-1.5 pr-8 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500" data-testid="approvals-handler">
            <option value="">{{ t('paymentCenter.approvals.filters.anyone') }}</option>
            <option value="queue">{{ t('paymentCenter.approvals.agencyQueue') }}</option>
            <option value="me">{{ t('paymentCenter.approvals.me') }}</option>
            <option v-for="m in otherMembers" :key="m.id" :value="m.id">{{ m.name }}</option>
          </select>
        </label>
      </div>
    </div>

    <p v-if="section === 'monitoring'" class="rounded-lg bg-violet-50 px-4 py-2.5 text-sm text-violet-900" data-testid="approvals-monitoring-hint">
      {{ t('paymentCenter.approvals.monitoringHint') }}
    </p>

    <div v-if="loading && !loaded" class="rounded-xl border border-gray-200 bg-white py-16 text-center text-sm text-gray-500" data-testid="approvals-loading">
      {{ t('paymentCenter.approvals.loading') }}
    </div>
    <div v-else-if="error" class="rounded-xl bg-red-50 p-4 text-sm text-red-700" data-testid="approvals-error">
      {{ t('paymentCenter.approvals.loadFailed') }}
    </div>
    <div v-else-if="visible.length === 0" class="rounded-xl border border-dashed border-gray-300 bg-white py-14 text-center" data-testid="approvals-empty">
      <CheckBadgeIcon class="mx-auto h-10 w-10 text-gray-300" aria-hidden="true" />
      <p class="mt-3 text-sm font-medium text-gray-900">{{ emptyText }}</p>
    </div>

    <div v-else class="overflow-x-auto rounded-xl border border-gray-200 bg-white shadow-sm">
      <table class="w-full divide-y divide-gray-200" data-testid="approvals-table">
        <thead class="bg-gray-50">
          <tr>
            <th scope="col" class="w-10 py-2.5 pl-4 pr-1">
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :checked="allSelected"
                :aria-label="t('paymentCenter.approvals.selectAll')"
                data-testid="approvals-select-all"
                @change="toggleAll"
              >
            </th>
            <th scope="col" :class="th('left', 'pl-2 pr-3')">{{ t('paymentCenter.approvals.col.item') }}</th>
            <th scope="col" :class="th('right')">{{ t('paymentCenter.approvals.col.amount') }}</th>
            <th scope="col" :class="th('left')">{{ t('paymentCenter.approvals.col.since') }}</th>
            <th scope="col" :class="th('left')">{{ t('paymentCenter.approvals.col.assignee') }}</th>
            <th scope="col" :class="th('left')">{{ t('paymentCenter.approvals.col.status') }}</th>
            <th scope="col" :class="th('right', 'px-4')"><span class="sr-only">{{ t('paymentCenter.approvals.col.actions') }}</span></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="item in visible" :key="item.key" :data-testid="`approval-${item.key}`">
            <td class="py-3 pl-4 pr-1 align-top">
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :checked="selected.has(item.key)"
                :aria-label="t('paymentCenter.approvals.selectOne', { name: titledName(item.payeeName, item.payeeSalutation, t) })"
                :data-testid="`approval-select-${item.key}`"
                @change="toggle(item.key)"
              >
            </td>
            <td class="py-3 pl-2 pr-3 align-top">
              <p class="text-xs font-medium" :class="KIND_STYLE[item.kind].text">{{ t(`paymentCenter.approvals.kind.${item.kind}`) }}</p>
              <p class="mt-0.5 text-sm font-medium text-gray-900">
                <router-link
                  v-if="item.kind === 'payout_held' && item.payeeType === 'owner' && item.payeeId"
                  :to="{ name: 'owners-detail', params: { id: item.payeeId } }"
                  class="text-primary-700 underline hover:no-underline"
                  :data-testid="`approval-payee-${item.key}`"
                >{{ titledName(item.payeeName, item.payeeSalutation, t) || t('paymentCenter.approvals.unknownPayee') }}</router-link>
                <template v-else>{{ titledName(item.payeeName, item.payeeSalutation, t) || t('paymentCenter.approvals.unknownPayee') }}</template>
              </p>
              <p class="text-xs text-gray-500">
                <template v-if="item.kind === 'statement_line'">{{ item.description }}</template>
                <template v-else>{{ t(`paymentCenter.approvals.hint.${item.kind}`, { count: Number(item.detail) || 0 }, Number(item.detail) || 0) }}</template>
                <template v-if="item.reference">
                  ·
                  <button
                    v-if="item.batchId"
                    type="button"
                    class="font-medium text-primary-700 underline hover:no-underline"
                    :data-testid="`approval-batch-${item.key}`"
                    @click="emit('viewBatch', item.batchId)"
                  >{{ item.reference }}</button>
                  <span v-else>{{ item.reference }}</span>
                </template>
              </p>
              <p v-if="item.kind === 'statement_line'" class="mt-0.5 text-xs text-amber-800">{{ reasonText(item.detail) }}</p>
              <p v-else-if="item.kind === 'payout_held'" class="mt-0.5 text-xs text-amber-800" :data-testid="`approval-held-${item.key}`">{{ heldReasonText(item.detail) }}</p>
              <p v-else-if="item.detail && item.kind !== 'recovery_plan'" class="mt-0.5 text-xs text-red-700">{{ item.detail }}</p>
              <p v-if="item.note" class="mt-1 flex items-start gap-1 text-xs text-gray-600" :data-testid="`approval-note-${item.key}`">
                <ChatBubbleLeftEllipsisIcon class="mt-px h-3.5 w-3.5 flex-none text-gray-400" aria-hidden="true" />
                <span>{{ item.note }}<template v-if="item.noteBy"> — {{ item.noteBy }}</template></span>
              </p>
            </td>
            <td class="whitespace-nowrap px-3 py-3 text-right align-top text-sm font-medium tabular-nums text-gray-900">
              {{ item.amount ? money(item.amount, item.currency) : '—' }}
            </td>
            <td class="whitespace-nowrap px-3 py-3 align-top text-sm text-gray-600">
              {{ item.since ? formatCalendarDate(item.since) : '—' }}
            </td>
            <td class="whitespace-nowrap px-3 py-3 align-top text-sm text-gray-700" :data-testid="`approval-assignee-${item.key}`">
              {{ assigneeLabel(item) }}
            </td>
            <td class="px-3 py-3 align-top">
              <span class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium" :class="statusStyle(item)" :data-testid="`approval-status-${item.key}`">
                <span class="h-1.5 w-1.5 rounded-full" :class="KIND_STYLE[item.kind].dot" aria-hidden="true" />
                {{ statusLabel(item) }}
              </span>
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right align-top">
              <div class="relative flex items-center justify-end gap-1.5">
                <button
                  v-if="section !== 'closed'"
                  type="button"
                  class="px-3 py-1 text-sm"
                  :class="item.group === 'monitoring' ? 'btn-secondary' : 'btn-primary'"
                  :disabled="busyKey === item.key"
                  :data-testid="`approval-primary-${item.key}`"
                  @click="primary(item)"
                >
                  {{ t(`paymentCenter.approvals.primary.${item.kind}`) }}
                </button>
                <button
                  type="button"
                  class="rounded-md p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
                  :aria-label="t('paymentCenter.approvals.menu.label', { name: titledName(item.payeeName, item.payeeSalutation, t) })"
                  :aria-expanded="menuKey === item.key"
                  :data-testid="`approval-menu-${item.key}`"
                  @click.stop="toggleMenu(item.key, $event)"
                >
                  <EllipsisVerticalIcon class="h-5 w-5" aria-hidden="true" />
                </button>
                <div
                  v-if="menuKey === item.key"
                  class="fixed z-40 w-56 rounded-lg border border-gray-200 bg-white py-1 text-left shadow-lg"
                  :style="menuStyle"
                  role="menu"
                  :data-testid="`approval-menu-list-${item.key}`"
                  @click.stop
                >
                  <button type="button" role="menuitem" class="menu-row" @click="run(() => view(item))">
                    <DocumentTextIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.menu.view') }}
                  </button>
                  <template v-if="section !== 'closed'">
                    <button
                      v-if="item.kind === 'owes_agency'"
                      type="button"
                      role="menuitem"
                      class="menu-row"
                      :data-testid="`approval-recovery-${item.key}`"
                      @click="run(() => openRecovery(item))"
                    >
                      <CalendarDaysIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.recovery.create.menu') }}
                    </button>
                    <button v-if="item.kind === 'advance_approval'" type="button" role="menuitem" class="menu-row" :data-testid="`approval-reject-${item.key}`" @click="run(() => reject(item))">
                      <XCircleIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.actions.reject') }}
                    </button>
                    <button type="button" role="menuitem" class="menu-row" :data-testid="`approval-assign-me-${item.key}`" @click="run(() => assign([item.key], currentUserId))">
                      <UserIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.menu.assignMe') }}
                    </button>
                    <button type="button" role="menuitem" class="menu-row" :data-testid="`approval-reassign-${item.key}`" @click="run(() => openReassign([item.key], item.assigneeId))">
                      <UsersIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.menu.reassign') }}
                    </button>
                  </template>
                  <button type="button" role="menuitem" class="menu-row" :data-testid="`approval-note-action-${item.key}`" @click="run(() => openNote(item))">
                    <ChatBubbleLeftEllipsisIcon class="h-4 w-4" aria-hidden="true" />{{ item.note ? t('paymentCenter.approvals.menu.editNote') : t('paymentCenter.approvals.menu.addNote') }}
                  </button>
                  <div class="my-1 border-t border-gray-100" />
                  <template v-if="section !== 'closed' && item.kind !== 'statement_line'">
                    <button type="button" role="menuitem" class="menu-row" :data-testid="`approval-resolve-${item.key}`" @click="run(() => close([item], 'resolve'))">
                      <CheckIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.menu.resolve') }}
                    </button>
                    <button type="button" role="menuitem" class="menu-row text-red-700" :data-testid="`approval-dismiss-${item.key}`" @click="run(() => close([item], 'dismiss'))">
                      <TrashIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.menu.dismiss') }}
                    </button>
                  </template>
                  <button v-else-if="section === 'closed'" type="button" role="menuitem" class="menu-row" :data-testid="`approval-reopen-${item.key}`" @click="run(() => reopen(item))">
                    <ArrowUturnLeftIcon class="h-4 w-4" aria-hidden="true" />{{ t('paymentCenter.approvals.menu.reopen') }}
                  </button>
                </div>
              </div>
              <p v-if="rowError[item.key]" class="mt-1 whitespace-normal text-right text-xs text-red-700" role="alert" :data-testid="`approval-error-${item.key}`">{{ rowError[item.key] }}</p>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Bulk actions on the selected items -->
    <div
      v-if="selected.size > 0"
      class="sticky bottom-4 z-10 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-gray-200 bg-white px-4 py-3 shadow-lg"
      data-testid="approvals-bulk"
    >
      <span class="text-sm font-medium text-gray-900">{{ t('paymentCenter.approvals.bulk.selected', { count: selected.size }, selected.size) }}</span>
      <div class="flex flex-wrap gap-2">
        <button type="button" class="btn-secondary text-sm" data-testid="approvals-bulk-assign-me" @click="assign([...selected], currentUserId)">
          {{ t('paymentCenter.approvals.menu.assignMe') }}
        </button>
        <button type="button" class="btn-secondary text-sm" data-testid="approvals-bulk-reassign" @click="openReassign([...selected], null)">
          {{ t('paymentCenter.approvals.menu.reassign') }}
        </button>
        <button v-if="section !== 'closed'" type="button" class="btn-primary text-sm" data-testid="approvals-bulk-resolve" @click="close(selectedItems.filter(i => i.kind !== 'statement_line'), 'resolve')">
          {{ t('paymentCenter.approvals.menu.resolve') }}
        </button>
      </div>
    </div>

    <!-- Note dialog -->
    <div v-if="noteFor" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" data-testid="approvals-note-dialog" @click.self="noteFor = null">
      <form class="w-full max-w-md rounded-xl bg-white p-6 shadow-2xl" @submit.prevent="saveNote">
        <h3 class="text-base font-semibold text-gray-900">{{ t('paymentCenter.approvals.noteDialog.title') }}</h3>
        <p class="mt-1 text-sm text-gray-600">{{ titledName(noteFor.payeeName, noteFor.payeeSalutation, t) }} · {{ t(`paymentCenter.approvals.kind.${noteFor.kind}`) }}</p>
        <label for="approvals-note-text" class="sr-only">{{ t('paymentCenter.approvals.noteDialog.title') }}</label>
        <textarea
          id="approvals-note-text"
          v-model="noteText"
          rows="4"
          maxlength="1000"
          class="mt-3 block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
          :placeholder="t('paymentCenter.approvals.noteDialog.placeholder')"
          data-testid="approvals-note-text"
        />
        <div class="mt-4 flex justify-end gap-2">
          <button type="button" class="btn-secondary text-sm" @click="noteFor = null">{{ t('common.cancel') }}</button>
          <button type="submit" class="btn-primary text-sm" data-testid="approvals-note-save">{{ t('paymentCenter.approvals.noteDialog.save') }}</button>
        </div>
      </form>
    </div>

    <!-- Reassign dialog -->
    <div v-if="reassignKeys.length" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" data-testid="approvals-reassign-dialog" @click.self="reassignKeys = []">
      <form class="w-full max-w-sm rounded-xl bg-white p-6 shadow-2xl" @submit.prevent="saveReassign">
        <h3 class="text-base font-semibold text-gray-900">{{ t('paymentCenter.approvals.reassignDialog.title', { count: reassignKeys.length }, reassignKeys.length) }}</h3>
        <label for="approvals-reassign-to" class="mt-4 block text-sm font-medium text-gray-700">{{ t('paymentCenter.approvals.col.assignee') }}</label>
        <select id="approvals-reassign-to" v-model="reassignTo" class="mt-1 block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500" data-testid="approvals-reassign-to">
          <option value="">{{ t('paymentCenter.approvals.agencyQueue') }}</option>
          <option v-if="currentUserId" :value="currentUserId">{{ t('paymentCenter.approvals.me') }}</option>
          <option v-for="m in otherMembers" :key="m.id" :value="m.id">{{ m.name }}</option>
        </select>
        <div class="mt-4 flex justify-end gap-2">
          <button type="button" class="btn-secondary text-sm" @click="reassignKeys = []">{{ t('common.cancel') }}</button>
          <button type="submit" class="btn-primary text-sm" data-testid="approvals-reassign-save">{{ t('paymentCenter.approvals.reassignDialog.save') }}</button>
        </div>
      </form>
    </div>

    <SortOutLineDialog v-if="sortingOut" :item="sortingOut" @close="sortingOut = null" @done="onSortedOut" />

    <OwnerFundsDrawer v-model="sheetOpen" :owner-id="sheetOwnerId" @disburse="emit('disburse', $event)" />

    <RecoveryPlanDialog
      v-if="recoveryFor"
      v-model="recoveryOpen"
      :owner-id="recoveryFor.payeeId"
      :owner-name="titledName(recoveryFor.payeeName, recoveryFor.payeeSalutation, t)"
      :owed="recoveryFor.amount"
      :currency="recoveryFor.currency"
      @created="onPlanChanged"
    />

    <!-- A recovery plan waiting for the agency owner: its schedule, approve or reject. -->
    <Teleport to="body">
      <div
        v-if="planOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.recovery.panel.dialogTitle')"
        data-testid="recovery-plan-review"
        @click.self="planOpen = false"
        @keydown.esc="planOpen = false"
      >
        <div class="max-h-full w-full max-w-lg overflow-y-auto rounded-lg bg-white shadow-xl">
          <div class="flex items-center justify-between px-4 pt-4">
            <h3 class="text-base font-semibold text-gray-900">{{ t('paymentCenter.recovery.panel.dialogTitle') }}<template v-if="plan"> · {{ titledName(plan.ownerName, plan.ownerSalutation, t) }}</template></h3>
            <button type="button" class="rounded-md p-1 text-gray-500 hover:bg-gray-100" :aria-label="t('common.close')" @click="planOpen = false">
              <XMarkIcon class="h-5 w-5" aria-hidden="true" />
            </button>
          </div>
          <div class="p-4">
            <RecoveryPlanPanel v-if="plan" :plan="plan" @changed="onPlanChanged" />
            <p v-else-if="planError" class="text-sm text-red-700" role="alert">{{ planError }}</p>
            <p v-else class="text-sm text-gray-500">{{ t('common.loading') }}</p>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRouter } from 'vue-router'
import {
  ArrowPathIcon,
  ArrowUturnLeftIcon,
  CalendarDaysIcon,
  ChatBubbleLeftEllipsisIcon,
  CheckBadgeIcon,
  CheckIcon,
  DocumentTextIcon,
  EllipsisVerticalIcon,
  ExclamationTriangleIcon,
  PencilSquareIcon,
  TrashIcon,
  UserIcon,
  UsersIcon,
  XCircleIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useTeamMembers } from '@/composables/useTeamMembers'
import { confirmDialog, promptDialog } from '@/composables/useConfirmDialog'
import {
  paymentExceptionsApi,
  type PaymentException,
  type PaymentExceptionGroup,
  type PaymentExceptionKind,
} from '@/services/paymentExceptionsApi'
import { ownerAdvanceApi } from '@/services/ownerAdvanceApi'
import type { OwnerFundsSummary } from '@/services/ownerFundsApi'
import { advanceErrorMessage } from '@/features/owners/utils/advanceErrors'
import OwnerFundsDrawer from '../funds/OwnerFundsDrawer.vue'
import RecoveryPlanDialog from '../recovery/RecoveryPlanDialog.vue'
import RecoveryPlanPanel from '../recovery/RecoveryPlanPanel.vue'
import SortOutLineDialog from './SortOutLineDialog.vue'
import { recoveryPlansApi, type RecoveryPlan } from '@/services/recoveryPlansApi'
import PaymentCenterKpiCard from '../PaymentCenterKpiCard.vue'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

/**
 * Payment Center › Approvals and exceptions. "To handle" is the work queue (approvals: advances and
 * signatures; exceptions: missing bank details, failed payments, imported statement lines to sort
 * out). A statement line is closed only by sorting it out, never by resolving or dismissing it. "Monitoring" is apart: owners who
 * owe the agency (recovered from their next collections) and money not cleared yet — watched, not
 * counted as work. "Resolved" lists what someone marked resolved or dismissed; an item comes back
 * by itself when its amount changes.
 */
const emit = defineEmits<{
  (e: 'loaded', total: number): void
  (e: 'openDisbursement', id: string): void
  (e: 'viewBatch', id: string): void
  (e: 'disburse', owner: OwnerFundsSummary): void
  (e: 'changed'): void
}>()

type Section = 'queue' | 'monitoring' | 'closed'
const SECTIONS: Section[] = ['queue', 'monitoring', 'closed']
const QUEUE_KINDS: PaymentExceptionKind[] = ['advance_approval', 'recovery_plan', 'signature', 'missing_bank', 'failed_payment', 'payout_held', 'statement_line']
const MONITORING_KINDS: PaymentExceptionKind[] = ['owes_agency', 'waiting_clearance']

const { t, te } = useI18n()
const router = useRouter()
const auth = useAuthStore()
const { members, load: loadMembers } = useTeamMembers()

const open = ref<PaymentException[]>([])
const closed = ref<PaymentException[]>([])
const groupCounts = ref<Partial<Record<PaymentExceptionGroup, number>>>({})
const owedTotal = ref(0)
const owedCurrency = ref('XOF')
const closedTotal = ref(0)
const section = ref<Section>('queue')
const groupFilter = ref<'' | PaymentExceptionGroup>('')
const kindFilter = ref<'' | PaymentExceptionKind>('')
const handler = ref('')
const loading = ref(false)
const loaded = ref(false)
const error = ref(false)
const busyKey = ref('')
const menuKey = ref('')
const rowError = reactive<Record<string, string>>({})
const selected = ref<Set<string>>(new Set())
const noteFor = ref<PaymentException | null>(null)
const noteText = ref('')
const reassignKeys = ref<string[]>([])
const reassignTo = ref('')
const sheetOpen = ref(false)
const sheetOwnerId = ref<string | null>(null)
const recoveryFor = ref<PaymentException | null>(null)
const recoveryOpen = ref(false)
const planOpen = ref(false)
const plan = ref<RecoveryPlan | null>(null)
const planError = ref('')
const sortingOut = ref<PaymentException | null>(null)

const currentUserId = computed(() => auth.user?.id ?? '')
const otherMembers = computed(() => members.value.filter(m => m.id !== currentUserId.value))

const KIND_STYLE: Record<PaymentExceptionKind, { dot: string; text: string; pill: string }> = {
  advance_approval: { dot: 'bg-amber-500', text: 'text-amber-800', pill: 'bg-amber-50 text-amber-800' },
  recovery_plan: { dot: 'bg-fuchsia-500', text: 'text-fuchsia-700', pill: 'bg-fuchsia-50 text-fuchsia-800' },
  signature: { dot: 'bg-indigo-500', text: 'text-indigo-700', pill: 'bg-indigo-50 text-indigo-700' },
  missing_bank: { dot: 'bg-orange-500', text: 'text-orange-700', pill: 'bg-orange-50 text-orange-800' },
  failed_payment: { dot: 'bg-red-500', text: 'text-red-700', pill: 'bg-red-50 text-red-700' },
  waiting_clearance: { dot: 'bg-sky-500', text: 'text-sky-700', pill: 'bg-sky-50 text-sky-800' },
  owes_agency: { dot: 'bg-violet-500', text: 'text-violet-700', pill: 'bg-violet-50 text-violet-800' },
  payout_held: { dot: 'bg-amber-500', text: 'text-amber-800', pill: 'bg-amber-50 text-amber-800' },
  statement_line: { dot: 'bg-teal-500', text: 'text-teal-700', pill: 'bg-teal-50 text-teal-800' },
}

/** Why a payout is held: the reason code, in the reader's language. */
function heldReasonText(reason: string): string {
  const key = `paymentCenter.approvals.heldReason.${reason}`
  return te(key) ? t(key) : t('paymentCenter.approvals.heldReason.other')
}

function reasonText(reason: string): string {
  const key = `paymentCenter.sortOut.reason.${reason}`
  return te(key) ? t(key) : t('paymentCenter.sortOut.reason.other')
}

const sectionKinds = computed(() => (section.value === 'monitoring' ? MONITORING_KINDS : section.value === 'queue' ? QUEUE_KINDS : [...QUEUE_KINDS, ...MONITORING_KINDS]))

function inSection(item: PaymentException): boolean {
  if (section.value === 'closed') return true
  return section.value === 'monitoring' ? item.group === 'monitoring' : item.group !== 'monitoring'
}

function handledBy(item: PaymentException): boolean {
  if (!handler.value) return true
  if (handler.value === 'queue') return !item.assigneeId
  if (handler.value === 'me') return item.assigneeId === currentUserId.value
  return item.assigneeId === handler.value
}

const visible = computed(() => (section.value === 'closed' ? closed.value : open.value)
  .filter(inSection)
  .filter(i => !groupFilter.value || section.value !== 'queue' || i.group === groupFilter.value)
  .filter(i => !kindFilter.value || i.kind === kindFilter.value)
  .filter(handledBy))

const selectedItems = computed(() => visible.value.filter(i => selected.value.has(i.key)))
const allSelected = computed(() => visible.value.length > 0 && visible.value.every(i => selected.value.has(i.key)))
const mineCount = computed(() => open.value.filter(i => i.group !== 'monitoring' && i.assigneeId === currentUserId.value).length)

const emptyText = computed(() => {
  if (section.value === 'monitoring') return t('paymentCenter.approvals.emptyMonitoring')
  if (section.value === 'closed') return t('paymentCenter.approvals.emptyClosed')
  return handler.value === 'me' ? t('paymentCenter.approvals.emptyMine') : t('paymentCenter.approvals.empty')
})

function groupCount(g: PaymentExceptionGroup): number {
  return groupCounts.value[g] ?? 0
}

function sectionCount(sec: Section): number {
  if (sec === 'monitoring') return groupCount('monitoring')
  if (sec === 'closed') return closedTotal.value
  return groupCount('approval') + groupCount('exception')
}

function th(align: 'left' | 'right', x = 'px-3'): string {
  return `${x} py-2.5 text-${align} text-xs font-medium uppercase tracking-wider text-gray-500`
}

function money(amount: number, currency: string): string {
  return formatMoney(amount, currency)
}

function assigneeLabel(item: PaymentException): string {
  if (!item.assigneeId) return t('paymentCenter.approvals.agencyQueue')
  if (item.assigneeId === currentUserId.value) return t('paymentCenter.approvals.me')
  return item.assigneeName || members.value.find(m => m.id === item.assigneeId)?.name || '—'
}

function statusLabel(item: PaymentException): string {
  if (item.resolution) return t(`paymentCenter.approvals.resolution.${item.resolution}`)
  return t(`paymentCenter.approvals.status.${item.kind}`)
}

function statusStyle(item: PaymentException): string {
  return item.resolution ? 'bg-gray-100 text-gray-600' : KIND_STYLE[item.kind].pill
}

function setSection(sec: Section): void {
  section.value = sec
  groupFilter.value = ''
  kindFilter.value = ''
  selected.value = new Set()
  if (sec === 'closed') void loadClosed()
}

// A second click on the same card clears its filter.
function showGroup(g: PaymentExceptionGroup): void {
  const again = section.value === 'queue' && groupFilter.value === g
  setSection('queue')
  groupFilter.value = again ? '' : g
}

function showMine(): void {
  const again = section.value === 'queue' && handler.value === 'me'
  setSection('queue')
  handler.value = again ? '' : 'me'
}

function toggle(key: string): void {
  const next = new Set(selected.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  selected.value = next
}

function toggleAll(): void {
  selected.value = allSelected.value ? new Set() : new Set(visible.value.map(i => i.key))
}

async function load(): Promise<void> {
  loading.value = true
  error.value = false
  try {
    const list = await paymentExceptionsApi.list()
    open.value = list.items
    groupCounts.value = list.groupCounts
    owedTotal.value = list.owedTotal
    owedCurrency.value = list.currency
    closedTotal.value = list.closedTotal
    loaded.value = true
    emit('loaded', list.actionTotal)
    if (section.value === 'closed') await loadClosed()
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function loadClosed(): Promise<void> {
  try {
    closed.value = (await paymentExceptionsApi.list({ closed: true })).items
  } catch {
    error.value = true
  }
}

/** Runs a menu entry: the menu closes first. */
function run(fn: () => unknown): void {
  menuKey.value = ''
  void fn()
}

async function withRow(item: PaymentException, fn: () => Promise<unknown>, onError: (err: unknown) => string): Promise<void> {
  busyKey.value = item.key
  delete rowError[item.key]
  try {
    await fn()
    await load()
    emit('changed')
  } catch (err) {
    rowError[item.key] = onError(err)
  } finally {
    busyKey.value = ''
  }
}

/** The main action for each kind of item. */
function primary(item: PaymentException): void {
  switch (item.kind) {
    case 'advance_approval':
      void withRow(item, () => ownerAdvanceApi.approve(item.payeeId, item.entityId), err => advanceErrorMessage(t, te, err))
      return
    case 'payout_held':
      void router.push({ name: 'owners-detail', params: { id: item.payeeId } })
      return
    case 'missing_bank':
      if (item.payeeType === 'owner') {
        void router.push({ name: 'owners-detail', params: { id: item.payeeId }, query: { tab: 'payment-destinations' } })
        return
      }
      emit('openDisbursement', item.entityId)
      return
    default:
      view(item)
  }
}

async function onSortedOut(): Promise<void> {
  sortingOut.value = null
  await load()
  emit('changed')
}

/** Sets up a recovery plan for an owner who owes the agency. */
function openRecovery(item: PaymentException): void {
  recoveryFor.value = item
  recoveryOpen.value = true
}

async function openPlan(item: PaymentException): Promise<void> {
  plan.value = null
  planError.value = ''
  planOpen.value = true
  try {
    plan.value = await recoveryPlansApi.get(item.entityId)
  } catch {
    planError.value = t('paymentCenter.recovery.errors.generic')
  }
}

async function onPlanChanged(changed: RecoveryPlan): Promise<void> {
  if (plan.value?.id === changed.id) plan.value = changed
  await load()
  emit('changed')
}

function view(item: PaymentException): void {
  if (item.kind === 'statement_line') {
    sortingOut.value = item
    return
  }
  if (item.kind === 'recovery_plan') {
    void openPlan(item)
    return
  }
  if (item.kind === 'owes_agency' || item.kind === 'waiting_clearance') {
    sheetOwnerId.value = item.payeeId
    sheetOpen.value = true
    return
  }
  if (item.kind === 'advance_approval') {
    void router.push({ name: 'owner-advances' })
    return
  }
  emit('openDisbursement', item.entityId)
}

async function reject(item: PaymentException): Promise<void> {
  const reason = await promptDialog({
    title: t('paymentCenter.approvals.rejectDialog.title'),
    message: t('paymentCenter.approvals.rejectDialog.message', { name: titledName(item.payeeName, item.payeeSalutation, t) }),
    inputLabel: t('owner.advances.reject.reason'),
    confirmLabel: t('paymentCenter.approvals.actions.confirmReject'),
    tone: 'danger',
  })
  if (reason === null) return
  if (reason.length < 5) {
    rowError[item.key] = t('owner.advances.reject.reasonRequired')
    return
  }
  await withRow(item, () => ownerAdvanceApi.reject(item.payeeId, item.entityId, reason), err => advanceErrorMessage(t, te, err))
}

async function assign(keys: string[], assigneeId: string | null): Promise<void> {
  try {
    await Promise.all(keys.map(k => paymentExceptionsApi.assign(k, assigneeId || null)))
    selected.value = new Set()
    await load()
  } catch {
    for (const k of keys) rowError[k] = t('paymentCenter.approvals.errors.assignFailed')
  }
}

function openReassign(keys: string[], current: string | null): void {
  reassignKeys.value = keys
  reassignTo.value = current ?? ''
}

async function saveReassign(): Promise<void> {
  const keys = reassignKeys.value
  reassignKeys.value = []
  await assign(keys, reassignTo.value || null)
}

function openNote(item: PaymentException): void {
  noteFor.value = item
  noteText.value = item.note
}

async function saveNote(): Promise<void> {
  const item = noteFor.value
  if (!item) return
  noteFor.value = null
  await withRow(item, () => paymentExceptionsApi.note(item.key, noteText.value.trim()), () => t('paymentCenter.approvals.errors.noteFailed'))
}

async function close(items: PaymentException[], how: 'resolve' | 'dismiss'): Promise<void> {
  if (!items.length) return
  if (how === 'dismiss') {
    const ok = await confirmDialog({
      title: t('paymentCenter.approvals.dismissDialog.title'),
      message: t('paymentCenter.approvals.dismissDialog.message', { count: items.length }, items.length),
      confirmLabel: t('paymentCenter.approvals.menu.dismiss'),
      tone: 'danger',
    })
    if (!ok) return
  }
  const failed: string[] = []
  await Promise.all(items.map(async i => {
    try {
      await paymentExceptionsApi.resolve(i.key, how)
    } catch {
      failed.push(i.key)
    }
  }))
  selected.value = new Set()
  await load()
  for (const k of failed) rowError[k] = t('paymentCenter.approvals.errors.resolveFailed')
}

async function reopen(item: PaymentException): Promise<void> {
  await withRow(item, () => paymentExceptionsApi.reopen(item.key), () => t('paymentCenter.approvals.errors.resolveFailed'))
}

// The menu is placed against the window (the table scrolls sideways and would clip it), below the
// button, or above it when there is no room.
const menuStyle = ref<Record<string, string>>({})
function toggleMenu(key: string, event: MouseEvent): void {
  if (menuKey.value === key) {
    menuKey.value = ''
    return
  }
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const height = 330
  const below = window.innerHeight - rect.bottom > height
  menuStyle.value = {
    right: `${Math.max(window.innerWidth - rect.right, 8)}px`,
    ...(below ? { top: `${rect.bottom + 4}px` } : { bottom: `${window.innerHeight - rect.top + 4}px` }),
  }
  menuKey.value = key
}

function closeMenu(): void {
  menuKey.value = ''
}

watch(section, () => { menuKey.value = '' })

defineExpose({ reload: load })

onMounted(() => {
  void load()
  void loadMembers()
  document.addEventListener('click', closeMenu)
  window.addEventListener('scroll', closeMenu, true)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', closeMenu)
  window.removeEventListener('scroll', closeMenu, true)
})
</script>

<style scoped>
.menu-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 0.625rem;
  padding: 0.5rem 0.875rem;
  font-size: 0.875rem;
  color: rgb(55 65 81);
  text-align: left;
}
.menu-row:hover {
  background-color: rgb(249 250 251);
}
</style>
