const AUTH_SYNC_KEY = 'bol-auth-sync'

// Keep the shared auth state in step with sign-in and sign-out in other tabs.
// Session cookies are shared by the browser, so re-reading /users/me is enough
// to pick up the new account. The focus listener also covers OAuth flows,
// which finish with a cookie but cannot write the local marker.
export default defineNuxtPlugin(() => {
  const { fetchMe } = useAuth()
  let lastSync = 0

  function syncSession() {
    if (!import.meta.client || !navigator.onLine) return
    const now = Date.now()
    if (now - lastSync < 800) return
    lastSync = now
    void fetchMe()
  }

  window.addEventListener('storage', (event) => {
    if (event.key === AUTH_SYNC_KEY) syncSession()
  })

  window.addEventListener('focus', syncSession)

  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') syncSession()
  })
})
