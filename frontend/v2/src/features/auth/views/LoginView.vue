<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { CircleAlert, Info } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { isApiError } from '@/lib/api'
import { safeRedirect } from '@/lib/safeRedirect'
import * as authApi from '../api'
import AuthSection from '../components/AuthSection.vue'
import LoginAgencyStep from '../components/LoginAgencyStep.vue'
import LoginIdentifierStep from '../components/LoginIdentifierStep.vue'
import LoginPasswordStep from '../components/LoginPasswordStep.vue'
import { authErrorKey } from '../errors'
import { isEmail } from '../schemas'
import { useAuthStore } from '../store'
import type { ApiTenantOption } from '../types'

/**
 * Sign-in: email → (agency) → password → the user's workspace.
 *
 * POST /auth/discover tells us which methods the identifier has and, for an
 * email in several agencies, lists them so the agency is chosen before the
 * password. If it is not chosen then, login answers 409 and we ask after.
 * Only password sign-in exists in this step; SMS code, magic link and passkey
 * come next.
 */
type Step = 'identifier' | 'agency' | 'password' | 'unsupported'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const step = ref<Step>('identifier')
// Pages that send people here (invitation accepted, password changed) pass the
// email in history state, never in the URL.
const passedEmail: unknown = history.state?.email
const identifier = ref(typeof passedEmail === 'string' && isEmail(passedEmail) ? passedEmail : '')
const agencies = shallowRef<ApiTenantOption[]>([])
const agency = shallowRef<ApiTenantOption | null>(null)
/** Kept only while the agency is being chosen after a 409, then dropped. */
let pendingPassword: string | null = null

const busy = ref(false)
const busyAgencyId = ref<string | null>(null)
const errorKey = ref<string | null>(null)
const unsupportedKey = ref('auth.unsupported.phone')

/** Why the user landed here, set by the router (session expired, no workspace). */
const noticeKey = computed(() => {
  const reason = route.query.reason
  if (reason === 'expired') return 'auth.notice.expired'
  if (reason === 'no_workspace') return 'auth.errors.no_workspace'
  return null
})

const descriptionKey = computed(
  () =>
    ({
      identifier: 'auth.login.descriptionIdentifier',
      agency: 'auth.login.descriptionAgency',
      password: 'auth.login.descriptionPassword',
      unsupported: 'auth.login.descriptionIdentifier',
    })[step.value],
)

function goTo(next: Step) {
  errorKey.value = null
  step.value = next
}

function restart() {
  pendingPassword = null
  agency.value = null
  agencies.value = []
  goTo('identifier')
}

async function onIdentifier(value: string) {
  identifier.value = value
  agency.value = null
  pendingPassword = null
  errorKey.value = null
  busy.value = true
  try {
    const found = await authApi.discover(value)
    const password = found.available_methods.some((m) => m.method === 'password' && m.enabled)
    if (!password || !isEmail(value)) {
      // The login API takes an email and password only.
      unsupportedKey.value = isEmail(value)
        ? 'auth.unsupported.noPassword'
        : 'auth.unsupported.phone'
      goTo('unsupported')
    } else if ((found.tenants?.length ?? 0) > 1) {
      agencies.value = found.tenants ?? []
      goTo('agency')
    } else {
      goTo('password')
    }
  } catch (error) {
    // Discovery only improves the flow: unless we are offline, carry on with a password.
    if (isApiError(error) && error.code === 'network_error') {
      errorKey.value = authErrorKey(error)
    } else if (isEmail(value)) {
      goTo('password')
    } else {
      unsupportedKey.value = 'auth.unsupported.phone'
      goTo('unsupported')
    }
  } finally {
    busy.value = false
  }
}

async function signIn(password: string, chosen: ApiTenantOption | null) {
  errorKey.value = null
  const outcome = await auth.login({
    email: identifier.value,
    password,
    ...(chosen ? { tenant_id: chosen.tenant_id } : {}),
  })

  if (outcome.status === 'select_agency') {
    if (outcome.agencies.length === 0) {
      errorKey.value = 'auth.errors.no_workspace'
      return
    }
    pendingPassword = password
    agencies.value = outcome.agencies
    goTo('agency')
    return
  }

  pendingPassword = null
  const home = auth.homeRouteName
  if (!home) {
    // Signed in, but the account maps to no workspace we know.
    await auth.logout()
    errorKey.value = 'auth.errors.no_workspace'
    goTo(chosen && agencies.value.length > 1 ? 'agency' : 'password')
    return
  }
  const target = safeRedirect(router, route.query.redirect) ?? {
    name: home,
    params: { locale: route.params.locale },
  }
  await router.replace(target)
}

async function onPassword(password: string) {
  busy.value = true
  try {
    await signIn(password, agency.value)
  } catch (error) {
    errorKey.value = authErrorKey(error)
  } finally {
    busy.value = false
  }
}

async function onAgency(chosen: ApiTenantOption) {
  agency.value = chosen
  // Chosen before the password (from discovery): ask for it now.
  if (pendingPassword === null) {
    goTo('password')
    return
  }
  busyAgencyId.value = chosen.tenant_id
  try {
    await signIn(pendingPassword, chosen)
  } catch (error) {
    // A wrong password can't be fixed on this step: go back and ask again.
    if (isApiError(error) && error.code === 'invalid_credentials') {
      pendingPassword = null
      goTo('password')
    }
    errorKey.value = authErrorKey(error)
  } finally {
    busyAgencyId.value = null
  }
}
</script>

<template>
  <AuthSection
    :title="t(step === 'agency' ? 'auth.login.agencyTitle' : 'auth.login.title')"
    :description="t(descriptionKey)"
  >
    <div class="grid gap-4">
      <Alert v-if="noticeKey && step === 'identifier' && !errorKey" data-testid="login-notice">
        <Info />
        <AlertDescription>{{ t(noticeKey) }}</AlertDescription>
      </Alert>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="login-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <LoginIdentifierStep
        v-if="step === 'identifier'"
        :initial-identifier="identifier"
        :busy="busy"
        @submit="onIdentifier"
      />

      <LoginAgencyStep
        v-else-if="step === 'agency'"
        :agencies="agencies"
        :busy-id="busyAgencyId"
        @select="onAgency"
        @back="restart"
      />

      <LoginPasswordStep
        v-else-if="step === 'password'"
        :identifier="identifier"
        :agency-name="agency?.tenant_name"
        :busy="busy"
        @submit="onPassword"
        @back="restart"
      />

      <div v-else class="grid gap-4" data-testid="login-unsupported">
        <Alert>
          <Info />
          <AlertDescription>{{ t(unsupportedKey) }}</AlertDescription>
        </Alert>
        <Button type="button" variant="outline" @click="restart">
          {{ t('auth.login.back') }}
        </Button>
      </div>
    </div>
  </AuthSection>
</template>
