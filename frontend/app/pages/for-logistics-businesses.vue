<script setup lang="ts">
import {
  ArrowRight,
  BadgeCheck,
  Building2,
  Check,
  ClipboardList,
  Globe2,
  MessageCircle,
  PackageCheck,
  Palette,
  QrCode,
  ReceiptText,
  Route as RouteIcon,
  Search,
  Share2,
  ShieldCheck,
  Star,
  Truck,
  UserRound,
  Users,
  Warehouse,
} from 'lucide-vue-next'

const { demoUrl, whatsappHref, whatsappUrl } = useSiteConfig()

useSeoMeta({
  title: 'Run your logistics business on BOL',
  description:
    'Put your routes in front of shippers searching Nigeria-wide. A branded booking page, live zone-route pricing, a request inbox and a dispatch board — free to start.',
  ogTitle: 'Your routes, in front of shippers already comparing.',
  ogDescription:
    'A booking page that sells, a dispatch board that runs the day, and customers who can find you without a phone call.',
})

const heroChips = [
  { label: 'Free plan, no card', icon: BadgeCheck },
  { label: 'Public booking page', icon: Globe2 },
  { label: 'Verified provider profile', icon: ShieldCheck },
]

const storefrontPoints = [
  'Your logo, cover image, public name and brand colours on the page',
  'Every service zone you cover, plus each branch with its own address and phone',
  'Only the routes you have published and priced — no made-up lanes',
  'Customer reviews and ratings shown before a shipper books',
]

const requestFlow = [
  {
    step: '01',
    title: 'A request lands',
    body: 'The shipper sends the route, package, contacts and map pins from your booking page. It appears in Requests and on the dispatch board.',
  },
  {
    step: '02',
    title: 'You keep the final say',
    body: 'Review the estimate and enter the final delivery price if it needs to change, choose an active driver, then accept — or decline.',
  },
  {
    step: '03',
    title: 'The delivery moves',
    body: 'Update the shipment as it is assigned, picked up, in transit and delivered. Every change is added to the customer’s tracking timeline.',
  },
  {
    step: '04',
    title: 'Payment is recorded',
    body: 'Record cash, POS or bank transfer against the delivery. The workspace keeps the receipt and shows what has been collected and what is still owed.',
  },
]

const operationsPoints = [
  'Request inbox filtered by pending, accepted and declined',
  'Dispatch board with inbox, active and done-today views',
  'Assign an active driver at the moment you accept a request',
  'Delivery status updates that write to the customer tracking timeline',
  'Cash, POS and bank-transfer payment records with receipts',
  'Customer list with booking counts and each customer’s shipment history',
]

const marketplacePoints = [
  'Your published zone routes are what the marketplace searches, in the direction you actually run them',
  'Shippers compare your base price, included weight, extra-kilogram fee and estimated pickup and delivery times',
  'Your verified badge, coverage, branches, operating hours and reviews sit beside the price',
  'Share the page from your workspace with copy link, WhatsApp or a QR code',
]

const capabilities = [
  {
    icon: BadgeCheck,
    title: 'A verified company profile',
    body: 'Submit your company details and registered CAC business name. A BOL administrator reviews the profile before it is marked verified.',
    tone: 'accent' as const,
  },
  {
    icon: Palette,
    title: 'A booking page in your brand',
    body: 'Logo, cover image, colours, public description and a BOL subdomain. The page is yours to share and is available on every plan.',
    tone: 'brand' as const,
  },
  {
    icon: RouteIcon,
    title: 'Zone routes you price',
    body: 'Publish each direction you run with a base price, included weight, extra-kilogram fee, pickup and delivery estimates and service mode.',
    tone: 'success' as const,
  },
  {
    icon: Warehouse,
    title: 'Pickup or hub drop-off',
    body: 'Enable door collection, drop-off at a branch, or both on a route. The option only appears where you have published it.',
    tone: 'brand' as const,
  },
  {
    icon: ClipboardList,
    title: 'Booking requests in one inbox',
    body: 'See pending, accepted and declined requests with the route, package, contacts and price. Search the list when the day gets busy.',
    tone: 'accent' as const,
  },
  {
    icon: Truck,
    title: 'A dispatch board that runs the day',
    body: 'Move deliveries from assigned through pickup, transit and delivery. The board separates new work, active runs and what is done today.',
    tone: 'brand' as const,
  },
  {
    icon: UserRound,
    title: 'Driver portal and live location',
    body: 'Create driver profiles and share a private rider link. Drivers can update progress and share live location while a delivery is active.',
    tone: 'success' as const,
  },
  {
    icon: Building2,
    title: 'Branches, staff and permissions',
    body: 'Add branches and invite staff with roles and branch-level access. Give dispatch, rates and finance the access each person needs.',
    tone: 'brand' as const,
  },
  {
    icon: Users,
    title: 'Customer records that build up',
    body: 'See who books with you, how many deliveries they have made, what is active and the history behind each customer.',
    tone: 'accent' as const,
  },
  {
    icon: ReceiptText,
    title: 'Payment records and receipts',
    body: 'Record cash, POS or bank transfer against a delivery, keep a receipt and see earned, collected, owed and cash-with-driver totals.',
    tone: 'success' as const,
  },
  {
    icon: Star,
    title: 'Reviews on your public page',
    body: 'Shippers can leave a rating and comment on your booking page. Reviews sit with your coverage and pricing when someone is deciding.',
    tone: 'brand' as const,
  },
  {
    icon: Share2,
    title: 'Shareable from the workspace',
    body: 'Copy the booking link, share it to WhatsApp or download a QR code from your overview. Every booking still lands in the same inbox.',
    tone: 'accent' as const,
  },
]

const planFacts = [
  { label: 'Free plan', value: '1 branch · 10 zone routes · 2 drivers' },
  { label: 'Starter', value: '3 branches · 30 routes · 10 drivers' },
  { label: 'Growth', value: 'Unlimited branches, routes and drivers' },
  { label: 'Scale', value: 'Integration and support options' },
]
</script>

<template>
  <div>
    <!-- Hero -->
    <section id="top" class="marketing-hero relative overflow-hidden">
      <div aria-hidden="true" class="pointer-events-none absolute inset-0 grid-paper opacity-50 [mask-image:linear-gradient(to_bottom,black,transparent_90%)] dark:opacity-30" />
      <div aria-hidden="true" class="absolute -top-56 right-[-8rem] h-[560px] w-[560px] rounded-full bg-accent-500/15 blur-[120px]" />
      <div aria-hidden="true" class="absolute bottom-[-16rem] left-[-8rem] h-[420px] w-[420px] rounded-full bg-brand-600/10 blur-[110px] dark:bg-brand-400/10" />

      <div class="relative mx-auto max-w-[1200px] px-5 pt-12 pb-16 sm:px-8 sm:pt-16 lg:pt-20 lg:pb-24">
        <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.02fr)]">
          <div class="max-w-[620px]">
            <SectionEyebrow label="For logistics businesses" />
            <h1 class="mt-5 text-[clamp(2.6rem,5.6vw,4.4rem)] leading-[0.96] font-semibold tracking-[-0.06em] text-balance">
              Be the provider
              <span class="block text-accent-600 dark:text-accent-400">they find first.</span>
            </h1>
            <p class="mt-5 max-w-[560px] text-[16px] leading-[1.7] text-ink-900/65 sm:text-[17px]">
              BOL puts your published routes in front of shippers already comparing prices. Your
              booking page, request inbox and dispatch board work together, so a customer can find
              you, book you and follow the parcel without calling first.
            </p>

            <div class="mt-7 flex flex-col gap-2.5 sm:flex-row">
              <AppButton to="/register?mode=company" size="lg">
                Create a free provider account
                <ArrowRight :size="16" />
              </AppButton>
              <AppButton :to="demoUrl" variant="secondary" size="lg">
                Book a demo
              </AppButton>
            </div>
            <p v-if="whatsappUrl" class="mt-3">
              <a
                :href="whatsappHref"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex items-center gap-1.5 text-[12.5px] font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-300"
              >
                <MessageCircle :size="14" />
                Or chat with the team on WhatsApp
              </a>
            </p>

            <ul class="mt-6 flex flex-wrap gap-2">
              <li
                v-for="chip in heroChips"
                :key="chip.label"
                class="inline-flex items-center gap-1.5 rounded-full border border-ink-900/10 bg-surface/80 px-3 py-1.5 text-[11.5px] font-semibold text-ink-900/65 shadow-sm backdrop-blur-sm dark:border-white/10 dark:bg-white/5"
              >
                <component :is="chip.icon" :size="13" class="text-accent-600 dark:text-accent-400" />
                {{ chip.label }}
              </li>
            </ul>
          </div>

          <ProductShot
            src="/screenshots/provider-dashboard.jpg"
            alt="BOL provider overview showing the live booking page link, share and QR actions, financial overview and booking activity"
            caption="A real BOL provider overview. Analytics and Finance are marked Soon inside the workspace."
            url="app.basedonlogistics.com/dashboard"
            class="lg:translate-y-2"
          />
        </div>

        <div class="mt-12 grid gap-3 border-t border-ink-900/8 pt-6 sm:grid-cols-3">
          <div class="flex items-start gap-2.5">
            <ShieldCheck :size="16" class="mt-0.5 shrink-0 text-success-600" />
            <p class="text-[12px] leading-relaxed text-ink-900/60">
              Your delivery revenue is yours. BOL does not hold shipment funds.
            </p>
          </div>
          <div class="flex items-start gap-2.5">
            <Globe2 :size="16" class="mt-0.5 shrink-0 text-accent-600" />
            <p class="text-[12px] leading-relaxed text-ink-900/60">
              One shareable booking page on a BOL subdomain, included on the free plan.
            </p>
          </div>
          <div class="flex items-start gap-2.5">
            <BadgeCheck :size="16" class="mt-0.5 shrink-0 text-brand-600" />
            <p class="text-[12px] leading-relaxed text-ink-900/60">
              Profiles are reviewed by a person before the verified badge appears.
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- The storefront -->
    <section id="booking-page" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="grid gap-10 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)] lg:items-center">
          <div>
            <SectionEyebrow label="Your storefront" />
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
              A booking page that does the selling before you pick up the phone.
            </h2>
            <p class="mt-4 text-[15px] leading-[1.7] text-ink-900/60">
              Your public page carries your identity, your coverage and your published prices. A
              shipper can go from “who can move this?” to a complete request in five steps, and you
              receive all of it in one place.
            </p>
            <ul class="mt-6 space-y-3">
              <li
                v-for="point in storefrontPoints"
                :key="point"
                class="flex items-start gap-2.5 text-[13px] leading-relaxed text-ink-900/70"
              >
                <PackageCheck :size="15" class="mt-0.5 shrink-0 text-success-600" />
                {{ point }}
              </li>
            </ul>
            <p class="mt-5 rounded-xl border border-ink-900/8 bg-canvas px-3.5 py-3 text-[11.5px] leading-relaxed text-ink-900/55">
              <span class="font-semibold text-ink-900/75">Today:</span>
              BOL subdomain and branding are live. A custom domain is on the roadmap and marked
              Coming soon.
            </p>
            <div class="mt-6">
              <AppButton to="/register?mode=company" size="md">
                Claim your booking page
                <ArrowRight :size="14" />
              </AppButton>
            </div>
          </div>

          <ProductShot
            src="/screenshots/booking-page.jpg"
            alt="A BOL provider booking page showing the verified badge, service coverage, branch details, customer reviews and a priced route"
            caption="A live provider booking page with coverage, a branch and a published route price."
            url="bolapp.ng/book/your-company"
          />
        </div>
      </div>
    </section>

    <!-- Requests and dispatch -->
    <section id="operations" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="grid gap-10 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)] lg:items-center">
          <ProductShot
            src="/screenshots/provider-deliveries.jpg"
            alt="BOL dispatch board with booking requests, inbox, active and done-today counts and a new delivery request"
            caption="The dispatch board: new requests, active deliveries and today’s completed work."
            url="app.basedonlogistics.com/dashboard/deliveries"
          />

          <div>
            <SectionEyebrow label="Requests and dispatch" />
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
              From a new request to a delivered parcel, in one board.
            </h2>
            <p class="mt-4 text-[15px] leading-[1.7] text-ink-900/60">
              Accept the work you can actually run. The board keeps the request, the driver, the
              status and the payment together, so nobody has to reconstruct the day from chats.
            </p>
            <ul class="mt-6 grid gap-2.5">
              <li
                v-for="point in operationsPoints"
                :key="point"
                class="flex items-start gap-2 rounded-xl border border-ink-900/8 bg-surface px-3.5 py-3 text-[12px] leading-relaxed text-ink-900/65"
              >
                <Check :size="13" class="mt-0.5 shrink-0 text-success-600" />
                {{ point }}
              </li>
            </ul>
            <p class="mt-4 text-[11.5px] leading-relaxed text-ink-900/45">
              Analytics and Finance appear in the workspace with a Soon label. They are not
              available yet, and the provider page does not pretend otherwise.
            </p>
          </div>
        </div>

        <div class="mt-16 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div
            v-for="item in requestFlow"
            :key="item.step"
            class="site-card rounded-2xl border p-5"
          >
            <span class="text-[10px] font-bold tracking-[0.18em] text-accent-600 uppercase dark:text-accent-400">
              {{ item.step }}
            </span>
            <h3 class="mt-2.5 text-[13.5px] font-semibold">{{ item.title }}</h3>
            <p class="mt-1.5 text-[12px] leading-[1.65] text-ink-900/60">{{ item.body }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Marketplace reach -->
    <section id="marketplace" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
      <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)] lg:items-center">
        <div class="relative overflow-hidden rounded-3xl border border-ink-900/10 bg-ink-950">
          <img
            src="/images/provider-dispatch.jpg"
            alt="A logistics operator reviewing a dispatch screen while a colleague checks a phone in a busy Nigerian depot"
            class="h-full max-h-[480px] w-full object-cover"
            width="1248"
            height="832"
            loading="lazy"
          />
          <div class="absolute inset-x-0 bottom-0 bg-gradient-to-t from-ink-950/90 to-transparent px-5 pt-20 pb-5">
            <p class="text-[11px] font-semibold tracking-[0.16em] text-accent-300 uppercase">Built for the depot</p>
            <p class="mt-1.5 max-w-sm text-[13px] leading-relaxed text-white/75">
              The board should reflect the way your team already works: a named driver, a known
              route, and a clear next step for every parcel.
            </p>
          </div>
        </div>

        <div>
          <SectionEyebrow label="Marketplace reach" />
          <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
            Your published routes are the listing.
          </h2>
          <p class="mt-4 text-[15px] leading-[1.7] text-ink-900/60">
            There is no separate directory to maintain. When you publish a priced route between two
            zones you serve, that route is what shippers can compare. Pause it and it stops
            appearing for new searches.
          </p>
          <ul class="mt-6 space-y-3">
            <li
              v-for="point in marketplacePoints"
              :key="point"
              class="flex items-start gap-2.5 text-[13px] leading-relaxed text-ink-900/70"
            >
              <Search :size="15" class="mt-0.5 shrink-0 text-accent-600" />
              {{ point }}
            </li>
          </ul>
          <div class="mt-6 flex flex-wrap gap-2">
            <NuxtLink
              to="/#rate-search"
              class="inline-flex items-center gap-1.5 rounded-full border border-ink-900/10 bg-canvas px-3.5 py-2 text-[12px] font-semibold text-ink-900/70 transition hover:border-accent-500/40 hover:text-ink-900"
            >
              <QrCode :size="14" />
              See the shipper comparison
            </NuxtLink>
            <NuxtLink
              to="/for-logistics-businesses#pricing"
              class="inline-flex items-center gap-1 rounded-full px-3 py-2 text-[12px] font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-300"
            >
              Compare provider plans
              <ArrowRight :size="13" />
            </NuxtLink>
          </div>
        </div>
      </div>
    </section>

    <!-- Available today -->
    <section id="capabilities" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <SectionHeading
          eyebrow="Available today"
          title="The tools your operation gets on day one."
          lede="These are shipped features, not a wishlist. Everything listed here is in the provider workspace now. Planned tools are separated below."
          align="center"
        />

        <div class="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <article
            v-for="feature in capabilities"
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

        <div class="mt-8 grid gap-3 rounded-2xl border border-ink-900/8 bg-surface p-5 sm:grid-cols-2 lg:grid-cols-4">
          <div v-for="fact in planFacts" :key="fact.label">
            <p class="text-[10px] font-semibold tracking-[0.16em] text-ink-900/40 uppercase">{{ fact.label }}</p>
            <p class="mt-1.5 text-[12px] leading-relaxed font-medium text-ink-900/70">{{ fact.value }}</p>
          </div>
          <p class="text-[11px] leading-relaxed text-ink-900/45 sm:col-span-2 lg:col-span-4">
            Plan limits shown above apply today. Integration, reporting and automation tools are in
            development and marked Coming soon.
          </p>
        </div>
      </div>
    </section>

    <!-- Roadmap -->
    <section id="roadmap" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
      <div class="mx-auto grid max-w-[1200px] gap-8 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)] lg:items-start">
        <div>
          <SectionEyebrow label="Roadmap" />
          <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
            What we have not built yet — said plainly.
          </h2>
          <p class="mt-4 max-w-md text-[15px] leading-[1.7] text-ink-900/60">
            We would rather you know the line between live and in development before you build a
            process around it. Nothing in this list is available today.
          </p>
          <div class="mt-5 rounded-xl border border-accent-200/70 bg-accent-50 px-3.5 py-3 text-[11.5px] leading-relaxed text-accent-800 dark:border-accent-400/20 dark:bg-accent-400/10 dark:text-accent-200">
            <span class="font-semibold">Already live:</span>
            dispatch, driver links, payment recording, customer history and branch staff access.
          </div>
        </div>

        <RoadmapComingSoon audience="provider" />
      </div>
    </section>

    <PricingSection audience="provider" />

    <FAQSection audience="provider" />

    <!-- Closing CTA -->
    <section class="border-t border-ink-900/10 bg-canvas px-5 py-16 sm:px-8 sm:py-20">
      <div class="relative mx-auto max-w-[1200px] overflow-hidden rounded-[1.6rem] bg-gradient-to-br from-[#123560] via-[#0b1f44] to-[#07162f] px-6 py-12 text-white ring-1 ring-white/10 sm:px-10 sm:py-14">
        <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-50" />
        <div aria-hidden="true" class="absolute -top-32 right-[-4rem] h-[360px] w-[360px] rounded-full bg-accent-500/25 blur-[100px]" />
        <div class="relative flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between">
          <div class="max-w-[620px]">
            <div class="flex size-11 items-center justify-center rounded-2xl bg-accent-500 text-white shadow-lg shadow-accent-500/25">
              <Truck :size="20" />
            </div>
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.5rem)] leading-[1.06] font-semibold tracking-[-0.04em] text-balance">
              Put your routes where shippers are already looking.
            </h2>
            <p class="mt-3 text-[13.5px] leading-[1.7] text-white/65">
              Start on the free plan with a verified profile, a public booking page and your first
              ten zone routes. No card required.
            </p>
          </div>
          <div class="flex shrink-0 flex-col gap-2.5 sm:flex-row lg:flex-col">
            <AppButton to="/register?mode=company" size="lg">
              Create a free account
              <ArrowRight :size="15" />
            </AppButton>
            <AppButton :to="demoUrl" variant="outline-light" size="lg">
              Book a demo
            </AppButton>
            <AppButton to="/login" variant="ghost" size="sm" class="text-white/55 hover:bg-white/10 hover:text-white">
              Already registered? Sign in
            </AppButton>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
