<script setup lang="ts">
import * as QRCode from 'qrcode'
import { CircleAlert, Clock3, Coins, KeyRound, Loader2, Save, Scale, Settings as SettingsIcon, ShieldCheck, Sparkles } from 'lucide-vue-next'
import type { CompanySettings, TwoFactorStatus } from '~/types/auth'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Company settings' })

const { api } = useApi()
const { detail, loading, error, load, can, notify } = useWorkspace()

const form = reactive({
  timezone: 'Africa/Lagos',
  currency: 'NGN',
  weight_unit: 'kg' as 'kg' | 'lb',
  auto_accept_bookings: false,
  notify_email: true,
})
const saving = ref(false)
const saveError = ref('')

const timezones = [
  'Africa/Lagos',
  'Africa/Accra',
  'Africa/Nairobi',
  'Africa/Johannesburg',
  'Europe/London',
  'Europe/Paris',
  'America/New_York',
  'UTC',
]

const twoFactor = ref<TwoFactorStatus | null>(null)
const twoFactorError = ref('')
const setup = ref<{ secret: string; otpauth_url: string; qr: string } | null>(null)
const totpCode = ref('')
const setupBusy = ref(false)
const disablePassword = ref('')
const disableBusy = ref(false)
const recoveryCodes = ref<string[]>([])
const recoveryBusy = ref(false)
const codesCopied = ref(false)

onMounted(async () => {
  await load()
  if (detail.value) Object.assign(form, detail.value.settings)
  await loadTwoFactor()
})

async function loadTwoFactor() {
  try {
    twoFactor.value = await api<TwoFactorStatus>('/auth/2fa')
  } catch {
    // Customer accounts never take a second factor, so there is nothing to show.
  }
}

async function startTotpSetup() {
  twoFactorError.value = ''
  setupBusy.value = true
  try {
    const data = await api<{ secret: string; otpauth_url: string }>('/auth/2fa/setup', {
      method: 'POST',
      body: {},
    })
    setup.value = {
      ...data,
      qr: await QRCode.toDataURL(data.otpauth_url, { margin: 1, width: 168 }),
    }
    totpCode.value = ''
  } catch (err) {
    twoFactorError.value = apiErrorMessage(err, 'Could not start authenticator setup.')
  } finally {
    setupBusy.value = false
  }
}

async function enableTotp() {
  twoFactorError.value = ''
  setupBusy.value = true
  try {
    const data = await api<{ recovery_codes?: string[] }>('/auth/2fa/enable', {
      method: 'POST',
      body: { code: totpCode.value.trim() },
    })
    recoveryCodes.value = data.recovery_codes ?? []
    codesCopied.value = false
    twoFactor.value = {
      enabled: true,
      pending: false,
      prompt_dismissed: false,
      recovery_codes_remaining: recoveryCodes.value.length,
    }
    setup.value = null
    totpCode.value = ''
    notify('Two-factor authentication enabled. Save your recovery codes now.')
  } catch (err) {
    twoFactorError.value = apiErrorMessage(err, 'That code is incorrect. Try the next one.')
  } finally {
    setupBusy.value = false
  }
}

async function regenerateRecoveryCodes() {
  twoFactorError.value = ''
  recoveryBusy.value = true
  try {
    const data = await api<{ recovery_codes?: string[] }>('/auth/2fa/recovery-codes', {
      method: 'POST',
      body: { password: disablePassword.value },
    })
    recoveryCodes.value = data.recovery_codes ?? []
    codesCopied.value = false
    if (twoFactor.value) {
      twoFactor.value = { ...twoFactor.value, recovery_codes_remaining: recoveryCodes.value.length }
    }
    disablePassword.value = ''
    notify('New recovery codes created. Save them now.')
  } catch (err) {
    twoFactorError.value = apiErrorMessage(err, 'Could not create new recovery codes.')
  } finally {
    recoveryBusy.value = false
  }
}

async function copyRecoveryCodes() {
  try {
    await navigator.clipboard.writeText(recoveryCodes.value.join('\n'))
    codesCopied.value = true
  } catch {
    twoFactorError.value = 'Could not copy the codes. Save them manually.'
  }
}

async function disableTotp() {
  twoFactorError.value = ''
  disableBusy.value = true
  try {
    await api('/auth/2fa/disable', {
      method: 'POST',
      body: { password: disablePassword.value },
    })
    twoFactor.value = { enabled: false, pending: false, prompt_dismissed: false, recovery_codes_remaining: 0 }
    recoveryCodes.value = []
    disablePassword.value = ''
    notify('Two-factor authentication disabled.')
  } catch (err) {
    twoFactorError.value = apiErrorMessage(err, 'Could not disable two-factor authentication.')
  } finally {
    disableBusy.value = false
  }
}

watch(
  () => detail.value?.settings,
  (settings) => {
    if (settings) Object.assign(form, settings)
  },
)

async function save() {
  saveError.value = ''
  saving.value = true
  try {
    const data = await api<{ settings: CompanySettings }>('/companies/me/settings', {
      method: 'PATCH',
      body: {
        timezone: form.timezone,
        currency: form.currency.toUpperCase(),
        weight_unit: form.weight_unit,
        auto_accept_bookings: form.auto_accept_bookings,
        notify_email: form.notify_email,
      },
    })
    if (detail.value) detail.value.settings = data.settings
    notify('Company settings updated.')
  } catch (err) {
    saveError.value = apiErrorMessage(err, 'Could not save company settings.')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero relative overflow-hidden rounded-2xl border p-5 sm:p-6">
      <div class="pointer-events-none absolute -top-16 right-10 size-44 rounded-full bg-accent-400/15 blur-3xl" />
      <div class="pointer-events-none absolute -right-8 -bottom-24 size-52 rounded-full bg-brand-400/15 blur-3xl" />
      <div class="relative flex flex-wrap items-start justify-between gap-4">
        <div>
          <p class="dash-eyebrow inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[10px] font-semibold tracking-wide">
            <Sparkles :size="12" /> WORKSPACE DEFAULTS
          </p>
          <h1 class="mt-2 text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-[-0.04em]">Settings</h1>
          <p class="mt-1.5 max-w-xl text-[12px] leading-relaxed text-ink-900/65">
            Workspace defaults used by rates, bookings and operations. These settings apply across
            all branches.
          </p>
        </div>
        <LookupRefreshButton :loading="loading" @refresh="load(true)" />
      </div>
    </header>

    <div v-if="loading && !detail" class="dash-panel mt-4 flex items-center gap-2 rounded-2xl border p-6 text-[13px] text-ink-900/50">
      <Loader2 :size="16" class="animate-spin" /> Loading settings…
    </div>

    <p v-else-if="error" role="alert" class="mt-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 p-4 text-[12.5px] text-red-700">
      <CircleAlert :size="16" class="mt-0.5 shrink-0" /> {{ error }}
    </p>

    <template v-else-if="detail">
      <section class="mt-4 grid gap-3 sm:grid-cols-3" aria-label="Current defaults">
        <article class="dash-stat dash-stat--brand rounded-xl border p-4">
          <div class="flex items-center justify-between gap-2">
            <p class="text-[10px] font-semibold tracking-wide text-ink-900/50 uppercase">Currency</p>
            <span class="flex size-6 items-center justify-center rounded-lg bg-white/80 text-brand-700 dark:bg-white/10 dark:text-brand-200"><Coins :size="12" /></span>
          </div>
          <p class="mt-2 text-[18px] leading-none font-semibold tracking-tight">{{ detail.settings.currency }}</p>
          <p class="mt-1 text-[10px] text-ink-900/45">Applied to new rates</p>
        </article>
        <article class="dash-stat dash-stat--brand rounded-xl border p-4">
          <div class="flex items-center justify-between gap-2">
            <p class="text-[10px] font-semibold tracking-wide text-ink-900/50 uppercase">Timezone</p>
            <span class="flex size-6 items-center justify-center rounded-lg bg-white/80 text-brand-700 dark:bg-white/10 dark:text-brand-200"><Clock3 :size="12" /></span>
          </div>
          <p class="mt-2 truncate text-[18px] leading-none font-semibold tracking-tight">{{ detail.settings.timezone }}</p>
          <p class="mt-1 text-[10px] text-ink-900/45">Delivery timestamps</p>
        </article>
        <article class="dash-stat dash-stat--success rounded-xl border p-4">
          <div class="flex items-center justify-between gap-2">
            <p class="text-[10px] font-semibold tracking-wide text-ink-900/50 uppercase">Weight unit</p>
            <span class="flex size-6 items-center justify-center rounded-lg bg-white/80 text-success-700 dark:bg-white/10 dark:text-success-200"><Scale :size="12" /></span>
          </div>
          <p class="mt-2 text-[18px] leading-none font-semibold tracking-tight uppercase">{{ detail.settings.weight_unit }}</p>
          <p class="mt-1 text-[10px] text-ink-900/45">Parcel measurements</p>
        </article>
      </section>

      <form class="dash-panel mt-4 max-w-2xl rounded-2xl border p-5 sm:p-6" @submit.prevent="save">
      <div class="flex items-start gap-3">
        <span class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
          <SettingsIcon :size="16" />
        </span>
        <div>
          <h2 class="text-[15px] font-semibold">Operational defaults</h2>
          <p class="mt-1 text-[11.5px] text-ink-900/45">
            Changing the currency affects how new rates are displayed; existing records keep their values.
          </p>
        </div>
      </div>

      <div class="mt-5 grid gap-3.5 sm:grid-cols-2">
        <label class="block">
          <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Timezone</span>
          <select v-model="form.timezone" :disabled="!can('company.settings.manage')" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 disabled:bg-slate-50">
            <option v-for="timezone in timezones" :key="timezone" :value="timezone">{{ timezone }}</option>
          </select>
        </label>
        <label class="block">
          <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Currency</span>
          <input v-model="form.currency" maxlength="3" :disabled="!can('company.settings.manage')" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm uppercase focus:border-brand-500 disabled:bg-slate-50" />
        </label>
        <label class="block">
          <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Weight unit</span>
          <select v-model="form.weight_unit" :disabled="!can('company.settings.manage')" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm focus:border-brand-500 disabled:bg-slate-50">
            <option value="kg">Kilograms (kg)</option>
            <option value="lb">Pounds (lb)</option>
          </select>
        </label>
      </div>

      <div class="mt-5 space-y-2 border-t border-ink-900/8 pt-4">
        <label class="flex cursor-pointer items-start gap-2.5 rounded-lg px-1 py-1.5">
          <input v-model="form.auto_accept_bookings" type="checkbox" :disabled="!can('company.settings.manage')" class="mt-0.5 size-4 rounded border-slate-300" />
          <span>
            <span class="block text-[12px] font-medium">Automatically accept bookings</span>
            <span class="block text-[10.5px] text-ink-900/40">Bookings that meet published terms are accepted without manual review.</span>
          </span>
        </label>
        <label class="flex cursor-pointer items-start gap-2.5 rounded-lg px-1 py-1.5">
          <input v-model="form.notify_email" type="checkbox" :disabled="!can('company.settings.manage')" class="mt-0.5 size-4 rounded border-slate-300" />
          <span>
            <span class="block text-[12px] font-medium">Email notifications</span>
            <span class="block text-[10.5px] text-ink-900/40">Send operational and booking notifications to the company email.</span>
          </span>
        </label>
      </div>

      <p v-if="saveError" role="alert" class="mt-4 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
        <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ saveError }}
      </p>

      <div v-if="can('company.settings.manage')" class="mt-5 flex justify-end">
        <button type="submit" :disabled="saving" class="inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-brand-600 to-brand-600 px-4 py-2.5 text-[12.5px] font-semibold text-white shadow-sm shadow-brand-600/25 transition hover:-translate-y-0.5 disabled:opacity-60">
          <Loader2 v-if="saving" :size="14" class="animate-spin" />
          <Save v-else :size="14" />
          Save settings
        </button>
      </div>
      </form>

      <section class="dash-panel mt-4 max-w-2xl rounded-2xl border p-5 sm:p-6">
        <div class="flex items-start gap-3">
          <span class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-success-100 text-success-700 dark:bg-success-500/15 dark:text-success-200">
            <ShieldCheck :size="16" />
          </span>
          <div class="min-w-0 flex-1">
            <h2 class="text-[15px] font-semibold">Two-factor authentication</h2>
            <p class="mt-1 text-[11.5px] text-ink-900/45">
              Provider accounts always confirm sign-in with a 6-digit email code. Add an authenticator
              app so the code comes from your phone instead.
            </p>
          </div>
          <span
            v-if="twoFactor?.enabled"
            class="rounded-full border border-success-200 bg-success-50 px-2.5 py-1 text-[10px] font-semibold text-success-700 dark:border-success-500/20 dark:bg-success-500/10 dark:text-success-200"
          >
            Enabled
          </span>
        </div>

        <p v-if="twoFactorError" role="alert" class="mt-4 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700 dark:border-red-400/25 dark:bg-red-400/10 dark:text-red-200">
          <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ twoFactorError }}
        </p>

        <template v-if="twoFactor?.enabled">
          <p class="mt-4 rounded-lg bg-success-50 px-3 py-2.5 text-[11.5px] text-success-700 dark:bg-success-500/10 dark:text-success-200">
            Sign-in is protected by your authenticator app.
                        {{ twoFactor.recovery_codes_remaining }} recovery
            {{ twoFactor.recovery_codes_remaining === 1 ? 'code' : 'codes' }} remaining.
          </p>

          <div
            v-if="recoveryCodes.length"
            class="mt-3 rounded-xl border border-accent-200 bg-accent-50/70 p-3 dark:border-accent-400/25 dark:bg-accent-400/10"
          >
            <p class="text-[11.5px] font-semibold text-accent-800 dark:text-accent-200">
              Save these recovery codes somewhere safe. Each one works once and will not be shown again.
            </p>
            <div class="mt-2 grid grid-cols-2 gap-1 font-mono text-[11.5px] tracking-wider text-ink-900/75 sm:grid-cols-4">
              <span v-for="code in recoveryCodes" :key="code" class="rounded bg-white/70 px-2 py-1 text-center dark:bg-white/10">{{ code }}</span>
            </div>
            <div class="mt-2.5 flex items-center gap-2">
              <button type="button" class="rounded-lg bg-brand-600 px-3 py-1.5 text-[11.5px] font-semibold text-white" @click="copyRecoveryCodes">
                {{ codesCopied ? 'Copied' : 'Copy codes' }}
              </button>
              <button type="button" class="text-[11.5px] font-medium text-ink-900/55 hover:text-ink-900" @click="recoveryCodes = []">
                I saved them
              </button>
            </div>
          </div>

          <div class="mt-3 flex flex-wrap items-end gap-2">
            <label class="min-w-0 flex-1">
              <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">Password</span>
              <PasswordInput v-model="disablePassword" autocomplete="current-password" placeholder="Your password" />
            </label>
            <button
              type="button"
              :disabled="disableBusy || !disablePassword"
              class="inline-flex items-center gap-1.5 rounded-xl border border-red-200 px-3 py-2.5 text-[12px] font-semibold text-red-600 transition hover:bg-red-50 disabled:opacity-50 dark:border-red-400/25 dark:text-red-300 dark:hover:bg-red-400/10"
              @click="disableTotp"
            >
              <Loader2 v-if="disableBusy" :size="13" class="animate-spin" />
              Turn off
            </button>
            <button
              type="button"
              :disabled="recoveryBusy || !disablePassword"
              class="inline-flex items-center gap-1.5 rounded-xl border border-ink-900/15 px-3 py-2.5 text-[12px] font-semibold text-ink-900/70 transition hover:bg-canvas disabled:opacity-50 dark:border-white/15 dark:text-white/70"
              @click="regenerateRecoveryCodes"
            >
              <Loader2 v-if="recoveryBusy" :size="13" class="animate-spin" />
              New recovery codes
            </button>
          </div>
        </template>

        <template v-else>
          <div v-if="!setup" class="mt-4">
            <p class="mb-3 text-[11.5px] text-ink-900/45">
              Recovery codes let you sign in once per code if you lose access to your authenticator app.
            </p>
            <button
              type="button"
              :disabled="setupBusy || !twoFactor"
              class="inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-brand-600 to-brand-600 px-4 py-2.5 text-[12.5px] font-semibold text-white shadow-sm shadow-brand-600/25 transition hover:-translate-y-0.5 disabled:opacity-60"
              @click="startTotpSetup"
            >
              <Loader2 v-if="setupBusy" :size="14" class="animate-spin" />
              <KeyRound v-else :size="14" />
              Set up authenticator
            </button>
          </div>

          <div v-else class="mt-4 grid gap-4 sm:grid-cols-[168px_minmax(0,1fr)]">
            <div class="rounded-xl border border-ink-900/10 bg-white p-2 dark:border-white/10 dark:bg-white">
              <img :src="setup.qr" alt="Authenticator setup QR code" width="152" height="152" class="size-full">
            </div>
            <div>
              <p class="text-[11.5px] leading-relaxed text-ink-900/55">
                Scan the code with Google Authenticator, 1Password or any TOTP app, then enter the
                6-digit code it shows.
              </p>
              <p class="mt-2 break-all rounded-lg bg-canvas px-2.5 py-2 font-mono text-[10.5px] tracking-wider text-ink-900/70">
                {{ setup.secret }}
              </p>
              <div class="mt-3 flex flex-wrap items-end gap-2">
                <label class="min-w-0 flex-1">
                  <span class="mb-1.5 block text-[11px] font-medium text-ink-900/55">6-digit code</span>
                  <input
                    v-model="totpCode"
                    inputmode="numeric"
                    autocomplete="one-time-code"
                    maxlength="6"
                    pattern="[0-9]{6}"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-center text-[16px] tracking-[0.2em] focus:border-brand-500 dark:border-white/15 dark:bg-white/5"
                    placeholder="000000"
                  >
                </label>
                <button
                  type="button"
                  :disabled="setupBusy || totpCode.length !== 6"
                  class="rounded-xl bg-brand-600 px-3 py-2.5 text-[12px] font-semibold text-white disabled:opacity-50"
                  @click="enableTotp"
                >
                  Enable
                </button>
                <button
                  type="button"
                  class="rounded-xl px-3 py-2.5 text-[12px] font-medium text-ink-900/55 hover:text-ink-900"
                  @click="setup = null"
                >
                  Cancel
                </button>
              </div>
            </div>
          </div>
        </template>
      </section>
    </template>
  </div>
</template>
