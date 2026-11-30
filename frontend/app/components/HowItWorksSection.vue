<script setup lang="ts">
import { ArrowRight, ClipboardCheck, MapPinned, Search, Truck } from 'lucide-vue-next'

const steps = [
  {
    icon: Search,
    title: 'Search your exact route',
    body: 'Pick a pickup or drop-off zone, the destination, weight and package category. Add dimensions if you have them.',
    tone: 'brand' as const,
  },
  {
    icon: ClipboardCheck,
    title: 'Compare live options',
    body: 'See each provider’s published price, included weight, extra-kilo fee, estimated pickup and delivery times, and service mode side by side.',
    tone: 'accent' as const,
  },
  {
    icon: Truck,
    title: 'Book on the provider’s page',
    body: 'Confirm addresses and map pins, package details, sender and receiver. Send the request without creating an account.',
    tone: 'success' as const,
  },
  {
    icon: MapPinned,
    title: 'Track it to the door',
    body: 'Keep the tracking code or link. Follow the status timeline as the provider assigns a rider, picks up and delivers.',
    tone: 'brand' as const,
  },
]
</script>

<template>
  <section id="how-it-works" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <SectionHeading
        eyebrow="How it works"
        title="From route search to delivery, without the phone calls."
        lede="BOL is built around the details that actually change a delivery decision: the lane, the weight, the hand-off and the provider."
        align="center"
      />

      <ol class="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <li
          v-for="(step, index) in steps"
          :key="step.title"
          class="site-card relative rounded-2xl border p-6"
        >
          <div class="flex items-center justify-between">
            <IconTile :tone="step.tone">
              <component :is="step.icon" :size="18" />
            </IconTile>
            <span class="rounded-full border border-ink-900/10 bg-canvas px-2.5 py-1 text-[11px] font-semibold tracking-[0.12em] text-ink-900/50">
              0{{ index + 1 }}
            </span>
          </div>
          <h3 class="mt-5 text-[15px] font-semibold tracking-[-0.02em]">{{ step.title }}</h3>
          <p class="mt-2 text-[13px] leading-[1.7] text-ink-900/65">{{ step.body }}</p>
          <span
            v-if="index < steps.length - 1"
            class="absolute top-1/2 -right-3 z-10 hidden size-6 -translate-y-1/2 items-center justify-center rounded-full border border-ink-900/10 bg-surface text-accent-600 shadow-sm lg:flex dark:text-accent-400"
          >
            <ArrowRight :size="13" />
          </span>
        </li>
      </ol>

      <p class="mx-auto mt-6 max-w-xl text-center text-[12px] leading-relaxed text-ink-900/45">
        The provider confirms the booking request, and any price marked as an estimate, before the
        parcel moves. BOL supplies the marketplace and tracking record; the provider performs the
        delivery.
      </p>
    </div>
  </section>
</template>
