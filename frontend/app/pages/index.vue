<script setup lang="ts">
import {
  ArrowRight,
  BadgeCheck,
  Bookmark,
  CircleDollarSign,
  Clock3,
  LifeBuoy,
  MapPinned,
  PackageSearch,
  ReceiptText,
  Share2,
  ShieldCheck,
  Star,
  Truck,
  UserRoundCheck,
  Warehouse,
  Weight,
} from 'lucide-vue-next'

useSeoMeta({
  title: 'Compare and book delivery providers across Nigeria',
  description:
    'Search your route, compare live prices from verified Nigerian logistics providers, book without an account and track every parcel in one place.',
  ogTitle: 'Know every delivery option before you book.',
  ogDescription:
    'Live provider rates, real pickup and hub drop-off options, and tracking that follows the parcel.',
})

const features = [
  {
    icon: CircleDollarSign,
    title: 'Live rates, not sample prices',
    body: 'Every result comes from a provider’s active zone route. See the base price, included weight and the fee for each extra kilogram.',
    tone: 'accent' as const,
  },
  {
    icon: BadgeCheck,
    title: 'Providers with a public record',
    body: 'Open a provider’s profile, service coverage, operating hours, branches and customer reviews before you choose.',
    tone: 'brand' as const,
  },
  {
    icon: Warehouse,
    title: 'Pickup or hub drop-off',
    body: 'Choose a door collection or take the parcel to a provider hub where that option is published for your route.',
    tone: 'success' as const,
  },
  {
    icon: Weight,
    title: 'Pricing that knows the parcel',
    body: 'Weight, optional dimensions and item category are part of the search, so the price reflects what you are actually sending.',
    tone: 'brand' as const,
  },
  {
    icon: UserRoundCheck,
    title: 'Book without an account',
    body: 'Send a request from the provider’s page with no sign-up. Create a free account afterwards to keep the booking in your dashboard.',
    tone: 'accent' as const,
  },
  {
    icon: MapPinned,
    title: 'Tracking you can share',
    body: 'Every request gets a tracking code and link. Follow the timeline or forward it to the receiver — no login required.',
    tone: 'success' as const,
  },
  {
    icon: Bookmark,
    title: 'Keep the useful things',
    body: 'Save pickup and delivery addresses to the map, favourite trusted providers and keep quotes you have already compared.',
    tone: 'brand' as const,
  },
  {
    icon: ReceiptText,
    title: 'Receipts and payment status',
    body: 'See the delivery charge and payment record for each booking, with a receipt you can print or download.',
    tone: 'accent' as const,
  },
  {
    icon: Star,
    title: 'Reviews on provider pages',
    body: 'Read what other shippers left on a provider’s booking page, and add your own rating and comment.',
    tone: 'success' as const,
  },
  {
    icon: Share2,
    title: 'Share a quote on WhatsApp',
    body: 'Send the route, price, estimate and booking link to a colleague or receiver in one message.',
    tone: 'brand' as const,
  },
  {
    icon: LifeBuoy,
    title: 'A support trail on the shipment',
    body: 'Report a delayed, missing or damaged parcel from the booking so the provider and BOL support see the same history.',
    tone: 'accent' as const,
  },
  {
    icon: Clock3,
    title: 'Clear delivery estimates',
    body: 'Compare estimated pickup and delivery times, not just price, and see which service mode each provider offers.',
    tone: 'success' as const,
  },
]

const routeFacts = [
  'Intercity lanes between the service zones a provider operates',
  'Door pickup or hub drop-off, only where the provider enables it',
  'Base price, included weight and an extra-kilogram fee on every zone route',
  'Package categories providers can accept or restrict',
  'Map pins for the exact collection and delivery addresses',
  'A public tracking link for the sender and receiver',
]

const comingSoon = [
  'Book again / duplicate a shipment',
  'Delivery calendar across providers',
  'Self-service reschedule (cancel is available now where eligible)',
  'Receiver actions on tracking: OTP/PIN and delivery instructions',
  'Threaded provider chat per shipment',
  'Review prompts after a delivery is completed',
  'Draft bookings you can finish later',
]

const paidComingSoon = [
  'Automatic recurring shipments',
  'Price watch and automatic rebooking',
  'Guaranteed delivery windows and priority pickup',
  'Extended proof-of-delivery archive',
  'Team accounts and shared workspaces',
  'Bulk booking and CSV upload',
  'Budget and spend alerts',
  'Branded tracking pages',
  'API keys, webhooks and store integrations',
  'Monthly invoicing, credit terms and wallet auto top-ups',
]
</script>

<template>
  <div>
    <HeroSection />
    <TrustSection />
    <HowItWorksSection />

    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="grid gap-10 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)] lg:items-center">
          <div>
            <SectionEyebrow label="The shipper dashboard" />
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
              Every provider you use, in one clear record.
            </h2>
            <p class="mt-4 max-w-lg text-[15px] leading-[1.7] text-ink-900/60">
              A booking from one provider and the next booking from another do not have to live in
              separate chats. Your free account keeps the route, status, price, tracking code and
              receipt together, whichever provider carried the parcel.
            </p>
            <ul class="mt-6 space-y-3">
              <li
                v-for="item in [
                  'Active, pending and completed shipments at a glance',
                  'Saved addresses and favourite providers',
                  'Receipts and the payment status of each delivery',
                  'Support reports attached to the right shipment',
                ]"
                :key="item"
                class="flex items-start gap-2.5 text-[13px] leading-relaxed text-ink-900/70"
              >
                <ShieldCheck :size="15" class="mt-0.5 shrink-0 text-success-600" />
                {{ item }}
              </li>
            </ul>
            <div class="mt-6 flex flex-wrap gap-2.5">
              <AppButton to="/register" size="md">
                Create a free account
                <ArrowRight :size="14" />
              </AppButton>
              <AppButton to="/#rate-search" variant="secondary" size="md">Compare rates first</AppButton>
            </div>
          </div>

          <ProductShot
            src="/screenshots/customer-dashboard.jpg"
            alt="BOL customer dashboard showing active shipments, recent provider bookings, tracking codes and quick actions"
            caption="A real BOL customer dashboard with sample booking data."
            url="app.basedonlogistics.com/dashboard"
          />
        </div>
      </div>
    </section>

    <section class="border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="grid gap-10 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,0.85fr)] lg:items-center">
          <ProductShot
            src="/screenshots/booking-page.jpg"
            alt="A BOL provider booking page showing a branded profile, published route price and the first step of the five-step booking flow"
            caption="A provider’s public booking page, captured from the running app."
            url="bolapp.ng/book/provider"
          />

          <div>
            <SectionEyebrow label="Booking, made concrete" />
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
              Five steps. No mystery about what happens next.
            </h2>
            <p class="mt-4 text-[15px] leading-[1.7] text-ink-900/60">
              The provider’s booking page walks through the route, the package, the people and a
              final review before anything is sent. You see the delivery estimate and the item value
              separately, so the protection value is never confused with the delivery fee.
            </p>
            <div class="mt-6 space-y-3">
              <div
                v-for="(step, index) in ['Route and verified map pins', 'Package details and optional photo', 'Sender and receiver contacts', 'Review the request and price', 'Get the tracking code and link']"
                :key="step"
                class="flex items-center gap-3 rounded-xl border border-ink-900/8 bg-surface px-3.5 py-3"
              >
                <span class="flex size-6 shrink-0 items-center justify-center rounded-lg bg-accent-50 text-[10px] font-bold text-accent-700 dark:bg-accent-400/10 dark:text-accent-300">
                  {{ index + 1 }}
                </span>
                <span class="text-[12.5px] font-medium text-ink-900/75">{{ step }}</span>
              </div>
            </div>
            <p class="mt-4 text-[11.5px] leading-relaxed text-ink-900/45">
              The request is not a confirmed shipment until the provider accepts it. Prices labelled
              as estimates are confirmed by the provider.
            </p>
          </div>
        </div>
      </div>
    </section>

    <section id="features" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <SectionHeading
          eyebrow="What is available today"
          title="The useful parts of shipping, already working."
          lede="No waitlist features dressed up as live tools. These capabilities are in the product now, and they are free for shippers."
          align="center"
        />

        <div class="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <article
            v-for="feature in features"
            :key="feature.title"
            class="site-card rounded-2xl border p-5"
          >
            <IconTile :tone="feature.tone" size="sm" rounded="lg">
              <component :is="feature.icon" :size="16" />
            </IconTile>
            <h3 class="mt-4 text-[13.5px] font-semibold tracking-[-0.01em]">{{ feature.title }}</h3>
            <p class="mt-1.5 text-[12.5px] leading-[1.65] text-ink-900/60">{{ feature.body }}</p>
          </article>
        </div>
      </div>
    </section>

    <section class="border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)] lg:items-center">
        <div class="relative overflow-hidden rounded-3xl border border-ink-900/10 bg-ink-950">
          <img
            src="/images/shipper-handover.jpg"
            alt="A Nigerian shop owner handing a wrapped parcel to a courier"
            class="h-full max-h-[460px] w-full object-cover"
            width="1248"
            height="832"
            loading="lazy"
          />
          <div class="absolute inset-x-0 bottom-0 bg-gradient-to-t from-ink-950/85 to-transparent px-5 pt-16 pb-5">
            <p class="text-[11px] font-semibold tracking-[0.16em] text-accent-300 uppercase">Built for the real hand-off</p>
            <p class="mt-1.5 max-w-sm text-[13px] leading-relaxed text-white/75">
              From a shop counter to a hub counter, the route and the price should be clear before
              the parcel leaves your hands.
            </p>
          </div>
        </div>

        <div>
          <SectionEyebrow label="Made for Nigerian routes" />
          <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
            Different states. Different lanes. One honest comparison.
          </h2>
          <p class="mt-4 text-[15px] leading-[1.7] text-ink-900/60">
            Nigerian logistics is not one uniform service. BOL works from the zones a provider
            actually covers, the direction it travels and the hand-off it can support — then shows
            you what that means for your parcel.
          </p>
          <ul class="mt-6 grid gap-2.5 sm:grid-cols-2">
            <li
              v-for="fact in routeFacts"
              :key="fact"
              class="flex items-start gap-2 rounded-xl border border-ink-900/8 bg-surface px-3.5 py-3 text-[12px] leading-relaxed text-ink-900/65"
            >
              <Truck :size="13" class="mt-0.5 shrink-0 text-accent-600" />
              {{ fact }}
            </li>
          </ul>
          <p class="mt-4 text-[11.5px] leading-relaxed text-ink-900/45">
            Coverage changes as providers publish or pause routes. If your lane is not listed, it
            means no provider has an active route for it yet.
          </p>
        </div>
      </div>
    </section>

    <section id="roadmap" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="grid gap-8 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)] lg:items-start">
          <div>
            <SectionEyebrow label="Roadmap" />
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
              What is not built yet — said plainly.
            </h2>
            <p class="mt-4 max-w-md text-[15px] leading-[1.7] text-ink-900/60">
              We would rather show you the line between available and in development than let you
              discover it after signing up. These features are planned and are not part of the
              current product.
            </p>
            <div class="mt-5 inline-flex items-center gap-2 rounded-xl border border-accent-200/70 bg-accent-50 px-3.5 py-2.5 text-[11.5px] leading-relaxed text-accent-800 dark:border-accent-400/20 dark:bg-accent-400/10 dark:text-accent-200">
              <PackageSearch :size="15" class="shrink-0" />
              Cancel a booking where it is still eligible is live now. Rescheduling is not.
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div class="rounded-2xl border border-dashed border-ink-900/15 bg-canvas/60 p-5 dark:border-white/10 dark:bg-white/[0.03]">
              <div class="flex items-center justify-between gap-2">
                <h3 class="text-[12px] font-semibold">Available to all shippers</h3>
                <span class="rounded-full bg-success-100 px-2 py-0.5 text-[9px] font-bold tracking-wide text-success-700 uppercase dark:bg-success-500/15 dark:text-success-200">Planned</span>
              </div>
              <ul class="mt-3 space-y-2.5">
                <li v-for="item in comingSoon" :key="item" class="flex gap-2 text-[12px] leading-snug text-ink-900/65">
                  <span class="mt-[5px] size-1.5 shrink-0 rounded-full bg-brand-400" />
                  {{ item }}
                </li>
              </ul>
            </div>

            <div class="rounded-2xl border border-dashed border-accent-300/60 bg-accent-50/40 p-5 dark:border-accent-400/20 dark:bg-accent-400/5">
              <div class="flex items-center justify-between gap-2">
                <h3 class="text-[12px] font-semibold">Paid-plan tools</h3>
                <span class="rounded-full bg-accent-100 px-2 py-0.5 text-[9px] font-bold tracking-wide text-accent-700 uppercase dark:bg-accent-400/15 dark:text-accent-200">Planned</span>
              </div>
              <ul class="mt-3 space-y-2.5">
                <li v-for="item in paidComingSoon" :key="item" class="flex gap-2 text-[12px] leading-snug text-ink-900/65">
                  <span class="mt-[5px] size-1.5 shrink-0 rounded-full bg-accent-500" />
                  {{ item }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>
    </section>

    <PricingSection audience="customer" />
    <FAQSection />
    <FinalCTA />
  </div>
</template>
