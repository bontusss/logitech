<script setup lang="ts">
import { Check, Lock, Rocket, Sparkles } from 'lucide-vue-next'

type Audience = 'shipper' | 'provider'

interface RoadmapItem {
  title: string
  detail?: string
}

interface RoadmapGroup {
  title: string
  badge: string
  paid: boolean
  items: RoadmapItem[]
}

const props = withDefaults(defineProps<{ audience?: Audience }>(), { audience: 'shipper' })

const shipper: RoadmapGroup[] = [
  {
    title: 'Available on every plan',
    badge: 'All plans',
    paid: false,
    items: [
      { title: 'Book again / duplicate shipment', detail: 'Repeat a past booking in a couple of taps.' },
      { title: 'Delivery calendar', detail: 'See every pickup and drop-off in one calendar.' },
      { title: 'Self-service reschedule or cancel', detail: 'Clear cut-off rules, no support ticket needed.' },
      { title: 'Receiver tracking page actions', detail: 'OTP/PIN confirmation and delivery instructions.' },
      { title: 'Provider chat per shipment', detail: 'Threaded messaging tied to each booking.' },
      { title: 'Post-delivery ratings and reviews', detail: 'Prompted from delivered shipments.' },
      { title: 'Saved searches', detail: 'Reuse frequent route and filter combinations.' },
      { title: 'Draft bookings', detail: 'Start a booking and finish it later.' },
    ],
  },
  {
    title: 'Paid plans',
    badge: 'Upgrade',
    paid: true,
    items: [
      { title: 'Automatic recurring shipments', detail: 'Schedule repeat pickups on a cadence.' },
      { title: 'Price watch and auto-rebook', detail: 'Rebook when your preferred price is available.' },
      { title: 'Guaranteed windows and priority pickup', detail: 'Reserved delivery windows and pickup slots once provider capacity data is available.' },
      { title: 'Extended proof of delivery', detail: 'More evidence, signatures and delivery notes.' },
      { title: 'Team accounts', detail: 'Invite colleagues and share shipments.' },
      { title: 'Bulk booking', detail: 'Create and upload many shipments at once.' },
      { title: 'Budget and spend alerts', detail: 'Set limits and get notified before you overspend.' },
      { title: 'Branded tracking pages', detail: 'Your logo and colours on customer tracking.' },
      { title: 'API keys, webhooks and store integration', detail: 'Connect your store and automate bookings.' },
      { title: 'Monthly invoicing and credit terms', detail: 'Saved cards, credit terms and wallet auto top-ups.' },
    ],
  },
]

const provider: RoadmapGroup[] = [
  {
    title: 'Planned for every provider',
    badge: 'Free',
    paid: false,
    items: [
      { title: 'Bulk dispatch actions', detail: 'Assign or update several deliveries at once.' },
      { title: 'Saved views and CSV exports', detail: 'Save filters and export operational data.' },
      { title: 'Zone and route import/export', detail: 'Move pricing zones and routes in bulk.' },
      { title: 'Driver availability', detail: 'Mark drivers on shift or off duty.' },
      { title: 'Custom domain for the booking page', detail: 'Serve your booking page on your own domain instead of a BOL subdomain.' },
      { title: 'Automated review requests', detail: 'Prompt customers for a rating after a delivery is completed.' },
    ],
  },
  {
    title: 'Planned paid tools',
    badge: 'Upgrade',
    paid: true,
    items: [
      { title: 'Analytics', detail: 'Demand, performance and revenue trends. The workspace section is marked Soon.' },
      { title: 'Finance and reconciliation', detail: 'Collections, payouts and driver cash in one view. The workspace section is marked Soon.' },
      { title: 'Promoted marketplace placement', detail: 'Stand out in relevant customer searches.' },
      { title: 'Dynamic price rules', detail: 'Peak-day, remote-area, fuel and overweight surcharges.' },
      { title: 'Branded tracking and notifications', detail: 'Your identity across every customer update.' },
      { title: 'Quote follow-up automation', detail: 'Chase quotes before they go cold.' },
      { title: 'Booking approval steps', detail: 'Add an internal approval before a request is accepted.' },
      { title: 'API keys, webhooks and store integration', detail: 'Automate bookings from your own systems.' },
      { title: 'Capacity forecasting', detail: 'Plan drivers and vehicles from demand signals.' },
      { title: 'Insurance add-on', detail: 'Offer cover at the point of booking with a licensed partner.' },
    ],
  },
]

const groups = computed(() => (props.audience === 'provider' ? provider : shipper))
const subtitle = computed(() =>
  props.audience === 'provider'
    ? 'Tools we are building to help you run and grow your delivery operation.'
    : 'Features we are building to make sending, tracking and managing shipments easier.',
)
</script>

<template>
  <section
    class="overflow-hidden rounded-2xl border border-ink-900/10 bg-surface"
    :aria-label="`Coming soon features for ${audience === 'provider' ? 'providers' : 'shippers'}`"
  >
    <div class="flex flex-wrap items-start justify-between gap-3 border-b border-ink-900/8 px-4 py-4 sm:px-5">
      <div class="flex items-start gap-3">
        <span class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-brand-700 dark:bg-brand-400/10 dark:text-brand-200">
          <Rocket :size="17" />
        </span>
        <div>
          <p class="text-[9.5px] font-semibold tracking-[0.16em] text-brand-600 uppercase">Roadmap</p>
          <h2 class="mt-1 text-[14px] font-semibold">Coming soon</h2>
          <p class="mt-1 max-w-xl text-[11px] leading-relaxed text-ink-900/45">{{ subtitle }}</p>
        </div>
      </div>
      <span class="inline-flex items-center gap-1 rounded-full border border-accent-200/70 bg-accent-50 px-2.5 py-1 text-[10px] font-semibold text-accent-700 dark:border-accent-400/20 dark:bg-accent-400/10 dark:text-accent-300">
        <Sparkles :size="11" /> In development
      </span>
    </div>

    <div class="grid gap-3 p-4 sm:grid-cols-2 sm:p-5">
      <div
        v-for="group in groups"
        :key="group.title"
        class="rounded-xl border border-dashed p-4"
        :class="group.paid
          ? 'border-accent-300/60 bg-accent-50/40 dark:border-accent-400/20 dark:bg-accent-400/5'
          : 'border-ink-900/12 bg-canvas/40'"
      >
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-[11.5px] font-semibold">{{ group.title }}</h3>
          <span
            class="inline-flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-[9px] font-semibold"
            :class="group.paid
              ? 'bg-accent-100 text-accent-700 dark:bg-accent-400/15 dark:text-accent-200'
              : 'bg-success-100 text-success-700 dark:bg-success-500/15 dark:text-success-200'"
          >
            <Lock v-if="group.paid" :size="9" />
            <Check v-else :size="9" />
            {{ group.badge }}
          </span>
        </div>

        <ul class="mt-3 space-y-2.5">
          <li v-for="item in group.items" :key="item.title" class="flex gap-2">
            <span class="mt-[5px] size-1.5 shrink-0 rounded-full bg-brand-400" />
            <div class="min-w-0">
              <p class="text-[11px] leading-snug font-medium">{{ item.title }}</p>
              <p v-if="item.detail" class="mt-0.5 text-[10px] leading-relaxed text-ink-900/40">
                {{ item.detail }}
              </p>
            </div>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>
