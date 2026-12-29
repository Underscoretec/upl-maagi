<script setup lang="ts">
/**
 * The owner's side of document collection (property tax redesign P0.5b2): the tax authorization the agency proposed
 * (approve or revoke it), the documents the agency asked for (send a photo or scan of each, or say you do not have
 * it), and the documents the agency already holds for you, each opened from here. Hidden when there is nothing to show.
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsBadge, DsButton, DsDialog, DsField } from '@/shared/components/ds'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import { uploadFile } from '@/services/fileUploadService'
import { taxDocumentApi, type OwnerTaxDocuments, type TaxAuthorization, type TaxDocument } from '@/services/taxDocumentApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const toast = useToast()

const data = ref<OwnerTaxDocuments | null>(null)
const working = ref('')
const answer = reactive({ open: false, profileId: '', doc: null as TaxDocument | null, mode: 'upload' as 'upload' | 'not_held', file: null as File | null, note: '' })

const requested = computed(() => (data.value?.taxpayers ?? []).flatMap((tp) => tp.requested.map((d) => ({ profileId: tp.taxpayer_profile_id, doc: d }))))
const held = computed(() => (data.value?.taxpayers ?? []).flatMap((tp) => tp.held.map((d) => ({ profileId: tp.taxpayer_profile_id, doc: d }))))
const authorizations = computed(() => (data.value?.authorizations ?? []).filter((a) => a.status !== 'revoked'))
const visible = computed(() => requested.value.length > 0 || held.value.length > 0 || authorizations.value.length > 0)

function documentName(d: TaxDocument): string {
  const kind = t(`owner.taxCenter.requests.kind.${d.kind}`)
  if (d.kind === 'receipt') {
    const paid = d.paid_on ? formatCalendarDate(d.paid_on) : ''
    const amount = formatMoney(fromMinorUnits(d.amount ?? 0, d.currency || 'XOF'), d.currency || undefined)
    return t('owner.taxCenter.requests.receiptOf', { date: paid, amount })
  }
  return `${kind} ${d.fiscal_year}${d.asset_label ? ` · ${d.asset_label}` : ''}`
}

async function load(): Promise<void> {
  try {
    data.value = await taxDocumentApi.myDocuments()
  } catch {
    data.value = null
  }
}

function openAnswer(profileId: string, doc: TaxDocument, mode: 'upload' | 'not_held'): void {
  Object.assign(answer, { open: true, profileId, doc, mode, file: null, note: '' })
}

async function sendAnswer(): Promise<void> {
  if (!answer.doc) return
  working.value = answer.doc.key
  try {
    const fileId =
      answer.mode === 'upload' && answer.file ? (await uploadFile(answer.file, { entityType: 'tax_document', category: 'owner_document' })).id : undefined
    data.value = await taxDocumentApi.answerMyDocument({
      taxpayer_profile_id: answer.profileId,
      key: answer.doc.key,
      action: answer.mode,
      file_id: fileId,
      note: answer.note.trim() || undefined
    })
    answer.open = false
    toast.success(t(answer.mode === 'upload' ? 'owner.taxCenter.requests.sent' : 'owner.taxCenter.requests.notHeldSent'))
  } catch {
    toast.error(t('owner.taxCenter.requests.error'))
  } finally {
    working.value = ''
  }
}

async function openHeld(profileId: string, doc: TaxDocument): Promise<void> {
  working.value = doc.key
  try {
    const url = await taxDocumentApi.myDocumentFile(profileId, doc.key)
    if (url) window.open(url, '_blank', 'noopener')
  } catch {
    toast.error(t('owner.taxCenter.requests.noFile'))
  } finally {
    working.value = ''
  }
}

async function decide(a: TaxAuthorization, action: 'approve' | 'revoke'): Promise<void> {
  working.value = a.id
  try {
    await taxDocumentApi.decideMyAuthorization(a.id, action)
    toast.success(t(action === 'approve' ? 'owner.taxCenter.requests.approved' : 'owner.taxCenter.requests.revoked'))
    await load()
  } catch {
    toast.error(t('owner.taxCenter.requests.error'))
  } finally {
    working.value = ''
  }
}

onMounted(load)
</script>

<template>
  <section v-if="visible" class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm sm:p-6" data-testid="owner-tax-document-requests">
    <h2 class="text-lg font-semibold text-gray-900">{{ t('owner.taxCenter.requests.title') }}</h2>
    <p class="mt-1 text-sm text-gray-500">{{ t('owner.taxCenter.requests.subtitle') }}</p>

    <!-- Authorization -->
    <div
      v-for="a in authorizations"
      :key="a.id"
      class="mt-4 rounded-md border p-4"
      :class="a.status === 'proposed' ? 'border-amber-200 bg-amber-50' : 'border-gray-200'"
      :data-testid="`owner-authorization-${a.id}`"
      :data-status="a.status"
    >
      <p class="text-sm font-medium text-gray-900">{{ t('owner.taxCenter.requests.authorization') }}</p>
      <p class="mt-1 text-sm text-gray-700">
        {{ t('owner.taxCenter.requests.authorizationText', { kinds: a.kinds.map((k) => t(`owner.taxCenter.requests.kind.${k}`)).join(', ') }) }}
      </p>
      <p v-if="a.status === 'approved'" class="mt-1 text-xs text-gray-500">
        {{ a.source === 'contract' ? t('owner.taxCenter.requests.byContract') : t('owner.taxCenter.requests.approvedOn', { date: a.approved_at ? formatCalendarDate(a.approved_at) : '' }) }}
      </p>
      <div class="mt-3 flex flex-wrap gap-2">
        <DsButton v-if="a.status === 'proposed'" size="sm" :loading="working === a.id" :data-testid="`owner-authorization-approve-${a.id}`" @click="decide(a, 'approve')">
          {{ t('owner.taxCenter.requests.approve') }}
        </DsButton>
        <DsButton
          v-if="a.status === 'approved' && a.source === 'owner_portal'"
          size="sm"
          variant="secondary"
          :loading="working === a.id"
          :data-testid="`owner-authorization-revoke-${a.id}`"
          @click="decide(a, 'revoke')"
        >{{ t('owner.taxCenter.requests.revoke') }}</DsButton>
      </div>
    </div>

    <!-- Documents asked for -->
    <div v-if="requested.length" class="mt-6">
      <h3 class="text-sm font-semibold text-gray-900">{{ t('owner.taxCenter.requests.asked') }}</h3>
      <ul class="mt-2 divide-y divide-gray-100">
        <li v-for="r in requested" :key="r.doc.key" class="flex flex-wrap items-center justify-between gap-3 py-3" :data-testid="`owner-request-${r.doc.key}`">
          <div class="min-w-0">
            <p class="text-sm text-gray-900">{{ documentName(r.doc) }}</p>
            <p v-if="r.doc.status === 'requested' && r.doc.reason" class="text-xs text-amber-700">{{ t('owner.taxCenter.requests.returned', { reason: r.doc.reason }) }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <DsBadge v-if="r.doc.status === 'received'" tone="info">{{ t('owner.taxCenter.requests.status.received') }}</DsBadge>
            <DsBadge v-else-if="r.doc.status === 'not_held'" tone="neutral">{{ t('owner.taxCenter.requests.status.not_held') }}</DsBadge>
            <template v-else>
              <DsButton size="sm" :data-testid="`owner-request-send-${r.doc.key}`" @click="openAnswer(r.profileId, r.doc, 'upload')">{{ t('owner.taxCenter.requests.send') }}</DsButton>
              <DsButton size="sm" variant="secondary" :data-testid="`owner-request-not-held-${r.doc.key}`" @click="openAnswer(r.profileId, r.doc, 'not_held')">
                {{ t('owner.taxCenter.requests.notHeld') }}
              </DsButton>
            </template>
          </div>
        </li>
      </ul>
    </div>

    <!-- Held by the agency -->
    <div v-if="held.length" class="mt-6">
      <h3 class="text-sm font-semibold text-gray-900">{{ t('owner.taxCenter.requests.held') }}</h3>
      <ul class="mt-2 divide-y divide-gray-100 text-sm text-gray-700">
        <li v-for="h in held" :key="h.doc.key" class="flex flex-wrap items-center justify-between gap-2 py-2" :data-testid="`owner-held-${h.doc.key}`">
          <span>{{ documentName(h.doc) }}</span>
          <button
            type="button"
            class="text-sm font-medium text-blue-700 hover:underline disabled:opacity-50"
            :disabled="working === h.doc.key"
            :data-testid="`owner-held-open-${h.doc.key}`"
            @click="openHeld(h.profileId, h.doc)"
          >{{ t('owner.taxCenter.requests.open') }}</button>
        </li>
      </ul>
    </div>

    <DsDialog
      v-model:open="answer.open"
      :title="answer.mode === 'upload' ? t('owner.taxCenter.requests.send') : t('owner.taxCenter.requests.notHeld')"
      :subtitle="answer.doc ? documentName(answer.doc) : ''"
      testid="owner-request-dialog"
      :close-label="t('common.close')"
    >
      <DsField v-if="answer.mode === 'upload'" :label="t('owner.taxCenter.requests.file')" :hint="t('owner.taxCenter.requests.fileHint')" required>
        <FileDropZone
          compact
          accept=".pdf,image/*"
          :max-size-mb="20"
          :aria-label="t('owner.taxCenter.requests.file')"
          :file-name="answer.file?.name"
          input-test-id="owner-request-file"
          @files="(f: File[]) => (answer.file = f[0] ?? null)"
        />
      </DsField>
      <DsField v-else :label="t('owner.taxCenter.requests.why')" required>
        <textarea v-model="answer.note" rows="3" maxlength="1000" class="w-full rounded-lg border-gray-300 text-sm" data-testid="owner-request-note"></textarea>
      </DsField>
      <template #footer>
        <DsButton variant="secondary" @click="answer.open = false">{{ t('common.cancel') }}</DsButton>
        <DsButton
          :loading="!!working"
          :disabled="answer.mode === 'upload' ? !answer.file : !answer.note.trim()"
          data-testid="owner-request-submit"
          @click="sendAnswer"
        >{{ t('owner.taxCenter.requests.submit') }}</DsButton>
      </template>
    </DsDialog>
  </section>
</template>
