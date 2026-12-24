<script setup lang="ts">
import { CalendarCheck, CircleAlert } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Booking settings', robots: 'noindex' })

const { user } = useAuth()
const { settings, loading, saving, loadError, formError, savedMessage, load, save } =
  usePlatformSettings()

const customerAccountRequired = ref(true)
const chatGraceHours = ref(24)

const canEdit = computed(() => user.value?.platform_role !== 'support')

watch(settings, (value) => {
  if (!value) return
  customerAccountRequired.value = value.customer_booking_account_required !== false
  chatGraceHours.value = value.shipment_chat_grace_hours ?? 24
})

const chatGraceError = computed(() => {
  const value = Number(chatGraceHours.value)
  if (!Number.isInteger(value) || value < 0 || value > 720) {
    return 'Enter a whole number of hours from 0 to 720.'
  }
  return ''
})

async function submit() {
  if (chatGraceError.value) return
  await save({
    customer_booking_account_required: customerAccountRequired.value,
    shipment_chat_grace_hours: Number(chatGraceHours.value),
  })
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <section class="dash-hero relative isolate overflow-hidden rounded-xl border p-5 sm:p-6">
      <div class="max-w-[65ch]">
        <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
          Booking
        </h1>
        <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
          Set how customers finish a booking on provider booking pages.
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
          <CalendarCheck :size="15" />
        </span>
        <div>
          <h2 class="text-[14px] font-semibold">Customer booking</h2>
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
            v-model="customerAccountRequired"
            type="checkbox"
            :disabled="!canEdit || saving"
            class="mt-0.5 size-4 rounded border-slate-300"
          />
          <span>
            <span class="block text-[12px] font-medium text-ink-900/80">
              Customers must create an account to complete booking
            </span>
            <span class="mt-0.5 block text-[11px] text-ink-900/45">
              When on, a visitor must sign in or create a BOL account before a booking request is sent. Turn it off to let guests book with only their name and phone number and track with a link.
            </span>
          </span>
        </label>

        <div class="border-t border-ink-900/10 pt-5 dark:border-white/10">
          <label for="chat-grace-hours" class="block text-[12px] font-medium text-ink-900/80">
            Shipment chat grace period (hours)
          </label>
          <p id="chat-grace-help" class="mt-0.5 text-[11px] leading-relaxed text-ink-900/45">
            After a shipment is delivered or cancelled, both sides can still send messages for this many hours. After that, the chat becomes read-only. History always stays. Set 0 to close chat as soon as the shipment ends.
          </p>
          <input
            id="chat-grace-hours"
            v-model.number="chatGraceHours"
            type="number"
            min="0"
            max="720"
            step="1"
            inputmode="numeric"
            :disabled="!canEdit || saving"
            aria-describedby="chat-grace-help chat-grace-error"
            :aria-invalid="chatGraceError ? 'true' : undefined"
            class="mt-2 block h-11 w-full max-w-[200px] rounded-xl border border-ink-900/15 bg-surface px-3 text-[13px] tabular-nums focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none disabled:opacity-60 dark:border-white/15"
          />
          <p id="chat-grace-error" v-if="chatGraceError" role="alert" class="mt-1.5 text-[11.5px] text-red-700 dark:text-red-300">
            {{ chatGraceError }}
          </p>
        </div>

        <p v-if="formError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[12px] text-red-700">
          {{ formError }}
        </p>
        <p v-if="savedMessage" role="status" class="rounded-lg border border-success-200 bg-success-50 px-3 py-2 text-[12px] text-success-700">
          {{ savedMessage }}
        </p>

        <button
          type="submit"
          :disabled="!canEdit || saving || !!chatGraceError"
          class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-xl bg-accent-500 px-4 py-2.5 text-[12.5px] font-semibold text-ink-950 transition hover:-translate-y-0.5 hover:bg-accent-400 active:bg-accent-600 disabled:translate-y-0 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <BolLoader v-if="saving" :size="14" />
          {{ saving ? 'Saving…' : 'Save booking settings' }}
        </button>
      </form>
    </section>
  </div>
</template>
