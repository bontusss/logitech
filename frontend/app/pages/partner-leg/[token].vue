<script setup lang="ts">
import { AlertCircle, CheckCircle2, Clock3, Loader2, MapPin, Package, Truck } from 'lucide-vue-next'

definePageMeta({ layout: false })
useSeoMeta({ title: 'Partner leg update', robots: 'noindex, nofollow, noarchive' })

interface PartnerLegPayload {
  reference: string
  delivery_status: string
  state: string
  expires_at: string
  received_at: string | null
  waybill_reference: string
  leg: {
    sequence: number
    from: string
    to: string
    operator: string
    status: string
    is_current: boolean
    started_at: string | null
    completed_at: string | null
    can_receive: boolean
    can_deliver: boolean
  }
}

const route = useRoute()
const { api } = useApi()

const loading = ref(true)
const busy = ref('')
const error = ref('')
const fatal = ref('')
const notice = ref('')
const payload = ref<PartnerLegPayload | null>(null)
const form = reactive({ waybill_reference: '', delivery_code: '', recipient_name: '' })

const token = computed(() => encodeURIComponent(String(route.params.token)))

function statusLabel(value: string) {
  return value.replaceAll('_', ' ')
}

function formatTime(value: string | null) {
  return value ? new Date(value).toLocaleString() : ''
}

async function loadLeg() {
  loading.value = true
  error.value = ''
  try {
    payload.value = await api<PartnerLegPayload>(`/public/partner-leg/${token.value}`)
    if (payload.value.waybill_reference && !form.waybill_reference) form.waybill_reference = payload.value.waybill_reference
  } catch (err) {
    fatal.value = apiErrorMessage(err, 'This link is not valid. Ask the provider for a new link.')
  } finally {
    loading.value = false
  }
}

async function markReceived() {
  busy.value = 'received'
  error.value = ''
  notice.value = ''
  try {
    payload.value = await api<PartnerLegPayload>(`/public/partner-leg/${token.value}/received`, { method: 'POST', body: {} })
    notice.value = 'Saved. The provider has been notified.'
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not save this update.')
  } finally {
    busy.value = ''
  }
}

async function markDelivered() {
  if (!form.waybill_reference.trim()) {
    error.value = 'Enter the waybill or delivery reference number.'
    return
  }
  busy.value = 'delivered'
  error.value = ''
  notice.value = ''
  try {
    const result = await api<{ ok: boolean; link_used?: boolean; handed_over_to?: string }>(`/public/partner-leg/${token.value}/delivered`, {
      method: 'POST',
      body: {
        waybill_reference: form.waybill_reference.trim(),
        delivery_code: form.delivery_code.trim() || undefined,
        recipient_name: form.recipient_name.trim() || undefined,
      },
    })
    notice.value = result.handed_over_to
      ? `Saved. The parcel was handed over to ${result.handed_over_to}. The provider has been notified.`
      : 'Saved. Delivery is complete. The provider has been notified.'
    if (result.link_used) {
      payload.value = null
      fatal.value = notice.value
    } else {
      await loadLeg()
    }
  } catch (err) {
    error.value = apiErrorMessage(err, 'Could not save this update.')
  } finally {
    busy.value = ''
  }
}

onMounted(loadLeg)
</script>

<template>
  <main class="flex min-h-screen items-start justify-center bg-canvas px-4 py-8 sm:py-12">
    <div class="w-full max-w-md">
      <div class="rounded-2xl border border-ink-900/10 bg-white p-5 shadow-sm sm:p-6">
        <div class="flex items-center gap-2 text-brand-700">
          <Truck :size="16" />
          <p class="text-[10px] font-semibold tracking-wide">PARTNER LEG UPDATE</p>
        </div>

        <div v-if="loading" class="mt-6 flex items-center gap-2 text-[12.5px] text-ink-900/50">
          <Loader2 :size="15" class="animate-spin" /> Loading leg…
        </div>

        <div v-else-if="fatal" class="mt-5">
          <div class="flex items-start gap-2 rounded-lg border border-accent-200 bg-accent-50 px-3.5 py-3 text-[12px] text-accent-800">
            <AlertCircle :size="15" class="mt-0.5 shrink-0" />
            <span>{{ fatal }}</span>
          </div>
        </div>

        <template v-else-if="payload">
          <h1 class="mt-3 text-lg leading-tight font-semibold">Leg {{ payload.leg.sequence }}: {{ payload.leg.from }} → {{ payload.leg.to }}</h1>
          <p class="mt-1 text-[11.5px] text-ink-900/50">
            Reference <span class="font-semibold text-ink-900/70">{{ payload.reference }}</span>
            · {{ payload.leg.operator }}
          </p>

          <dl class="mt-4 grid grid-cols-2 gap-2 text-[11px]">
            <div class="rounded-lg border border-ink-900/8 bg-canvas/50 p-2.5">
              <dt class="text-[9.5px] text-ink-900/45">Leg status</dt>
              <dd class="mt-0.5 font-semibold capitalize">{{ statusLabel(payload.leg.status) }}</dd>
            </div>
            <div class="rounded-lg border border-ink-900/8 bg-canvas/50 p-2.5">
              <dt class="text-[9.5px] text-ink-900/45">Shipment status</dt>
              <dd class="mt-0.5 font-semibold capitalize">{{ statusLabel(payload.delivery_status) }}</dd>
            </div>
            <div v-if="payload.received_at" class="col-span-2 rounded-lg border border-ink-900/8 bg-canvas/50 p-2.5">
              <dt class="text-[9.5px] text-ink-900/45">Received by partner</dt>
              <dd class="mt-0.5 font-semibold">{{ formatTime(payload.received_at) }}</dd>
            </div>
          </dl>

          <div v-if="payload.waybill_reference" class="mt-3 flex items-start gap-2 rounded-lg border border-ink-900/8 p-2.5 text-[11px]">
            <MapPin :size="13" class="mt-0.5 shrink-0 text-ink-900/40" />
            <span>Waybill from the provider: <span class="font-semibold">{{ payload.waybill_reference }}</span></span>
          </div>

          <p v-if="error" role="alert" class="mt-3 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[11.5px] text-red-700">
            <AlertCircle :size="14" class="mt-0.5 shrink-0" />{{ error }}
          </p>
          <p v-if="notice" class="mt-3 flex items-start gap-2 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-[11.5px] text-emerald-700">
            <CheckCircle2 :size="14" class="mt-0.5 shrink-0" />{{ notice }}
          </p>

          <div class="mt-4 space-y-4">
            <section v-if="payload.leg.can_receive" class="rounded-xl border border-brand-200 bg-brand-50/50 p-3.5">
              <h2 class="flex items-center gap-1.5 text-[12px] font-semibold"><Package :size="14" /> Parcel received</h2>
              <p class="mt-1 text-[10.5px] text-ink-900/55">Tap this when your team has the parcel and a waybill from the provider.</p>
              <button
                type="button"
                class="mt-2.5 inline-flex min-h-10 w-full items-center justify-center gap-1.5 rounded-xl bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-white hover:bg-accent-400 disabled:opacity-50"
                :disabled="busy === 'received'"
                @click="markReceived"
              >
                <Loader2 v-if="busy === 'received'" :size="14" class="animate-spin" />
                <Package v-else :size="14" />
                Parcel received
              </button>
            </section>

            <section v-if="payload.leg.can_deliver" class="rounded-xl border border-ink-900/10 p-3.5">
              <h2 class="flex items-center gap-1.5 text-[12px] font-semibold"><CheckCircle2 :size="14" /> Parcel delivered</h2>
              <p class="mt-1 text-[10.5px] text-ink-900/55">Enter the waybill for this leg. On the final leg, also enter the receiver's six-digit delivery code.</p>
              <form class="mt-2.5 space-y-2.5" @submit.prevent="markDelivered">
                <label class="block">
                  <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Waybill or delivery reference</span>
                  <input v-model="form.waybill_reference" type="text" maxlength="120" required class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-[12px]" placeholder="e.g. GIG-555">
                </label>
                <label class="block">
                  <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Receiver's delivery code (final leg only)</span>
                  <input v-model="form.delivery_code" type="text" inputmode="numeric" maxlength="12" autocomplete="one-time-code" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-[12px]" placeholder="6 digits">
                </label>
                <label class="block">
                  <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Receiver name (optional)</span>
                  <input v-model="form.recipient_name" type="text" maxlength="120" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-[12px]">
                </label>
                <button
                  type="submit"
                  class="inline-flex min-h-10 w-full items-center justify-center gap-1.5 rounded-xl bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-white hover:bg-accent-400 disabled:opacity-50"
                  :disabled="busy === 'delivered'"
                >
                  <Loader2 v-if="busy === 'delivered'" :size="14" class="animate-spin" />
                  <CheckCircle2 v-else :size="14" />
                  Mark delivered
                </button>
              </form>
            </section>

            <p v-if="!payload.leg.can_receive && !payload.leg.can_deliver" class="flex items-start gap-2 rounded-lg border border-ink-900/8 px-3 py-2.5 text-[11.5px] text-ink-900/55">
              <Clock3 :size="14" class="mt-0.5 shrink-0" />
              This leg is not waiting for a partner update right now. The provider can see the latest status.
            </p>
          </div>

          <p class="mt-4 text-[10px] text-ink-900/40">
            This link is private. Do not share it. It shows only the leg cities and reference. It expires on {{ formatTime(payload.expires_at) }}.
          </p>
        </template>
      </div>
    </div>
  </main>
</template>
