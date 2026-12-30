<script setup lang="ts">
import { Info, Mail } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FormFieldControl from '@/components/FormFieldControl.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Switch } from '@/components/ui/switch'
import { useWizardValues } from '../composables/useWizardValues'

/**
 * Portal access (maagi-ui's OwnerPortalPanel), beside the review step: whether
 * the owner is invited to the owner portal once created. The invitation goes
 * to the owner's email, which can be corrected here.
 */
const { t } = useI18n()
const values = useWizardValues()
const p = (key: string) => t(`owners.wizard.portal.${key}`)
</script>

<template>
  <aside class="grid content-start gap-4" data-testid="owner-portal-panel">
    <Card>
      <CardHeader>
        <CardTitle class="flex items-center gap-2">
          <Mail class="size-4 text-muted-foreground" aria-hidden="true" />
          {{ p('title') }}
        </CardTitle>
        <CardDescription>{{ p('subtitle') }}</CardDescription>
      </CardHeader>
      <CardContent class="grid gap-3">
        <FormField v-slot="{ value, handleChange }" name="send_invitation" type="checkbox">
          <FormItem class="flex items-center justify-between gap-3">
            <FormLabel>{{ p('invite') }}</FormLabel>
            <FormControl>
              <Switch
                :model-value="value"
                data-testid="owner-invite-toggle"
                @update:model-value="handleChange"
              />
            </FormControl>
          </FormItem>
        </FormField>
        <p v-if="!values.send_invitation" class="text-xs text-muted-foreground" data-testid="owner-invite-off">
          {{ p('offNote') }}
        </p>
        <FormFieldControl
          v-else
          name="email"
          type="email"
          :label="p('recipient')"
          :description="p('recipientHelp')"
          testid="owner-invite-recipient"
          required
        />
      </CardContent>
    </Card>
    <Alert data-testid="owner-after-creation">
      <Info />
      <AlertTitle>{{ p('afterTitle') }}</AlertTitle>
      <AlertDescription>{{ p('afterBody') }}</AlertDescription>
    </Alert>
  </aside>
</template>
