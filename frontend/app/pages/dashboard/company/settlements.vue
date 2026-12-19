<script setup lang="ts">
import { AlertCircle, BarChart3, Check, Loader2, Receipt, RefreshCw, Wallet } from 'lucide-vue-next'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Partner settlements' })

interface Settlement {
  id: string
  delivery_id: string
  leg_id: string
  partner_id: string
  partner_name: string
  amount_minor: number
  status: 'owed' | 'paid' | 'disputed'
  is_adjustment: boolean
  note: string
  paid_at: string | null
  created_at: string
  tracking_code: string
  leg_sequence: number
  from_label: string
  to_label: string
}

interface PartnerTotal {
  partner_id: string
  partner_name: string
  owed_minor: number
  paid_minor: number
  disputed_minor: number
}

interface AnalyticsRow {
  partner_id: string
  partner_name: string
  legs_total: number
  legs_completed: number
  legs_open: number
  legs_stale: number
  partner_cost_minor: number
  exceptions_total: number
  exceptions_open: number
  attributed_revenue_minor: number
  attributed_margin_minor: number
}

const { api } = useApi()
const { load, can, notify, loading: workspaceLoading } = useWorkspace()

const settlements = ref<Settlement[]>([])
const totals = ref<PartnerTotal[]>([])
const analytics = ref<AnalyticsRow[]>([])
const loading = ref(true)
const error = ref('')
const disabled = ref(false)
const busyId = ref('')
const filters = reactive({ partner_id: '', status: '', from: '', to: '' })

const canManage = computed(() => can('partners.manage'))
const canView = computed(() => can('partners.view'))
const partnerOptions = computed(() => {
  const map = new Map<string, string>()
  for (const row of totals.value) map.set(row.partner_id, row.partner_name)
  for (const row of analytics.value) map.set(row.partner_id, row.partner_name)
  return Array.from(map, ([id, name]) => ({ id, name }))
})
const analyticsTotals = computed(() => analytics.value.reduce((sum, row) => ({
  legs_total: sum.legs_total + row.legs_total,
  legs_completed: sum.legs_completed + row.legs_completed,
  legs_open: sum.legs_open + row.legs_open,
  legs_stale: sum.legs_stale + row.legs_stale,
  partner_cost_minor: sum.partner_cost_minor + row.partner_cost_minor,
  exceptions_total: sum.exceptions_total + row.exceptions_total,
  exceptions_open: sum.exceptions_open + row.exceptions_open,
  attributed_revenue_minor: sum.attributed_revenue_minor + row.attributed_revenue_minor,
  attributed_margin_minor: sum.attributed_margin_minor + row.attributed_margin_minor,
}), {
  legs_total: 0, legs_completed: 0, legs_open: 0, legs_stale: 0,
  partner_cost_minor: 0, exceptions_total: 0, exceptions_open: 0,
  attributed_revenue_minor: 0, attributed_margin_minor: 0,
}))

function formatMoney(minor: number) {
  const sign = minor < 0 ? '-' : ''
  return `${sign}₦${Math.abs(minor / 100).toLocaleString('en-NG')}`
}

function formatDate(value: string | null) {
  return value ? new Date(value).toLocaleDateString() : '—'
}

function statusClass(status: string) {
  if (status === 'paid') return 'border-emerald-200 bg-emerald-50 text-emerald-700'
  if (status === 'disputed') return 'border-red-200 bg-red-50 text-red-700'
  return 'border-amber-200 bg-amber-50 text-amber-700'
}

async function fetchLedger() {
  loading.value = true
  error.value = ''
  disabled.value = false
  try {
    const query = new URLSearchParams()
    if (filters.partner_id) query.set('partner_id', filters.partner_id)
    if (filters.status) query.set('status', filters.status)
    if (filters.from) query.set('from', filters.from)
    if (filters.to) query.set('to', filters.to)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    const [ledger, stats] = await Promise.all([
      api<{ settlements: Settlement[]; totals_by_partner: PartnerTotal[] }>(`/companies/me/settlements/legs${suffix}`),
      api<{ partners: AnalyticsRow[] }>('/companies/me/partner-carriers/analytics').catch(() => ({ partners: [] as AnalyticsRow[] })),
    ])
    settlements.value = ledger.settlements ?? []
    totals.value = ledger.totals_by_partner ?? []
    analytics.value = stats.partners ?? []
  } catch (err) {
    const message = apiErrorMessage(err, 'Could not load the partner ledger.')
    if (/not enabled/i.test(message)) disabled.value = true
    else error.value = message
  } finally {
    loading.value = false
  }
}

async function setStatus(row: Settlement, status: 'owed' | 'paid' | 'disputed') {
  busyId.value = row.id
  error.value = ''
  try {
    const response = await api<{ settlement: Settlement }>(`/companies/me/settlements/legs/${row.id}`, {
      method: 'PATCH',
      body: { status, paid_at: status === 'paid' ? new Date().toISOString() : undefined },
    })
    if (response.settlement?.status) row.status = response.settlement.status
    notify(`Marked ${status}.`)
    await fetchLedger()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not update the ledger row.')
  } finally {
    busyId.value = ''
  }
}

onMounted(async () => {
  await load()
  await fetchLedger()
})
</script>

<template>
  <div class="dash-page">
    <div class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-ink-900/10 bg-white p-5 sm:p-6 dark:bg-slate-900/60">
      <div>
        <p class="text-[10px] font-semibold tracking-wide text-brand-700 dark:text-brand-200">PARTNER CARRIERS</p>
        <h1 class="text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-tight">Settlements and analytics</h1>
        <p class="mt-1.5 max-w-2xl text-[12px] leading-relaxed text-ink-900/60 dark:text-slate-300">
          Track partner leg costs, mark them paid, and see partner performance. Partner costs never change the customer price.
        </p>
      </div>
      <button
        v-if="canView && !disabled"
        type="button"
        class="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-ink-900/10 px-4 py-2.5 text-[12px] font-semibold text-ink-900/70 hover:bg-canvas disabled:opacity-50"
        :disabled="loading"
        @click="fetchLedger"
      >
        <RefreshCw :size="14" :class="loading ? 'animate-spin' : ''" /> Refresh
      </button>
    </div>

    <p v-if="!workspaceLoading && disabled" class="mt-4 flex items-start gap-2 rounded-lg border border-accent-200 bg-accent-50 px-3.5 py-2.5 text-[11.5px] text-accent-800">
      <AlertCircle :size="14" class="mt-0.5 shrink-0" />
      Partner carriers are not enabled for your company yet. Ask BOL support to turn them on.
    </p>
    <p v-else-if="!workspaceLoading && !canView" class="mt-4 flex items-start gap-2 rounded-lg border border-accent-200 bg-accent-50 px-3.5 py-2.5 text-[11.5px] text-accent-800">
      <AlertCircle :size="14" class="mt-0.5 shrink-0" />
      Your account cannot view partner settlements. Ask a company administrator to update your role.
    </p>
    <p v-if="error" role="alert" class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">{{ error }}</p>

    <template v-if="!disabled && canView">
      <section class="mt-4" aria-label="Totals by partner">
        <div v-if="totals.length" class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <article v-for="total in totals" :key="total.partner_id" class="rounded-xl border border-ink-900/10 bg-white p-4 dark:bg-slate-900/60">
            <div class="flex items-center gap-2">
              <span class="flex size-8 items-center justify-center rounded-full bg-brand-50 text-brand-700"><Wallet :size="14" /></span>
              <h2 class="truncate text-[12.5px] font-semibold">{{ total.partner_name }}</h2>
            </div>
            <dl class="mt-3 grid grid-cols-3 gap-2 text-[10.5px]">
              <div>
                <dt class="text-ink-900/45">Owed</dt>
                <dd class="mt-0.5 font-semibold text-amber-700">{{ formatMoney(total.owed_minor) }}</dd>
              </div>
              <div>
                <dt class="text-ink-900/45">Paid</dt>
                <dd class="mt-0.5 font-semibold text-emerald-700">{{ formatMoney(total.paid_minor) }}</dd>
              </div>
              <div>
                <dt class="text-ink-900/45">Disputed</dt>
                <dd class="mt-0.5 font-semibold text-red-700">{{ formatMoney(total.disputed_minor) }}</dd>
              </div>
            </dl>
          </article>
        </div>
        <p v-else class="rounded-xl border border-dashed border-ink-900/12 px-4 py-5 text-center text-[11.5px] text-ink-900/45">
          No partner ledger rows yet. A row is added when a partner leg starts or finishes.
        </p>
      </section>

      <section class="mt-4 overflow-hidden rounded-xl border border-ink-900/10 bg-white dark:bg-slate-900/60">
        <div class="flex flex-col gap-3 border-b border-ink-900/8 p-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 class="flex items-center gap-1.5 text-[13px] font-semibold"><Receipt :size="14" class="text-brand-700" /> Partner leg ledger</h2>
            <p class="mt-0.5 text-[10.5px] text-ink-900/40">{{ settlements.length }} row{{ settlements.length === 1 ? '' : 's' }}. A paid row cannot be changed.</p>
          </div>
          <form class="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap sm:items-end" @submit.prevent="fetchLedger">
            <label class="text-[10px] text-ink-900/50">
              Partner
              <select v-model="filters.partner_id" class="mt-1 block w-full rounded-lg border border-ink-900/10 px-2 py-1.5 text-[11px] sm:w-36">
                <option value="">All partners</option>
                <option v-for="partner in partnerOptions" :key="partner.id" :value="partner.id">{{ partner.name }}</option>
              </select>
            </label>
            <label class="text-[10px] text-ink-900/50">
              Status
              <select v-model="filters.status" class="mt-1 block w-full rounded-lg border border-ink-900/10 px-2 py-1.5 text-[11px] sm:w-28">
                <option value="">All</option>
                <option value="owed">Owed</option>
                <option value="paid">Paid</option>
                <option value="disputed">Disputed</option>
              </select>
            </label>
            <label class="text-[10px] text-ink-900/50">
              From
              <input v-model="filters.from" type="date" class="mt-1 block w-full rounded-lg border border-ink-900/10 px-2 py-1.5 text-[11px]">
            </label>
            <label class="text-[10px] text-ink-900/50">
              To
              <input v-model="filters.to" type="date" class="mt-1 block w-full rounded-lg border border-ink-900/10 px-2 py-1.5 text-[11px]">
            </label>
            <button type="submit" class="col-span-2 min-h-9 rounded-lg bg-accent-500 px-3 py-1.5 text-[11px] font-semibold text-white hover:bg-accent-400 sm:col-span-1">Apply</button>
          </form>
        </div>

        <div v-if="loading" class="flex items-center gap-2 p-6 text-[12px] text-ink-900/50">
          <Loader2 :size="15" class="animate-spin" /> Loading ledger…
        </div>
        <div v-else-if="!settlements.length" class="p-8 text-center text-[11.5px] text-ink-900/45">
          No ledger rows match these filters.
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[760px] text-left text-[11px]">
            <thead class="border-b border-ink-900/8 text-[10px] text-ink-900/45">
              <tr>
                <th class="px-4 py-2.5 font-medium">Leg</th>
                <th class="px-3 py-2.5 font-medium">Partner</th>
                <th class="px-3 py-2.5 font-medium">Amount</th>
                <th class="px-3 py-2.5 font-medium">Status</th>
                <th class="px-3 py-2.5 font-medium">Note</th>
                <th class="px-3 py-2.5 font-medium">Created</th>
                <th v-if="canManage" class="px-3 py-2.5 font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in settlements" :key="row.id" class="border-b border-ink-900/5 align-top last:border-0">
                <td class="px-4 py-3">
                  <p class="font-semibold">{{ row.tracking_code || 'Shipment' }} · leg {{ row.leg_sequence }}</p>
                  <p class="mt-0.5 text-[10px] text-ink-900/45">{{ row.from_label }} → {{ row.to_label }}</p>
                </td>
                <td class="px-3 py-3">{{ row.partner_name }}</td>
                <td class="px-3 py-3 font-semibold">{{ formatMoney(row.amount_minor) }}</td>
                <td class="px-3 py-3">
                  <span class="rounded-full border px-2 py-0.5 text-[9.5px] font-semibold capitalize" :class="statusClass(row.status)">{{ row.status }}</span>
                  <p v-if="row.is_adjustment" class="mt-1 text-[9.5px] text-ink-900/40">Adjustment</p>
                  <p v-if="row.paid_at" class="mt-1 text-[9.5px] text-ink-900/40">Paid {{ formatDate(row.paid_at) }}</p>
                </td>
                <td class="max-w-[220px] px-3 py-3 text-[10.5px] text-ink-900/55">{{ row.note || '—' }}</td>
                <td class="px-3 py-3 text-[10.5px] text-ink-900/50">{{ formatDate(row.created_at) }}</td>
                <td v-if="canManage" class="px-3 py-3">
                  <div v-if="row.status !== 'paid'" class="flex flex-wrap gap-1.5">
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2 py-1 text-[10px] font-semibold text-emerald-700 hover:bg-emerald-100 disabled:opacity-50"
                      :disabled="busyId === row.id"
                      @click="setStatus(row, 'paid')"
                    >
                      <Loader2 v-if="busyId === row.id" :size="10" class="animate-spin" />
                      <Check v-else :size="10" /> Mark paid
                    </button>
                    <button
                      v-if="row.status !== 'disputed'"
                      type="button"
                      class="inline-flex items-center gap-1 rounded-md border border-red-200 bg-red-50 px-2 py-1 text-[10px] font-semibold text-red-700 hover:bg-red-100 disabled:opacity-50"
                      :disabled="busyId === row.id"
                      @click="setStatus(row, 'disputed')"
                    >
                      Mark disputed
                    </button>
                    <button
                      v-if="row.status !== 'owed'"
                      type="button"
                      class="inline-flex items-center gap-1 rounded-md border border-amber-200 bg-amber-50 px-2 py-1 text-[10px] font-semibold text-amber-700 hover:bg-amber-100 disabled:opacity-50"
                      :disabled="busyId === row.id"
                      @click="setStatus(row, 'owed')"
                    >
                      Mark owed
                    </button>
                  </div>
                  <span v-else class="text-[10px] text-ink-900/35">Locked</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="mt-4 overflow-hidden rounded-xl border border-ink-900/10 bg-white dark:bg-slate-900/60" aria-label="Partner analytics">
        <div class="border-b border-ink-900/8 p-4">
          <h2 class="flex items-center gap-1.5 text-[13px] font-semibold"><BarChart3 :size="14" class="text-brand-700" /> Partner analytics</h2>
          <p class="mt-0.5 text-[10.5px] text-ink-900/40">
            Attributed revenue is the delivery price for shipments with this partner. Margin is that price minus all leg costs of the shipment.
          </p>
        </div>
        <div v-if="!analytics.length" class="p-6 text-center text-[11.5px] text-ink-900/45">
          No partner leg activity yet.
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[860px] text-left text-[11px]">
            <thead class="border-b border-ink-900/8 text-[10px] text-ink-900/45">
              <tr>
                <th class="px-4 py-2.5 font-medium">Partner</th>
                <th class="px-3 py-2.5 font-medium">Legs (done / open / stale)</th>
                <th class="px-3 py-2.5 font-medium">Partner cost</th>
                <th class="px-3 py-2.5 font-medium">Exceptions (open / total)</th>
                <th class="px-3 py-2.5 font-medium">Attributed revenue</th>
                <th class="px-3 py-2.5 font-medium">Attributed margin</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in analytics" :key="row.partner_id" class="border-b border-ink-900/5 last:border-0">
                <td class="px-4 py-3 font-semibold">{{ row.partner_name }}</td>
                <td class="px-3 py-3">{{ row.legs_completed }} / {{ row.legs_open }} / <span :class="row.legs_stale > 0 ? 'font-semibold text-amber-700' : ''">{{ row.legs_stale }}</span></td>
                <td class="px-3 py-3">{{ formatMoney(row.partner_cost_minor) }}</td>
                <td class="px-3 py-3">{{ row.exceptions_open }} / {{ row.exceptions_total }}</td>
                <td class="px-3 py-3">{{ formatMoney(row.attributed_revenue_minor) }}</td>
                <td class="px-3 py-3 font-semibold" :class="row.attributed_margin_minor < 0 ? 'text-red-700' : ''">{{ formatMoney(row.attributed_margin_minor) }}</td>
              </tr>
              <tr class="bg-canvas/50 text-[11px] font-semibold">
                <td class="px-4 py-3">All partners</td>
                <td class="px-3 py-3">{{ analyticsTotals.legs_completed }} / {{ analyticsTotals.legs_open }} / {{ analyticsTotals.legs_stale }}</td>
                <td class="px-3 py-3">{{ formatMoney(analyticsTotals.partner_cost_minor) }}</td>
                <td class="px-3 py-3">{{ analyticsTotals.exceptions_open }} / {{ analyticsTotals.exceptions_total }}</td>
                <td class="px-3 py-3">{{ formatMoney(analyticsTotals.attributed_revenue_minor) }}</td>
                <td class="px-3 py-3">{{ formatMoney(analyticsTotals.attributed_margin_minor) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>
