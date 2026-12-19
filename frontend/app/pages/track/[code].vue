<script setup lang="ts">
import { AlertCircle, CheckCircle2, Clock3, Loader2, MapPin, Package } from 'lucide-vue-next'
import type { ShipmentTimeline } from '~/types/customer'

definePageMeta({ layout: false })
useSeoMeta({ title: 'Track your delivery', robots: 'noindex, nofollow, noarchive' })

interface TrackingResult {
  tracking_code: string
  status: string
  request_status: 'pending' | 'accepted' | 'declined'
  pickup_address: string
  dropoff_address: string
  updated_at: string
  timeline: Array<{ status: string; note: string | null; created_at: string }>
  shipment?: ShipmentTimeline
}

const route = useRoute()
const { api } = useApi()
const loading = ref(true)
const error = ref('')
const tracking = ref<TrackingResult | null>(null)

onMounted(async () => {
  try {
    tracking.value = await api<TrackingResult>(`/public/tracking/${encodeURIComponent(String(route.params.code))}`)
  } catch (err) {
    error.value = apiErrorMessage(err, 'This tracking code was not found.')
  } finally {
    loading.value = false
  }
})

function statusLabel(status: string) {
  return status.replaceAll('_', ' ')
}

const headline = computed(() => {
  const current = tracking.value
  if (!current) return ''
  if (current.request_status === 'pending') return 'Awaiting provider confirmation'
  if (current.request_status === 'declined') return 'Request declined'
  return statusLabel(current.status)
})

const tone = computed(() => {
  const current = tracking.value
  if (!current) return 'emerald'
  if (current.request_status === 'pending') return 'amber'
  if (current.request_status === 'declined' || current.status === 'cancelled') return 'rose'
  return 'emerald'
})
</script>

<template>
  <main class="min-h-dvh bg-canvas px-4 py-8 text-ink-900">
    <section class="mx-auto w-full max-w-xl rounded-[18px] border border-ink-900/10 bg-white p-5 shadow-sm sm:p-7">
      <AppLogo :size="34" />
      <div v-if="loading" class="mt-8 flex items-center gap-2 text-[12.5px] text-ink-900/50">
        <Loader2 :size="16" class="animate-spin" />Loading tracking details…
      </div>
      <div v-else-if="error" role="alert" class="mt-8 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 p-4 text-[12.5px] text-red-700">
        <AlertCircle :size="16" class="mt-0.5 shrink-0" />{{ error }}
      </div>
      <template v-else-if="tracking">
        <h1 class="mt-7 text-[23px] font-semibold tracking-[-0.035em]">Track delivery</h1>
        <p class="mt-1 font-mono text-[13px] font-semibold text-ink-900/55">{{ tracking.tracking_code }}</p>

        <div
          class="mt-5 flex items-center gap-2 rounded-xl border px-3.5 py-3"
          :class="tone === 'amber'
            ? 'border-accent-200 bg-accent-50 text-accent-800'
            : tone === 'rose'
              ? 'border-red-200 bg-red-50 text-red-800'
              : 'border-success-200 bg-success-50 text-success-700'"
        >
          <Clock3 v-if="tone === 'amber'" :size="16" />
          <AlertCircle v-else-if="tone === 'rose'" :size="16" />
          <CheckCircle2 v-else :size="16" />
          <div>
            <p class="text-[9.5px] opacity-70">Current status</p>
            <p class="mt-0.5 text-[12.5px] font-semibold capitalize">{{ headline }}</p>
          </div>
        </div>

        <div class="mt-4 grid gap-3 sm:grid-cols-2">
          <div class="rounded-xl border border-ink-900/10 p-3">
            <MapPin :size="14" class="text-brand-600" />
            <p class="mt-2 text-[9.5px] text-ink-900/40">Pickup</p>
            <p class="mt-1 text-[11.5px] font-medium">{{ tracking.pickup_address }}</p>
          </div>
          <div class="rounded-xl border border-ink-900/10 p-3">
            <Package :size="14" class="text-red-600" />
            <p class="mt-2 text-[9.5px] text-ink-900/40">Destination</p>
            <p class="mt-1 text-[11.5px] font-medium">{{ tracking.dropoff_address }}</p>
          </div>
        </div>

        <section class="mt-5 border-t border-ink-900/8 pt-5">
          <ShipmentTimeline v-if="tracking.shipment" :shipment="tracking.shipment" compact />
          <template v-else>
            <h2 class="flex items-center gap-2 text-[12.5px] font-semibold"><Clock3 :size="15" />Journey</h2>
            <div v-if="tracking.timeline.length" class="mt-4 space-y-3">
              <div v-for="event in tracking.timeline" :key="event.created_at" class="flex gap-3">
                <span class="mt-1 size-2 shrink-0 rounded-full bg-brand-500 ring-4 ring-brand-50" />
                <div>
                  <p class="text-[11.5px] font-semibold capitalize">{{ statusLabel(event.status) }}</p>
                  <p class="mt-0.5 text-[10.5px] text-ink-900/45">
                    {{ event.note || 'Status updated' }}, {{ new Date(event.created_at).toLocaleString() }}
                  </p>
                </div>
              </div>
            </div>
            <p v-else class="mt-3 text-[11.5px] text-ink-900/45">
              {{ tracking.request_status === 'pending'
                ? 'The provider is reviewing the booking request.'
                : 'No journey updates yet.' }}
            </p>
          </template>
        </section>
      </template>

      <NuxtLink to="/" class="mt-6 inline-flex min-h-11 items-center text-[12.5px] font-semibold text-brand-700 underline decoration-accent-500 decoration-2 underline-offset-4 hover:text-brand-600">
        Go to BOL
      </NuxtLink>
    </section>
  </main>
</template>
