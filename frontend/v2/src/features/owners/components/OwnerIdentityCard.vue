<script setup lang="ts">
import { FileCheck, LoaderCircle, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ComingSoonButton from '@/components/ComingSoonButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate } from '@/lib/format'
import { detailVerificationVariant } from '../display'
import type { OwnerAction, OwnerDocument } from '../types'
import OwnerDetailSection from './OwnerDetailSection.vue'

/**
 * The owner's documents, and the identity verdict for the owner as a whole
 * (verify_identity / reject_identity, owners:approve). Per-document approve
 * and reject are in the design but have no API yet, so they are disabled.
 */
const props = defineProps<{
  documents: OwnerDocument[]
  loading: boolean
  errorKey: string | null
  /** id_verification_status: pending | verified | rejected | expired. */
  identityStatus: string
  canUpload: boolean
  canApprove: boolean
  /** An identity action is running. */
  busy: boolean
  /** Which one: shows the spinner on that button only. */
  busyAction: OwnerAction | null
}>()
const emit = defineEmits<{ add: []; approve: []; reject: []; retry: [] }>()

const { t, te, locale } = useI18n()

const typeLabel = (type: string) =>
  te(`owners.documents.types.${type}`) ? t(`owners.documents.types.${type}`) : type
const statusLabel = (status: string) =>
  te(`owners.detail.identity.status.${status}`)
    ? t(`owners.detail.identity.status.${status}`)
    : status
const verified = () => props.identityStatus === 'verified'
</script>

<template>
  <OwnerDetailSection :title="t('owners.detail.identity.title')" sensitive>
    <template #actions>
      <Badge
        v-if="identityStatus && documents.length === 0"
        :variant="detailVerificationVariant(identityStatus)"
        data-testid="owner-identity-status"
      >
        {{ statusLabel(identityStatus) }}
      </Badge>
    </template>

    <div v-if="loading" class="grid gap-2" data-testid="owner-identity-loading">
      <Skeleton class="h-14 rounded-lg" />
      <Skeleton class="h-14 rounded-lg" />
    </div>

    <Alert
      v-else-if="errorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-identity-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <p
        v-if="documents.length === 0"
        class="text-sm text-muted-foreground"
        data-testid="owner-identity-empty"
      >
        {{ t('owners.detail.identity.empty') }}
      </p>
      <ul v-else class="grid gap-2">
        <li
          v-for="doc in documents"
          :key="doc.id"
          class="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border p-3 text-sm"
          data-testid="owner-identity-row"
        >
          <span
            class="grid size-10 shrink-0 place-items-center rounded-lg border border-primary-accent/30 bg-primary-accent/10 text-primary-accent"
            aria-hidden="true"
          >
            <FileCheck class="size-5" />
          </span>
          <div class="grid min-w-0 flex-1 basis-32 gap-0.5">
            <span class="font-medium wrap-break-word">{{
              doc.title || typeLabel(doc.document_type)
            }}</span>
            <span class="text-xs text-muted-foreground">
              {{
                t('owners.detail.identity.submitted', {
                  date: formatDate(doc.created_at, locale) || '—',
                })
              }}
            </span>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <Badge
              v-if="identityStatus"
              :variant="detailVerificationVariant(identityStatus)"
              data-testid="owner-identity-row-status"
            >
              {{ statusLabel(identityStatus) }}
            </Badge>
            <template v-if="canApprove">
              <ComingSoonButton variant="solid-primary">{{
                t('owners.detail.approve')
              }}</ComingSoonButton>
              <ComingSoonButton variant="outline-destructive">{{
                t('owners.detail.reject')
              }}</ComingSoonButton>
            </template>
          </div>
        </li>
      </ul>

      <div
        v-if="canApprove && documents.length > 0"
        class="flex flex-wrap items-center justify-between gap-2 border-t pt-3"
      >
        <span class="text-xs text-muted-foreground">{{ t('owners.detail.identity.verdict') }}</span>
        <div class="flex items-center gap-2">
          <Button
            size="sm"
            variant="solid-primary"
            shape="pill"
            :disabled="busy || verified()"
            data-testid="owner-identity-approve"
            @click="emit('approve')"
          >
            <LoaderCircle
              v-if="busyAction === 'verify_identity'"
              class="animate-spin"
              aria-hidden="true"
            />
            {{ t('owners.detail.approve') }}
          </Button>
          <Button
            size="sm"
            variant="outline-destructive"
            shape="pill"
            :disabled="busy || identityStatus === 'rejected'"
            data-testid="owner-identity-reject"
            @click="emit('reject')"
          >
            <LoaderCircle
              v-if="busyAction === 'reject_identity'"
              class="animate-spin"
              aria-hidden="true"
            />
            {{ t('owners.detail.reject') }}
          </Button>
        </div>
      </div>

      <Button
        v-if="canUpload"
        variant="outline"
        class="w-full border-dashed text-primary-accent"
        data-testid="owner-identity-add"
        @click="emit('add')"
      >
        <Plus aria-hidden="true" />
        {{ t('owners.detail.identity.add') }}
      </Button>
    </template>
  </OwnerDetailSection>
</template>
