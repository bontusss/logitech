<script setup lang="ts">
import { Loader2, RefreshCw, Store } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Providers · Admin', robots: 'noindex' })

interface AdminProvider {
  id: string
  name: string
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
  owner_name: string | null
  owner_email: string | null
}

const { api } = useApi()
const { user } = useAuth()
const { notify } = useWorkspace()

const providers = ref<AdminProvider[]>([])
const loading = ref(true)
const loadError = ref('')
const approvingId = ref('')
const statusPendingId = ref('')
const foundingSelections = reactive<Record<string, boolean>>({})

const canApprove = computed(() => user.value?.platform_role !== 'support')

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

function statusClass(status: string) {
  if (status === 'verified' || status === 'active') return 'bg-success-50 text-success-700 border-success-200'
  if (status === 'under_review') return 'bg-brand-50 text-brand-700 border-brand-200'
  if (status === 'pending' || status === 'pending_review') return 'bg-accent-50 text-accent-700 border-accent-200'
  if (status === 'rejected' || status === 'suspended') return 'bg-red-50 text-red-700 border-red-200'
  return 'bg-slate-50 text-slate-600 border-slate-200'
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await api<{ providers: AdminProvider[] }>('/admin/overview')
    providers.value = data.providers
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load providers.')
  } finally {
    loading.value = false
  }
}

async function approve(provider: AdminProvider) {
  if (!canApprove.value) return
  approvingId.value = provider.id
  try {
    const foundingPartner = Boolean(foundingSelections[provider.id])
    const result = await api<{ company: { founding_partner?: boolean; founding_partner_until?: string | null } }>(
      `/admin/providers/${provider.id}/approve`,
      { method: 'POST', body: { founding_partner: foundingPartner } },
    )
    provider.status = 'verified'
    provider.onboarding_status = 'complete'
    provider.verified_at = new Date().toISOString()
    provider.founding_partner = result.company?.founding_partner ?? foundingPartner
    provider.founding_partner_until = result.company?.founding_partner_until ?? null
    notify(
      provider.founding_partner
        ? `${provider.name} is now a verified founding partner.`
        : `${provider.name} is now a verified provider.`,
    )
  } catch (err) {
    notify(apiErrorMessage(err, 'Could not approve this provider.'), 'error')
  } finally {
    approvingId.value = ''
  }
}

async function toggleSuspension(provider: AdminProvider) {
  if (!canApprove.value) return
  const suspending = provider.status !== 'suspended'
  if (
    suspending &&
    !window.confirm(
      `Suspend ${provider.name}? Its booking page will show that it is not taking bookings, and it will not appear in marketplace search.`,
    )
  ) {
    return
  }
  statusPendingId.value = provider.id
  try {
    const result = await api<{ company: { status: string; onboarding_status: string } }>(
      `/admin/businesses/${provider.id}/${suspending ? 'suspend' : 'activate'}`,
      { method: 'POST', body: {} },
    )
    provider.status = result.company.status
    provider.onboarding_status = result.company.onboarding_status
    notify(suspending ? `${provider.name} has been suspended.` : `${provider.name} is active again.`)
  } catch (err) {
    notify(apiErrorMessage(err, 'Could not update this provider.'), 'error')
  } finally {
    statusPendingId.value = ''
  }
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero rounded-xl border p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="max-w-[65ch]">
          <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
            Providers
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            Approve logistics companies and mark founding partners during approval.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex min-h-11 cursor-pointer items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-[12px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50"
          :disabled="loading"
          @click="load"
        >
          <RefreshCw :size="14" :class="loading ? 'animate-spin' : ''" /> Refresh
        </button>
      </div>
    </header>

    <p v-if="loadError" role="alert" class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
      {{ loadError }}
    </p>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-ink-900/8 px-4 py-3.5 dark:border-white/10">
        <div class="flex items-center gap-2.5">
          <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
            <Store :size="15" />
          </span>
          <div>
            <h2 class="text-[13.5px] font-semibold">Logistics providers</h2>
            <p class="text-[11px] text-ink-900/40">Approve a provider to move it into the marketplace.</p>
          </div>
        </div>
        <p v-if="!canApprove" class="text-[11px] text-ink-900/40">Support accounts have read-only access.</p>
      </div>

      <div v-if="loading && !providers.length" class="flex items-center gap-2 px-4 py-10 text-[12.5px] text-ink-900/40">
        <Loader2 :size="15" class="animate-spin" /> Loading providers…
      </div>
      <div v-else-if="!providers.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/40">
        No provider companies have signed up yet.
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[820px] text-left">
          <thead class="bg-canvas/70 text-[10.5px] text-ink-900/40 dark:bg-white/5">
            <tr>
              <th class="px-4 py-2.5 font-medium">Company</th>
              <th class="px-4 py-2.5 font-medium">CAC name</th>
              <th class="px-4 py-2.5 font-medium">Owner</th>
              <th class="px-4 py-2.5 font-medium">Status</th>
              <th class="px-4 py-2.5 font-medium">Joined</th>
              <th class="px-4 py-2.5 text-right font-medium">Action</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-ink-900/6">
            <tr v-for="provider in providers" :key="provider.id" class="align-top">
              <td class="px-4 py-3">
                <p class="text-[12.5px] font-semibold">{{ provider.name }}</p>
                <p class="mt-0.5 text-[11px] text-ink-900/40">{{ provider.business_email }}</p>
                <p class="text-[11px] text-ink-900/40">
                  {{ [provider.city, provider.state].filter(Boolean).join(', ') || 'No location' }}
                </p>
              </td>
              <td class="px-4 py-3 text-[12px]">
                <span v-if="provider.cac_business_name">{{ provider.cac_business_name }}</span>
                <span v-else class="text-accent-600">Not provided</span>
              </td>
              <td class="px-4 py-3 text-[12px]">
                <p>{{ provider.owner_name || '—' }}</p>
                <p class="text-[11px] text-ink-900/40">{{ provider.owner_email }}</p>
              </td>
              <td class="px-4 py-3">
                <span
                  class="inline-flex rounded-full border px-2 py-0.5 text-[10.5px] font-medium capitalize"
                  :class="statusClass(provider.status)"
                >
                  {{ provider.status.replace('_', ' ') }}
                </span>
              </td>
              <td class="px-4 py-3 text-[11.5px] text-ink-900/50">{{ formatDate(provider.created_at) }}</td>
              <td class="px-4 py-3 text-right">
                <div v-if="provider.status === 'suspended'" class="inline-flex flex-col items-end gap-2">
                  <span class="text-[11px] font-medium text-red-600">Suspended</span>
                  <button
                    type="button"
                    class="inline-flex min-h-11 cursor-pointer items-center gap-1.5 rounded-lg border border-ink-900/15 bg-surface px-3 py-1.5 text-[11.5px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:cursor-not-allowed disabled:opacity-50 sm:min-h-0"
                    :disabled="!canApprove || statusPendingId === provider.id"
                    @click="toggleSuspension(provider)"
                  >
                    <Loader2 v-if="statusPendingId === provider.id" :size="12" class="animate-spin" />
                    {{ statusPendingId === provider.id ? 'Activating…' : 'Reactivate' }}
                  </button>
                </div>
                <div v-else-if="provider.status !== 'verified'" class="inline-flex flex-col items-end gap-2">
                  <label class="inline-flex min-h-11 cursor-pointer items-center gap-2 text-[11.5px] font-medium text-ink-900/70 sm:min-h-0">
                    <input
                      v-model="foundingSelections[provider.id]"
                      type="checkbox"
                      :disabled="!canApprove"
                      class="size-4 rounded border-ink-900/20 accent-brand-600"
                    />
                    Founding partner
                  </label>
                  <button
                    type="button"
                    class="inline-flex min-h-11 cursor-pointer items-center gap-1.5 rounded-lg bg-brand-600 px-3 py-1.5 text-[11.5px] font-semibold text-white transition hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:translate-y-0 disabled:opacity-50 sm:min-h-0"
                    :disabled="!canApprove || approvingId === provider.id"
                    @click="approve(provider)"
                  >
                    <Loader2 v-if="approvingId === provider.id" :size="12" class="animate-spin" />
                    {{ approvingId === provider.id ? 'Approving…' : 'Approve' }}
                  </button>
                </div>
                <div v-else class="inline-flex flex-col items-end gap-2 text-[11px] font-medium text-success-600">
                  <p>Verified {{ formatDate(provider.verified_at) }}</p>
                  <p v-if="provider.founding_partner" class="text-ink-900/60">
                    Founding partner<span v-if="provider.founding_partner_until"> until {{ formatDate(provider.founding_partner_until) }}</span>
                  </p>
                  <button
                    v-if="canApprove"
                    type="button"
                    class="inline-flex min-h-11 cursor-pointer items-center gap-1.5 rounded-lg border border-red-200 px-3 py-1.5 text-[11.5px] font-semibold text-red-700 transition hover:border-red-300 hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-50 sm:min-h-0"
                    :disabled="statusPendingId === provider.id"
                    @click="toggleSuspension(provider)"
                  >
                    <Loader2 v-if="statusPendingId === provider.id" :size="12" class="animate-spin" />
                    {{ statusPendingId === provider.id ? 'Suspending…' : 'Suspend' }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
