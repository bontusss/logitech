<script setup lang="ts">
import { AlertTriangle, Clock3, MapPin, PackageCheck, Truck } from 'lucide-vue-next'
import type { ShipmentEvent, ShipmentLeg, ShipmentTimeline } from '~/types/customer'

const props = defineProps<{
  shipment: ShipmentTimeline
  /** Compact spacing for the public tracking page. */
  compact?: boolean
}>()

const sourceLabels: Record<string, string> = {
  provider: 'Reported by provider',
  partner: 'Reported by partner',
  system: 'System',
  customer: 'Customer',
}

function statusLabel(status: string) {
  return status.replaceAll('_', ' ').replace(/\b\w/g, (letter) => letter.toUpperCase())
}

function sourceLabel(source: string | undefined | null) {
  return sourceLabels[source ?? ''] ?? 'System'
}

function formatDateTime(value: string | null | undefined) {
  if (!value) return ''
  return new Date(value).toLocaleString('en-NG', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function eventKey(event: ShipmentEvent, index: number) {
  return `${event.created_at}-${event.status}-${index}`
}

function legKey(leg: ShipmentLeg) {
  return `${leg.sequence}-${leg.from}-${leg.to}`
}

const timeAgo = computed(() => {
  if (!props.shipment.last_update_at) return ''
  const diffMs = Date.now() - new Date(props.shipment.last_update_at).getTime()
  if (!Number.isFinite(diffMs) || diffMs < 0) return ''
  const hours = Math.floor(diffMs / 3_600_000)
  if (hours < 1) return 'less than 1h ago'
  return `${hours}h ago`
})
</script>

<template>
  <section class="space-y-4">
    <div v-if="shipment.stale" role="status" class="flex items-start gap-2 rounded-xl border border-amber-200 bg-amber-50 p-3 text-[11.5px] text-amber-800">
      <AlertTriangle :size="15" class="mt-0.5 shrink-0" />
      <p>
        No recent update. Last update {{ timeAgo }}, later than expected.
        Contact the provider if this continues.
      </p>
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div class="rounded-xl border border-ink-900/8 bg-canvas/50 p-3">
        <div class="flex items-center gap-1.5 text-[9.5px] font-semibold text-ink-900/40">
          <Truck :size="11" /> Current custodian
        </div>
        <p class="mt-1.5 text-[11.5px] font-medium">{{ shipment.current_custodian }}</p>
      </div>
      <div class="rounded-xl border border-ink-900/8 bg-canvas/50 p-3">
        <div class="flex items-center gap-1.5 text-[9.5px] font-semibold text-ink-900/40">
          <Clock3 :size="11" /> Latest update
        </div>
        <p class="mt-1.5 text-[11.5px] font-medium">
          {{ formatDateTime(shipment.last_update_at) }}
          <span class="text-ink-900/45">· {{ sourceLabel(shipment.last_update_source) }}</span>
        </p>
        <p v-if="shipment.estimated_delivery" class="mt-1 text-[10.5px] text-ink-900/45">
          Expected by {{ formatDateTime(shipment.estimated_delivery) }}
        </p>
      </div>
    </div>

    <div v-if="shipment.final_delivery_mode === 'pickup_point' && shipment.pickup_point" class="rounded-xl border border-ink-900/8 bg-canvas/50 p-3">
      <div class="flex items-center gap-1.5 text-[9.5px] font-semibold text-ink-900/40">
        <MapPin :size="11" /> Pickup point
      </div>
      <p class="mt-1.5 text-[11.5px] font-medium">{{ shipment.pickup_point.address }}</p>
      <p v-if="shipment.pickup_point.hours" class="mt-1 text-[10.5px] text-ink-900/45">{{ shipment.pickup_point.hours }}</p>
      <p v-if="shipment.current_status === 'ready_for_collection'" class="mt-1 text-[10.5px] text-brand-700">
        Show your collection code at the pickup point to collect the package.
      </p>
    </div>

    <div v-if="shipment.is_multi_leg && shipment.legs.length">
      <h2 class="flex items-center gap-2 text-[12.5px] font-semibold">
        <PackageCheck :size="15" /> Carriers on this route
      </h2>
      <ol class="mt-3 space-y-2.5">
        <li
          v-for="leg in shipment.legs"
          :key="legKey(leg)"
          class="rounded-xl border p-3"
          :class="leg.is_current ? 'border-brand-200 bg-brand-50/40' : 'border-ink-900/8'"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-[11.5px] font-semibold">
              {{ leg.from }} → {{ leg.to }}
            </p>
            <span class="rounded-full border border-ink-900/10 bg-canvas px-1.5 py-0.5 text-[9px] font-semibold text-ink-900/55">
              {{ leg.operator }}
            </span>
          </div>
          <p class="mt-1 text-[10.5px] text-ink-900/50">
            {{ statusLabel(leg.status) }}
            <template v-if="leg.tracking_mode === 'reference_only'"> · Carrier reference</template>
            <span v-if="leg.is_current" class="font-semibold text-brand-700"> · Current leg</span>
          </p>
          <p v-if="leg.stale" class="mt-1 text-[10.5px] font-semibold text-amber-700">
            No recent update. Last update was later than expected.
          </p>
          <p v-if="leg.waybill_reference" class="mt-1 text-[10.5px] text-ink-900/55">
            Waybill {{ leg.waybill_reference }}
            <a
              v-if="leg.tracking_url"
              :href="leg.tracking_url"
              target="_blank"
              rel="noopener noreferrer"
              class="ml-1 font-semibold text-brand-700 underline decoration-accent-500 decoration-2 underline-offset-2"
            >Track with {{ leg.operator }}</a>
          </p>
          <p v-else-if="leg.tracking_url" class="mt-1 text-[10.5px]">
            <a
              :href="leg.tracking_url"
              target="_blank"
              rel="noopener noreferrer"
              class="font-semibold text-brand-700 underline decoration-accent-500 decoration-2 underline-offset-2"
            >Track with {{ leg.operator }}</a>
          </p>
        </li>
      </ol>
    </div>

    <div>
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-[12.5px] font-semibold">Shipment timeline</h2>
        <span class="text-[10px] text-ink-900/40">{{ shipment.events.length }} update{{ shipment.events.length === 1 ? '' : 's' }}</span>
      </div>
      <ol v-if="shipment.events.length" class="mt-3 space-y-4">
        <li v-for="(event, index) in shipment.events.slice().reverse()" :key="eventKey(event, index)" class="relative flex gap-3">
          <span
            class="relative mt-1 flex size-5 shrink-0 items-center justify-center rounded-full border"
            :class="index === 0 ? 'border-brand-300 bg-brand-50 text-brand-700' : 'border-ink-900/10 bg-canvas text-ink-900/35'"
          >
            <span class="size-1.5 rounded-full bg-current" />
          </span>
          <div class="min-w-0 border-b border-ink-900/8 pb-3 last:border-0 last:pb-0">
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-[11.5px] font-semibold">{{ statusLabel(event.status) }}</p>
              <span v-if="index === 0" class="rounded-full bg-brand-50 px-1.5 py-0.5 text-[8.5px] font-semibold text-brand-700">Latest</span>
            </div>
            <p class="mt-0.5 text-[10px] text-ink-900/45">
              <template v-if="event.custodian">{{ event.custodian }} · </template>{{ sourceLabel(event.source) }}
            </p>
            <p v-if="event.note" class="mt-1 text-[11px] leading-relaxed text-ink-900/55">{{ event.note }}</p>
            <p v-if="event.waybill_reference" class="mt-1 text-[10px] text-ink-900/55">
              Waybill {{ event.waybill_reference }}
              <a
                v-if="event.tracking_url"
                :href="event.tracking_url"
                target="_blank"
                rel="noopener noreferrer"
                class="ml-1 font-semibold text-brand-700 underline decoration-accent-500 decoration-2 underline-offset-2"
              >Carrier tracking</a>
            </p>
            <p v-if="event.proof_attached" class="mt-1 text-[10px] text-ink-900/45">Proof attached</p>
            <p class="mt-1 text-[9.5px] text-ink-900/35">{{ formatDateTime(event.created_at) }}</p>
          </div>
        </li>
      </ol>
      <p v-else class="mt-3 rounded-lg bg-canvas px-3 py-5 text-center text-[11.5px] text-ink-900/45">
        No timeline updates yet. Check back once the provider starts the pickup.
      </p>
    </div>
  </section>
</template>
