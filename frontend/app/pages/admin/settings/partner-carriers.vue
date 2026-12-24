<script setup lang="ts">
import { CircleAlert, Truck } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Partner carrier settings', robots: 'noindex' })

const { user } = useAuth()
const { settings, loading, saving, loadError, formError, savedMessage, load, save } =
  usePlatformSettings()

const partnerCarriersEnabled = ref(false)
const staleGraceHours = ref('4')

const canEdit = computed(() => user.value?.platform_role !== 'support')

watch(settings, (value) => {
  if (!value) return
  partnerCarriersEnabled.value = Boolean(value.partner_carriers_enabled)
  staleGraceHours.value = String(value.partner_stale_grace_hours ?? 4)
})

async function submit() {
  const graceHours = Number(staleGraceHours.value)
  if (!Number.isInteger(graceHours) || graceHours < 0 || graceHours > 168) {
    formError.value = 'Enter a partner stale grace period between 0 and 168 whole hours.'
    return
  }
  await save({
    partner_carriers_enabled: partnerCarriersEnabled.value,
    partner_stale_grace_hours: graceHours,
  })
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <section class="dash-hero relative isolate overflow-hidden rounded-xl border p-5 sm:p-6">
      <div class="max-w-[65ch]">
        <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
          Partner carriers
        </h1>
        <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
          Turn multi-leg partner carriers on for all companies.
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
          <Truck :size="15" />
        </span>
        <div>
          <h2 class="text-[14px] font-semibold">Partner carriers</h2>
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

        <label class="block">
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
          {{ saving ? 'Saving…' : 'Save partner carrier settings' }}
        </button>
      </form>
    </section>
  </div>
</template>
