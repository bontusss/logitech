<script setup lang="ts">
import { Bell, BellRing, CheckCheck, Loader2, Smartphone } from 'lucide-vue-next'

const open = ref(false)
const root = ref<HTMLElement | null>(null)
const panel = ref<HTMLElement | null>(null)
const panelStyle = ref<Record<string, string>>({})
const enabling = ref(false)
const { user } = useAuth()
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
    await enablePush()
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
    startPolling()
  },
  { immediate: true },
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
        <Loader2 :size="14" class="animate-spin" /> Loading…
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
  </div>
</template>
