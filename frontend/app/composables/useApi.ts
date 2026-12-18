interface ApiErrorBody {
  error?: {
    code?: string
    message?: string
  }
}

let refreshPromise: Promise<void> | null = null

function errorStatus(error: unknown): number | undefined {
  const candidate = error as {
    statusCode?: number
    status?: number
    response?: { status?: number }
  }
  return candidate?.statusCode ?? candidate?.status ?? candidate?.response?.status
}

function shouldSkipRefresh(path: string) {
  return [
    '/auth/login',
    '/auth/login/verify',
    '/auth/login/resend',
    '/auth/refresh',
    '/auth/logout',
    '/auth/register',
    '/auth/forgot-password',
    '/auth/reset-password',
    '/auth/verify-email',
  ].some((prefix) => path.startsWith(prefix))
}

export function useApi() {
  const config = useRuntimeConfig()
  const baseURL = (config.public.apiBase as string) || '/api/v1'
  const { currentCompanyId } = useCompany()

  async function refreshSession() {
    if (!refreshPromise) {
      refreshPromise = $fetch('/auth/refresh', {
        baseURL,
        method: 'POST',
        credentials: 'include',
        body: {},
      })
        .then(() => {})
        .finally(() => {
          refreshPromise = null
        })
    }
    await refreshPromise
  }

  async function api<T>(path: string, options: Record<string, any> = {}): Promise<T> {
    const headers = new Headers((options.headers as HeadersInit | undefined) ?? {})

    const isFormData = typeof FormData !== 'undefined' && options.body instanceof FormData
    if (options.body && !isFormData && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }
    if (currentCompanyId.value) {
      headers.set('X-Company-Id', currentCompanyId.value)
    }

    const request = () =>
      $fetch<T>(path, {
        baseURL,
        credentials: 'include',
        ...options,
        headers,
      })

    try {
      return await request()
    } catch (error) {
      if (errorStatus(error) !== 401 || shouldSkipRefresh(path) || !import.meta.client) {
        throw error
      }
      await refreshSession()
      return await request()
    }
  }

  return { api, baseURL }
}

export function apiErrorMessage(error: unknown, fallback = 'Something went wrong. Please try again.') {
  const candidate = error as { data?: ApiErrorBody }
  return candidate?.data?.error?.message || fallback
}
