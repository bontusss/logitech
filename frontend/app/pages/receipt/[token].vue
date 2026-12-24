<script setup lang="ts">
import { CheckCircle2, Download, Loader2, Printer, Share2 } from 'lucide-vue-next'

interface Receipt {
  booking_reference: string
  receipt_number: string
  provider_name: string
  sender_name: string
  receiver_name: string
  pickup_address: string
  dropoff_address: string
  amount_minor: number
  currency: string
  paid_at: string | null
  issued_at: string | null
  payment_method: string | null
  payment_status: string
  status: string
  request_status: string
  delivery_verified: boolean
  receipt_url: string
  whatsapp_share_url: string
}

const route = useRoute()
const config = useRuntimeConfig()
const apiBase = (config.public.apiBase as string) || '/api/v1'
const token = computed(() => String(route.params.token || ''))

const { data, error, status } = await useAsyncData(
  () => `public-receipt:${token.value}`,
  () => $fetch<{ receipt: Receipt }>(`/public/receipts/${encodeURIComponent(token.value)}`, { baseURL: apiBase }),
  { watch: [token] },
)

const receipt = computed(() => data.value?.receipt ?? null)

useSeoMeta({
  title: () => receipt.value ? `Receipt ${receipt.value.receipt_number}` : 'Delivery receipt',
  robots: 'noindex',
})

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleString('en-NG', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function formatMoney(minor: number, currency: string) {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency,
    maximumFractionDigits: 2,
  }).format(minor / 100)
}

function methodLabel(value: string | null) {
  return {
    paystack: 'Paystack checkout',
    cash: 'Cash',
    pos: 'Card / POS',
    bank_transfer: 'Bank transfer',
  }[value || ''] || 'Paid'
}

function printReceipt() {
  window.print()
}

async function share() {
  if (!receipt.value) return
  if (navigator.share) {
    await navigator.share({ title: `Receipt ${receipt.value.receipt_number}`, url: receipt.value.receipt_url })
    return
  }
  await navigator.clipboard.writeText(receipt.value.receipt_url)
}
</script>

<template>
  <div class="min-h-dvh bg-slate-100 px-4 py-8 text-slate-900 sm:py-12">
    <div v-if="status === 'pending'" class="mx-auto flex max-w-2xl items-center justify-center gap-2 rounded-[18px] bg-white p-12 text-[13px] text-slate-500 shadow-sm">
      <Loader2 :size="16" class="animate-spin" /> Loading receipt…
    </div>

    <div v-else-if="error || !receipt" class="mx-auto max-w-2xl rounded-[18px] border border-red-200 bg-white p-10 text-center shadow-sm">
      <h1 class="text-[18px] font-bold">Receipt not found</h1>
      <p class="mt-2 text-[12.5px] text-slate-500">This receipt link is invalid or the payment has not been confirmed yet.</p>
      <NuxtLink to="/" class="mt-5 inline-flex rounded-xl bg-slate-900 px-4 py-2.5 text-[12px] font-semibold text-white">Back to BOL</NuxtLink>
    </div>

    <article v-else class="mx-auto max-w-2xl overflow-hidden rounded-[18px] border border-slate-200 bg-white shadow-sm">
      <header class="flex flex-wrap items-start justify-between gap-4 border-b border-slate-200 bg-slate-50 px-6 py-5">
        <div>
          <p class="text-[10px] font-bold text-brand-700">BOL, Based on Logistics</p>
          <h1 class="mt-1 text-[22px] font-extrabold tracking-tight">Payment receipt</h1>
          <p class="mt-1 text-[11.5px] text-slate-500">{{ receipt.provider_name }}</p>
        </div>
        <span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-[10.5px] font-bold text-emerald-700">
          <CheckCircle2 :size="13" /> Paid
        </span>
      </header>

      <div class="px-6 py-5">
        <div class="flex flex-wrap items-end justify-between gap-3">
          <div>
            <p class="text-[10px] font-semibold text-slate-500">Receipt number</p>
            <p class="mt-1 font-mono text-[12px] font-semibold">{{ receipt.receipt_number }}</p>
          </div>
          <p class="text-[26px] font-extrabold tracking-tight tabular-nums">{{ formatMoney(receipt.amount_minor, receipt.currency) }}</p>
        </div>

        <dl class="mt-6 divide-y divide-slate-100 text-[12px]">
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Booking reference</dt><dd class="font-medium">{{ receipt.booking_reference }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Paid on</dt><dd class="font-medium">{{ formatDate(receipt.paid_at) }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Payment method</dt><dd class="font-medium">{{ methodLabel(receipt.payment_method) }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Pickup</dt><dd class="font-medium">{{ receipt.pickup_address }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Delivery</dt><dd class="font-medium">{{ receipt.dropoff_address }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Sender</dt><dd class="font-medium">{{ receipt.sender_name }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Receiver</dt><dd class="font-medium">{{ receipt.receiver_name }}</dd></div>
          <div class="grid gap-1 py-2.5 sm:grid-cols-[160px_minmax(0,1fr)]"><dt class="text-slate-500">Delivery verified</dt><dd class="font-medium">{{ receipt.delivery_verified ? 'Yes' : 'Pending delivery' }}</dd></div>
        </dl>

        <p class="mt-5 rounded-xl bg-slate-50 px-3.5 py-3 text-[10.5px] leading-5 text-slate-500">
          This receipt confirms payment received for this booking. Delivery is only complete after the receiver’s six-digit code is verified.
        </p>

        <div class="mt-5 flex flex-wrap gap-2">
          <button type="button" class="inline-flex items-center gap-1.5 rounded-xl bg-slate-900 px-3.5 py-2.5 text-[11.5px] font-semibold text-white" @click="printReceipt">
            <Printer :size="13" /> Print
          </button>
          <a :href="receipt.whatsapp_share_url" target="_blank" rel="noopener" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 px-3.5 py-2.5 text-[11.5px] font-semibold">
            <Share2 :size="13" /> Share
          </a>
          <button type="button" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 px-3.5 py-2.5 text-[11.5px] font-semibold" @click="share">
            <Download :size="13" /> Copy link
          </button>
        </div>

        <p class="mt-6 text-[11px] text-slate-500">BOL is a product of Bolapp Technologies Limited.</p>
      </div>
    </article>
  </div>
</template>
