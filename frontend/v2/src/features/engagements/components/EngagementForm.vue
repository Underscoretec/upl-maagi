<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert, House, Landmark, Lock, Tag } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import CopyChip from '@/components/CopyChip.vue'
import FormSection from '@/components/FormSection.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import DatePicker from '@/components/DatePicker.vue'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Textarea } from '@/components/ui/textarea'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { propertyKeys } from '@/features/properties/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { createEngagement, engagementErrorKey, engagementKeys, updateEngagement } from '../api'
import { useEngagementActions } from '../composables/useEngagementActions'
import { engagementNotice, type EngagementNotice } from '../created'
import {
  engagementLocation,
  engagementReference,
  enumLabel,
  statusVariant,
  todayUtc,
} from '../display'
import {
  commissionChanged,
  emptyEngagementForm,
  engagementFormSchema,
  engagementToFormValues,
  toCreatePayload,
  toUpdatePayload,
} from '../schema'
import {
  ENGAGEMENT_TYPES,
  type ApiEngagement,
  type CommissionType,
  type EngagementType,
} from '../types'
import EngagementCommissionFields from './EngagementCommissionFields.vue'
import EngagementPropertyField from './EngagementPropertyField.vue'
import PropertyEngagementsCard from './PropertyEngagementsCard.vue'
import ReplaceActiveDialog from './ReplaceActiveDialog.vue'
import { Spinner } from '@/components/ui/spinner'

/**
 * New and edit engagement. Saving keeps a new engagement as a draft; "Save
 * and activate" then activates it (or schedules it, when it starts later). A
 * closed engagement is shown read-only. Then on to the engagement's page, which
 * confirms.
 */
const props = defineProps<{
  /** Editing: the saved engagement. */
  engagement?: ApiEngagement
  /** New: the property and service to start with (from the property page). */
  initial?: { property_id?: string; engagement_type?: EngagementType }
  /** New only: offer this owner's properties. */
  ownerId?: string
}>()

const { t, te } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()
const router = useRouter()
const queryClient = useQueryClient()

const original = props.engagement
const editing = !!original
const closed = original?.status === 'closed'
const canActivate = !original || original.status === 'draft' || original.status === 'paused'
const running = original?.status === 'active' || original?.status === 'paused'
const savedCommissionType = original?.commission_type as CommissionType | undefined

const { handleSubmit, values, meta, isSubmitting } = useForm({
  validationSchema: toTypedSchema(engagementFormSchema),
  initialValues: original ? engagementToFormValues(original) : emptyEngagementForm(props.initial),
  // The property list, the end date and the commission inputs unmount as
  // choices change: keep what was entered in them.
  keepValuesOnUnmount: true,
})

const errorKey = ref<string | null>(null)
/** Saved, and now activating or asking about the active engagement. */
const finishing = ref(false)
const busy = computed(() => isSubmitting.value || finishing.value)
const guard = useLeaveGuard(computed(() => meta.value.dirty && !busy.value))

const actions = useEngagementActions()
/** The engagement as saved, while its activation runs. */
let saved: ApiEngagement | null = null

const SERVICE_ICONS = { rental: House, sales: Tag, tax: Landmark }

const startsLater = computed(() => !!values.start_date && values.start_date > todayUtc())
const showEffectiveFrom = computed(
  () => !!original && running && commissionChanged(values, original),
)

/** Where back and cancel go: the engagement's page, or the list for a new one. */
const backTo = original
  ? { name: 'agency.engagements.view', params: { id: original.id } }
  : { name: 'agency.engagements' }

/** Saved: on to the engagement's page, which confirms. */
async function finish(notice: Omit<EngagementNotice, 'reference'>) {
  engagementNotice.value = { ...notice, reference: saved ? engagementReference(saved) : '' }
  finishing.value = false
  await router.push(
    saved
      ? { name: 'agency.engagements.view', params: { id: saved.id } }
      : { name: 'agency.engagements' },
  )
}

const submit = (activate: boolean) =>
  handleSubmit(async (formValues) => {
    errorKey.value = null
    try {
      saved = original
        ? meta.value.dirty
          ? await updateEngagement(original.id, toUpdatePayload(formValues, original))
          : original
        : await createEngagement(toCreatePayload(formValues))
    } catch (error) {
      errorKey.value = engagementErrorKey(error)
      return
    }
    guard.release()
    // Create and update answer without the property and owner names: the lists reload.
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: engagementKeys.all }),
      queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
    ])
    const savedAction = editing ? 'updated' : 'created'
    if (!activate) return finish({ action: savedAction })

    finishing.value = true
    const result = await actions.start(saved, 'activate')
    if (result) return finish({ action: result.status === 'scheduled' ? 'scheduled' : 'activate' })
    // Another one is active: ReplaceActiveDialog asks; its answer finishes.
    if (actions.replacing.value) return
    return finish({ action: 'notActivated', errorKey: actions.outcome.value?.key })
  })

const saveOnly = submit(false)
const saveAndActivate = submit(true)

async function replaceConfirmed() {
  const result = await actions.confirmReplace()
  if (result) await finish({ action: 'activate' })
}
async function replaceDeclined() {
  actions.cancelDialogs()
  // The engagement stays saved (as a draft, or as it was).
  await finish({ action: editing ? 'updated' : 'created' })
}

const title = editing
  ? closed
    ? 'engagements.form.viewTitle'
    : 'engagements.form.editTitle'
  : 'engagements.form.newTitle'
const saveKey = computed(() =>
  original && original.status !== 'draft' ? 'engagements.form.save' : 'engagements.form.saveDraft',
)
</script>

<template>
  <div class="grid gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="backTo" data-testid="engagement-form-back">
        <ArrowLeft />
        {{ original ? engagementReference(original) : t('agency.nav.pages.engagements') }}
      </RouterLink>
    </Button>

    <header class="grid gap-1">
      <div class="flex flex-wrap items-center gap-2">
        <h1 class="text-2xl font-semibold tracking-tight">{{ t(title) }}</h1>
        <CopyChip v-if="original?.reference" :value="original.reference" />
        <Badge
          v-if="original"
          :variant="statusVariant(original.status)"
          data-testid="engagement-status"
        >
          {{ enumLabel(t, te, 'statuses', original.status) }}
        </Badge>
      </div>
      <p class="text-sm text-muted-foreground">{{ t('engagements.form.description') }}</p>
    </header>

    <Alert v-if="closed" role="status" data-testid="engagement-closed">
      <Lock />
      <AlertDescription>{{ t('engagements.form.closedReadOnly') }}</AlertDescription>
    </Alert>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="engagement-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <form class="grid min-w-0 gap-5" novalidate data-testid="engagement-form" @submit="saveOnly">
        <fieldset :disabled="closed" class="grid min-w-0 gap-5">
          <FormSection :title="t('engagements.form.sections.property')">
            <EngagementPropertyField
              :owner-id="ownerId"
              :locked="
                original
                  ? {
                      title: original.property_title || t('engagements.table.untitledProperty'),
                      location: engagementLocation(original),
                      ownerName: original.owner_name ?? '',
                    }
                  : undefined
              "
            />

            <FormField v-slot="{ componentField }" name="engagement_type">
              <FormItem>
                <FormLabel>{{ t('engagements.form.service') }}</FormLabel>
                <FormControl>
                  <RadioGroup
                    v-bind="componentField"
                    class="grid gap-2 sm:grid-cols-3"
                    :disabled="editing"
                    data-testid="engagement-type"
                  >
                    <Label
                      v-for="type in ENGAGEMENT_TYPES"
                      :key="type"
                      class="flex items-center gap-3 rounded-lg border p-3 font-normal transition-colors has-data-checked:border-primary has-data-checked:bg-primary/5"
                      :class="
                        editing
                          ? 'cursor-default opacity-70 has-data-checked:opacity-100'
                          : 'cursor-pointer hover:bg-muted/50'
                      "
                    >
                      <RadioGroupItem :value="type" :data-testid="`engagement-type-${type}`" />
                      <component
                        :is="SERVICE_ICONS[type]"
                        class="size-4 text-muted-foreground"
                        aria-hidden="true"
                      />
                      <span class="text-sm font-medium">{{ t(`engagements.types.${type}`) }}</span>
                    </Label>
                  </RadioGroup>
                </FormControl>
                <FormDescription v-if="editing">
                  {{ t('engagements.form.serviceLocked') }}
                </FormDescription>
                <FormMessage />
              </FormItem>
            </FormField>
          </FormSection>

          <FormSection :title="t('engagements.form.sections.dates')">
            <div class="grid gap-4 sm:grid-cols-2">
              <FormField v-slot="{ componentField }" name="start_date">
                <FormItem>
                  <FormLabel class="min-h-5">
                    {{ t('engagements.form.startDate') }}<span class="text-destructive">*</span>
                  </FormLabel>
                  <FormControl>
                    <DatePicker
                      aria-required="true"
                      data-testid="engagement-start"
                      :disabled="running"
                      v-bind="componentField"
                    />
                  </FormControl>
                  <FormDescription v-if="running">
                    {{ t('engagements.form.startLocked') }}
                  </FormDescription>
                  <FormDescription v-else-if="startsLater && canActivate">
                    {{ t('engagements.form.startsLater') }}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              </FormField>

              <div class="grid content-start gap-2">
                <FormField v-slot="{ componentField }" name="end_mode">
                  <!-- Label and choice share one row so both date pickers line up. -->
                  <FormItem
                    class="flex min-h-5 flex-wrap items-center justify-between gap-x-4 gap-y-2"
                  >
                    <FormLabel>{{ t('engagements.form.endDate') }}</FormLabel>
                    <FormControl>
                      <RadioGroup
                        v-bind="componentField"
                        class="flex w-auto flex-wrap gap-4"
                        data-testid="engagement-end-mode"
                      >
                        <Label class="flex cursor-pointer items-center gap-2 font-normal">
                          <RadioGroupItem value="open" data-testid="end-open" />
                          {{ t('engagements.form.openEnded') }}
                        </Label>
                        <Label class="flex cursor-pointer items-center gap-2 font-normal">
                          <RadioGroupItem value="date" data-testid="end-date-mode" />
                          {{ t('engagements.form.endsOn') }}
                        </Label>
                      </RadioGroup>
                    </FormControl>
                  </FormItem>
                </FormField>
                <FormField
                  v-if="values.end_mode === 'date'"
                  v-slot="{ componentField }"
                  name="end_date"
                >
                  <FormItem>
                    <FormLabel class="sr-only">{{ t('engagements.form.endDate') }}</FormLabel>
                    <FormControl>
                      <DatePicker
                        :min="values.start_date || undefined"
                        data-testid="engagement-end"
                        v-bind="componentField"
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                </FormField>
              </div>
            </div>
          </FormSection>

          <FormSection
            :title="t('engagements.form.sections.commission')"
            :description="t('engagements.form.commissionDescription')"
          >
            <EngagementCommissionFields
              :currency="agencyCurrency"
              :saved-type="savedCommissionType"
            />
            <FormField v-if="showEffectiveFrom" v-slot="{ componentField }" name="effective_from">
              <FormItem class="rounded-lg border border-notice-border bg-notice p-3">
                <FormLabel>{{ t('engagements.form.effectiveFrom') }}</FormLabel>
                <FormControl>
                  <DatePicker
                    class="sm:max-w-56"
                    data-testid="engagement-effective-from"
                    v-bind="componentField"
                  />
                </FormControl>
                <FormDescription class="text-foreground/80">
                  {{ t('engagements.form.effectiveFromHint') }}
                </FormDescription>
                <FormMessage />
              </FormItem>
            </FormField>
          </FormSection>

          <FormSection :title="t('engagements.form.sections.notes')">
            <FormField v-slot="{ componentField }" name="notes">
              <FormItem>
                <FormLabel class="sr-only">{{ t('engagements.form.sections.notes') }}</FormLabel>
                <FormControl>
                  <Textarea
                    rows="3"
                    :placeholder="t('engagements.form.notesPlaceholder')"
                    data-testid="engagement-notes"
                    v-bind="componentField"
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </FormSection>
        </fieldset>

        <div class="flex flex-wrap items-center justify-end gap-2">
          <Button variant="outline" class="rounded-full" as-child>
            <RouterLink :to="backTo">
              {{ t(closed ? 'engagements.form.back' : 'engagements.form.cancel') }}
            </RouterLink>
          </Button>
          <template v-if="!closed">
            <Button
              type="submit"
              :variant="canActivate ? 'outline' : 'default'"
              class="rounded-full"
              :disabled="busy"
              data-testid="engagement-save"
            >
              <Spinner v-if="isSubmitting && !canActivate" />
              {{ t(saveKey) }}
            </Button>
            <Button
              v-if="canActivate"
              type="button"
              class="rounded-full"
              :disabled="busy"
              data-testid="engagement-activate"
              @click="saveAndActivate"
            >
              <Spinner v-if="busy" />
              {{
                t(
                  startsLater
                    ? 'engagements.form.saveAndSchedule'
                    : 'engagements.form.saveAndActivate',
                )
              }}
            </Button>
          </template>
        </div>
      </form>

      <PropertyEngagementsCard :property-id="values.property_id ?? ''" :current-id="original?.id" />
    </div>

    <ReplaceActiveDialog
      :engagement="actions.replacing.value"
      :busy="!!actions.busyId.value"
      :error-key="actions.dialogError.value"
      @confirm="replaceConfirmed"
      @cancel="replaceDeclined"
    />
    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
