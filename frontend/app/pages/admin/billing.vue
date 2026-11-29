<script setup lang="ts">
import { CircleAlert, Loader2, Plus, RefreshCw, Save, Sparkles } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Billing · Platform administration', robots: 'noindex' })

interface Plan {
  id: string
  code: string
  audience: string
  name: string
  description: string
  price_amount: string
  currency: string
  billing_interval: string
  interval_count: number
  trial_days: number
  features: string[] | null
  entitlements: Record<string, unknown> | null
  bachs_product_id: string | null
  is_free: boolean
  is_active: boolean
  sort_order: number
}

interface SubscriptionRow {
  id: string
  company_id: string | null
  user_id: string | null
  status: string
  provider: string
  plan_code: string
  plan_name: string
  currency: string
  amount: string
  next_billed_at: string | null
  account_name: string
  account_email: string
}

interface PaymentRow {
  id: string
  status: string
  currency: string
  amount: string
  amount_paid: string
  created_at: string
  account_name: string
  account_email: string
  plan_name: string
}

interface DiscountRow {
  id: string
  code: string
  description: string
  percent_off: string | null
  amount_off: string | null
  currency: string
  audience: string | null
  redemption_count: number
  max_redemptions: number | null
  is_active: boolean
}

const { api } = useApi()
const { notify } = useWorkspace()

const loading = ref(true)
const error = ref('')
const working = ref('')
const plans = ref<Plan[]>([])
const subscriptions = ref<SubscriptionRow[]>([])
const payments = ref<PaymentRow[]>([])
const discounts = ref<DiscountRow[]>([])
const planStatus = ref('')
const showPlanForm = ref(false)

const planForm = reactive({
  code: '', audience: 'provider', name: '', description: '', price_amount: '0.00',
  currency: 'NGN', billing_interval: 'month', interval_count: 1, trial_days: 0,
  features: '', entitlements: '{}', is_active: true, sort_order: 0,
})

const assignForm = reactive({ owner_type: 'company', owner_id: '', plan_code: '' })
const discountForm = reactive({
  code: '', description: '', percent_off: '', amount_off: '', currency: 'NGN',
  audience: '', max_redemptions: '', expires_at: '',
})

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', { day: 'numeric', month: 'short', year: 'numeric' })
}

function formatMoney(amount: string, currency: string) {
  const value = Number(amount)
  if (!Number.isFinite(value)) return `${currency} ${amount}`
  return new Intl.NumberFormat('en-NG', { style: 'currency', currency: currency || 'NGN', maximumFractionDigits: 2 }).format(value)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [planData, subData, payData, discountData] = await Promise.all([
      api<{ plans: Plan[] }>('/admin/billing/plans').catch(() => ({ plans: [] })),
      api<{ subscriptions: SubscriptionRow[] }>('/admin/billing/subscriptions'),
      api<{ payments: PaymentRow[] }>('/admin/billing/payments'),
      api<{ discounts: DiscountRow[] }>('/admin/billing/discounts'),
    ])
    plans.value = planData.plans || []
    subscriptions.value = subData.subscriptions || []
    payments.value = payData.payments || []
    discounts.value = discountData.discounts || []
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not load billing administration.')
  } finally {
    loading.value = false
  }
}

function editPlan(plan?: Plan) {
  planStatus.value = 'New plan'
  Object.assign(planForm, plan ? {
    code: plan.code, audience: plan.audience, name: plan.name, description: plan.description,
    price_amount: plan.price_amount, currency: plan.currency,
    billing_interval: plan.billing_interval, interval_count: plan.interval_count,
    trial_days: plan.trial_days, features: (plan.features || []).join('\n'),
    entitlements: JSON.stringify(plan.entitlements || {}, null, 2),
    is_active: plan.is_active, sort_order: plan.sort_order,
  } : {
    code: '', audience: 'provider', name: '', description: '', price_amount: '0.00',
    currency: 'NGN', billing_interval: 'month', interval_count: 1, trial_days: 0,
    features: '', entitlements: '{}', is_active: true, sort_order: plans.value.length,
  })
  showPlanForm.value = true
}

async function savePlan() {
  working.value = 'plan'
  error.value = ''
  try {
    let entitlements: Record<string, unknown> = {}
    try {
      entitlements = JSON.parse(planForm.entitlements || '{}')
    } catch {
      error.value = 'Entitlements must be valid JSON.'
      return
    }
    await api('/admin/billing/plans', {
      method: 'POST',
      body: {
        ...planForm,
        code: planForm.code.trim().toLowerCase(),
        features: planForm.features.split('\n').map((line) => line.trim()).filter(Boolean),
        entitlements,
      },
    })
    showPlanForm.value = false
    notify('Plan saved.')
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not save the plan.')
  } finally {
    working.value = ''
  }
}

async function syncPlan(plan: Plan) {
  working.value = `sync-${plan.code}`
  error.value = ''
  try {
    await api(`/admin/billing/plans/${plan.code}/sync`, { method: 'POST' })
    notify(`${plan.name} synced to Bachs.`)
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not create the Bachs product.')
  } finally {
    working.value = ''
  }
}

async function assignPlan() {
  working.value = 'assign'
  error.value = ''
  try {
    await api('/admin/billing/subscriptions/assign', { method: 'POST', body: assignForm })
    notify('Plan assigned.')
    assignForm.owner_id = ''
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not assign the plan.')
  } finally {
    working.value = ''
  }
}

async function createDiscount() {
  working.value = 'discount'
  error.value = ''
  try {
    await api('/admin/billing/discounts', {
      method: 'POST',
      body: {
        code: discountForm.code,
        description: discountForm.description,
        percent_off: discountForm.percent_off || null,
        amount_off: discountForm.amount_off || null,
        currency: discountForm.currency,
        audience: discountForm.audience || null,
        max_redemptions: discountForm.max_redemptions ? Number(discountForm.max_redemptions) : null,
        expires_at: discountForm.expires_at ? new Date(discountForm.expires_at).toISOString() : null,
        is_active: true,
      },
    })
    notify('Discount saved.')
    discountForm.code = ''
    discountForm.description = ''
    discountForm.percent_off = ''
    discountForm.amount_off = ''
    await load()
  } catch (cause) {
    error.value = apiErrorMessage(cause, 'Could not save the discount.')
  } finally {
    working.value = ''
  }
}

onMounted(load)
</script>

<template>
  <div class="mx-auto max-w-[1180px] space-y-6 px-4 py-8 sm:px-6">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-accent-600">Revenue</p>
        <h1 class="mt-1 text-2xl font-bold">Plans & subscriptions</h1>
        <p class="mt-1 text-sm text-ink-900/55">Manage the catalog, plan assignments, payments and discounts.</p>
      </div>
      <button type="button" class="inline-flex items-center gap-2 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-xs font-semibold disabled:opacity-60" :disabled="loading" @click="load">
        <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': loading }" /> Refresh
      </button>
    </div>

    <div v-if="error" class="flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700">
      <CircleAlert class="mt-0.5 h-4 w-4 shrink-0" /> {{ error }}
    </div>

    <div v-if="loading" class="flex justify-center rounded-2xl border border-ink-900/10 bg-surface p-16">
      <Loader2 class="h-6 w-6 animate-spin text-accent-500" />
    </div>

    <template v-else>
      <section class="rounded-2xl border border-ink-900/10 bg-surface">
        <div class="flex items-center justify-between gap-3 border-b border-ink-900/10 px-5 py-4">
          <h2 class="text-sm font-bold">Plan catalog</h2>
          <button type="button" class="inline-flex items-center gap-1.5 rounded-lg bg-accent-500 px-3 py-1.5 text-xs font-semibold text-white" @click="editPlan()">
            <Plus class="h-3.5 w-3.5" /> New plan
          </button>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full text-left text-xs">
            <thead class="bg-canvas text-[10px] uppercase tracking-wide text-ink-900/45">
              <tr>
                <th class="px-4 py-2.5 font-semibold">Plan</th>
                <th class="px-4 py-2.5 font-semibold">Audience</th>
                <th class="px-4 py-2.5 font-semibold">Price</th>
                <th class="px-4 py-2.5 font-semibold">Bachs product</th>
                <th class="px-4 py-2.5 font-semibold">Status</th>
                <th class="px-4 py-2.5" />
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-900/5">
              <tr v-for="plan in plans" :key="plan.id">
                <td class="px-4 py-3">
                  <p class="font-semibold">{{ plan.name }}</p>
                  <p class="text-ink-900/45">{{ plan.code }}</p>
                </td>
                <td class="px-4 py-3 capitalize">{{ plan.audience }}</td>
                <td class="px-4 py-3">{{ plan.is_free ? 'Free' : formatMoney(plan.price_amount, plan.currency) }}</td>
                <td class="px-4 py-3 font-mono text-[10px]">{{ plan.bachs_product_id || '—' }}</td>
                <td class="px-4 py-3">{{ plan.is_active ? 'Active' : 'Hidden' }}</td>
                <td class="px-4 py-3">
                  <div class="flex justify-end gap-1.5">
                    <button type="button" class="rounded-md border border-ink-900/10 px-2 py-1 font-semibold" @click="editPlan(plan)">Edit</button>
                    <button v-if="!plan.is_free" type="button" class="inline-flex items-center gap-1 rounded-md border border-ink-900/10 px-2 py-1 font-semibold disabled:opacity-50" :disabled="working === `sync-${plan.code}`" @click="syncPlan(plan)">
                      <Sparkles class="h-3 w-3" /> Sync
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="rounded-2xl border border-ink-900/10 bg-surface">
        <div class="border-b border-ink-900/10 px-5 py-4">
          <h2 class="text-sm font-bold">Assign a plan</h2>
          <p class="mt-0.5 text-xs text-ink-900/45">Manual assignment activates the plan immediately and bypasses payment.</p>
        </div>
        <form class="grid gap-3 px-5 py-4 sm:grid-cols-[140px_1fr_1fr_auto]" @submit.prevent="assignPlan">
          <select v-model="assignForm.owner_type" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs">
            <option value="company">Company</option>
            <option value="customer">Customer</option>
          </select>
          <input v-model="assignForm.owner_id" required placeholder="Account UUID" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 font-mono text-xs" />
          <select v-model="assignForm.plan_code" required class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs">
            <option value="" disabled>Choose plan</option>
            <option v-for="plan in plans.filter((item) => item.audience === assignForm.owner_type)" :key="plan.code" :value="plan.code">{{ plan.name }}</option>
          </select>
          <button type="submit" class="rounded-lg bg-accent-500 px-4 py-2 text-xs font-semibold text-white disabled:opacity-60" :disabled="working === 'assign'">Assign</button>
        </form>
      </section>

      <section class="rounded-2xl border border-ink-900/10 bg-surface">
        <div class="border-b border-ink-900/10 px-5 py-4"><h2 class="text-sm font-bold">Subscriptions</h2></div>
        <div class="overflow-x-auto">
          <table class="min-w-full text-left text-xs">
            <thead class="bg-canvas text-[10px] uppercase tracking-wide text-ink-900/45">
              <tr>
                <th class="px-4 py-2.5 font-semibold">Account</th>
                <th class="px-4 py-2.5 font-semibold">Plan</th>
                <th class="px-4 py-2.5 font-semibold">Status</th>
                <th class="px-4 py-2.5 font-semibold">Next billing</th>
                <th class="px-4 py-2.5 font-semibold">Amount</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-900/5">
              <tr v-for="sub in subscriptions" :key="sub.id">
                <td class="px-4 py-3">
                  <p class="font-semibold">{{ sub.account_name || '—' }}</p>
                  <p class="text-ink-900/45">{{ sub.account_email }}</p>
                </td>
                <td class="px-4 py-3">{{ sub.plan_name }}</td>
                <td class="px-4 py-3 capitalize">{{ sub.status.replace('_', ' ') }}</td>
                <td class="px-4 py-3">{{ formatDate(sub.next_billed_at) }}</td>
                <td class="px-4 py-3">{{ formatMoney(sub.amount, sub.currency) }}</td>
              </tr>
              <tr v-if="!subscriptions.length"><td colspan="5" class="px-4 py-8 text-center text-ink-900/45">No subscriptions yet.</td></tr>
            </tbody>
          </table>
        </div>
      </section>

      <div class="grid gap-5 lg:grid-cols-2">
        <section class="rounded-2xl border border-ink-900/10 bg-surface">
          <div class="border-b border-ink-900/10 px-5 py-4"><h2 class="text-sm font-bold">Recent payments</h2></div>
          <div class="divide-y divide-ink-900/5">
            <div v-for="payment in payments.slice(0, 12)" :key="payment.id" class="flex items-center justify-between gap-3 px-5 py-3 text-xs">
              <div>
                <p class="font-semibold">{{ payment.account_name || '—' }}</p>
                <p class="text-ink-900/45">{{ payment.plan_name || 'Plan' }} · {{ formatDate(payment.created_at) }}</p>
              </div>
              <div class="text-right">
                <p class="font-semibold">{{ formatMoney(payment.amount_paid, payment.currency) }}</p>
                <p class="capitalize text-ink-900/45">{{ payment.status }}</p>
              </div>
            </div>
            <p v-if="!payments.length" class="px-5 py-8 text-center text-xs text-ink-900/45">No payments recorded.</p>
          </div>
        </section>

        <section class="rounded-2xl border border-ink-900/10 bg-surface">
          <div class="border-b border-ink-900/10 px-5 py-4"><h2 class="text-sm font-bold">Discounts</h2></div>
          <form class="grid gap-2 px-5 py-4 sm:grid-cols-2" @submit.prevent="createDiscount">
            <input v-model="discountForm.code" required placeholder="CODE" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs uppercase" />
            <input v-model="discountForm.description" placeholder="Description" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs" />
            <input v-model="discountForm.percent_off" placeholder="Percent off (e.g. 10)" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs" />
            <input v-model="discountForm.amount_off" placeholder="Amount off (optional)" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs" />
            <select v-model="discountForm.audience" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs">
              <option value="">All audiences</option>
              <option value="provider">Provider</option>
              <option value="customer">Customer</option>
            </select>
            <input v-model="discountForm.max_redemptions" type="number" min="1" placeholder="Max redemptions" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs" />
            <input v-model="discountForm.expires_at" type="date" class="rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 text-xs" />
            <button type="submit" class="inline-flex items-center justify-center gap-1.5 rounded-lg bg-accent-500 px-3 py-2 text-xs font-semibold text-white disabled:opacity-60" :disabled="working === 'discount'">
              <Save class="h-3.5 w-3.5" /> Save discount
            </button>
          </form>
          <div class="divide-y divide-ink-900/5 border-t border-ink-900/10">
            <div v-for="discount in discounts" :key="discount.id" class="flex items-center justify-between gap-3 px-5 py-3 text-xs">
              <div>
                <p class="font-mono font-semibold">{{ discount.code }}</p>
                <p class="text-ink-900/45">{{ discount.description || '—' }} · used {{ discount.redemption_count }}{{ discount.max_redemptions ? ` / ${discount.max_redemptions}` : '' }}</p>
              </div>
              <p class="font-semibold">{{ discount.percent_off ? `${discount.percent_off}%` : discount.amount_off ? formatMoney(discount.amount_off, discount.currency) : '—' }}</p>
            </div>
          </div>
        </section>
      </div>
    </template>

    <div v-if="showPlanForm" class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-ink-900/50 p-4">
      <form class="my-8 w-full max-w-2xl rounded-2xl bg-surface p-5" @submit.prevent="savePlan">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-bold">{{ planStatus }}</h2>
          <button type="button" class="text-ink-900/50" @click="showPlanForm = false">Close</button>
        </div>
        <div class="mt-4 grid gap-3 sm:grid-cols-2">
          <label class="text-xs font-medium">Code<input v-model="planForm.code" required class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 font-mono" /></label>
          <label class="text-xs font-medium">Name<input v-model="planForm.name" required class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2" /></label>
          <label class="text-xs font-medium">Audience
            <select v-model="planForm.audience" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2">
              <option value="provider">Provider</option>
              <option value="customer">Customer</option>
            </select>
          </label>
          <label class="text-xs font-medium">Price (decimal)<input v-model="planForm.price_amount" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2" /></label>
          <label class="text-xs font-medium">Currency<input v-model="planForm.currency" maxlength="3" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 uppercase" /></label>
          <label class="text-xs font-medium">Interval
            <select v-model="planForm.billing_interval" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2">
              <option value="month">Monthly</option>
              <option value="year">Yearly</option>
            </select>
          </label>
          <label class="text-xs font-medium">Trial days<input v-model.number="planForm.trial_days" type="number" min="0" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2" /></label>
          <label class="text-xs font-medium">Sort order<input v-model.number="planForm.sort_order" type="number" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2" /></label>
          <label class="text-xs font-medium sm:col-span-2">Description<input v-model="planForm.description" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2" /></label>
          <label class="text-xs font-medium sm:col-span-2">Features (one per line)<textarea v-model="planForm.features" rows="5" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2" /></label>
          <label class="text-xs font-medium sm:col-span-2">Entitlements (JSON)<textarea v-model="planForm.entitlements" rows="7" class="mt-1 w-full rounded-lg border border-ink-900/10 bg-canvas px-3 py-2 font-mono text-[11px]" /></label>
          <label class="flex items-center gap-2 text-xs font-medium sm:col-span-2"><input v-model="planForm.is_active" type="checkbox" /> Visible to customers</label>
        </div>
        <div class="mt-5 flex justify-end gap-2">
          <button type="button" class="rounded-lg border border-ink-900/10 px-4 py-2 text-sm font-semibold" @click="showPlanForm = false">Cancel</button>
          <button type="submit" class="rounded-lg bg-accent-500 px-4 py-2 text-sm font-semibold text-white disabled:opacity-60" :disabled="working === 'plan'">Save plan</button>
        </div>
      </form>
    </div>
  </div>
</template>
