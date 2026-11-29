<script setup lang="ts">
import {
  ArrowUpRight,
  BadgeCheck,
  CircleAlert,
  CreditCard,
  Loader2,
  ReceiptText,
  RefreshCw,
  Sparkles,
  XCircle,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Plan & billing · BOL' })

interface Plan {
  code: string
  name: string
  description: string
  price_amount: string
  currency: string
  billing_interval: string
  features: string[] | null
  entitlements: Record<string, unknown>
  is_free: boolean
  audience: string
}

interface Subscription {
  id: string
  status: string
  provider: string
  currency: string
  amount: string
  current_period_end?: string | null
  next_billed_at?: string | null
  cancel_at_period_end: boolean
  grace_until?: string | null
  plan?: Plan | null
  pending_plan?: Plan | null
}

interface Invoice {
  id: string
  amount: string
  amount_paid: string
  currency: string
  status: string
  paid_at?: string | null
  created_at: string
}

interface Summary {
  plan: Plan | null
  subscription: Subscription | null
  pending_plan?: Plan | null
  entitlements: Record<string, unknown>
  invoices: Invoice[] | null
  plans: Plan[] | null
  bachs_enabled: boolean
  grace_days: number
}

const { api } = useApi()
const { user, loaded, fetchMe } = useAuth()
const { notify } = useWorkspace()

const summary = ref<Summary | null>(null)
const loading = ref(true)
const error = ref('')
const working = ref('')
const showCancel = ref(false)

const isCustomer = computed(() => user.value?.account_type === 'customer')
const billingBase = computed(() => (isCustomer.value ? '/customer/billing' : '/companies/me/billing'))
const plans = computed(() => summary.value?.plans ?? [])
const currentCode = computed(() => summary.value?.plan?.code ?? '')
const hasPaidSubscription = computed(() => {
  const status = summary.value?.subscription?.status
  return !!summary.value?.subscription?.provider && status !== 'canceled' && status !== 'expired'
})

const statusLabel = computed(() => {
  const sub = summary.value?.subscription
  if (!sub) return 'Free plan'
  switch (sub.status) {
    case 'active': return 'Active'
    case 'trialing': return 'Trial'
    case 'past_due': return 'Payment failed'
    case 'unpaid': return 'Unpaid'
    case 'canceled': return sub.current_period_end ? 'Cancels soon' : 'Canceled'
    case 'expired': return 'Expired'
    default: return sub.status
  }
})

const statusTone = computed(() => {
  switch (summary.value?.subscription?.status) {
    case 'active':
    case 'trialing':
      return 'bg-success-50 text-success-700 border-success-200 dark:bg-success-500/10 dark:text-success-200 dark:border-success-500/30'
    case 'past_due':
    case 'unpaid':
      return 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/10 dark:text-red-200 dark:border-red-500/30'
    case 'canceled':
    case 'expired':
      return 'bg-accent-50 text-accent-700 border-accent-200 dark:bg-accent-400/10 dark:text-accent-200 dark:border-accent-400/30'
    default:
      return 'bg-slate-50 text-slate-700 border-slate-200 dark:bg-white/5 dark:text-slate-200 dark:border-white/10'
  }
})

const renewalDate = computed(() => formatDate(summary.value?.subscription?.next_billed_at || summary.value?.subscription?.current_period_end))

function formatDate(value?: string | null) {
  if (!value) return ''
  return new Date(value).toLocaleDateString('en-NG', { day: 'numeric', month: 'short', year: 'numeric' })
}

function formatMoney(amount: string, currency: string) {
  const value = Number(amount)
  if (!Number.isFinite(value)) return `${currency} ${amount}`
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency: currency || 'NGN',
    maximumFractionDigits: value % 1 === 0 ? 0 : 2,
  }).format(value)
}

function planPrice(plan: Plan) {
  if (plan.is_free) return 'Free'
  return `${formatMoney(plan.price_amount, plan.currency)}/${plan.billing_interval === 'year' ? 'yr' : 'mo'}`
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    summary.value = await api<Summary>(billingBase.value)
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load your billing details.')
  } finally {
    loading.value = false
  }
}

async function choosePlan(plan: Plan) {
  if (plan.code === currentCode.value && !summary.value?.pending_plan) return
  working.value = plan.code
  error.value = ''
  try {
    if (hasPaidSubscription.value && !plan.is_free) {
      const result = await api<{ checkout_url?: string; scheduled?: boolean }>(`${billingBase.value}/change-plan`, {
        method: 'POST',
        body: { plan_code: plan.code, proration: 'invoice_now' },
      })
      if (result.checkout_url) {
        window.location.href = result.checkout_url
        return
      }
      notify('Your plan change is scheduled.')
      await load()
      return
    }
    const result = await api<{ checkout_url?: string; free?: boolean; scheduled?: boolean; message?: string }>(`${billingBase.value}/checkout`, {
      method: 'POST',
      body: { plan_code: plan.code },
    })
    if (result.checkout_url) {
      window.location.href = result.checkout_url
      return
    }
    notify(result.message || (result.free ? 'You are on the Free plan.' : 'Plan update scheduled.'))
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not start the plan change.')
  } finally {
    working.value = ''
  }
}

async function cancelSubscription() {
  working.value = 'cancel'
  error.value = ''
  try {
    await api(`${billingBase.value}/cancel`, { method: 'POST', body: { at_period_end: true } })
    showCancel.value = false
    notify('Your plan will end at the close of this billing period.')
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not cancel the subscription.')
  } finally {
    working.value = ''
  }
}

async function resumeSubscription() {
  working.value = 'resume'
  error.value = ''
  try {
    await api(`${billingBase.value}/resume`, { method: 'POST' })
    notify('Your subscription is active again.')
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not resume the subscription.')
  } finally {
    working.value = ''
  }
}

async function openPortal() {
  working.value = 'portal'
  error.value = ''
  try {
    const result = await api<{ url: string }>(`${billingBase.value}/portal`, { method: 'POST' })
    window.location.href = result.url
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not open the payment portal.')
  } finally {
    working.value = ''
  }
}

onMounted(async () => {
  if (!loaded.value || !user.value) await fetchMe()
  await load()
})
</script>

<template>
  <div class="mx-auto max-w-6xl space-y-8 pb-16">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="text-xs font-semibold uppercase tracking-[0.2em] text-brand-600 dark:text-brand-300">Plan & billing</p>
        <h1 class="mt-2 text-2xl font-bold text-slate-900 dark:text-white">Manage your BOL subscription</h1>
        <p class="mt-1 max-w-2xl text-sm text-slate-600 dark:text-slate-300">
          Change plans, review payments and keep your payment method up to date. Access changes take effect as soon as Bachs confirms the payment.
        </p>
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-60 dark:border-white/10 dark:bg-white/5 dark:text-slate-200 dark:hover:bg-white/10"
        :disabled="loading"
        @click="load"
      >
        <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': loading }" />
        Refresh
      </button>
    </div>

    <div v-if="error" class="flex items-start gap-3 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
      <CircleAlert class="mt-0.5 h-4 w-4 shrink-0" />
      <p>{{ error }}</p>
    </div>

    <div v-if="loading" class="flex items-center justify-center rounded-2xl border border-slate-200 bg-white p-16 dark:border-white/10 dark:bg-white/[0.03]">
      <Loader2 class="h-6 w-6 animate-spin text-brand-600" />
    </div>

    <template v-else-if="summary">
      <section class="grid gap-5 lg:grid-cols-[1.4fr_1fr]">
        <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm dark:border-white/10 dark:bg-white/[0.03]">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p class="text-xs font-semibold uppercase tracking-[0.16em] text-slate-500 dark:text-slate-400">Current plan</p>
              <h2 class="mt-1 text-2xl font-bold text-slate-900 dark:text-white">{{ summary.plan?.name || 'Free' }}</h2>
              <p class="mt-1 text-sm text-slate-600 dark:text-slate-300">
                {{ summary.plan?.is_free ? 'No charge' : `${formatMoney(summary.plan?.price_amount || '0', summary.plan?.currency || 'NGN')} / ${summary.plan?.billing_interval || 'month'}` }}
              </p>
            </div>
            <span class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold" :class="statusTone">
              <BadgeCheck v-if="summary.subscription?.status === 'active'" class="h-3.5 w-3.5" />
              {{ statusLabel }}
            </span>
          </div>

          <dl class="mt-6 grid gap-4 text-sm sm:grid-cols-2">
            <div v-if="renewalDate">
              <dt class="text-slate-500 dark:text-slate-400">Next billing date</dt>
              <dd class="mt-1 font-medium text-slate-900 dark:text-white">{{ renewalDate }}</dd>
            </div>
            <div v-if="summary.subscription?.grace_until">
              <dt class="text-slate-500 dark:text-slate-400">Grace period ends</dt>
              <dd class="mt-1 font-medium text-red-600 dark:text-red-300">{{ formatDate(summary.subscription.grace_until) }}</dd>
            </div>
          </dl>

          <div v-if="summary.subscription?.status === 'past_due' || summary.subscription?.status === 'unpaid'" class="mt-4 flex items-start gap-3 rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
            <CreditCard class="mt-0.5 h-4 w-4 shrink-0" />
            <p>We could not renew your last payment. Update your card before {{ formatDate(summary.subscription.grace_until) || `${summary.grace_days} days` }} to keep premium features.</p>
          </div>

          <div v-if="summary.subscription?.cancel_at_period_end" class="mt-4 flex items-start gap-3 rounded-xl border border-accent-200 bg-accent-50 p-3 text-sm text-accent-800 dark:border-accent-400/30 dark:bg-accent-400/10 dark:text-accent-100">
            <CircleAlert class="mt-0.5 h-4 w-4 shrink-0" />
            <p>Your plan ends on {{ renewalDate || 'the end of this period' }}. You can resume it before then.</p>
          </div>

          <div v-if="summary.pending_plan" class="mt-4 rounded-xl border border-brand-200 bg-brand-50 p-3 text-sm text-brand-800 dark:border-brand-400/30 dark:bg-brand-400/10 dark:text-brand-100">
            Your plan will change to <strong>{{ summary.pending_plan.name }}</strong> at the end of this billing period.
          </div>

          <div class="mt-6 flex flex-wrap gap-2">
            <button
              v-if="summary.subscription && summary.subscription.provider"
              type="button"
              class="inline-flex items-center gap-2 rounded-lg bg-brand-600 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-700 disabled:opacity-60"
              :disabled="working === 'portal'"
              @click="openPortal"
            >
              <CreditCard class="h-4 w-4" />
              {{ working === 'portal' ? 'Opening…' : 'Payment methods & invoices' }}
            </button>
            <button
              v-if="summary.subscription?.cancel_at_period_end"
              type="button"
              class="inline-flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60 dark:border-white/10 dark:bg-white/5 dark:text-slate-200"
              :disabled="working === 'resume'"
              @click="resumeSubscription"
            >
              <RefreshCw class="h-4 w-4" /> Resume plan
            </button>
            <button
              v-else-if="hasPaidSubscription"
              type="button"
              class="inline-flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60 dark:border-white/10 dark:bg-white/5 dark:text-slate-200"
              @click="showCancel = true"
            >
              <XCircle class="h-4 w-4" /> Cancel plan
            </button>
          </div>
        </div>

        <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm dark:border-white/10 dark:bg-white/[0.03]">
          <p class="text-xs font-semibold uppercase tracking-[0.16em] text-slate-500 dark:text-slate-400">Included in your plan</p>
          <ul class="mt-4 space-y-2 text-sm text-slate-700 dark:text-slate-200">
            <li v-for="feature in (summary.plan?.features || []).slice(0, 8)" :key="feature" class="flex items-start gap-2">
              <Sparkles class="mt-0.5 h-4 w-4 shrink-0 text-brand-500" />
              <span>{{ feature }}</span>
            </li>
            <li v-if="!(summary.plan?.features || []).length" class="text-slate-500 dark:text-slate-400">
              The Free plan includes the essentials you need to get started.
            </li>
          </ul>
        </div>
      </section>

      <section>
        <h2 class="text-lg font-bold text-slate-900 dark:text-white">Plans</h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-300">Choose the plan that fits how you use BOL. You can change it whenever you need.</p>
        <div class="mt-4 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <div
            v-for="plan in plans"
            :key="plan.code"
            class="flex flex-col rounded-2xl border p-5"
            :class="plan.code === currentCode ? 'border-brand-400 bg-brand-50/60 dark:border-brand-400/50 dark:bg-brand-400/10' : 'border-slate-200 bg-white dark:border-white/10 dark:bg-white/[0.03]'"
          >
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-base font-bold text-slate-900 dark:text-white">{{ plan.name }}</h3>
              <span v-if="plan.code === currentCode" class="rounded-full bg-brand-600 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide text-white">Current</span>
            </div>
            <p class="mt-1 text-xl font-bold text-slate-900 dark:text-white">{{ planPrice(plan) }}</p>
            <p class="mt-2 min-h-10 text-xs text-slate-600 dark:text-slate-300">{{ plan.description }}</p>
            <ul class="mt-4 flex-1 space-y-1.5 text-xs text-slate-700 dark:text-slate-200">
              <li v-for="feature in (plan.features || []).slice(0, 6)" :key="feature" class="flex items-start gap-1.5">
                <BadgeCheck class="mt-0.5 h-3.5 w-3.5 shrink-0 text-success-600" />
                <span>{{ feature }}</span>
              </li>
            </ul>
            <button
              type="button"
              class="mt-4 inline-flex items-center justify-center gap-2 rounded-lg px-3 py-2 text-sm font-semibold disabled:opacity-50"
              :class="plan.code === currentCode ? 'border border-slate-200 bg-white text-slate-500 dark:border-white/10 dark:bg-white/5 dark:text-slate-400' : 'bg-brand-600 text-white hover:bg-brand-700'"
              :disabled="working === plan.code || (plan.code === currentCode && !summary.pending_plan)"
              @click="choosePlan(plan)"
            >
              <Loader2 v-if="working === plan.code" class="h-4 w-4 animate-spin" />
              <span>{{ plan.code === currentCode ? 'Current plan' : plan.is_free ? 'Switch to Free' : 'Choose plan' }}</span>
              <ArrowUpRight v-if="plan.code !== currentCode" class="h-4 w-4" />
            </button>
          </div>
        </div>
        <p v-if="!summary.bachs_enabled && !isCustomer" class="mt-3 text-xs text-slate-500 dark:text-slate-400">
          Online card payments are being enabled. You can still start on the Free plan.
        </p>
      </section>

      <section class="rounded-2xl border border-slate-200 bg-white shadow-sm dark:border-white/10 dark:bg-white/[0.03]">
        <div class="flex items-center gap-2 border-b border-slate-200 px-5 py-4 dark:border-white/10">
          <ReceiptText class="h-4 w-4 text-brand-600" />
          <h2 class="text-base font-bold text-slate-900 dark:text-white">Payment history</h2>
        </div>
        <div v-if="(summary.invoices || []).length" class="overflow-x-auto">
          <table class="min-w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase tracking-wide text-slate-500 dark:bg-white/5 dark:text-slate-400">
              <tr>
                <th class="px-5 py-3 font-semibold">Date</th>
                <th class="px-5 py-3 font-semibold">Amount</th>
                <th class="px-5 py-3 font-semibold">Paid</th>
                <th class="px-5 py-3 font-semibold">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-white/5">
              <tr v-for="invoice in summary.invoices" :key="invoice.id">
                <td class="px-5 py-3 text-slate-700 dark:text-slate-200">{{ formatDate(invoice.paid_at || invoice.created_at) }}</td>
                <td class="px-5 py-3 font-medium text-slate-900 dark:text-white">{{ formatMoney(invoice.amount, invoice.currency) }}</td>
                <td class="px-5 py-3 text-slate-700 dark:text-slate-200">{{ formatMoney(invoice.amount_paid, invoice.currency) }}</td>
                <td class="px-5 py-3">
                  <span class="rounded-full px-2 py-0.5 text-xs font-semibold" :class="invoice.status === 'paid' ? 'bg-success-50 text-success-700 dark:bg-success-500/15 dark:text-success-200' : 'bg-accent-50 text-accent-700 dark:bg-accent-400/15 dark:text-accent-200'">
                    {{ invoice.status }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="px-5 py-10 text-center text-sm text-slate-500 dark:text-slate-400">No payments yet.</p>
      </section>
    </template>

    <div v-if="showCancel" class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4" @click.self="showCancel = false">
      <div class="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl dark:bg-slate-900">
        <h2 class="text-lg font-bold text-slate-900 dark:text-white">Cancel your plan?</h2>
        <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
          You keep your current features until {{ renewalDate || 'the end of this billing period' }}, then move to the Free plan. You can resume before then.
        </p>
        <div class="mt-5 flex justify-end gap-2">
          <button type="button" class="rounded-lg border border-slate-200 px-4 py-2 text-sm font-semibold text-slate-700 dark:border-white/10 dark:text-slate-200" @click="showCancel = false">Keep plan</button>
          <button type="button" class="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white hover:bg-red-700 disabled:opacity-60" :disabled="working === 'cancel'" @click="cancelSubscription">
            {{ working === 'cancel' ? 'Cancelling…' : 'Cancel plan' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
