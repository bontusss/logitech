<script setup lang="ts">
import {
  ArrowDownLeft,
  ArrowUpRight,
  Check,
  CheckCircle2,
  CircleAlert,
  Clock3,
  Loader2,
  Search,
  Truck,
  X,
  XCircle,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'auth', layout: 'app' })
useSeoMeta({ title: 'Requests' })

interface RequestItem {
  id: string
  created_at: string
  sender_name: string
  sender_phone: string
  receiver_name: string
  receiver_phone: string
  pickup_address: string
  dropoff_address: string
  item_description: string
  package_category?: string
  weight_kg?: number
  delivery_price_minor: number
  price_is_estimate?: boolean
  is_paid: boolean
  payment_method: 'cash' | 'pos' | 'bank_transfer' | 'paystack' | null
  request_status: 'pending' | 'revised' | 'awaiting_payment' | 'confirmed' | 'accepted' | 'declined' | 'expired' | 'cancelled'
  payment_deadline?: string | null
  provider_response_deadline?: string | null
  declined_reason?: string | null
  saved_route_id?: string | null
}

const declineReasons = [
  'Too far outside our service area',
  'Route not currently served',
  'Package too heavy or too large',
  'Item type not accepted',
  'Pickup or delivery time not available',
  'Price cannot be confirmed for this route',
  'No vehicle or driver available',
  'Other',
]
interface Driver { id: string; full_name: string; phone: string; vehicle_plate: string; status: 'active' | 'suspended' | 'inactive' }

const { api } = useApi()
const { detail, load, can, notify, confirm } = useWorkspace()
const requests = ref<RequestItem[]>([])
const drivers = ref<Driver[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const searchQuery = ref('')
const filter = ref<'pending' | 'paying' | 'confirmed' | 'declined'>('pending')
const acceptOpen = ref(false)
const accepting = ref<RequestItem | null>(null)
const selectedDriver = ref('')
const acceptedPrice = ref('')
const paymentSavingId = ref('')
const paymentDrafts = reactive<Record<string, '' | 'cash' | 'pos' | 'bank_transfer' | 'paystack'>>({})
const saveRouteOnAccept = ref(true)
const savingRouteId = ref('')
const declineOpen = ref(false)
const declining = ref<RequestItem | null>(null)
const declineReason = ref('')
const declineCustomReason = ref('')
const declineSaving = ref(false)
const declineError = ref('')
const currency = computed(() => detail.value?.settings.currency || 'NGN')

onMounted(async () => { await load(); await Promise.all([fetchRequests(), fetchDrivers()]) })

async function fetchRequests() {
  loading.value=true
  try {
    requests.value=(await api<{requests:RequestItem[]}>('/companies/me/requests')).requests
    for (const request of requests.value) {
      if (!(request.id in paymentDrafts)) {
        paymentDrafts[request.id] = request.payment_method ?? ''
      }
    }
  }
  catch(err){ error.value=apiErrorMessage(err,'Could not load booking requests.') }
  finally{loading.value=false}
}

function methodLabel(method: RequestItem['payment_method']) {
  return method ? method.replace('_', ' ') : ''
}

async function recordPayment(request: RequestItem, isPaid: boolean) {
  const method = isPaid ? (paymentDrafts[request.id] ?? '') : ''
  if (isPaid && !method) {
    error.value = 'Choose cash, POS or bank transfer before recording this payment.'
    return
  }
  error.value = ''
  paymentSavingId.value = request.id
  try {
    await api(`/companies/me/deliveries/${request.id}/payment`, {
      method: 'PATCH',
      body: { is_paid: isPaid, payment_method: method },
    })
    await fetchRequests()
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not update this payment.')
  } finally {
    paymentSavingId.value = ''
  }
}
async function fetchDrivers(){
  try{drivers.value=(await api<{drivers:Driver[]}>('/companies/me/drivers')).drivers}catch{drivers.value=[]}
}
const filtered = computed(() => {
  const q=searchQuery.value.trim().toLowerCase()
  const matches = (r: RequestItem) => filter.value === 'pending'
    ? r.request_status === 'pending'
    : filter.value === 'paying'
      ? ['awaiting_payment', 'revised'].includes(r.request_status)
      : filter.value === 'confirmed'
        ? ['confirmed', 'accepted'].includes(r.request_status)
        : ['declined', 'expired', 'cancelled'].includes(r.request_status)
  return requests.value.filter(r => matches(r) && (!q || [r.sender_name,r.sender_phone,r.receiver_name,r.receiver_phone,r.pickup_address,r.dropoff_address,r.package_category,r.item_description].some(v => (v||'').toLowerCase().includes(q))))
})
const counts=computed(()=>({
  pending:requests.value.filter(r=>r.request_status==='pending').length,
  paying:requests.value.filter(r=>['awaiting_payment','revised'].includes(r.request_status)).length,
  confirmed:requests.value.filter(r=>['confirmed','accepted'].includes(r.request_status)).length,
  declined:requests.value.filter(r=>['declined','expired','cancelled'].includes(r.request_status)).length,
}))

function formatMoney(minor:number){return new Intl.NumberFormat('en-NG',{style:'currency',currency:currency.value,maximumFractionDigits:2}).format(minor/100)}
function openAccept(request:RequestItem){
  accepting.value=request
  acceptedPrice.value=(request.delivery_price_minor/100).toFixed(2)
  error.value=''
  acceptOpen.value=true
}
function priceMinor(){return Math.round(Number(acceptedPrice.value)*100)}
async function acceptRequest(){
  if(!accepting.value){return}
  const minor=priceMinor()
  if(!Number.isFinite(minor)||minor<=0){error.value='Enter the final delivery price before accepting.';return}
  saving.value=true
  error.value=''
  try{
    await api(`/companies/me/requests/${accepting.value.id}/accept`,{method:'POST',body:{delivery_price_minor:minor}})
    if (saveRouteOnAccept.value) {
      try {
        await api(`/companies/me/requests/${accepting.value.id}/save-route`, { method: 'POST' })
        notify('Request accepted. Price saved as a confirmed route for this lane.')
      } catch {
        notify('Request accepted. The lane could not be saved as a route yet.')
      }
    } else {
      notify('Request accepted. The customer has been asked to pay.')
    }
    acceptOpen.value=false;await fetchRequests();filter.value='paying'
  }catch(err){error.value=apiErrorMessage(err,'Could not accept this request.')}
  finally{saving.value=false}
}
async function quoteRequest(){
  if(!accepting.value){return}
  const minor=priceMinor()
  if(!Number.isFinite(minor)||minor<=0){error.value='Enter the revised price before sending a quote.';return}
  saving.value=true
  error.value=''
  try{
    await api(`/companies/me/requests/${accepting.value.id}/quote`,{method:'POST',body:{price_minor:minor}})
    acceptOpen.value=false;notify('Revised quote sent to the customer.');await fetchRequests();filter.value='paying'
  }catch(err){error.value=apiErrorMessage(err,'Could not send this quote.')}
  finally{saving.value=false}
}

async function saveRoute(request:RequestItem){
  savingRouteId.value=request.id
  error.value=''
  try{
    await api(`/companies/me/requests/${request.id}/save-route`,{method:'POST'})
    notify('Saved. This lane now has a confirmed price for future bookings.')
    await fetchRequests()
  }catch(err){error.value=apiErrorMessage(err,'Could not save this lane as a route.')}
  finally{savingRouteId.value=''}
}

function openDecline(request:RequestItem){
  declining.value=request
  declineReason.value=''
  declineCustomReason.value=''
  declineError.value=''
  declineOpen.value=true
}

async function submitDecline(){
  if(!declining.value){return}
  const reason = declineReason.value === 'Other'
    ? declineCustomReason.value.trim()
    : declineReason.value
  if(!reason){
    declineError.value = declineReason.value === 'Other'
      ? 'Type the reason for declining this request.'
      : 'Choose a reason for declining this request.'
    return
  }
  declineSaving.value=true
  declineError.value=''
  try{
    await api(`/companies/me/requests/${declining.value.id}/decline`,{
      method:'POST',
      body:{reason},
    })
    declineOpen.value=false
    notify('Request declined.')
    await fetchRequests()
  }catch(err){declineError.value=apiErrorMessage(err,'Could not decline this request.')}
  finally{declineSaving.value=false}
}
function openDelivery(id:string){navigateTo(`/dashboard/deliveries?id=${encodeURIComponent(id)}`)}
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero rounded-xl border p-5 sm:p-6">
      <div class="relative flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-[clamp(1.45rem,2.5vw,1.8rem)] leading-tight font-semibold tracking-[-0.04em]">Requests</h1>
          <p class="mt-1.5 max-w-xl text-[12px] leading-relaxed text-ink-900/65">
            Review bookings submitted through your public booking page.
          </p>
        </div>
        <span class="inline-flex items-center gap-1.5 rounded-full border border-white/70 bg-white/70 px-3 py-1.5 text-[11px] font-semibold text-ink-900/60 dark:border-white/10 dark:bg-white/5">
          <Clock3 :size="13" /> Pending first
        </span>
      </div>
    </header>

    <p v-if="error" role="alert" class="mt-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" />{{ error }}
    </p>

    <div class="mt-4 grid grid-cols-2 gap-2 sm:grid-cols-4 sm:gap-3">
      <button
        v-for="tab in ([
          { key: 'pending', label: 'Pending', icon: Clock3, tone: 'accent' },
          { key: 'paying', label: 'Awaiting pay', icon: Clock3, tone: 'accent' },
          { key: 'confirmed', label: 'Confirmed', icon: CheckCircle2, tone: 'success' },
          { key: 'declined', label: 'Closed', icon: XCircle, tone: 'accent' },
        ] as const)"
        :key="tab.key"
        type="button"
        class="dash-stat rounded-xl border p-3.5 text-left sm:p-4"
        :class="[`dash-stat--${tab.tone}`, filter === tab.key ? 'dash-stat--active' : '']"
        @click="filter = tab.key"
      >
        <span class="flex items-center justify-between gap-2">
          <span class="text-[10px] font-semibold text-ink-900/50">{{ tab.label }}</span>
          <span class="flex size-6 items-center justify-center rounded-lg bg-white/80 text-ink-900/45 dark:bg-white/10">
            <component :is="tab.icon" :size="12" />
          </span>
        </span>
        <span class="mt-2 block text-[22px] leading-none font-semibold tracking-tight">{{ counts[tab.key] }}</span>
      </button>
    </div>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex flex-col gap-3 border-b border-ink-900/8 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 class="text-[13px] font-semibold capitalize">{{ filter }} requests</h2>
          <p class="mt-0.5 text-[10.5px] text-ink-900/40">{{ filtered.length }} shown</p>
        </div>
        <label class="relative block w-full sm:max-w-xs">
          <Search :size="15" class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-900/35" />
          <input
            v-model="searchQuery"
            type="search"
            placeholder="Search name, phone or route"
            class="w-full rounded-lg border border-ink-900/10 py-2.5 pr-3 pl-9 text-[11.5px] outline-none focus:border-brand-500"
          />
        </label>
      </div>
      <div v-if="loading" class="flex items-center justify-center gap-2 p-12 text-[12px] text-ink-900/45">
        <Loader2 :size="15" class="animate-spin" /> Loading requests…
      </div>
      <div v-else-if="!filtered.length" class="p-10 text-center">
        <span class="mx-auto flex size-11 items-center justify-center rounded-xl bg-brand-50 text-brand-700 dark:from-brand-400/15 dark:to-brand-400/10 dark:text-brand-200">
          <Truck :size="19" />
        </span>
        <h3 class="mt-3 text-[13px] font-semibold">No {{ filter }} requests</h3>
        <p class="mt-1 text-[11.5px] text-ink-900/45">
          {{ searchQuery ? 'Try another search.' : 'Requests submitted through your booking page will appear here.' }}
        </p>
      </div>
      <div v-else class="divide-y divide-ink-900/8">
        <article v-for="request in filtered" :key="request.id" class="p-4 transition hover:bg-brand-50/20 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <span class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
                <Truck :size="16" />
              </span>
              <div class="min-w-0">
                <p class="text-[10px] text-ink-900/40">{{ new Date(request.created_at).toLocaleString() }}</p>
                <p class="mt-0.5 truncate text-[12.5px] font-semibold">
                  {{ request.sender_name }} <span class="text-ink-900/30">→</span> {{ request.receiver_name }}
                </p>
              </div>
            </div>
                          <span class="rounded-full px-2.5 py-1 text-[9px] font-semibold capitalize"
              :class="request.request_status === 'pending'
                ? 'bg-accent-50 text-accent-700 dark:bg-accent-400/10 dark:text-accent-200'
                : ['confirmed', 'accepted'].includes(request.request_status)
                  ? 'bg-success-50 text-success-700 dark:bg-success-500/10 dark:text-success-200'
                  : ['awaiting_payment', 'revised'].includes(request.request_status)
                    ? 'bg-amber-50 text-amber-700 dark:bg-amber-400/10 dark:text-amber-200'
                    : 'bg-slate-100 text-slate-600 dark:bg-white/10 dark:text-slate-300'"
            >
              {{ request.request_status.replaceAll('_', ' ') }}
            </span>
          </div>
          <div class="mt-4 grid gap-3 text-[11px] sm:grid-cols-2">
            <div class="flex gap-2 rounded-xl bg-brand-50/50 p-2.5 dark:bg-brand-400/5">
              <ArrowUpRight :size="14" class="mt-0.5 shrink-0 text-brand-700 dark:text-brand-200" />
              <div class="min-w-0">
                <p class="font-medium">{{ request.sender_name }}, {{ request.sender_phone }}</p>
                <p class="mt-0.5 break-words text-ink-900/45">{{ request.pickup_address }}</p>
              </div>
            </div>
            <div class="flex gap-2 rounded-xl bg-red-50/50 p-2.5 dark:bg-red-400/5">
              <ArrowDownLeft :size="14" class="mt-0.5 shrink-0 text-red-600" />
              <div class="min-w-0">
                <p class="font-medium">{{ request.receiver_name }}, {{ request.receiver_phone }}</p>
                <p class="mt-0.5 break-words text-ink-900/45">{{ request.dropoff_address }}</p>
              </div>
            </div>
          </div>
          <p v-if="request.request_status === 'declined' && request.declined_reason" class="mt-3 text-[11px] text-ink-900/60">
            <span class="font-medium text-ink-900/45">Decline reason:</span> {{ request.declined_reason }}
          </p>
          <div class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-ink-900/8 pt-3">
            <div>
              <p class="text-[10.5px] text-ink-900/55">
                {{ request.package_category || request.item_description }}
                <template v-if="request.weight_kg">, {{ request.weight_kg }} kg</template>
              </p>
              <p class="mt-1 text-[13px] font-semibold">
                {{ request.delivery_price_minor ? formatMoney(request.delivery_price_minor) : 'Price to confirm' }}
              </p>
              <div v-if="request.request_status !== 'declined'" class="mt-1.5 flex flex-wrap items-center gap-1.5">
                <span
                  class="rounded-full px-2 py-0.5 text-[9px] font-semibold capitalize"
                  :class="request.is_paid
                    ? 'bg-success-50 text-success-700 dark:bg-success-500/10 dark:text-success-200'
                    : 'bg-accent-50 text-accent-700 dark:bg-accent-400/10 dark:text-accent-200'"
                >
                  {{ request.is_paid ? `Paid with ${methodLabel(request.payment_method)}` : 'Payment pending' }}
                </span>
                <template v-if="request.request_status === 'accepted' && can('shipments.update')">
                  <select
                    v-model="paymentDrafts[request.id]"
                    class="rounded-md border border-ink-900/10 bg-white px-1.5 py-1 text-[10px] dark:bg-white/5"
                    aria-label="Payment method"
                  >
                    <option value="" disabled>Method</option>
                    <option value="cash">Cash</option>
                    <option value="pos">POS</option>
                    <option value="bank_transfer">Bank transfer</option>
                  </select>
                  <button
                    v-if="!request.is_paid"
                    type="button"
                    class="inline-flex items-center gap-1 rounded-md border border-success-200 bg-success-50 px-2 py-1 text-[10px] font-semibold text-success-700 disabled:opacity-50"
                    :disabled="paymentSavingId === request.id"
                    @click="recordPayment(request, true)"
                  >
                    <Loader2 v-if="paymentSavingId === request.id" :size="10" class="animate-spin" />
                    <Check v-else :size="10" />
                    Record payment
                  </button>
                  <template v-else>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded-md border border-brand-200 px-2 py-1 text-[10px] font-semibold text-brand-700 disabled:opacity-50"
                      :disabled="paymentSavingId === request.id"
                      @click="recordPayment(request, true)"
                    >
                      <Loader2 v-if="paymentSavingId === request.id" :size="10" class="animate-spin" />
                      <Check v-else :size="10" />
                      Update method
                    </button>
                    <button
                      type="button"
                      class="rounded-md border border-ink-900/10 px-2 py-1 text-[10px] font-semibold text-ink-900/55 disabled:opacity-50"
                      :disabled="paymentSavingId === request.id"
                      @click="recordPayment(request, false)"
                    >
                      Mark unpaid
                    </button>
                  </template>
                </template>
              </div>
            </div>
            <div v-if="request.request_status === 'pending'" class="flex gap-2">
              <button
                type="button"
                class="rounded-lg border border-red-200 px-3 py-2 text-[10.5px] font-semibold text-red-700 transition hover:bg-red-50"
                @click="openDecline(request)"
              >
                Decline
              </button>
              <button
                v-if="can('bookings.manage')"
                type="button"
                class="inline-flex items-center gap-1 rounded-full bg-accent-500 px-3 py-2 text-[10.5px] font-semibold text-ink-950 transition hover:bg-accent-400"
                @click="openAccept(request)"
              >
                <Check :size="12" /> Accept
              </button>
            </div>
            <div v-else-if="['awaiting_payment', 'revised'].includes(request.request_status)" class="flex flex-wrap gap-2">
              <span class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-[10.5px] font-semibold text-amber-700">
                Waiting for customer payment
              </span>
              <button
                v-if="!request.saved_route_id"
                type="button"
                class="inline-flex items-center gap-1 rounded-lg border border-accent-200 bg-accent-50 px-3 py-2 text-[10.5px] font-semibold text-accent-700 transition hover:bg-accent-100 disabled:opacity-50"
                :disabled="savingRouteId === request.id"
                @click="saveRoute(request)"
              >
                <Loader2 v-if="savingRouteId === request.id" :size="11" class="animate-spin" />
                Save route
              </button>
            </div>
            <div v-else-if="['confirmed', 'accepted'].includes(request.request_status)" class="flex gap-2">
              <button
                v-if="!request.saved_route_id"
                type="button"
                class="inline-flex items-center gap-1 rounded-lg border border-accent-200 bg-accent-50 px-3 py-2 text-[10.5px] font-semibold text-accent-700 transition hover:bg-accent-100 disabled:opacity-50"
                :disabled="savingRouteId === request.id"
                @click="saveRoute(request)"
              >
                <Loader2 v-if="savingRouteId === request.id" :size="11" class="animate-spin" />
                Save route
              </button>
              <button
                type="button"
                class="rounded-lg border border-brand-200 bg-brand-50/60 px-3 py-2 text-[10.5px] font-semibold text-brand-700 transition hover:bg-brand-50"
                @click="openDelivery(request.id)"
              >
                View delivery
              </button>
            </div>
          </div>
        </article>
      </div>
    </section>

    <div
      v-if="acceptOpen"
      class="fixed inset-0 z-[80] flex items-center justify-center bg-ink-950/55 px-3 backdrop-blur-md"
      role="dialog"
      aria-modal="true"
      @click.self="acceptOpen = false"
    >
      <form class="dash-modal w-full max-w-md overflow-hidden rounded-xl border shadow-2xl" @submit.prevent="acceptRequest">
        <div class="flex items-start justify-between gap-3 border-b border-ink-900/8 bg-white p-5 dark:bg-white/5">
          <div class="flex items-start gap-3">
            <span class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
              <CheckCircle2 :size="18" />
            </span>
            <div>
              <p class="text-[9.5px] font-semibold text-brand-700 dark:text-brand-200">ACCEPT REQUEST</p>
              <h2 class="mt-1 text-[15px] font-semibold">Confirm the final price</h2>
              <p class="mt-1 text-[11px] text-ink-900/50">The customer is emailed and asked to pay before pickup is scheduled.</p>
            </div>
          </div>
          <button type="button" class="rounded-lg p-1.5 text-ink-900/45 hover:bg-ink-900/5" aria-label="Close" @click="acceptOpen = false">
            <X :size="18" />
          </button>
        </div>
        <div class="space-y-4 p-5">
          <label class="block">
            <span class="mb-1.5 flex items-center justify-between gap-2 text-[11px] font-medium">
              Final delivery price
              <span v-if="accepting?.price_is_estimate" class="rounded-full bg-accent-50 px-2 py-0.5 text-[9px] font-semibold text-accent-700">
                Booking estimate: {{ formatMoney(accepting.delivery_price_minor) }}
              </span>
            </span>
            <span class="relative block">
              <span class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[11px] text-ink-900/45">{{ currency }}</span>
              <input
                v-model="acceptedPrice"
                type="number"
                min="0"
                step="0.01"
                inputmode="decimal"
                required
                class="w-full rounded-lg border border-slate-300 py-2.5 pr-3 pl-12 text-[12px]"
              />
            </span>
            <span class="mt-1.5 block text-[10px] leading-relaxed text-ink-900/45">
              This price is saved as the final confirmed amount when you accept. The customer sees it on their booking and receipt.
            </span>
          </label>
          <label class="flex cursor-pointer items-start gap-2 rounded-lg border border-accent-200 bg-accent-50/60 px-3 py-2.5 dark:bg-accent-400/5">
            <input v-model="saveRouteOnAccept" type="checkbox" class="mt-0.5 size-3.5 accent-current" />
            <span class="text-[10.5px] leading-relaxed text-ink-900/60">
              <span class="font-semibold text-ink-900/80">Save this lane as a route</span>
              The same trip is priced the same way next time, so no quote request is needed.
            </span>
          </label>
          <p class="rounded-lg bg-canvas px-3 py-2.5 text-[10.5px] leading-relaxed text-ink-900/50">
            Once paid, the booking appears under deliveries where you can assign a rider and update its status.
          </p>
        </div>
        <div class="flex justify-end gap-2 border-t border-ink-900/8 bg-white px-5 py-4 dark:bg-white/5">
          <button type="button" class="rounded-lg border px-3 py-2 text-[11px] font-semibold" @click="acceptOpen = false">Cancel</button>
          <button
            type="button"
            :disabled="saving"
            class="rounded-lg border border-brand-200 bg-brand-50 px-4 py-2 text-[11px] font-semibold text-brand-700 transition hover:bg-brand-100 disabled:opacity-50"
            @click="quoteRequest"
          >
            Send revised quote
          </button>
          <button
            type="submit"
            :disabled="saving"
            class="rounded-full bg-accent-500 px-4 py-2 text-[11px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
          >
            {{ saving ? 'Accepting…' : 'Accept & request payment' }}
          </button>
        </div>
      </form>
    </div>

    <div
      v-if="declineOpen"
      class="fixed inset-0 z-[80] flex items-center justify-center bg-ink-950/55 px-3 backdrop-blur-md"
      role="dialog"
      aria-modal="true"
      aria-labelledby="decline-request-heading"
      @click.self="declineOpen = false"
    >
      <form class="dash-modal w-full max-w-md overflow-hidden rounded-xl border shadow-2xl" @submit.prevent="submitDecline">
        <div class="flex items-start justify-between gap-3 border-b border-ink-900/8 bg-white p-5 dark:bg-white/5">
          <div>
            <h2 id="decline-request-heading" class="text-[15px] font-semibold">Decline request</h2>
            <p class="mt-1 text-[11px] text-ink-900/50">
              Tell {{ declining?.sender_name }} why you cannot take this shipment.
            </p>
          </div>
          <button type="button" class="rounded-lg p-1.5 text-ink-900/45 hover:bg-ink-900/5" aria-label="Close" @click="declineOpen = false">
            <X :size="18" />
          </button>
        </div>
        <div class="space-y-4 p-5">
          <label class="block">
            <span class="mb-1.5 block text-[11px] font-medium">Reason</span>
            <select
              v-model="declineReason"
              required
              class="min-h-11 w-full rounded-lg border border-slate-300 bg-surface px-3 py-2.5 text-[12px]"
            >
              <option value="" disabled>Choose a reason</option>
              <option v-for="reason in declineReasons" :key="reason" :value="reason">{{ reason }}</option>
            </select>
          </label>
          <label v-if="declineReason === 'Other'" class="block">
            <span class="mb-1.5 block text-[11px] font-medium">Type the reason</span>
            <textarea
              v-model="declineCustomReason"
              rows="3"
              maxlength="500"
              required
              placeholder="Explain why you cannot accept this request"
              class="w-full rounded-lg border border-slate-300 bg-surface px-3 py-2.5 text-[12px]"
            />
          </label>
          <p v-if="declineError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[11px] text-red-700">
            {{ declineError }}
          </p>
        </div>
        <div class="flex justify-end gap-2 border-t border-ink-900/8 bg-white px-5 py-4 dark:bg-white/5">
          <button type="button" class="min-h-11 rounded-lg border px-3 py-2 text-[11px] font-semibold" @click="declineOpen = false">Cancel</button>
          <button
            type="submit"
            :disabled="declineSaving"
            class="inline-flex min-h-11 items-center gap-1.5 rounded-lg bg-red-600 px-4 py-2 text-[11px] font-semibold text-white transition hover:bg-red-500 disabled:opacity-50"
          >
            <Loader2 v-if="declineSaving" :size="12" class="animate-spin" />
            {{ declineSaving ? 'Declining…' : 'Decline request' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
