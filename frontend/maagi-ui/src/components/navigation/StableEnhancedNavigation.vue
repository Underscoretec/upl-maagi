<template>
  <div class="stable-enhanced-navigation">
    <!-- Real-time Updates Indicator -->
    <div
      v-if="showUpdatesIndicator && hasRecentUpdates"
      class="updates-indicator mb-2"
    >
      <div class="indicator-dot animate-pulse" />
      <span class="indicator-text">{{ t('navigation.performance.realTimeUpdate') }}</span>
    </div>

    <!-- Navigation Items -->
    <div class="space-y-1 flex-1 overflow-y-visible">
      <!-- ── HOME ── (Overview replaces the old standalone Dashboard entry) -->
      <CollapsibleSection :title="t('navigation.groups.home')" :default-open="true">
        <template #icon><HomeIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'agency-overview' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-overview') }"
        >
          <div class="nav-icon"><Squares2X2Icon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.overview') }}</span>
        </router-link>
        <router-link
          :to="{ name: 'agency-my-work' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-my-work') }"
        >
          <div class="nav-icon"><ClipboardDocumentCheckIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.myWork') }}</span>
        </router-link>
      </CollapsibleSection>

      <!-- ── PORTFOLIO ── -->
      <CollapsibleSection :title="t('navigation.groups.portfolio')" :default-open="true">
        <template #icon><BriefcaseIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          to="/owners"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('owners-list') }"
        >
          <div class="nav-icon"><UsersIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.propertyOwners') }}</span>
          <div class="nav-badge bg-green-100 text-green-800">{{ badges.owners }}</div>
        </router-link>

        <router-link
          to="/properties"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('properties-list') }"
        >
          <div class="nav-icon"><BuildingOffice2Icon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.navProperties') }}</span>
          <div class="nav-badge bg-yellow-100 text-yellow-800">{{ badges.properties }}</div>
        </router-link>

        <router-link
          :to="{ name: 'engagements' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('engagements') || isActiveRoute('engagements-create') || isActiveRoute('engagements-detail') || isActiveRoute('engagements-edit') }"
        >
          <div class="nav-icon"><ClipboardDocumentListIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.engagements') }}</span>
        </router-link>

      </CollapsibleSection>

      <!-- ── LEASING ── (proposal: 3 shortcuts — Prospects, Leases, Renters, in
           lifecycle order; Prospects is independent, Leases/Renters open the
           consolidated workspace at their tab; Calendar is a tab, not a sidebar item) -->
      <CollapsibleSection :title="t('navigation.groups.leasing')" :default-open="true">
        <template #icon><ArrowTrendingUpIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'prospects' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('prospects') || isActiveRoute('renter-screening') }"
        >
          <div class="nav-icon"><UsersIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.prospectsAndScreening') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'leasing-leases' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('leasing-leases') || isActiveRoute('leases') || isActiveRoute('leases-create') || isActiveRoute('leases-detail') || isActiveRoute('leases-edit') }"
        >
          <div class="nav-icon"><DocumentTextIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.leases') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'leasing-renters' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('leasing-renters') || isActiveRoute('renters') }"
        >
          <div class="nav-icon"><UserGroupIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.renters') }}</span>
          <div v-if="badges.renters" class="nav-badge bg-purple-100 text-purple-800">{{ badges.renters }}</div>
        </router-link>
      </CollapsibleSection>

      <!-- ── SALES ── (service line — placeholder; the sales offering is not built yet) -->
      <CollapsibleSection :title="t('navigation.groups.sales', 'Sales')" :default-open="false">
        <template #icon><TagIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <div class="nav-item nav-subitem opacity-60 cursor-default select-none" aria-disabled="true">
          <div class="nav-icon"><TagIcon class="h-5 w-5 text-gray-300" /></div>
          <span class="nav-label">{{ t('navigation.sales', 'Sales') }}</span>
          <span class="nav-badge bg-gray-100 text-gray-500">{{ t('navigation.comingSoon', 'Soon') }}</span>
        </div>
      </CollapsibleSection>

      <!-- ── TAX ── (service line — agency-managed owner tax; promoted out of Finance) -->
      <CollapsibleSection v-if="canViewTax" :title="t('navigation.groups.tax', 'Tax')" :default-open="false">
        <template #icon><BuildingLibraryIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'property-tax-dashboard' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-dashboard') }"
        >
          <div class="nav-icon"><Squares2X2Icon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxOverview') }}</span>
        </router-link>

        <!-- Tax status register: every tax file of the year with what is paid, owed and missing (P0.5a) -->
        <router-link
          :to="{ name: 'property-tax-register' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-register') }"
          data-testid="nav-tax-register"
        >
          <div class="nav-icon"><TableCellsIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxRegister') }}</span>
        </router-link>

        <!-- Declarations: the tax records, their payments, legal proceedings and amendments -->
        <router-link
          :to="{ name: 'property-tax-declarations' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-declarations') || isActiveRoute('property-tax-declaration-records') || isActiveRoute('property-tax-property-declaration') || isActiveRoute('property-tax-declaration-detail') || isActiveRoute('property-tax-payments') || isActiveRoute('property-tax-legal-proceedings') || isActiveRoute('property-tax-amending-declarations') }"
        >
          <div class="nav-icon"><DocumentTextIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxDeclarations') }}</span>
        </router-link>

        <!-- Tax files: one per property and year, with the DGI notice and its instalments -->
        <router-link
          :to="{ name: 'property-tax-files' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-files') || isActiveRoute('property-tax-file') }"
        >
          <div class="nav-icon"><FolderOpenIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxFiles') }}</span>
        </router-link>

        <!-- DGI account statements: arrears, penalties and payments as the tax authority books them -->
        <router-link
          :to="{ name: 'property-tax-statements' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-statements') || isActiveRoute('property-tax-statement') || isActiveRoute('property-tax-statement-new') }"
          data-testid="nav-tax-statements"
        >
          <div class="nav-icon"><DocumentTextIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxStatements') }}</span>
        </router-link>

        <!-- DGI receipts (quittances): the proof of each payment to the tax authority -->
        <router-link
          :to="{ name: 'property-tax-receipts' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-receipts') || isActiveRoute('property-tax-receipt') || isActiveRoute('property-tax-receipt-new') }"
          data-testid="nav-tax-receipts"
        >
          <div class="nav-icon"><ReceiptPercentIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxReceipts') }}</span>
        </router-link>

        <!-- Renter withholding: proof that renters who withhold paid the tax authority -->
        <router-link
          :to="{ name: 'property-tax-withholding' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-withholding') }"
          data-testid="nav-tax-withholding"
        >
          <div class="nav-icon"><ReceiptPercentIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxWithholding') }}</span>
        </router-link>

        <!-- Taxpayers: one tax account per owner, with the tax profile and registration number -->
        <router-link
          :to="{ name: 'property-tax-accounts' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-accounts') }"
        >
          <div class="nav-icon"><UserGroupIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxTaxpayers') }}</span>
        </router-link>

        <!-- The expanded tax service: prices and the agency's report (P0.5e) -->
        <router-link
          :to="{ name: 'property-tax-services' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-services') }"
          data-testid="nav-tax-services"
        >
          <div class="nav-icon"><BriefcaseIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxServices') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'property-tax-reports' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('property-tax-reports') }"
        >
          <div class="nav-icon"><DocumentChartBarIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.taxReports') }}</span>
        </router-link>
      </CollapsibleSection>

      <!-- ── FINANCE ── -->
      <CollapsibleSection v-if="canViewFinancial" :title="t('navigation.groups.finance')" :default-open="false">
        <template #icon><CurrencyDollarIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <!-- "Financial Overview" (legacy financial-dashboard route) retired
             from the nav in favor of the Control Center cockpit below — the
             route itself is kept (NOT redirected) because it still carries
             unique profitability/trend content (Net Revenue, Total
             Commissions/Fees/Expenses with all-time/this-year presets, plus
             the Expenses/Vendor-payables/Advance-exposure cards) that the
             Control Center intentionally does not cover. Re-surface it (or
             fold that content elsewhere) as a separate decision. -->

        <!-- Order follows the Finance cockpit flow: monthly cockpit → outflows
             → inflows → (Arrears, pending its own view) → billing docs →
             expenses → statements → ledger. Arrears (Impayés) is intentionally
             NOT linked here yet — its case-queue view does not exist (backlog).
             Vendors (supplier directory) was moved to the Operations group. -->

        <!-- Financial Control Center cockpit — gated on financial:view,
             matching the GET /api/v1/reporting/control-center endpoint's
             own permission (the whole response is gated, not a sub-block). -->
        <router-link
          v-if="canViewControlCenter"
          :to="{ name: 'control-center' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('control-center') }"
        >
          <div class="nav-icon"><Squares2X2Icon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('controlCenter.navLabel') }}</span>
        </router-link>

        <router-link
          v-if="canPrepareDisbursements"
          :to="{ name: 'owner-payments' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('owner-payments') || isActiveRoute('process-payments') }"
        >
          <div class="nav-icon"><CreditCardIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.paymentCenter') }}</span>
        </router-link>

        <!-- Owner advances — gated on financial:read, matching GET /api/v1/owners/advances. -->
        <router-link
          v-if="canViewOwnerAdvances"
          :to="{ name: 'owner-advances' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('owner-advances') }"
        >
          <div class="nav-icon"><ArrowsRightLeftIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.ownerAdvances') }}</span>
        </router-link>

        <!-- F2a Collections workspace — gated on collections:view, matching
             the GET /api/v1/collections endpoint's own permission. -->
        <router-link
          v-if="canViewCollections"
          :to="{ name: 'collections' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('collections') }"
        >
          <div class="nav-icon"><BanknotesIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('collections.navLabel') }}</span>
        </router-link>

        <!-- Arrears (Impayés) case queue — renters behind on payments; gated on
             collections:view, matching the GET /api/v1/arrears endpoint. -->
        <router-link
          v-if="canViewCollections"
          :to="{ name: 'arrears' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('arrears') }"
        >
          <div class="nav-icon"><ClockIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('arrears.navLabel') }}</span>
        </router-link>

        <!-- Billing documents — a SINGLE entry (the invoice register,
             InvoiceListView) whose label follows the tenant's renter document
             culture: "Rent Notices" (notice-first, FR/OHADA) or "Invoices"
             (invoice-first, Anglo). The old mislabelled "Rent Notices" item
             (financial-statements → StatementsView, an owner+renter
             Statement-of-Account) was removed — that content is covered by the
             unified Statements workspace below. -->
        <router-link
          :to="{ name: 'financial-invoices' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('financial-invoices') || isActiveRoute('financial-invoice-detail') || isActiveRoute('financial-statements') }"
        >
          <div class="nav-icon"><DocumentTextIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t(billingDocLabelKey) }}</span>
        </router-link>

        <!-- Expenses + Vendors (added after Phase 1–11 ship) -->
        <router-link
          :to="{ name: 'expenses-list' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('expenses-list') || isActiveRoute('expenses-new') || isActiveRoute('expenses-detail') }"
        >
          <div class="nav-icon"><ReceiptPercentIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.expenses') }}</span>
        </router-link>

        <!-- Unified Statements workspace (owner + renter) — gated on
             agency_financials:view specifically, matching the endpoint's
             permission (narrower than this Finance group's financial:view). -->
        <router-link
          v-if="canViewAgencyStatements"
          :to="{ name: 'statements-workspace' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('statements-workspace') }"
        >
          <div class="nav-icon"><DocumentChartBarIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('statements.workspace.navLabel') }}</span>
        </router-link>

        <router-link
          v-if="canViewGeneralLedger"
          :to="{ name: 'accounts-list' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('accounts-list') || isActiveRoute('account-detail') }"
        >
          <div class="nav-icon"><BookOpenIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ $t('navigation.generalLedger') }}</span>
        </router-link>
      </CollapsibleSection>

      <!-- ── INSIGHTS ── (top-level, gated by insights:view; hidden until
           permissions resolve — never fail open. Portfolio/Financial performance
           join here when their screens ship.) -->
      <CollapsibleSection v-if="canViewInsights" :title="t('navigation.groups.insights')" :default-open="false">
        <template #icon><ChartBarIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'insights-reports' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('insights-reports') || isActiveRoute('insights-reports-submit') || isActiveRoute('insights-reports-detail') }"
        >
          <div class="nav-icon"><DocumentChartBarIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.insightsReports') }}</span>
        </router-link>
      </CollapsibleSection>

      <!-- ── DOCUMENTS ── -->
      <CollapsibleSection :title="t('navigation.groups.documents')" :default-open="false">
        <template #icon><FolderIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'documents-hub' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('documents-hub') }"
        >
          <div class="nav-icon"><FolderOpenIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.documentsHub') }}</span>
        </router-link>
      </CollapsibleSection>

      <!-- ── OPERATIONS ── -->
      <CollapsibleSection :title="t('navigation.groups.operations')" :default-open="false">
        <template #icon><WrenchScrewdriverIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'agency-maintenance-dashboard' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-maintenance-dashboard') }"
        >
          <div class="nav-icon"><ChartBarIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.maintenanceDashboard') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'agency-maintenance-requests' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-maintenance-requests') || isActiveRoute('agency-maintenance-request-detail') }"
        >
          <div class="nav-icon"><ClipboardDocumentListIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('common.nav.maintenanceRequests') }}</span>
          <div v-if="badges.maintenanceRequests > 0" class="nav-badge bg-orange-100 text-orange-800">{{ badges.maintenanceRequests }}</div>
        </router-link>

        <!-- Move-ins / Move-outs (handover lifecycle: inspection, meters, keys). -->
        <router-link
          v-if="canViewMove"
          :to="{ name: 'move-events' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('move-events') }"
        >
          <div class="nav-icon"><ArrowsRightLeftIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('moveEvents.navLabel') }}</span>
        </router-link>

        <!-- Vendors / supplier directory — moved here from Finance: vendors are
             assigned on work orders, while vendor payables live in Payment
             Center. -->
        <router-link
          :to="{ name: 'vendors-list' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('vendors-list') || isActiveRoute('vendors-detail') }"
        >
          <div class="nav-icon"><BuildingStorefrontIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.vendors') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'communication-center' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('communication-center') }"
        >
          <div class="nav-icon"><ChatBubbleLeftRightIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.communicationCenter') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'schedules' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('schedules') || isActiveRoute('schedule-detail') }"
        >
          <div class="nav-icon"><ClockIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.schedules') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'agency-calendar' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-calendar') }"
        >
          <div class="nav-icon"><CalendarIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.calendar', 'Calendar') }}</span>
        </router-link>

        <router-link
          :to="{ name: 'staff-management' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('staff-management') }"
        >
          <div class="nav-icon"><Cog6ToothIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.agencyOperations') }}</span>
        </router-link>
        <!-- "Performance Analytics" (legacy /reports view) is hidden until
             the dashboards are wired to live data — most metrics are still
             canned. Re-enable by un-commenting this block. -->
        <!--
        <router-link
          :to="{ name: 'agency-operations-reports' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-operations-reports') }"
        >
          <div class="nav-icon"><ArrowTrendingUpIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.performanceAnalytics') }}</span>
        </router-link>
        -->
      </CollapsibleSection>

      <!-- ── SETTINGS ── -->
      <CollapsibleSection :title="t('navigation.groups.settings')" :default-open="false">
        <template #icon><Cog6ToothIcon class="mr-3 h-5 w-5 text-gray-500" /></template>
        <router-link
          :to="{ name: 'settings-data-management' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('settings-data-management') }"
        >
          <div class="nav-icon"><CircleStackIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.dataManagement', 'Data Management') }}</span>
        </router-link>
        <router-link
          :to="{ name: 'agency-configuration' }"
          class="nav-item nav-subitem group"
          :class="{ 'nav-item-active': isActiveRoute('agency-configuration') }"
        >
          <div class="nav-icon"><Cog6ToothIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">{{ t('navigation.configuration') }}</span>
        </router-link>
      </CollapsibleSection>
    </div>

  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useBadgeService } from '@/services/badgeService'
import { useOwnerStore } from '@/stores/owner'
import { usePropertyStore } from '@/stores/property'
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useBillingDocumentCulture } from '@/composables/useBillingDocumentCulture'
import CollapsibleSection from '@/shared/components/CollapsibleSection.vue'
import { HomeIcon, Squares2X2Icon, UsersIcon, BuildingOffice2Icon, ClipboardDocumentListIcon, ClipboardDocumentCheckIcon, ChartBarIcon, DocumentTextIcon, DocumentChartBarIcon, UserGroupIcon, BookOpenIcon, ReceiptPercentIcon, BuildingStorefrontIcon, CreditCardIcon, BuildingLibraryIcon, FolderOpenIcon, ChatBubbleLeftRightIcon, ClockIcon, CalendarIcon, Cog6ToothIcon, CircleStackIcon, ArrowTrendingUpIcon, BriefcaseIcon, CurrencyDollarIcon, FolderIcon, WrenchScrewdriverIcon, TagIcon, BanknotesIcon, ArrowsRightLeftIcon, TableCellsIcon } from '@heroicons/vue/24/outline'

interface NavigationConfig {
  id: string
  name: string
}

interface Props {
  cacheStrategy?: 'aggressive' | 'moderate' | 'minimal'
  performanceMode?: 'optimized' | 'standard' | 'debug'
  badgeUpdateStrategy?: 'real-time' | 'polling' | 'manual'
  showUpdatesIndicator?: boolean
  enableSmartRoleAdaptation?: boolean
  debugMode?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  cacheStrategy: 'aggressive',
  performanceMode: 'optimized',
  badgeUpdateStrategy: 'real-time',
  showUpdatesIndicator: true,
  enableSmartRoleAdaptation: true,
  debugMode: false
})

const emit = defineEmits<{
  navigationReady: [config: NavigationConfig[]]
  sectionChanged: [sectionId: string]
  actionExecuted: [actionId: string, sectionId: string]
  performanceAlert: [metric: string, value: number]
}>()

const route = useRoute()
const { t } = useI18n()

// Finance visibility (Phase 1 — least-privilege nav gating). Mirrors OverviewView's
// financial-cycle gate: no Finance/Tax menu without financial:view. Payment Center
// (outgoing agency money) is further restricted to disbursement preparers.
const { hasPermission, getAllPermissions } = useRolePermissions()
// Billing-document surface label — "Rent Notices" (notice-first) or "Invoices"
// (invoice-first) per the tenant's renter document culture.
const { billingDocLabelKey } = useBillingDocumentCulture()
const canViewFinancial = computed(() => hasPermission('financial', 'view'))
const canPrepareDisbursements = computed(() => hasPermission('disbursements', 'prepare'))
// Owner advances register — matches the financial:read gate on the advances endpoints.
// Fail OPEN on an empty permission catalog, like the other per-item finance gates.
const canViewOwnerAdvances = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return !resolved || hasPermission('financial', 'read')
})
// Statements workspace — matches the GET /api/v1/statements endpoint's own
// permission exactly (agency_financials:view), narrower than the Finance
// group's financial:view gate above.
// Insights — fail CLOSED (unlike the per-item gates below): hidden until the permission
// catalog has resolved AND insights:view is granted.
const canViewInsights = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return resolved && hasPermission('insights', 'view')
})
const canViewAgencyStatements = computed(() => hasPermission('agency_financials', 'view'))
// General Ledger (F1 remap, per-item gate) — Phase 1 seeded `financial_control:view`
// on leadership/accountant/operational-manager roles, but NOT on property_manager
// (see migrations/20261016174858_provision_agency_financial_visibility_permissions.sql).
// Fail OPEN: if the permission catalog hasn't resolved anything for this user yet
// (effectivePermissions empty — bootstrap race, or hasPermission's known dead-permission
// failure mode), default to showing the link rather than wrongly hiding it from managers.
const canViewGeneralLedger = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return !resolved || hasPermission('financial_control', 'view')
})
// F2a Collections workspace — matches the GET /api/v1/collections
// endpoint's own permission exactly (collections:view). Fail OPEN on the same
// basis as the General Ledger per-item gate above (empty permission catalog →
// show rather than wrongly hide).
const canViewCollections = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return !resolved || hasPermission('collections', 'view')
})
// Move-ins / Move-outs operations workspace — matches the move:view route gate.
// Fail OPEN on an empty permission catalog (show rather than wrongly hide).
const canViewMove = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return !resolved || hasPermission('move', 'view')
})
// Financial Control Center cockpit — matches the GET
// /api/v1/reporting/control-center endpoint's own permission exactly
// (financial:view — the whole response is gated, same gate as
// canViewFinancial above). Fail OPEN on the same basis as the other
// per-item finance gates above (empty permission catalog → show rather
// than wrongly hide).
const canViewControlCenter = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return !resolved || hasPermission('financial', 'view')
})
// Tax group — matches the tax:view route gate (financial access matrix); Tax is
// a separate access axis from the Finance group's financial:view. Fail CLOSED
// (like Finance/Insights): hidden until the permission catalog has resolved AND
// tax:view is granted.
const { canViewTax } = useTaxPermissions()
const { badgeService, isConnected } = useBadgeService()
const ownerStore = useOwnerStore()
const propertyStore = usePropertyStore()

// Reactive state
const hasRecentUpdates = ref(false)
const refreshIntervalId = ref<ReturnType<typeof setInterval> | null>(null)

// Badge data
const badges = computed(() => ({
  dashboard: badgeService.getBadges('dashboard').count || 3,
  owners: ownerStore.totalOwners || 0,
  properties: propertyStore.totalProperties || propertyStore.properties?.length || 0,
  renters: badgeService.getBadges('renters').new || '',
  maintenanceRequests: badgeService.getBadges('maintenance').pending || 0
}))

// Performance metrics
const performanceScore = ref(98)
const showPerformanceInfo = computed(() => props.debugMode)

// Methods
const isActiveRoute = (routeName: string) => {
  return route.name === routeName
}

const simulateBadgeUpdates = () => {
  if (props.badgeUpdateStrategy === 'real-time') {
    const interval = setInterval(() => {
      badgeService.refreshSection('owners')
      badgeService.refreshSection('properties')
    }, 30000)
    refreshIntervalId.value = interval
  }
}

// Lifecycle
onMounted(async () => {
  await badgeService.initializeBadges('property_manager')

  emit('navigationReady', [
    { id: 'dashboard', name: 'Dashboard' },
    { id: 'portfolio', name: 'Portfolio' },
    { id: 'leasing', name: 'Leasing' },
    { id: 'finance', name: 'Finance' },
    { id: 'documents', name: 'Documents' },
    { id: 'operations', name: 'Operations' },
    { id: 'settings', name: 'Settings' }
  ])

  if (props.badgeUpdateStrategy !== 'real-time' || !isConnected.value) {
    simulateBadgeUpdates()
  }

  setTimeout(() => {
    emit('performanceAlert', 'performance-score', performanceScore.value)
  }, 1000)
})

onBeforeUnmount(() => {
  if (refreshIntervalId.value) {
    clearInterval(refreshIntervalId.value)
  }
})
</script>

<style scoped>
.stable-enhanced-navigation {
  @apply space-y-1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

/* Navigation Items */
.nav-item {
  @apply flex items-center px-2 py-2 text-sm font-medium rounded-md;
  @apply text-gray-600 hover:bg-gray-50 hover:text-gray-900;
  @apply transition-colors duration-200;
  @apply relative;
}

.nav-item-active {
  @apply text-gray-900 bg-gray-100;
}

.nav-icon {
  @apply text-base mr-3;
}

.nav-label {
  @apply flex-1;
}

.nav-badge {
  @apply text-xs px-2 py-1 rounded-full font-medium;
  @apply ml-auto;
}

/* Subitem (indented) */
.nav-subitem {
  @apply text-sm;
  @apply pl-4;
}

/* Updates Indicator */
.updates-indicator {
  @apply flex items-center gap-2 px-3 py-2;
  @apply text-xs text-green-600 bg-green-50 rounded-lg;
  @apply border border-green-200;
}

.indicator-dot {
  @apply w-2 h-2 bg-green-500 rounded-full;
}

.indicator-text {
  @apply font-medium;
}

/* Performance Indicator */
.performance-indicator {
  @apply mt-4 px-2 py-1 text-xs text-gray-500;
  @apply border-t border-gray-200;
}

.performance-text {
  @apply text-center;
}
</style>
