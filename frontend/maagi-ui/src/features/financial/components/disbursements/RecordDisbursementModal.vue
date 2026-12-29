<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="new-disbursement-title"
      data-testid="record-disbursement-modal"
      @click.self="closeModal"
      @keydown.esc="closeModal"
    >
      <div class="flex max-h-full w-full max-w-2xl flex-col rounded-lg bg-white shadow-xl">
        <!-- Header + steps -->
        <div class="flex items-start justify-between px-6 pt-5">
          <h2 id="new-disbursement-title" class="text-base font-semibold text-gray-900">{{ t('disbursement.modal.title') }}</h2>
          <button type="button" class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600" :aria-label="t('disbursement.modal.cancel')" data-testid="disbursement-close" @click="closeModal">
            <XMarkIcon class="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
        <ol class="flex flex-wrap items-center gap-x-2 gap-y-1 border-b border-gray-100 px-6 pb-3 pt-2" data-testid="disbursement-steps">
          <li v-for="(key, i) in STEP_KEYS" :key="key" class="flex items-center gap-2 text-sm" :aria-current="currentStep === i + 1 ? 'step' : undefined">
            <span v-if="i > 0" class="h-px w-4 bg-gray-200" aria-hidden="true" />
            <span
              class="inline-flex h-5 w-5 items-center justify-center rounded-full border text-xs font-semibold"
              :class="currentStep === i + 1 ? 'border-primary-600 bg-primary-600 text-white' : currentStep > i + 1 ? 'border-primary-200 bg-primary-50 text-primary-700' : 'border-gray-200 text-gray-500'"
            >
              <CheckIcon v-if="currentStep > i + 1" class="h-3 w-3" aria-hidden="true" />
              <template v-else>{{ i + 1 }}</template>
            </span>
            <span :class="currentStep === i + 1 ? 'font-medium text-gray-900' : 'text-gray-500'">{{ t(`disbursement.dialog.steps.${key}`) }}</span>
          </li>
        </ol>

        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4" style="min-height: 22rem">
          <!-- ── Step 1: who ─────────────────────────────────────────────── -->
          <template v-if="currentStep === 1">
            <div>
              <p id="payee-type-label" class="mb-1.5 text-sm font-medium text-gray-700">{{ t('disbursement.dialog.payTo') }}</p>
              <div class="flex flex-wrap gap-0.5 rounded-lg border border-gray-200 bg-gray-50 p-0.5" role="group" aria-labelledby="payee-type-label">
                <button
                  v-for="type in PAYEE_TYPES"
                  :key="type.value"
                  type="button"
                  class="flex flex-1 items-center justify-center gap-1.5 whitespace-nowrap rounded-md px-2.5 py-1.5 text-sm font-medium"
                  :class="form.payeeType === type.value ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-500 hover:text-gray-700'"
                  :aria-pressed="form.payeeType === type.value"
                  :data-testid="`payee-type-${type.value}`"
                  @click="selectPayeeType(type.value)"
                >
                  <component :is="type.icon" class="h-4 w-4" aria-hidden="true" />
                  {{ t(`disbursement.payeeType.${type.value}`) }}
                </button>
              </div>
              <p class="mt-2 text-xs text-gray-500" data-testid="payee-type-hint">{{ t(`disbursement.dialog.hint.${form.payeeType}`) }}</p>
            </div>

            <!-- Tax authority: a payment to it pays owners' instalments, chosen in Pay tax. -->
            <div v-if="form.payeeType === 'tax_authority'" class="rounded-md border border-primary-200 bg-primary-50 p-3" data-testid="tax-authority-use-pay-tax">
              <p class="text-sm text-gray-800">{{ t('paymentCenter.payTax.useDialogNotice') }}</p>
              <button type="button" class="mt-2 rounded-md bg-primary-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-700" data-testid="open-pay-tax" @click="openPayTax">
                {{ t('paymentCenter.payTax.action') }}
              </button>
            </div>

            <!-- Tax authority without posts / other: a name, no record to pick. -->
            <div v-else-if="form.payeeType === 'other'">
              <label for="payee-free-name" class="mb-1 block text-sm font-medium text-gray-700">{{ t('disbursement.modal.otherPayeeName') }}</label>
              <input id="payee-free-name" ref="freeNameInput" v-model="form.freeTextPayeeName" type="text" maxlength="200" class="input" data-testid="payee-free-name">
            </div>

            <template v-else>
              <div class="relative">
                <MagnifyingGlassIcon class="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-gray-400" aria-hidden="true" />
                <input
                  id="payee-search"
                  ref="payeeSearchInput"
                  v-model="payeeSearchQuery"
                  type="search"
                  class="input pl-8"
                  :placeholder="t('disbursement.dialog.searchPlaceholder')"
                  :aria-label="t('disbursement.modal.payeeSearch')"
                  data-testid="payee-search"
                >
              </div>
              <p v-if="payeesLoading" class="py-6 text-center text-sm text-gray-500">{{ t('disbursement.dialog.loading') }}</p>
              <p v-else-if="payeesError" class="py-6 text-center text-sm text-red-600" role="alert">{{ t('disbursement.dialog.loadFailed') }}</p>
              <p v-else-if="filteredPayees.length === 0" class="py-6 text-center text-sm text-gray-500" data-testid="payee-empty">
                {{ payeeSearchQuery ? t('disbursement.modal.noPayeeResults') : t(`disbursement.dialog.empty.${form.payeeType}`) }}
                <RouterLink v-if="!payeeSearchQuery && form.payeeType === 'vendor'" :to="{ name: 'vendors-list' }" class="ml-1 font-semibold text-primary-700 underline" data-testid="payee-empty-add-vendor" @click="closeModal">{{ t('disbursement.dialog.addVendor') }}</RouterLink>
              </p>
              <ul v-else class="max-h-80 divide-y divide-gray-100 overflow-y-auto rounded-md border border-gray-200" role="listbox" :aria-label="t('disbursement.modal.payeeSearch')" data-testid="payee-search-results">
                <li v-for="p in filteredPayees" :key="p.id" class="flex items-center">
                  <button
                    type="button"
                    role="option"
                    class="flex min-w-0 flex-1 items-center gap-3 px-3 py-2.5 text-left"
                    :class="[form.payeeId === p.id ? 'bg-primary-50' : 'hover:bg-gray-50', p.disabled ? 'cursor-not-allowed opacity-60' : '']"
                    :aria-selected="form.payeeId === p.id"
                    :aria-disabled="p.disabled || undefined"
                    :data-testid="`payee-option-${p.id}`"
                    @click="selectPayee(p)"
                  >
                    <span class="h-4 w-4 flex-none rounded-full border" :class="form.payeeId === p.id ? 'border-[5px] border-primary-600' : 'border-gray-300'" aria-hidden="true" />
                    <span class="min-w-0 flex-1">
                      <span class="block truncate text-sm font-medium text-gray-900">{{ p.displayName ?? p.name }}</span>
                      <span v-if="p.sub" class="block text-xs text-gray-500">{{ p.sub }}</span>
                    </span>
                    <span v-if="p.amount !== null" class="text-right text-sm font-medium tabular-nums" :class="p.disabled ? 'text-red-700' : 'text-gray-900'">
                      {{ money(Math.abs(p.amount), p.currency) }}
                      <span class="block text-xs font-normal text-gray-500">{{ p.amountLabel }}</span>
                    </span>
                  </button>
                  <RouterLink v-if="p.action" :to="p.action.to" class="flex-none px-3 py-2.5 text-sm font-semibold text-primary-700 hover:underline" :data-testid="`payee-action-${p.id}`" @click="closeModal">{{ p.action.label }}</RouterLink>
                </li>
              </ul>
            </template>
          </template>

          <!-- ── Step 2: how much, and where to ──────────────────────────── -->
          <template v-else-if="currentStep === 2">
            <!-- Owner: the Funds tab's figures. -->
            <div v-if="form.payeeType === 'owner' && ownerFunds" class="grid grid-cols-2 overflow-hidden rounded-md border border-gray-200 sm:grid-cols-4" data-testid="disbursement-owner-funds">
              <div v-for="(f, i) in ownerFacts" :key="f.key" class="border-gray-200 px-3 py-2" :class="[f.key === 'available' ? 'bg-primary-50' : '', i > 0 ? 'border-l' : '']">
                <p class="text-[11px] font-semibold uppercase tracking-wide text-gray-500">{{ t(`disbursement.dialog.facts.${f.key}`) }}</p>
                <p class="text-sm font-semibold tabular-nums" :class="f.key === 'available' ? 'text-primary-700' : 'text-gray-900'">{{ money(f.value) }}</p>
              </div>
            </div>
            <p v-if="ownerOwes" class="rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="disbursement-owner-owes">
              {{ t('paymentCenter.ownerFundsCheck.owes', { amount: money(-((ownerFunds?.balance ?? 0) + (ownerFunds?.deferred ?? 0))) }) }}
            </p>

            <!-- Vendor: the bills being paid. -->
            <fieldset v-if="form.payeeType === 'vendor'">
              <legend class="mb-1.5 text-sm font-medium text-gray-700">{{ t('disbursement.dialog.billsToPay') }}</legend>
              <ul class="divide-y divide-gray-100 overflow-hidden rounded-md border border-gray-200" data-testid="disbursement-bills">
                <li v-for="bill in vendorBills" :key="bill.id">
                  <label class="flex cursor-pointer items-center gap-3 px-3 py-2.5" :class="selectedBills.has(bill.id) ? 'bg-primary-50' : 'hover:bg-gray-50'">
                    <input :id="`bill-${bill.id}`" type="checkbox" class="rounded border-gray-300 text-primary-600" :checked="selectedBills.has(bill.id)" :data-testid="`bill-option-${bill.id}`" @change="toggleBill(bill.id)">
                    <span class="min-w-0 flex-1">
                      <span class="block truncate text-sm font-medium text-gray-900">{{ bill.reference || bill.description }}</span>
                      <span class="block truncate text-xs text-gray-500">{{ billLine(bill) }}</span>
                    </span>
                    <span class="text-right text-sm font-medium tabular-nums text-gray-900">
                      {{ money(bill.total_amount.amount, bill.total_amount.currency) }}
                      <span v-if="bill.due_date" class="block text-xs font-normal" :class="isOverdue(bill.due_date) ? 'text-red-600' : 'text-gray-500'">
                        {{ isOverdue(bill.due_date) ? t('disbursement.dialog.overdue') : t('disbursement.dialog.due', { date: formatCalendarDate(bill.due_date) }) }}
                      </span>
                    </span>
                  </label>
                </li>
              </ul>
              <p class="mt-2 flex justify-between text-xs text-gray-500">
                <span>{{ t('disbursement.dialog.billsSelected', { n: selectedBills.size, total: vendorBills.length }) }}</span>
                <span class="font-semibold tabular-nums text-gray-900" data-testid="disbursement-bills-total">{{ t('disbursement.dialog.total', { amount: money(billsTotal) }) }}</span>
              </p>
            </fieldset>

            <!-- Everyone else: an amount. -->
            <div v-else>
              <label for="disbursement-amount" class="mb-1 block text-sm font-medium text-gray-700">{{ t('disbursement.modal.amount') }}</label>
              <div class="flex overflow-hidden rounded-md border border-gray-300 focus-within:border-primary-500 focus-within:ring-1 focus-within:ring-primary-500">
                <input
                  id="disbursement-amount"
                  v-model.number="amountMajor"
                  type="number"
                  min="0"
                  step="any"
                  class="min-w-0 flex-1 border-0 px-3 py-2 text-base font-semibold tabular-nums focus:ring-0"
                  data-testid="disbursement-amount"
                  :disabled="ownerOwes"
                >
                <span class="flex items-center border-l border-gray-200 bg-gray-50 px-3 text-sm text-gray-500">{{ currency }}</span>
              </div>
              <div v-if="form.payeeType === 'owner' && ownerAvailable > 0 && !ownerOwes" class="mt-2 flex gap-2">
                <button type="button" class="rounded-full border border-gray-200 px-2.5 py-0.5 text-xs hover:border-primary-300" data-testid="fill-available" @click="setAmount(ownerAvailable)">
                  {{ t('disbursement.dialog.allAvailable', { amount: money(ownerAvailable) }) }}
                </button>
              </div>
              <p v-if="fundingNote" class="mt-2 text-xs text-gray-500" data-testid="disbursement-funding-note">{{ fundingNote }}</p>

              <!-- Owner: more than available needs a choice. -->
              <fieldset v-if="shortfall > 0 && !ownerOwes" class="mt-3 rounded-md border border-amber-200 bg-amber-50 p-3" data-testid="disbursement-shortfall">
                <legend class="sr-only">{{ t('paymentCenter.ownerFundsCheck.shortfallLegend') }}</legend>
                <p class="text-sm font-medium text-amber-900">{{ t('paymentCenter.ownerFundsCheck.shortfall', { amount: money(shortfall) }) }}</p>
                <div class="mt-2 space-y-2 text-sm text-gray-800">
                  <label class="flex items-start gap-2">
                    <input id="shortfall-available" v-model="shortfallChoice" type="radio" value="available" class="mt-0.5" data-testid="shortfall-available" :disabled="ownerAvailable <= 0" @change="setAmount(ownerAvailable)">
                    {{ t('paymentCenter.ownerFundsCheck.payAvailable', { amount: money(ownerAvailable) }) }}
                  </label>
                  <label class="flex items-start gap-2">
                    <input id="shortfall-advance" v-model="shortfallChoice" type="radio" value="advance" class="mt-0.5" data-testid="shortfall-advance" :disabled="!advanceFits">
                    <span>
                      {{ t('paymentCenter.ownerFundsCheck.addAdvance', { amount: money(shortfall) }) }}
                      <span class="block text-xs text-gray-600" data-testid="shortfall-agency">
                        {{ agencyAvailable === null ? '' : t('paymentCenter.ownerFundsCheck.agencyFunds', { amount: money(agencyAvailable) }) }}
                        <template v-if="!advanceFits && agencyAvailable !== null"> — {{ t('paymentCenter.ownerFundsCheck.agencyShort') }}</template>
                      </span>
                    </span>
                  </label>
                </div>
              </fieldset>
            </div>

            <!-- Other: why. -->
            <div v-if="form.payeeType === 'other'">
              <label for="disbursement-reason" class="mb-1 block text-sm font-medium text-gray-700">{{ t('disbursement.dialog.reason') }}</label>
              <textarea id="disbursement-reason" v-model="form.notes" rows="2" maxlength="500" class="input" :placeholder="t('disbursement.dialog.reasonPlaceholder')" data-testid="disbursement-reason" />
            </div>

            <!-- Where the money goes. -->
            <div v-if="!ownerOwes">
              <p id="pay-into-label" class="mb-1.5 text-sm font-medium text-gray-700">{{ t('disbursement.dialog.payInto') }}</p>
              <div v-if="form.payeeType === 'vendor' && accounts.length === 0 && !accountsLoading" class="mb-2 flex gap-2 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900" data-testid="vendor-no-account">
                <ExclamationTriangleIcon class="h-5 w-5 flex-none" aria-hidden="true" />
                <p>
                  {{ t('disbursement.dialog.vendorNoAccount', { name: form.payeeName }) }}
                  <RouterLink :to="{ name: 'vendors-detail', params: { id: form.payeeId }, query: { tab: 'payment-accounts' } }" class="font-semibold underline" @click="closeModal">{{ t('disbursement.dialog.addOnVendorPage') }}</RouterLink>
                </p>
              </div>
              <ul class="divide-y divide-gray-100 overflow-hidden rounded-md border border-gray-200" role="radiogroup" aria-labelledby="pay-into-label" data-testid="disbursement-accounts">
                <li v-for="acc in accounts" :key="acc.id">
                  <button
                    type="button"
                    role="radio"
                    class="flex w-full items-center gap-3 px-3 py-2.5 text-left"
                    :class="form.destinationId === acc.id ? 'bg-primary-50' : 'hover:bg-gray-50'"
                    :aria-checked="form.destinationId === acc.id"
                    :data-testid="`destination-option-${acc.id}`"
                    @click="selectAccount(acc)"
                  >
                    <span class="h-4 w-4 flex-none rounded-full border" :class="form.destinationId === acc.id ? 'border-[5px] border-primary-600' : 'border-gray-300'" aria-hidden="true" />
                    <component :is="acc.destinationKind === 'mobile_money' ? DevicePhoneMobileIcon : BuildingLibraryIcon" class="h-4 w-4 flex-none text-gray-500" aria-hidden="true" />
                    <span class="min-w-0 flex-1">
                      <span class="block truncate text-sm font-medium text-gray-900">{{ acc.displayLabel }}</span>
                      <span class="block text-xs text-gray-500">{{ t(`disbursement.destinationKind.${acc.destinationKind}`) }}<template v-if="numberTail(acc)"> · <span class="tabular-nums">{{ numberTail(acc) }}</span></template></span>
                    </span>
                    <span v-if="acc.isPrimary" class="rounded-full border border-gray-200 px-2 text-xs text-gray-600">{{ t('disbursement.destinations.primary') }}</span>
                    <span v-if="acc.isVerified" class="rounded-full bg-green-50 px-2 text-xs text-green-700">{{ t('disbursement.destinations.verified') }}</span>
                  </button>
                  <div v-if="numberChangedRecently(acc.numberChangedAt)" class="px-10 pb-2.5">
                    <AccountNumberChangedChip :account-id="acc.id" :number-changed-at="acc.numberChangedAt" :title="acc.displayLabel" />
                  </div>
                </li>
                <li>
                  <button
                    type="button"
                    role="radio"
                    class="flex w-full items-center gap-3 px-3 py-2.5 text-left"
                    :class="form.destinationId === null ? 'bg-primary-50' : 'hover:bg-gray-50'"
                    :aria-checked="form.destinationId === null"
                    data-testid="destination-option-none"
                    @click="selectNoAccount"
                  >
                    <span class="h-4 w-4 flex-none rounded-full border" :class="form.destinationId === null ? 'border-[5px] border-primary-600' : 'border-gray-300'" aria-hidden="true" />
                    <BanknotesIcon class="h-4 w-4 flex-none text-gray-500" aria-hidden="true" />
                    <span class="text-sm font-medium text-gray-900">{{ t('disbursement.dialog.noAccount') }}</span>
                  </button>
                  <div v-if="form.destinationId === null" class="flex gap-2 px-10 pb-3" role="group" :aria-label="t('disbursement.modal.reviewMethod')">
                    <button
                      v-for="m in DIRECT_METHODS"
                      :key="m"
                      type="button"
                      class="rounded-full border px-2.5 py-0.5 text-xs"
                      :class="form.method === m ? 'border-primary-500 bg-primary-50 text-primary-700' : 'border-gray-200 text-gray-700'"
                      :aria-pressed="form.method === m"
                      :data-testid="`method-${m}`"
                      @click="form.method = m"
                    >{{ t(`disbursement.method.${m}`) }}</button>
                  </div>
                </li>
              </ul>

              <button v-if="!showNewDestForm" type="button" class="mt-2 text-sm font-medium text-primary-700 hover:underline" data-testid="add-destination-toggle" @click="showNewDestForm = true">
                {{ t('disbursement.destinations.addNew') }}
              </button>
              <div v-else class="mt-3 rounded-md border border-gray-200 p-3">
                <DestinationKindForm v-model="newDestForm" :default-payee-name="payeeDisplayName" v-model:valid="newDestValid" data-testid="new-destination-form" />
                <p v-if="newDestError" class="mt-3 text-sm text-red-600" role="alert" data-testid="new-destination-error">{{ newDestErrorMessage }}</p>
                <div class="mt-3 flex justify-end gap-2">
                  <button type="button" class="btn-secondary px-3 py-1.5 text-sm" @click="showNewDestForm = false">{{ t('disbursement.modal.cancel') }}</button>
                  <button type="button" class="btn-primary px-3 py-1.5 text-sm" :disabled="isCreatingDestination || !newDestValid" data-testid="create-destination-btn" @click="createNewDestination">
                    {{ t('disbursement.destinations.add') }}
                  </button>
                </div>
              </div>
            </div>
          </template>

          <!-- ── Step 3: review ──────────────────────────────────────────── -->
          <template v-else>
            <dl class="grid grid-cols-1 gap-x-4 gap-y-2 text-sm sm:grid-cols-[9rem_1fr]" data-testid="disbursement-review">
              <dt class="text-gray-500">{{ t('disbursement.dialog.review.payTo') }}</dt>
              <dd class="font-medium text-gray-900">
                {{ payeeDisplayName }}
                <span class="ml-1 rounded-full border border-gray-200 px-2 text-xs font-normal text-gray-600">{{ t(`disbursement.payeeType.${form.payeeType}`) }}</span>
              </dd>
              <dt class="text-gray-500">{{ t('disbursement.dialog.review.for') }}</dt>
              <dd class="font-medium text-gray-900" data-testid="review-for">{{ reviewFor }}</dd>
              <dt class="text-gray-500">{{ t('disbursement.modal.reviewAmount') }}</dt>
              <dd class="text-lg font-semibold tabular-nums text-gray-900" data-testid="review-amount">{{ money(amount) }}</dd>
              <template v-if="withAdvance">
                <dt class="text-gray-500">{{ t('disbursement.dialog.review.advance') }}</dt>
                <dd class="font-medium tabular-nums text-gray-900">{{ money(shortfall) }}</dd>
              </template>
              <dt class="text-gray-500">{{ t('disbursement.dialog.review.into') }}</dt>
              <dd class="font-medium text-gray-900" data-testid="review-destination">
                {{ selectedAccountLabel }}
                <AccountNumberChangedChip
                  v-if="selectedAccount"
                  class="mt-1"
                  :account-id="selectedAccount.id"
                  :number-changed-at="selectedAccount.numberChangedAt"
                  :title="selectedAccount.displayLabel"
                />
              </dd>
              <dt class="text-gray-500">{{ t('disbursement.dialog.review.charged') }}</dt>
              <dd class="font-medium text-gray-900">{{ t(`disbursement.dialog.charged.${form.payeeType}`) }}</dd>
            </dl>
            <div>
              <p class="mb-1.5 text-sm font-medium text-gray-700">{{ t('disbursement.dialog.next') }}</p>
              <ol class="flex flex-wrap items-center gap-y-1 text-xs text-gray-500">
                <li v-for="(s, i) in nextSteps" :key="s" class="flex items-center">
                  <span v-if="i > 0" class="h-px w-3 bg-gray-200" aria-hidden="true" />
                  <span class="rounded-full border px-2.5 py-0.5" :class="i === 0 ? 'border-primary-200 bg-primary-50 font-medium text-primary-700' : 'border-gray-200'">{{ t(`disbursement.dialog.flow.${s}`) }}</span>
                </li>
              </ol>
              <p class="mt-2 text-xs text-gray-500" data-testid="review-after">{{ t(`disbursement.dialog.after.${afterKey}`) }}</p>
            </div>
            <div v-if="form.payeeType !== 'other'">
              <label for="disbursement-notes" class="mb-1 block text-sm font-medium text-gray-700">{{ t('disbursement.modal.notes') }}</label>
              <textarea id="disbursement-notes" v-model="form.notes" rows="2" maxlength="500" class="input" :placeholder="t('disbursement.modal.notesPlaceholder')" data-testid="disbursement-notes" />
            </div>
          </template>

          <p v-if="submitError" class="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert" data-testid="disbursement-error">{{ submitError }}</p>
        </div>

        <div class="flex flex-wrap items-center gap-2 border-t border-gray-100 bg-gray-50 px-6 py-3">
          <button v-if="currentStep > 1" type="button" class="btn-secondary px-4 py-2 text-sm" data-testid="disbursement-back" @click="prevStep">{{ t('disbursement.dialog.back') }}</button>
          <div class="ml-auto flex gap-2">
            <button type="button" class="btn-secondary px-4 py-2 text-sm" data-testid="disbursement-cancel" @click="closeModal">{{ t('disbursement.modal.cancel') }}</button>
            <button
              v-if="currentStep < 3"
              type="button"
              class="btn-primary px-4 py-2 text-sm"
              :disabled="!canProceed"
              data-testid="disbursement-continue"
              @click="nextStep"
            >{{ t('disbursement.modal.continue') }}</button>
            <button
              v-else
              type="button"
              class="btn-primary px-4 py-2 text-sm"
              :disabled="isSubmitting || !canProceed"
              data-testid="disbursement-submit"
              @click="submitDisbursement"
            >{{ withAdvance ? t('disbursement.dialog.submitForApproval') : t('disbursement.dialog.submit') }}</button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
/**
 * New Disbursement: who (payee type and payee), how much and into which account, then review.
 * Every payee type says where the money comes from: an owner is paid from what they have
 * available (more needs an agency advance, prepared as a one-owner batch), a vendor for approved
 * bills (the amount is their total), a renter from the deposit held, anyone else from agency
 * funds with a reason. A payment to the tax authority pays owners' instalments and is made from
 * the Pay tax dialog (this form points to it). Creating it leaves a draft in Payables.
 */
import { computed, nextTick, ref, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import type { RouteLocationRaw } from 'vue-router'
import {
  BanknotesIcon, BuildingLibraryIcon, CheckIcon, DevicePhoneMobileIcon, DocumentTextIcon,
  ExclamationTriangleIcon, HomeIcon, MagnifyingGlassIcon, UserIcon, WrenchScrewdriverIcon, XMarkIcon,
} from '@heroicons/vue/24/outline'
import { matchesSearch } from '@/utils/searchKey'
import { formatMoney, fromMinorUnits, getDefaultCurrency, toMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useDisbursementsStore, type Disbursement } from '@/stores/disbursements'
import { usePaymentDestinationsStore } from '@/stores/paymentDestinations'
import { ownerFundsApi, type OwnerFundsSummary } from '@/services/ownerFundsApi'
import { disbursementBatchesApi, type DisbursementBatch } from '@/services/disbursementBatchesApi'
import { expensesApiClient } from '@/features/expenses/services/expenseApi'
import { vendorsApiClient } from '@/features/expenses/services/vendorApi'
import type { Expense } from '@/features/expenses/types/expense'
import { renterService } from '@/services/renterService'
import type { DisbursementMethod, DisbursementPayeeType } from '@/services/disbursementApi'
import type { PaymentDestination } from '@/services/paymentDestinationApi'
import DestinationKindForm from './DestinationKindForm.vue'
import AccountNumberChangedChip from '../accounts/AccountNumberChangedChip.vue'
import { accountNumberTail, numberChangedRecently } from '../accounts/accountHistory'
import { defaultDestinationForm, type DestinationFormValue } from './destinationKind'

const { t, te } = useI18n()
const disbursementStore = useDisbursementsStore()
const destinationStore = usePaymentDestinationsStore()

const props = withDefaults(defineProps<{
  modelValue: boolean
  /** Open on a payee (step 2), and for a vendor on some of their bills. */
  prefill?: {
    payeeType?: DisbursementPayeeType
    payeeId?: string
    billIds?: string[]
  }
}>(), { prefill: undefined })

const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'created', disbursement: Disbursement): void
  /** More than the owner had available, with an agency advance: prepared as a batch. */
  (e: 'batchCreated', batch: DisbursementBatch): void
  /** A payment to the tax authority is made from the Pay tax dialog. */
  (e: 'payTax'): void
}>()

const STEP_KEYS = ['payee', 'amount', 'review'] as const
const PAYEE_TYPES: { value: DisbursementPayeeType; icon: Component }[] = [
  { value: 'owner', icon: HomeIcon },
  { value: 'vendor', icon: WrenchScrewdriverIcon },
  { value: 'renter', icon: UserIcon },
  { value: 'tax_authority', icon: BuildingLibraryIcon },
  { value: 'other', icon: DocumentTextIcon },
]
/** Paid without an account: by hand. */
const DIRECT_METHODS: DisbursementMethod[] = ['cash', 'check']
/** The account's kind sets the method. */
const KIND_METHOD: Record<string, DisbursementMethod> = {
  bank_transfer: 'bank_transfer',
  mobile_money: 'mobile_money',
  cash_pickup: 'cash',
  check_to_payee: 'check',
  wire_swift: 'wire_swift',
  other: 'other',
}

// ─── State ────────────────────────────────────────────────────────────────────
interface PayeeOption {
  id: string
  name: string
  /** How the payee is shown when it differs from name (an owner's title). */
  displayName?: string
  sub: string
  amount: number | null
  amountLabel: string
  currency: string
  disabled: boolean
  /** What to do first when the payee cannot be paid yet. */
  action?: { label: string; to: RouteLocationRaw }
}

const currentStep = ref(1)
const isSubmitting = ref(false)
const submitError = ref<string | null>(null)
const payeeSearchQuery = ref('')
const payeeSearchInput = ref<HTMLInputElement | null>(null)
const freeNameInput = ref<HTMLInputElement | null>(null)

const form = ref({
  payeeType: 'owner' as DisbursementPayeeType,
  payeeId: '',
  payeeName: '',
  freeTextPayeeName: '',
  /** Tax authority / other have no record; one id is kept for the payment and its account. */
  syntheticId: '',
  /** Tax authority: the accounting post paid (its payee id is syntheticId). */
  accountingPost: '',
  amount: 0, // minor units
  currency: '',
  destinationId: null as string | null,
  method: 'cash' as DisbursementMethod,
  notes: '',
})

const isSynthetic = computed(() => form.value.payeeType === 'tax_authority' || form.value.payeeType === 'other')
const payeeKeyId = computed(() => (isSynthetic.value ? form.value.syntheticId : form.value.payeeId))
const payeeDisplayName = computed(() => (isSynthetic.value ? form.value.freeTextPayeeName : form.value.payeeName).trim())
const currency = computed(() => form.value.currency || getDefaultCurrency())

function money(minor: number, cur?: string): string {
  const c = cur || currency.value
  return formatMoney(fromMinorUnits(minor, c), c)
}

function newId(): string {
  return typeof crypto?.randomUUID === 'function'
    ? crypto.randomUUID()
    : `00000000-0000-4000-8000-${Date.now().toString().padStart(12, '0').slice(-12)}`
}

// ─── Payees ───────────────────────────────────────────────────────────────────
const owners = ref<OwnerFundsSummary[]>([])
const approvedBills = ref<Expense[]>([])
const vendors = ref<{ id: string; name: string }[]>([])
const renters = ref<PayeeOption[]>([])
const payeesLoading = ref(false)
const payeesError = ref(false)

/** Every page of a list, 100 at a time (the most the API serves per page). */
async function allPages<T>(fetchPage: (page: number) => Promise<{ items: T[]; hasMore: boolean }>): Promise<T[]> {
  const all: T[] = []
  for (let page = 1; page <= 50; page++) {
    const { items, hasMore } = await fetchPage(page)
    all.push(...items)
    if (!hasMore || items.length === 0) break
  }
  return all
}

async function loadPayees(): Promise<void> {
  payeesError.value = false
  payeesLoading.value = true
  try {
    if (form.value.payeeType === 'owner' && owners.value.length === 0) {
      owners.value = (await ownerFundsApi.list()).owners ?? []
    } else if (form.value.payeeType === 'vendor') {
      const [bills, list] = await Promise.all([
        allPages(async (page) => {
          const res = await expensesApiClient.listExpenses({ status: 'approved' }, page, 100)
          return { items: res.expenses ?? [], hasMore: res.has_more }
        }),
        allPages(async (page) => {
          const res = await vendorsApiClient.listVendors({ status: 'active' }, page, 100)
          return { items: res.vendors ?? [], hasMore: res.has_more }
        }),
      ])
      approvedBills.value = bills
      vendors.value = list.map(v => ({ id: v.id, name: v.display_name }))
    } else if (form.value.payeeType === 'renter') {
      await searchRenters()
    }
  } catch {
    payeesError.value = true
  } finally {
    payeesLoading.value = false
  }
}

async function searchRenters(): Promise<void> {
  const res = await renterService.getRenters(1, 15, payeeSearchQuery.value ? { search: payeeSearchQuery.value } : undefined)
  renters.value = (res.renters ?? []).map(r => ({
    id: r.id,
    name: r.company_name || `${r.first_name ?? ''} ${r.last_name ?? ''}`.trim(),
    sub: '',
    amount: null,
    amountLabel: '',
    currency: '',
    disabled: false,
  }))
}

let renterTimer: ReturnType<typeof setTimeout> | undefined
watch(payeeSearchQuery, () => {
  if (form.value.payeeType !== 'renter') return
  clearTimeout(renterTimer)
  renterTimer = setTimeout(() => { void searchRenters().catch(() => { payeesError.value = true }) }, 250)
})

/** Bills a vendor can be paid for now: approved, from a vendor, not being paid already. */
const payableBills = computed(() => approvedBills.value.filter(b => !!b.vendor_id && !b.payment_in_progress))

const payeeOptions = computed<PayeeOption[]>(() => {
  switch (form.value.payeeType) {
    case 'owner':
      return [...owners.value]
        .sort((a, b) => Number(a.status === 'owes_agency') - Number(b.status === 'owes_agency') || b.available - a.available)
        .map(o => {
          const owes = o.status === 'owes_agency'
          return {
            id: o.ownerId,
            name: o.ownerName,
            displayName: titledName(o.ownerName, o.ownerSalutation, t),
            sub: [o.ownerCode, t('disbursement.dialog.properties', { n: o.propertyCount }, o.propertyCount)].filter(Boolean).join(' · '),
            amount: owes ? o.balance + o.deferred : o.available,
            amountLabel: owes ? t('disbursement.dialog.owesAgency') : t('disbursement.dialog.available'),
            currency: o.currency,
            disabled: owes,
          }
        })
    case 'vendor': {
      const byVendor = new Map<string, PayeeOption & { count: number }>()
      for (const b of payableBills.value) {
        const id = b.vendor_id as string
        const row = byVendor.get(id) ?? { id, name: b.vendor_name || b.recipient_name || '', sub: '', amount: 0, amountLabel: t('disbursement.dialog.toPay'), currency: b.total_amount.currency, disabled: false, count: 0 }
        row.amount = (row.amount ?? 0) + b.total_amount.amount
        row.count += 1
        row.sub = t('disbursement.dialog.approvedBills', { n: row.count }, row.count)
        byVendor.set(id, row)
      }
      const toPay = [...byVendor.values()].sort((a, b) => (b.amount ?? 0) - (a.amount ?? 0))
      // Vendors with nothing approved to pay are listed after, with a way to record a bill.
      const nothingToPay = vendors.value
        .filter(v => !byVendor.has(v.id))
        .sort((a, b) => a.name.localeCompare(b.name))
        .map(v => ({
          id: v.id, name: v.name, sub: t('disbursement.dialog.noApprovedBill'), amount: null, amountLabel: '', currency: '', disabled: true,
          action: { label: t('disbursement.dialog.recordBill'), to: { name: 'expenses-new', query: { vendor_id: v.id, vendor_name: v.name } } },
        }))
      return [...toPay, ...nothingToPay]
    }
    case 'renter':
      return renters.value
    default:
      return []
  }
})

const filteredPayees = computed(() => {
  // Renters are searched on the server.
  if (form.value.payeeType === 'renter' || !payeeSearchQuery.value) return payeeOptions.value.slice(0, 30)
  return payeeOptions.value.filter(p => matchesSearch(`${p.name} ${p.sub}`, payeeSearchQuery.value)).slice(0, 30)
})

function selectPayeeType(type: DisbursementPayeeType): void {
  if (form.value.payeeType === type) return
  form.value.payeeType = type
  form.value.payeeId = ''
  form.value.payeeName = ''
  form.value.amount = 0
  form.value.notes = ''
  form.value.syntheticId = type === 'tax_authority' || type === 'other' ? newId() : ''
  form.value.accountingPost = ''
  form.value.freeTextPayeeName = type === 'tax_authority' ? t('disbursement.payeeType.tax_authority') : ''
  payeeSearchQuery.value = ''
  selectedBills.value = new Set()
  void loadPayees()
  if (isSynthetic.value) void nextTick(() => freeNameInput.value?.focus())
}

function selectPayee(p: PayeeOption): void {
  if (p.disabled) return
  form.value.payeeId = p.id
  form.value.payeeName = p.name
  if (p.currency) form.value.currency = p.currency
}

// ─── Owner funds ──────────────────────────────────────────────────────────────
const ownerFunds = ref<OwnerFundsSummary | null>(null)
const agencyAvailable = ref<number | null>(null)
const shortfallChoice = ref<'' | 'available' | 'advance'>('')
const ownerAvailable = computed(() => Math.max(ownerFunds.value?.available ?? 0, 0))
// A debt on a recovery plan only counts for the instalments that have fallen due.
const ownerOwes = computed(() => form.value.payeeType === 'owner' && !!ownerFunds.value && ownerFunds.value.balance + ownerFunds.value.deferred < 0)
const ownerFacts = computed(() => ownerFunds.value
  ? [
      { key: 'balance', value: ownerFunds.value.balance },
      { key: 'inProgress', value: ownerFunds.value.inProgress },
      { key: 'notCleared', value: ownerFunds.value.notCleared },
      { key: 'available', value: ownerAvailable.value },
    ]
  : [])
const shortfall = computed(() => (form.value.payeeType === 'owner' && ownerFunds.value ? Math.max(form.value.amount - ownerAvailable.value, 0) : 0))
const advanceFits = computed(() => agencyAvailable.value === null || shortfall.value <= agencyAvailable.value)
const withAdvance = computed(() => shortfall.value > 0 && shortfallChoice.value === 'advance')

async function loadOwnerFunds(ownerId: string): Promise<void> {
  ownerFunds.value = owners.value.find(o => o.ownerId === ownerId) ?? null
  try {
    const sheet = await ownerFundsApi.sheet(ownerId)
    if (form.value.payeeId !== ownerId) return
    ownerFunds.value = sheet.summary
  } catch {
    // The server still checks on submit.
  }
  if (form.value.payeeId !== ownerId || !ownerFunds.value) return
  if (ownerFunds.value.currency) form.value.currency = ownerFunds.value.currency
  if (!form.value.amount && ownerAvailable.value > 0) form.value.amount = ownerAvailable.value
}

watch(shortfall, async (value) => {
  if (value > 0 && agencyAvailable.value === null) {
    try {
      agencyAvailable.value = (await disbursementBatchesApi.agencyFunds()).available
    } catch {
      agencyAvailable.value = null
    }
  }
  if (value <= 0) shortfallChoice.value = ''
})

// ─── Amount ───────────────────────────────────────────────────────────────────
const amountMajor = computed<number | string>({
  get: () => (form.value.amount ? fromMinorUnits(form.value.amount, currency.value) : ''),
  set: (v) => { form.value.amount = typeof v === 'number' && v > 0 ? toMinorUnits(v, currency.value) : 0 },
})
function setAmount(minor: number): void {
  form.value.amount = minor
}

// ─── Vendor bills ─────────────────────────────────────────────────────────────
const selectedBills = ref<Set<string>>(new Set())
const vendorBills = computed(() => payableBills.value.filter(b => b.vendor_id === form.value.payeeId))
const billsTotal = computed(() => vendorBills.value.filter(b => selectedBills.value.has(b.id)).reduce((sum, b) => sum + b.total_amount.amount, 0))
function toggleBill(id: string): void {
  const next = new Set(selectedBills.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedBills.value = next
}
function billLine(bill: Expense): string {
  const who = bill.bearer_type === 'owner' ? t('disbursement.dialog.chargedToOwner') : bill.bearer_type === 'agency' ? t('disbursement.dialog.chargedToAgency') : ''
  return [bill.reference ? bill.description : '', who].filter(Boolean).join(' · ')
}
function isOverdue(due: string): boolean {
  return new Date(due).getTime() < Date.now()
}

/** What is paid: the bills' total for a vendor, the amount entered for anyone else. */
const amount = computed(() => (form.value.payeeType === 'vendor' ? billsTotal.value : form.value.amount))

const fundingNote = computed(() => {
  switch (form.value.payeeType) {
    case 'renter': return t('disbursement.dialog.funding.renter')
    case 'tax_authority': return t('disbursement.dialog.funding.tax_authority')
    case 'other': return t('disbursement.dialog.funding.other')
    default: return ''
  }
})

// ─── Accounts ─────────────────────────────────────────────────────────────────
const accountsLoading = ref(false)
const accounts = computed<PaymentDestination[]>(() => {
  if (!payeeKeyId.value) return []
  return [...destinationStore.getForPayee(form.value.payeeType, payeeKeyId.value)]
    .sort((a, b) => Number(b.isPrimary) - Number(a.isPrimary))
})
const selectedAccount = computed<PaymentDestination | null>(() =>
  form.value.destinationId === null ? null : accounts.value.find(a => a.id === form.value.destinationId) ?? null)
const numberTail = accountNumberTail
const selectedAccountLabel = computed(() => {
  if (form.value.destinationId === null) return `${t('disbursement.dialog.noAccount')} · ${t(`disbursement.method.${form.value.method}`)}`
  return selectedAccount.value?.displayLabel ?? ''
})

async function loadAccounts(): Promise<void> {
  // The tax authority has a stable payee per accounting post, so its saved accounts are found again.
  if (!payeeKeyId.value || form.value.payeeType === 'other') return
  accountsLoading.value = true
  try {
    await destinationStore.fetchForPayee(form.value.payeeType, payeeKeyId.value)
  } finally {
    accountsLoading.value = false
  }
  const primary = accounts.value.find(a => a.isPrimary) ?? accounts.value[0]
  if (primary) selectAccount(primary)
  else selectNoAccount()
}

function selectAccount(acc: PaymentDestination): void {
  form.value.destinationId = acc.id
  form.value.method = KIND_METHOD[acc.destinationKind] ?? 'other'
}
function selectNoAccount(): void {
  form.value.destinationId = null
  if (!DIRECT_METHODS.includes(form.value.method)) form.value.method = 'cash'
}

const showNewDestForm = ref(false)
const isCreatingDestination = ref(false)
const newDestForm = ref<DestinationFormValue>(defaultDestinationForm())
const newDestValid = ref(false)
const newDestError = ref<string | null>(null)
// Known error codes get their own sentence; anything else a plain one.
const newDestErrorMessage = computed(() => {
  if (!newDestError.value) return ''
  const key = `disbursement.destinations.errors.${newDestError.value.toLowerCase()}`
  return te(key) ? t(key) : t('disbursement.destinations.saveFailed')
})
watch(showNewDestForm, (isOpen) => {
  if (!isOpen) return
  newDestForm.value = defaultDestinationForm(payeeDisplayName.value)
  newDestError.value = null
})

async function createNewDestination(): Promise<void> {
  if (!payeeKeyId.value || !newDestValid.value) return
  isCreatingDestination.value = true
  newDestError.value = null
  try {
    const created = await destinationStore.create({
      payeeType: form.value.payeeType,
      payeeId: payeeKeyId.value,
      payeeName: payeeDisplayName.value,
      destinationKind: newDestForm.value.destinationKind,
      displayLabel: newDestForm.value.displayLabel.trim(),
      isPrimary: newDestForm.value.isPrimary,
      details: newDestForm.value.details,
    })
    if (created) {
      selectAccount(created)
      showNewDestForm.value = false
    } else {
      newDestError.value = destinationStore.error ?? 'UNKNOWN_ERROR'
    }
  } finally {
    isCreatingDestination.value = false
  }
}

// ─── Steps ────────────────────────────────────────────────────────────────────
const canProceed = computed(() => {
  switch (currentStep.value) {
    case 1:
      if (form.value.payeeType === 'tax_authority') return false
      return isSynthetic.value ? payeeDisplayName.value.length > 0 : !!form.value.payeeId
    case 2:
    case 3:
      if (form.value.payeeType === 'tax_authority') return false
      if (ownerOwes.value || !(amount.value > 0)) return false
      if (form.value.payeeType === 'owner' && ownerFunds.value && shortfall.value > 0) {
        return shortfallChoice.value === 'advance' && advanceFits.value
      }
      if (form.value.payeeType === 'other' && form.value.notes.trim().length < 3) return false
      return !!form.value.method
    default:
      return false
  }
})

async function nextStep(): Promise<void> {
  if (!canProceed.value) return
  submitError.value = null
  if (currentStep.value === 1) await enterAmountStep()
  else currentStep.value = 3
}

async function enterAmountStep(): Promise<void> {
  currentStep.value = 2
  showNewDestForm.value = false
  if (form.value.payeeType === 'owner' && form.value.payeeId) void loadOwnerFunds(form.value.payeeId)
  if (form.value.payeeType === 'vendor' && selectedBills.value.size === 0) {
    selectedBills.value = new Set(vendorBills.value.map(b => b.id))
  }
  if (isSynthetic.value) {
    if (!accounts.value.some(a => a.id === form.value.destinationId)) form.value.destinationId = null
    if (form.value.destinationId === null && !DIRECT_METHODS.includes(form.value.method)) form.value.method = 'cash'
  }
  await loadAccounts()
}

function prevStep(): void {
  if (currentStep.value > 1) currentStep.value--
  submitError.value = null
}

// ─── Review ───────────────────────────────────────────────────────────────────
const reviewFor = computed(() => {
  switch (form.value.payeeType) {
    case 'vendor': {
      const refs = vendorBills.value.filter(b => selectedBills.value.has(b.id)).map(b => b.reference || b.description)
      return t('disbursement.dialog.review.bills', { n: refs.length, refs: refs.join(', ') }, refs.length)
    }
    case 'owner': return withAdvance.value ? t('disbursement.dialog.review.ownerWithAdvance') : t('disbursement.dialog.review.owner')
    case 'renter': return t('disbursement.dialog.review.renter')
    case 'tax_authority': return t('disbursement.dialog.review.tax_authority')
    default: return form.value.notes.trim()
  }
})
const nextSteps = computed(() => (withAdvance.value
  ? ['approval', 'draft', 'signature', 'sent', 'confirmed']
  : ['draft', 'signature', 'sent', 'confirmed']))
const afterKey = computed(() => (withAdvance.value ? 'advance' : form.value.payeeType === 'vendor' ? 'vendor' : 'default'))

// ─── Submit ───────────────────────────────────────────────────────────────────
function errorMessage(code: string): string {
  const key = `paymentCenter.errors.${code}`
  return code && te(key) ? t(key) : t('paymentCenter.errors.unknown')
}

/** More than available with an advance: a one-owner batch, so the advance is approved and leaves with it. */
async function submitWithAdvance(): Promise<void> {
  const method = (['bank_transfer', 'mobile_money', 'cash', 'check'] as const).find(m => m === form.value.method) ?? 'bank_transfer'
  try {
    const batch = await disbursementBatchesApi.create(
      [{ ownerId: form.value.payeeId, amount: form.value.amount, advance: shortfall.value, method }],
      currency.value,
      form.value.notes,
    )
    emit('batchCreated', batch)
    closeModal()
  } catch (err) {
    const code = (err as { code?: string })?.code ?? ''
    const key = `paymentCenter.plan.errors.${code}`
    submitError.value = code && te(key) ? t(key) : t('paymentCenter.errors.unknown')
  }
}

async function submitDisbursement(): Promise<void> {
  if (isSubmitting.value || !canProceed.value) return
  isSubmitting.value = true
  submitError.value = null
  try {
    if (withAdvance.value) {
      await submitWithAdvance()
      return
    }
    const created = await disbursementStore.create({
      payeeType: form.value.payeeType,
      payeeId: payeeKeyId.value,
      amount: { amount: amount.value, currency: currency.value },
      method: form.value.method,
      destinationId: form.value.destinationId,
      notes: form.value.notes.trim(),
      payeeNameHint: payeeDisplayName.value || undefined,
      ...(form.value.payeeType === 'vendor' ? { billIds: [...selectedBills.value] } : {}),
    })
    if (created) {
      emit('created', created)
      closeModal()
    } else {
      submitError.value = errorMessage(disbursementStore.error ?? '')
    }
  } finally {
    isSubmitting.value = false
  }
}

// ─── Open / close ─────────────────────────────────────────────────────────────
function resetForm(): void {
  currentStep.value = 1
  submitError.value = null
  showNewDestForm.value = false
  payeeSearchQuery.value = ''
  ownerFunds.value = null
  shortfallChoice.value = ''
  selectedBills.value = new Set()
  form.value = {
    payeeType: 'owner', payeeId: '', payeeName: '', freeTextPayeeName: '', syntheticId: '', accountingPost: '',
    amount: 0, currency: '', destinationId: null, method: 'cash', notes: '',
  }
}

async function open(): Promise<void> {
  resetForm()
  const pre = props.prefill
  if (pre?.payeeType) {
    form.value.payeeType = pre.payeeType
    if (pre.payeeType === 'tax_authority' || pre.payeeType === 'other') form.value.syntheticId = newId()
  }
  await loadPayees()
  if (pre?.payeeId) {
    const p = payeeOptions.value.find(o => o.id === pre.payeeId)
    if (p && !p.disabled) {
      selectPayee(p)
      if (pre.billIds?.length) selectedBills.value = new Set(pre.billIds.filter(id => vendorBills.value.some(b => b.id === id)))
      await enterAmountStep()
      return
    }
  }
  void nextTick(() => payeeSearchInput.value?.focus())
}

function openPayTax(): void {
  emit('payTax')
  closeModal()
}

function closeModal(): void {
  emit('update:modelValue', false)
}

watch(() => props.modelValue, (isOpen) => { if (isOpen) void open() }, { immediate: true })
</script>
