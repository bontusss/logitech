<script setup lang="ts">
import {
  BadgeCheck,
  Ban,
  Building2,
  CalendarDays,
  ChevronRight,
  CircleAlert,
  GitBranch,
  Globe2,
  Mail,
  MapPin,
  Palette,
  Pencil,
  Phone,
  Power,
  RefreshCw,
  Search,
  Settings2,
  ShieldCheck,
  Store,
  Truck,
  Users,
  X,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Business management', robots: 'noindex' })

interface BusinessListItem {
  id: string
  name: string
  slug: string
  business_email: string
  phone: string
  cac_business_name: string | null
  state: string | null
  city: string | null
  status: string
  onboarding_status: string
  verified_at: string | null
  created_at: string
  founding_partner: boolean
  founding_partner_until: string | null
  owner_name: string
  owner_email: string
  branch_count: number
  booking_count: number
}

interface Company {
  id: string
  name: string
  slug: string
  business_email: string
  phone: string
  cac_business_name: string | null
  country: string
  state: string | null
  city: string | null
  address: string | null
  status: string
  onboarding_status: string
  verified_at: string | null
  created_at: string
  founding_partner: boolean
  founding_partner_until: string | null
  description: string | null
  cover_image_url: string | null
  website_url: string | null
  instagram_url: string | null
  facebook_url: string | null
  twitter_url: string | null
  linkedin_url: string | null
  year_established: number | null
  photo_urls: string[]
}

interface Owner {
  id: string
  full_name: string
  email: string
  phone: string | null
  status: string
  email_verified_at: string | null
  created_at: string
  last_login_at: string | null
}

interface BusinessSettings {
  timezone: string
  currency: string
  weight_unit: string
  auto_accept_bookings: boolean
  notify_email: boolean
  created_at: string
  updated_at: string
}

interface BusinessBranding {
  logo_url: string | null
  primary_color: string
  secondary_color: string
  favicon_url: string | null
  cover_image_url: string | null
  public_name: string | null
  description: string | null
  pwa_short_name: string | null
}

interface Branch {
  id: string
  name: string
  code: string
  address: string
  city: string
  state: string
  country: string
  phone: string | null
  email: string | null
  status: string
  created_at: string
}

interface Member {
  id: string
  user_id: string
  full_name: string
  email: string
  status: string
  title: string | null
  joined_at: string | null
  roles: string[]
}

interface BusinessStats {
  booking_count: number
  delivered_count: number
  active_count: number
  pending_count: number
}

interface BusinessDetail {
  company: Company
  owner: Owner
  settings: BusinessSettings | null
  branding: BusinessBranding | null
  subdomain: string
  branches: Branch[]
  members: Member[]
  stats: BusinessStats
}

const { api } = useApi()
const { user } = useAuth()
const { notify } = useWorkspace()
const route = useRoute()

const businesses = ref<BusinessListItem[]>([])
const search = ref(typeof route.query.q === 'string' ? route.query.q : '')
const statusFilter = ref(typeof route.query.status === 'string' ? route.query.status : '')
const loadingList = ref(true)
const listError = ref('')
const selectedId = ref('')
const detail = ref<BusinessDetail | null>(null)
const loadingDetail = ref(false)
const detailError = ref('')
const actionError = ref('')
const actionPending = ref<'' | 'approve' | 'suspend' | 'activate'>('')
const foundingPending = ref(false)
const markAsFoundingPartner = ref(false)
const branchPending = ref('')
const editing = ref(false)
const editSaving = ref(false)
const editError = ref('')
const editForm = reactive({
  name: '',
  business_email: '',
  phone: '',
  cac_business_name: '',
  city: '',
  state: '',
  address: '',
})
let listRequest = 0
let detailRequest = 0

const statusOptions = [
  { value: '', label: 'All statuses' },
  { value: 'under_review', label: 'Under review' },
  { value: 'pending', label: 'Pending' },
  { value: 'verified', label: 'Verified' },
  { value: 'suspended', label: 'Suspended' },
  { value: 'rejected', label: 'Rejected' },
]

const canManage = computed(() => user.value?.platform_role !== 'support')
const company = computed(() => detail.value?.company ?? null)
const hasFilters = computed(() => Boolean(search.value.trim() || statusFilter.value))

const statusLabels: Record<string, string> = {
  pending: 'Pending review',
  under_review: 'Under review',
  verified: 'Verified',
  suspended: 'Suspended',
  rejected: 'Rejected',
}

function statusLabel(status: string) {
  return statusLabels[status] ?? status.replaceAll('_', ' ')
}

function statusClass(status: string) {
  if (status === 'verified' || status === 'active') {
    return 'bg-success-50 text-success-700 border-success-200 dark:bg-success-500/10 dark:text-success-200 dark:border-success-500/25'
  }
  if (status === 'under_review') {
    return 'bg-brand-50 text-brand-700 border-brand-200 dark:bg-brand-400/10 dark:text-brand-200 dark:border-brand-400/25'
  }
  if (status === 'pending') {
    return 'bg-accent-50 text-accent-700 border-accent-200 dark:bg-accent-400/10 dark:text-accent-200 dark:border-accent-400/25'
  }
  if (status === 'rejected' || status === 'suspended') {
    return 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/10 dark:text-red-200 dark:border-red-500/25'
  }
  return 'bg-slate-50 text-slate-600 border-slate-200 dark:bg-white/5 dark:text-slate-300 dark:border-white/10'
}

function locationLabel(record: { city: string | null; state: string | null }) {
  const parts = [record.city, record.state].filter(Boolean)
  return parts.length ? parts.join(', ') : 'Location not set'
}

function formatNumber(value: number) {
  return new Intl.NumberFormat('en-NG').format(value)
}

function formatDate(value: string | null | undefined) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

function formatDateTime(value: string | null | undefined) {
  if (!value) return '—'
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function initials(value: string) {
  return (
    value
      .split(' ')
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('') || 'B'
  )
}

async function loadBusinesses() {
  const request = ++listRequest
  loadingList.value = true
  listError.value = ''
  try {
    const params = new URLSearchParams()
    if (search.value.trim()) params.set('q', search.value.trim())
    if (statusFilter.value) params.set('status', statusFilter.value)
    const query = params.toString()
    const result = await api<{ businesses: BusinessListItem[] }>(
      `/admin/businesses${query ? `?${query}` : ''}`,
    )
    if (request !== listRequest) return
    businesses.value = result.businesses
    if (selectedId.value && !result.businesses.some((item) => item.id === selectedId.value)) {
      selectedId.value = ''
      detail.value = null
    }
  } catch (err) {
    if (request !== listRequest) return
    listError.value = apiErrorMessage(err, 'Could not load businesses.')
  } finally {
    if (request === listRequest) loadingList.value = false
  }
}

function applyFilters() {
  loadBusinesses()
}

function resetFilters() {
  search.value = ''
  statusFilter.value = ''
  loadBusinesses()
}

async function openBusiness(id: string) {
  selectedId.value = id
  detail.value = null
  actionError.value = ''
  markAsFoundingPartner.value = false
  editing.value = false
  editError.value = ''
  const request = ++detailRequest
  loadingDetail.value = true
  detailError.value = ''
  try {
    const result = await api<BusinessDetail>(`/admin/businesses/${id}`)
    if (request !== detailRequest) return
    detail.value = result
  } catch (err) {
    if (request !== detailRequest) return
    detailError.value = apiErrorMessage(err, 'Could not load this business.')
  } finally {
    if (request === detailRequest) loadingDetail.value = false
  }
}

function closeDetail() {
  selectedId.value = ''
  detail.value = null
  detailError.value = ''
  actionError.value = ''
  editing.value = false
  editError.value = ''
  detailRequest++
  loadingDetail.value = false
}

function startEdit() {
  if (!company.value || !canManage.value) return
  editForm.name = company.value.name
  editForm.business_email = company.value.business_email
  editForm.phone = company.value.phone
  editForm.cac_business_name = company.value.cac_business_name || ''
  editForm.city = company.value.city || ''
  editForm.state = company.value.state || ''
  editForm.address = company.value.address || ''
  editError.value = ''
  editing.value = true
}

function cancelEdit() {
  editing.value = false
  editError.value = ''
}

async function saveEdit() {
  if (!company.value || !canManage.value) return
  if (!editForm.name.trim() || !editForm.business_email.trim() || !editForm.phone.trim()) {
    editError.value = 'Enter a business name, email and phone number.'
    return
  }
  editSaving.value = true
  editError.value = ''
  try {
    const result = await api<{ company: Company }>(`/admin/businesses/${company.value.id}`, {
      method: 'PATCH',
      body: {
        name: editForm.name.trim(),
        business_email: editForm.business_email.trim(),
        phone: editForm.phone.trim(),
        cac_business_name: editForm.cac_business_name.trim(),
        city: editForm.city.trim(),
        state: editForm.state.trim(),
        address: editForm.address.trim(),
      },
    })
    if (detail.value) detail.value.company = result.company
    patchListRow(result.company)
    editing.value = false
    notify(`${result.company.name} has been updated.`)
  } catch (err) {
    editError.value = apiErrorMessage(err, 'Could not update this business.')
  } finally {
    editSaving.value = false
  }
}

function patchListRow(updated: Company) {
  const row = businesses.value.find((item) => item.id === updated.id)
  if (!row) return
  row.name = updated.name
  row.business_email = updated.business_email
  row.phone = updated.phone
  row.status = updated.status
  row.onboarding_status = updated.onboarding_status
  row.verified_at = updated.verified_at
  row.founding_partner = updated.founding_partner
  row.founding_partner_until = updated.founding_partner_until
}

async function toggleFoundingPartner() {
  if (!company.value || foundingPending.value) return
  const current = company.value
  const next = !current.founding_partner
  if (
    !next &&
    !window.confirm(
      `Remove founding partner status from ${current.name}? It will move to the standard commission rate.`,
    )
  ) {
    return
  }
  foundingPending.value = true
  actionError.value = ''
  try {
    const result = await api<{ company: Company }>(
      `/admin/businesses/${current.id}/founding-partner`,
      { method: 'POST', body: { founding_partner: next } },
    )
    if (detail.value) detail.value.company = result.company
    patchListRow(result.company)
    notify(
      result.company.founding_partner
        ? `${result.company.name} is now a founding partner.`
        : `${result.company.name} is no longer a founding partner.`,
    )
  } catch (err) {
    actionError.value = apiErrorMessage(err, 'Could not update founding partner status.')
  } finally {
    foundingPending.value = false
  }
}

async function runBusinessAction(action: 'approve' | 'suspend' | 'activate') {
  if (!company.value) return
  if (
    action === 'suspend' &&
    !window.confirm(
      `Suspend ${company.value.name}? Its team will lose access to marketplace operations until the business is reactivated.`,
    )
  ) {
    return
  }
  actionPending.value = action
  actionError.value = ''
  try {
    const result = await api<{ company: Company }>(
      `/admin/businesses/${company.value.id}/${action}`,
      {
        method: 'POST',
        body: action === 'approve' ? { founding_partner: markAsFoundingPartner.value } : undefined,
      },
    )
    if (detail.value) detail.value.company = result.company
    patchListRow(result.company)
    notify(
      action === 'suspend'
        ? `${result.company.name} has been suspended.`
        : action === 'activate'
          ? `${result.company.name} is active again.`
          : result.company.founding_partner
            ? `${result.company.name} has been approved as a founding partner.`
            : `${result.company.name} has been approved.`,
    )
  } catch (err) {
    actionError.value = apiErrorMessage(err, 'Could not update this business.')
  } finally {
    actionPending.value = ''
  }
}

async function toggleBranch(branch: Branch) {
  if (!company.value) return
  const nextStatus = branch.status === 'active' ? 'inactive' : 'active'
  branchPending.value = branch.id
  actionError.value = ''
  try {
    const result = await api<{ branch: Branch }>(
      `/admin/businesses/${company.value.id}/branches/${branch.id}/status`,
      { method: 'POST', body: { status: nextStatus } },
    )
    branch.status = result.branch.status
    notify(`${branch.name} is now ${result.branch.status}.`)
  } catch (err) {
    actionError.value = apiErrorMessage(err, 'Could not update this branch.')
  } finally {
    branchPending.value = ''
  }
}

const configRows = computed(() => {
  const settings = detail.value?.settings
  if (!settings) return []
  return [
    { label: 'Timezone', value: settings.timezone },
    { label: 'Currency', value: settings.currency },
    { label: 'Weight unit', value: settings.weight_unit },
    {
      label: 'Booking acceptance',
      value: settings.auto_accept_bookings ? 'Auto-accept' : 'Manual review',
    },
    { label: 'Email notifications', value: settings.notify_email ? 'Enabled' : 'Disabled' },
    { label: 'Booking subdomain', value: detail.value?.subdomain || 'Not set' },
  ]
})

onMounted(loadBusinesses)
</script>

<template>
  <div class="dash-page">
    <section class="dash-hero relative isolate overflow-hidden rounded-xl border p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
            Business management
          </h1>
          <p class="mt-1.5 max-w-[560px] text-[13px] leading-relaxed text-ink-900/55">
            Review every registered logistics business, its owner, branches, profile, branding and
            configuration. Approve, suspend or reactivate a business from one place.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-[12px] font-semibold shadow-sm backdrop-blur-sm transition hover:-translate-y-0.5 hover:border-brand-200 hover:text-brand-700 disabled:translate-y-0 disabled:opacity-50"
          :disabled="loadingList"
          @click="loadBusinesses"
        >
          <RefreshCw :size="14" :class="loadingList ? 'animate-spin' : ''" />
          Refresh
        </button>
      </div>
    </section>

    <form
      class="dash-panel mt-4 flex flex-wrap items-center gap-2 rounded-xl border p-2.5"
      @submit.prevent="applyFilters"
    >
      <div class="relative min-w-[220px] flex-1">
        <Search :size="14" class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-900/35" />
        <input
          v-model="search"
          type="search"
          placeholder="Search business, email, CAC, city or owner…"
          aria-label="Search businesses"
          class="w-full rounded-xl border border-ink-900/10 bg-canvas py-2 pr-3 pl-9 text-[12px] text-ink-900/80 placeholder:text-ink-900/35 dark:border-white/10 dark:bg-white/5"
        />
      </div>
      <select
        v-model="statusFilter"
        aria-label="Filter by business status"
        class="rounded-xl border border-ink-900/10 bg-canvas px-3 py-2 text-[12px] font-medium text-ink-900/70 dark:border-white/10 dark:bg-white/5"
        @change="applyFilters"
      >
        <option v-for="option in statusOptions" :key="option.value" :value="option.value">
          {{ option.label }}
        </option>
      </select>
      <button
        type="submit"
        class="rounded-full bg-accent-500 px-3 py-2 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
        :disabled="loadingList"
      >
        Search
      </button>
      <button
        v-if="hasFilters"
        type="button"
        class="rounded-xl border border-ink-900/10 px-3 py-2 text-[12px] font-semibold text-ink-900/60 transition hover:border-ink-900/20 hover:text-ink-900 dark:border-white/10 dark:text-slate-300"
        @click="resetFilters"
      >
        Clear
      </button>
      <span class="ml-auto flex items-center gap-1.5 text-[11.5px] font-medium text-ink-900/45">
        <BolLoader v-if="loadingList" :size="13" />
        {{ businesses.length }} business{{ businesses.length === 1 ? '' : 'es' }}
      </span>
    </form>

    <p
      v-if="listError"
      role="alert"
      class="mt-3 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
    >
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ listError }}
    </p>

    <div class="mt-4 grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,430px)]">
      <section class="dash-panel overflow-hidden rounded-xl border">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-ink-900/8 px-4 py-3.5 dark:border-white/10">
          <div class="flex items-center gap-2.5">
            <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
              <Store :size="15" />
            </span>
            <div>
              <h2 class="text-[13.5px] font-semibold">Registered businesses</h2>
              <p class="text-[11px] text-ink-900/40">Select a business to review its full record.</p>
            </div>
          </div>
          <span class="rounded-full border border-ink-900/10 bg-canvas px-2.5 py-1 text-[10px] font-semibold text-ink-900/45 dark:border-white/10 dark:bg-white/5">
            {{ formatNumber(businesses.length) }} shown
          </span>
        </div>

        <div v-if="loadingList && !businesses.length" class="flex items-center gap-2 px-4 py-12 text-[12.5px] text-ink-900/40">
          <BolLoader :size="16" /> Loading businesses…
        </div>

        <div v-else-if="!businesses.length" class="px-4 py-12 text-center">
          <Building2 :size="26" class="mx-auto text-ink-900/20" />
          <p class="mt-2 text-[13px] font-semibold">No businesses found</p>
          <p class="mt-1 text-[11.5px] text-ink-900/45">
            {{ hasFilters ? 'Try a different search or status filter.' : 'No businesses have registered yet.' }}
          </p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[680px] text-left">
            <thead class="bg-canvas/70 text-[10px] text-ink-900/40 dark:bg-white/5">
              <tr>
                <th class="px-4 py-2.5 font-medium">Business</th>
                <th class="px-3 py-2.5 font-medium">Owner</th>
                <th class="px-3 py-2.5 font-medium">Status</th>
                <th class="px-3 py-2.5 text-right font-medium">Branches</th>
                <th class="px-3 py-2.5 text-right font-medium">Bookings</th>
                <th class="px-2 py-2.5" />
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-900/6">
              <tr
                v-for="business in businesses"
                :key="business.id"
                class="cursor-pointer transition hover:bg-canvas/70 dark:hover:bg-white/5"
                :class="selectedId === business.id ? 'bg-brand-50/60 dark:bg-brand-400/10' : ''"
                @click="openBusiness(business.id)"
              >
                <td class="px-4 py-3">
                  <div class="flex items-center gap-2.5">
                    <span class="flex size-8 shrink-0 items-center justify-center rounded-xl bg-brand-100 text-[10px] font-semibold text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
                      {{ initials(business.name) }}
                    </span>
                    <div class="min-w-0">
                      <p class="max-w-[210px] truncate text-[12px] font-semibold">{{ business.name }}</p>
                      <p class="max-w-[210px] truncate text-[10.5px] text-ink-900/40">
                        {{ business.business_email }}
                      </p>
                      <p class="mt-0.5 flex items-center gap-1 text-[10px] text-ink-900/35">
                        <MapPin :size="10" />
                        {{ locationLabel(business) }}
                      </p>
                    </div>
                  </div>
                </td>
                <td class="px-3 py-3">
                  <p class="max-w-[140px] truncate text-[11.5px] font-medium">{{ business.owner_name }}</p>
                  <p class="max-w-[140px] truncate text-[10px] text-ink-900/40">{{ business.owner_email }}</p>
                </td>
                <td class="px-3 py-3">
                  <span class="inline-flex rounded-full border px-2 py-0.5 text-[10px] font-semibold" :class="statusClass(business.status)">
                    {{ statusLabel(business.status) }}
                  </span>
                </td>
                <td class="px-3 py-3 text-right text-[11.5px] font-medium text-ink-900/65">
                  {{ formatNumber(business.branch_count) }}
                </td>
                <td class="px-3 py-3 text-right text-[11.5px] font-medium text-ink-900/65">
                  {{ formatNumber(business.booking_count) }}
                </td>
                <td class="px-2 py-3 text-right">
                  <ChevronRight :size="14" class="text-ink-900/25" />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <aside class="lg:sticky lg:top-20">
        <section v-if="loadingDetail" class="dash-panel flex items-center gap-2 rounded-xl border px-4 py-12 text-[12.5px] text-ink-900/40">
          <BolLoader :size="16" /> Loading business record…
        </section>

        <section v-else-if="detailError" class="dash-panel rounded-xl border p-5">
          <p role="alert" class="flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
            <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ detailError }}
          </p>
          <button type="button" class="mt-3 text-[11.5px] font-semibold text-brand-700" @click="openBusiness(selectedId)">
            Try again
          </button>
        </section>

        <section v-else-if="detail && company" class="dash-panel overflow-hidden rounded-xl border">
          <div class="border-b border-ink-900/8 px-4 py-4 dark:border-white/10">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="truncate text-[15px] font-semibold tracking-[-0.02em]">{{ company.name }}</h2>
                  <span class="inline-flex rounded-full border px-2 py-0.5 text-[10px] font-semibold" :class="statusClass(company.status)">
                    {{ statusLabel(company.status) }}
                  </span>
                </div>
                <p class="mt-1 text-[11.5px] text-ink-900/45">
                  {{ company.business_email }}, {{ locationLabel(company) }}
                </p>
                <p class="mt-0.5 text-[10.5px] text-ink-900/35">
                  Joined {{ formatDate(company.created_at) }}
                  <span v-if="company.verified_at">, Verified {{ formatDate(company.verified_at) }}</span>
                </p>
                <p v-if="company.founding_partner" class="mt-0.5 text-[10.5px] text-ink-900/45">
                  Founding partner<span v-if="company.founding_partner_until"> until {{ formatDate(company.founding_partner_until) }}</span>
                </p>
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <button
                  v-if="canManage && !editing"
                  type="button"
                  class="inline-flex items-center gap-1 rounded-lg border border-ink-900/10 px-2.5 py-1.5 text-[10.5px] font-semibold transition hover:border-brand-200 hover:text-brand-700 dark:border-white/10"
                  @click="startEdit"
                >
                  <Pencil :size="12" /> Edit
                </button>
                <button
                  type="button"
                  class="rounded-lg p-1.5 text-ink-900/35 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/10"
                  aria-label="Close business details"
                  @click="closeDetail"
                >
                  <X :size="15" />
                </button>
              </div>
            </div>

            <div class="mt-3 flex flex-wrap items-center gap-2">
              <template v-if="company.status === 'verified'">
                <span
                  v-if="company.founding_partner"
                  class="inline-flex items-center gap-1.5 rounded-full bg-accent-100 px-2.5 py-1 text-[11px] font-semibold text-accent-800"
                >
                  <BadgeCheck :size="12" />
                  Founding partner<template v-if="company.founding_partner_until"> until {{ formatDate(company.founding_partner_until) }}</template>
                </span>
                <button
                  type="button"
                  class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/15 bg-surface px-3 py-2 text-[11.5px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:opacity-50 motion-reduce:transition-none"
                  :disabled="!canManage || foundingPending"
                  @click="toggleFoundingPartner"
                >
                  <BolLoader v-if="foundingPending" :size="14" />
                  <BadgeCheck v-else :size="13" />
                  {{ company.founding_partner ? 'Remove founding partner' : 'Mark as founding partner' }}
                </button>
              </template>
              <label
                v-if="company.status === 'pending' || company.status === 'under_review' || company.status === 'rejected'"
                class="inline-flex min-h-11 cursor-pointer items-center gap-2 text-[11.5px] font-medium text-ink-900/70"
              >
                <input
                  v-model="markAsFoundingPartner"
                  type="checkbox"
                  :disabled="!canManage || Boolean(actionPending)"
                  class="size-4 rounded border-ink-900/20 accent-accent-500"
                />
                Founding partner
              </label>
              <button
                v-if="company.status === 'pending' || company.status === 'under_review' || company.status === 'rejected'"
                type="button"
                class="inline-flex items-center gap-1.5 rounded-full bg-accent-500 px-3 py-1.5 text-[11.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
                :disabled="!canManage || Boolean(actionPending)"
                @click="runBusinessAction('approve')"
              >
                <BadgeCheck :size="13" />
                {{ actionPending === 'approve' ? 'Approving…' : 'Approve' }}
              </button>
              <button
                v-if="company.status !== 'suspended' && company.status !== 'rejected'"
                type="button"
                class="inline-flex items-center gap-1.5 rounded-xl border border-red-200 bg-red-50 px-3 py-1.5 text-[11.5px] font-semibold text-red-700 transition hover:border-red-300 disabled:opacity-50 dark:border-red-500/25 dark:bg-red-500/10 dark:text-red-200"
                :disabled="!canManage || Boolean(actionPending)"
                @click="runBusinessAction('suspend')"
              >
                <Ban :size="13" />
                {{ actionPending === 'suspend' ? 'Suspending…' : 'Suspend' }}
              </button>
              <button
                v-if="company.status === 'suspended'"
                type="button"
                class="inline-flex items-center gap-1.5 rounded-xl border border-success-200 bg-success-50 px-3 py-1.5 text-[11.5px] font-semibold text-success-700 transition hover:border-success-300 disabled:opacity-50 dark:border-success-500/25 dark:bg-success-500/10 dark:text-success-200"
                :disabled="!canManage || Boolean(actionPending)"
                @click="runBusinessAction('activate')"
              >
                <Power :size="13" />
                {{ actionPending === 'activate' ? 'Activating…' : 'Activate' }}
              </button>
            </div>
            <p v-if="!canManage" class="mt-2 text-[10.5px] text-ink-900/40">
              Support accounts have read-only access to business records.
            </p>
            <p v-if="actionError" role="alert" class="mt-2 flex items-start gap-1.5 text-[11px] text-red-600">
              <CircleAlert :size="12" class="mt-0.5 shrink-0" /> {{ actionError }}
            </p>
          </div>

          <form
            v-if="editing"
            class="space-y-3 border-b border-ink-900/8 px-4 py-4 dark:border-white/10"
            @submit.prevent="saveEdit"
          >
            <div class="flex items-center gap-2">
              <span class="flex size-7 items-center justify-center rounded-lg bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
                <Pencil :size="13" />
              </span>
              <h3 class="text-[12px] font-semibold">Edit business</h3>
            </div>
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Business name</span>
              <input
                v-model="editForm.name"
                type="text"
                required
                maxlength="200"
                :disabled="editSaving"
                class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
              />
            </label>
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Business email</span>
              <input
                v-model="editForm.business_email"
                type="email"
                required
                maxlength="254"
                :disabled="editSaving"
                class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
              />
            </label>
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Phone</span>
              <input
                v-model="editForm.phone"
                type="text"
                required
                maxlength="40"
                :disabled="editSaving"
                class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
              />
            </label>
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">CAC business name</span>
              <input
                v-model="editForm.cac_business_name"
                type="text"
                maxlength="200"
                :disabled="editSaving"
                class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
              />
            </label>
            <div class="grid grid-cols-2 gap-3">
              <label class="block">
                <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">City</span>
                <input
                  v-model="editForm.city"
                  type="text"
                  maxlength="120"
                  :disabled="editSaving"
                  class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
                />
              </label>
              <label class="block">
                <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">State</span>
                <input
                  v-model="editForm.state"
                  type="text"
                  maxlength="120"
                  :disabled="editSaving"
                  class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
                />
              </label>
            </div>
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Address</span>
              <input
                v-model="editForm.address"
                type="text"
                maxlength="300"
                :disabled="editSaving"
                class="min-h-10 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2 text-[11.5px]"
              />
            </label>
            <p v-if="editError" role="alert" class="text-[11px] text-red-600">{{ editError }}</p>
            <div class="flex items-center gap-2">
              <button
                type="submit"
                :disabled="editSaving"
                class="inline-flex items-center gap-1.5 rounded-full bg-accent-500 px-3 py-1.5 text-[11.5px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
              >
                <BolLoader v-if="editSaving" :size="12" />
                {{ editSaving ? 'Saving…' : 'Save changes' }}
              </button>
              <button
                type="button"
                class="rounded-xl border border-ink-900/10 px-3 py-1.5 text-[11.5px] font-semibold text-ink-900/60 transition hover:border-ink-900/20 hover:text-ink-900 dark:border-white/10 dark:text-slate-300"
                :disabled="editSaving"
                @click="cancelEdit"
              >
                Cancel
              </button>
            </div>
          </form>

          <div class="grid grid-cols-2 gap-px bg-ink-900/8 sm:grid-cols-4 dark:bg-white/10">
            <div class="bg-surface px-3 py-3 dark:bg-[#222327]">
              <p class="text-[10px] font-medium text-ink-900/40">Bookings</p>
              <p class="mt-1 text-[16px] font-semibold">{{ formatNumber(detail.stats.booking_count) }}</p>
            </div>
            <div class="bg-surface px-3 py-3 dark:bg-[#222327]">
              <p class="text-[10px] font-medium text-ink-900/40">Delivered</p>
              <p class="mt-1 text-[16px] font-semibold">{{ formatNumber(detail.stats.delivered_count) }}</p>
            </div>
            <div class="bg-surface px-3 py-3 dark:bg-[#222327]">
              <p class="text-[10px] font-medium text-ink-900/40">Active</p>
              <p class="mt-1 text-[16px] font-semibold">{{ formatNumber(detail.stats.active_count) }}</p>
            </div>
            <div class="bg-surface px-3 py-3 dark:bg-[#222327]">
              <p class="text-[10px] font-medium text-ink-900/40">Pending</p>
              <p class="mt-1 text-[16px] font-semibold">{{ formatNumber(detail.stats.pending_count) }}</p>
            </div>
          </div>

          <div class="divide-y divide-ink-900/8 dark:divide-white/10">
            <div class="px-4 py-4">
              <div class="flex items-center gap-2">
                <span class="flex size-7 items-center justify-center rounded-lg bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
                  <Building2 :size="13" />
                </span>
                <h3 class="text-[12px] font-semibold">Profile</h3>
              </div>
              <dl class="mt-3 space-y-2 text-[11px]">
                <div class="flex justify-between gap-3">
                  <dt class="text-ink-900/45">CAC business name</dt>
                  <dd class="max-w-[210px] text-right font-medium">{{ company.cac_business_name || 'Not provided' }}</dd>
                </div>
                <div class="flex justify-between gap-3">
                  <dt class="text-ink-900/45">Phone</dt>
                  <dd class="text-right font-medium">{{ company.phone }}</dd>
                </div>
                <div class="flex justify-between gap-3">
                  <dt class="text-ink-900/45">Address</dt>
                  <dd class="max-w-[220px] text-right font-medium">
                    {{ company.address || 'Not provided' }}
                  </dd>
                </div>
                <div class="flex justify-between gap-3">
                  <dt class="text-ink-900/45">Country</dt>
                  <dd class="text-right font-medium">{{ company.country }}</dd>
                </div>
                <div class="flex justify-between gap-3">
                  <dt class="text-ink-900/45">Year established</dt>
                  <dd class="text-right font-medium">{{ company.year_established || 'Not provided' }}</dd>
                </div>
                <div class="flex justify-between gap-3">
                  <dt class="text-ink-900/45">Website</dt>
                  <dd class="max-w-[210px] truncate text-right font-medium">
                    <a
                      v-if="company.website_url"
                      :href="company.website_url"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="text-brand-700 hover:underline dark:text-brand-200"
                    >{{ company.website_url }}</a>
                    <span v-else>Not provided</span>
                  </dd>
                </div>
              </dl>
              <p v-if="company.description" class="mt-3 rounded-lg bg-canvas px-3 py-2 text-[11px] leading-relaxed text-ink-900/60 dark:bg-white/5">
                {{ company.description }}
              </p>
            </div>

            <div class="px-4 py-4">
              <div class="flex items-center gap-2">
                <span class="flex size-7 items-center justify-center rounded-lg bg-accent-100 text-accent-700 dark:bg-accent-400/15 dark:text-accent-200">
                  <Palette :size="13" />
                </span>
                <h3 class="text-[12px] font-semibold">Branding</h3>
              </div>
              <div v-if="detail.branding" class="mt-3">
                <div class="flex items-center gap-3">
                  <span class="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-ink-900/10 bg-canvas text-[11px] font-semibold dark:border-white/10 dark:bg-white/5">
                    <img
                      v-if="detail.branding.logo_url"
                      :src="detail.branding.logo_url"
                      alt=""
                      class="size-full object-cover"
                    />
                    <template v-else>{{ initials(company.name) }}</template>
                  </span>
                  <div class="min-w-0">
                    <p class="truncate text-[11.5px] font-semibold">
                      {{ detail.branding.public_name || company.name }}
                    </p>
                    <p class="text-[10.5px] text-ink-900/40">
                      PWA name: {{ detail.branding.pwa_short_name || 'Not set' }}
                    </p>
                  </div>
                </div>
                <div class="mt-3 flex flex-wrap gap-2">
                  <span class="inline-flex items-center gap-1.5 rounded-lg border border-ink-900/10 px-2 py-1 text-[10px] font-medium dark:border-white/10">
                    <span class="size-3 rounded-full border border-black/10" :style="{ backgroundColor: detail.branding.primary_color }" />
                    {{ detail.branding.primary_color }}
                  </span>
                  <span class="inline-flex items-center gap-1.5 rounded-lg border border-ink-900/10 px-2 py-1 text-[10px] font-medium dark:border-white/10">
                    <span class="size-3 rounded-full border border-black/10" :style="{ backgroundColor: detail.branding.secondary_color }" />
                    {{ detail.branding.secondary_color }}
                  </span>
                </div>
                <p v-if="detail.branding.description" class="mt-2 text-[10.5px] leading-relaxed text-ink-900/45">
                  {{ detail.branding.description }}
                </p>
              </div>
              <p v-else class="mt-2 text-[11px] text-ink-900/40">Branding has not been configured.</p>
            </div>

            <div class="px-4 py-4">
              <div class="flex items-center gap-2">
                <span class="flex size-7 items-center justify-center rounded-lg bg-success-100 text-success-700 dark:bg-success-500/15 dark:text-success-200">
                  <Settings2 :size="13" />
                </span>
                <h3 class="text-[12px] font-semibold">Configuration</h3>
              </div>
              <dl v-if="configRows.length" class="mt-3 grid grid-cols-2 gap-x-3 gap-y-2 text-[11px]">
                <div v-for="row in configRows" :key="row.label">
                  <dt class="text-[10px] text-ink-900/40">{{ row.label }}</dt>
                  <dd class="mt-0.5 font-medium">{{ row.value }}</dd>
                </div>
              </dl>
              <p v-else class="mt-2 text-[11px] text-ink-900/40">Settings have not been initialised.</p>
              <div class="mt-3 flex flex-wrap items-center gap-2 text-[10.5px] text-ink-900/45">
                <span class="inline-flex items-center gap-1 rounded-lg bg-canvas px-2 py-1 dark:bg-white/5">
                  <Globe2 :size="11" /> {{ detail.subdomain ? `${detail.subdomain}.bol.ng` : 'No booking subdomain' }}
                </span>
              </div>
            </div>

            <div class="px-4 py-4">
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2">
                  <span class="flex size-7 items-center justify-center rounded-lg bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
                    <GitBranch :size="13" />
                  </span>
                  <h3 class="text-[12px] font-semibold">Branches</h3>
                </div>
                <span class="text-[10.5px] font-medium text-ink-900/40">{{ detail.branches.length }}</span>
              </div>
              <div v-if="detail.branches.length" class="mt-3 space-y-2">
                <div
                  v-for="branch in detail.branches"
                  :key="branch.id"
                  class="rounded-xl border border-ink-900/10 px-3 py-2.5 dark:border-white/10"
                >
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <p class="truncate text-[11.5px] font-semibold">
                        {{ branch.name }}
                        <span class="ml-1 font-mono text-[9.5px] font-medium text-ink-900/35">{{ branch.code }}</span>
                      </p>
                      <p class="mt-0.5 flex items-start gap-1 text-[10px] leading-relaxed text-ink-900/45">
                        <MapPin :size="10" class="mt-0.5 shrink-0" />
                        {{ branch.address }}, {{ branch.city }}, {{ branch.state }}
                      </p>
                      <p v-if="branch.phone" class="mt-0.5 flex items-center gap-1 text-[10px] text-ink-900/40">
                        <Phone :size="10" /> {{ branch.phone }}
                      </p>
                    </div>
                    <div class="flex shrink-0 flex-col items-end gap-1.5">
                      <span class="inline-flex rounded-full border px-2 py-0.5 text-[9.5px] font-semibold" :class="statusClass(branch.status)">
                        {{ branch.status }}
                      </span>
                      <button
                        type="button"
                        class="text-[10px] font-semibold text-brand-700 transition hover:underline disabled:opacity-40 dark:text-brand-200"
                        :disabled="!canManage || branchPending === branch.id"
                        @click="toggleBranch(branch)"
                      >
                        {{ branchPending === branch.id ? 'Saving…' : branch.status === 'active' ? 'Deactivate' : 'Activate' }}
                      </button>
                    </div>
                  </div>
                </div>
              </div>
              <p v-else class="mt-2 text-[11px] text-ink-900/40">No branches have been added.</p>
            </div>

            <div class="px-4 py-4">
              <div class="flex items-center gap-2">
                <span class="flex size-7 items-center justify-center rounded-lg bg-canvas text-ink-900/55 dark:bg-white/10">
                  <Users :size="13" />
                </span>
                <h3 class="text-[12px] font-semibold">Team &amp; owner</h3>
              </div>
              <div class="mt-3 rounded-xl border border-ink-900/10 px-3 py-2.5 dark:border-white/10">
                <p class="text-[10px] font-semibold text-ink-900/35">Owner account</p>
                <p class="mt-1 text-[11.5px] font-semibold">{{ detail.owner.full_name }}</p>
                <p class="flex items-center gap-1 text-[10.5px] text-ink-900/45">
                  <Mail :size="10" /> {{ detail.owner.email }}
                </p>
                <p v-if="detail.owner.phone" class="mt-0.5 flex items-center gap-1 text-[10.5px] text-ink-900/45">
                  <Phone :size="10" /> {{ detail.owner.phone }}
                </p>
                <p class="mt-1 text-[10px] text-ink-900/35">
                  Joined {{ formatDate(detail.owner.created_at) }}, Last login {{ formatDateTime(detail.owner.last_login_at) }}
                </p>
              </div>
              <div v-if="detail.members.length" class="mt-2 space-y-1.5">
                <div
                  v-for="member in detail.members"
                  :key="member.id"
                  class="flex items-center justify-between gap-2 rounded-lg bg-canvas px-2.5 py-2 dark:bg-white/5"
                >
                  <div class="min-w-0">
                    <p class="truncate text-[10.5px] font-medium">{{ member.full_name }}</p>
                    <p class="truncate text-[9.5px] text-ink-900/40">
                      {{ member.title || member.roles.join(', ') || 'Team member' }}
                    </p>
                  </div>
                  <span class="shrink-0 text-[9px] font-semibold text-ink-900/35">{{ member.status }}</span>
                </div>
              </div>
              <p v-else class="mt-2 text-[10.5px] text-ink-900/40">No additional team members.</p>
            </div>
          </div>
        </section>

        <section v-else class="dash-panel rounded-xl border p-6 text-center">
          <span class="mx-auto flex size-11 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
            <Building2 :size="20" />
          </span>
          <p class="mt-3 text-[13px] font-semibold">Select a business</p>
          <p class="mx-auto mt-1 max-w-[260px] text-[11.5px] leading-relaxed text-ink-900/45">
            Choose a business from the list to review its profile, branding, configuration, branches
            and owner account.
          </p>
          <div class="mt-3 flex items-center justify-center gap-3 text-[10px] text-ink-900/30">
            <span class="inline-flex items-center gap-1"><Truck :size="11" /> Operations</span>
            <span class="inline-flex items-center gap-1"><CalendarDays :size="11" /> Bookings</span>
          </div>
        </section>
      </aside>
    </div>
  </div>
</template>
