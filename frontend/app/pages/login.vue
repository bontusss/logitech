<script setup lang="ts">
import type { LoginResponse, TwoFactorChallenge } from '~/types/auth'
import { isTwoFactorChallenge } from '~/composables/useAuth'

definePageMeta({ layout: 'auth' })
useSeoMeta({ title: 'Sign in', description: 'Sign in to BOL to book, pay and track your goods from one place.' })
useState<'sender' | 'company'>('auth-audience').value = 'sender'

const route = useRoute()
const { login, resendLoginCode, verifyLoginCode } = useAuth()

const email = ref('')
const password = ref('')
const error = ref('')
const pending = ref(false)
const turnstileToken = ref('')
const turnstile = ref<{ reset: () => void } | null>(null)
const challenge = ref<TwoFactorChallenge | null>(null)
const otp = ref('')
const otpError = ref('')
const verifying = ref(false)
const resendBusy = ref(false)
const resendNotice = ref('')
const useRecoveryCode = ref(false)
const resendIn = ref(0)
let resendTimer: ReturnType<typeof setInterval> | null = null

const nextTarget = computed(() =>
  typeof route.query.next === 'string' ? route.query.next : '/dashboard',
)

// Google sign-in for provider accounts returns here with a pending challenge.
onMounted(() => {
  const id = route.query.challenge
  const method = route.query.method
  if (typeof id === 'string' && id && (method === 'email' || method === 'totp')) {
    challenge.value = { two_factor_required: true, challenge_id: id, method }
    useRecoveryCode.value = false
    if (method === 'email') startResendCooldown()
  }
})

const googleError = computed(() => {
  const code = route.query.google_error
  if (typeof code !== 'string') return ''
  const messages: Record<string, string> = {
    admin_blocked: 'Administrator accounts must sign in with email and password.',
    no_account: 'No BOL account uses that Google email. Create an account first.',
    email_exists: 'An account with that email already exists. Sign in with your existing method.',
    suspended: 'This account is suspended. Contact support if you need help.',
    cancelled: 'Google sign-in was cancelled. Try again or use your password.',
    not_configured: 'Google sign-in is not configured yet.',
    state: 'That Google sign-in attempt expired. Please try again.',
    google_failed: 'Could not sign in with Google. Please try again.',
  }
  return messages[code] ?? 'Could not sign in with Google. Please try again.'
})

async function finishSignIn(session: LoginResponse) {
  if (session.user.platform_role) {
    await navigateTo('/admin')
    return
  }
  await navigateTo(nextTarget.value)
}

async function submit() {
  error.value = ''
  pending.value = true
  try {
    const result = await login(email.value, password.value, turnstileToken.value)
    if (isTwoFactorChallenge(result)) {
      challenge.value = result
      otp.value = result.dev_code ?? ''
      useRecoveryCode.value = false
      if (result.method === 'email') startResendCooldown()
      return
    }
    await finishSignIn(result)
  } catch (err) {
    turnstile.value?.reset()
    error.value = apiErrorMessage(err, 'Email or password is incorrect.')
  } finally {
    pending.value = false
  }
}

async function submitOtp() {
  if (!challenge.value) return
  otpError.value = ''
  verifying.value = true
  try {
    const session = await verifyLoginCode(challenge.value.challenge_id, otp.value.trim())
    await finishSignIn(session)
  } catch (err) {
    otpError.value = apiErrorMessage(err, 'That code is incorrect. Check it and try again.')
  } finally {
    verifying.value = false
  }
}

function startResendCooldown() {
  resendIn.value = 60
  if (resendTimer) clearInterval(resendTimer)
  resendTimer = setInterval(() => {
    resendIn.value -= 1
    if (resendIn.value <= 0) {
      if (resendTimer) clearInterval(resendTimer)
      resendTimer = null
      resendIn.value = 0
    }
  }, 1000)
}

onUnmounted(() => {
  if (resendTimer) clearInterval(resendTimer)
})

async function resendCode() {
  if (!challenge.value || resendBusy.value || resendIn.value > 0) return
  otpError.value = ''
  resendNotice.value = ''
  resendBusy.value = true
  try {
    const next = await resendLoginCode(challenge.value.challenge_id)
    challenge.value = next
    otp.value = next.dev_code ?? ''
    resendNotice.value = 'A new code is on its way to your email.'
    startResendCooldown()
  } catch (err) {
    otpError.value = apiErrorMessage(err, 'Could not resend the code. Try again in a moment.')
  } finally {
    resendBusy.value = false
  }
}

function backToPassword() {
  challenge.value = null
  otp.value = ''
  otpError.value = ''
  resendNotice.value = ''
  useRecoveryCode.value = false
  resendIn.value = 0
  if (resendTimer) {
    clearInterval(resendTimer)
    resendTimer = null
  }
}
</script>

<template>
  <div>
    <div v-if="challenge">
      <h1 class="text-[1.9rem] leading-[1.1] sm:text-[2.05rem]">
        Enter your sign-in code
      </h1>
      <p class="mt-2.5 text-[15.5px] leading-relaxed text-ink-900/70">
        {{ challenge.method === 'email'
          ? (email ? `We emailed a 6-digit code to ${email}.` : 'We emailed a 6-digit code to your account email.')
          : (useRecoveryCode
            ? 'Enter one of the recovery codes you saved when you set up two-factor authentication.'
            : 'Open your authenticator app and enter the 6-digit code for BOL.') }}
      </p>

      <p
        v-if="challenge.dev_code"
        class="mt-4 rounded-lg border border-accent-200 bg-accent-50 px-3 py-2 text-[13px] text-accent-800 dark:border-accent-400/25 dark:bg-accent-400/10 dark:text-accent-200"
      >
        Development code: <strong class="tracking-[0.2em]">{{ challenge.dev_code }}</strong>
      </p>

      <form class="mt-5 space-y-4" @submit.prevent="submitOtp">
        <label class="block">
          <span class="mb-1.5 block text-[13px] font-semibold text-ink-900">
            {{ useRecoveryCode ? 'Recovery code' : '6-digit code' }}
          </span>
          <input
            v-model="otp"
            :inputmode="useRecoveryCode ? 'text' : 'numeric'"
            autocomplete="one-time-code"
            autocapitalize="characters"
            spellcheck="false"
            :maxlength="useRecoveryCode ? 9 : 6"
            :pattern="useRecoveryCode ? '[A-Za-z0-9-]{8,9}' : '[0-9]{6}'"
            required
            :placeholder="useRecoveryCode ? 'ABCD-EFGH' : '000000'"
            class="min-h-12 w-full rounded-xl border border-ink-900/15 bg-canvas px-3 py-2.5 text-center text-[22px] font-semibold tracking-[0.35em] focus:border-accent-600 focus:bg-surface dark:border-white/15"
          />
        </label>

        <p v-if="otpError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200">
          {{ otpError }}
        </p>
        <p v-else-if="resendNotice" class="rounded-lg border border-success-200 bg-success-50 px-3 py-2.5 text-[13px] text-success-700 dark:border-success-500/20 dark:bg-success-500/10 dark:text-success-200">
          {{ resendNotice }}
        </p>

        <SubmitButton class="auth-pill" :pending="verifying" label="Verify code" pending-label="Verifying…" />

        <button
          v-if="challenge.method === 'email'"
          type="button"
          :disabled="resendBusy || resendIn > 0"
          class="min-h-11 w-full text-center text-[13px] font-medium text-ink-900/70 transition hover:text-ink-900 disabled:opacity-50"
          @click="resendCode"
        >
          {{ resendIn > 0 ? `Resend code in ${resendIn}s` : (resendBusy ? 'Sending a new code…' : 'Resend code') }}
        </button>

        <button
          v-if="challenge.method === 'totp'"
          type="button"
          class="min-h-11 w-full text-center text-[13px] font-medium text-brand-700 underline underline-offset-2 transition hover:text-brand-600 dark:text-brand-200"
          @click="useRecoveryCode = !useRecoveryCode; otp = ''; otpError = ''"
        >
          {{ useRecoveryCode ? 'Use authenticator code instead' : 'Use a recovery code instead' }}
        </button>
      </form>

      <button
        type="button"
        class="mt-5 inline-flex min-h-11 items-center text-[13.5px] font-medium text-ink-900/70 hover:text-ink-900"
        @click="backToPassword"
      >
        Use a different account
      </button>
    </div>

    <div v-else>
    <h1 class="text-[1.9rem] leading-[1.1] sm:text-[2.05rem]">
      Sign in to BOL
    </h1>
    <p class="mt-2.5 text-[15.5px] leading-relaxed text-ink-900/70">
      Book, pay and track your goods from one place.
    </p>

    <p
      v-if="googleError"
      role="alert"
      class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200"
    >
      {{ googleError }}
    </p>

    <div class="mt-5">
      <GoogleAuthButton class="auth-pill" intent="login" :next="nextTarget" />
      <div class="my-4 flex items-center gap-3">
        <span class="h-px flex-1 bg-ink-900/10" />
        <span class="text-[13px] text-ink-900/65">or with email</span>
        <span class="h-px flex-1 bg-ink-900/10" />
      </div>
    </div>

    <form class="space-y-4" @submit.prevent="submit">
      <FormTextField
        v-model="email"
        label="Email address"
        type="email"
        autocomplete="email"
        placeholder="you@company.com"
        required
      />

      <label class="block">
        <span class="mb-1.5 flex items-center justify-between text-[13px] font-semibold text-ink-900">
          Password
          <NuxtLink to="/forgot-password" class="font-normal text-brand-700 underline underline-offset-2 hover:text-brand-600 dark:text-brand-200">
            Forgot password?
          </NuxtLink>
        </span>
        <PasswordInput
          v-model="password"
          required
          autocomplete="current-password"
          placeholder="Your password"
        />
      </label>

      <TurnstileWidget ref="turnstile" v-model="turnstileToken" action="login" />

      <p v-if="error" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200">
        {{ error }}
      </p>

      <SubmitButton class="auth-pill" :pending="pending" label="Sign in" pending-label="Signing in…" />
    </form>

    <p class="mt-6 text-center text-[14px] font-medium text-ink-900/70">
      New to BOL?
      <NuxtLink to="/register" class="font-semibold text-brand-700 underline underline-offset-2 hover:text-brand-600 dark:text-brand-200">
        Create an account
      </NuxtLink>
    </p>
    </div>
  </div>
</template>
