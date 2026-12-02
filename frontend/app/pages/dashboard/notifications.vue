<script setup lang="ts">
import { BellRing, CheckCheck, CircleAlert, Loader2, RefreshCw, Save, Smartphone } from 'lucide-vue-next'
import type { NotificationPreferences } from '~/composables/useNotifications'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Notifications · BOL' })

const {
  items,
  unread,
  loading,
  loaded,
  pushEnabled,
  pushSubscribed,
  permission,
  preferences,
  savingPreferences,
  load,
  refreshCount,
  markRead,
  markAllRead,
  loadPreferences,
  savePreferences,
  loadPushConfig,
  enablePush,
  disablePush,
  startPolling,
  stopPolling,
} = useNotifications()

const error = ref('')
const working = ref('')
const preferencesSaved = ref(false)

const channels = [
  { key: 'in_app' as const, label: 'In-app', hint: 'The bell and this page.' },
  { key: 'push' as const, label: 'Browser push', hint: 'Device alerts, including when BOL is closed.' },
  { key: 'email' as const, label: 'Email', hint: 'Booking, delivery and account emails.' },
  { key: 'whatsapp' as const, label: 'WhatsApp', hint: 'Booking and delivery updates on WhatsApp.' },
]

const categories = [
  { key: 'bookings' as const, label: 'Bookings', hint: 'New requests and claimed bookings.' },
  { key: 'deliveries' as const, label: 'Deliveries', hint: 'Status changes on your shipments.' },
  { key: 'support' as const, label: 'Support', hint: 'Support reports and provider replies.' },
  { key: 'account' as const, label: 'Account', hint: 'Account and company updates.' },
]

const form = reactive<NotificationPreferences>({ ...preferences.value })

watch(
  preferences,
  (value) => Object.assign(form, value),
  { deep: true },
)

onMounted(async () => {
  try {
    await Promise.all([load(), loadPreferences(), loadPushConfig()])
    Object.assign(form, preferences.value)
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load your notifications.')
  }
  startPolling()
})

onBeforeUnmount(stopPolling)

async function refresh() {
  working.value = 'refresh'
  error.value = ''
  try {
    await Promise.all([load(), refreshCount()])
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load your notifications.')
  } finally {
    working.value = ''
  }
}

async function togglePush() {
  working.value = 'push'
  error.value = ''
  try {
    if (pushSubscribed.value) await disablePush()
    else await enablePush()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not update browser notifications.')
  } finally {
    working.value = ''
  }
}

async function persistPreferences() {
  working.value = 'preferences'
  error.value = ''
  preferencesSaved.value = false
  try {
    await savePreferences({ ...form })
    preferencesSaved.value = true
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not save your notification preferences.')
  } finally {
    working.value = ''
  }
}

function openNotification(id: string, url: string) {
  markRead(id)
  if (url) navigateTo(url)
}

function formatTime(value: string) {
  return new Date(value).toLocaleString('en-NG', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>

<template>
  <div class="dash-page mx-auto max-w-3xl">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <p class="text-[10.5px] font-semibold tracking-[0.2em] text-brand-600 uppercase">Account</p>
        <h1 class="mt-2 text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-[-0.04em]">Notifications</h1>
        <p class="mt-1.5 max-w-xl text-[12.5px] leading-relaxed text-ink-900/50">
          Booking, delivery and account updates for you, newest first.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button
          v-if="unread > 0"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg border border-ink-900/15 bg-surface px-3 py-2 text-[11.5px] font-semibold transition hover:bg-canvas"
          @click="markAllRead"
        >
          <CheckCheck :size="13" /> Mark all read
        </button>
        <button
          type="button"
          :disabled="working === 'refresh'"
          class="inline-flex items-center gap-1.5 rounded-lg border border-ink-900/15 bg-surface px-3 py-2 text-[11.5px] font-semibold transition hover:bg-canvas disabled:opacity-50"
          @click="refresh"
        >
          <RefreshCw :size="13" :class="working === 'refresh' ? 'animate-spin' : ''" /> Refresh
        </button>
      </div>
    </div>

    <section v-if="pushEnabled" class="mt-4 flex flex-wrap items-center gap-3 rounded-xl border border-ink-900/10 bg-surface px-4 py-3">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-50 text-brand-700 dark:bg-brand-400/10 dark:text-brand-200">
        <Smartphone :size="15" />
      </span>
      <div class="min-w-0 flex-1">
        <p class="text-[11.5px] font-semibold">Browser notifications</p>
        <p class="mt-0.5 text-[10.5px] text-ink-900/45">
          <template v-if="permission === 'denied'">Blocked in your browser settings.</template>
          <template v-else-if="pushSubscribed">On for this device, including when BOL is closed.</template>
          <template v-else>Enable alerts for this device, including when BOL is closed.</template>
        </p>
      </div>
      <button
        v-if="permission !== 'denied'"
        type="button"
        class="shrink-0 rounded-lg px-3 py-1.5 text-[11px] font-semibold disabled:opacity-60"
        :class="pushSubscribed ? 'border border-ink-900/15 text-ink-900/65' : 'bg-brand-600 text-white'"
        :disabled="working === 'push'"
        @click="togglePush"
      >
        {{ working === 'push' ? 'Updating…' : pushSubscribed ? 'Turn off' : 'Enable' }}
      </button>
    </section>

    <section class="mt-4 overflow-hidden rounded-2xl border border-ink-900/10 bg-surface">
      <div class="border-b border-ink-900/8 px-4 py-3 dark:border-white/10">
        <h2 class="text-[12.5px] font-semibold">Delivery channels</h2>
        <p class="mt-0.5 text-[10.5px] text-ink-900/45">Choose how BOL reaches you. Security and account-access emails are always sent.</p>
      </div>
      <ul class="divide-y divide-ink-900/6 dark:divide-white/5">
        <li v-for="channel in channels" :key="channel.key" class="flex items-center justify-between gap-3 px-4 py-3">
          <div class="min-w-0">
            <p class="text-[11.5px] font-semibold">{{ channel.label }}</p>
            <p class="mt-0.5 text-[10.5px] text-ink-900/45">
              {{ channel.hint }}
              <span v-if="channel.key === 'push' && !pushEnabled"> Not configured yet.</span>
            </p>
          </div>
          <label class="relative inline-flex shrink-0 cursor-pointer items-center">
            <input v-model="form[channel.key]" type="checkbox" class="peer sr-only" />
            <span class="h-5 w-9 rounded-full bg-ink-900/15 transition peer-checked:bg-brand-600 dark:bg-white/15" />
            <span class="absolute left-0.5 top-0.5 size-4 rounded-full bg-white shadow-sm transition peer-checked:translate-x-4" />
          </label>
        </li>
      </ul>
    </section>

    <section class="mt-4 overflow-hidden rounded-2xl border border-ink-900/10 bg-surface">
      <div class="border-b border-ink-900/8 px-4 py-3 dark:border-white/10">
        <h2 class="text-[12.5px] font-semibold">What you get notified about</h2>
        <p class="mt-0.5 text-[10.5px] text-ink-900/45">Turn a category off to stop its notifications on every channel.</p>
      </div>
      <ul class="divide-y divide-ink-900/6 dark:divide-white/5">
        <li v-for="category in categories" :key="category.key" class="flex items-center justify-between gap-3 px-4 py-3">
          <div class="min-w-0">
            <p class="text-[11.5px] font-semibold">{{ category.label }}</p>
            <p class="mt-0.5 text-[10.5px] text-ink-900/45">{{ category.hint }}</p>
          </div>
          <label class="relative inline-flex shrink-0 cursor-pointer items-center">
            <input v-model="form[category.key]" type="checkbox" class="peer sr-only" />
            <span class="h-5 w-9 rounded-full bg-ink-900/15 transition peer-checked:bg-brand-600 dark:bg-white/15" />
            <span class="absolute left-0.5 top-0.5 size-4 rounded-full bg-white shadow-sm transition peer-checked:translate-x-4" />
          </label>
        </li>
      </ul>
    </section>

    <div class="mt-4 flex items-center justify-end gap-3">
      <span v-if="preferencesSaved" class="text-[10.5px] font-medium text-success-700 dark:text-success-300">Preferences saved</span>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg bg-brand-600 px-3 py-1.5 text-[11px] font-semibold text-white transition hover:bg-brand-700 disabled:opacity-60"
        :disabled="working === 'preferences' || savingPreferences"
        @click="persistPreferences"
      >
        <Save :size="12" /> {{ working === 'preferences' || savingPreferences ? 'Saving…' : 'Save preferences' }}
      </button>
    </div>

    <p v-if="error" role="alert" class="mt-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ error }}
    </p>

    <div v-if="loading && !loaded" class="mt-4 flex items-center justify-center gap-2 rounded-xl border border-ink-900/10 bg-surface p-12 text-[12px] text-ink-900/45">
      <Loader2 :size="15" class="animate-spin" /> Loading your notifications…
    </div>

    <div v-else-if="!items.length" class="mt-4 rounded-xl border border-ink-900/10 bg-surface p-10 text-center">
      <span class="mx-auto flex size-11 items-center justify-center rounded-2xl bg-brand-50 text-brand-700 dark:bg-brand-400/10 dark:text-brand-200">
        <BellRing :size="20" />
      </span>
      <h2 class="mt-3 text-[13.5px] font-semibold">Nothing to catch up on</h2>
      <p class="mx-auto mt-1 max-w-md text-[11.5px] leading-relaxed text-ink-900/45">
        Booking, delivery and account updates will appear here as they happen.
      </p>
    </div>

    <ul v-else class="mt-4 space-y-2">
      <li v-for="item in items" :key="item.id">
        <button
          type="button"
          class="flex w-full items-start gap-3 rounded-xl border px-3.5 py-3 text-left transition hover:bg-canvas/40"
          :class="item.read_at ? 'border-ink-900/8 bg-surface' : 'border-brand-200 bg-brand-50/40 dark:border-brand-400/30 dark:bg-brand-400/5'"
          @click="openNotification(item.id, item.url)"
        >
          <span class="mt-1.5 size-2 shrink-0 rounded-full" :class="item.read_at ? 'bg-transparent' : 'bg-accent-500'" />
          <span class="min-w-0 flex-1">
            <span class="block text-[12px] font-semibold">{{ item.title }}</span>
            <span v-if="item.body" class="mt-0.5 block text-[11px] text-ink-900/55">{{ item.body }}</span>
          </span>
          <span class="shrink-0 text-[9.5px] text-ink-900/35">{{ formatTime(item.created_at) }}</span>
        </button>
      </li>
    </ul>
  </div>
</template>
