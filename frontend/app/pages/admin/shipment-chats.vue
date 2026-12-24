<script setup lang="ts">
import {
  CircleAlert,
  Copy,
  Flag,
  MessageCircle,
  RefreshCw,
  Search,
  Send,
  ShieldCheck,
  X,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Shipment chats · Admin', robots: 'noindex' })

interface ChatListItem {
  conversation_id: string
  delivery_id: string
  status: string
  can_send: boolean
  closed_at: string | null
  read_only_at: string | null
  updated_at: string
  tracking_code: string | null
  delivery_status: string
  request_status: string
  provider_name: string
  customer_name: string | null
  customer_email: string | null
  sender_name: string
  receiver_name: string
  message_count: number
  open_flags: number
  total_flags: number
  last_message: string | null
  last_message_at: string | null
}

interface ChatFlag {
  id: string
  conversation_id: string
  delivery_id: string
  message_id: string | null
  category: string
  note: string
  status: 'open' | 'resolved' | 'dismissed'
  flagged_by_name: string
  flagged_by_role: string
  resolved_by_name: string
  resolution_note: string
  resolved_at: string | null
  created_at: string
}

interface ChatEvent {
  id: string
  actor_name: string
  actor_email: string
  actor_role: string
  action: string
  note: string
  message_id: string | null
  flag_id: string | null
  metadata: Record<string, unknown>
  ip: string
  user_agent: string
  created_at: string
}

interface ChatMessage {
  id: string
  sender_role: string
  sender_name: string
  body: string
  attachment_url: string | null
  attachment_name: string | null
  created_at: string
  read_by: Array<{ name: string; role: string; read_at: string }>
}

interface ChatDetail {
  delivery: {
    id: string
    tracking_code: string | null
    status: string
    request_status: string
    provider_name: string
    customer_name: string | null
    customer_email: string | null
    driver_name: string | null
    has_driver: boolean
    reference: string
  }
  conversation: {
    id: string
    delivery_id: string
    status: string
    can_send: boolean
    closed_at: string | null
    read_only_at: string | null
  }
  messages: ChatMessage[]
  flags: ChatFlag[]
  events: ChatEvent[]
  me: {
    role: string
    role_label: string
    name: string
    can_intervene: boolean
    can_moderate: boolean
  }
}

const { api } = useApi()
const route = useRoute()

const items = ref<ChatListItem[]>([])
const loading = ref(true)
const loadError = ref('')
const search = ref('')
const flaggedOnly = ref(false)

const selectedId = ref('')
const detail = ref<ChatDetail | null>(null)
const detailLoading = ref(false)
const detailError = ref('')

const actionError = ref('')
const actionBusy = ref(false)

const flagTarget = ref<string | 'conversation' | ''>('')
const flagCategory = ref('delivery_issue')
const flagNote = ref('')

const resolvingFlagId = ref('')
const resolutionNote = ref('')

const replyBody = ref('')
const replyBusy = ref(false)

const categoryOptions = [
  { value: 'delivery_issue', label: 'Delivery issue' },
  { value: 'cancellation', label: 'Cancellation' },
  { value: 'payment', label: 'Payment' },
  { value: 'complaint', label: 'Complaint' },
  { value: 'abuse', label: 'Abuse or threats' },
  { value: 'other', label: 'Other' },
]

const roleLabels: Record<string, string> = {
  customer: 'Shipper',
  provider: 'Provider',
  driver: 'Driver',
  support: 'BOL support',
}

const statusLabels: Record<string, string> = {
  open: 'Open',
  grace: 'Grace period',
  read_only: 'Read only',
}

const actionLabels: Record<string, string> = {
  viewed: 'Viewed the conversation',
  message_sent: 'Sent a message as BOL support',
  flagged_message: 'Flagged a message',
  flagged_conversation: 'Flagged the conversation',
  flag_resolved: 'Resolved a flag',
  flag_dismissed: 'Dismissed a flag',
  flag_reopened: 'Reopened a flag',
}

const openConversationFlags = computed(() =>
  (detail.value?.flags ?? []).filter((flag) => !flag.message_id && flag.status === 'open'),
)

const openMessageFlagIds = computed(() => {
  const map = new Map<string, ChatFlag>()
  for (const flag of detail.value?.flags ?? []) {
    if (flag.message_id && flag.status === 'open') map.set(flag.message_id, flag)
  }
  return map
})

function categoryLabel(value: string) {
  return categoryOptions.find((option) => option.value === value)?.label || 'Other'
}

function formatDateTime(value: string | null) {
  if (!value) return 'Not set'
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function formatTime(value: string) {
  return new Date(value).toLocaleTimeString('en-NG', { hour: '2-digit', minute: '2-digit' })
}

function statusText(item: { status?: string; delivery_status?: string }) {
  if (item.status) return statusLabels[item.status] || item.status
  return (item.delivery_status || '').replaceAll('_', ' ')
}

function referenceOf(item: ChatListItem) {
  return item.tracking_code || item.delivery_id
}

async function loadList() {
  loading.value = true
  loadError.value = ''
  try {
    const params = new URLSearchParams()
    if (search.value.trim()) params.set('q', search.value.trim())
    if (flaggedOnly.value) params.set('flagged', '1')
    const query = params.toString()
    const result = await api<{ conversations: ChatListItem[] }>(
      `/admin/shipment-chats${query ? `?${query}` : ''}`,
    )
    items.value = result.conversations || []
  } catch (error) {
    loadError.value = apiErrorMessage(error, 'Could not load shipment chats.')
  } finally {
    loading.value = false
  }
}

async function loadDetail(id: string) {
  detailLoading.value = true
  detailError.value = ''
  try {
    detail.value = await api<ChatDetail>(`/admin/shipment-chats/${id}`)
  } catch (error) {
    detailError.value = apiErrorMessage(error, 'Could not load this conversation.')
    detail.value = null
  } finally {
    detailLoading.value = false
  }
}

function openDetail(id: string) {
  selectedId.value = id
  detail.value = null
  actionError.value = ''
  flagTarget.value = ''
  resolvingFlagId.value = ''
  replyBody.value = ''
  void loadDetail(id)
}

function closeDetail() {
  selectedId.value = ''
  detail.value = null
  detailError.value = ''
  actionError.value = ''
}

function refreshDetail() {
  if (!selectedId.value) return
  actionError.value = ''
  void loadDetail(selectedId.value)
}

async function copyReference() {
  if (!detail.value) return
  const text = detail.value.delivery.reference
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    // Clipboard access can be blocked. The reference stays visible on screen.
  }
}

function startFlag(target: string | 'conversation') {
  actionError.value = ''
  flagTarget.value = target
  flagCategory.value = target === 'conversation' ? 'cancellation' : 'delivery_issue'
  flagNote.value = ''
}

async function submitFlag() {
  if (!selectedId.value || !flagTarget.value || actionBusy.value) return
  if (flagTarget.value !== 'conversation' && !flagNote.value.trim()) {
    actionError.value = 'Add a short note that explains this flag.'
    return
  }
  actionBusy.value = true
  actionError.value = ''
  try {
    await api(`/admin/shipment-chats/${selectedId.value}/flags`, {
      method: 'POST',
      body: {
        message_id: flagTarget.value === 'conversation' ? undefined : flagTarget.value,
        category: flagCategory.value,
        note: flagNote.value.trim(),
      },
    })
    flagTarget.value = ''
    flagNote.value = ''
    await loadDetail(selectedId.value)
  } catch (error) {
    actionError.value = apiErrorMessage(error, 'Could not save this flag.')
  } finally {
    actionBusy.value = false
  }
}

async function updateFlag(flagId: string, status: 'resolved' | 'dismissed' | 'open') {
  if (actionBusy.value) return
  const note = resolutionNote.value.trim()
  if (status !== 'open' && !note) {
    actionError.value = 'Add a short note that explains this decision.'
    return
  }
  actionBusy.value = true
  actionError.value = ''
  try {
    await api(`/admin/shipment-chats/flags/${flagId}`, {
      method: 'PATCH',
      body: { status, resolution_note: note },
    })
    resolvingFlagId.value = ''
    resolutionNote.value = ''
    if (selectedId.value) await loadDetail(selectedId.value)
  } catch (error) {
    actionError.value = apiErrorMessage(error, 'Could not update this flag.')
  } finally {
    actionBusy.value = false
  }
}

async function sendReply() {
  if (!selectedId.value || !detail.value?.me.can_intervene || replyBusy.value) return
  const body = replyBody.value.trim()
  if (!body) return
  replyBusy.value = true
  actionError.value = ''
  try {
    await api(`/shipments/${selectedId.value}/chat/messages`, { method: 'POST', body: { body } })
    replyBody.value = ''
    await loadDetail(selectedId.value)
  } catch (error) {
    actionError.value = apiErrorMessage(error, 'Could not send this reply.')
  } finally {
    replyBusy.value = false
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') closeDetail()
}

onMounted(async () => {
  await loadList()
  const deliveryId = typeof route.query.delivery === 'string' ? route.query.delivery : ''
  if (deliveryId) openDetail(deliveryId)
})
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero rounded-xl border p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="max-w-[65ch]">
          <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
            Shipment chats
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            Read shipment conversations, flag evidence for investigation and keep an audit trail of every staff action.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-[12px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
          :disabled="loading"
          @click="loadList"
        >
          <RefreshCw :size="14" :class="loading ? 'motion-safe:animate-spin' : ''" /> Refresh
        </button>
      </div>
    </header>

    <form class="dash-panel mt-4 flex flex-wrap items-center gap-2 rounded-xl border p-2.5" @submit.prevent="loadList">
      <label class="sr-only" for="chat-admin-search">Search shipment chats</label>
      <div class="relative min-w-[220px] flex-1">
        <Search :size="14" class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-900/35" />
        <input
          id="chat-admin-search"
          v-model="search"
          type="search"
          placeholder="Search tracking code, provider, customer or id"
          class="h-11 w-full rounded-xl border border-ink-900/10 bg-canvas pr-3 pl-9 text-[12px] text-ink-900/80 placeholder:text-ink-900/35 focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none dark:border-white/10 dark:bg-white/5"
        />
      </div>
      <label class="inline-flex min-h-11 cursor-pointer items-center gap-2 px-2 text-[12px] font-medium text-ink-900/70">
        <input v-model="flaggedOnly" type="checkbox" class="size-4 rounded border-slate-300" @change="loadList" />
        Open flags only
      </label>
      <button
        type="submit"
        class="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-accent-500 px-4 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
        :disabled="loading"
      >
        Search
      </button>
    </form>

    <p
      v-if="loadError"
      role="alert"
      class="mt-3 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
    >
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ loadError }}
    </p>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex items-center gap-2.5 border-b border-ink-900/8 px-4 py-3.5">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700">
          <MessageCircle :size="15" />
        </span>
        <div>
          <h2 class="text-[13.5px] font-semibold">Conversations</h2>
          <p class="text-[11px] text-ink-900/45">
            {{ items.length }} shown. Open one to read the full history.
          </p>
        </div>
      </div>

      <div v-if="loading && items.length === 0" class="flex items-center gap-2 p-6 text-[12.5px] text-ink-900/50">
        <BolLoader :size="15" /> Loading conversations…
      </div>

      <div v-else-if="items.length === 0" class="p-8 text-center">
        <p class="text-[13px] font-medium">No conversations found</p>
        <p class="mt-1 text-[11.5px] text-ink-900/50">
          Try a different search, or clear the open flags filter.
        </p>
      </div>

      <ul v-else class="divide-y divide-ink-900/8">
        <li v-for="item in items" :key="item.conversation_id">
          <button
            type="button"
            class="flex w-full cursor-pointer flex-wrap items-start justify-between gap-3 p-4 text-left transition hover:bg-brand-50/40 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
            @click="openDetail(item.delivery_id)"
          >
            <div class="min-w-0 flex-1">
              <p class="text-[12px] font-semibold">
                {{ referenceOf(item) }}
                <span class="font-normal text-ink-900/50">, {{ item.provider_name }}</span>
              </p>
              <p class="mt-0.5 truncate text-[11px] text-ink-900/55">
                {{ item.customer_name || item.sender_name }} → {{ item.receiver_name }}
              </p>
              <p v-if="item.last_message" class="mt-1 line-clamp-2 text-[11px] leading-relaxed text-ink-900/50">
                {{ item.last_message }}
              </p>
            </div>
            <div class="flex shrink-0 flex-col items-end gap-1 text-right">
              <span
                v-if="item.open_flags"
                class="inline-flex items-center gap-1 rounded-full bg-accent-100 px-2 py-0.5 text-[10px] font-semibold text-accent-800"
              >
                <Flag :size="10" /> {{ item.open_flags }} open {{ item.open_flags === 1 ? 'flag' : 'flags' }}
              </span>
              <span class="text-[10.5px] text-ink-900/45">
                {{ statusText(item) }}, {{ item.message_count }} {{ item.message_count === 1 ? 'message' : 'messages' }}
              </span>
              <span class="text-[10px] text-ink-900/40">{{ formatDateTime(item.last_message_at || item.updated_at) }}</span>
            </div>
          </button>
        </li>
      </ul>
    </section>

    <Teleport to="body">
      <div
        v-if="selectedId"
        class="fixed inset-0 z-[85] flex items-end justify-center bg-ink-950/45 sm:items-center sm:px-4 sm:py-6"
        role="dialog"
        aria-modal="true"
        aria-label="Shipment conversation review"
        @click.self="closeDetail"
        @keydown="onKeydown"
      >
        <div class="flex max-h-[94dvh] w-full flex-col overflow-hidden rounded-t-2xl border border-ink-900/10 bg-surface shadow-2xl sm:max-h-[min(860px,92dvh)] sm:max-w-3xl sm:rounded-2xl">
          <header class="flex items-start justify-between gap-3 border-b border-ink-900/8 px-4 py-3.5 sm:px-5">
            <div class="min-w-0">
              <h2 class="truncate text-[14px] font-semibold">
                <template v-if="detail">Shipment {{ detail.delivery.reference }}</template>
                <template v-else>Conversation</template>
              </h2>
              <p v-if="detail" class="mt-0.5 truncate text-[11px] text-ink-900/55">
                {{ detail.delivery.provider_name }}
                <template v-if="detail.delivery.customer_name">, {{ detail.delivery.customer_name }}</template>
                <template v-if="detail.delivery.driver_name">, driver {{ detail.delivery.driver_name }}</template>
              </p>
              <button
                v-if="detail"
                type="button"
                class="mt-1 inline-flex min-h-8 items-center gap-1 rounded-lg text-[10.5px] font-medium text-ink-900/50 transition hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                @click="copyReference"
              >
                <Copy :size="11" /> Copy reference
              </button>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <button
                type="button"
                class="inline-flex size-11 items-center justify-center rounded-xl text-ink-900/60 transition hover:bg-canvas hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                aria-label="Refresh conversation"
                :disabled="detailLoading"
                @click="refreshDetail"
              >
                <RefreshCw :size="16" :class="detailLoading ? 'motion-safe:animate-spin' : ''" />
              </button>
              <button
                type="button"
                class="inline-flex size-11 items-center justify-center rounded-xl text-ink-900/60 transition hover:bg-canvas hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                aria-label="Close conversation review"
                @click="closeDetail"
              >
                <X :size="18" />
              </button>
            </div>
          </header>

          <div v-if="detailError" role="alert" class="m-4 flex flex-col items-center gap-3 rounded-xl border border-red-200 bg-red-50 p-5 text-center">
            <p class="inline-flex items-center gap-1.5 text-[12.5px] text-red-700">
              <CircleAlert :size="14" /> {{ detailError }}
            </p>
            <button
              type="button"
              class="inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 bg-surface px-4 text-[12px] font-semibold text-ink-900"
              @click="refreshDetail"
            >
              Try again
            </button>
          </div>

          <div v-else-if="detailLoading && !detail" class="flex min-h-[220px] items-center justify-center gap-2 p-6 text-[12.5px] text-ink-900/50">
            <BolLoader :size="16" /> Loading conversation…
          </div>

          <div v-else-if="detail" class="flex-1 overflow-y-auto">
            <div
              class="px-4 py-2.5 text-[11.5px] leading-relaxed sm:px-5"
              :class="detail.me.can_intervene ? 'bg-canvas text-ink-900/65' : 'bg-accent-50 text-ink-900/75'"
              role="status"
            >
              <template v-if="detail.me.can_intervene">
                <ShieldCheck :size="12" class="mr-1 inline" />
                Admin access. You can reply as BOL support. Every reply is visible to both sides and saved to the audit trail. This conversation is {{ statusText(detail.conversation).toLowerCase() }}.
              </template>
              <template v-else>
                <Flag :size="12" class="mr-1 inline" />
                Read-only access. You can read the history and flag messages. Only an admin can send a reply. This conversation is {{ statusText(detail.conversation).toLowerCase() }}.
              </template>
            </div>

            <p v-if="actionError" role="alert" class="mx-4 mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[11.5px] text-red-700 sm:mx-5">
              {{ actionError }}
            </p>

            <section class="px-4 pt-4 sm:px-5">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h3 class="text-[12.5px] font-semibold">Investigation flags</h3>
                <button
                  v-if="openConversationFlags.length === 0"
                  type="button"
                  class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/15 bg-surface px-3 text-[11.5px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                  @click="startFlag('conversation')"
                >
                  <Flag :size="13" /> Flag conversation
                </button>
              </div>

              <form
                v-if="flagTarget"
                class="mt-2 rounded-xl border border-ink-900/10 bg-canvas p-3"
                @submit.prevent="submitFlag"
              >
                <p class="text-[11.5px] font-semibold">
                  {{ flagTarget === 'conversation' ? 'Flag the whole conversation' : 'Flag this message' }}
                </p>
                <label class="mt-2 block text-[10.5px] font-medium text-ink-900/60" for="flag-category">Reason</label>
                <select
                  id="flag-category"
                  v-model="flagCategory"
                  class="mt-1 h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[12px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                >
                  <option v-for="option in categoryOptions" :key="option.value" :value="option.value">
                    {{ option.label }}
                  </option>
                </select>
                <label class="mt-2 block text-[10.5px] font-medium text-ink-900/60" for="flag-note">Note for the investigation</label>
                <textarea
                  id="flag-note"
                  v-model="flagNote"
                  rows="2"
                  maxlength="1000"
                  placeholder="What should reviewers check?"
                  class="mt-1 w-full resize-none rounded-xl border border-ink-900/15 bg-surface px-3 py-2 text-[12px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                />
                <div class="mt-2 flex flex-wrap justify-end gap-2">
                  <button
                    type="button"
                    class="inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 bg-surface px-3 text-[11.5px] font-semibold"
                    @click="flagTarget = ''"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="actionBusy"
                    class="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-accent-500 px-4 text-[11.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                  >
                    <BolLoader v-if="actionBusy" :size="13" />
                    Save flag
                  </button>
                </div>
              </form>

              <p v-if="detail.flags.length === 0" class="mt-2 text-[11.5px] text-ink-900/50">
                No flags on this conversation yet.
              </p>

              <ul v-else class="mt-2 space-y-2">
                <li
                  v-for="flag in detail.flags"
                  :key="flag.id"
                  class="rounded-xl border border-ink-900/10 p-3"
                  :class="flag.status === 'open' ? 'bg-accent-50/60' : 'bg-surface'"
                >
                  <div class="flex flex-wrap items-start justify-between gap-2">
                    <div class="min-w-0">
                      <p class="text-[11.5px] font-semibold">
                        {{ categoryLabel(flag.category) }}, {{ flag.message_id ? 'message flag' : 'conversation flag' }}
                      </p>
                      <p class="mt-0.5 text-[10.5px] text-ink-900/50">
                        {{ statusLabels[flag.status] || flag.status }}. Flagged by {{ flag.flagged_by_name || 'Staff' }} on {{ formatDateTime(flag.created_at) }}.
                      </p>
                    </div>
                    <button
                      v-if="flag.status === 'open'"
                      type="button"
                      class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/15 bg-surface px-3 text-[11px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                      @click="resolvingFlagId = resolvingFlagId === flag.id ? '' : flag.id; resolutionNote = ''"
                    >
                      {{ resolvingFlagId === flag.id ? 'Close' : 'Review flag' }}
                    </button>
                    <button
                      v-else
                      type="button"
                      class="inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 bg-surface px-3 text-[11px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                      @click="resolvingFlagId = resolvingFlagId === flag.id ? '' : flag.id; resolutionNote = ''"
                    >
                      {{ resolvingFlagId === flag.id ? 'Close' : 'Reopen' }}
                    </button>
                  </div>
                  <p v-if="flag.note" class="mt-1.5 text-[11.5px] leading-relaxed text-ink-900/70">{{ flag.note }}</p>
                  <p v-if="flag.resolved_at" class="mt-1 text-[10.5px] text-ink-900/50">
                    {{ flag.status === 'dismissed' ? 'Dismissed' : 'Resolved' }} by {{ flag.resolved_by_name || 'Staff' }} on {{ formatDateTime(flag.resolved_at) }}.
                    <template v-if="flag.resolution_note"> {{ flag.resolution_note }}</template>
                  </p>

                  <form
                    v-if="resolvingFlagId === flag.id"
                    class="mt-2"
                    @submit.prevent="updateFlag(flag.id, flag.status === 'open' ? 'resolved' : 'open')"
                  >
                    <label class="block text-[10.5px] font-medium text-ink-900/60" :for="`resolution-${flag.id}`">
                      {{ flag.status === 'open' ? 'Resolution note' : 'Reopen note' }}
                    </label>
                    <textarea
                      :id="`resolution-${flag.id}`"
                      v-model="resolutionNote"
                      rows="2"
                      maxlength="1000"
                      :placeholder="flag.status === 'open' ? 'What did you find?' : 'Why reopen this flag?'"
                      class="mt-1 w-full resize-none rounded-xl border border-ink-900/15 bg-surface px-3 py-2 text-[12px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                    />
                    <div class="mt-2 flex flex-wrap justify-end gap-2">
                      <button
                        v-if="flag.status === 'open'"
                        type="button"
                        :disabled="actionBusy"
                        class="inline-flex min-h-11 items-center rounded-xl border border-ink-900/15 bg-surface px-3 text-[11.5px] font-semibold disabled:opacity-50"
                        @click="updateFlag(flag.id, 'dismissed')"
                      >
                        Dismiss flag
                      </button>
                      <button
                        type="submit"
                        :disabled="actionBusy"
                        class="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-accent-500 px-4 text-[11.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                      >
                        <BolLoader v-if="actionBusy" :size="13" />
                        {{ flag.status === 'open' ? 'Mark resolved' : 'Reopen flag' }}
                      </button>
                    </div>
                  </form>
                </li>
              </ul>
            </section>

            <section class="px-4 pt-5 sm:px-5">
              <h3 class="text-[12.5px] font-semibold">Conversation history</h3>
              <p class="text-[10.5px] text-ink-900/45">
                Messages cannot be edited or deleted. Times are shown in your local timezone.
              </p>

              <p v-if="detail.messages.length === 0" class="mt-3 text-[11.5px] text-ink-900/50">
                There are no messages in this conversation yet.
              </p>

              <ol v-else class="mt-3 space-y-3">
                <li
                  v-for="message in detail.messages"
                  :key="message.id"
                  class="rounded-xl border border-ink-900/10 p-3"
                  :class="message.sender_role === 'support' ? 'bg-accent-50/50' : 'bg-canvas'"
                >
                  <div class="flex flex-wrap items-start justify-between gap-2">
                    <div class="min-w-0">
                      <p class="text-[11.5px] font-semibold">
                        {{ message.sender_name }}
                        <span class="font-normal text-ink-900/55">, {{ roleLabels[message.sender_role] || message.sender_role }}</span>
                      </p>
                      <p class="mt-0.5 text-[10px] text-ink-900/45">{{ formatDateTime(message.created_at) }}, {{ formatTime(message.created_at) }}</p>
                    </div>
                    <span
                      v-if="openMessageFlagIds.has(message.id)"
                      class="inline-flex items-center gap-1 rounded-full bg-accent-100 px-2 py-0.5 text-[10px] font-semibold text-accent-800"
                    >
                      <Flag :size="10" /> Flagged
                    </span>
                    <span
                      v-else
                      class="text-[10px] text-ink-900/40"
                    >ID {{ message.id.slice(0, 8) }}</span>
                  </div>

                  <p v-if="message.body" class="mt-2 text-[12px] leading-relaxed whitespace-pre-line text-ink-900/85">
                    {{ message.body }}
                  </p>
                  <a
                    v-if="message.attachment_url"
                    :href="message.attachment_url"
                    target="_blank"
                    rel="noopener"
                    class="mt-2 block overflow-hidden rounded-xl border border-ink-900/10 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none"
                  >
                    <img
                      :src="message.attachment_url"
                      :alt="message.attachment_name || 'Shared image'"
                      loading="lazy"
                      class="max-h-52 w-auto max-w-full object-contain"
                    />
                  </a>

                  <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
                    <p class="text-[10px] text-ink-900/45">
                      <template v-if="message.read_by.length">
                        Seen by {{ message.read_by.map((entry) => entry.name).join(', ') }}
                      </template>
                      <template v-else>No read receipt from the other side yet.</template>
                    </p>
                    <button
                      v-if="!openMessageFlagIds.has(message.id)"
                      type="button"
                      class="inline-flex min-h-10 items-center gap-1.5 rounded-lg border border-ink-900/15 bg-surface px-3 text-[11px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                      @click="startFlag(message.id)"
                    >
                      <Flag :size="12" /> Flag message
                    </button>
                  </div>
                </li>
              </ol>
            </section>

            <section class="px-4 pt-5 sm:px-5">
              <h3 class="text-[12.5px] font-semibold">Audit trail</h3>
              <p class="text-[10.5px] text-ink-900/45">Every staff view and action on this conversation, newest first.</p>
              <p v-if="detail.events.length === 0" class="mt-2 text-[11.5px] text-ink-900/50">No staff access recorded yet.</p>
              <ul v-else class="mt-2 space-y-2">
                <li v-for="event in detail.events" :key="event.id" class="rounded-xl border border-ink-900/10 px-3 py-2.5">
                  <p class="text-[11.5px] font-medium">
                    {{ event.actor_name || 'Staff' }}
                    <span class="font-normal text-ink-900/50">, {{ event.actor_role || 'platform' }}</span>
                  </p>
                  <p class="mt-0.5 text-[11px] text-ink-900/65">{{ actionLabels[event.action] || event.action }}</p>
                  <p v-if="event.note" class="mt-1 text-[11px] leading-relaxed text-ink-900/60">Note: {{ event.note }}</p>
                  <p class="mt-0.5 text-[10px] text-ink-900/45">{{ formatDateTime(event.created_at) }}</p>
                </li>
              </ul>
            </section>

            <section class="px-4 pt-5 pb-5 sm:px-5">
              <template v-if="detail.me.can_intervene">
                <h3 class="text-[12.5px] font-semibold">Reply as BOL support</h3>
                <p class="text-[10.5px] leading-relaxed text-ink-900/45">
                  Both sides see this message. It is signed with your name and saved to the audit trail.
                </p>
                <form class="mt-2" @submit.prevent="sendReply">
                  <label for="admin-chat-reply" class="sr-only">Reply message</label>
                  <textarea
                    id="admin-chat-reply"
                    v-model="replyBody"
                    rows="2"
                    maxlength="4000"
                    placeholder="Write a reply to the shipper and provider"
                    class="w-full resize-none rounded-xl border border-ink-900/15 bg-surface px-3 py-2.5 text-[12px] leading-relaxed focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
                  />
                  <div class="mt-2 flex justify-end">
                    <button
                      type="submit"
                      :disabled="!replyBody.trim() || replyBusy || !detail.conversation.can_send"
                      class="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-accent-500 px-4 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:cursor-not-allowed disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                    >
                      <BolLoader v-if="replyBusy" :size="14" />
                      <Send v-else :size="14" />
                      Send reply
                    </button>
                  </div>
                  <p v-if="!detail.conversation.can_send" class="mt-1.5 text-[10.5px] text-ink-900/50">
                    This conversation is read-only, so new replies are off.
                  </p>
                </form>
              </template>
              <p v-else class="rounded-xl bg-canvas px-3 py-3 text-[11.5px] leading-relaxed text-ink-900/60">
                Support accounts cannot send messages in shipment chats. Ask a platform admin to reply if the shipper or provider needs an answer from BOL.
              </p>
            </section>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
