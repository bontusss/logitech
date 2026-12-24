<script setup lang="ts">
import { CircleAlert, ImagePlus, RefreshCw, Send, X } from 'lucide-vue-next'

interface ChatRead {
  user_id: string | null
  driver_id: string | null
  name: string
  role: string
  read_at: string
}

interface ChatMessage {
  id: string
  conversation_id: string
  delivery_id: string
  sender_user_id: string | null
  sender_driver_id: string | null
  sender_role: string
  sender_name: string
  body: string
  attachment_url: string | null
  attachment_name: string | null
  attachment_content_type: string | null
  attachment_size_bytes: number | null
  created_at: string
  read_by: ChatRead[]
  mine: boolean
}

interface ChatConversation {
  id: string
  delivery_id: string
  status: 'open' | 'grace' | 'read_only'
  can_send: boolean
  closed_at: string | null
  read_only_at: string | null
}

interface ChatPayload {
  conversation: ChatConversation
  messages: ChatMessage[]
  unread: number
  me: { role: string; role_label: string; name: string }
  participants: { provider_name: string; customer_name: string | null; driver_name: string | null; has_driver: boolean }
  reference: string
}

const props = defineProps<{
  open: boolean
  deliveryId: string | null
  /** What to call the other side, when the page already knows it. */
  counterpartName?: string
  /** Rider portal slug. When set, the chat uses the public rider endpoints. */
  riderToken?: string
}>()
const emit = defineEmits<{ close: []; read: [deliveryId: string]; unavailable: [deliveryId: string] }>()

const { api, baseURL } = useApi()

const loading = ref(true)
const loadError = ref('')
const messages = ref<ChatMessage[]>([])
const conversation = ref<ChatConversation | null>(null)
const me = ref<ChatPayload['me'] | null>(null)
const participants = ref<ChatPayload['participants'] | null>(null)
const reference = ref('')
const draft = ref('')
const sending = ref(false)
const uploading = ref(false)
const sendError = ref('')
const connected = ref(false)
const refreshing = ref(false)

const listRef = ref<HTMLDivElement | null>(null)
const inputRef = ref<HTMLTextAreaElement | null>(null)
const fileRef = ref<HTMLInputElement | null>(null)

const MAX_IMAGE_BYTES = 10 * 1024 * 1024
let socket: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let pollTimer: ReturnType<typeof setInterval> | null = null
let reconnectAttempts = 0
let disposed = false

const canSend = computed(() => !!conversation.value?.can_send)
const isReadOnly = computed(() => !!conversation.value && !conversation.value.can_send)
const chatTitle = computed(() => {
  if (props.counterpartName) return props.counterpartName
  if (me.value?.role === 'customer') return participants.value?.provider_name || 'Provider'
  if (participants.value?.customer_name) return participants.value.customer_name
  return 'Customer'
})

const readOnlyNote = computed(() => {
  const conv = conversation.value
  if (!conv || conv.can_send) return ''
  if (conv.read_only_at) {
    return `This shipment is closed. The chat is read-only since ${formatDateTime(conv.read_only_at)}. The history stays here.`
  }
  return 'This shipment is closed. The chat is read-only. The history stays here.'
})

const graceNote = computed(() => {
  const conv = conversation.value
  if (!conv || conv.status !== 'grace' || !conv.read_only_at) return ''
  return `This shipment is closed. You can still send messages until ${formatDateTime(conv.read_only_at)}. After that, the chat becomes read-only.`
})

function formatTime(value: string) {
  return new Date(value).toLocaleTimeString('en-NG', { hour: '2-digit', minute: '2-digit' })
}

function formatDateTime(value: string) {
  return new Date(value).toLocaleString('en-NG', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function dateKey(value: string) {
  return new Date(value).toDateString()
}

function dateLabel(value: string) {
  const date = new Date(value)
  const today = new Date()
  const yesterday = new Date()
  yesterday.setDate(today.getDate() - 1)
  if (date.toDateString() === today.toDateString()) return 'Today'
  if (date.toDateString() === yesterday.toDateString()) return 'Yesterday'
  return date.toLocaleDateString('en-NG', { day: 'numeric', month: 'long', year: 'numeric' })
}

function showDateBefore(index: number) {
  if (index === 0) return true
  return dateKey(messages.value[index - 1]!.created_at) !== dateKey(messages.value[index]!.created_at)
}

function seenBy(message: ChatMessage) {
  if (!message.mine || message.read_by.length === 0) return ''
  const names = message.read_by.map((entry) => entry.name).filter(Boolean)
  if (names.length === 0) return 'Seen'
  return `Seen by ${names[0]}`
}

function chatBase(deliveryId: string) {
  if (props.riderToken) {
    return `/public/riders/${encodeURIComponent(props.riderToken)}/deliveries/${deliveryId}/chat`
  }
  return `/shipments/${deliveryId}/chat`
}

function scrollToBottom() {
  nextTick(() => {
    const el = listRef.value
    if (el) el.scrollTop = el.scrollHeight
  })
}

function upsertMessage(message: ChatMessage) {
  const existing = messages.value.findIndex((entry) => entry.id === message.id)
  if (existing >= 0) {
    messages.value[existing] = message
    return false
  }
  messages.value.push(message)
  return true
}

async function markRead() {
  if (!props.deliveryId) return
  try {
    await api(`${chatBase(props.deliveryId)}/read`, { method: 'POST', body: {} })
    emit('read', props.deliveryId)
  } catch {
    // A failed read receipt is not worth an error message. The next message marks it.
  }
}

async function load(silent = false) {
  const deliveryId = props.deliveryId
  if (!deliveryId) return
  if (!silent) {
    loading.value = true
    loadError.value = ''
  } else {
    refreshing.value = true
  }
  try {
    const payload = await api<ChatPayload>(chatBase(deliveryId))
    if (deliveryId !== props.deliveryId) return
    messages.value = payload.messages
    conversation.value = payload.conversation
    me.value = payload.me
    participants.value = payload.participants
    reference.value = payload.reference
    if (payload.unread > 0) void markRead()
    if (!silent) scrollToBottom()
  } catch (error) {
    const code = (error as { data?: { error?: { code?: string } } })?.data?.error?.code
    if (code === 'chat_unavailable' || code === 'chat_not_open') {
      emit('unavailable', deliveryId)
      emit('close')
      return
    }
    if (!silent) loadError.value = apiErrorMessage(error, 'Could not load this chat. Try again.')
  } finally {
    if (!silent) loading.value = false
    refreshing.value = false
  }
}

function wsURL(deliveryId: string) {
  const base = baseURL.startsWith('http') ? baseURL : `${window.location.origin}${baseURL}`
  const url = new URL(base)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  url.pathname = `${url.pathname.replace(/\/$/, '')}${chatBase(deliveryId)}/ws`
  return url.toString()
}

function closeSocket() {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  if (socket) {
    socket.onclose = null
    socket.onmessage = null
    socket.onerror = null
    socket.close()
    socket = null
  }
  connected.value = false
}

function startPolling(deliveryId: string) {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (disposed || !props.open || props.deliveryId !== deliveryId) return
    if (!socket || socket.readyState !== WebSocket.OPEN) void load(true)
  }, 8000)
}

function connectSocket(deliveryId: string) {
  if (disposed || typeof window === 'undefined') return
  closeSocket()
  try {
    const ws = new WebSocket(wsURL(deliveryId))
    socket = ws
    ws.onopen = () => {
      if (socket !== ws) return
      connected.value = true
      reconnectAttempts = 0
    }
    ws.onmessage = (event) => {
      if (socket !== ws || props.deliveryId !== deliveryId) return
      let payload: { type?: string; delivery_id?: string; data?: Record<string, any> }
      try {
        payload = JSON.parse(String(event.data))
      } catch {
        return
      }
      if (payload.delivery_id && payload.delivery_id !== deliveryId) return
      if (payload.type === 'message.created' && payload.data?.message) {
        const message = payload.data.message as ChatMessage
        const added = upsertMessage(message)
        if (added) scrollToBottom()
        if (!message.mine) void markRead()
      } else if (payload.type === 'message.read' && payload.data) {
        const reader = payload.data as { user_id: string | null; driver_id: string | null; reader: string; role: string }
        for (const message of messages.value) {
          if (!message.mine) continue
          const already = message.read_by.some(
            (entry) =>
              (reader.user_id && entry.user_id === reader.user_id) ||
              (reader.driver_id && entry.driver_id === reader.driver_id),
          )
          if (!already) {
            message.read_by.push({
              user_id: reader.user_id ?? null,
              driver_id: reader.driver_id ?? null,
              name: reader.reader,
              role: reader.role,
              read_at: new Date().toISOString(),
            })
          }
        }
      }
    }
    ws.onerror = () => {
      // onclose handles reconnecting.
    }
    ws.onclose = () => {
      if (socket === ws) {
        socket = null
        connected.value = false
      }
      if (disposed || !props.open || props.deliveryId !== deliveryId) return
      startPolling(deliveryId)
      const delay = Math.min(15000, 1000 * 2 ** reconnectAttempts)
      reconnectAttempts += 1
      if (reconnectTimer) clearTimeout(reconnectTimer)
      reconnectTimer = setTimeout(() => {
        if (!disposed && props.open && props.deliveryId === deliveryId && !socket) connectSocket(deliveryId)
      }, delay)
    }
  } catch {
    startPolling(deliveryId)
  }
}

async function sendMessage() {
  if (sending.value || uploading.value || !props.deliveryId) return
  const body = draft.value.trim()
  if (!body) return
  if (!canSend.value) {
    sendError.value = 'This chat is read-only now.'
    return
  }
  sending.value = true
  sendError.value = ''
  const deliveryId = props.deliveryId
  try {
    const result = await api<{ message: ChatMessage }>(`${chatBase(deliveryId)}/messages`, {
      method: 'POST',
      body: { body },
    })
    if (deliveryId !== props.deliveryId) return
    upsertMessage(result.message)
    draft.value = ''
    scrollToBottom()
    nextTick(() => inputRef.value?.focus())
  } catch (error) {
    sendError.value = apiErrorMessage(error, 'Could not send the message. Try again.')
  } finally {
    sending.value = false
  }
}

async function uploadImage(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !props.deliveryId || uploading.value || sending.value) return
  if (!file.type.startsWith('image/')) {
    sendError.value = 'Choose an image file.'
    return
  }
  if (file.size > MAX_IMAGE_BYTES) {
    sendError.value = 'That image is larger than 10 MB. Choose a smaller one.'
    return
  }
  if (!canSend.value) {
    sendError.value = 'This chat is read-only now.'
    return
  }
  const deliveryId = props.deliveryId
  uploading.value = true
  sendError.value = ''
  try {
    const presign = await api<{
      file_id: string
      upload_url: string
      headers: Record<string, string> | null
      name: string
      content_type: string
      size_bytes: number
    }>(`${chatBase(deliveryId)}/attachments/presign`, {
      method: 'POST',
      body: { filename: file.name, content_type: file.type, size_bytes: file.size },
    })
    const response = await fetch(presign.upload_url, {
      method: 'PUT',
      headers: presign.headers ?? {},
      body: file,
    })
    if (!response.ok) throw new Error('upload failed')
    const completed = await api<{ url: string; name: string; content_type: string; size_bytes: number }>(
      `${chatBase(deliveryId)}/attachments/${presign.file_id}/complete`,
      { method: 'POST', body: {} },
    )
    if (deliveryId !== props.deliveryId) return
    const body = draft.value.trim()
    const result = await api<{ message: ChatMessage }>(`${chatBase(deliveryId)}/messages`, {
      method: 'POST',
      body: {
        body,
        attachment_url: completed.url,
        attachment_name: completed.name,
        attachment_content_type: completed.content_type,
        attachment_size_bytes: completed.size_bytes,
      },
    })
    upsertMessage(result.message)
    draft.value = ''
    scrollToBottom()
  } catch (error) {
    sendError.value = apiErrorMessage(error, 'Could not send the image. Try again.')
  } finally {
    uploading.value = false
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    emit('close')
    return
  }
  if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
    event.preventDefault()
    void sendMessage()
  }
}

watch(
  () => [props.open, props.deliveryId] as const,
  ([isOpen, deliveryId]) => {
    if (isOpen && deliveryId) {
      disposed = false
      loadError.value = ''
      sendError.value = ''
      messages.value = []
      conversation.value = null
      draft.value = ''
      void load()
      connectSocket(deliveryId)
      nextTick(() => inputRef.value?.focus())
    } else {
      closeSocket()
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  disposed = true
  closeSocket()
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open && deliveryId"
      class="fixed inset-0 z-[85] flex items-end justify-center bg-ink-950/45 sm:items-center sm:px-4 sm:py-6"
      role="dialog"
      aria-modal="true"
      aria-label="Shipment chat"
      @click.self="emit('close')"
      @keydown="onKeydown"
    >
      <div
        class="flex max-h-[92dvh] w-full flex-col overflow-hidden rounded-t-2xl border border-ink-900/10 bg-surface shadow-2xl sm:max-h-[min(720px,88dvh)] sm:max-w-xl sm:rounded-2xl"
      >
        <header class="flex items-start justify-between gap-3 border-b border-ink-900/8 px-4 py-3 sm:px-5">
          <div class="min-w-0">
            <h2 class="truncate text-[14px] font-semibold">{{ chatTitle }}</h2>
            <p class="mt-0.5 text-[11px] text-ink-900/50">
              <template v-if="reference">Shipment {{ reference }}</template>
              <template v-if="participants?.driver_name && me?.role !== 'driver'">
                , driver {{ participants.driver_name }}
              </template>
            </p>
            <p v-if="!connected && !loading && !loadError" class="mt-0.5 inline-flex items-center gap-1 text-[10.5px] text-ink-900/45">
              <RefreshCw :size="10" class="motion-safe:animate-spin" :class="refreshing ? '' : 'motion-safe:animate-none'" />
              Reconnecting. Messages still update every few seconds.
            </p>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <button
              type="button"
              class="inline-flex size-11 items-center justify-center rounded-xl text-ink-900/60 transition hover:bg-canvas hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
              aria-label="Refresh messages"
              :disabled="loading || refreshing"
              @click="load(true)"
            >
              <RefreshCw :size="16" :class="refreshing ? 'motion-safe:animate-spin' : ''" />
            </button>
            <button
              type="button"
              class="inline-flex size-11 items-center justify-center rounded-xl text-ink-900/60 transition hover:bg-canvas hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
              aria-label="Close chat"
              @click="emit('close')"
            >
              <X :size="18" />
            </button>
          </div>
        </header>

        <div
          v-if="graceNote || readOnlyNote"
          class="px-4 py-2 text-[11.5px] leading-relaxed text-ink-900/65 sm:px-5"
          :class="readOnlyNote ? 'bg-canvas' : 'bg-accent-50 dark:bg-accent-50/60'"
          role="status"
        >
          {{ readOnlyNote || graceNote }}
        </div>

        <div ref="listRef" class="min-h-[200px] flex-1 overflow-y-auto px-4 py-4 sm:px-5" role="log" aria-live="polite" aria-label="Messages">
          <div v-if="loading" class="flex h-full min-h-[180px] items-center justify-center gap-2 text-[12.5px] text-ink-900/50">
            <BolLoader :size="16" /> Loading messages…
          </div>

          <div v-else-if="loadError" role="alert" class="flex flex-col items-center gap-3 py-10 text-center">
            <p class="inline-flex items-center gap-1.5 text-[12.5px] text-red-700 dark:text-red-300">
              <CircleAlert :size="14" /> {{ loadError }}
            </p>
            <button
              type="button"
              class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/15 px-4 text-[12px] font-semibold transition hover:bg-canvas motion-reduce:transition-none"
              @click="load()"
            >
              Try again
            </button>
          </div>

          <div v-else-if="messages.length === 0" class="flex h-full min-h-[180px] flex-col items-center justify-center px-4 text-center">
            <p class="text-[13px] font-medium">No messages yet</p>
            <p class="mt-1 max-w-[36ch] text-[11.5px] leading-relaxed text-ink-900/50">
              Ask about pickup, delivery or the package. Both sides see the message here.
            </p>
          </div>

          <template v-else>
            <template v-for="(message, index) in messages" :key="message.id">
              <p v-if="showDateBefore(index)" class="my-3 text-center text-[10.5px] text-ink-900/45">
                {{ dateLabel(message.created_at) }}
              </p>
              <div class="mt-2 flex flex-col" :class="message.mine ? 'items-end' : 'items-start'">
                <p v-if="!message.mine" class="mb-1 px-1 text-[10.5px] text-ink-900/50">
                  {{ message.sender_name }}
                </p>
                <div
                  class="max-w-[85%] rounded-2xl px-3.5 py-2.5 text-[12.5px] leading-relaxed break-words sm:max-w-[78%]"
                  :class="message.mine
                    ? 'rounded-br-md bg-ink-900 text-canvas'
                    : 'rounded-bl-md border border-ink-900/10 bg-canvas text-ink-900'"
                >
                  <a
                    v-if="message.attachment_url"
                    :href="message.attachment_url"
                    target="_blank"
                    rel="noopener"
                    class="block overflow-hidden rounded-xl border border-ink-900/10 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none"
                  >
                    <img
                      :src="message.attachment_url"
                      :alt="message.attachment_name || 'Shared image'"
                      loading="lazy"
                      class="max-h-56 w-auto max-w-full object-contain"
                    />
                  </a>
                  <p v-if="message.body" class="whitespace-pre-line" :class="message.attachment_url ? 'mt-2' : ''">
                    {{ message.body }}
                  </p>
                </div>
                <p class="mt-1 flex items-center gap-1.5 px-1 text-[10px] text-ink-900/45">
                  <span>{{ formatTime(message.created_at) }}</span>
                  <span v-if="seenBy(message)" class="text-ink-900/60">{{ seenBy(message) }}</span>
                </p>
              </div>
            </template>
          </template>
        </div>

        <footer class="border-t border-ink-900/8 bg-surface px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-3 sm:px-5">
          <p v-if="sendError" role="alert" class="mb-2 text-[11.5px] text-red-700 dark:text-red-300">
            {{ sendError }}
          </p>

          <div v-if="isReadOnly" class="rounded-xl bg-canvas px-3 py-3 text-[11.5px] leading-relaxed text-ink-900/60">
            You can still read old messages. New messages are off.
          </div>

          <form v-else class="flex items-end gap-2" @submit.prevent="sendMessage">
            <input
              ref="fileRef"
              type="file"
              accept="image/*"
              class="sr-only"
              aria-label="Attach an image"
              :disabled="uploading || sending"
              @change="uploadImage"
            />
            <button
              type="button"
              class="inline-flex size-11 shrink-0 items-center justify-center rounded-xl border border-ink-900/15 text-ink-900/70 transition hover:bg-canvas hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none"
              aria-label="Send an image"
              :disabled="uploading || sending"
              @click="fileRef?.click()"
            >
              <BolLoader v-if="uploading" :size="17" />
              <ImagePlus v-else :size="17" />
            </button>
            <label for="shipment-chat-input" class="sr-only">Message</label>
            <textarea
              id="shipment-chat-input"
              ref="inputRef"
              v-model="draft"
              rows="1"
              maxlength="4000"
              placeholder="Write a message"
              class="max-h-32 min-h-11 flex-1 resize-none rounded-xl border border-ink-900/15 bg-surface px-3 py-2.5 text-[12.5px] leading-relaxed placeholder:text-ink-900/40 focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
              @keydown.enter.exact.prevent="sendMessage"
            />
            <button
              type="submit"
              class="inline-flex size-11 shrink-0 items-center justify-center rounded-xl bg-accent-500 text-ink-950 transition hover:bg-accent-400 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none"
              aria-label="Send message"
              :disabled="!draft.trim() || sending || uploading"
            >
              <BolLoader v-if="sending" :size="17" />
              <Send v-else :size="17" />
            </button>
          </form>
          <p class="mt-1.5 text-[10.5px] text-ink-900/40">
            Images up to 10 MB. Messages stay with this shipment.
          </p>
        </footer>
      </div>
    </div>
  </Teleport>
</template>
