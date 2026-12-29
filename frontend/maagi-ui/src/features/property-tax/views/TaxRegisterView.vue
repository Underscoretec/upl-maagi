<!--
  TaxRegisterView — the tax register, where all the money is (property tax redesign, screens on the design system).
  Five tiles: assessed, paid, left to pay, overdue (part of left to pay) and what files without a notice are expected
  to cost (kept out of the totals). The same rows three ways: by tax file (overdue first, then by due date), by
  taxpayer (a group with an unconfirmed notice is never shown as paid) and by accounting post (opening a post lists
  its files with the post kept as a filter). Amounts and statuses never share a cell; the currency is in the
  headers. A file's detail (paid by source, documents, why it is late) opens in a drawer. Export uses the filters.
-->
<template>
  <div class="mx-auto w-full min-w-0 max-w-[1600px] space-y-4 px-4 py-6 sm:px-6 lg:px-8" data-testid="tax-register">
    <DsPageHeader :title="t('tax.register.title')" :subtitle="t('tax.register.asOf', { date: formatCalendarDate(todayIso), currency: symbol })">
      <template #actions>
        <SelectMenu v-model="yearValue" :options="yearOptions" :aria-label="t('tax.files.fiscalYear')" class="w-28" data-testid="tax-register-year" />
        <div ref="menuRoot" class="relative">
          <DsIconButton variant="secondary" :label="t('tax.screens.moreActions')" aria-haspopup="menu" :aria-expanded="showMenu" data-testid="tax-register-more" @click="showMenu = !showMenu">
            <EllipsisHorizontalIcon class="h-6 w-6" />
          </DsIconButton>
          <div v-if="showMenu" role="menu" class="absolute right-0 z-30 mt-1 w-72 rounded-xl border border-line bg-white p-2 shadow-popover" @keydown.esc.stop="showMenu = false">
            <button type="button" role="menuitem" class="menu-item" data-testid="tax-register-statements" @click="go({ name: 'property-tax-statements' })"><DocumentTextIcon class="h-5 w-5" />{{ t('tax.register.menu.statements') }}</button>
            <button type="button" role="menuitem" class="menu-item" data-testid="tax-register-receipts" @click="go({ name: 'property-tax-receipts' })"><DocumentCheckIcon class="h-5 w-5" />{{ t('tax.register.menu.receipts') }}</button>
            <button type="button" role="menuitem" class="menu-item" data-testid="tax-register-expense-links" @click="go({ name: 'property-tax-expense-links' })"><LinkIcon class="h-5 w-5" />{{ t('tax.expenseLinks.open') }}</button>
            <template v-if="canManageTax">
              <div class="my-1 border-t border-line" role="separator" />
              <button type="button" role="menuitem" class="menu-item" data-testid="tax-register-import-opening" @click="showMenu = false; showImport = true"><ArrowUpTrayIcon class="h-5 w-5" />{{ t('tax.files.importOpening') }}</button>
            </template>
          </div>
        </div>
        <DsButton :disabled="loading || register.rows.length === 0" data-testid="tax-register-export" @click="exportSheet">
          <template #icon><ArrowDownTrayIcon class="h-5 w-5" /></template>
          {{ t('tax.register.export') }}
        </DsButton>
      </template>
    </DsPageHeader>

    <!-- Totals -->
    <div class="-mx-1 flex gap-3 overflow-x-auto px-1 pb-1 sm:mx-0 sm:grid sm:grid-cols-2 sm:overflow-visible sm:px-0 lg:grid-cols-5" data-testid="tax-register-totals">
      <DsKpiTile compact="mobile" :label="t('tax.register.tiles.assessed')" :value="amount(register.totals.assessed)" :hint="t('tax.register.tiles.notices', { count: noticed }, noticed)">
        <template #icon><DocumentTextIcon class="h-5 w-5" /></template>
      </DsKpiTile>
      <DsKpiTile compact="mobile" :label="t('tax.register.tiles.paid')" :value="amount(paidTotal)" :hint="t('tax.register.tiles.collected', { percent: collected })">
        <template #icon><CheckCircleIcon class="h-5 w-5" /></template>
      </DsKpiTile>
      <DsKpiTile compact="mobile" :label="t('tax.register.tiles.remaining')" :value="amount(register.totals.remaining)" :hint="register.totals.arrears > 0 ? t('tax.register.tiles.withArrears', { amount: amount(register.totals.arrears) }) : undefined">
        <template #icon><BanknotesIcon class="h-5 w-5" /></template>
      </DsKpiTile>
      <DsKpiTile compact="mobile" interactive :selected="flag === 'overdue'" :label="t('tax.register.tiles.overdue')" :value="amount(register.totals.overdue_amount)" :hint="t('tax.register.tiles.partOfRemaining')" data-testid="tax-register-tile-overdue" @select="flag = flag === 'overdue' ? '' : 'overdue'">
        <template #icon><ExclamationTriangleIcon class="h-5 w-5" /></template>
      </DsKpiTile>
      <DsKpiTile compact="mobile" :label="t('tax.register.tiles.notConfirmed')" :value="estimate.files ? amount(estimate.amount) : '—'" :hint="t('tax.register.tiles.estimated', { count: estimate.files }, estimate.files)">
        <template #icon><ClockIcon class="h-5 w-5" /></template>
      </DsKpiTile>
    </div>

    <DsCard padding="none" class="min-w-0" :aria-busy="loading">
      <div class="px-5 pt-2"><DsTabs v-model="view" :tabs="viewTabs" id-prefix="tax-register" :aria-label="t('tax.register.viewLabel')" /></div>
      <div class="p-3 sm:p-4">
        <div class="flex flex-wrap items-center gap-3">
          <div class="min-w-0 flex-1 basis-56">
            <DsInput id="tax-register-search" v-model="search" type="search" :placeholder="t('tax.register.searchPlaceholder')" :aria-label="t('tax.register.searchPlaceholder')" data-testid="tax-register-search" />
          </div>
          <DsButton variant="secondary" :class="filterCount ? '!border-primary-300 !bg-surface-selected !text-primary-700' : ''" data-testid="tax-register-filters" @click="showFilters = true">
            <template #icon><AdjustmentsHorizontalIcon class="h-5 w-5" /></template>
            {{ filterCount ? t('tax.screens.filtersCount', { count: filterCount }) : t('tax.screens.filters') }}
          </DsButton>
        </div>
        <div class="mt-3 flex flex-wrap items-center gap-2" data-testid="tax-register-chips">
          <span v-for="c in chips" :key="c.key" class="inline-flex min-h-[36px] items-center gap-1 rounded-lg bg-primary-50 pl-3 pr-1 text-sm font-semibold text-primary-700" :data-testid="`tax-register-chip-${c.key}`">
            {{ c.label }}
            <button type="button" class="flex h-8 w-8 items-center justify-center rounded-md hover:bg-primary-100" :aria-label="t('tax.screens.removeFilter', { label: c.label })" @click="c.remove()"><XMarkIcon class="h-4 w-4" /></button>
          </span>
          <p class="ml-auto text-sm font-medium text-secondary-600" data-testid="tax-register-count">{{ t('tax.files.count', { count: shownRows.length }) }}</p>
        </div>

        <p v-if="loadError" class="mt-4 rounded-xl border border-danger-200 bg-danger-50 p-4 text-small text-danger-700" role="alert">{{ t('tax.register.loadError') }}</p>
        <DsEmptyState v-else-if="!loading && shownRows.length === 0" class="mt-4" :title="search.trim() || flag || post || type ? t('tax.files.noMatch') : t('tax.register.empty', { year })">
          <template #icon><TableCellsIcon class="h-6 w-6" /></template>
        </DsEmptyState>

        <!-- By tax file -->
        <div v-else-if="view === 'file'" class="mt-3 overflow-x-auto rounded-lg border border-line" role="tabpanel">
          <table class="min-w-full text-left text-small">
            <thead class="bg-surface-muted text-caption uppercase tracking-wide text-secondary-500 [&_th]:whitespace-nowrap">
              <tr>
                <th class="px-3 py-3 font-semibold">{{ t('tax.register.columns.propertyTaxpayer') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.assessedIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.paidIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.remainingIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.overdueIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 font-semibold">{{ t('tax.register.columns.nextDue') }}</th>
                <th class="px-3 py-3 font-semibold">{{ t('tax.register.columns.payment') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.screens.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line">
              <tr v-for="row in pagedFiles.items" :key="row.dossier_id" class="hover:bg-surface-muted" :data-testid="`tax-register-row-${row.dossier_id}`">
                <td class="px-3 py-3">
                  <span class="block max-w-[24ch] truncate font-medium text-ink" :title="propertiesLabel(row)">{{ propertyName(row) }}</span>
                  <router-link :to="{ name: 'owner-tax-summary', params: { ownerCode: row.owner.code || row.owner.id }, query: { year } }" class="block max-w-[30ch] truncate text-caption text-secondary-500 hover:text-primary-700 hover:underline" :data-testid="`tax-register-owner-${row.dossier_id}`">
                    {{ titledName(row.owner.name, row.owner.salutation, t) }}<template v-if="row.accounting_post"> · {{ row.accounting_post }}</template>
                  </router-link>
                </td>
                <td class="px-3 py-3 text-right tabular-nums" :class="known(row) ? 'text-ink' : 'text-secondary-400'">{{ known(row) ? amount(row.assessed) : '—' }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="known(row) ? 'text-ink' : 'text-secondary-400'">{{ known(row) ? amount(paidOf(row)) : '—' }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="known(row) ? 'text-ink' : 'text-secondary-400'">{{ known(row) ? amount(row.remaining) : '—' }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="!known(row) ? 'text-secondary-400' : row.overdue_amount > 0 ? 'font-medium text-danger-700' : 'text-ink'">{{ known(row) ? amount(row.overdue_amount) : '—' }}</td>
                <td class="px-3 py-3 tabular-nums" :class="row.overdue_amount > 0 ? 'text-danger-700' : 'text-secondary-700'">{{ row.next_due_date ? formatCalendarDate(row.next_due_date) : '—' }}</td>
                <td class="px-3 py-3"><DsBadge :tone="PAYMENT_TONE[paymentStatus(row)]" dot>{{ t(`tax.screens.payment.${paymentStatus(row)}`) }}</DsBadge></td>
                <td class="px-3 py-3 text-right">
                  <DsIconButton size="sm" :label="t('tax.register.showDetail')" :data-testid="`tax-register-open-detail-${row.dossier_id}`" @click="detail = row"><EyeIcon class="h-5 w-5" /></DsIconButton>
                </td>
              </tr>
            </tbody>
            <tfoot class="border-t border-line-strong bg-surface-muted text-small font-semibold text-ink">
              <tr>
                <td class="px-3 py-3">{{ t('tax.files.count', { count: shownRows.length }) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.assessed) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.paid) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.remaining) }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="sums.overdue > 0 ? 'text-danger-700' : ''">{{ amount(sums.overdue) }}</td>
                <td colspan="3" />
              </tr>
            </tfoot>
          </table>
        </div>

        <!-- By taxpayer -->
        <div v-else-if="view === 'taxpayer'" class="mt-3 overflow-x-auto rounded-lg border border-line" role="tabpanel">
          <table class="min-w-full text-left text-small">
            <thead class="align-bottom bg-surface-muted text-caption uppercase tracking-wide text-secondary-500">
              <tr>
                <th class="px-3 py-3 font-semibold">{{ t('tax.files.columns.taxpayerOrProperty') }}</th>
                <th class="px-3 py-3 font-semibold">{{ t('tax.register.columns.notices') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.assessedIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.paidIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.remainingIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.overdueIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 font-semibold">{{ t('tax.register.columns.payment') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.screens.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line">
              <template v-for="g in pagedTaxpayers.items" :key="g.key">
                <tr class="bg-white" :data-testid="`tax-register-taxpayer-${g.key}`">
                  <td class="px-3 py-3">
                    <div class="flex items-center gap-2">
                      <button type="button" class="inline-flex h-7 w-7 flex-none items-center justify-center rounded-md text-secondary-500 hover:bg-secondary-100" :aria-expanded="opened.has(g.key)" :aria-label="opened.has(g.key) ? t('tax.screens.collapse', { name: g.label }) : t('tax.screens.expand', { name: g.label })" @click="toggle(g.key)">
                        <ChevronDownIcon class="h-4 w-4 transition-transform" :class="opened.has(g.key) ? '' : '-rotate-90'" />
                      </button>
                      <span class="min-w-0">
                        <span class="block max-w-[32ch] truncate font-semibold text-ink">{{ titledName(g.label, g.salutation, t) }}</span>
                        <span class="block text-caption text-secondary-500">{{ t('tax.screens.files', { count: g.rows.length }, g.rows.length) }}</span>
                      </span>
                    </div>
                  </td>
                  <td class="px-3 py-3"><DsBadge :tone="g.verified === g.rows.length ? 'success' : 'warning'">{{ t('tax.screens.verifiedOfShort', { verified: g.verified, total: g.rows.length }) }}</DsBadge></td>
                  <td class="px-3 py-3 text-right tabular-nums" :class="groupKnown(g) ? 'text-ink' : 'text-secondary-400'">{{ groupKnown(g) ? amount(g.assessed) : '—' }}</td>
                  <td class="px-3 py-3 text-right tabular-nums" :class="groupKnown(g) ? 'text-ink' : 'text-secondary-400'">{{ groupKnown(g) ? amount(g.paid) : '—' }}</td>
                  <td class="px-3 py-3 text-right tabular-nums" :class="groupKnown(g) ? 'text-ink' : 'text-secondary-400'">{{ groupKnown(g) ? amount(g.remaining) : '—' }}</td>
                  <td class="px-3 py-3 text-right tabular-nums" :class="!groupKnown(g) ? 'text-secondary-400' : g.overdue > 0 ? 'font-medium text-danger-700' : 'text-ink'">{{ groupKnown(g) ? amount(g.overdue) : '—' }}</td>
                  <td class="px-3 py-3"><DsBadge :tone="PAYMENT_TONE[g.payment]" dot>{{ t(`tax.screens.payment.${g.payment}`) }}</DsBadge></td>
                  <td class="px-3 py-3 text-right">
                    <DsIconButton size="sm" :label="t('tax.screens.openTaxpayer')" @click="openTaxpayer(g.rows[0])"><UserIcon class="h-5 w-5" /></DsIconButton>
                  </td>
                </tr>
                <template v-if="opened.has(g.key)">
                  <tr v-for="row in g.rows" :key="row.dossier_id" class="hover:bg-surface-muted">
                    <td class="py-3 pl-14 pr-5"><span class="block max-w-[24ch] truncate font-medium text-ink">{{ propertyName(row) }}</span></td>
                    <td class="px-3 py-3"><DsBadge :tone="NOTICE_TONE[noticeStatus(row)]">{{ t(`tax.screens.notice.${noticeStatus(row)}`) }}</DsBadge></td>
                    <td class="px-3 py-3 text-right tabular-nums" :class="known(row) ? 'text-ink' : 'text-secondary-400'">{{ known(row) ? amount(row.assessed) : '—' }}</td>
                    <td class="px-3 py-3 text-right tabular-nums" :class="known(row) ? 'text-ink' : 'text-secondary-400'">{{ known(row) ? amount(paidOf(row)) : '—' }}</td>
                    <td class="px-3 py-3 text-right tabular-nums" :class="known(row) ? 'text-ink' : 'text-secondary-400'">{{ known(row) ? amount(row.remaining) : '—' }}</td>
                    <td class="px-3 py-3 text-right tabular-nums" :class="!known(row) ? 'text-secondary-400' : row.overdue_amount > 0 ? 'text-danger-700' : 'text-ink'">{{ known(row) ? amount(row.overdue_amount) : '—' }}</td>
                    <td class="px-3 py-3"><DsBadge :tone="PAYMENT_TONE[paymentStatus(row)]" dot>{{ t(`tax.screens.payment.${paymentStatus(row)}`) }}</DsBadge></td>
                    <td class="px-3 py-3 text-right">
                      <DsIconButton size="sm" :label="t('tax.register.showDetail')" @click="detail = row"><EyeIcon class="h-5 w-5" /></DsIconButton>
                    </td>
                  </tr>
                </template>
              </template>
            </tbody>
            <tfoot class="border-t border-line-strong bg-surface-muted text-small font-semibold text-ink">
              <tr>
                <td class="px-3 py-3">{{ t('tax.screens.taxpayers', { count: taxpayers.length }, taxpayers.length) }}</td>
                <td class="px-3 py-3">{{ t('tax.screens.verifiedOfShort', { verified: verifiedCount, total: shownRows.length }) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.assessed) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.paid) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.remaining) }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="sums.overdue > 0 ? 'text-danger-700' : ''">{{ amount(sums.overdue) }}</td>
                <td colspan="2" />
              </tr>
            </tfoot>
          </table>
        </div>

        <!-- By accounting post -->
        <div v-else class="mt-3 overflow-x-auto rounded-lg border border-line" role="tabpanel">
          <table class="min-w-full text-left text-small">
            <thead class="bg-surface-muted text-caption uppercase tracking-wide text-secondary-500 [&_th]:whitespace-nowrap">
              <tr>
                <th class="px-3 py-3 font-semibold">{{ t('tax.register.columns.accountingPost') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.files') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.verified') }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.assessedIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.paidIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.remainingIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.register.columns.overdueIn', { currency: symbol }) }}</th>
                <th class="px-3 py-3 text-right font-semibold">{{ t('tax.screens.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line">
              <tr v-for="g in posts" :key="g.key" class="hover:bg-surface-muted" :data-testid="`tax-register-post-${g.key || 'none'}`">
                <td class="px-3 py-3 font-medium text-ink">{{ g.label || t('tax.screens.noPost') }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ g.rows.length }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ g.verified }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="groupKnown(g) ? 'text-ink' : 'text-secondary-400'">{{ groupKnown(g) ? amount(g.assessed) : '—' }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="groupKnown(g) ? 'text-ink' : 'text-secondary-400'">{{ groupKnown(g) ? amount(g.paid) : '—' }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="groupKnown(g) ? 'text-ink' : 'text-secondary-400'">{{ groupKnown(g) ? amount(g.remaining) : '—' }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="!groupKnown(g) ? 'text-secondary-400' : g.overdue > 0 ? 'font-medium text-danger-700' : 'text-ink'">{{ groupKnown(g) ? amount(g.overdue) : '—' }}</td>
                <td class="px-3 py-3 text-right">
                  <DsIconButton size="sm" :label="t('tax.register.showPostFiles')" :data-testid="`tax-register-drill-${g.key || 'none'}`" @click="drill(g.key)"><ChevronRightIcon class="h-5 w-5" /></DsIconButton>
                </td>
              </tr>
            </tbody>
            <tfoot class="border-t border-line-strong bg-surface-muted text-small font-semibold text-ink">
              <tr>
                <td class="px-3 py-3">{{ t('tax.register.allPosts') }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ shownRows.length }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ verifiedCount }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.assessed) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.paid) }}</td>
                <td class="px-3 py-3 text-right tabular-nums">{{ amount(sums.remaining) }}</td>
                <td class="px-3 py-3 text-right tabular-nums" :class="sums.overdue > 0 ? 'text-danger-700' : ''">{{ amount(sums.overdue) }}</td>
                <td />
              </tr>
            </tfoot>
          </table>
        </div>

        <div v-if="view !== 'post' && shownRows.length > 0" class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-secondary-100 pt-3">
          <p class="text-sm text-secondary-500">{{ t('tax.register.foot') }}</p>
          <div class="flex items-center gap-2">
            <span class="text-sm text-secondary-500">{{ view === 'file' ? t('tax.screens.range', { from: pagedFiles.from, to: pagedFiles.to, total: shownRows.length }) : t('tax.screens.range', { from: pagedTaxpayers.from, to: pagedTaxpayers.to, total: taxpayers.length }) }}</span>
            <SelectMenu v-model="pageSizeValue" :options="pageSizeOptions" :aria-label="t('tax.screens.pageSize')" class="w-40" />
            <DsIconButton variant="secondary" :label="t('tax.screens.previous')" :disabled="page <= 1" @click="page--"><ChevronLeftIcon class="h-5 w-5" /></DsIconButton>
            <DsIconButton variant="secondary" :label="t('tax.screens.next')" :disabled="page >= (view === 'file' ? pagedFiles.pages : pagedTaxpayers.pages)" @click="page++"><ChevronRightIcon class="h-5 w-5" /></DsIconButton>
          </div>
        </div>
      </div>
    </DsCard>

    <!-- A file's detail -->
    <DsDrawer :model-value="!!detail" :title="detail ? propertyName(detail) : ''" :subtitle="detail ? titledName(detail.owner.name, detail.owner.salutation, t) : ''" size="md" :close-label="t('common.close')" :testid="detail ? `tax-register-detail-${detail.dossier_id}` : 'tax-register-detail'" @update:model-value="(v: boolean) => { if (!v) detail = null }">
      <div v-if="detail" class="space-y-6 text-small">
        <dl class="grid grid-cols-2 gap-3">
          <div><dt class="text-caption text-secondary-500">{{ t('tax.register.columns.accountingPost') }}</dt><dd class="font-medium text-ink">{{ detail.accounting_post || t('tax.screens.noPost') }}</dd></div>
          <div><dt class="text-caption text-secondary-500">{{ t('tax.register.columns.articleNumber') }}</dt><dd class="font-medium text-ink">{{ detail.article_number || '—' }}</dd></div>
          <div v-if="detail.previous_assessed !== null"><dt class="text-caption text-secondary-500">{{ t('tax.register.columns.previousAssessed') }}</dt><dd class="font-medium tabular-nums text-ink">{{ money(detail.previous_assessed) }}</dd></div>
          <div v-if="detail.gap !== null && detail.gap !== 0"><dt class="text-caption text-secondary-500">{{ t('tax.register.columns.gap') }}</dt><dd class="font-medium tabular-nums" :class="detail.gap > 0 ? 'text-warning-700' : 'text-success-700'">{{ detail.gap > 0 ? '+' : '' }}{{ money(detail.gap) }}</dd></div>
          <div v-if="detail.arrears > 0"><dt class="text-caption text-secondary-500">{{ t('tax.register.columns.arrears') }}</dt><dd class="font-medium tabular-nums text-ink">{{ money(detail.arrears) }}</dd></div>
          <div><dt class="text-caption text-secondary-500">{{ t('tax.register.columns.reserve') }}</dt><dd class="font-medium tabular-nums text-ink">{{ money(detail.reserve_available) }}<span v-if="detail.shortfall > 0" class="block text-caption text-danger-700">{{ t('tax.register.shortBy', { amount: money(detail.shortfall) }) }}</span></dd></div>
        </dl>
        <p v-if="detail.catch_up?.behind && detail.catch_up.next_amount > 0" class="rounded-lg bg-warning-50 px-3 py-2 font-medium text-warning-700" :data-testid="`tax-register-catch-up-${detail.dossier_id}`">
          {{ detail.catch_up.due_now > 0
            ? t('tax.catchUp.dueNowShort', { amount: money(detail.catch_up.due_now) })
            : t('tax.catchUp.nextShort', { amount: money(detail.catch_up.next_amount), date: detail.catch_up.next_date ? formatCalendarDate(detail.catch_up.next_date) : '' }) }}
        </p>
        <section>
          <h3 class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.register.paidBySource') }}</h3>
          <dl class="mt-2 space-y-1">
            <div v-for="src in paidSources(detail)" :key="src.key" class="flex justify-between gap-4"><dt class="text-secondary-600">{{ t(`tax.register.columns.${src.key}`) }}</dt><dd class="tabular-nums text-ink">{{ money(src.amount) }}</dd></div>
            <p v-if="!paidSources(detail).length" class="text-secondary-500">{{ t('tax.register.nothingPaid') }}</p>
          </dl>
        </section>
        <section>
          <h3 class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.register.documentsTitle') }}</h3>
          <ul class="mt-2 space-y-1 text-secondary-700">
            <li>{{ t('tax.register.columns.notice') }}: {{ t(`tax.screens.notice.${noticeStatus(detail)}`) }}</li>
            <li>{{ t('tax.register.columns.statement') }}: {{ t(`tax.register.documents.statement.${detail.documents.statement}`) }}<span v-if="detail.documents.last_statement_at" class="text-secondary-500"> ({{ formatCalendarDate(detail.documents.last_statement_at) }})</span></li>
            <li>{{ t('tax.register.receiptsMissing', { count: detail.documents.receipts_missing }, detail.documents.receipts_missing) }}</li>
            <li v-if="detail.open_differences > 0">{{ t('tax.register.openDifferences', { count: detail.open_differences }, detail.open_differences) }}</li>
          </ul>
        </section>
        <section>
          <h3 class="text-caption uppercase tracking-wide text-secondary-500">{{ t('tax.register.whyLate') }}</h3>
          <ul v-if="detail.reasons.length" class="mt-2 list-disc space-y-1 pl-5 text-secondary-700" :data-testid="`tax-register-reasons-${detail.dossier_id}`">
            <li v-for="r in detail.reasons" :key="r" :data-reason="r">{{ t(`tax.register.reasons.${r}`) }}</li>
          </ul>
          <p v-else class="mt-2 text-secondary-500">{{ t('tax.register.noDelay') }}</p>
          <div v-if="detail.flags.length" class="mt-2 flex flex-wrap gap-1">
            <DsBadge v-for="f in detail.flags" :key="f" size="sm" :tone="URGENT_FLAGS.includes(f) ? 'danger' : 'warning'">{{ t(`tax.register.flags.${f}`) }}</DsBadge>
          </div>
        </section>
        <p v-if="detail.owner_note" class="rounded-lg border border-line p-3 text-secondary-700">
          <span class="block text-caption text-secondary-500">{{ t('tax.ownerNote.label') }}</span>{{ detail.owner_note }}
        </p>
      </div>
      <template #footer>
        <DsButton v-if="detail?.taxpayer_profile_id" variant="secondary" @click="router.push({ name: 'property-tax-taxpayer-documents', params: { id: detail.taxpayer_profile_id } })">
          <template #icon><FolderIcon class="h-5 w-5" /></template>{{ t('tax.register.openDocuments') }}
        </DsButton>
        <DsButton v-if="detail" @click="openFile(detail.dossier_id)">
          <template #icon><ChevronRightIcon class="h-5 w-5" /></template>{{ t('tax.register.openFile') }}
        </DsButton>
      </template>
    </DsDrawer>

    <!-- Filters -->
    <DsDrawer v-model="showFilters" :title="t('tax.screens.filters')" :subtitle="t('tax.screens.filtersHelp')" :close-label="t('common.close')" testid="tax-register-filters-drawer">
      <div class="space-y-4">
        <DsField v-slot="{ id }" :label="t('tax.register.flagFilter')">
          <SelectMenu :id="id" v-model="draft.flag" :options="flagOptions" data-testid="tax-register-flag" />
        </DsField>
        <DsField v-slot="{ id }" :label="t('tax.register.columns.accountingPost')">
          <SelectMenu :id="id" v-model="draft.post" :options="postOptions" searchable data-testid="tax-register-filter-post" />
        </DsField>
        <DsField v-slot="{ id }" :label="t('tax.screens.taxpayerType')">
          <SelectMenu :id="id" v-model="draft.type" :options="typeOptions" data-testid="tax-register-filter-type" />
        </DsField>
      </div>
      <template #footer>
        <DsButton variant="ghost" @click="resetFilters">{{ t('tax.screens.reset') }}</DsButton>
        <DsButton data-testid="tax-register-filters-apply" @click="applyFilters">{{ t('tax.screens.apply') }}</DsButton>
      </template>
    </DsDrawer>

    <BulkImportWizard :is-open="showImport" :allowed-types="['tax_records']" initial-type="tax_records" @update:is-open="showImport = $event" @import-completed="onImported" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import {
  AdjustmentsHorizontalIcon, ArrowDownTrayIcon, ArrowUpTrayIcon, BanknotesIcon, CheckCircleIcon, ChevronDownIcon, ChevronLeftIcon,
  ChevronRightIcon, ClockIcon, DocumentCheckIcon, DocumentTextIcon, EllipsisHorizontalIcon, ExclamationTriangleIcon, EyeIcon, FolderIcon,
  LinkIcon, TableCellsIcon, UserIcon, XMarkIcon
} from '@heroicons/vue/24/outline'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import { DsBadge, DsButton, DsCard, DsDrawer, DsEmptyState, DsField, DsIconButton, DsInput, DsKpiTile, DsPageHeader, DsTabs } from '@/shared/components/ds'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import propertyTaxApi from '@/services/propertyTaxApi'
import { getTaxRegister } from '@/services/taxRegisterApi'
import { currencySymbol, formatAmount, formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { downloadXlsx } from '@/utils/xlsx'
import { selectableYears, type FiscalYear } from '../utils/taxFiles'
import { REGISTER_FILTERS, URGENT_FLAGS, normalizeRegister, propertiesLabel, registerSheets, type Register, type RegisterFilter, type RegisterRow } from '../utils/taxRegister'
import { NOTICE_TONE, PAYMENT_TONE, byDueDate, groupRows, noticeStatus, notConfirmed, pageOf, paymentStatus, type RowGroup } from '../utils/taxScreens'

const { t, te } = useI18n()
const route = useRoute()
const router = useRouter()
const { canManageTax } = useTaxPermissions()

type View = 'file' | 'taxpayer' | 'post'
const VIEWS: View[] = ['file', 'taxpayer', 'post']
const q = (k: string) => (typeof route.query[k] === 'string' ? (route.query[k] as string) : '')

const fiscalYears = ref<FiscalYear[]>([])
const year = ref<number>(Number(route.query.year) || new Date().getFullYear())
const yearOptions = computed<SelectMenuOption[]>(() => selectableYears(fiscalYears.value).map((y) => ({ value: String(y), label: String(y) })))
const yearValue = computed({ get: () => String(year.value), set: (v: string) => { year.value = Number(v) } })
const view = ref<View>(VIEWS.includes(q('view') as View) ? (q('view') as View) : 'file')
const post = ref(q('post'))
const flag = ref<RegisterFilter>(q('flag') as RegisterFilter)
const type = ref(q('type'))
const search = ref('')
const register = ref<Register>(normalizeRegister(null, year.value))
const loading = ref(false)
const loadError = ref(false)
const detail = ref<RegisterRow | null>(null)
const showFilters = ref(false)
const showImport = ref(false)
const showMenu = ref(false)
const menuRoot = ref<HTMLElement | null>(null)
const draft = reactive({ flag: '' as RegisterFilter, post: '', type: '' })
const opened = ref(new Set<string>())
const page = ref(1)
const pageSize = ref(25)
const todayIso = new Date().toISOString().slice(0, 10)
let requestSeq = 0

const currency = computed(() => register.value.currency || 'XOF')
const symbol = computed(() => currencySymbol(currency.value))
const amount = (minor: number) => formatAmount(fromMinorUnits(minor, currency.value), currency.value)
const money = (minor: number) => formatMoney(fromMinorUnits(minor, currency.value), currency.value)
const paidOf = (r: RegisterRow) => r.paid.total + r.paid.credits_withholding + r.paid.credits_relief
const known = (r: RegisterRow) => noticeStatus(r) !== 'missing'
const propertyName = (r: RegisterRow) => r.properties[0]?.title || r.asset_label
const groupKnown = (g: RowGroup) => g.rows.some(known)

// The register filters server-side by post, flag and search; the taxpayer type and "no post yet" are filtered here.
const NO_POST = '-'
const shownRows = computed(() => byDueDate(register.value.rows.filter((r) => (!type.value || r.taxpayer_type === type.value) && (post.value !== NO_POST || !r.accounting_post))))
const sums = computed(() => shownRows.value.reduce((s, r) => ({ assessed: s.assessed + r.assessed, paid: s.paid + paidOf(r), remaining: s.remaining + r.remaining, overdue: s.overdue + r.overdue_amount }), { assessed: 0, paid: 0, remaining: 0, overdue: 0 }))
const verifiedCount = computed(() => shownRows.value.filter((r) => ['confirmed', 'imported'].includes(noticeStatus(r))).length)
const taxpayers = computed(() => groupRows(shownRows.value, 'taxpayer'))
const posts = computed(() => groupRows(shownRows.value, 'post').sort((a, b) => (a.key === '' ? 1 : b.key === '' ? -1 : a.key.localeCompare(b.key))))
const pagedFiles = computed(() => pageOf(shownRows.value, page.value, pageSize.value))
const pagedTaxpayers = computed(() => pageOf(taxpayers.value, page.value, pageSize.value))
const pageSizeOptions = [25, 50, 100].map((n) => ({ value: String(n), label: t('tax.screens.perPage', { count: n }) }))
const pageSizeValue = computed({ get: () => String(pageSize.value), set: (v: string) => { pageSize.value = Number(v); page.value = 1 } })

const paidTotal = computed(() => register.value.totals.paid + register.value.totals.credits)
const collected = computed(() => {
  const a = register.value.totals.assessed
  return a > 0 ? Math.round((paidTotal.value / a) * 1000) / 10 : 0
})
const noticed = computed(() => register.value.rows.filter(known).length)
const estimate = computed(() => notConfirmed(register.value.rows))
const viewTabs = computed(() => VIEWS.map((v) => ({ value: v, label: t(`tax.register.views.${v}`) })))

const typeLabel = (v: string) => (te(`tax.screens.taxpayerTypes.${v}`) ? t(`tax.screens.taxpayerTypes.${v}`) : v)
const flagOptions = computed<SelectMenuOption[]>(() => [{ value: '', label: t('tax.register.allFiles') }, ...REGISTER_FILTERS.map((f) => ({ value: f, label: t(`tax.register.filters.${f}`) }))])
const postOptions = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('tax.screens.any') },
  { value: NO_POST, label: t('tax.screens.noPost') },
  ...register.value.totals_by_accounting_post.map((p) => p.accounting_post).filter(Boolean).sort().map((v) => ({ value: v, label: v }))
])
const typeOptions = computed<SelectMenuOption[]>(() => [
  { value: '', label: t('tax.screens.any') },
  ...[...new Set(register.value.rows.map((r) => r.taxpayer_type).filter(Boolean))].map((v) => ({ value: v, label: typeLabel(v) }))
])
const filterCount = computed(() => [flag.value, post.value, type.value].filter(Boolean).length)
const chips = computed(() => {
  const out: { key: string; label: string; remove: () => void }[] = []
  if (post.value) out.push({ key: 'post', label: post.value === NO_POST ? t('tax.screens.noPost') : t('tax.screens.postChip', { post: post.value }), remove: () => { post.value = '' } })
  if (flag.value) out.push({ key: 'flag', label: t(`tax.register.filters.${flag.value}`), remove: () => { flag.value = '' } })
  if (type.value) out.push({ key: 'type', label: typeLabel(type.value), remove: () => { type.value = '' } })
  return out
})

const paidSources = (row: RegisterRow) =>
  [
    { key: 'fromReserve', amount: row.paid.from_reserve },
    { key: 'advance', amount: row.paid.advance },
    { key: 'byOwner', amount: row.paid.by_owner },
    { key: 'opening', amount: row.paid.opening },
    { key: 'creditsWithholding', amount: row.paid.credits_withholding },
    { key: 'creditsRelief', amount: row.paid.credits_relief }
  ].filter((s) => s.amount !== 0)

function toggle(key: string) {
  const s = new Set(opened.value)
  if (s.has(key)) s.delete(key)
  else s.add(key)
  opened.value = s
}
function drill(key: string) {
  post.value = key || NO_POST
  view.value = 'file'
}
function openFile(id: string) {
  router.push({ name: 'property-tax-file', params: { id } })
}
function openTaxpayer(r: RegisterRow) {
  router.push({ name: 'owner-tax-summary', params: { ownerCode: r.owner.code || r.owner.id }, query: { year: String(year.value) } })
}
function go(to: RouteLocationRaw) {
  showMenu.value = false
  router.push(to)
}
function applyFilters() {
  flag.value = draft.flag
  post.value = draft.post
  type.value = draft.type
  showFilters.value = false
}
function resetFilters() {
  Object.assign(draft, { flag: '', post: '', type: '' })
  applyFilters()
}
watch(showFilters, (o) => { if (o) Object.assign(draft, { flag: flag.value, post: post.value, type: type.value }) })
function onImported() {
  showImport.value = false
  void load()
}
function onDocClick(e: MouseEvent) {
  if (showMenu.value && menuRoot.value && !menuRoot.value.contains(e.target as Node)) showMenu.value = false
}

async function load() {
  const seq = ++requestSeq
  loading.value = true
  loadError.value = false
  try {
    const res = await getTaxRegister({ fiscal_year: year.value, accounting_post: post.value === NO_POST ? '' : post.value, flag: flag.value, search: search.value })
    if (seq !== requestSeq) return
    register.value = res
  } catch {
    if (seq !== requestSeq) return
    loadError.value = true
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

function exportSheet() {
  const name = t('tax.register.fileName', { year: register.value.fiscal_year }) + (post.value ? `-${post.value}` : '')
  downloadXlsx(name, registerSheets({ ...register.value, rows: shownRows.value }, t, fromMinorUnits))
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(load, 300)
})
watch([year, post, flag], () => void load())
watch([year, post, flag, type, view], () => {
  page.value = 1
  router.replace({ query: { ...route.query, year: String(year.value), post: post.value || undefined, flag: flag.value || undefined, type: type.value || undefined, view: view.value === 'file' ? undefined : view.value } })
})
onBeforeUnmount(() => {
  clearTimeout(searchTimer)
  document.removeEventListener('click', onDocClick)
})

onMounted(async () => {
  document.addEventListener('click', onDocClick)
  try {
    fiscalYears.value = await propertyTaxApi.listFiscalYears()
  } catch {
    fiscalYears.value = []
  }
  await load()
})
</script>

<style scoped>
.menu-item {
  @apply flex min-h-[44px] w-full items-center gap-3 rounded-lg px-3 text-left text-sm font-medium text-secondary-700 hover:bg-secondary-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500;
}
</style>
