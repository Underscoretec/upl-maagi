<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { ArrowLeft, CircleAlert, CircleCheck, Mail } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ComingSoonButton from '@/components/ComingSoonButton.vue'
import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { isApiError } from '@/lib/api'
import OwnerBankAccountDialog from '../components/OwnerBankAccountDialog.vue'
import OwnerBankAccountsCard from '../components/OwnerBankAccountsCard.vue'
import OwnerDeleteDialog from '../components/OwnerDeleteDialog.vue'
import OwnerDetailActions from '../components/OwnerDetailActions.vue'
import OwnerDocumentDialog from '../components/OwnerDocumentDialog.vue'
import OwnerIdentityCard from '../components/OwnerIdentityCard.vue'
import OwnerPortalAccessCard from '../components/OwnerPortalAccessCard.vue'
import OwnerPropertiesPanel from '../components/OwnerPropertiesPanel.vue'
import OwnerSummaryCard from '../components/OwnerSummaryCard.vue'
import OwnerValidationCard from '../components/OwnerValidationCard.vue'
import {
  OWNER_DETAIL_TABS,
  ownerErrorKey,
  useOwnerDetails,
  type OwnerDetailTab,
} from '../composables/useOwnerDetails'
import type { OwnerAction } from '../types'

/**
 * Portfolio → Owners → one owner (`owners/:id`). The view only wires the data
 * (useOwnerDetails) to the cards; each card shows its own loading, empty and
 * error state. What the API cannot do yet is shown disabled (ComingSoonButton).
 */
const props = defineProps<{ id: string }>()

const { t } = useI18n()
const router = useRouter()

const page = useOwnerDetails(() => props.id)
const { owner, access, actions, bankAccounts, documents, properties } = page

/** The one confirmation / failure line under the header. */
const feedback = ref<string | null>(null)

const showDelete = ref(false)
const showReject = ref(false)
const showBank = ref(false)
const showDocument = ref(false)

const busyAction = computed<OwnerAction | null>(() =>
  actions.action.isPending.value ? (actions.action.variables.value ?? null) : null,
)
/** Failures of invite / identity actions, shown under the header. */
const actionErrors = computed(() =>
  [actions.inviteErrorKey.value, actions.actionErrorKey.value].filter(
    (key): key is string => key !== null,
  ),
)
const mailto = computed(() =>
  owner.value?.email ? `mailto:${encodeURIComponent(owner.value.email)}` : null,
)
const detailError = computed(() =>
  page.errorKind.value ? `owners.details.errors.${page.errorKind.value}` : null,
)

const TAB_STATUS: Record<OwnerDetailTab, boolean> = {
  overview: true,
  properties: true,
  expenses: false,
  'bank-accounts': true,
  advances: false,
  statements: false,
}

async function run(task: () => Promise<unknown>, doneKey: string) {
  feedback.value = null
  try {
    await task()
    feedback.value = doneKey
  } catch {
    // The failure is in the mutation's error key, shown under the header.
  }
}

const invite = () => run(() => actions.invite.mutateAsync(), 'owners.detail.done.invited')
const approveIdentity = () =>
  run(() => actions.action.mutateAsync('verify_identity'), 'owners.detail.done.identityVerified')
async function rejectIdentity() {
  await run(
    () => actions.action.mutateAsync('reject_identity'),
    'owners.detail.done.identityRejected',
  )
  showReject.value = false
}

async function addBank(payload: Parameters<typeof bankAccounts.create.mutateAsync>[0]) {
  try {
    await bankAccounts.create.mutateAsync(payload)
    showBank.value = false
    feedback.value = 'owners.detail.done.bankAdded'
  } catch {
    // Shown in the dialog through writeErrorKey.
  }
}

async function addDocument(input: Parameters<typeof documents.upload.mutateAsync>[0]) {
  try {
    await documents.upload.mutateAsync(input)
    showDocument.value = false
    feedback.value = 'owners.detail.done.documentAdded'
  } catch {
    // Shown in the dialog through uploadErrorKey.
  }
}

async function remove(reason: string) {
  try {
    await actions.remove.mutateAsync(reason)
  } catch (error) {
    // Already gone (deleted elsewhere): the goal is reached, leave the page.
    if (!(isApiError(error) && ownerErrorKey(error) === 'owners.details.errors.not_found')) return
  }
  showDelete.value = false
  await router.replace({ name: 'agency.owners' })
}

/** Switches tab, and keeps the active one in view when the bar scrolls (narrow screens). */
function selectTab(tab: OwnerDetailTab) {
  page.setTab(tab)
  void nextTick(() => {
    document
      .querySelector('[data-testid^="owner-tab-"][data-state="active"]')
      ?.scrollIntoView?.({ inline: 'center', block: 'nearest', behavior: 'smooth' })
  })
}
</script>

<template>
  <div
    class="mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-4 py-2"
    data-testid="owner-detail"
  >
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.owners' }"
        ><ArrowLeft />{{ t('agency.nav.pages.owners') }}</RouterLink
      >
    </Button>

    <!-- The owner could not be shown: a missing or forbidden one is not worth retrying. -->
    <Alert v-if="detailError" variant="destructive" role="alert" data-testid="owner-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(detailError) }}</span>
        <Button
          v-if="page.canRetry.value"
          variant="outline"
          size="sm"
          :disabled="page.query.isFetching.value"
          @click="page.query.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div
      v-else-if="page.query.isPending.value"
      class="grid gap-4"
      data-testid="owner-detail-loading"
    >
      <Skeleton class="h-9 w-full rounded-full" />
      <div class="grid gap-4 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
        <div class="grid gap-4"><Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" /></div>
        <div class="grid gap-4"><Skeleton v-for="n in 2" :key="n" class="h-40 rounded-xl" /></div>
      </div>
    </div>

    <template v-else-if="owner">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <Tabs
          class="max-w-full min-w-0 max-sm:w-full"
          :model-value="page.tab.value"
          @update:model-value="(v) => selectTab(v as OwnerDetailTab)"
        >
          <TabsList variant="pill">
            <TabsTrigger
              v-for="tab in OWNER_DETAIL_TABS"
              :key="tab"
              :value="tab"
              :data-testid="`owner-tab-${tab}`"
            >
              {{ t(`owners.detail.tabs.${tab}`) }}
            </TabsTrigger>
          </TabsList>
        </Tabs>
        <OwnerDetailActions
          :owner-id="owner.id"
          :can-edit="access.canEdit.value"
          :can-delete="access.canDelete.value"
          :busy="actions.isBusy.value"
          @delete="showDelete = true"
        />
      </div>

      <Alert v-if="feedback" role="status" data-testid="owner-feedback">
        <CircleCheck />
        <AlertDescription>{{ t(feedback) }}</AlertDescription>
      </Alert>
      <Alert v-for="key in actionErrors" :key="key" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(key) }}</AlertDescription>
      </Alert>

      <Transition name="tab-fade" mode="out-in">
        <div
          v-if="page.tab.value === 'overview'"
          class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]"
        >
          <div class="grid min-w-0 gap-4">
            <OwnerSummaryCard :owner="owner" tagged>
              <template #actions>
                <Button v-if="mailto" variant="outline-primary" size="sm" shape="pill" as-child>
                  <a :href="mailto"><Mail aria-hidden="true" />{{ t('owners.detail.email') }}</a>
                </Button>
              </template>
              <template #manager-actions>
                <ComingSoonButton variant="outline-primary"
                  ><Mail aria-hidden="true" />{{ t('owners.detail.email') }}</ComingSoonButton
                >
              </template>
            </OwnerSummaryCard>
            <OwnerBankAccountsCard
              :accounts="bankAccounts.accounts.value"
              :loading="bankAccounts.list.isPending.value"
              :error-key="bankAccounts.listErrorKey.value"
              :can-edit="access.canEdit.value"
              @add="showBank = true"
              @retry="bankAccounts.list.refetch()"
            />
          </div>
          <div class="grid min-w-0 gap-4">
            <OwnerValidationCard />
            <OwnerIdentityCard
              :documents="documents.list.data.value?.items ?? []"
              :loading="documents.list.isPending.value"
              :error-key="documents.listErrorKey.value"
              :identity-status="owner.id_verification_status"
              :can-upload="access.canEdit.value"
              :can-approve="access.canApprove.value"
              :busy="actions.isBusy.value"
              :busy-action="busyAction"
              @add="showDocument = true"
              @approve="approveIdentity"
              @reject="showReject = true"
              @retry="documents.list.refetch()"
            />
            <OwnerPortalAccessCard
              :invitation-status="owner.invitation_status"
              :has-linked-user="owner.has_linked_user"
              :identity-status="owner.id_verification_status"
              :can-invite="access.canEdit.value"
              :pending="actions.invite.isPending.value"
              @invite="invite"
            />
          </div>
        </div>

        <OwnerPropertiesPanel
          v-else-if="page.tab.value === 'properties'"
          :stats="properties.stats.data.value"
          :stats-error-key="properties.statsErrorKey.value"
          :page="properties.list.data.value"
          :loading="properties.list.isPending.value"
          :error-key="properties.listErrorKey.value"
          @update:page="properties.setPage"
          @retry="properties.list.refetch()"
        />

        <OwnerBankAccountsCard
          v-else-if="page.tab.value === 'bank-accounts'"
          :accounts="bankAccounts.accounts.value"
          :loading="bankAccounts.list.isPending.value"
          :error-key="bankAccounts.listErrorKey.value"
          :can-edit="access.canEdit.value"
          @add="showBank = true"
          @retry="bankAccounts.list.refetch()"
        />

        <p
          v-else-if="!TAB_STATUS[page.tab.value]"
          class="rounded-xl border border-dashed p-10 text-center text-sm text-muted-foreground"
          data-testid="owner-tab-soon"
        >
          {{ t('common.comingSoon') }}
        </p>
      </Transition>
    </template>

    <OwnerDeleteDialog
      :open="showDelete"
      :name="page.displayName.value"
      :pending="actions.remove.isPending.value"
      :error-key="actions.removeErrorKey.value"
      @confirm="remove"
      @cancel="showDelete = false"
    />
    <ConfirmActionDialog
      :open="showReject"
      :title="t('owners.detail.rejectIdentity.title')"
      :description="t('owners.detail.rejectIdentity.description', { name: page.displayName.value })"
      :confirm-label="t('owners.detail.reject')"
      destructive
      :pending="actions.action.isPending.value"
      @confirm="rejectIdentity"
      @cancel="showReject = false"
    />
    <OwnerBankAccountDialog
      v-model:open="showBank"
      :pending="bankAccounts.create.isPending.value"
      :error-key="bankAccounts.writeErrorKey.value"
      @submit="addBank"
    />
    <OwnerDocumentDialog
      v-model:open="showDocument"
      :pending="documents.upload.isPending.value"
      :error-key="documents.uploadErrorKey.value"
      @submit="addDocument"
    />
  </div>
</template>
