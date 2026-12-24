<script setup lang="ts">
import { CircleAlert, ShieldCheck } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Security settings', robots: 'noindex' })

const { user } = useAuth()
const { settings, loading, saving, loadError, formError, savedMessage, load, save } =
  usePlatformSettings()

const turnstileEnabled = ref(true)
const providerLoginOtpEnabled = ref(true)

const canEdit = computed(() => user.value?.platform_role !== 'support')

watch(settings, (value) => {
  if (!value) return
  turnstileEnabled.value = value.turnstile_enabled !== false
  providerLoginOtpEnabled.value = value.provider_login_otp_enabled !== false
})

async function submit() {
  await save({
    turnstile_enabled: turnstileEnabled.value,
    provider_login_otp_enabled: providerLoginOtpEnabled.value,
  })
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <section class="dash-hero relative isolate overflow-hidden rounded-xl border p-5 sm:p-6">
      <div class="max-w-[65ch]">
        <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
          Security
        </h1>
        <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
          Set the bot check on sign-in, sign-up and password reset pages.
        </p>
      </div>
    </section>

    <p
      v-if="loadError"
      role="alert"
      class="mt-4 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
    >
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ loadError }}
    </p>

    <div v-if="loading" class="mt-6 flex items-center gap-2 text-[13px] text-ink-900/40">
      <BolLoader :size="16" /> Loading platform settings…
    </div>

    <section v-else-if="!loadError" class="dash-panel mt-4 max-w-[640px] rounded-xl border p-5">
      <div class="flex items-center gap-2.5">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
          <ShieldCheck :size="15" />
        </span>
        <div>
          <h2 class="text-[14px] font-semibold">Security</h2>
          <p class="text-[11.5px] text-ink-900/45">
            Last saved {{ formatPlatformSettingsDate(settings?.updated_at ?? null) }}
          </p>
        </div>
      </div>

      <p v-if="!canEdit" class="mt-3 text-[12px] leading-relaxed text-ink-900/55">
        Support accounts have read-only access. Ask an admin to change these values.
      </p>

      <form class="mt-5 space-y-5" @submit.prevent="submit">
        <label class="flex cursor-pointer items-start gap-2.5">
          <input
            v-model="turnstileEnabled"
            type="checkbox"
            :disabled="!canEdit || saving"
            class="mt-0.5 size-4 rounded border-slate-300"
          />
          <span>
            <span class="block text-[12px] font-medium text-ink-900/80">Turnstile on auth pages</span>
            <span class="mt-0.5 block text-[11px] text-ink-900/45">
              When on, login, register and forgot-password pages show the Cloudflare check. Turn it off only when verification is blocked.
            </span>
          </span>
        </label>

        <label class="flex cursor-pointer items-start gap-2.5 border-t border-ink-900/8 pt-5 dark:border-white/10">
          <input
            v-model="providerLoginOtpEnabled"
            type="checkbox"
            :disabled="!canEdit || saving"
            class="mt-0.5 size-4 rounded border-slate-300"
          />
          <span>
            <span class="block text-[12px] font-medium text-ink-900/80">Login OTP for providers</span>
            <span class="mt-0.5 block text-[11px] text-ink-900/45">
              When on, provider accounts must enter a code by email or authenticator app after they sign in. Turn it off to let providers sign in with only their password.
            </span>
          </span>
        </label>

        <p v-if="formError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[12px] text-red-700">
          {{ formError }}
        </p>
        <p v-if="savedMessage" role="status" class="rounded-lg border border-success-200 bg-success-50 px-3 py-2 text-[12px] text-success-700">
          {{ savedMessage }}
        </p>

        <button
          type="submit"
          :disabled="!canEdit || saving"
          class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-xl bg-accent-500 px-4 py-2.5 text-[12.5px] font-semibold text-ink-950 transition hover:-translate-y-0.5 hover:bg-accent-400 active:bg-accent-600 disabled:translate-y-0 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <BolLoader v-if="saving" :size="14" />
          {{ saving ? 'Saving…' : 'Save security settings' }}
        </button>
      </form>
    </section>
  </div>
</template>
