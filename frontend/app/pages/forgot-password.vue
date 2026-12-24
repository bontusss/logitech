<script setup lang="ts">
import { ArrowLeft, ArrowRight, CheckCircle2, KeyRound } from 'lucide-vue-next'

definePageMeta({ layout: 'auth' })
useSeoMeta({ title: 'Reset password' })

const route = useRoute()
const { api } = useApi()

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))
const email = ref('')
const password = ref('')
const error = ref('')
const message = ref('')
const devToken = ref('')
const pending = ref(false)
const done = ref(false)
const turnstileToken = ref('')
const turnstile = ref<{ reset: () => void } | null>(null)

async function requestReset() {
  error.value = ''
  message.value = ''
  pending.value = true
  try {
    const response = await api<{ message: string; dev_reset_token?: string }>('/auth/forgot-password', {
      method: 'POST',
      headers: { 'X-Turnstile-Token': turnstileToken.value },
      body: { email: email.value },
    })
    message.value = response.message
    devToken.value = response.dev_reset_token ?? ''
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not request a reset link.')
  } finally {
    turnstile.value?.reset()
    pending.value = false
  }
}

async function resetPassword() {
  error.value = ''
  pending.value = true
  try {
    await api('/auth/reset-password', {
      method: 'POST',
      body: { token: token.value, password: password.value },
    })
    done.value = true
  } catch (err) {
    error.value = apiErrorMessage(err, 'This reset link is invalid or has expired.')
  } finally {
    pending.value = false
  }
}

const inputClass =
  'min-h-11 w-full rounded-xl border border-ink-900/15 bg-canvas px-3.5 py-2.5 text-[15px] text-ink-900 transition placeholder:text-ink-900/50 hover:border-ink-900/30 focus:border-accent-600 focus:bg-surface dark:border-white/15 dark:placeholder:text-white/50'
</script>

<template>
  <div>
    <NuxtLink to="/login" class="inline-flex min-h-11 items-center gap-1.5 text-[14px] font-semibold text-ink-900/70 transition hover:text-ink-900">
      <ArrowLeft :size="14" />
      Back to sign in
    </NuxtLink>

    <template v-if="done">
      <div class="mt-6 flex size-11 items-center justify-center rounded-xl bg-success-50 text-success-700 dark:bg-success-500/10">
        <CheckCircle2 :size="21" />
      </div>
      <h1 class="mt-4 text-[1.7rem] font-semibold tracking-[-0.02em]">Password updated</h1>
      <p class="mt-3 text-[15px] leading-relaxed text-ink-900/70">
        Your password has been reset and existing sessions were signed out.
      </p>
      <AppButton to="/login" class="mt-6">
        Sign in
        <ArrowRight :size="15" />
      </AppButton>
    </template>

    <template v-else-if="token">
      <div class="mt-6 flex size-11 items-center justify-center rounded-xl bg-brand-50 text-brand-700 dark:bg-white/5 dark:text-brand-200">
        <KeyRound :size="19" />
      </div>
      <h1 class="mt-4 text-[1.7rem] font-semibold tracking-[-0.02em]">Choose a new password</h1>
      <p class="mt-3 text-[15px] leading-relaxed text-ink-900/70">
        Use at least 8 characters. Resetting will sign out your other sessions.
      </p>

      <form class="mt-6 space-y-4" @submit.prevent="resetPassword">
        <label class="block">
          <span class="mb-1.5 block text-[13px] font-semibold text-ink-900">New password</span>
          <PasswordInput v-model="password" required :minlength="8" autocomplete="new-password" :input-class="inputClass" placeholder="At least 8 characters" />
        </label>

        <p v-if="error" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200">
          {{ error }}
        </p>

        <button
          type="submit"
          :disabled="pending"
          class="flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-3 text-[15px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {{ pending ? 'Saving…' : 'Set new password' }}
        </button>
      </form>
    </template>

    <template v-else>
      <div class="mt-6 flex size-11 items-center justify-center rounded-xl bg-brand-50 text-brand-700 dark:bg-white/5 dark:text-brand-200">
        <KeyRound :size="19" />
      </div>
      <h1 class="mt-4 text-[1.7rem] font-semibold tracking-[-0.02em]">Reset your password</h1>
      <p class="mt-3 text-[15px] leading-relaxed text-ink-900/70">
        Enter the email on your account and we will send a reset link.
      </p>

      <form class="mt-6 space-y-4" @submit.prevent="requestReset">
        <label class="block">
          <span class="mb-1.5 block text-[13px] font-semibold text-ink-900">Email address</span>
          <input v-model="email" type="email" required autocomplete="email" :class="inputClass" placeholder="you@company.com" />
        </label>

        <TurnstileWidget ref="turnstile" v-model="turnstileToken" action="forgot_password" />

        <p v-if="error" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200">
          {{ error }}
        </p>
        <p v-if="message" role="status" class="rounded-lg border border-brand-200 bg-brand-50 px-3 py-2.5 text-[13px] text-brand-700 dark:border-brand-400/25 dark:bg-brand-400/10 dark:text-brand-200">
          {{ message }}
          <NuxtLink
            v-if="devToken"
            :to="`/forgot-password?token=${devToken}`"
            class="mt-1 block font-semibold underline underline-offset-2"
          >
            Development shortcut: open reset link
          </NuxtLink>
        </p>

        <button
          type="submit"
          :disabled="pending"
          class="flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-3 text-[15px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {{ pending ? 'Sending…' : 'Send reset link' }}
          <ArrowRight v-if="!pending" :size="15" />
        </button>
      </form>
    </template>
  </div>
</template>
