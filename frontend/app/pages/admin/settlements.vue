<script setup lang="ts">
import { CircleAlert, Play, RefreshCw } from 'lucide-vue-next'

definePageMeta({ layout: 'admin' })
useHead({ title: 'Settlements · BOL Admin' })

interface ProviderSummary {
  company_id: string
  company_name: string
  bank_name: string
  account_name: string
  account_number_masked: string
  bank_verified: boolean
  pending_minor: number
  available_minor: number
  processing_minor: number
  paid_minor: number
}
interface Batch {
  id: string
  business_date: string
  status: string
  provider_count: number
  total_minor: number
  currency: string
  started_at: string | null
  completed_at: string | null
  failure_reason: string | null
}
interface Payout {
  id: string
  company_name: string
  amount_minor: number
  status: string
  reference: string
  bank_name: string
  account_name: string
  account_number_masked: string
  failure_reason: string | null
  created_at: string
}

const { api } = useApi()
const loading = ref(true)
const error = ref('')
const running = ref(false)
const retryingId = ref('')
const providers = ref<ProviderSummary[]>([])
const batches = ref<Batch[]>([])
const payouts = ref<Payout[]>([])
const bookingId = ref('')
const adminNote = ref('')
const refundReason = ref('')
const adminBusy = ref('')
const adminMessage = ref('')

onMounted(fetchSettlements)

async function fetchSettlements() {
  loading.value = true
  error.value = ''
  try {
    const result = await api<{ providers: ProviderSummary[]; batches: Batch[]; payouts: Payout[] }>('/admin/settlements')
    providers.value = result.providers
    batches.value = result.batches
    payouts.value = result.payouts
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load platform settlements.')
  } finally {
    loading.value = false
  }
}

function formatMoney(minor: number, currency = 'NGN') {
  return new Intl.NumberFormat('en-NG', { style: 'currency', currency, maximumFractionDigits: 0 }).format(minor / 100)
}

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleString('en-NG', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

async function runPayouts() {
  running.value = true
  error.value = ''
  try {
    await api('/admin/payouts/run', { method: 'POST', body: {} })
    await fetchSettlements()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not run payouts.')
  } finally {
    running.value = false
  }
}

async function retryPayout(payout: Payout) {
  retryingId.value = payout.id
  error.value = ''
  try {
    await api(`/admin/payouts/${payout.id}/retry`, { method: 'POST', body: {} })
    await fetchSettlements()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not retry this payout.')
  } finally {
    retryingId.value = ''
  }
}

async function verifyDeliveryException() {
  if (!bookingId.value.trim() || adminNote.value.trim().length < 8) {
    adminMessage.value = 'Enter the booking reference and a note of at least 8 characters.'
    return
  }
  adminBusy.value = 'verify'
  adminMessage.value = ''
  try {
    await api(`/admin/bookings/${encodeURIComponent(bookingId.value.trim())}/verify-delivery`, {
      method: 'POST',
      body: { note: adminNote.value.trim() },
    })
    adminMessage.value = 'Delivery verified by admin exception. The action is audited.'
    adminNote.value = ''
    await fetchSettlements()
  } catch (cause) {
    adminMessage.value = apiErrorMessage(cause, 'Could not verify this delivery.')
  } finally {
    adminBusy.value = ''
  }
}

async function refundBooking() {
  if (!bookingId.value.trim() || refundReason.value.trim().length < 5) {
    adminMessage.value = 'Enter the booking reference and a refund reason.'
    return
  }
  adminBusy.value = 'refund'
  adminMessage.value = ''
  try {
    await api(`/admin/bookings/${encodeURIComponent(bookingId.value.trim())}/refund`, {
      method: 'POST',
      body: { reason: refundReason.value.trim() },
    })
    adminMessage.value = 'Refund started through Paystack.'
    refundReason.value = ''
    await fetchSettlements()
  } catch (cause) {
    adminMessage.value = apiErrorMessage(cause, 'Could not start this refund.')
  } finally {
    adminBusy.value = ''
  }
}

async function setDispute(disputed: boolean) {
  if (!bookingId.value.trim()) {
    adminMessage.value = 'Enter the booking reference first.'
    return
  }
  adminBusy.value = 'dispute'
  adminMessage.value = ''
  try {
    await api(`/admin/bookings/${encodeURIComponent(bookingId.value.trim())}/dispute`, {
      method: 'POST',
      body: { disputed },
    })
    adminMessage.value = disputed ? 'Booking marked as disputed; earnings are held.' : 'Dispute cleared.'
    await fetchSettlements()
  } catch (cause) {
    adminMessage.value = apiErrorMessage(cause, 'Could not update the dispute state.')
  } finally {
    adminBusy.value = ''
  }
}

const totals = computed(() => ({
  pending: providers.value.reduce((sum, item) => sum + item.pending_minor, 0),
  available: providers.value.reduce((sum, item) => sum + item.available_minor, 0),
  processing: providers.value.reduce((sum, item) => sum + item.processing_minor, 0),
  paid: providers.value.reduce((sum, item) => sum + item.paid_minor, 0),
}))
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-[22px] font-semibold tracking-[-0.035em]">Provider settlements</h1>
        <p class="mt-1.5 max-w-2xl text-[12.5px] leading-relaxed text-ink-900/50">
          Delivery earnings, payout batches and Paystack transfer status across every provider.
        </p>
      </div>
      <button type="button" :disabled="running" class="inline-flex items-center gap-1.5 rounded-full bg-accent-500 px-4 py-2.5 text-[11.5px] font-semibold text-ink-950 disabled:opacity-60" @click="runPayouts">
        <BolLoader v-if="running" :size="13" />
        <Play v-else :size="13" />
        Run payouts now
      </button>
    </div>

    <p v-if="error" role="alert" class="flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" />{{ error }}
    </p>

    <div v-if="loading" class="flex items-center justify-center gap-2 rounded-xl border border-ink-900/10 bg-surface p-10 text-[12px] text-ink-900/45">
      <BolLoader :size="15" /> Loading settlements…
    </div>

    <template v-else>
      <div class="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-4">
        <div v-for="card in [
          { label: 'Pending', value: totals.pending },
          { label: 'Available', value: totals.available },
          { label: 'Processing', value: totals.processing },
          { label: 'Paid to date', value: totals.paid },
        ]" :key="card.label" class="rounded-xl border border-ink-900/10 bg-surface p-4">
          <p class="text-[10px] font-semibold text-ink-900/45">{{ card.label }}</p>
          <p class="mt-2 text-[19px] font-semibold tabular-nums">{{ formatMoney(card.value) }}</p>
        </div>
      </div>

      <section class="rounded-xl border border-ink-900/10 bg-surface">
        <div class="border-b border-ink-900/8 px-4 py-3">
          <h2 class="text-[13px] font-semibold">Providers</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[720px] text-left text-[11.5px]">
            <thead class="text-[9.5px] text-ink-900/40">
              <tr><th class="px-4 py-2.5">Provider</th><th class="px-4 py-2.5">Payout account</th><th class="px-4 py-2.5 text-right">Pending</th><th class="px-4 py-2.5 text-right">Available</th><th class="px-4 py-2.5 text-right">Processing</th><th class="px-4 py-2.5 text-right">Paid</th></tr>
            </thead>
            <tbody class="divide-y divide-ink-900/8">
              <tr v-for="provider in providers" :key="provider.company_id">
                <td class="px-4 py-2.5 font-semibold">{{ provider.company_name }}</td>
                <td class="px-4 py-2.5">
                  <span v-if="provider.bank_verified">{{ provider.bank_name }}, {{ provider.account_number_masked }}</span>
                  <span v-else class="text-rose-600">No verified account</span>
                </td>
                <td class="px-4 py-2.5 text-right tabular-nums">{{ formatMoney(provider.pending_minor) }}</td>
                <td class="px-4 py-2.5 text-right font-semibold tabular-nums">{{ formatMoney(provider.available_minor) }}</td>
                <td class="px-4 py-2.5 text-right tabular-nums">{{ formatMoney(provider.processing_minor) }}</td>
                <td class="px-4 py-2.5 text-right tabular-nums">{{ formatMoney(provider.paid_minor) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="rounded-xl border border-ink-900/10 bg-surface p-4">
        <h2 class="text-[13px] font-semibold">Booking exceptions</h2>
        <p class="mt-1 text-[11px] text-ink-900/45">Verify a delivery when the receiver cannot provide their code, refund a payment, or place a booking in dispute.</p>
        <p v-if="adminMessage" class="mt-2 rounded-lg bg-canvas px-3 py-2 text-[11px] text-ink-900/60">{{ adminMessage }}</p>
        <div class="mt-3 grid gap-2 sm:grid-cols-2">
          <label class="block text-[10.5px] font-semibold text-ink-900/55">Booking reference
            <input v-model="bookingId" placeholder="Booking UUID" class="mt-1 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2.5 font-mono text-[11px]" />
          </label>
          <label class="block text-[10.5px] font-semibold text-ink-900/55">Admin note (delivery exception)
            <input v-model="adminNote" maxlength="500" placeholder="Why is the code being bypassed?" class="mt-1 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2.5 text-[11px]" />
          </label>
          <label class="block text-[10.5px] font-semibold text-ink-900/55">Refund reason
            <input v-model="refundReason" maxlength="500" placeholder="Reason shared with the refund record" class="mt-1 w-full rounded-lg border border-ink-900/12 bg-surface px-3 py-2.5 text-[11px]" />
          </label>
        </div>
        <div class="mt-2.5 flex flex-wrap gap-2">
          <button type="button" :disabled="adminBusy === 'verify'" class="rounded-lg border border-success-200 bg-success-50 px-3 py-2 text-[11px] font-semibold text-success-700 transition hover:border-success-300 disabled:opacity-50 dark:border-success-500/25 dark:bg-success-500/10 dark:text-success-200" @click="verifyDeliveryException">Verify delivery</button>
          <button type="button" :disabled="adminBusy === 'refund'" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[11px] font-semibold text-red-700 transition hover:border-red-300 disabled:opacity-50 dark:border-red-500/25 dark:bg-red-500/10 dark:text-red-200" @click="refundBooking">Start refund</button>
          <button type="button" :disabled="adminBusy === 'dispute'" class="rounded-lg border border-ink-900/15 px-3 py-2 text-[11px] font-semibold disabled:opacity-50" @click="setDispute(true)">Mark disputed</button>
          <button type="button" :disabled="adminBusy === 'dispute'" class="rounded-lg border border-ink-900/15 px-3 py-2 text-[11px] font-semibold disabled:opacity-50" @click="setDispute(false)">Clear dispute</button>
        </div>
      </section>

      <section class="rounded-xl border border-ink-900/10 bg-surface">
        <div class="border-b border-ink-900/8 px-4 py-3"><h2 class="text-[13px] font-semibold">Recent payout batches</h2></div>
        <div v-if="!batches.length" class="p-5 text-[11.5px] text-ink-900/45">No batches yet.</div>
        <ul v-else class="divide-y divide-ink-900/8">
          <li v-for="batch in batches" :key="batch.id" class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-[11.5px]">
            <div>
              <p class="font-semibold">{{ formatDate(batch.business_date) }}, {{ batch.provider_count }} provider{{ batch.provider_count === 1 ? '' : 's' }}</p>
              <p class="mt-0.5 text-[10px] text-ink-900/45">{{ formatDate(batch.started_at) }} → {{ formatDate(batch.completed_at) }}</p>
            </div>
            <div class="flex items-center gap-2">
              <span class="rounded-full bg-canvas px-2 py-0.5 text-[9.5px] font-semibold capitalize">{{ batch.status.replaceAll('_', ' ') }}</span>
              <span class="font-semibold tabular-nums">{{ formatMoney(batch.total_minor, batch.currency) }}</span>
            </div>
          </li>
        </ul>
      </section>

      <section class="rounded-xl border border-ink-900/10 bg-surface">
        <div class="border-b border-ink-900/8 px-4 py-3"><h2 class="text-[13px] font-semibold">Payout transfers</h2></div>
        <div v-if="!payouts.length" class="p-5 text-[11.5px] text-ink-900/45">No payouts yet.</div>
        <ul v-else class="divide-y divide-ink-900/8">
          <li v-for="payout in payouts" :key="payout.id" class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-[11.5px]">
            <div class="min-w-0">
              <p class="font-semibold">{{ payout.company_name }}, {{ formatMoney(payout.amount_minor) }}</p>
              <p class="mt-0.5 text-[10px] text-ink-900/45">{{ payout.bank_name }}, {{ payout.account_number_masked }}, {{ formatDate(payout.created_at) }}</p>
              <p v-if="payout.failure_reason" class="mt-0.5 text-[10px] text-rose-600">{{ payout.failure_reason }}</p>
            </div>
            <div class="flex items-center gap-2">
              <span class="rounded-full bg-canvas px-2 py-0.5 text-[9.5px] font-semibold capitalize">{{ payout.status.replaceAll('_', ' ') }}</span>
              <button
                v-if="['failed', 'reversed'].includes(payout.status)"
                type="button"
                :disabled="retryingId === payout.id"
                class="inline-flex items-center gap-1 rounded-lg border border-ink-900/15 px-2.5 py-1.5 text-[10.5px] font-semibold disabled:opacity-50"
                @click="retryPayout(payout)"
              >
                <BolLoader v-if="retryingId === payout.id" :size="11" />
                <RefreshCw v-else :size="11" /> Retry
              </button>
            </div>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
