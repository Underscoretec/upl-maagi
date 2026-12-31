<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import PhoneInput from '@/components/PhoneInput.vue'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { phoneError } from '@/lib/phone'
import { toTypedSchema } from '@/lib/zodSchema'
import { SALUTATIONS } from '@/features/renters/types'
import { addLeaseParty, leaseKeys, listActiveRenters, updateLeaseParty } from '../api'
import { ADD_PARTY_ROLES } from '../create/options'
import type { ApiLeaseParty, ApiRenterOption } from '../types'

/**
 * Attaches a renter, or another person, to the lease, inside the Parties card.
 * With `party`, changes that one's role, share and notes; for a person who is not
 * a renter, also their title, name, phone and email.
 */
const props = defineProps<{ leaseId: string; taken: string[]; party?: ApiLeaseParty }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const V = 'leases.detail.partyList'
const who = shallowRef<'existing' | 'person'>('existing')
const editing = props.party
/** Editing someone who is not a renter: their own details can change. */
const editingPerson = !!editing && !editing.renter_id
const savedSalutation = SALUTATIONS.find((code) => code === editing?.salutation)
// A role the list lacks must not be silently swapped for another one.
const startRole = ADD_PARTY_ROLES.find((role) => role === editing?.role)

const schema = z
  .object({
    role: z.enum(ADD_PARTY_ROLES),
    renter_id: z.string(),
    salutation: z.enum(['none', ...SALUTATIONS]),
    full_name: z.string().max(200, { error: 'leases.form.validation.tooLong' }),
    phone: z.string(),
    email: z.string(),
    share: z.string().refine((v) => !v || (/^\d{1,3}$/.test(v.trim()) && Number(v) <= 100), {
      error: 'leases.form.validation.percent',
    }),
    notes: z.string().max(1000, { error: 'leases.form.validation.tooLong' }),
  })
  .superRefine((v, ctx) => {
    const issue = (path: string, message: string) =>
      ctx.addIssue({ code: 'custom', path: [path], message })
    if (editing) {
      // PATCH cannot clear a share, so an empty box would silently keep it.
      if (editing.responsible_share != null && !v.share.trim())
        issue('share', 'leases.form.validation.percent')
      if (!editingPerson) return
      // A number or email saved before today's rules must not block other changes.
      personIssues(v, issue, editing.phone ?? '', editing.email ?? '')
      return
    }
    if (who.value === 'existing') {
      if (!v.renter_id) issue('renter_id', 'leases.form.validation.partyRequired')
      return
    }
    personIssues(v, issue, '', '')
  })

function personIssues(
  v: { full_name: string; phone: string; email: string },
  issue: (path: string, message: string) => void,
  savedPhone: string,
  savedEmail: string,
) {
  if (!v.full_name.trim()) issue('full_name', `${V}.errors.nameRequired`)
  const phone = v.phone === savedPhone ? undefined : phoneError(v.phone)
  if (phone) issue('phone', phone)
  if (v.email !== savedEmail && v.email.trim() && !z.email().safeParse(v.email.trim()).success)
    issue('email', 'leases.form.validation.emailInvalid')
}

const { handleSubmit, isSubmitting, setFieldValue, values } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: {
    role: editing ? (startRole ?? '') : 'occupant',
    renter_id: '',
    salutation: savedSalutation ?? 'none',
    full_name: editing?.full_name ?? '',
    phone: editing?.phone ?? '',
    email: editing?.email ?? '',
    share: editing?.responsible_share?.toString() ?? '',
    notes: editing?.notes ?? '',
  },
  keepValuesOnUnmount: true,
})

// Who owes the rent must be a renter record (lease_party.go RequiresRenter), else the
// server answers rental.lease.party_invalid.
const RENTER_ONLY_ROLES: readonly string[] = ['primary_renter', 'co_renter']
const roles = ADD_PARTY_ROLES.filter((role) => !editingPerson || !RENTER_ONLY_ROLES.includes(role))
const renterOnly = computed(() => RENTER_ONLY_ROLES.includes(values.role ?? ''))
watch(renterOnly, (only) => {
  if (only) who.value = 'existing'
})

const search = ref('')
const term = refDebounced(search, 300)
const chosen = shallowRef<ApiRenterOption | null>(null)
const renters = useQuery({
  queryKey: computed(() => ['renters', 'party-options', term.value.trim()] as const),
  queryFn: ({ signal }) => listActiveRenters(term.value.trim(), signal),
  enabled: computed(() => !!term.value.trim() && !chosen.value),
})
const results = computed(() =>
  (renters.data.value?.items ?? []).filter((r) => !props.taken.includes(r.id)),
)
const name = (r: ApiRenterOption) =>
  r.company_name ||
  r.full_name ||
  [r.first_name, r.last_name].filter(Boolean).join(' ') ||
  r.email ||
  r.renter_code ||
  r.id

function choose(renter: ApiRenterOption | null) {
  chosen.value = renter
  setFieldValue('renter_id', renter?.id ?? '')
}

const errorKey = shallowRef<string | null>(null)
function errorKeyOf(error: unknown) {
  if (!isApiError(error)) return `${V}.errors.generic`
  if (error.status === 409) return `${V}.errors.already`
  if (error.status === 400) return `${V}.errors.rejected`
  if (error.status === 403) return `${V}.errors.forbidden`
  if (error.code === 'network_error') return `${V}.errors.network`
  return `${V}.errors.generic`
}

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  const person =
    who.value === 'existing'
      ? { renter_id: v.renter_id }
      : {
          full_name: v.full_name.trim(),
          ...(v.phone.trim() ? { phone: v.phone.trim() } : {}),
          ...(v.email.trim() ? { email: v.email.trim() } : {}),
          ...(v.salutation !== 'none' ? { salutation: v.salutation } : {}),
        }
  const share = v.share.trim() ? { responsible_share: Number(v.share) } : {}
  try {
    if (editing) {
      await updateLeaseParty(props.leaseId, editing.id, {
        role: v.role,
        notes: v.notes.trim(),
        ...share,
        ...(editingPerson
          ? {
              salutation: v.salutation === 'none' ? '' : v.salutation,
              full_name: v.full_name.trim(),
              phone: v.phone.trim(),
              email: v.email.trim(),
            }
          : {}),
      })
      toast.success(t(`${V}.updated`), { testId: 'lease-party-updated' })
    } else {
      await addLeaseParty(props.leaseId, {
        ...person,
        role: v.role,
        ...share,
        ...(v.notes.trim() ? { notes: v.notes.trim() } : {}),
      })
      toast.success(t(`${V}.added`), { testId: 'lease-party-added' })
    }
    emit('close')
  } catch (error) {
    errorKey.value = errorKeyOf(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})
</script>

<template>
  <form
    class="grid items-start gap-4 border-t pt-4 sm:grid-cols-2"
    novalidate
    data-testid="lease-party-form"
    @submit="submit"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" class="sm:col-span-2">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <FormField v-slot="{ componentField }" name="role">
      <FormItem>
        <FormLabel>{{ t('leases.form.parties.role') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem v-for="role in roles" :key="role" :value="role">
              {{ t(`${V}.roles.${role}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
        <FormMessage />
      </FormItem>
    </FormField>

    <fieldset v-if="!editing" class="grid gap-2">
      <legend class="mb-2 text-sm font-medium">{{ t(`${V}.who`) }}</legend>
      <div class="grid grid-cols-2 gap-2">
        <Button
          v-for="option in ['existing', 'person'] as const"
          :key="option"
          type="button"
          variant="outline"
          :class="who === option && 'border-primary bg-primary/5 text-primary'"
          :aria-pressed="who === option"
          :disabled="option === 'person' && renterOnly"
          :data-testid="`lease-party-who-${option}`"
          @click="who = option"
        >
          {{ t(`${V}.${option === 'existing' ? 'existing' : 'another'}`) }}
        </Button>
      </div>
      <p v-if="renterOnly" class="text-sm text-muted-foreground">{{ t(`${V}.renterOnly`) }}</p>
    </fieldset>

    <FormField v-if="!editing && who === 'existing'" name="renter_id">
      <FormItem class="sm:col-span-2">
        <FormLabel class="sr-only">{{ t('leases.form.parties.person') }}</FormLabel>
        <div v-if="chosen" class="flex items-center justify-between gap-2 rounded-sm border p-2">
          <span class="truncate font-medium">{{ name(chosen) }}</span>
          <Button type="button" variant="ghost" size="sm" @click="choose(null)">
            {{ t(`${V}.changePerson`) }}
          </Button>
        </div>
        <template v-else>
          <FormControl>
            <Input
              v-model="search"
              type="search"
              autocomplete="off"
              :placeholder="t(`${V}.search`)"
              data-testid="lease-party-search"
            />
          </FormControl>
          <p v-if="renters.isError.value" class="text-destructive" role="alert">
            {{ t(`${V}.errors.renters`) }}
          </p>
          <p
            v-else-if="term.trim() && renters.isSuccess.value && !results.length"
            class="text-muted-foreground"
          >
            {{ t(`${V}.noResults`) }}
          </p>
          <ul
            v-else-if="results.length"
            class="max-h-48 divide-y overflow-y-auto rounded-sm border"
          >
            <li v-for="r in results" :key="r.id">
              <Button
                type="button"
                variant="ghost"
                class="h-auto w-full justify-start py-2"
                data-testid="lease-party-result"
                @click="choose(r)"
              >
                <span class="truncate">{{ name(r) }}</span>
                <span class="truncate text-muted-foreground">{{ r.email || r.phone }}</span>
              </Button>
            </li>
          </ul>
        </template>
        <FormMessage />
      </FormItem>
    </FormField>

    <template v-if="editingPerson || (!editing && who === 'person')">
      <div class="grid grid-cols-[8rem_1fr] items-start gap-2">
        <FormField v-slot="{ componentField }" name="salutation">
          <FormItem>
            <FormLabel>{{ t(`${V}.salutation`) }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem value="none">{{ t(`${V}.noSalutation`) }}</SelectItem>
                <SelectItem v-for="code in SALUTATIONS" :key="code" :value="code">
                  {{ t(`renters.salutations.${code}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="full_name">
          <FormItem>
            <FormLabel> {{ t(`${V}.fullName`) }}<span class="text-destructive">*</span> </FormLabel>
            <FormControl>
              <Input autocomplete="off" data-testid="lease-party-name" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
      <FormField v-slot="{ componentField }" name="phone">
        <FormItem>
          <FormLabel>{{ t(`${V}.phone`) }}</FormLabel>
          <FormControl>
            <PhoneInput data-testid="lease-party-phone" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="email">
        <FormItem>
          <FormLabel>{{ t(`${V}.email`) }}</FormLabel>
          <FormControl>
            <Input
              type="email"
              autocomplete="off"
              data-testid="lease-party-email"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <div class="hidden sm:block" />
    </template>

    <FormField v-slot="{ componentField }" name="share">
      <FormItem>
        <FormLabel>{{ t(`${V}.share`) }}</FormLabel>
        <FormControl>
          <Input
            inputmode="numeric"
            autocomplete="off"
            data-testid="lease-party-share"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
    <FormField v-slot="{ componentField }" name="notes">
      <FormItem>
        <FormLabel>{{ t(`${V}.notes`) }}</FormLabel>
        <FormControl>
          <Input autocomplete="off" data-testid="lease-party-notes" v-bind="componentField" />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <div class="flex gap-2 sm:col-span-2">
      <Button type="submit" :disabled="isSubmitting" data-testid="lease-party-save">
        <Spinner v-if="isSubmitting" />
        {{ t(`${V}.save`) }}
      </Button>
      <Button type="button" variant="secondary" :disabled="isSubmitting" @click="emit('close')">
        {{ t('common.cancel') }}
      </Button>
    </div>
  </form>
</template>
