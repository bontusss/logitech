export interface PlatformSettings {
  platform_commission_bps: number
  founding_partner_commission_bps: number
  founding_partner_months: number
  partner_carriers_enabled: boolean
  partner_stale_grace_hours: number
  turnstile_enabled: boolean
  provider_login_otp_enabled: boolean
  customer_booking_account_required: boolean
  shipment_chat_grace_hours: number
  show_founding_partners: boolean
  show_testimonials: boolean
  updated_at: string | null
}

export function bpsToPercent(bps: number) {
  const value = bps / 100
  return Number.isInteger(value) ? String(value) : value.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
}

export function percentToBps(raw: string) {
  const value = Number(raw)
  if (!Number.isFinite(value)) return null
  return Math.round(value * 100)
}

export function formatPlatformSettingsDate(value: string | null) {
  if (!value) return 'Not saved yet'
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function usePlatformSettings() {
  const { api } = useApi()
  const { notify } = useWorkspace()

  const settings = ref<PlatformSettings | null>(null)
  const loading = ref(true)
  const saving = ref(false)
  const loadError = ref('')
  const formError = ref('')
  const savedMessage = ref('')

  async function load() {
    loading.value = true
    loadError.value = ''
    try {
      const result = await api<{ settings: PlatformSettings }>('/admin/settings')
      settings.value = result.settings
    } catch (err) {
      loadError.value = apiErrorMessage(err, 'Could not load the platform settings.')
    } finally {
      loading.value = false
    }
  }

  async function save(patch: Partial<Omit<PlatformSettings, 'updated_at'>>) {
    if (!settings.value) return
    formError.value = ''
    savedMessage.value = ''
    saving.value = true
    try {
      const result = await api<{ settings: PlatformSettings }>('/admin/settings', {
        method: 'PUT',
        body: {
          platform_commission_bps: settings.value.platform_commission_bps,
          founding_partner_commission_bps: settings.value.founding_partner_commission_bps,
          founding_partner_months: settings.value.founding_partner_months,
          partner_carriers_enabled: settings.value.partner_carriers_enabled,
          partner_stale_grace_hours: settings.value.partner_stale_grace_hours,
          turnstile_enabled: settings.value.turnstile_enabled,
          provider_login_otp_enabled: settings.value.provider_login_otp_enabled,
          customer_booking_account_required: settings.value.customer_booking_account_required,
          shipment_chat_grace_hours: settings.value.shipment_chat_grace_hours,
          show_founding_partners: settings.value.show_founding_partners,
          show_testimonials: settings.value.show_testimonials,
          ...patch,
        },
      })
      settings.value = result.settings
      savedMessage.value = 'Platform settings saved.'
      notify('Platform settings saved.')
    } catch (err) {
      formError.value = apiErrorMessage(err, 'Could not save the platform settings.')
    } finally {
      saving.value = false
    }
  }

  return { settings, loading, saving, loadError, formError, savedMessage, load, save }
}
