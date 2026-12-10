<script setup lang="ts">
import { ArrowDownRight, ArrowUpRight, CircleAlert, Loader2, MapPin, Route, TrendingUp } from 'lucide-vue-next'

useHead({ title: 'Analytics · BOL' })

interface AnalyticsPoint {
  key: string
  label: string
  bookings: number
  delivered: number
  gross_minor: number
  net_minor: number
}
interface AnalyticsResponse {
  period: { range: string; bucket: string; from: string; to: string; timezone: string }
  summary: {
    bookings: number
    delivered: number
    cancelled: number
    pending_requests: number
    unique_customers: number
    completion_rate: number
    average_delivery_hours: number
    gross_minor: number
    commission_minor: number
    net_minor: number
  }
  series: AnalyticsPoint[]
  status_breakdown: { key: string; count: number }[]
  payment_mix: { key: string; count: number; amount_minor: number }[]
  destinations: { key: string; count: number; amount_minor: number }[]
  speed_mix: { key: string; count: number }[]
}

const { api } = useApi()
const { detail, load } = useWorkspace()
const range = ref<'7d' | '30d' | '90d' | '12m'>('30d')
const metric = ref<'net' | 'bookings' | 'delivered'>('net')
const data = ref<AnalyticsResponse | null>(null)
const loading = ref(true)
const error = ref('')

const ranges = [
  { key: '7d' as const, label: '7 days' },
  { key: '30d' as const, label: '30 days' },
  { key: '90d' as const, label: '90 days' },
  { key: '12m' as const, label: '12 months' },
]

const currency = computed(() => detail.value?.settings.currency || 'NGN')

onMounted(async () => {
  await load()
  await fetchAnalytics()
})

async function fetchAnalytics() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api<AnalyticsResponse>(`/companies/me/analytics?range=${range.value}`)
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load analytics.')
  } finally {
    loading.value = false
  }
}

async function setRange(next: typeof range.value) {
  if (range.value === next) return
  range.value = next
  await fetchAnalytics()
}

function formatMoney(minor: number) {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency: currency.value,
    maximumFractionDigits: 0,
  }).format(minor / 100)
}

function formatHours(hours: number) {
  if (!hours) return '—'
  if (hours < 24) return `${hours.toFixed(1)}h`
  return `${(hours / 24).toFixed(1)}d`
}

function formatPercent(value: number) {
  return `${value.toFixed(value >= 10 ? 0 : 1)}%`
}

function labelize(value: string) {
  return value.replaceAll('_', ' ')
}

const summaryCards = computed(() => {
  const summary = data.value?.summary
  return [
    {
      label: 'Net earnings',
      value: formatMoney(summary?.net_minor ?? 0),
      detail: `${formatMoney(summary?.gross_minor ?? 0)} gross · ${formatMoney(summary?.commission_minor ?? 0)} BOL commission`,
      tone: 'success',
    },
    {
      label: 'Bookings',
      value: summary?.bookings ?? 0,
      detail: `${summary?.unique_customers ?? 0} unique customers`,
      tone: 'brand',
    },
    {
      label: 'Delivered',
      value: summary?.delivered ?? 0,
      detail: `${summary?.pending_requests ?? 0} requests still waiting`,
      tone: 'accent',
    },
    {
      label: 'Completion rate',
      value: formatPercent(summary?.completion_rate ?? 0),
      detail: `${summary?.cancelled ?? 0} cancelled or expired`,
      tone: 'neutral',
    },
    {
      label: 'Avg. delivery time',
      value: formatHours(summary?.average_delivery_hours ?? 0),
      detail: 'Accepted to verified delivery',
      tone: 'brand',
    },
  ] as const
})

const chartPoints = computed(() => {
  const points = data.value?.series ?? []
  if (metric.value === 'net') {
    return points.map((point) => ({ label: point.label, value: point.net_minor, display: formatMoney(point.net_minor) }))
  }
  if (metric.value === 'delivered') {
    return points.map((point) => ({ label: point.label, value: point.delivered, display: String(point.delivered) }))
  }
  return points.map((point) => ({ label: point.label, value: point.bookings, display: String(point.bookings) }))
})

const chartMax = computed(() => Math.max(1, ...chartPoints.value.map((point) => point.value)))
const chartTotal = computed(() => chartPoints.value.reduce((total, point) => total + point.value, 0))
const chartPeak = computed(() => {
  const peak = chartPoints.value.reduce((best, point) => (point.value > best.value ? point : best), chartPoints.value[0] ?? { label: '', value: 0, display: '' })
  return peak
})

function barHeight(value: number) {
  return `${Math.max(value > 0 ? 3 : 1.5, Math.round((value / chartMax.value) * 100))}%`
}

const statusMax = computed(() => Math.max(1, ...(data.value?.status_breakdown ?? []).map((item) => item.count)))
const paymentTotal = computed(() => (data.value?.payment_mix ?? []).reduce((sum, item) => sum + item.count, 0))
const speedTotal = computed(() => (data.value?.speed_mix ?? []).reduce((sum, item) => sum + item.count, 0))

function paymentLabel(method: string) {
  return {
    paystack: 'Paystack checkout',
    cash: 'Cash',
    pos: 'Card / POS',
    bank_transfer: 'Bank transfer',
    unpaid: 'Unpaid',
    other: 'Other',
  }[method] || labelize(method)
}

function statusTone(status: string) {
  if (status === 'delivered') return 'bg-success-50 text-success-700'
  if (['cancelled', 'declined', 'expired', 'delivery_failed', 'returned'].includes(status)) return 'bg-rose-50 text-rose-700'
  if (['assigned', 'picked_up', 'in_transit', 'out_for_delivery'].includes(status)) return 'bg-brand-50 text-brand-700'
  return 'bg-canvas text-ink-900/60'
}
</script>

<template>
  <div class="dash-page">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <p class="text-[10.5px] font-semibold tracking-[0.2em] text-brand-600 uppercase">Insights</p>
        <h1 class="mt-2 text-[clamp(1.45rem,2.5vw,1.8rem)] font-semibold tracking-[-0.04em]">Analytics</h1>
        <p class="mt-1.5 max-w-2xl text-[12.5px] leading-relaxed text-ink-900/50">
          Delivery volume, net earnings and operational performance for your business.
        </p>
      </div>
      <div class="flex flex-wrap rounded-xl border border-ink-900/10 bg-surface p-0.5">
        <button
          v-for="option in ranges"
          :key="option.key"
          type="button"
          class="rounded-lg px-3 py-2 text-[10.5px] font-semibold transition"
          :class="range === option.key ? 'bg-slate-900 text-white' : 'text-ink-900/50 hover:bg-canvas'"
          @click="setRange(option.key)"
        >
          {{ option.label }}
        </button>
      </div>
    </div>

    <p v-if="error" role="alert" class="mt-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" />{{ error }}
    </p>

    <div v-if="loading" class="mt-5 flex items-center justify-center gap-2 rounded-xl border border-ink-900/10 bg-surface p-12 text-[12px] text-ink-900/45">
      <Loader2 :size="15" class="animate-spin" /> Loading analytics…
    </div>

    <template v-else-if="data">
      <div class="mt-5 grid grid-cols-2 gap-2.5 lg:grid-cols-5">
        <DashboardStatCard
          v-for="card in summaryCards"
          :key="card.label"
          :label="card.label"
          :value="card.value"
          :detail="card.detail"
          :tone="card.tone"
        />
      </div>

      <section class="mt-4 rounded-xl border border-ink-900/10 bg-surface p-4 sm:p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="inline-flex items-center gap-1.5 text-[14px] font-semibold"><TrendingUp :size="15" /> Performance over time</h2>
            <p class="mt-1 text-[11px] text-ink-900/40">
              {{ data.period.from }} → {{ data.period.to }} · {{ data.period.bucket }} buckets
            </p>
          </div>
          <div class="flex rounded-lg border border-ink-900/10 bg-canvas p-0.5">
            <button
              v-for="option in ([
                { key: 'net', label: 'Earnings' },
                { key: 'bookings', label: 'Bookings' },
                { key: 'delivered', label: 'Delivered' },
              ] as const)"
              :key="option.key"
              type="button"
              class="rounded-md px-2.5 py-1.5 text-[10px] font-semibold transition"
              :class="metric === option.key ? 'bg-surface text-ink-900 shadow-sm' : 'text-ink-900/45'"
              @click="metric = option.key"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="mt-5 flex items-end gap-1.5 overflow-x-auto pb-1 sm:gap-2">
          <div v-for="(point, index) in chartPoints" :key="`${point.label}-${index}`" class="flex min-w-0 flex-1 flex-col items-center gap-1.5">
            <span class="text-[8.5px] font-semibold text-ink-900/40 tabular-nums">{{ point.value ? point.display : '' }}</span>
            <div class="flex h-36 w-full items-end rounded-md bg-canvas/80">
              <div
                class="w-full rounded-md bg-gradient-to-t from-brand-600 to-accent-400 transition-all"
                :style="{ height: barHeight(point.value) }"
                :title="`${point.label}: ${point.display}`"
              />
            </div>
            <span class="truncate text-[8.5px] text-ink-900/40">{{ point.label }}</span>
          </div>
        </div>
        <p class="mt-3 text-[10.5px] text-ink-900/40">
          {{ chartTotal
            ? `${metric === 'net' ? formatMoney(chartTotal) : chartTotal} total${chartPeak?.label ? ` · peak ${chartPeak.label}` : ''}.`
            : 'No activity in this period yet.' }}
        </p>
      </section>

      <div class="mt-4 grid gap-4 lg:grid-cols-2">
        <section class="rounded-xl border border-ink-900/10 bg-surface p-4 sm:p-5">
          <div class="flex items-center justify-between gap-2">
            <h2 class="text-[13.5px] font-semibold">Delivery status</h2>
            <span class="text-[10px] text-ink-900/40">{{ data.summary.bookings }} bookings</span>
          </div>
          <div v-if="!data.status_breakdown.length" class="mt-4 text-[11.5px] text-ink-900/45">No bookings in this period.</div>
          <ul v-else class="mt-3 space-y-2.5">
            <li v-for="item in data.status_breakdown" :key="item.key">
              <div class="flex items-center justify-between gap-2 text-[10.5px]">
                <span class="capitalize">{{ labelize(item.key) }}</span>
                <span class="font-semibold tabular-nums">{{ item.count }}</span>
              </div>
              <div class="mt-1 h-1.5 overflow-hidden rounded-full bg-canvas">
                <div class="h-full rounded-full bg-brand-500" :style="{ width: `${(item.count / statusMax) * 100}%` }" />
              </div>
            </li>
          </ul>
        </section>

        <section class="rounded-xl border border-ink-900/10 bg-surface p-4 sm:p-5">
          <div class="flex items-center justify-between gap-2">
            <h2 class="text-[13.5px] font-semibold">Payment mix</h2>
            <span class="text-[10px] text-ink-900/40">How customers paid</span>
          </div>
          <div v-if="!data.payment_mix.length" class="mt-4 text-[11.5px] text-ink-900/45">No payments in this period.</div>
          <ul v-else class="mt-3 divide-y divide-ink-900/8">
            <li v-for="item in data.payment_mix" :key="item.key" class="flex items-center justify-between gap-2 py-2.5 text-[11px]">
              <div>
                <p class="font-semibold">{{ paymentLabel(item.key) }}</p>
                <p class="mt-0.5 text-[9.5px] text-ink-900/40">{{ item.count }} booking{{ item.count === 1 ? '' : 's' }}</p>
              </div>
              <div class="text-right">
                <p class="font-semibold tabular-nums">{{ formatMoney(item.amount_minor) }}</p>
                <p class="mt-0.5 text-[9.5px] text-ink-900/40">{{ paymentTotal ? Math.round((item.count / paymentTotal) * 100) : 0 }}%</p>
              </div>
            </li>
          </ul>
        </section>
      </div>

      <div class="mt-4 grid gap-4 lg:grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)]">
        <section class="rounded-xl border border-ink-900/10 bg-surface">
          <div class="flex items-center justify-between gap-2 border-b border-ink-900/8 px-4 py-3.5">
            <h2 class="inline-flex items-center gap-1.5 text-[13.5px] font-semibold"><Route :size="14" /> Top destinations</h2>
            <span class="text-[10px] text-ink-900/40">By bookings</span>
          </div>
          <div v-if="!data.destinations.length" class="p-5 text-[11.5px] text-ink-900/45">No destinations in this period.</div>
          <div v-else class="overflow-x-auto">
            <table class="w-full min-w-[440px] text-left text-[11px]">
              <thead class="text-[9px] tracking-wide text-ink-900/40 uppercase">
                <tr>
                  <th class="px-4 py-2.5">Destination</th>
                  <th class="px-4 py-2.5 text-right">Bookings</th>
                  <th class="px-4 py-2.5 text-right">Delivered value</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-ink-900/8">
                <tr v-for="item in data.destinations" :key="item.key">
                  <td class="px-4 py-2.5">
                    <p class="flex max-w-[260px] items-center gap-1.5 truncate font-medium" :title="item.key">
                      <MapPin :size="11" class="shrink-0 text-brand-500" /> <span class="truncate">{{ item.key }}</span>
                    </p>
                  </td>
                  <td class="px-4 py-2.5 text-right tabular-nums">{{ item.count }}</td>
                  <td class="px-4 py-2.5 text-right font-semibold tabular-nums">{{ formatMoney(item.amount_minor) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section class="rounded-xl border border-ink-900/10 bg-surface p-4 sm:p-5">
          <h2 class="text-[13.5px] font-semibold">Service mix</h2>
          <p class="mt-0.5 text-[10.5px] text-ink-900/40">Speed chosen by customers</p>
          <div v-if="!data.speed_mix.length" class="mt-4 text-[11.5px] text-ink-900/45">No bookings in this period.</div>
          <ul v-else class="mt-3 space-y-2">
            <li v-for="item in data.speed_mix" :key="item.key" class="flex items-center justify-between gap-2 rounded-lg bg-canvas px-3 py-2.5 text-[11px]">
              <span class="capitalize">{{ labelize(item.key) }}</span>
              <span class="font-semibold tabular-nums">{{ item.count }} · {{ speedTotal ? Math.round((item.count / speedTotal) * 100) : 0 }}%</span>
            </li>
          </ul>
          <div class="mt-4 rounded-lg border border-ink-900/8 p-3">
            <p class="text-[9.5px] font-semibold tracking-wide text-ink-900/40 uppercase">Cancelled / expired</p>
            <p class="mt-1 flex items-center gap-1.5 text-[15px] font-semibold tabular-nums">
              <ArrowDownRight :size="14" class="text-rose-500" /> {{ data.summary.cancelled }}
            </p>
          </div>
          <div class="mt-2 rounded-lg border border-ink-900/8 p-3">
            <p class="text-[9.5px] font-semibold tracking-wide text-ink-900/40 uppercase">Unique customers</p>
            <p class="mt-1 flex items-center gap-1.5 text-[15px] font-semibold tabular-nums">
              <ArrowUpRight :size="14" class="text-success-600" /> {{ data.summary.unique_customers }}
            </p>
          </div>
        </section>
      </div>
    </template>
  </div>
</template>
