<!--
  ControlCenterView — the Financial Control Center cockpit (Build 2,
  docs/proposals/agency/finance-control-center-and-clearance.md §4): a
  single-call, agency-wide, MONTHLY view of the collection-to-disbursement
  cycle (GET /api/v1/reporting/control-center[?month=YYYY-MM]). It answers
  one question — "is this financial month under control?" — and every
  number on the page is a doorway into the workspace where you act on it
  (Collections, Payment Center, Invoices, the Statements workspace, or an
  exception's own `link_target`). It is operational, not a profitability/
  trends dashboard — see FinancialDashboardView for that.

  Mirrors CollectionsView's card/loading/error conventions — PermissionGuard,
  money/date utils — but has no list, search or pagination: one aggregated
  read per load/month change.

  The WHOLE response is gated server-side on financial:view (403, not a
  zeroed/degraded 200, for a caller lacking it) — this view's own
  PermissionGuard is a client-side mirror of that same gate so an
  unauthorized user sees the fallback instead of a failed request.

  Zero values (amount 0, count 0) are a normal, intentional cockpit state —
  e.g. a tenant with no funds currently in transit — and must render as
  clean "all clear" cards, not as a broken/empty-looking screen.
-->
<template>
  <PermissionGuard requires-permission="financial:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <!-- Header -->
        <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
          <div>
            <div class="flex flex-wrap items-center gap-3">
              <h1 class="text-3xl font-bold text-gray-900">{{ t('controlCenter.title') }}</h1>
              <span class="inline-flex items-center rounded-full bg-indigo-100 px-2.5 py-0.5 text-xs font-medium text-indigo-800">
                {{ t('controlCenter.restrictedBadge') }}
              </span>
            </div>
            <p class="mt-2 text-gray-600">{{ t('controlCenter.subtitle') }}</p>
          </div>

          <div class="flex flex-col items-end gap-1">
            <!-- Month selector -->
            <div class="relative" v-click-outside="closeMonthPicker">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-full bg-white px-3 py-1.5 text-xs font-medium text-gray-700 shadow-sm ring-1 ring-gray-200 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
                data-testid="month-selector-button"
                @click="monthPickerOpen = !monthPickerOpen"
              >
                <CalendarIcon class="h-4 w-4 text-gray-400" />
                <span>{{ monthChipLabel }}</span>
                <ChevronDownIcon class="h-3 w-3 text-gray-500" />
              </button>
              <div
                v-if="monthPickerOpen"
                class="absolute right-0 z-10 mt-1 w-56 rounded-md border border-gray-200 bg-white py-1 shadow-lg"
                role="menu"
                data-testid="month-selector-menu"
              >
                <button
                  v-for="opt in monthOptions"
                  :key="opt.value"
                  type="button"
                  class="block w-full px-3 py-1.5 text-left text-xs text-gray-900 hover:bg-gray-50"
                  :class="{ 'bg-primary-50 font-medium text-primary-700': opt.value === selectedMonth }"
                  :data-testid="`month-option-${opt.value}`"
                  @click="selectMonth(opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>
            <p v-if="data.last_updated" class="text-xs text-gray-400">
              {{ t('controlCenter.lastUpdated', { time: formatDateTime(data.last_updated) }) }}
            </p>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center py-24">
          <div class="h-12 w-12 animate-spin rounded-full border-b-2 border-primary-600"></div>
        </div>

        <!-- Error -->
        <div v-else-if="error" class="card p-6">
          <div class="py-12 text-center">
            <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('common.error') }}</h3>
            <p class="mt-2 text-gray-500">{{ error }}</p>
            <div class="mt-6">
              <button class="btn-primary" data-testid="retry-button" @click="load">{{ t('common.retry') }}</button>
            </div>
          </div>
        </div>

        <template v-else>
          <!-- Past-month caveat — the queue fields (funds in transit, amount to
               pay, exceptions, upcoming deadlines) are always "as of now", not
               historical, so a past-month selection needs this disclosed. -->
          <div
            v-if="!data.is_current_month"
            class="mb-6 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800"
            data-testid="past-month-caveat"
          >
            <InformationCircleIcon class="mt-0.5 h-4 w-4 flex-none" />
            <span>{{ t('controlCenter.pastMonthCaveat', { month: monthChipLabel }) }}</span>
          </div>

          <!-- KPI cards -->
          <div class="mb-8 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <!-- Expected income -->
            <button type="button" class="card p-4 text-left transition hover:shadow-md" data-testid="kpi-expected-income" @click="goToExpectedIncome">
              <div class="flex items-center justify-between">
                <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.kpis.expectedIncome') }}</p>
                <InformationCircleIcon class="h-4 w-4 flex-none text-gray-300" :title="t('controlCenter.kpis.expectedIncomeTooltip')" />
              </div>
              <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(data.expected_income) }}</p>
            </button>

            <!-- Reconciled receipts (+ rate_percent as "X% of expected") -->
            <button type="button" class="card p-4 text-left transition hover:shadow-md" data-testid="kpi-reconciled-receipts" @click="goToReconciledReceipts">
              <div class="flex items-center justify-between">
                <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.kpis.reconciledReceipts') }}</p>
                <InformationCircleIcon class="h-4 w-4 flex-none text-gray-300" :title="t('controlCenter.kpis.reconciledReceiptsTooltip')" />
              </div>
              <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(data.reconciled_receipts) }}</p>
              <p class="mt-1 text-xs text-gray-500">
                {{ t('controlCenter.kpis.count', { count: data.reconciled_receipts.count }) }}
                &middot;
                {{ t('controlCenter.kpis.rate', { rate: ratePercent(data.reconciled_receipts.rate_percent) }) }}
              </p>
            </button>

            <!-- Funds in transit -->
            <button type="button" class="card p-4 text-left transition hover:shadow-md" data-testid="kpi-funds-in-transit" @click="goToFundsInTransit">
              <div class="flex items-center justify-between">
                <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.kpis.fundsInTransit') }}</p>
                <InformationCircleIcon class="h-4 w-4 flex-none text-gray-300" :title="t('controlCenter.kpis.fundsInTransitTooltip')" />
              </div>
              <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(data.funds_in_transit) }}</p>
              <p class="mt-1 text-xs text-gray-500">{{ t('controlCenter.kpis.count', { count: data.funds_in_transit.count }) }}</p>
            </button>

            <!-- Amount to pay -->
            <button type="button" class="card p-4 text-left transition hover:shadow-md" data-testid="kpi-amount-to-pay" @click="goToAmountToPay">
              <div class="flex items-center justify-between">
                <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.kpis.amountToPay') }}</p>
                <InformationCircleIcon class="h-4 w-4 flex-none text-gray-300" :title="t('controlCenter.kpis.amountToPayTooltip')" />
              </div>
              <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(data.amount_to_pay) }}</p>
              <p class="mt-1 text-xs text-gray-500">{{ t('controlCenter.kpis.beneficiaries', { count: data.amount_to_pay.count }) }}</p>
            </button>
          </div>

          <!-- Cycle stepper -->
          <div class="card mb-8 p-6">
            <h2 class="mb-4 text-sm font-semibold text-gray-900">{{ t('controlCenter.cycleStepper.title') }}</h2>
            <ol class="flex flex-col gap-4 sm:flex-row sm:items-start sm:gap-2" data-testid="cycle-stepper">
              <li
                v-for="(step, idx) in cycleStepsWithState"
                :key="step.key"
                class="flex flex-1 items-start gap-3 sm:flex-col sm:items-center sm:text-center"
                data-testid="cycle-step"
                :data-step-key="step.key"
                :data-step-done="step.done"
                :data-step-state="step.state"
              >
                <div class="flex items-center gap-2 sm:flex-col">
                  <span
                    class="flex h-8 w-8 flex-none items-center justify-center rounded-full text-sm font-semibold"
                    :class="{
                      'bg-green-100 text-green-700': step.state === 'done',
                      'bg-blue-100 text-blue-700 ring-2 ring-blue-300': step.state === 'current',
                      'bg-amber-100 text-amber-700': step.state === 'attention',
                    }"
                  >
                    <CheckCircleIcon v-if="step.state === 'done'" class="h-5 w-5" />
                    <ExclamationTriangleIcon v-else-if="step.state === 'attention'" class="h-5 w-5" />
                    <span v-else>{{ idx + 1 }}</span>
                  </span>
                  <div
                    v-if="idx < cycleStepsWithState.length - 1"
                    class="h-6 w-px bg-gray-200 sm:h-px sm:w-full sm:flex-1"
                    aria-hidden="true"
                  ></div>
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-900">{{ stepLabel(step.key) }}</p>
                  <p
                    class="text-xs"
                    :class="{
                      'text-green-600': step.state === 'done',
                      'text-blue-600': step.state === 'current',
                      'text-amber-600': step.state === 'attention',
                    }"
                  >
                    {{ stepStatusText(step) }}
                  </p>
                </div>
              </li>
            </ol>
          </div>

          <!-- Action panels + statements + monthly close (main) / sidebar -->
          <div class="mb-8 grid grid-cols-1 gap-6 lg:grid-cols-3">
            <div class="flex flex-col gap-6 lg:col-span-2">
              <!-- Receivables + Payables action panels, side by side -->
              <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                <!-- Receivables to finalize -->
                <div class="card flex flex-col p-6" data-testid="receivables-panel">
                  <h2 class="mb-4 text-sm font-semibold text-gray-900">{{ t('controlCenter.receivables.title') }}</h2>
                  <dl class="flex-1 space-y-2 text-sm">
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToReceivablesSub('follow_up')">
                      <dt class="text-gray-500">{{ t('controlCenter.receivables.toProcess') }}</dt>
                      <dd class="font-medium text-gray-900">{{ data.receivables.to_process }}</dd>
                    </button>
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToReceivablesSub('partial')">
                      <dt class="text-gray-500">{{ t('controlCenter.receivables.toMatch') }}</dt>
                      <dd class="font-medium text-gray-900">{{ money(data.receivables.to_match) }} ({{ data.receivables.to_match.count }})</dd>
                    </button>
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToReceivablesSub('reconciliation')">
                      <dt class="text-gray-500">{{ t('controlCenter.receivables.awaitingReconciliation') }}</dt>
                      <dd class="font-medium text-gray-900">{{ data.receivables.awaiting_reconciliation }}</dd>
                    </button>
                  </dl>
                  <button
                    type="button"
                    class="btn-primary mt-4 inline-flex items-center justify-center gap-1.5"
                    data-testid="open-receivables-btn"
                    @click="goToReceivables"
                  >
                    {{ t('controlCenter.receivables.open') }}
                    <ArrowRightIcon class="h-4 w-4" />
                  </button>
                </div>

                <!-- Payments to prepare -->
                <div class="card flex flex-col p-6" data-testid="payables-panel">
                  <h2 class="mb-4 text-sm font-semibold text-gray-900">{{ t('controlCenter.payables.title') }}</h2>
                  <dl class="flex-1 space-y-2 text-sm">
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToPayablesSub('owners')">
                      <dt class="text-gray-500">{{ t('controlCenter.payables.ownersReady') }}</dt>
                      <dd class="font-medium text-gray-900">{{ data.payables.owners_ready }}</dd>
                    </button>
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToPayablesSub('vendors')">
                      <dt class="text-gray-500">{{ t('controlCenter.payables.suppliersReady') }}</dt>
                      <dd class="font-medium text-gray-900">{{ data.payables.suppliers_ready }}</dd>
                    </button>
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToPayablesSub('approvals')">
                      <dt class="text-gray-500">{{ t('controlCenter.payables.batchesAwaitingApproval') }}</dt>
                      <dd class="font-medium text-gray-900">{{ data.payables.batches_awaiting_approval }}</dd>
                    </button>
                    <button type="button" class="flex w-full items-center justify-between rounded px-1 py-1 text-left hover:bg-gray-50" @click="goToPayablesSub('blocked')">
                      <dt class="text-gray-500">{{ t('controlCenter.payables.blocked') }}</dt>
                      <dd class="font-medium text-red-600">{{ money(data.payables.blocked) }} ({{ data.payables.blocked.count }})</dd>
                    </button>
                  </dl>
                  <button
                    type="button"
                    class="btn-primary mt-4 inline-flex items-center justify-center gap-1.5"
                    data-testid="open-payment-center-btn"
                    @click="goToPayables"
                  >
                    {{ t('controlCenter.payables.open') }}
                    <ArrowRightIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>

              <!-- Statements + Monthly close, side by side (Monthly close is
                   hidden when the agency has disabled its checklist). -->
              <div class="grid grid-cols-1 gap-6" :class="{ 'sm:grid-cols-2': data.month_end_close.enabled }">
              <!-- Statements -->
              <div class="card p-6" data-testid="statements-panel">
                <div class="mb-4 flex items-center justify-between">
                  <h2 class="text-sm font-semibold text-gray-900">{{ t('controlCenter.statements.title') }}</h2>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 text-sm font-medium text-primary-600 hover:text-primary-800"
                    data-testid="open-statements-btn"
                    @click="goToStatements()"
                  >
                    {{ t('controlCenter.statements.open') }}
                    <ArrowRightIcon class="h-4 w-4" />
                  </button>
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <button type="button" class="rounded-lg border border-gray-100 p-3 text-left hover:bg-gray-50" @click="goToStatements('owner')">
                    <p class="text-xs text-gray-500">{{ t('controlCenter.statements.ownerVerified') }}</p>
                    <p class="mt-1 text-lg font-semibold text-green-700">{{ data.statements.owner_verified }}</p>
                  </button>
                  <button type="button" class="rounded-lg border border-gray-100 p-3 text-left hover:bg-gray-50" @click="goToStatements('owner')">
                    <p class="text-xs text-gray-500">{{ t('controlCenter.statements.ownerToCorrect') }}</p>
                    <p class="mt-1 text-lg font-semibold text-amber-600">{{ data.statements.owner_to_correct }}</p>
                  </button>
                  <button type="button" class="rounded-lg border border-gray-100 p-3 text-left hover:bg-gray-50" @click="goToStatements('owner')">
                    <p class="text-xs text-gray-500">{{ t('controlCenter.statements.ownerErrors') }}</p>
                    <p class="mt-1 text-lg font-semibold text-red-600">{{ data.statements.owner_errors }}</p>
                  </button>
                  <button type="button" class="rounded-lg border border-gray-100 p-3 text-left hover:bg-gray-50" @click="goToStatements('renter')">
                    <p class="text-xs text-gray-500">{{ t('controlCenter.statements.renterTotal') }}</p>
                    <p class="mt-1 text-lg font-semibold text-gray-900">{{ data.statements.renter_total }}</p>
                  </button>
                </div>
              </div>

              <!-- Monthly close -->
              <div v-if="data.month_end_close.enabled" class="card p-6" data-testid="month-end-close-panel">
                <div class="mb-4 flex items-center gap-4">
                  <svg class="h-14 w-14 flex-none" viewBox="0 0 36 36">
                    <path class="text-gray-200" stroke="currentColor" stroke-width="3" fill="none" d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831" />
                    <path
                      class="text-primary-600"
                      stroke="currentColor"
                      stroke-width="3"
                      fill="none"
                      stroke-linecap="round"
                      :stroke-dasharray="`${data.month_end_close.percent_complete}, 100`"
                      d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                    />
                    <text x="18" y="20.5" text-anchor="middle" class="fill-gray-900 text-[0.5rem] font-semibold">
                      {{ Math.round(data.month_end_close.percent_complete) }}%
                    </text>
                  </svg>
                  <div>
                    <h2 class="text-sm font-semibold text-gray-900">{{ t('controlCenter.monthEndClose.title') }}</h2>
                    <p class="text-xs text-gray-500">
                      {{ t('controlCenter.monthEndClose.percentComplete', { percent: Math.round(data.month_end_close.percent_complete) }) }}
                    </p>
                    <p v-if="blockingExceptionsCount > 0" class="mt-1 text-xs font-medium text-amber-700" data-testid="blocking-exceptions-note">
                      {{ t('controlCenter.monthEndClose.blockingExceptions', { count: blockingExceptionsCount }) }}
                    </p>
                  </div>
                </div>

                <p v-if="data.month_end_close.tasks.length === 0" class="py-4 text-center text-sm text-gray-500">
                  {{ t('controlCenter.monthEndClose.noTasks') }}
                </p>
                <ul v-else class="divide-y divide-gray-100" data-testid="close-task-list">
                  <li
                    v-for="task in data.month_end_close.tasks"
                    :key="task.key"
                    class="flex items-center justify-between gap-3 py-2.5"
                    data-testid="close-task"
                    :data-task-key="task.key"
                    :data-task-auto="task.auto"
                    :data-task-done="task.done"
                  >
                    <label class="flex items-center gap-2.5" :class="task.auto ? 'cursor-default' : 'cursor-pointer'">
                      <input
                        type="checkbox"
                        class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-60"
                        :checked="task.done"
                        :disabled="task.auto || togglingTaskKey === task.key"
                        data-testid="close-task-toggle"
                        @change="toggleTask(task)"
                      />
                      <span class="text-sm" :class="task.done ? 'text-gray-500 line-through' : 'text-gray-900'">
                        {{ taskLabel(task.key) }}
                      </span>
                    </label>
                    <div class="flex items-center gap-2 text-xs text-gray-400">
                      <span v-if="task.auto" class="inline-flex items-center gap-1 rounded bg-gray-100 px-1.5 py-0.5 font-medium text-gray-500">
                        <LockClosedIcon class="h-3 w-3" />
                        {{ t('controlCenter.monthEndClose.auto') }}
                      </span>
                      <span v-else-if="task.done && task.done_by">{{ t('controlCenter.monthEndClose.doneBy', { name: task.done_by }) }}</span>
                    </div>
                  </li>
                </ul>
              </div>
              </div>

              <!-- Priority exceptions -->
              <div class="card p-6" data-testid="exceptions-panel">
                <div class="mb-4 flex items-center justify-between">
                  <h2 class="text-sm font-semibold text-gray-900">{{ t('controlCenter.exceptions.title') }}</h2>
                  <span
                    v-if="data.exceptions_count > 0"
                    class="inline-flex items-center rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-medium text-amber-800"
                  >
                    {{ t('controlCenter.exceptions.count', { count: data.exceptions_count }) }}
                  </span>
                </div>

                <div v-if="data.exceptions.length === 0" class="py-8 text-center" data-testid="exceptions-empty">
                  <ShieldCheckIcon class="mx-auto h-10 w-10 text-green-400" />
                  <h3 class="mt-3 text-sm font-medium text-gray-900">{{ t('controlCenter.exceptions.empty') }}</h3>
                  <p class="mt-1 text-xs text-gray-500">{{ t('controlCenter.exceptions.emptyHint') }}</p>
                </div>

                <div v-else class="overflow-x-auto">
                  <table class="min-w-full divide-y divide-gray-200" data-testid="exceptions-list">
                    <thead>
                      <tr>
                        <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.exceptions.columns.type') }}</th>
                        <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.exceptions.columns.description') }}</th>
                        <th class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.exceptions.columns.amount') }}</th>
                        <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.exceptions.columns.responsible') }}</th>
                        <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.exceptions.columns.sla') }}</th>
                        <th class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('controlCenter.exceptions.columns.action') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                      <tr v-for="(exception, idx) in data.exceptions" :key="`${exception.type}-${idx}`" data-testid="exceptions-row" :data-exception-type="exception.type">
                        <td class="whitespace-nowrap px-3 py-3 text-sm font-medium text-gray-900">
                          <span class="inline-flex items-center gap-1.5">
                            <ExclamationTriangleIcon class="h-4 w-4 flex-none text-amber-500" />
                            {{ exceptionTypeLabel(exception.type) }}
                          </span>
                        </td>
                        <td class="px-3 py-3 text-sm text-gray-600">{{ exception.description }}</td>
                        <td class="whitespace-nowrap px-3 py-3 text-right text-sm font-semibold text-gray-900">
                          {{ formatMoney(fromMinorUnits(exception.amount.amount, exception.amount.currency), exception.amount.currency) }}
                        </td>
                        <td class="whitespace-nowrap px-3 py-3 text-sm text-gray-600">{{ exception.responsible }}</td>
                        <td class="whitespace-nowrap px-3 py-3 text-sm text-gray-600">{{ exception.sla }}</td>
                        <td class="whitespace-nowrap px-3 py-3 text-right">
                          <button
                            type="button"
                            class="inline-flex items-center gap-1 rounded-md border border-gray-300 bg-white px-2.5 py-1 text-xs font-medium text-gray-700 hover:bg-gray-50"
                            data-testid="exception-action-btn"
                            @click="goToException(exception)"
                          >
                            {{ exceptionActionLabel(exception.action) }}
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            <!-- Sidebar -->
            <div class="flex flex-col gap-6">
              <!-- Upcoming deadlines -->
              <div class="card p-6" data-testid="deadlines-panel">
                <h2 class="mb-4 text-sm font-semibold text-gray-900">{{ t('controlCenter.deadlines.title') }}</h2>
                <p v-if="data.upcoming_deadlines.length === 0" class="py-4 text-center text-sm text-gray-500" data-testid="deadlines-empty">
                  {{ t('controlCenter.deadlines.empty') }}
                </p>
                <ul v-else class="space-y-3" data-testid="deadlines-list">
                  <li v-for="deadline in data.upcoming_deadlines" :key="deadline.key" class="flex items-start gap-3" data-testid="deadline-item">
                    <ClockIcon class="mt-0.5 h-4 w-4 flex-none text-gray-400" />
                    <div class="min-w-0 flex-1">
                      <p class="text-sm font-medium text-gray-900">{{ deadline.label }}</p>
                      <p class="text-xs text-gray-500">
                        {{ formatCalendarDate(deadline.due_date) }}
                        &middot;
                        {{ deadlineKindLabel(deadline.kind) }}
                      </p>
                    </div>
                  </li>
                </ul>
              </div>

              <!-- Good to know -->
              <div class="card bg-blue-50 p-6" data-testid="good-to-know-panel">
                <h2 class="mb-2 flex items-center gap-1.5 text-sm font-semibold text-blue-900">
                  <InformationCircleIcon class="h-4 w-4" />
                  {{ t('controlCenter.goodToKnow.title') }}
                </h2>
                <p class="text-sm text-blue-800">{{ t('controlCenter.goodToKnow.note') }}</p>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>

    <template #fallback>
      <div class="flex min-h-screen items-center justify-center bg-gray-50 px-4">
        <p class="text-gray-600">{{ t('errors.accessDenied', 'Access denied') }}</p>
      </div>
    </template>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, type DirectiveBinding } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ExclamationTriangleIcon,
  CheckCircleIcon,
  ShieldCheckIcon,
  CalendarIcon,
  ChevronDownIcon,
  InformationCircleIcon,
  LockClosedIcon,
  ClockIcon,
  ArrowRightIcon,
} from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import { controlCenterService } from '@/services/controlCenterService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatDateTime, formatCalendarDate, formatMonthYear } from '@/utils/date'
import type { ControlCenterResponse, ControlCenterCloseTask, ControlCenterException, CycleStepKey } from '@/types/controlCenter'
import {
  EMPTY_CONTROL_CENTER_KPI,
  EMPTY_RECONCILED_RECEIPTS,
  EMPTY_EXPECTED_INCOME,
  EMPTY_RECEIVABLES,
  EMPTY_PAYABLES,
  EMPTY_STATEMENTS,
  EMPTY_MONTH_END_CLOSE,
} from '@/types/controlCenter'

const { t } = useI18n()
const router = useRouter()

// Local-only directive: close the month-picker dropdown on an outside click
// (mirrors FinancialDashboardView's period-picker pattern).
const vClickOutside = {
  mounted(el: HTMLElement, binding: DirectiveBinding<() => void>) {
    const handler = (e: MouseEvent) => {
      if (!el.contains(e.target as Node)) binding.value()
    }
    ;(el as HTMLElement & { _coh?: (e: MouseEvent) => void })._coh = handler
    document.addEventListener('click', handler)
  },
  unmounted(el: HTMLElement) {
    const h = (el as HTMLElement & { _coh?: (e: MouseEvent) => void })._coh
    if (h) document.removeEventListener('click', h)
  },
}

function emptyResponse(): ControlCenterResponse {
  return {
    expected_income: EMPTY_EXPECTED_INCOME,
    reconciled_receipts: EMPTY_RECONCILED_RECEIPTS,
    funds_in_transit: EMPTY_CONTROL_CENTER_KPI,
    amount_to_pay: EMPTY_CONTROL_CENTER_KPI,
    receivables: EMPTY_RECEIVABLES,
    payables: EMPTY_PAYABLES,
    cycle_stepper: [],
    exceptions: [],
    exceptions_count: 0,
    upcoming_deadlines: [],
    statements: EMPTY_STATEMENTS,
    month_end_close: EMPTY_MONTH_END_CLOSE,
    is_current_month: true,
    last_updated: '',
  }
}

const data = ref<ControlCenterResponse>(emptyResponse())
const loading = ref(false)
const error = ref('')
const togglingTaskKey = ref<string | null>(null)

// ── Month selector ──────────────────────────────────────────────────────────
function monthKey(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}
const currentMonthKey = monthKey(new Date())
const selectedMonth = ref<string>(currentMonthKey)
const monthPickerOpen = ref(false)

function closeMonthPicker(): void {
  monthPickerOpen.value = false
}

const monthOptions = computed(() => {
  const opts: { value: string; label: string }[] = []
  const now = new Date()
  for (let i = 0; i < 12; i++) {
    const d = new Date(now.getFullYear(), now.getMonth() - i, 1)
    const value = monthKey(d)
    const plain = formatMonthYear(`${value}-01`)
    opts.push({ value, label: value === currentMonthKey ? t('controlCenter.monthSelector.current', { month: plain }) : plain })
  }
  return opts
})

const monthChipLabel = computed(() => formatMonthYear(`${selectedMonth.value}-01`))

function selectMonth(value: string): void {
  selectedMonth.value = value
  monthPickerOpen.value = false
  load()
}

function money(kpi: { amount: number; currency: string }): string {
  return formatMoney(fromMinorUnits(kpi.amount, kpi.currency), kpi.currency)
}

/** `rate_percent` is already 0-100 — format directly, no ×100/÷100. */
function ratePercent(rate: number): string {
  return `${Math.round(rate * 100) / 100}`
}

// ── Cycle stepper state ───────────────────────────────────────────────────────
// done -> check; the first not-done step -> "current" (in progress); any
// not-done step AFTER that -> "attention" (it's stalled behind the current
// step, so it needs a look even though it isn't next in line).
type StepState = 'done' | 'current' | 'attention'
const cycleStepsWithState = computed(() => {
  let seenNotDone = false
  return data.value.cycle_stepper.map((step) => {
    let state: StepState
    if (step.done) {
      state = 'done'
    } else if (!seenNotDone) {
      state = 'current'
      seenNotDone = true
    } else {
      state = 'attention'
    }
    return { ...step, state }
  })
})

function stepLabel(key: CycleStepKey | string): string {
  return t(`controlCenter.cycleStepper.steps.${key}`, key)
}

function stepStatusText(step: { state: StepState; count: number }): string {
  if (step.state === 'done') return t('controlCenter.cycleStepper.done')
  if (step.state === 'current') return t('controlCenter.cycleStepper.current', { count: step.count })
  return t('controlCenter.cycleStepper.attention', { count: step.count })
}

// The backend's `label`/`description` text is English-only free text — localize
// by the stable `type`/`action`/`kind`/`label_key` identifier instead (mirrors
// CollectionsView's clearanceLabel()/channelLabel()), falling back to the raw
// identifier for anything the UI doesn't yet know about.
function exceptionTypeLabel(type: string): string {
  return t(`controlCenter.exceptions.types.${type}`, type)
}

function exceptionActionLabel(action: string): string {
  return t(`controlCenter.exceptions.actions.${action}`, action)
}

function deadlineKindLabel(kind: string): string {
  return t(`controlCenter.deadlines.kinds.${kind}`, kind)
}

function taskLabel(key: string): string {
  return t(`controlCenter.monthEndClose.tasks.${key}`, key)
}

// Surfaced next to the close ring — prefer the live exceptions_count; when
// there are none but an AUTO task still isn't done (e.g. waiting on a
// scheduled job), fall back to that count so the operator knows closing is
// still blocked on something.
const blockingExceptionsCount = computed(() => {
  if (data.value.exceptions_count > 0) return data.value.exceptions_count
  return data.value.month_end_close.tasks.filter((task) => task.auto && !task.done).length
})

// ── Drill-downs (page-3 map) ──────────────────────────────────────────────────
function goToExpectedIncome(): void {
  router.push({ name: 'financial-invoices' })
}
function goToReconciledReceipts(): void {
  router.push({ name: 'collections', query: { tab: 'reconciliation' } })
}
function goToFundsInTransit(): void {
  router.push({ name: 'collections', query: { tab: 'follow_up' } })
}
function goToAmountToPay(): void {
  router.push({ name: 'payment-center', query: { tab: 'payables' } })
}
function goToReceivables(): void {
  router.push({ name: 'collections', query: { tab: 'reconciliation' } })
}
function goToReceivablesSub(tab: string): void {
  router.push({ name: 'collections', query: { tab } })
}
function goToPayables(): void {
  router.push({ name: 'payment-center', query: { tab: 'payables' } })
}
function goToPayablesSub(tab: string): void {
  router.push({ name: 'payment-center', query: { tab } })
}
function goToStatements(tab?: 'owner' | 'renter'): void {
  router.push({ name: 'statements-workspace', query: tab ? { tab } : {} })
}
function goToException(exception: ControlCenterException): void {
  const target = exception.link_target.startsWith('/') ? exception.link_target : `/${exception.link_target}`
  router.push(target)
}

// ── Month-end close checklist ─────────────────────────────────────────────────
async function toggleTask(task: ControlCenterCloseTask): Promise<void> {
  if (task.auto || togglingTaskKey.value) return
  const nextDone = !task.done
  task.done = nextDone // optimistic
  togglingTaskKey.value = task.key
  try {
    await controlCenterService.toggleCloseTask(task.key, nextDone)
    await load()
  } catch {
    task.done = !nextDone // revert on failure
  } finally {
    togglingTaskKey.value = null
  }
}

// ── Load ───────────────────────────────────────────────────────────────────────
async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    data.value =
      selectedMonth.value === currentMonthKey
        ? await controlCenterService.getControlCenter()
        : await controlCenterService.getControlCenter(selectedMonth.value)
  } catch (err: unknown) {
    const axiosErr = err as { response?: { data?: { message?: string } }; message?: string }
    error.value = axiosErr?.response?.data?.message || axiosErr?.message || t('controlCenter.loadFailed')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
