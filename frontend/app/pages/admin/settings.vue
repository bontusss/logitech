<script setup lang="ts">
import { CircleAlert, Loader2, Percent, ShieldCheck, Truck } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Platform settings', robots: 'noindex' })

interface PlatformSettings {
  platform_commission_bps: number
  founding_partner_commission_bps: number
  founding_partner_months: number
  partner_carriers_enabled: boolean
  partner_stale_grace_hours: number
  turnstile_enabled: boolean
  updated_at: string | null
}

const { api } = useApi()
const { user } = useAuth()
const { notify } = useWorkspace()

const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const formError = ref('')
const savedMessage = ref('')
const updatedAt = ref<string | null>(null)

const platformPercent = ref('')
const foundingPercent = ref('')
const foundingMonths = ref('')
const partnerCarriersEnabled = ref(false)
const staleGraceHours = ref('4')
const turnstileEnabled = ref(true)

const canEdit = computed(() => user.value?.platform_role !== 'support')

function bpsToPercent(bps: number) {
  const value = bps / 100
  return Number.isInteger(value) ? String(value) : value.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
}

function percentToBps(raw: string) {
  const value = Number(raw)
  if (!Number.isFinite(value)) return null
  return Math.round(value * 100)
}

function formatDate(value: string | null) {
  if (!value) return 'Not saved yet'
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const result = await api<{ settings: PlatformSettings }>('/admin/settings')
    platformPercent.value = bpsToPercent(result.settings.platform_commission_bps)
    foundingPercent.value = bpsToPercent(result.settings.founding_partner_commission_bps)
    foundingMonths.value = String(result.settings.founding_partner_months)
    partnerCarriersEnabled.value = Boolean(result.settings.partner_carriers_enabled)
    staleGraceHours.value = String(result.settings.partner_stale_grace_hours ?? 4)
    turnstileEnabled.value = result.settings.turnstile_enabled !== false
    updatedAt.value = result.settings.updated_at
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load the platform settings.')
  } finally {
    loading.value = false
  }
}

async function save() {
  formError.value = ''
  savedMessage.value = ''
  const platformBps = percentToBps(platformPercent.value)
  const foundingBps = percentToBps(foundingPercent.value)
  const months = Number(foundingMonths.value)
  const graceHours = Number(staleGraceHours.value)
  if (platformBps === null || platformBps < 0 || platformBps > 10000) {
    formError.value = 'Enter a platform commission between 0 and 100 percent.'
    return
  }
  if (foundingBps === null || foundingBps < 0 || foundingBps > 10000) {
    formError.value = 'Enter a founding partner commission between 0 and 100 percent.'
    return
  }
  if (!Number.isInteger(months) || months < 0 || months > 120) {
    formError.value = 'Enter a founding partner term between 0 and 120 whole months.'
    return
  }
  if (!Number.isInteger(graceHours) || graceHours < 0 || graceHours > 168) {
    formError.value = 'Enter a partner stale grace period between 0 and 168 whole hours.'
    return
  }

  saving.value = true
  try {
    const result = await api<{ settings: PlatformSettings }>('/admin/settings', {
      method: 'PUT',
      body: {
        platform_commission_bps: platformBps,
        founding_partner_commission_bps: foundingBps,
        founding_partner_months: months,
        partner_carriers_enabled: partnerCarriersEnabled.value,
        partner_stale_grace_hours: graceHours,
        turnstile_enabled: turnstileEnabled.value,
      },
    })
    platformPercent.value = bpsToPercent(result.settings.platform_commission_bps)
    foundingPercent.value = bpsToPercent(result.settings.founding_partner_commission_bps)
    foundingMonths.value = String(result.settings.founding_partner_months)
    partnerCarriersEnabled.value = Boolean(result.settings.partner_carriers_enabled)
    staleGraceHours.value = String(result.settings.partner_stale_grace_hours ?? 4)
    turnstileEnabled.value = result.settings.turnstile_enabled !== false
    updatedAt.value = result.settings.updated_at
    savedMessage.value = 'Platform settings saved.'
    notify('Platform settings saved.')
  } catch (err) {
    formError.value = apiErrorMessage(err, 'Could not save the platform settings.')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <section class="dash-hero relative isolate overflow-hidden rounded-xl border p-5 sm:p-6">
      <div class="max-w-[65ch]">
        <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
          Platform settings
        </h1>
        <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
          Set commission rates and partner carrier options for the platform.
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
      <Loader2 :size="16" class="animate-spin" /> Loading platform settings…
    </div>

    <section v-else-if="!loadError" class="dash-panel mt-4 max-w-[640px] rounded-xl border p-5">
      <div class="flex items-center gap-2.5">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
          <Percent :size="15" />
        </span>
        <div>
          <h2 class="text-[14px] font-semibold">Rates</h2>
          <p class="text-[11.5px] text-ink-900/45">Last saved {{ formatDate(updatedAt) }}</p>
        </div>
      </div>

      <p v-if="!canEdit" class="mt-3 text-[12px] leading-relaxed text-ink-900/55">
        Support accounts have read-only access. Ask an admin to change these values.
      </p>

      <form class="mt-5 space-y-5" @submit.prevent="save">
        <label class="block">
          <span class="mb-1 block text-[12px] font-medium text-ink-900/70">Platform commission (%)</span>
          <input
            v-model="platformPercent"
            type="number"
            inputmode="decimal"
            min="0"
            max="100"
            step="0.01"
            required
            :disabled="!canEdit || saving"
            class="min-h-11 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-[13px] transition hover:border-slate-300 focus:border-brand-500 disabled:opacity-60 dark:border-white/10 dark:bg-white/5"
          />
          <span class="mt-1 block text-[11px] text-ink-900/45">
            Charged on every paid booking after a founding partner term ends.
          </span>
        </label>

        <label class="block">
          <span class="mb-1 block text-[12px] font-medium text-ink-900/70">Founding partner commission (%)</span>
          <input
            v-model="foundingPercent"
            type="number"
            inputmode="decimal"
            min="0"
            max="100"
            step="0.01"
            required
            :disabled="!canEdit || saving"
            class="min-h-11 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-[13px] transition hover:border-slate-300 focus:border-brand-500 disabled:opacity-60 dark:border-white/10 dark:bg-white/5"
          />
          <span class="mt-1 block text-[11px] text-ink-900/45">
            Charged on paid bookings while a provider is a founding partner.
          </span>
        </label>

        <label class="block">
          <span class="mb-1 block text-[12px] font-medium text-ink-900/70">Founding partner term (months)</span>
          <input
            v-model="foundingMonths"
            type="number"
            inputmode="numeric"
            min="0"
            max="120"
            step="1"
            required
            :disabled="!canEdit || saving"
            class="min-h-11 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-[13px] transition hover:border-slate-300 focus:border-brand-500 disabled:opacity-60 dark:border-white/10 dark:bg-white/5"
          />
          <span class="mt-1 block text-[11px] text-ink-900/45">
            Months from approval that a founding partner pays the founding rate. Set at least 1
            month before marking a provider as a founding partner.
          </span>
        </label>

        <div class="rounded-xl border border-ink-900/10 p-4">
          <div class="flex items-center gap-2.5">
            <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
              <Truck :size="15" />
            </span>
            <div>
              <h2 class="text-[13px] font-semibold">Partner carriers</h2>
              <p class="text-[11px] text-ink-900/45">Turn multi-leg partner carriers on for all companies.</p>
            </div>
          </div>
          <label class="mt-4 flex cursor-pointer items-start gap-2.5">
            <input
              v-model="partnerCarriersEnabled"
              type="checkbox"
              :disabled="!canEdit || saving"
              class="mt-0.5 size-4 rounded border-slate-300"
            />
            <span>
              <span class="block text-[12px] font-medium text-ink-900/80">Enable partner carriers</span>
              <span class="mt-0.5 block text-[11px] text-ink-900/45">
                When on, companies can add partners, multi-leg routes, partner links, settlements and exceptions. A company can also be turned on by BOL support one by one.
              </span>
            </span>
          </label>
          <label class="mt-4 block">
            <span class="mb-1 block text-[12px] font-medium text-ink-900/70">Stale grace period (hours)</span>
            <input
              v-model="staleGraceHours"
              type="number"
              inputmode="numeric"
              min="0"
              max="168"
              step="1"
              required
              :disabled="!canEdit || saving"
              class="min-h-11 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-[13px] transition hover:border-slate-300 focus:border-brand-500 disabled:opacity-60 dark:border-white/10 dark:bg-white/5"
            />
            <span class="mt-1 block text-[11px] text-ink-900/45">
              Hours after the expected leg time before a stale partner leg alerts platform admins. Providers are alerted at once.
            </span>
          </label>
        </div>

        <div class="rounded-xl border border-ink-900/10 p-4">
          <div class="flex items-center gap-2.5">
            <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
              <ShieldCheck :size="15" />
            </span>
            <div>
              <h2 class="text-[13px] font-semibold">Security</h2>
              <p class="text-[11px] text-ink-900/45">Bot check on sign-in, sign-up and password reset pages.</p>
            </div>
          </div>
          <label class="mt-4 flex cursor-pointer items-start gap-2.5">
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
        </div>

        <p v-if="formError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[12px] text-red-700">
          {{ formError }}
        </p>
        <p v-if="savedMessage" role="status" class="rounded-lg border border-success-200 bg-success-50 px-3 py-2 text-[12px] text-success-700">
          {{ savedMessage }}
        </p>

        <button
          type="submit"
          :disabled="!canEdit || saving"
          class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-xl bg-brand-600 px-4 py-2.5 text-[12.5px] font-semibold text-white transition hover:-translate-y-0.5 disabled:translate-y-0 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <Loader2 v-if="saving" :size="14" class="animate-spin" />
          {{ saving ? 'Saving…' : 'Save platform settings' }}
        </button>
      </form>
    </section>
  </div>
</template>
