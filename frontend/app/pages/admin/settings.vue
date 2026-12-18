<script setup lang="ts">
import { CircleAlert, Loader2, Percent } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Commission settings', robots: 'noindex' })

interface PlatformSettings {
  platform_commission_bps: number
  founding_partner_commission_bps: number
  founding_partner_months: number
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
    updatedAt.value = result.settings.updated_at
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load the commission settings.')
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

  saving.value = true
  try {
    const result = await api<{ settings: PlatformSettings }>('/admin/settings', {
      method: 'PUT',
      body: {
        platform_commission_bps: platformBps,
        founding_partner_commission_bps: foundingBps,
        founding_partner_months: months,
      },
    })
    platformPercent.value = bpsToPercent(result.settings.platform_commission_bps)
    foundingPercent.value = bpsToPercent(result.settings.founding_partner_commission_bps)
    foundingMonths.value = String(result.settings.founding_partner_months)
    updatedAt.value = result.settings.updated_at
    savedMessage.value = 'Commission settings saved.'
    notify('Commission settings saved.')
  } catch (err) {
    formError.value = apiErrorMessage(err, 'Could not save the commission settings.')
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
          Commission settings
        </h1>
        <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
          Set the standard platform commission and the rate founding partners pay during their
          first months on BOL.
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
      <Loader2 :size="16" class="animate-spin" /> Loading commission settings…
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
          {{ saving ? 'Saving…' : 'Save commission settings' }}
        </button>
      </form>
    </section>
  </div>
</template>
