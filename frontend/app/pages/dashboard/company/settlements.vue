<script setup lang="ts">
import { BadgeCheck, Building2, CircleAlert, Download, Loader2, Wallet } from 'lucide-vue-next'

useHead({ title: 'Settlements · BOL' })

interface Balance {
  pending_minor: number
  available_minor: number
  processing_minor: number
  paid_minor: number
  disputed_minor: number
  reversed_minor: number
  pending_count: number
  available_count: number
}
interface PayoutAccount {
  bank_code: string
  bank_name: string
  account_number_masked: string
  account_name: string
  verified: boolean
}
interface LedgerEntry {
  id: string
  booking_reference: string
  gross_minor: number
  commission_minor: number
  net_minor: number
  status: string
  available_at: string | null
  created_at: string
}
interface Payout {
  id: string
  amount_minor: number
  status: string
  reference: string
  bank_name: string
  account_name: string
  account_number_masked: string
  failure_reason: string | null
  requested_at: string | null
  completed_at: string | null
  business_date: string
}
interface Bank { code: string; name: string }

const { api } = useApi()
const { detail, load, can, notify } = useWorkspace()
const loading = ref(true)
const error = ref('')
const balance = ref<Balance | null>(null)
const payoutAccount = ref<PayoutAccount | null>(null)
const ledger = ref<LedgerEntry[]>([])
const payouts = ref<Payout[]>([])
const commissionBps = ref(0)
const banks = ref<Bank[]>([])
const saving = ref(false)
const lookingUp = ref(false)
const form = reactive({ bank_code: '', bank_name: '', account_number: '', account_name: '' })
const currency = computed(() => detail.value?.settings.currency || 'NGN')
const canManage = computed(() => can('company.settings.manage'))

onMounted(async () => {
  await load()
  await Promise.all([fetchSettlements(), fetchBanks()])
})

async function fetchSettlements() {
  loading.value = true
  error.value = ''
  try {
    const result = await api<{
      balance: Balance
      payout_account: PayoutAccount | null
      ledger: LedgerEntry[]
      payouts: Payout[]
      commission_bps: number
    }>('/companies/me/settlements')
    balance.value = result.balance
    payoutAccount.value = result.payout_account
    ledger.value = result.ledger
    payouts.value = result.payouts
    commissionBps.value = result.commission_bps
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load settlements.')
  } finally {
    loading.value = false
  }
}

async function fetchBanks() {
  try {
    const result = await api<{ banks: Bank[] }>('/companies/me/payout-banks')
    banks.value = result.banks
  } catch {
    banks.value = []
  }
}

function formatMoney(minor: number) {
  return new Intl.NumberFormat('en-NG', { style: 'currency', currency: currency.value, maximumFractionDigits: 2 }).format(minor / 100)
}

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', { day: 'numeric', month: 'short', year: 'numeric' })
}

function pickBank() {
  form.bank_name = banks.value.find((bank) => bank.code === form.bank_code)?.name || ''
  form.account_name = ''
}

async function verifyAccount() {
  error.value = ''
  if (!form.bank_code || !/^\d{10}$/.test(form.account_number)) {
    error.value = 'Choose a bank and enter a 10-digit account number.'
    return
  }
  lookingUp.value = true
  try {
    const result = await api<{ account: { account_name: string } }>('/companies/me/payout-account/lookup', {
      method: 'POST',
      body: { bank_code: form.bank_code, account_number: form.account_number },
    })
    form.account_name = result.account.account_name
    notify('Account verified. Save it to receive payouts.')
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not verify that account.')
  } finally {
    lookingUp.value = false
  }
}

async function saveAccount() {
  if (!form.account_name) {
    error.value = 'Verify the account before saving.'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await api('/companies/me/payout-account', {
      method: 'PUT',
      body: { bank_code: form.bank_code, account_number: form.account_number, account_name: form.account_name },
    })
    notify('Payout account saved.')
    form.account_number = ''
    await fetchSettlements()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not save the payout account.')
  } finally {
    saving.value = false
  }
}

async function downloadReport() {
  try {
    const blob = await api<Blob>('/companies/me/settlements/report', { responseType: 'blob' })
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = 'bol-settlements.csv'
    anchor.click()
    URL.revokeObjectURL(url)
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not download the settlement report.')
  }
}
</script>

<template>
  <div class="dash-page">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <p class="text-[10.5px] font-semibold tracking-[0.2em] text-brand-600 uppercase">Money</p>
        <h1 class="mt-2 text-[clamp(1.45rem,2.5vw,1.8rem)] font-semibold tracking-[-0.04em]">Settlements</h1>
        <p class="mt-1.5 max-w-2xl text-[12.5px] leading-relaxed text-ink-900/50">
          Delivery earnings move from pending to available after the receiver confirms delivery. Payouts run automatically every business day.
        </p>
      </div>
      <button type="button" class="inline-flex items-center gap-1.5 rounded-xl border border-ink-900/12 bg-surface px-3.5 py-2.5 text-[11.5px] font-semibold" @click="downloadReport">
        <Download :size="13" /> Export CSV
      </button>
    </div>

    <p v-if="error" role="alert" class="mt-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" />{{ error }}
    </p>

    <div v-if="loading" class="mt-5 flex items-center justify-center gap-2 rounded-xl border border-ink-900/10 bg-surface p-10 text-[12px] text-ink-900/45">
      <Loader2 :size="15" class="animate-spin" /> Loading settlements…
    </div>

    <template v-else>
      <div class="mt-5 grid gap-2.5 sm:grid-cols-2 lg:grid-cols-4">
        <section v-for="card in [
          { label: 'Available', value: balance?.available_minor || 0, tone: 'text-emerald-700' },
          { label: 'Pending delivery', value: balance?.pending_minor || 0, tone: 'text-amber-700' },
          { label: 'Processing payout', value: balance?.processing_minor || 0, tone: 'text-sky-700' },
          { label: 'Paid to date', value: balance?.paid_minor || 0, tone: 'text-ink-900' },
        ]" :key="card.label" class="rounded-xl border border-ink-900/10 bg-surface p-4">
          <p class="text-[10px] font-semibold tracking-wide text-ink-900/45 uppercase">{{ card.label }}</p>
          <p class="mt-2 text-[20px] font-semibold tracking-tight tabular-nums" :class="card.tone">{{ formatMoney(card.value) }}</p>
        </section>
      </div>

      <section class="mt-4 rounded-xl border border-ink-900/10 bg-surface p-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="inline-flex items-center gap-1.5 text-[13.5px] font-semibold"><Building2 :size="15" /> Payout bank account</h2>
            <p class="mt-1 text-[11px] text-ink-900/45">Payouts go only to a bank account verified by Paystack in your business name.</p>
          </div>
          <span v-if="payoutAccount" class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-[10px] font-semibold text-emerald-700">
            <BadgeCheck :size="12" /> Verified
          </span>
        </div>

        <div v-if="payoutAccount" class="mt-3 rounded-lg bg-canvas px-3 py-2.5 text-[11.5px]">
          <p class="font-semibold">{{ payoutAccount.account_name }}</p>
          <p class="mt-0.5 text-ink-900/50">{{ payoutAccount.bank_name }} · {{ payoutAccount.account_number_masked }}</p>
        </div>

        <form v-if="canManage" class="mt-3 grid gap-2 sm:grid-cols-[minmax(0,1fr)_160px_auto]" @submit.prevent="verifyAccount">
          <select v-model="form.bank_code" required class="rounded-lg border border-ink-900/12 bg-surface px-3 py-2.5 text-[11.5px]" @change="pickBank">
            <option value="">Select bank</option>
            <option v-for="bank in banks" :key="bank.code" :value="bank.code">{{ bank.name }}</option>
          </select>
          <input
            v-model="form.account_number"
            required
            inputmode="numeric"
            maxlength="10"
            pattern="\d{10}"
            placeholder="10-digit account"
            class="rounded-lg border border-ink-900/12 bg-surface px-3 py-2.5 text-[11.5px]"
          />
          <button type="submit" :disabled="lookingUp" class="inline-flex items-center justify-center gap-1.5 rounded-lg bg-slate-900 px-3.5 py-2.5 text-[11.5px] font-semibold text-white disabled:opacity-50">
            <Loader2 v-if="lookingUp" :size="13" class="animate-spin" /> Verify
          </button>
        </form>

        <div v-if="form.account_name" class="mt-2.5 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2.5">
          <p class="text-[11.5px] text-emerald-800">Resolved account: <strong>{{ form.account_name }}</strong></p>
          <button type="button" :disabled="saving" class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-2 text-[11px] font-semibold text-white disabled:opacity-50" @click="saveAccount">
            <Loader2 v-if="saving" :size="12" class="animate-spin" /> Save account
          </button>
        </div>
      </section>

      <section class="mt-4 rounded-xl border border-ink-900/10 bg-surface">
        <div class="flex items-center justify-between gap-3 border-b border-ink-900/8 px-4 py-3">
          <h2 class="inline-flex items-center gap-1.5 text-[13px] font-semibold"><Wallet :size="14" /> Earnings ledger</h2>
          <span class="text-[10px] text-ink-900/45">Commission {{ (commissionBps / 100).toFixed(1) }}%</span>
        </div>
        <div v-if="!ledger.length" class="p-6 text-center text-[11.5px] text-ink-900/45">Earnings appear after a paid delivery is verified.</div>
        <ul v-else class="divide-y divide-ink-900/8">
          <li v-for="entry in ledger" :key="entry.id" class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-[11.5px]">
            <div class="min-w-0">
              <p class="font-semibold">{{ entry.booking_reference }}</p>
              <p class="mt-0.5 text-[10px] text-ink-900/45">{{ formatDate(entry.created_at) }} · gross {{ formatMoney(entry.gross_minor) }} · fee {{ formatMoney(entry.commission_minor) }}</p>
            </div>
            <div class="flex items-center gap-3">
              <span class="rounded-full bg-canvas px-2 py-0.5 text-[9.5px] font-semibold capitalize">{{ entry.status.replaceAll('_', ' ') }}</span>
              <span class="font-semibold tabular-nums">{{ formatMoney(entry.net_minor) }}</span>
            </div>
          </li>
        </ul>
      </section>

      <section class="mt-4 rounded-xl border border-ink-900/10 bg-surface">
        <div class="border-b border-ink-900/8 px-4 py-3">
          <h2 class="text-[13px] font-semibold">Payout history</h2>
        </div>
        <div v-if="!payouts.length" class="p-6 text-center text-[11.5px] text-ink-900/45">No payouts yet.</div>
        <ul v-else class="divide-y divide-ink-900/8">
          <li v-for="payout in payouts" :key="payout.id" class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-[11.5px]">
            <div>
              <p class="font-semibold tabular-nums">{{ formatMoney(payout.amount_minor) }}</p>
              <p class="mt-0.5 text-[10px] text-ink-900/45">{{ payout.bank_name }} · {{ payout.account_number_masked }} · {{ formatDate(payout.business_date) }}</p>
              <p v-if="payout.failure_reason" class="mt-0.5 text-[10px] text-rose-600">{{ payout.failure_reason }}</p>
            </div>
            <span class="rounded-full bg-canvas px-2 py-0.5 text-[9.5px] font-semibold capitalize">{{ payout.status.replaceAll('_', ' ') }}</span>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
