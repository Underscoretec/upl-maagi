<template>
  <div class="p-6 space-y-6" data-testid="tax-file-detail">
    <router-link
      :to="{ name: 'property-tax-files', query: file ? { year: String(file.fiscal_year) } : {} }"
      class="inline-flex items-center gap-1 text-sm text-gray-600 hover:text-gray-900"
    >
      <ArrowLeftIcon class="h-4 w-4" />
      {{ t('tax.files.backToList') }}
    </router-link>

    <div v-if="loading && !file" class="flex h-40 items-center justify-center">
      <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-blue-600"></div>
    </div>
    <p v-else-if="loadError" class="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">{{ t('tax.files.loadError') }}</p>

    <template v-else-if="file">
      <!-- Header -->
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p class="text-sm text-gray-500">{{ t('tax.files.fileOfYear', { year: file.fiscal_year }) }}</p>
          <h1 class="text-2xl font-bold text-gray-900" data-testid="tax-file-taxpayer">
            <router-link :to="{ name: 'owner-tax-summary', params: { ownerCode: file.taxpayer.owner_id }, query: { year: file.fiscal_year } }" class="hover:text-blue-700 hover:underline">
              {{ titledName(file.taxpayer.name, file.taxpayer.salutation, t) }}
            </router-link>
          </h1>
          <p class="mt-1 text-sm text-gray-600">
            {{ file.taxable_asset.label }}
            <span v-if="file.taxable_asset.authority_reference" class="text-gray-400">· {{ file.taxable_asset.authority_reference }}</span>
          </p>
          <p v-if="file.accounting_post" class="mt-1 text-xs text-gray-500" data-testid="tax-file-accounting-post">
            {{ t('tax.files.accountingPostValue', { post: postLabel(file.accounting_post) }) }}
          </p>
          <p v-if="file.properties.length" class="mt-1 text-xs text-gray-500">
            {{ t('tax.files.covers') }} {{ file.properties.map((p) => p.title + (p.code ? ` (${p.code})` : '')).join(', ') }}
          </p>
        </div>
        <span class="inline-flex rounded-full px-3 py-1 text-xs font-medium" :class="file.status === 'open' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-700'">
          {{ t(`tax.files.status.${file.status}`) }}
        </span>
      </div>

      <!-- Totals -->
      <dl class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.assessed') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-gray-900" data-testid="tax-file-assessed">{{ formatMoney(file.totals.assessed) }}</dd>
        </div>
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.paid') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-green-700">{{ formatMoney(file.totals.paid) }}</dd>
        </div>
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.carriedForward') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-gray-900">{{ formatMoney(file.totals.carried_forward) }}</dd>
        </div>
        <div v-if="file.totals.credits && file.totals.credits.amount > 0" class="rounded-lg bg-white p-4 shadow" data-testid="tax-file-credits">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.credits') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-green-700">{{ formatMoney(file.totals.credits) }}</dd>
          <p class="mt-1 text-xs text-gray-500">{{ t('tax.files.creditsHelp') }}</p>
        </div>
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.outstanding') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums" :class="file.totals.overdue_count > 0 ? 'text-red-700' : 'text-gray-900'" data-testid="tax-file-outstanding">
            {{ formatMoney(file.totals.outstanding) }}
          </dd>
        </div>
      </dl>

      <!-- Opening position: the estimate communicated, last year's tax, the agency's internal note (P0.4e) -->
      <div
        v-if="file.estimated_total != null || file.previous_year_total != null || file.internal_note"
        class="flex flex-wrap gap-x-6 gap-y-1 rounded-lg bg-white px-4 py-3 text-sm text-gray-700 shadow"
        data-testid="tax-file-opening"
      >
        <span v-if="file.estimated_total != null">
          {{ t('tax.files.estimated') }}
          <span class="font-medium tabular-nums">{{ formatMoney({ amount: file.estimated_total, currency: file.currency }) }}</span>
          <span v-if="current" class="text-xs text-gray-500"> · {{ t('tax.files.estimateGap', { amount: formatMoney({ amount: current.total.amount - file.estimated_total, currency: file.currency }) }) }}</span>
        </span>
        <span v-if="file.previous_year_total != null">
          {{ t('tax.files.previousYear') }}
          <span class="font-medium tabular-nums">{{ formatMoney({ amount: file.previous_year_total, currency: file.currency }) }}</span>
        </span>
        <span v-if="file.internal_note" class="w-full text-gray-600" data-testid="tax-file-internal-note">
          {{ t('tax.files.internalNote', { note: file.internal_note }) }}
        </span>
      </div>

      <!-- DGI notice -->
      <section class="rounded-lg bg-white shadow">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-6 py-4">
          <div>
            <h2 class="text-lg font-medium text-gray-900">{{ t('tax.files.noticeTitle') }}</h2>
            <p class="text-xs text-gray-500">{{ t('tax.files.noticeHelp') }}</p>
          </div>
          <button
            v-if="canManageTax && !current && file.status === 'open' && !showForm"
            type="button"
            class="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700"
            data-testid="tax-file-record-notice"
            @click="startForm"
          >
            {{ t('tax.files.recordNotice') }}
          </button>
        </div>

        <!-- Record form -->
        <form v-if="showForm" class="space-y-4 border-b border-gray-200 px-6 py-4" data-testid="tax-file-notice-form" @submit.prevent="submitNotice">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <DsField :label="t('tax.files.noticeNumber')" required>
              <DsInput v-model="form.notice_number" required data-testid="notice-number" />
            </DsField>
            <DsField :label="t('tax.files.issueDate')" required>
              <DsInput v-model="form.issue_date" type="date" required data-testid="notice-issue-date" />
            </DsField>
            <DsField :label="t('tax.files.articleNumber')" :hint="t('tax.files.articleNumberHelp')" :error="articleError">
              <DsInput v-model="form.article_number" inputmode="numeric" autocomplete="off" data-testid="notice-article-number" />
            </DsField>
          </div>

          <DsField :label="t('tax.files.accountingPost')" :hint="t('tax.files.accountingPostHelp')" class="max-w-xs">
            <DsInput v-model="form.accounting_post" :list="postsListId" autocomplete="off" data-testid="notice-accounting-post" />
          </DsField>

          <DsField v-if="termsOptions.length" :label="t('tax.files.instalmentTerms')" :hint="t('tax.files.instalmentTermsHelp')" class="max-w-md">
            <select id="notice-instalment-terms" v-model="form.instalment_terms" class="w-full rounded-md border-gray-300 text-sm" data-testid="notice-instalment-terms">
              <option v-for="o in termsOptions" :key="o.terms" :value="o.terms">{{ termsLabel(o) }}</option>
            </select>
          </DsField>

          <label class="flex items-start gap-2 text-sm text-gray-700">
            <input v-model="form.total_only" type="checkbox" class="mt-0.5 rounded border-gray-300" data-testid="notice-total-only" />
            <span>
              {{ t('tax.files.totalOnly') }}
              <span class="block text-xs text-gray-500">{{ t('tax.files.totalOnlyHelp') }}</span>
            </span>
          </label>

          <DsField v-if="form.total_only" :label="t('tax.files.noticeTotalAmount')" class="max-w-xs">
            <DsInput
              :model-value="form.total"
              type="number"
              min="0"
              step="1"
              inputmode="numeric"
              class="text-right tabular-nums"
              data-testid="notice-total-amount"
              @update:model-value="(v: string) => (form.total = v === '' ? null : Number(v))"
            />
          </DsField>
          <NoticeLinesEditor
            v-else
            v-model="draftLines"
            :nature-codes="file.nature_codes ?? []"
            :currency="file.currency"
            :component-label="componentLabel"
          />

          <DsField :label="t('tax.files.notes')">
            <textarea v-model="form.notes" rows="2" class="w-full rounded-lg border-line text-sm"></textarea>
          </DsField>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="text-sm text-gray-700">
              {{ t('tax.files.noticeTotal') }}
              <span class="font-semibold tabular-nums" data-testid="notice-total">{{ formatMoney(formTotal, file.currency) }}</span>
              <span v-if="!form.total_only && incomplete > 0" class="ml-2 text-xs text-amber-700" data-testid="notice-lines-incomplete">
                {{ t('tax.files.lines.incomplete', { count: incomplete }, incomplete) }}
              </span>
            </p>
            <div class="flex gap-2">
              <DsButton variant="secondary" @click="showForm = false">{{ t('common.cancel') }}</DsButton>
              <DsButton type="submit" :loading="saving" :disabled="!canSave" data-testid="notice-save">
                {{ saving ? t('tax.files.saving') : t('tax.files.saveNotice') }}
              </DsButton>
            </div>
          </div>
        </form>

        <p v-if="!current && !showForm" class="px-6 py-6 text-sm text-gray-500" data-testid="tax-file-no-notice">{{ t('tax.files.noNoticeYet') }}</p>

        <div v-if="current" class="space-y-3 px-6 py-4" data-testid="tax-file-notice">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="space-y-1 text-sm">
              <p class="font-medium text-gray-900">
                {{ t('tax.files.noticeNumberShort', { number: current.notice_number }) }}
                <span class="ml-2 text-gray-500">{{ formatCalendarDate(current.issue_date) }}</span>
              </p>
              <p v-if="current.article_number" class="text-gray-600" data-testid="notice-article">
                {{ t('tax.files.articleNumberShort', { number: current.article_number }) }}
              </p>
              <p class="text-gray-600" data-testid="notice-accounting-post-line">
                <template v-if="!editingPost">
                  {{ current.accounting_post ? t('tax.files.accountingPostValue', { post: postLabel(current.accounting_post) }) : t('tax.files.noAccountingPost') }}
                  <button v-if="canManageTax && file.status === 'open'" type="button" class="ml-2 text-sm font-medium text-blue-700 hover:underline" data-testid="notice-accounting-post-edit" @click="startPostEdit">{{ t('tax.files.changeAccountingPost') }}</button>
                </template>
                <span v-else class="inline-flex flex-wrap items-center gap-2">
                  <DsInput v-model="postDraft" size="sm" :list="postsListId" autocomplete="off" class="w-32" :aria-label="t('tax.files.accountingPost')" data-testid="notice-accounting-post-input" />
                  <DsButton size="sm" :loading="saving" data-testid="notice-accounting-post-save" @click="savePost">{{ t('common.save') }}</DsButton>
                  <DsButton size="sm" variant="secondary" @click="editingPost = false">{{ t('common.cancel') }}</DsButton>
                </span>
              </p>
              <p v-if="termsOptions.length" class="text-gray-600" data-testid="notice-instalment-terms-line">
                <template v-if="!editingTerms">
                  {{ t('tax.files.instalmentTermsValue', { terms: currentTermsLabel }) }}
                  <button v-if="canManageTax && file.status === 'open'" type="button" class="ml-2 text-sm font-medium text-blue-700 hover:underline" data-testid="notice-instalment-terms-edit" @click="startTermsEdit">{{ t('tax.files.changeInstalmentTerms') }}</button>
                </template>
                <span v-else class="inline-flex flex-wrap items-center gap-2">
                  <select id="notice-instalment-terms-edit" v-model="termsDraft" class="rounded-md border-gray-300 text-sm" :aria-label="t('tax.files.instalmentTerms')" data-testid="notice-instalment-terms-input">
                    <option v-for="o in termsOptions" :key="o.terms" :value="o.terms">{{ termsLabel(o) }}</option>
                  </select>
                  <DsButton size="sm" :loading="saving" data-testid="notice-instalment-terms-save" @click="saveTerms">{{ t('common.save') }}</DsButton>
                  <DsButton size="sm" variant="secondary" @click="editingTerms = false">{{ t('common.cancel') }}</DsButton>
                  <span class="block w-full text-xs text-gray-500">{{ t('tax.files.instalmentTermsChangeHelp') }}</span>
                </span>
              </p>
              <div class="flex flex-wrap gap-2">
                <DsBadge v-if="current.lines_status === 'to_complete'" tone="warning" data-testid="notice-lines-to-complete">
                  {{ t('tax.files.linesToComplete') }}
                </DsBadge>
                <DsBadge v-if="(current.unmapped_lines ?? 0) > 0" tone="warning" data-testid="notice-unmapped-badge">
                  {{ t('tax.files.lines.unmappedCount', { count: current.unmapped_lines ?? 0 }, current.unmapped_lines ?? 0) }}
                </DsBadge>
              </div>
              <p v-if="current.verification === 'imported_unverified'" class="text-xs text-amber-700">{{ t('tax.files.importedUnverified') }}</p>
            </div>
            <div class="flex items-center gap-4">
              <span class="text-lg font-semibold tabular-nums text-gray-900">{{ formatMoney(current.total) }}</span>
              <DsButton
                v-if="canManageTax && file.status === 'open' && current.lines_status === 'to_complete' && !completing"
                size="sm"
                data-testid="tax-file-complete-lines"
                @click="startComplete"
              >
                {{ t('tax.files.enterLines') }}
              </DsButton>
              <button
                v-if="canManageTax && file.status === 'open'"
                type="button"
                class="text-sm font-medium text-red-700 hover:text-red-900"
                data-testid="tax-file-cancel-notice"
                @click="cancelNotice"
              >
                {{ t('tax.files.cancelNotice') }}
              </button>
            </div>
          </div>

          <div v-if="current.lines.length" class="overflow-x-auto">
            <table class="min-w-full text-sm" data-testid="notice-lines">
              <thead>
                <tr class="text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                  <th class="py-2 pr-3">{{ t('tax.files.lines.code') }}</th>
                  <th class="py-2 pr-3">{{ t('tax.files.lines.nature') }}</th>
                  <th class="py-2 pr-3 text-right">{{ t('tax.files.lines.base') }}</th>
                  <th class="py-2 pr-3 text-right">{{ t('tax.files.lines.rate') }}</th>
                  <th class="py-2 text-right">{{ t('tax.files.lines.amount') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100">
                <tr v-for="(line, i) in current.lines" :key="i" :data-testid="`notice-line-${line.nature_code || line.component}`">
                  <td class="py-2 pr-3 tabular-nums text-gray-700">{{ line.nature_code || '' }}</td>
                  <td class="py-2 pr-3">
                    <span class="text-gray-900">{{ line.nature_label || componentLabel(line.component ?? '') }}</span>
                    <DsBadge v-if="line.unmapped" tone="warning" size="sm" class="ml-2" data-testid="notice-line-unmapped">{{ t('tax.files.lines.unmapped') }}</DsBadge>
                    <span v-else-if="line.nature_code && line.component" class="ml-2 text-xs text-gray-500">{{ componentLabel(line.component) }}</span>
                  </td>
                  <td class="py-2 pr-3 text-right tabular-nums">{{ line.base ? formatMoney(line.base) : '' }}</td>
                  <td class="py-2 pr-3 text-right tabular-nums">{{ line.rate_bps !== undefined ? formatRate(line.rate_bps) : '' }}</td>
                  <td class="py-2 text-right tabular-nums">{{ formatMoney(line.amount) }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Lines of a notice recorded by its total -->
          <form v-if="completing" class="space-y-3 rounded-lg border border-gray-200 p-4" data-testid="tax-file-complete-form" @submit.prevent="submitComplete">
            <p class="text-sm text-gray-700">{{ t('tax.files.completeHelp', { total: formatMoney(current.total) }) }}</p>
            <DsField v-if="!current.article_number" :label="t('tax.files.articleNumber')" :error="completeArticleError" class="max-w-sm">
              <DsInput v-model="completeArticle" inputmode="numeric" autocomplete="off" data-testid="complete-article-number" />
            </DsField>
            <NoticeLinesEditor
              v-model="completeLines"
              :nature-codes="file.nature_codes ?? []"
              :currency="file.currency"
              :component-label="componentLabel"
            />
            <div class="flex flex-wrap items-center justify-between gap-3">
              <p class="text-sm" :class="completeTotal === current.total.amount ? 'text-gray-700' : 'text-amber-700'" data-testid="complete-total">
                {{ t('tax.files.completeTotal', { entered: formatMoney(completeTotal, file.currency), total: formatMoney(current.total) }) }}
              </p>
              <div class="flex gap-2">
                <DsButton variant="secondary" @click="completing = false">{{ t('common.cancel') }}</DsButton>
                <DsButton type="submit" :loading="saving" :disabled="!canComplete" data-testid="complete-save">{{ t('tax.files.saveLines') }}</DsButton>
              </div>
            </div>
          </form>
        </div>

        <p v-if="file.totals.credits_held && file.totals.credits_held.amount > 0" class="border-t border-gray-200 px-6 py-3 text-sm text-amber-800" data-testid="tax-file-credits-held">
          {{ t('tax.files.creditsHeld', { amount: formatMoney(file.totals.credits_held) }) }}
        </p>
      </section>

      <!-- Instalments -->
      <section class="rounded-lg bg-white shadow">
        <div class="border-b border-gray-200 px-6 py-4">
          <h2 class="text-lg font-medium text-gray-900">{{ t('tax.files.instalmentsTitle') }}</h2>
          <p class="text-xs text-gray-500">{{ t('tax.files.instalmentsHelp') }}</p>
        </div>
        <div
          v-if="file.catch_up?.behind"
          class="mx-6 mt-4 rounded-md border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900"
          data-testid="tax-file-catch-up"
        >
          <p class="font-medium">
            <template v-if="file.catch_up.due_now > 0">{{ t('tax.catchUp.dueNow', { amount: minor(file.catch_up.due_now) }) }}</template>
            <template v-else-if="file.catch_up.next_date">{{ t('tax.catchUp.next', { amount: minor(file.catch_up.next_amount), date: formatCalendarDate(file.catch_up.next_date) }) }}</template>
          </p>
          <p class="mt-1">
            {{ t('tax.catchUp.owed', { amount: minor(file.catch_up.owed) }) }}
            <span v-if="file.catch_up.overdue > 0"> · {{ t('tax.catchUp.overdue', { amount: minor(file.catch_up.overdue) }) }}</span>
            <span v-if="file.catch_up.arrears_total > 0"> · {{ t('tax.catchUp.arrears', { amount: minor(file.catch_up.arrears_total) }) }}</span>
            <span v-if="file.catch_up.drafts > 0"> · {{ t('tax.catchUp.drafts', { amount: minor(file.catch_up.drafts) }) }}</span>
          </p>
          <p v-if="file.catch_up.arrears_covered > 0" class="mt-1 text-xs">{{ t('tax.catchUp.covered', { amount: minor(file.catch_up.arrears_covered) }) }}</p>
          <p class="mt-1 text-xs text-amber-800">{{ t('tax.catchUp.help') }}</p>
        </div>
        <p v-if="file.obligations.length === 0" class="px-6 py-6 text-sm text-gray-500">{{ t('tax.files.noInstalments') }}</p>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200" data-testid="tax-file-instalments">
            <thead>
              <tr class="text-xs font-medium uppercase tracking-wider text-gray-500">
                <th class="px-4 py-3 text-left">{{ t('tax.files.instalment') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.files.dueDate') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.amount') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.paid') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.files.statusLabel') }}</th>
                <th v-if="file.catch_up?.behind" class="px-4 py-3 text-right">{{ t('tax.catchUp.column') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
              <tr v-for="i in file.obligations" :key="i.id" :class="{ 'text-gray-400': i.status === 'cancelled' }" :data-status="i.status" data-testid="tax-file-instalment">
                <td class="px-4 py-3 text-sm">{{ i.kind === 'penalty' ? t('tax.files.penaltyLabel') : t('tax.files.instalmentNumber', { number: i.number }) }}</td>
                <td class="px-4 py-3 text-sm">{{ formatCalendarDate(i.due_date) }}</td>
                <td class="px-4 py-3 text-right text-sm tabular-nums">{{ formatMoney(i.amount) }}</td>
                <td class="px-4 py-3 text-right text-sm tabular-nums">{{ formatMoney(i.paid) }}</td>
                <td class="px-4 py-3 text-sm">
                  <span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium" :class="toneClass(instalmentTone(i.status))">
                    {{ t(`tax.files.instalmentStatus.${i.status}`) }}
                  </span>
                  <span
                    v-if="(i.allocated?.amount ?? 0) > 0 && i.status !== 'paid'"
                    class="ml-1 inline-flex rounded-full bg-sky-100 px-2 py-0.5 text-xs font-medium text-sky-800"
                    data-testid="tax-file-instalment-in-payment"
                  >{{ t('tax.files.inPayment') }}</span>
                </td>
                <td v-if="file.catch_up?.behind" class="px-4 py-3 text-right text-sm font-medium tabular-nums text-amber-800" :data-testid="`tax-file-catch-up-${i.id}`">
                  {{ catchUpOn(i) !== null ? minor(catchUpOn(i) ?? 0) : '' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <TaxFilePayments :file="file" :can-manage="canManageTax" :posts="posts" @changed="load" />
      <TaxFileFollowUp :file="file" :can-manage="canManageTax" @changed="load" />
      <TaxFileDeclarations :dossier-id="file.id" :fiscal-year="file.fiscal_year" :open="file.status === 'open'" />
      <datalist :id="postsListId"><option v-for="p in posts" :key="p.code" :value="p.code">{{ p.name }}</option></datalist>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import propertyTaxApi, { type TaxAuthorityPost } from '@/services/propertyTaxApi'
import { setNoticeAccountingPost, setNoticeInstalmentTerms } from '@/services/taxStatementApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { DsBadge, DsButton, DsField, DsInput } from '@/shared/components/ds'
import NoticeLinesEditor from '../components/NoticeLinesEditor.vue'
import TaxFilePayments from '../components/TaxFilePayments.vue'
import TaxFileFollowUp from '../components/TaxFileFollowUp.vue'
import TaxFileDeclarations from '../components/TaxFileDeclarations.vue'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import {
  activeNotice,
  distinctTermsOptions,
  emptyNoticeLine,
  incompleteLines,
  instalmentTone,
  noticeLines,
  noticeTotal,
  normalizeArticleNumber,
  rateFromBps,
  termsOptionFor,
  type InstalmentTermsOption,
  type NoticeLineDraft,
  type TaxFileDetail
} from '../utils/taxFiles'
import { taxFileErrorKey } from '../utils/taxFileErrors'
import { statementErrorMessage } from '../utils/taxStatementErrors'
import { packLabel } from '../utils/fiscal'

const { t, te, locale } = useI18n()
const route = useRoute()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const file = ref<TaxFileDetail | null>(null)

// The catch-up (P0.4g): amounts in minor units; shown on the first instalment of each coming due date.
const minor = (v: number) => {
  const c = file.value?.catch_up?.currency || 'XOF'
  return formatMoney(fromMinorUnits(v, c), c)
}
const catchUpByDate = computed(() => {
  const out = new Map<string, { id: string; amount: number }>()
  const cu = file.value?.catch_up
  if (!cu?.behind) return out
  const byDate = new Map(cu.coming.map((c) => [c.date.slice(0, 10), c.catch_up]))
  for (const i of file.value?.obligations ?? []) {
    const d = i.due_date.slice(0, 10)
    if (byDate.has(d) && !out.has(d) && i.status !== 'cancelled') out.set(d, { id: i.id, amount: byDate.get(d) ?? 0 })
  }
  return out
})
function catchUpOn(i: { id: string; due_date: string }): number | null {
  const c = catchUpByDate.value.get(i.due_date.slice(0, 10))
  return c && c.id === i.id ? c.amount : null
}
const loading = ref(false)
const loadError = ref(false)
const showForm = ref(false)
const saving = ref(false)

const form = reactive({ notice_number: '', issue_date: '', article_number: '', accounting_post: '', instalment_terms: '', notes: '', total_only: false, total: null as number | null })
// The instalment terms printed on the notice (P0.2e): the year's distinct schedules, the taxpayer's category's first.
const termsOptions = computed(() => distinctTermsOptions(file.value?.instalment_terms_options ?? [], current.value?.instalment_terms || file.value?.default_instalment_terms || ''))
const editingTerms = ref(false)
const termsDraft = ref('')
function termsLabel(o: InstalmentTermsOption): string {
  const dates = o.dates.map((d) => formatCalendarDate(d)).join(', ')
  return t('tax.files.instalmentTermsOption', { count: o.dates.length, dates }, o.dates.length)
}
const currentTermsLabel = computed(() => {
  const all = file.value?.instalment_terms_options ?? []
  const own = current.value?.instalment_terms
  const o = termsOptionFor(all, own || file.value?.default_instalment_terms || '')
  if (!o) return t('tax.files.instalmentTermsUnknown')
  return own ? termsLabel(o) : t('tax.files.instalmentTermsFromCategory', { terms: termsLabel(o) })
})
function startTermsEdit() {
  termsDraft.value = current.value?.instalment_terms || file.value?.default_instalment_terms || termsOptions.value[0]?.terms || ''
  editingTerms.value = true
}
async function saveTerms() {
  if (!current.value || !termsDraft.value) return
  saving.value = true
  try {
    await setNoticeInstalmentTerms(current.value.id, termsDraft.value)
    editingTerms.value = false
    toast.success(t('tax.files.instalmentTermsSaved'))
    await load()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  } finally {
    saving.value = false
  }
}
const posts = ref<TaxAuthorityPost[]>([])
const postsListId = 'tax-file-posts'
const editingPost = ref(false)
const postDraft = ref('')

/** A post as the agency knows it: its number, with the name the country pack gives it when it has one. */
function postLabel(code: string): string {
  const found = posts.value.find((p) => p.code === code)
  return found?.name ? `${code} – ${found.name}` : code
}
function startPostEdit() {
  postDraft.value = current.value?.accounting_post ?? ''
  editingPost.value = true
}
async function savePost() {
  if (!current.value) return
  saving.value = true
  try {
    await setNoticeAccountingPost(current.value.id, postDraft.value.trim())
    editingPost.value = false
    toast.success(t('tax.files.accountingPostSaved'))
    await load()
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
  } finally {
    saving.value = false
  }
}
// The notice's lines as printed (nature code, nature, base, rate, amount).
const draftLines = ref<NoticeLineDraft[]>([emptyNoticeLine()])
const incomplete = computed(() => incompleteLines(draftLines.value))
const formTotal = computed(() => (form.total_only ? (form.total && form.total > 0 ? form.total : 0) : noticeTotal(draftLines.value)))
const articleError = computed(() => (normalizeArticleNumber(form.article_number) === null ? t('tax.files.errors.tax_assessment_invalid_article_number') : ''))
const canSave = computed(
  () =>
    !saving.value &&
    formTotal.value > 0 &&
    !!form.notice_number.trim() &&
    !!form.issue_date &&
    !articleError.value &&
    (form.total_only || incomplete.value === 0)
)

// Entering the lines of a notice recorded by its total.
const completing = ref(false)
const completeLines = ref<NoticeLineDraft[]>([emptyNoticeLine()])
const completeArticle = ref('')
const completeTotal = computed(() => noticeTotal(completeLines.value))
const completeArticleError = computed(() =>
  normalizeArticleNumber(completeArticle.value) === null ? t('tax.files.errors.tax_assessment_invalid_article_number') : ''
)
const canComplete = computed(
  () =>
    !saving.value &&
    !!current.value &&
    completeTotal.value === current.value.total.amount &&
    incompleteLines(completeLines.value) === 0 &&
    !completeArticleError.value
)

/** A rate in basis points as printed (100 = 1 %), in the page's number format. */
function formatRate(bps: number): string {
  return `${new Intl.NumberFormat(locale.value, { maximumFractionDigits: 4 }).format(rateFromBps(bps) ?? 0)} %`
}

/** A tax's label: the country pack's, else a translated one (penalties), else its code. */
function componentLabel(code: string): string {
  // The pack names each tax per language; penalties are named by the screens.
  const c = file.value?.components.find((x) => x.code === code)
  const fromPack = packLabel(c?.labels, locale.value, c?.label ?? '')
  if (fromPack) return fromPack
  return te(`tax.files.amounts.${code}`) ? t(`tax.files.amounts.${code}`) : code.toUpperCase()
}
const current = computed(() => activeNotice(file.value?.notices))

function toneClass(tone: string): string {
  return {
    green: 'bg-green-100 text-green-800',
    amber: 'bg-amber-100 text-amber-800',
    red: 'bg-red-100 text-red-700',
    gray: 'bg-gray-100 text-gray-500',
    blue: 'bg-blue-50 text-blue-700',
    violet: 'bg-violet-100 text-violet-800'
  }[tone] ?? 'bg-gray-100 text-gray-700'
}

async function load() {
  loading.value = true
  loadError.value = false
  try {
    file.value = await propertyTaxApi.getTaxFile(String(route.params.id))
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

function startForm() {
  Object.assign(form, {
    notice_number: '', issue_date: '', article_number: '', accounting_post: file.value?.accounting_post ?? '',
    instalment_terms: file.value?.default_instalment_terms || termsOptions.value[0]?.terms || '', notes: '', total_only: false, total: null
  })
  draftLines.value = [emptyNoticeLine()]
  showForm.value = true
}

function startComplete() {
  completeLines.value = [emptyNoticeLine()]
  completeArticle.value = ''
  completing.value = true
}

async function submitComplete() {
  if (!current.value) return
  saving.value = true
  try {
    await propertyTaxApi.completeNoticeLines(current.value.id, {
      lines: noticeLines(completeLines.value),
      article_number: normalizeArticleNumber(completeArticle.value) || undefined
    })
    completing.value = false
    toast.success(t('tax.files.linesSaved'))
    await load()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  } finally {
    saving.value = false
  }
}

async function submitNotice() {
  if (!file.value) return
  saving.value = true
  try {
    const res = await propertyTaxApi.recordNotice({
      dossier_id: file.value.id,
      notice_number: form.notice_number.trim(),
      issue_date: `${form.issue_date}T00:00:00Z`,
      article_number: normalizeArticleNumber(form.article_number) || undefined,
      accounting_post: form.accounting_post.trim() || undefined,
      instalment_terms: form.instalment_terms || undefined,
      lines: form.total_only ? [] : noticeLines(draftLines.value),
      total_only: form.total_only || undefined,
      total: form.total_only ? (form.total ?? 0) : undefined,
      notes: form.notes.trim() || undefined
    })
    showForm.value = false
    if (res.warnings.includes('tax.obligations.taxpayer_type_required')) {
      toast.warning(t('tax.files.errors.tax_obligations_taxpayer_type_required'))
    } else {
      toast.success(t('tax.files.noticeSaved', { count: res.obligations.length }))
    }
    await load()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  } finally {
    saving.value = false
  }
}

async function cancelNotice() {
  if (!current.value) return
  const ok = await confirmDialog({
    title: t('tax.files.cancelNoticeTitle'),
    message: t('tax.files.cancelNoticeConfirm'),
    confirmLabel: t('tax.files.cancelNotice'),
    tone: 'danger'
  })
  if (!ok) return
  try {
    const res = await propertyTaxApi.cancelNotice(current.value.id)
    toast.success(t('tax.files.noticeCancelled', { count: res.cancelled_instalments }))
    await load()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  }
}

onMounted(() => {
  void load()
  void propertyTaxApi.getTaxAuthority().then((a) => (posts.value = a.accounting_posts ?? [])).catch(() => undefined)
})
</script>
