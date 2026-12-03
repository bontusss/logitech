<script setup lang="ts">
import {
  ArrowRight,
  CircleAlert,
  FileText,
  Loader2,
  MapPin,
  Package,
  PackageCheck,
  ReceiptText,
  Search,
  Wallet,
} from 'lucide-vue-next'
import type { CustomerBooking, CustomerSpendingPoint, CustomerTransaction } from '~/types/customer'

interface SavedQuote {
  saved_quote_id: string
  selection_status: string
  selected_at: string | null
  quote: {
    provider_name: string
    provider_logo: string
    provider_slug: string
    booking_slug: string | null
    origin_zone_name: string
    origin_city: string
    destination_zone_name: string
    destination_city: string
    total_price_minor: number
    currency: string
    expires_at: string
    status: string
  }
  expired: boolean
}

const { user } = useAuth()
const { api } = useApi()
const {
  loading,
  error,
  load,
  overview,
  financials,
  bookings,
  deliveredBookings,
  stateFor,
  formatMoney,
} = useCustomerDashboard()

const quotes = ref<SavedQuote[]>([])
const quotesLoading = ref(false)
const quotesError = ref('')
const spendingRange = ref<'daily' | 'weekly' | 'monthly'>('daily')

watch(
  () => user.value?.id,
  (id) => { if (id) void load() },
  { immediate: true },
)

onMounted(loadQuotes)

async function loadQuotes() {
  quotesLoading.value = true
  quotesError.value = ''
  try {
    const result = await api<{ quotes: SavedQuote[] }>('/customer/quotes')
    quotes.value = result.quotes
  } catch (cause) {
    quotesError.value = apiErrorMessage(cause, 'Could not load your saved quotes.')
  } finally {
    quotesLoading.value = false
  }
}

const firstName = computed(() => user.value?.full_name?.split(' ')[0] || 'there')
const currency = computed(() => financials.value?.financial.currency || bookingsCurrency.value)

const bookingsCurrency = computed(() => bookings.value[0]?.currency || 'NGN')

const paidActiveShipments = computed(() =>
  bookings.value.filter(
    (booking) => booking.is_paid && booking.status !== 'delivered' && booking.status !== 'cancelled',
  ).length,
)

const pendingPaymentBookings = computed(() =>
  bookings.value.filter(
    (booking) => booking.request_status === 'awaiting_payment' && !booking.is_paid,
  ),
)

const pendingQuoteBookings = computed(() =>
  bookings.value.filter((booking) =>
    ['pending', 'revised'].includes(booking.request_status) &&
    booking.status !== 'delivered' && booking.status !== 'cancelled',
  ).length,
)

const refundedBookings = computed(() =>
  bookings.value.filter((booking) => Boolean(booking.refunded_at)),
)

const stats = computed(() => {
  const financial = financials.value?.financial
  const totalSpent = financial?.total_spent_minor ?? overview.value?.paid_minor ?? 0
  const pendingAmount = financial?.pending_payments_minor
    ?? pendingPaymentBookings.value.reduce((sum, booking) => sum + booking.delivery_price_minor, 0)
  const pendingCount = financial?.pending_payments_count ?? pendingPaymentBookings.value.length
  const refundAmount = financial?.refunds_minor
    ?? refundedBookings.value.reduce((sum, booking) => sum + booking.delivery_price_minor, 0)
  const refundCount = financial?.refunds_count ?? refundedBookings.value.length

  return [
    {
      label: 'Total spent',
      value: formatAmount(totalSpent, currency.value),
      detail: 'Lifetime successful shipment payments',
      tone: 'success' as const,
      emphasis: true,
    },
    {
      label: 'Active shipments',
      value: financial?.active_shipments ?? (overview.value?.active ?? paidActiveShipments.value),
      detail: 'Paid and not yet delivered',
      tone: 'brand' as const,
      emphasis: false,
    },
    {
      label: 'Pending payments',
      value: formatAmount(pendingAmount, currency.value),
      detail: `${pendingCount} accepted booking${pendingCount === 1 ? '' : 's'} awaiting payment`,
      tone: 'accent' as const,
      emphasis: false,
    },
    {
      label: 'Completed shipments',
      value: financial?.completed_shipments ?? (overview.value?.delivered ?? deliveredBookings.value.length),
      detail: 'Delivered successfully',
      tone: 'neutral' as const,
      emphasis: false,
    },
    {
      label: 'Pending quotes',
      value: financial?.pending_quotes ?? pendingQuoteBookings.value,
      detail: 'Awaiting a provider or your decision',
      tone: 'accent' as const,
      emphasis: false,
    },
    {
      label: 'Refunds',
      value: formatAmount(refundAmount, currency.value),
      detail: `${refundCount} successfully processed`,
      tone: 'neutral' as const,
      emphasis: false,
    },
  ]
})

const spendingSeries = computed<CustomerSpendingPoint[]>(
  () => financials.value?.chart?.[spendingRange.value] ?? [],
)
const spendingMax = computed(() => Math.max(1, ...spendingSeries.value.map((point) => point.spent_minor)))
const spendingTotal = computed(() =>
  spendingSeries.value.reduce((sum, point) => sum + point.spent_minor, 0),
)

function spendingBarHeight(amount: number) {
  return `${Math.max(amount > 0 ? 4 : 2, Math.round((amount / spendingMax.value) * 100))}%`
}

const recentShipments = computed(() =>
  [...bookings.value]
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    .slice(0, 6),
)

const transactions = computed(() => financials.value?.transactions ?? [])
const visibleQuotes = computed(() => quotes.value.slice(0, 4))

const quickActions = [
  {
    label: 'Book a shipment',
    detail: 'Start with a route and package',
    to: '/#rate-search',
    icon: Package,
  },
  {
    label: 'Compare rates',
    detail: 'See providers serving your route',
    to: '/dashboard/customer/providers',
    icon: Search,
  },
  {
    label: 'Track a shipment',
    detail: 'Follow a parcel with its reference',
    to: '/dashboard/customer/track',
    icon: MapPin,
  },
]

function formatAmount(minor: number, currencyCode = 'NGN') {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency: currencyCode,
    maximumFractionDigits: 0,
  }).format(minor / 100)
}

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

function bookingReference(booking: CustomerBooking) {
  return booking.tracking_code || booking.receipt_number || booking.id.slice(0, 8).toUpperCase()
}

function quoteRoute(quote: SavedQuote['quote']) {
  const from = quote.origin_zone_name || quote.origin_city
  const to = quote.destination_zone_name || quote.destination_city
  return `${from} → ${to}`
}

function quoteLink(quote: SavedQuote) {
  if (quote.expired) return '/#rate-search'
  const slug = quote.quote.booking_slug || quote.quote.provider_slug
  return slug ? `/book/${slug}` : '/dashboard/customer/quotes'
}

function transactionTitle(transaction: CustomerTransaction) {
  return transaction.type === 'refund' ? 'Refund' : 'Shipment payment'
}

function transactionStatus(transaction: CustomerTransaction) {
  return transaction.status.replaceAll('_', ' ')
}
</script>

<template>
  <div class="dash-page">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <p class="text-[10.5px] font-semibold tracking-[0.2em] text-brand-600 uppercase">
          Shipper dashboard
        </p>
        <h1 class="mt-2 text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-[-0.04em]">
          Welcome back, {{ firstName }}
        </h1>
        <p class="mt-2 max-w-xl text-[12.5px] leading-relaxed text-ink-900/50">
          What you have spent, what is committed, and what still needs your attention.
        </p>
      </div>
      <AppButton to="/#rate-search" size="md">
        Book a shipment
        <ArrowRight :size="15" />
      </AppButton>
    </div>

    <p v-if="error" role="alert" class="mt-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" />{{ error }}
    </p>

    <div class="mt-5 grid grid-cols-2 gap-3 xl:grid-cols-3">
      <DashboardStatCard
        v-for="stat in stats"
        :key="stat.label"
        :label="stat.label"
        :value="stat.value"
        :detail="stat.detail"
        :tone="stat.tone"
        :emphasis="stat.emphasis"
      />
    </div>
    <p class="mt-2 text-[10px] leading-relaxed text-ink-900/35">
      Pending quotes are not payments yet. Pending payments are accepted bookings awaiting settlement, and refunds only appear once they have been processed successfully.
    </p>

    <section class="mt-5 rounded-xl border border-ink-900/10 bg-surface p-4 sm:p-5">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="inline-flex items-center gap-1.5 text-[14px] font-semibold">
            <Wallet :size="15" /> Spending overview
          </h2>
          <p class="mt-1 text-[11px] text-ink-900/40">Successful shipment payments by date</p>
        </div>
        <div class="flex rounded-lg border border-ink-900/10 bg-canvas p-0.5">
          <button
            v-for="range in ([
              { key: 'daily', label: 'Daily' },
              { key: 'weekly', label: 'Weekly' },
              { key: 'monthly', label: 'Monthly' },
            ] as const)"
            :key="range.key"
            type="button"
            class="rounded-md px-2.5 py-1.5 text-[10px] font-semibold transition"
            :class="spendingRange === range.key ? 'bg-surface text-ink-900 shadow-sm' : 'text-ink-900/45'"
            @click="spendingRange = range.key"
          >
            {{ range.label }}
          </button>
        </div>
      </div>

      <div v-if="loading && !financials" class="mt-4 flex items-center justify-center gap-2 rounded-lg bg-canvas p-8 text-[11.5px] text-ink-900/45">
        <Loader2 :size="14" class="animate-spin" /> Loading spending…
      </div>
      <div v-else-if="!spendingSeries.length" class="mt-4 rounded-lg border border-dashed border-ink-900/10 bg-canvas/50 p-6 text-center text-[11.5px] text-ink-900/45">
        No spending yet. Successful shipment payments will appear here.
      </div>
      <template v-else>
        <div class="mt-4 flex items-end gap-1.5 overflow-x-auto pb-1 sm:gap-2">
          <div v-for="(point, index) in spendingSeries" :key="`${point.label}-${index}`" class="flex min-w-0 flex-1 flex-col items-center gap-1.5">
            <span class="text-[8.5px] font-semibold text-ink-900/40 tabular-nums">
              {{ point.spent_minor ? formatAmount(point.spent_minor, currency) : '' }}
            </span>
            <div class="flex h-28 w-full items-end rounded-md bg-canvas/80">
              <div
                class="w-full rounded-md bg-gradient-to-t from-brand-600 to-accent-400 transition-all"
                :style="{ height: spendingBarHeight(point.spent_minor) }"
                :title="`${point.label}: ${formatAmount(point.spent_minor, currency)}`"
              />
            </div>
            <span class="truncate text-[8.5px] text-ink-900/40">{{ point.label }}</span>
          </div>
        </div>
        <p class="mt-3 text-[10.5px] text-ink-900/40">
          {{ spendingTotal
            ? `${formatAmount(spendingTotal, currency)} spent in this period.`
            : 'No payments in this period.' }}
        </p>
      </template>
    </section>

    <div class="mt-4 grid gap-4 lg:grid-cols-[minmax(0,1.6fr)_minmax(250px,1fr)]">
      <section class="rounded-xl border border-ink-900/10 bg-surface">
        <div class="flex items-center justify-between gap-3 border-b border-ink-900/8 px-4 py-3.5">
          <div>
            <h2 class="text-[13.5px] font-semibold">Recent shipments</h2>
            <p class="mt-0.5 text-[10.5px] text-ink-900/40">Your latest bookings and their values</p>
          </div>
          <NuxtLink to="/dashboard/customer/shipments" class="inline-flex items-center gap-1 text-[10.5px] font-semibold text-brand-700 hover:text-brand-600">
            View all <ArrowRight :size="12" />
          </NuxtLink>
        </div>

        <div v-if="loading && !recentShipments.length" class="flex items-center justify-center gap-2 p-10 text-[12px] text-ink-900/45">
          <Loader2 :size="15" class="animate-spin" /> Loading your shipments…
        </div>
        <div v-else-if="!recentShipments.length" class="p-8 text-center">
          <span class="mx-auto flex size-11 items-center justify-center rounded-2xl bg-brand-50 text-brand-700 dark:bg-brand-400/10 dark:text-brand-200">
            <PackageCheck :size="20" />
          </span>
          <h3 class="mt-3 text-[13px] font-semibold">No shipments yet</h3>
          <p class="mx-auto mt-1 max-w-sm text-[11.5px] leading-relaxed text-ink-900/45">
            Compare providers and book your first shipment to see it here.
          </p>
          <AppButton to="/#rate-search" size="sm" class="mt-4">Book a shipment</AppButton>
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[560px] text-left text-[11px]">
            <thead class="text-[9px] tracking-wide text-ink-900/40 uppercase">
              <tr>
                <th class="px-4 py-2.5">Reference</th>
                <th class="px-4 py-2.5">Provider</th>
                <th class="px-4 py-2.5">Route</th>
                <th class="px-4 py-2.5 text-right">Amount</th>
                <th class="px-4 py-2.5">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-900/8">
              <tr v-for="booking in recentShipments" :key="booking.id" class="transition hover:bg-canvas/60">
                <td class="px-4 py-3">
                  <NuxtLink :to="`/dashboard/customer/shipments?booking=${booking.id}`" class="font-mono font-semibold text-brand-700 hover:text-brand-600">
                    {{ bookingReference(booking) }}
                  </NuxtLink>
                  <p class="mt-0.5 text-[9.5px] text-ink-900/35">{{ formatDate(booking.created_at) }}</p>
                </td>
                <td class="max-w-[130px] truncate px-4 py-3">{{ booking.provider_name }}</td>
                <td class="max-w-[220px] px-4 py-3">
                  <p class="truncate" :title="`${booking.pickup_address} → ${booking.dropoff_address}`">
                    {{ booking.pickup_address }} <span class="px-1 text-brand-500">→</span> {{ booking.dropoff_address }}
                  </p>
                </td>
                <td class="px-4 py-3 text-right font-semibold tabular-nums">{{ formatMoney(booking) }}</td>
                <td class="px-4 py-3">
                  <span class="inline-flex rounded-full border px-2 py-0.5 text-[9px] font-semibold whitespace-nowrap" :class="stateFor(booking).tone">
                    {{ stateFor(booking).label }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <aside class="space-y-4">
        <section class="rounded-xl border border-ink-900/10 bg-surface p-4">
          <h2 class="text-[13px] font-semibold">Quick actions</h2>
          <div class="mt-3 space-y-1.5">
            <NuxtLink
              v-for="action in quickActions"
              :key="action.label"
              :to="action.to"
              class="group flex items-start gap-3 rounded-xl border border-transparent px-2.5 py-2.5 transition hover:border-ink-900/8 hover:bg-canvas/70"
            >
              <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-50 text-brand-700 dark:bg-brand-400/10 dark:text-brand-200">
                <component :is="action.icon" :size="14" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-[11.5px] font-semibold">{{ action.label }}</span>
                <span class="mt-0.5 block text-[10px] leading-relaxed text-ink-900/40">{{ action.detail }}</span>
              </span>
              <ArrowRight :size="13" class="mt-2 shrink-0 text-ink-900/25 transition group-hover:translate-x-0.5 group-hover:text-brand-600" />
            </NuxtLink>
          </div>
        </section>

        <section class="rounded-xl border border-accent-200/70 bg-accent-50/60 p-4 dark:border-accent-400/20 dark:bg-accent-400/5">
          <p class="text-[9.5px] font-semibold tracking-[0.14em] text-accent-700 uppercase dark:text-accent-300">Need a hand?</p>
          <h2 class="mt-1.5 text-[13px] font-semibold">We can help with a parcel</h2>
          <p class="mt-1 text-[11px] leading-relaxed text-ink-900/55">
            Report a delayed, missing or damaged shipment, or talk to the provider from the shipment details.
          </p>
          <NuxtLink to="/dashboard/customer/support" class="mt-3 inline-flex items-center gap-1 text-[11px] font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-300">
            Get support <ArrowRight :size="12" />
          </NuxtLink>
        </section>
      </aside>
    </div>

    <div class="mt-4 grid gap-4 lg:grid-cols-[minmax(0,1.4fr)_minmax(280px,1fr)]">
      <section class="rounded-xl border border-ink-900/10 bg-surface">
        <div class="flex items-center justify-between gap-3 border-b border-ink-900/8 px-4 py-3.5">
          <div>
            <h2 class="inline-flex items-center gap-1.5 text-[13.5px] font-semibold">
              <ReceiptText :size="14" /> Recent transactions
            </h2>
            <p class="mt-0.5 text-[10.5px] text-ink-900/40">Payments, refunds and their references</p>
          </div>
          <NuxtLink to="/dashboard/customer/payments" class="text-[10.5px] font-semibold text-brand-700 hover:text-brand-600">
            View all
          </NuxtLink>
        </div>

        <div v-if="loading && !financials" class="flex items-center justify-center gap-2 p-8 text-[11.5px] text-ink-900/45">
          <Loader2 :size="14" class="animate-spin" /> Loading transactions…
        </div>
        <div v-else-if="!transactions.length" class="p-6 text-center text-[11.5px] text-ink-900/45">
          Payments and processed refunds will appear here.
        </div>
        <ul v-else class="divide-y divide-ink-900/8">
          <li v-for="transaction in transactions" :key="`${transaction.type}-${transaction.id}`">
            <NuxtLink :to="`/dashboard/customer/shipments?booking=${transaction.delivery_id}`" class="flex items-start gap-3 px-4 py-3 transition hover:bg-canvas/70">
              <span
                class="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg border"
                :class="transaction.type === 'refund'
                  ? 'border-emerald-200 bg-emerald-50 text-emerald-700'
                  : 'border-brand-200 bg-brand-50 text-brand-700'"
              >
                <ReceiptText :size="14" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span class="text-[11.5px] font-semibold">{{ transactionTitle(transaction) }}</span>
                  <span class="rounded-full bg-canvas px-1.5 py-0.5 text-[8.5px] font-semibold capitalize text-ink-900/55">
                    {{ transactionStatus(transaction) }}
                  </span>
                </span>
                <span class="mt-0.5 block truncate text-[10px] text-ink-900/40">
                  {{ transaction.booking_reference || transaction.delivery_id.slice(0, 8) }} · {{ formatDate(transaction.occurred_at) }}
                </span>
                <span class="mt-0.5 block truncate font-mono text-[9px] text-ink-900/35">
                  Ref {{ transaction.reference }}
                </span>
              </span>
              <span
                class="shrink-0 text-[11.5px] font-semibold tabular-nums"
                :class="transaction.type === 'refund' ? 'text-emerald-700' : ''"
              >
                {{ transaction.type === 'refund' ? '+' : '−' }}{{ formatAmount(transaction.amount_minor, currency) }}
              </span>
            </NuxtLink>
          </li>
        </ul>
      </section>

      <section class="rounded-xl border border-ink-900/10 bg-surface">
        <div class="flex items-center justify-between gap-3 border-b border-ink-900/8 px-4 py-3.5">
          <div>
            <h2 class="inline-flex items-center gap-1.5 text-[13.5px] font-semibold">
              <FileText :size="14" /> Saved quotes
            </h2>
            <p class="mt-0.5 text-[10.5px] text-ink-900/40">Quotes you may want to revisit</p>
          </div>
          <NuxtLink to="/dashboard/customer/quotes" class="text-[10.5px] font-semibold text-brand-700 hover:text-brand-600">
            View all
          </NuxtLink>
        </div>

        <div v-if="quotesLoading" class="flex items-center justify-center gap-2 p-8 text-[11.5px] text-ink-900/45">
          <Loader2 :size="14" class="animate-spin" /> Loading quotes…
        </div>
        <p v-else-if="quotesError" class="px-4 py-4 text-[11px] text-red-700">{{ quotesError }}</p>
        <div v-else-if="!visibleQuotes.length" class="p-6 text-center">
          <FileText :size="18" class="mx-auto text-ink-900/25" />
          <p class="mt-2 text-[11.5px] text-ink-900/45">No saved quotes yet.</p>
          <NuxtLink to="/#rate-search" class="mt-2 inline-flex items-center gap-1 text-[10.5px] font-semibold text-brand-700">
            Compare rates <ArrowRight :size="11" />
          </NuxtLink>
        </div>
        <ul v-else class="divide-y divide-ink-900/8">
          <li v-for="row in visibleQuotes" :key="row.saved_quote_id" class="px-4 py-3">
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate text-[11.5px] font-semibold">{{ row.quote.provider_name }}</p>
                <p class="mt-0.5 truncate text-[10px] text-ink-900/45">{{ quoteRoute(row.quote) }}</p>
              </div>
              <p class="shrink-0 text-[11px] font-semibold tabular-nums">{{ formatAmount(row.quote.total_price_minor, row.quote.currency) }}</p>
            </div>
            <div class="mt-2 flex items-center justify-between gap-2">
              <span
                class="rounded-full border px-1.5 py-0.5 text-[8.5px] font-semibold"
                :class="row.expired ? 'border-slate-200 bg-slate-50 text-slate-600' : 'border-brand-200 bg-brand-50 text-brand-700'"
              >
                {{ row.expired ? 'Expired' : 'Available' }}
              </span>
              <NuxtLink :to="quoteLink(row)" class="inline-flex items-center gap-1 text-[9.5px] font-semibold text-brand-700 hover:text-brand-600">
                {{ row.expired ? 'Search again' : 'Book again' }} <ArrowRight :size="10" />
              </NuxtLink>
            </div>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>
