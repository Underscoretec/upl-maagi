<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { CircleAlert, CircleCheck, LinkIcon, LogOut } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import PasswordInput from '@/components/PasswordInput.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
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
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { isApiError } from '@/lib/api'
import { focusFirstError } from '@/lib/focusFirstError'
import { formatDate } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import * as authApi from '../api'
import AuthSection from '../components/AuthSection.vue'
import { authErrorKey } from '../errors'
import { acceptInvitationSchema, PASSWORD_MIN_LENGTH } from '../schemas'
import { useAuthStore } from '../store'

/**
 * The page behind the invitation email's link (/invitations/accept?token=).
 * Renter emails add ?lang= (the router applies it); team emails carry no language.
 *
 * GET /invitations/validate says who is invited, where and as what, and
 * whether the email already has an account:
 * - new account: names and a password, then POST /invitations/accept, which
 *   returns tokens; the session is completed with a refresh (roles, workspace);
 * - existing account: accept with the token alone (the backend adds the agency
 *   to the account), then sign in. The tokens that answer returns are not used:
 *   they may be for the person's other agency. An account without a usable
 *   password (requires_auth) is sent to set one.
 *
 * The backend answers 404 for an unknown token and 422 for one that expired,
 * was accepted or was revoked, with no code to tell those apart: the page says
 * the link can't be used any more and to ask for a new one.
 */
const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

// The token is a secret, so it leaves the address bar as soon as it is read.
// It is kept in this tab's history entry, which a reload gives back.
const TOKEN_STATE = 'invitationToken'
const storedToken: unknown = window.history.state?.[TOKEN_STATE]
const token = ref(typeof storedToken === 'string' ? storedToken : '')

watch(
  () => route.fullPath,
  async () => {
    if (route.name !== 'invitation-accept') return
    const { token: fromLink, ...query } = route.query
    if (typeof fromLink === 'string' && fromLink) {
      token.value = fromLink
      await router.replace({ query, hash: route.hash })
    }
    // A language switch makes a new history entry: the token has to follow.
    if (token.value) {
      window.history.replaceState({ ...window.history.state, [TOKEN_STATE]: token.value }, '')
    }
  },
  { immediate: true },
)

// The route is public, so the guard does not restore the session: do it here
// to notice a browser signed in as someone else.
const sessionChecked = ref(false)
onMounted(async () => {
  await auth.restore()
  sessionChecked.value = true
})

const invitation = useQuery({
  queryKey: computed(() => ['auth', 'invitation', token.value]),
  queryFn: ({ signal }) => authApi.validateInvitation(token.value, signal),
  enabled: computed(() => token.value !== ''),
  // The token is a secret: keep nothing once the page is left.
  staleTime: 0,
  gcTime: 0,
})

const details = computed(() => invitation.data.value)
/** The link stopped working while the page was open (accept answered 404 or 422). */
const usedUp = ref(false)
/** Joined with an existing account: sign in next (or set a password first). */
const joined = ref(false)
/** New account created, but the session could not be started: sign in next. */
const created = ref(false)
const errorKey = ref<string | null>(null)
const joining = ref(false)

const isLinkError = (error: unknown) =>
  isApiError(error) && error.status >= 400 && error.status < 500 && error.status !== 429

type View = 'loading' | 'error' | 'invalid' | 'other-account' | 'join' | 'signup' | 'done'
const view = computed<View>(() => {
  if (joined.value || created.value) return 'done'
  if (!token.value || usedUp.value) return 'invalid'
  if (invitation.isPending.value || !sessionChecked.value) return 'loading'
  if (invitation.isError.value) return isLinkError(invitation.error.value) ? 'invalid' : 'error'
  const invited = details.value
  if (!invited) return 'loading'
  const signedInAs = auth.user?.email
  if (signedInAs && signedInAs.toLowerCase() !== invited.email.toLowerCase()) return 'other-account'
  return invited.existing_user ? 'join' : 'signup'
})

const agency = computed(() => details.value?.organization_name || t('auth.invitation.anAgency'))
const role = computed(() => details.value?.role_name || details.value?.role || '')

const subtitle = computed(() => {
  const invited = details.value
  if (!invited) return ''
  return invited.inviter_name
    ? t('auth.invitation.invitedBy', {
        inviter: invited.inviter_name,
        agency: agency.value,
        role: role.value,
      })
    : t('auth.invitation.invited', { agency: agency.value, role: role.value })
})

const title = computed(() => {
  switch (view.value) {
    case 'loading':
    case 'error':
      return t('auth.invitation.title')
    case 'invalid':
      return t('auth.invitation.invalidTitle')
    case 'done':
      return t('auth.invitation.doneTitle', { agency: agency.value })
    default:
      return t('auth.invitation.joinTitle', { agency: agency.value })
  }
})

const showsInvitation = computed(() => ['other-account', 'join', 'signup'].includes(view.value))

const expires = computed(() =>
  details.value?.expires_at ? formatDate(details.value.expires_at, locale.value) : '',
)

function acceptErrorKey(error: unknown): string | null {
  if (isApiError(error)) {
    if (error.code === 'entitlement.quota_exceeded') return 'auth.invitation.errors.quota'
    if (error.status === 404 || error.status === 422) return null // the link is dead
    if (error.status === 400) return 'auth.invitation.errors.rejected'
  }
  return authErrorKey(error)
}

function onAcceptError(error: unknown) {
  const key = acceptErrorKey(error)
  if (key) errorKey.value = key
  else usedUp.value = true
}

// --- New account

const { handleSubmit, submitCount, isSubmitting, resetForm } = useForm({
  validationSchema: toTypedSchema(acceptInvitationSchema),
  initialValues: { firstName: '', lastName: '', password: '', confirmPassword: '' },
})

// Names the agency already knows (an invited owner) are filled in and locked,
// as before; with only one of the two, both stay editable.
const namesKnown = computed(
  () => !!(details.value?.first_name?.trim() && details.value.last_name?.trim()),
)

watch(
  details,
  (invited) => {
    if (!invited) return
    resetForm({
      values: {
        firstName: invited.first_name ?? '',
        lastName: invited.last_name ?? '',
        password: '',
        confirmPassword: '',
      },
    })
  },
  { immediate: true },
)

const signupForm = ref<HTMLFormElement | null>(null)

const onSignup = handleSubmit(
  async ({ firstName, lastName, password }) => {
    errorKey.value = null
    let refreshToken: string
    try {
      const accepted = await authApi.acceptInvitation({
        token: token.value,
        first_name: firstName,
        last_name: lastName,
        password,
      })
      refreshToken = accepted.refresh_token
    } catch (error) {
      onAcceptError(error)
      return
    }
    // The account exists from here on: whatever happens next, the person can sign in.
    const signedIn = await auth.startSession(refreshToken)
    const home = auth.homeRouteName
    if (signedIn && home) {
      await router.replace({ name: home, params: { locale: route.params.locale } })
    } else {
      created.value = true
    }
  },
  () => focusFirstError(signupForm.value),
)

// --- Existing account

async function join() {
  errorKey.value = null
  joining.value = true
  try {
    await authApi.acceptInvitation({ token: token.value })
    joined.value = true
  } catch (error) {
    onAcceptError(error)
  } finally {
    joining.value = false
  }
}

const needsPassword = computed(() => joined.value && details.value?.requires_auth === true)
const invitedEmail = computed(() => details.value?.email ?? '')

/** Sign in to the agency just joined: a session for another agency has to end first. */
async function goToSignIn() {
  if (auth.isAuthenticated) await auth.logout()
  await router.push({ name: 'login', state: { email: invitedEmail.value } })
}

async function signOut() {
  await auth.logout()
  // Signing out clears every cached query, this invitation's too: load it again.
  await invitation.refetch()
}
</script>

<template>
  <AuthSection :title="title" :description="showsInvitation ? subtitle : undefined">
    <!-- Loading: the session and the invitation. -->
    <div v-if="view === 'loading'" class="grid gap-3" aria-busy="true">
      <span class="sr-only" role="status">{{ t('auth.common.checkingLink') }}</span>
      <Skeleton class="h-4 w-3/4" />
      <Skeleton class="h-8 w-full" />
      <Skeleton class="h-8 w-full" />
    </div>

    <!-- Could not check the link (offline, server error). -->
    <div v-else-if="view === 'error'" class="grid gap-4" data-testid="invitation-load-error">
      <Alert variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(authErrorKey(invitation.error.value)) }}</AlertDescription>
      </Alert>
      <Button type="button" variant="outline" @click="invitation.refetch()">
        {{ t('auth.common.retry') }}
      </Button>
    </div>

    <!-- Unknown, expired, accepted or revoked. -->
    <div v-else-if="view === 'invalid'" class="grid gap-4" data-testid="invitation-invalid">
      <Alert>
        <LinkIcon />
        <AlertDescription>{{ t('auth.invitation.invalid') }}</AlertDescription>
      </Alert>
      <Button as-child variant="outline">
        <RouterLink :to="{ name: 'login' }">{{ t('auth.common.backToLogin') }}</RouterLink>
      </Button>
    </div>

    <!-- Accepted: sign in next, or set a password first. -->
    <div v-else-if="view === 'done'" class="grid gap-4" data-testid="invitation-done">
      <Alert role="status">
        <CircleCheck />
        <AlertDescription>
          {{
            t(
              needsPassword
                ? 'auth.invitation.doneSetPassword'
                : created
                  ? 'auth.invitation.doneCreated'
                  : 'auth.invitation.doneJoined',
              { agency },
            )
          }}
        </AlertDescription>
      </Alert>
      <Button v-if="needsPassword" as-child>
        <RouterLink
          :to="{ name: 'forgot-password', state: { email: invitedEmail } }"
          data-testid="invitation-set-password"
        >
          {{ t('auth.invitation.setPassword') }}
        </RouterLink>
      </Button>
      <Button v-else type="button" data-testid="invitation-sign-in" @click="goToSignIn">
        {{ t('auth.common.signIn') }}
      </Button>
    </div>

    <!-- This browser is signed in as someone else. -->
    <div
      v-else-if="view === 'other-account'"
      class="grid gap-4"
      data-testid="invitation-other-account"
    >
      <Alert>
        <LogOut />
        <AlertDescription>
          {{
            t('auth.invitation.otherAccount', {
              current: auth.user?.email ?? '',
              invited: invitedEmail,
            })
          }}
        </AlertDescription>
      </Alert>
      <Button type="button" data-testid="invitation-sign-out" @click="signOut">
        {{ t('auth.invitation.signOut') }}
      </Button>
    </div>

    <!-- Invitation to show: join with an existing account, or create one. -->
    <div v-else class="grid gap-4">
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="invitation-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <div class="grid gap-2">
        <Label for="invitation-email">{{ t('auth.invitation.email') }}</Label>
        <Input
          id="invitation-email"
          :model-value="invitedEmail"
          type="email"
          autocomplete="username"
          readonly
          class="bg-muted/50"
          data-testid="invitation-email"
        />
        <p v-if="expires" class="text-xs text-muted-foreground">
          {{ t('auth.invitation.expires', { date: expires }) }}
        </p>
      </div>

      <div v-if="view === 'join'" class="grid gap-4" data-testid="invitation-join">
        <p class="text-sm text-muted-foreground">{{ t('auth.invitation.existingAccount') }}</p>
        <Button
          type="button"
          :disabled="joining"
          data-testid="invitation-join-button"
          @click="join"
        >
          <Spinner v-if="joining" />
          {{ t(joining ? 'auth.invitation.joining' : 'auth.invitation.join', { agency }) }}
        </Button>
      </div>

      <form
        v-else
        ref="signupForm"
        class="grid gap-4"
        novalidate
        data-testid="invitation-signup"
        @submit="onSignup"
      >
        <div class="grid gap-4 sm:grid-cols-2">
          <FormField
            v-slot="{ componentField }"
            name="firstName"
            :validate-on-model-update="submitCount > 0"
          >
            <FormItem>
              <FormLabel>{{ t('auth.invitation.firstName') }}</FormLabel>
              <FormControl>
                <Input
                  autocomplete="given-name"
                  v-bind="componentField"
                  :readonly="namesKnown"
                  :class="namesKnown && 'bg-muted/50'"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField
            v-slot="{ componentField }"
            name="lastName"
            :validate-on-model-update="submitCount > 0"
          >
            <FormItem>
              <FormLabel>{{ t('auth.invitation.lastName') }}</FormLabel>
              <FormControl>
                <Input
                  autocomplete="family-name"
                  v-bind="componentField"
                  :readonly="namesKnown"
                  :class="namesKnown && 'bg-muted/50'"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField
          v-slot="{ componentField }"
          name="password"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('auth.common.newPassword') }}</FormLabel>
            <FormControl>
              <PasswordInput autocomplete="new-password" v-bind="componentField" />
            </FormControl>
            <FormDescription>
              {{ t('auth.common.passwordHint', { min: PASSWORD_MIN_LENGTH }) }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="confirmPassword"
          :validate-on-model-update="submitCount > 0"
        >
          <FormItem>
            <FormLabel>{{ t('auth.common.confirmPassword') }}</FormLabel>
            <FormControl>
              <PasswordInput autocomplete="new-password" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <Button type="submit" class="w-full" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t(isSubmitting ? 'auth.invitation.creating' : 'auth.invitation.create') }}
        </Button>
      </form>
    </div>
  </AuthSection>
</template>
