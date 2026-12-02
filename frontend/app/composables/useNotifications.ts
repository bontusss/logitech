export interface AppNotification {
  id: string
  user_id: string
  kind: string
  title: string
  body: string
  url: string
  data: Record<string, unknown>
  read_at: string | null
  created_at: string
}

interface PushConfig {
  enabled: boolean
  public_key: string
}

export interface NotificationPreferences {
  in_app: boolean
  push: boolean
  email: boolean
  whatsapp: boolean
  bookings: boolean
  deliveries: boolean
  support: boolean
  account: boolean
}

const defaultPreferences = (): NotificationPreferences => ({
  in_app: true,
  push: true,
  email: true,
  whatsapp: true,
  bookings: true,
  deliveries: true,
  support: true,
  account: true,
})

const POLL_INTERVAL = 60_000

function urlBase64ToUint8Array(base64: string) {
  const padding = '='.repeat((4 - (base64.length % 4)) % 4)
  const normalized = (base64 + padding).replace(/-/g, '+').replace(/_/g, '/')
  const raw = atob(normalized)
  const bytes = new Uint8Array(raw.length)
  for (let index = 0; index < raw.length; index += 1) {
    bytes[index] = raw.charCodeAt(index)
  }
  return bytes
}

export function useNotifications() {
  const { api } = useApi()

  const items = useState<AppNotification[]>('notifications.items', () => [])
  const unread = useState<number>('notifications.unread', () => 0)
  const loading = useState<boolean>('notifications.loading', () => false)
  const loaded = useState<boolean>('notifications.loaded', () => false)
  const pushEnabled = useState<boolean>('notifications.pushEnabled', () => false)
  const pushPublicKey = useState<string>('notifications.pushPublicKey', () => '')
  const pushSubscribed = useState<boolean>('notifications.pushSubscribed', () => false)
  const permission = useState<NotificationPermission>('notifications.permission', () => 'default')
  const preferences = useState<NotificationPreferences>('notifications.preferences', defaultPreferences)
  const savingPreferences = useState<boolean>('notifications.savingPreferences', () => false)

  let pollTimer: ReturnType<typeof setInterval> | null = null
  let started = false

  async function load(): Promise<void> {
    loading.value = true
    try {
      const data = await api<{ notifications: AppNotification[]; unread_count: number }>('/notifications?limit=50')
      items.value = data.notifications ?? []
      unread.value = data.unread_count ?? 0
      loaded.value = true
    } finally {
      loading.value = false
    }
  }

  async function refreshCount(): Promise<void> {
    try {
      const data = await api<{ unread_count: number }>('/notifications/unread-count')
      unread.value = data.unread_count ?? 0
    } catch {
      // A failed poll is retried on the next tick.
    }
  }

  async function markRead(id: string): Promise<void> {
    const target = items.value.find((item) => item.id === id)
    if (target && !target.read_at) {
      target.read_at = new Date().toISOString()
      unread.value = Math.max(0, unread.value - 1)
    }
    try {
      await api('/notifications/read', { method: 'POST', body: { id } })
    } catch {
      // Keep the optimistic state; a refresh reconciles it.
    }
  }

  async function markAllRead(): Promise<void> {
    try {
      await api('/notifications/read-all', { method: 'POST' })
      const now = new Date().toISOString()
      items.value = items.value.map((item) => ({ ...item, read_at: item.read_at ?? now }))
      unread.value = 0
    } catch {
      // Leave state unchanged when the request fails.
    }
  }

  async function loadPreferences(): Promise<void> {
    try {
      const data = await api<{ preferences: NotificationPreferences }>('/notifications/preferences')
      preferences.value = data.preferences
    } catch {
      preferences.value = defaultPreferences()
    }
  }

  async function savePreferences(next: NotificationPreferences): Promise<void> {
    savingPreferences.value = true
    try {
      const data = await api<{ preferences: NotificationPreferences }>('/notifications/preferences', {
        method: 'PUT',
        body: next,
      })
      preferences.value = data.preferences
    } finally {
      savingPreferences.value = false
    }
  }

  async function loadPushConfig(): Promise<void> {
    if (!import.meta.client) return
    permission.value = 'Notification' in window ? Notification.permission : 'denied'
    try {
      const config = await api<PushConfig>('/notifications/push/config')
      pushEnabled.value = config.enabled && Boolean(config.public_key)
      pushPublicKey.value = config.public_key || ''
    } catch {
      pushEnabled.value = false
    }
    pushSubscribed.value = await currentSubscription() !== null
  }

  async function currentSubscription(): Promise<PushSubscription | null> {
    if (!import.meta.client || !('serviceWorker' in navigator) || !('PushManager' in window)) {
      return null
    }
    try {
      const registration = await navigator.serviceWorker.ready
      return await registration.pushManager.getSubscription()
    } catch {
      return null
    }
  }

  async function enablePush(): Promise<boolean> {
    if (!import.meta.client || !pushEnabled.value) return false
    if (!('Notification' in window) || !('serviceWorker' in navigator) || !('PushManager' in window)) {
      return false
    }
    const result = await Notification.requestPermission()
    permission.value = result
    if (result !== 'granted') return false

    const registration = await navigator.serviceWorker.ready
    let subscription = await registration.pushManager.getSubscription()
    if (!subscription) {
      subscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: urlBase64ToUint8Array(pushPublicKey.value),
      })
    }
    const payload = subscription.toJSON()
    await api('/notifications/push/subscribe', {
      method: 'POST',
      body: {
        endpoint: payload.endpoint,
        keys: {
          p256dh: payload.keys?.p256dh ?? '',
          auth: payload.keys?.auth ?? '',
        },
      },
    })
    pushSubscribed.value = true
    return true
  }

  async function disablePush(): Promise<void> {
    if (!import.meta.client || !('serviceWorker' in navigator)) return
    const subscription = await currentSubscription()
    if (!subscription) {
      pushSubscribed.value = false
      return
    }
    try {
      await api('/notifications/push/subscribe', {
        method: 'DELETE',
        body: { endpoint: subscription.endpoint },
      })
    } finally {
      await subscription.unsubscribe()
      pushSubscribed.value = false
    }
  }

  function startPolling(): void {
    if (started || !import.meta.client) return
    started = true
    pollTimer = setInterval(() => {
      if (typeof document !== 'undefined' && document.visibilityState === 'visible') {
        refreshCount()
      }
    }, POLL_INTERVAL)
  }

  function stopPolling(): void {
    if (pollTimer) clearInterval(pollTimer)
    pollTimer = null
    started = false
  }

  return {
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
  }
}
