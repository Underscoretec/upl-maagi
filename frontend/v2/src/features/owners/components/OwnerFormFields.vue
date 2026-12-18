<script setup lang="ts">
import { computed } from 'vue'
import { Lock } from '@lucide/vue'
import { useFormValues, useSubmitCount } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import FormSection from '@/components/FormSection.vue'
import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import type { OwnerFormInput } from '../schemas'
import { OWNER_TYPES } from '../types'

/**
 * The owner form's sections, inside a parent's useForm (ownerFormSchema).
 * New: the owner type is chosen, identity documents and the portal invitation
 * can be given. Edit: PUT /owners/{id} cannot change those, so the type is
 * shown read-only, the other two are left out, and the status can change.
 */
const props = defineProps<{ mode: 'create' | 'edit' }>()

const { t } = useI18n()
const values = useFormValues<OwnerFormInput>()
const submitCount = useSubmitCount()

const individual = computed(() => values.value.owner_type === 'individual')
const representativeRequired = computed(() => values.value.owner_type === 'joint_tenancy')
const creating = computed(() => props.mode === 'create')
/** Validate on blur; after the first submit, also while typing. */
const live = computed(() => submitCount.value > 0)

// PUT /owners/{id} applies only these two.
const EDITABLE_STATUSES = ['active', 'inactive'] as const
</script>

<template>
  <FormSection :title="t('owners.form.sections.type')">
    <FormField v-if="creating" v-slot="{ componentField }" name="owner_type">
      <FormItem>
        <FormLabel class="sr-only">{{ t('owners.form.fields.type') }}</FormLabel>
        <FormControl>
          <RadioGroup
            v-bind="componentField"
            class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3"
            data-testid="owner-type"
          >
            <Label
              v-for="type in OWNER_TYPES"
              :key="type"
              class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
            >
              <RadioGroupItem :value="type" class="mt-0.5" :data-testid="`owner-type-${type}`" />
              <span class="grid gap-0.5">
                <span class="font-medium">{{ t(`owners.types.${type}`) }}</span>
                <span class="text-xs text-muted-foreground">
                  {{ t(`owners.form.typeHints.${type}`) }}
                </span>
              </span>
            </Label>
          </RadioGroup>
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <div
      v-else
      class="flex items-start gap-3 rounded-lg border bg-muted/40 p-3"
      data-testid="owner-type"
    >
      <Lock class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <div class="grid gap-0.5">
        <span class="font-medium">{{ t(`owners.types.${values.owner_type}`) }}</span>
        <span class="text-xs text-muted-foreground">{{ t('owners.form.hints.typeLocked') }}</span>
      </div>
    </div>
  </FormSection>

  <FormSection
    :title="t(individual ? 'owners.form.sections.person' : 'owners.form.sections.entity')"
  >
    <div class="grid gap-4 sm:grid-cols-2">
      <template v-if="individual">
        <FormField v-slot="{ componentField }" name="first_name" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('owners.form.fields.firstName') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="last_name" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('owners.form.fields.lastName') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </template>
      <template v-else>
        <FormField v-slot="{ componentField }" name="company_name" :validate-on-model-update="live">
          <FormItem class="sm:col-span-2">
            <FormLabel>{{ t(`owners.form.entityName.${values.owner_type}`) }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="manager_name" :validate-on-model-update="live">
          <FormItem class="sm:col-span-2">
            <FormLabel>
              {{
                t(
                  representativeRequired
                    ? 'owners.form.fields.representative'
                    : 'owners.form.fields.contactPerson',
                )
              }}
            </FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :aria-required="representativeRequired"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>
              {{
                t(
                  representativeRequired
                    ? 'owners.form.hints.representative'
                    : 'owners.form.hints.contactPerson',
                )
              }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </template>
    </div>
  </FormSection>

  <FormSection :title="t('owners.form.sections.contact')">
    <div class="grid gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="email" :validate-on-model-update="live">
        <FormItem class="sm:col-span-2">
          <FormLabel>{{ t('owners.form.fields.email') }}</FormLabel>
          <FormControl>
            <Input
              type="email"
              inputmode="email"
              autocomplete="off"
              autocapitalize="off"
              spellcheck="false"
              aria-required="true"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="phone" :validate-on-model-update="live">
        <FormItem>
          <FormLabel>{{ t('owners.form.fields.phone') }}</FormLabel>
          <FormControl>
            <Input
              type="tel"
              inputmode="tel"
              autocomplete="off"
              :placeholder="t('owners.form.placeholders.phone')"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField
        v-slot="{ componentField }"
        name="secondary_phone"
        :validate-on-model-update="live"
      >
        <FormItem>
          <FormLabel>{{ t('owners.form.fields.secondaryPhone') }}</FormLabel>
          <FormControl>
            <Input type="tel" inputmode="tel" autocomplete="off" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </FormSection>

  <FormSection :title="t('owners.form.sections.address')">
    <div class="grid gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="street" :validate-on-model-update="live">
        <FormItem class="sm:col-span-2">
          <FormLabel>{{ t('owners.form.fields.street') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="city" :validate-on-model-update="live">
        <FormItem>
          <FormLabel>{{ t('owners.form.fields.city') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="postal_code" :validate-on-model-update="live">
        <FormItem>
          <FormLabel>{{ t('owners.form.fields.postalCode') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="country" :validate-on-model-update="live">
        <FormItem class="sm:col-span-2">
          <FormLabel>{{ t('owners.form.fields.country') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </FormSection>

  <template v-if="creating">
    <FormSection
      :title="t('owners.form.sections.documents')"
      :description="t('owners.form.hints.documents')"
    >
      <div class="grid gap-4 sm:grid-cols-3">
        <FormField v-slot="{ componentField }" name="national_id" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('owners.form.fields.nationalId') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" spellcheck="false" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField
          v-slot="{ componentField }"
          name="passport_number"
          :validate-on-model-update="live"
        >
          <FormItem>
            <FormLabel>{{ t('owners.form.fields.passport') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" spellcheck="false" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="tax_id" :validate-on-model-update="live">
          <FormItem>
            <FormLabel>{{ t('owners.form.fields.taxId') }}</FormLabel>
            <FormControl>
              <Input autocomplete="off" spellcheck="false" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </FormSection>

    <FormSection :title="t('owners.form.sections.portal')">
      <FormField v-slot="{ value, handleChange }" name="send_invitation" type="checkbox">
        <FormItem class="flex items-start gap-3">
          <FormControl>
            <Checkbox
              :model-value="value"
              data-testid="send-invitation"
              @update:model-value="handleChange"
            />
          </FormControl>
          <div class="grid gap-1">
            <FormLabel class="font-normal">{{ t('owners.form.fields.invite') }}</FormLabel>
            <FormDescription>{{ t('owners.form.hints.invite') }}</FormDescription>
          </div>
        </FormItem>
      </FormField>
    </FormSection>
  </template>

  <FormSection v-else :title="t('owners.form.sections.status')">
    <FormField v-slot="{ componentField }" name="status">
      <FormItem>
        <FormLabel class="sr-only">{{ t('owners.form.fields.status') }}</FormLabel>
        <FormControl>
          <RadioGroup
            v-bind="componentField"
            class="grid gap-2 sm:grid-cols-2"
            data-testid="owner-status"
          >
            <Label
              v-for="status in EDITABLE_STATUSES"
              :key="status"
              class="flex cursor-pointer items-center gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
            >
              <RadioGroupItem :value="status" :data-testid="`owner-status-${status}`" />
              <span class="font-medium">{{ t(`owners.statuses.${status}`) }}</span>
            </Label>
          </RadioGroup>
        </FormControl>
        <FormDescription>
          {{
            t(
              values.status === 'pending'
                ? 'owners.form.hints.pending'
                : 'owners.form.hints.status',
            )
          }}
        </FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>
  </FormSection>
</template>
