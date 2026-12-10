import type { AuthUser, LoginResponse, LoginResult, Membership, SessionResponse, TwoFactorChallenge } from '~/types/auth'

export interface CompanyRegistrationPayload {
  company_name: string
  business_email: string
  phone: string
  country: string
  state: string
  city: string
  address: string
  contact_name: string
  password: string
}

export interface CustomerRegistrationPayload {
  full_name: string
  email: string
  phone?: string
  password: string
}

export type CompanySetupPayload = Omit<CompanyRegistrationPayload, 'password'>

export function isTwoFactorChallenge(result: LoginResult): result is TwoFactorChallenge {
  return 'two_factor_required' in result
}

const DEV_VERIFY_KEY = 'bol_dev_verify_token'
const AUTH_SYNC_KEY = 'bol-auth-sync'

// Session cookies are HttpOnly, so other tabs cannot inspect them directly.
// A small public marker lets them know to revalidate with the API instead.
function notifyAuthChange() {
  if (!import.meta.client) return
  try {
    localStorage.setItem(AUTH_SYNC_KEY, String(Date.now()))
  } catch {
    // Storage may be unavailable in private contexts.
  }
}

export function useAuth() {
  const user = useState<AuthUser | null>('auth.user', () => null)
  const loaded = useState<boolean>('auth.loaded', () => false)
  const { api } = useApi()
  const { syncCompanies, companies } = useCompany()

  function applySession(session: LoginResponse) {
    user.value = session.user
    syncCompanies(session.companies)
    loaded.value = true
    notifyAuthChange()
  }

  function rememberDevToken(token?: string) {
    if (!token || !import.meta.client) return
    try {
      localStorage.setItem(DEV_VERIFY_KEY, token)
    } catch {
      // Storage can be unavailable in private contexts; the flow still works
      // through the development log link.
    }
  }

  async function fetchMe(): Promise<AuthUser | null> {
    try {
      const data = await api<{ user: AuthUser; companies: Membership[] }>('/users/me')
      user.value = data.user
      syncCompanies(data.companies)
    } catch {
      user.value = null
      syncCompanies([])
    } finally {
      loaded.value = true
    }
    return user.value
  }

  // Turnstile tokens travel in a header so request bodies stay unchanged.
  function humanHeaders(turnstileToken?: string) {
    return turnstileToken ? { 'X-Turnstile-Token': turnstileToken } : {}
  }

  async function login(email: string, password: string, turnstileToken = ''): Promise<LoginResult> {
    const result = await api<LoginResult>('/auth/login', {
      method: 'POST',
      headers: humanHeaders(turnstileToken),
      body: { email, password },
    })
    if (!isTwoFactorChallenge(result)) applySession(result)
    return result
  }

  async function resendLoginCode(challengeId: string) {
    return api<TwoFactorChallenge>('/auth/login/resend', {
      method: 'POST',
      body: { challenge_id: challengeId },
    })
  }

  async function verifyLoginCode(challengeId: string, code: string) {
    const session = await api<LoginResponse>('/auth/login/verify', {
      method: 'POST',
      body: { challenge_id: challengeId, code },
    })
    applySession(session)
    return session
  }

  async function registerCustomer(payload: CustomerRegistrationPayload, turnstileToken = '') {
    const session = await api<SessionResponse>('/auth/register', {
      method: 'POST',
      headers: humanHeaders(turnstileToken),
      body: payload,
    })
    applySession(session)
    rememberDevToken(session.dev_verification_token)
    return session
  }

  async function registerCompany(payload: CompanyRegistrationPayload, turnstileToken = '') {
    const session = await api<SessionResponse>('/companies', {
      method: 'POST',
      headers: humanHeaders(turnstileToken),
      body: payload,
    })
    applySession(session)
    rememberDevToken(session.dev_verification_token)
    return session
  }

  async function setupCompany(payload: CompanySetupPayload) {
    const result = await api<{ company_id: string }>('/companies/setup', {
      method: 'POST',
      body: payload,
    })
    await fetchMe()
    return result
  }

  async function logout() {
    try {
      await api('/auth/logout', { method: 'POST', body: {} })
    } catch {
      // The local session is cleared even if the network call fails.
    } finally {
      user.value = null
      syncCompanies([])
      loaded.value = true
      notifyAuthChange()
      const { selectCompany } = useCompany()
      selectCompany(null)
    }
  }

  return {
    user,
    companies,
    loaded,
    fetchMe,
    login,
    resendLoginCode,
    verifyLoginCode,
    registerCustomer,
    registerCompany,
    setupCompany,
    logout,
  }
}
