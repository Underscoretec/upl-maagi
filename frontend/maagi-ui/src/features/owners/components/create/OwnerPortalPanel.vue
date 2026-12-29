<template>
  <aside class="space-y-4" :aria-label="t('owner.create.wizard.portal.title')" data-testid="owner-portal-panel">
    <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
      <h2 class="flex items-center gap-2 text-base font-semibold text-gray-900">
        <EnvelopeIcon class="h-5 w-5 text-gray-500" aria-hidden="true" />
        {{ t('owner.create.wizard.portal.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500">{{ t('owner.create.wizard.portal.subtitle') }}</p>

      <div class="mt-4 flex items-center justify-between gap-3">
        <label id="owner-invite-label" class="text-sm font-medium text-gray-900">{{ t('owner.create.wizard.portal.invite') }}</label>
        <button
          type="button"
          role="switch"
          :aria-checked="form.sendInvitation"
          aria-labelledby="owner-invite-label"
          class="relative inline-flex h-6 w-11 flex-none items-center rounded-full transition focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
          :class="form.sendInvitation ? 'bg-primary-600' : 'bg-gray-300'"
          data-testid="owner-invite-toggle"
          @click="form.sendInvitation = !form.sendInvitation"
        >
          <span
            class="inline-block h-5 w-5 rounded-full bg-white shadow transition"
            :class="form.sendInvitation ? 'translate-x-5' : 'translate-x-0.5'"
          />
        </button>
      </div>

      <p v-if="!form.sendInvitation" class="mt-2 text-xs text-gray-500" data-testid="owner-invite-off-note">
        {{ t('owner.create.wizard.portal.offNote') }}
      </p>
      <div v-else class="mt-3" data-testid="owner-invite-recipient">
        <label for="inviteRecipient" class="label">{{ t('owner.create.wizard.portal.recipient') }}</label>
        <input
          id="inviteRecipient"
          v-model="form.email"
          type="email"
          class="input"
          :class="{ 'input-error': !!recipientError }"
          :aria-invalid="!!recipientError"
          data-testid="owner-invite-recipient-input"
        />
        <p v-if="recipientError" class="mt-1 text-sm text-red-600">{{ recipientError }}</p>
        <p v-else class="mt-1 text-xs text-gray-500">{{ t('owner.create.wizard.portal.recipientHelp') }}</p>
      </div>
    </div>

    <div class="rounded-xl border border-primary-100 bg-primary-50 p-4 text-sm" data-testid="owner-after-creation">
      <p class="flex items-center gap-2 font-semibold text-primary-900">
        <InformationCircleIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
        {{ t('owner.create.wizard.portal.afterTitle') }}
      </p>
      <p class="mt-1 text-primary-800">{{ t('owner.create.wizard.portal.afterBody') }}</p>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { EnvelopeIcon, InformationCircleIcon } from '@heroicons/vue/24/outline'
import type { OwnerWizardForm } from '../../utils/ownerWizard'

const form = defineModel<OwnerWizardForm>('form', { required: true })
defineProps<{ recipientError?: string }>()
const { t } = useI18n()
</script>
