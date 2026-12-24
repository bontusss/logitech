<script setup lang="ts">
import { Bell, BellRing, CheckCheck, Smartphone, X } from 'lucide-vue-next'

const open = ref(false)
const root = ref<HTMLElement | null>(null)
const panel = ref<HTMLElement | null>(null)
const panelStyle = ref<Record<string, string>>({})
const enabling = ref(false)
const pushConfigLoaded = ref(false)
const pushPromptDismissed = ref(false)
const { user } = useAuth()
const route = useRoute()
const {
  items,
  unread,
  loading,
  loaded,
  pushEnabled,
  pushSubscribed,
  permission,
  load,
  markRead,
  markAllRead,
  loadPushConfig,
  enablePush,
  disablePush,
  startPolling,
  stopPolling,
} = useNotifications()

const recent = computed(() => items.value.slice(0, 8))

// Mobile bottom sheet asking for browser alerts. It comes back on every page
// visit until the device is subscribed to push.
const showPushPrompt = computed(
  () =>
    pushConfigLoaded.value &&
    Boolean(user.value?.id) &&
    pushEnabled.value &&
    !pushSubscribed.value &&
    permission.value !== 'denied' &&
    !pushPromptDismissed.value,
)

function dismissPushPrompt() {
  pushPromptDismissed.value = true
}

function toggle() {
  open.value = !open.value
}

async function openFromToggle() {
  if (!open.value) updatePosition()
  toggle()
  if (!open.value) return
  if (!loaded.value) await load()
}

// The panel is teleported to the body, so its position is measured from the
// bell and clamped to the viewport instead of overflowing on narrow screens.
function updatePosition() {
  if (!root.value) return
  const rect = root.value.getBoundingClientRect()
  const viewportWidth = document.documentElement.clientWidth
  const width = Math.min(352, viewportWidth - 24)
  const left = Math.min(
    Math.max(12, rect.right - width),
    Math.max(12, viewportWidth - width - 12),
  )
  panelStyle.value = {
    top: `${rect.bottom + 8}px`,
    left: `${left}px`,
    width: `${width}px`,
    maxHeight: `${Math.max(160, window.innerHeight - rect.bottom - 20)}px`,
  }
}

function onViewportChange() {
  if (open.value) updatePosition()
}

async function selectNotification(id: string, url: string) {
  open.value = false
  await markRead(id)
  if (url) await navigateTo(url)
}

async function enableBrowserPush() {
  enabling.value = true
  try {
    const enabled = await enablePush()
    if (enabled) pushPromptDismissed.value = true
    else if (permission.value === 'denied') pushPromptDismissed.value = true
  } finally {
    enabling.value = false
  }
}

function formatTime(value: string) {
  const date = new Date(value)
  const diff = Date.now() - date.getTime()
  if (diff < 60_000) return 'Just now'
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)}m ago`
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)}h ago`
  return date.toLocaleDateString('en-NG', { day: 'numeric', month: 'short' })
}

function onClickOutside(event: MouseEvent) {
  const target = event.target as Node
  if (root.value?.contains(target) || panel.value?.contains(target)) return
  open.value = false
}

watch(
  () => user.value?.id,
  async (id) => {
    if (!id) return
    await Promise.all([load(), loadPushConfig()])
    pushConfigLoaded.value = true
    startPolling()
  },
  { immediate: true },
)

// Show the prompt again on each visit until alerts are turned on.
watch(
  () => route.fullPath,
  () => {
    pushPromptDismissed.value = false
  },
)

onMounted(() => {
  document.addEventListener('click', onClickOutside)
  window.addEventListener('resize', onViewportChange)
  window.addEventListener('scroll', onViewportChange)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onClickOutside)
  window.removeEventListener('resize', onViewportChange)
  window.removeEventListener('scroll', onViewportChange)
  stopPolling()
})
</script>

<template>
  <div ref="root" class="relative">
    <button
      type="button"
      class="relative flex size-11 items-center justify-center rounded-lg border border-ink-900/10 bg-surface text-ink-900/60 transition hover:border-accent-500/40 hover:text-ink-900 dark:bg-white/5 dark:text-slate-300"
      aria-label="Notifications"
      :aria-expanded="open"
      @click="openFromToggle"
    >
      <Bell :size="16" />
      <span
        v-if="unread > 0"
        class="absolute -top-1 -right-1 flex min-w-4 items-center justify-center rounded-full bg-accent-500 px-1 text-[9px] font-bold text-ink-950"
      >
        {{ unread > 9 ? '9+' : unread }}
      </span>
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="panel"
        :style="panelStyle"
        class="fixed z-50 overflow-y-auto rounded-xl border border-ink-900/10 bg-surface shadow-xl dark:border-white/10"
      >
      <div class="flex items-center justify-between gap-2 border-b border-ink-900/8 px-3.5 py-2.5 dark:border-white/10">
        <p class="text-[12px] font-semibold">Notifications</p>
        <button
          v-if="unread > 0"
          type="button"
          class="inline-flex items-center gap-1 text-[10.5px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-300"
          @click="markAllRead"
        >
          <CheckCheck :size="12" /> Mark all read
        </button>
      </div>

      <div v-if="loading && !loaded" class="flex items-center justify-center gap-2 px-3.5 py-8 text-[11.5px] text-ink-900/45">
        <BolLoader :size="14" /> Loading…
      </div>

      <ul v-else-if="recent.length" class="max-h-80 divide-y divide-ink-900/6 overflow-y-auto dark:divide-white/5">
        <li v-for="item in recent" :key="item.id">
          <button
            type="button"
            class="flex w-full items-start gap-2.5 px-3.5 py-2.5 text-left transition hover:bg-canvas dark:hover:bg-white/5"
            @click="selectNotification(item.id, item.url)"
          >
            <span class="mt-1.5 size-1.5 shrink-0 rounded-full" :class="item.read_at ? 'bg-transparent' : 'bg-accent-500'" />
            <span class="min-w-0 flex-1">
              <span class="block text-[11.5px] font-semibold" :class="item.read_at ? 'text-ink-900/65' : 'text-ink-900 dark:text-white'">
                {{ item.title }}
              </span>
              <span v-if="item.body" class="mt-0.5 block truncate text-[10.5px] text-ink-900/50">{{ item.body }}</span>
              <span class="mt-0.5 block text-[9.5px] text-ink-900/35">{{ formatTime(item.created_at) }}</span>
            </span>
          </button>
        </li>
      </ul>

      <div v-else class="px-3.5 py-8 text-center">
        <BellRing :size="18" class="mx-auto text-ink-900/25" />
        <p class="mt-2 text-[11.5px] font-medium text-ink-900/55">You are all caught up</p>
        <p class="mt-0.5 text-[10.5px] text-ink-900/40">New updates will appear here.</p>
      </div>

      <div v-if="pushEnabled" class="border-t border-ink-900/8 px-3.5 py-2.5 dark:border-white/10">
        <div class="flex items-center gap-2">
          <Smartphone :size="13" class="shrink-0 text-ink-900/40" />
          <p v-if="permission === 'denied'" class="text-[10.5px] leading-relaxed text-ink-900/45">
            Notifications are blocked. Allow them in your browser settings to get alerts.
          </p>
          <template v-else-if="pushSubscribed">
            <p class="flex-1 text-[10.5px] text-ink-900/50">Browser notifications are on.</p>
            <button type="button" class="text-[10.5px] font-semibold text-ink-900/55 hover:text-ink-900" @click="disablePush">
              Turn off
            </button>
          </template>
          <template v-else>
            <p class="flex-1 text-[10.5px] leading-relaxed text-ink-900/50">Get alerts even when BOL is closed.</p>
            <button
              type="button"
              class="shrink-0 rounded-md bg-brand-600 px-2 py-1 text-[10.5px] font-semibold text-white disabled:opacity-60"
              :disabled="enabling"
              @click="enableBrowserPush"
            >
              {{ enabling ? 'Enabling…' : 'Enable' }}
            </button>
          </template>
        </div>
      </div>

        <NuxtLink
          to="/dashboard/notifications"
          class="block border-t border-ink-900/8 px-3.5 py-2.5 text-center text-[11px] font-semibold text-brand-700 hover:bg-canvas dark:border-white/10 dark:text-brand-300"
          @click="open = false"
        >
          View all notifications
        </NuxtLink>
      </div>
    </Teleport>

    <Teleport to="body">
      <div
        v-if="showPushPrompt"
        class="fixed inset-0 z-[90] sm:hidden"
        role="dialog"
        aria-modal="true"
        aria-labelledby="push-prompt-title"
      >
        <div class="absolute inset-0 bg-ink-950/50" @click="dismissPushPrompt" />
        <div
          class="absolute inset-x-0 bottom-0 rounded-t-2xl border-t border-ink-900/10 bg-surface px-5 pt-3 pb-[max(1.25rem,env(safe-area-inset-bottom))] text-ink-900 shadow-[0_-18px_40px_-20px_rgba(0,0,0,0.5)] dark:border-white/10"
        >
          <div class="mx-auto mb-4 h-1 w-10 rounded-full bg-ink-900/15 dark:bg-white/15" />
          <div class="flex items-start gap-3">
            <span class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-accent-500 text-ink-950">
              <BellRing :size="18" />
            </span>
            <div class="min-w-0 flex-1">
              <h2 id="push-prompt-title" class="text-[14px] font-semibold tracking-[-0.01em]">
                Get alerts even when BOL is closed.
              </h2>
              <p class="mt-1 text-[12px] leading-relaxed text-ink-900/55">
                Turn on browser notifications for this device. You will hear about new bookings, updates and messages as they happen.
              </p>
            </div>
            <button
              type="button"
              class="flex size-8 shrink-0 items-center justify-center rounded-lg text-ink-900/40 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/10"
              aria-label="Close alert prompt"
              @click="dismissPushPrompt"
            >
              <X :size="16" />
            </button>
          </div>
          <div class="mt-5 flex flex-col gap-2">
            <button
              type="button"
              class="inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-2.5 text-[13px] font-semibold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 disabled:opacity-60"
              :disabled="enabling"
              @click="enableBrowserPush"
            >
              <BolLoader v-if="enabling" :size="15" />
              <Smartphone v-else :size="15" />
              {{ enabling ? 'Turning on…' : 'Turn on alerts' }}
            </button>
            <button
              type="button"
              class="min-h-10 w-full rounded-full px-4 py-2 text-[12.5px] font-medium text-ink-900/55 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/5"
              @click="dismissPushPrompt"
            >
              Not now
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
