<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

interface PlanFeature {
  label: string
  explanation: string
  soon?: boolean
}

interface PlanTier {
  name: string
  price: string
  period: string
  audience: string
  features: PlanFeature[]
  cta: string
  to: string
  featured: boolean
  badge?: string
  status: 'available' | 'early'
}

const props = withDefaults(defineProps<{ audience?: 'customer' | 'provider' }>(), {
  audience: 'provider',
})

const { demoUrl } = useSiteConfig()

const customerPlans: PlanTier[] = [
  {
    name: 'Free',
    price: '₦0',
    period: 'forever',
    audience: 'For occasional senders who want a clear price before they book.',
    badge: 'Available now',
    status: 'available',
    featured: false,
    cta: 'Start shipping',
    to: '/register',
    features: [
      {
        label: 'Live rate comparison',
        explanation: 'Search your route, weight and package category and compare prices published by providers with an active route.',
      },
      {
        label: 'Book and track from one place',
        explanation: 'Book on a provider’s page, then follow the shipment with a tracking code and timeline. No account is needed to book or track.',
      },
      {
        label: 'Saved addresses',
        explanation: 'Store pickup and delivery addresses with a verified map pin so you do not retype them for every shipment.',
      },
      {
        label: 'Favourites and saved quotes',
        explanation: 'Keep trusted providers and the quotes you have already compared close at hand.',
      },
      {
        label: 'WhatsApp quote sharing',
        explanation: 'Send a quote summary and booking link to a colleague, receiver or decision-maker.',
      },
      {
        label: 'Receipts and payment records',
        explanation: 'See what you have paid or still owe for each delivery, with a receipt you can print or download.',
      },
      {
        label: 'Support reports',
        explanation: 'Report a delayed, missing or damaged shipment from the booking so the provider and BOL support have the full history.',
      },
    ],
  },
  {
    name: 'Starter',
    price: '₦3,500',
    period: '/month',
    audience: 'For regular shippers who want repeat routes to take less effort.',
    badge: 'Early access',
    status: 'early',
    featured: false,
    cta: 'Start free today',
    to: '/register',
    features: [
      {
        label: 'Everything in Free',
        explanation: 'Includes comparison, booking, tracking, saved addresses, favourites, quotes, receipts and support reports.',
      },
      {
        label: 'Recurring saved searches',
        explanation: 'Save a route, package and addresses, then re-run the search to compare current prices whenever you need to ship again.',
      },
      {
        label: 'Automatic recurring shipments',
        explanation: 'Planned: schedule repeat pickups on a cadence, with pause and skip controls. Not yet available.',
        soon: true,
      },
      {
        label: 'Price watch and alerts',
        explanation: 'Planned: watch a route and be notified when a provider publishes a lower price. Not yet available.',
        soon: true,
      },
      {
        label: 'Guaranteed delivery windows',
        explanation: 'Planned: reserve a specific pickup or delivery window where the provider can commit to one. Not yet available.',
        soon: true,
      },
      {
        label: 'Self-service reschedule',
        explanation: 'Cancel is available today where the booking allows it. Rescheduling before pickup is planned.',
        soon: true,
      },
      {
        label: 'Extended proof-of-delivery archive',
        explanation: 'Planned: keep delivery photos, signatures and waybills for longer. Not yet available.',
        soon: true,
      },
      {
        label: 'Insurance add-on',
        explanation: 'Planned: declared-value cover at checkout with claim tracking. No insurance product is offered today.',
        soon: true,
      },
    ],
  },
  {
    name: 'Growth',
    price: '₦12,000',
    period: '/month',
    audience: 'For online sellers and teams shipping every week.',
    badge: 'Early access',
    status: 'early',
    featured: true,
    cta: 'Start free today',
    to: '/register',
    features: [
      {
        label: 'Everything in Starter',
        explanation: 'Includes the free tools plus recurring saved searches and access to new premium tools as they are released.',
      },
      {
        label: 'Team seats',
        explanation: 'Planned: invite colleagues into one shipping workspace with booker, finance or viewer roles. Not yet available.',
        soon: true,
      },
      {
        label: 'Bulk booking and CSV upload',
        explanation: 'Planned: validate and book many shipments at once from a spreadsheet. Not yet available.',
        soon: true,
      },
      {
        label: 'Spend analytics and statements',
        explanation: 'Planned: see spend by route, provider and month and download a statement for finance. Not yet available.',
        soon: true,
      },
      {
        label: 'Branded tracking',
        explanation: 'Planned: show your logo and brand colours on the tracking page your customers receive. Not yet available.',
        soon: true,
      },
      {
        label: 'Monthly invoicing and credit terms',
        explanation: 'Planned: consolidate shipping into one monthly invoice, subject to approval. Not yet available.',
        soon: true,
      },
    ],
  },
  {
    name: 'Scale',
    price: '₦30,000',
    period: '/month',
    audience: 'For high-volume shippers that need integrations and dedicated support.',
    badge: 'Early access',
    status: 'early',
    featured: false,
    cta: 'Talk to sales',
    to: 'mailto:hello@basedonlogistics.com?subject=BOL%20Scale%20plan',
    features: [
      {
        label: 'Everything in Growth',
        explanation: 'Includes the Growth tools as they become available, plus integration and support options.',
      },
      {
        label: 'API and webhooks',
        explanation: 'Planned: create shipments and receive status changes programmatically. Not yet available.',
        soon: true,
      },
      {
        label: 'Custom integrations and onboarding',
        explanation: 'Planned: connect sales channels, an ERP or warehouse tools and import your address book. Not yet available.',
        soon: true,
      },
      {
        label: 'Consolidated multi-entity billing',
        explanation: 'Planned: combine several stores or entities into one statement with cost-centre breakdowns. Not yet available.',
        soon: true,
      },
      {
        label: 'Custom credit terms',
        explanation: 'Planned: agree higher limits and a billing cycle that matches your finance calendar. Not yet available.',
        soon: true,
      },
      {
        label: 'Dedicated account manager and SLA',
        explanation: 'Planned: a named contact and agreed response targets for business-critical shipping. Not yet available.',
        soon: true,
      },
    ],
  },
]

const providerPlans: PlanTier[] = [
  {
    name: 'Free',
    price: '₦0',
    period: 'forever',
    audience: 'For independent operators getting their routes onto the marketplace.',
    badge: 'Available now',
    status: 'available',
    featured: false,
    cta: 'Create free account',
    to: '/register?mode=company',
    features: [
      {
        label: 'Verified company profile',
        explanation: 'Publish your legal and public company details, logo and operating information so shippers can find and trust you.',
      },
      {
        label: 'Public booking page',
        explanation: 'Give customers a branded page to choose a route, see your published prices and submit a delivery request.',
      },
      {
        label: 'One branch and 10 zone routes',
        explanation: 'Run a single branch with up to 10 priced directions between the service zones you cover.',
      },
      {
        label: 'Up to two drivers',
        explanation: 'Invite two drivers to the private rider portal for assignments and optional location sharing.',
      },
      {
        label: 'Request inbox and delivery board',
        explanation: 'Review requests, accept or decline, assign drivers and manage deliveries through to completion.',
      },
      {
        label: 'Basic rate management',
        explanation: 'Set base prices, included weight, extra-weight fees and pickup or delivery estimates for each zone route.',
      },
      {
        label: 'Customer reviews',
        explanation: 'Customers can leave a rating and comment on your public booking page.',
      },
      {
        label: 'Email support',
        explanation: 'Get setup and account help by email while you get your operation running.',
      },
    ],
  },
  {
    name: 'Starter',
    price: '₦20,000',
    period: '/month',
    audience: 'For small fleets taking regular bookings and adding branches.',
    badge: 'Early access',
    status: 'early',
    featured: false,
    cta: 'Book a demo',
    to: demoUrl.value,
    features: [
      {
        label: 'Everything in Free',
        explanation: 'Includes your verified profile, booking page, request inbox, delivery board, drivers and basic rate management.',
      },
      {
        label: 'Up to three branches and 30 zone routes',
        explanation: 'Add branches and priced lanes as your coverage grows without moving to a higher plan.',
      },
      {
        label: 'Up to 10 drivers and three staff seats',
        explanation: 'Bring your dispatch team and driver fleet into one workspace with enough seats for daily operations.',
      },
      {
        label: 'Confirmed pricing at acceptance',
        explanation: 'Review the booking estimate and set the final price before accepting, so the customer sees a confirmed amount.',
      },
      {
        label: 'Payment recording and receipts',
        explanation: 'Record cash, POS or bank-transfer payments against each delivery and keep receipts for reconciliation.',
      },
      {
        label: 'Customer history',
        explanation: 'See a customer’s past shipments with your company, spend and repeat-booking history.',
      },
      {
        label: 'Standard support',
        explanation: 'Get help by email with faster response targets during business hours.',
      },
    ],
  },
  {
    name: 'Growth',
    price: '₦35,000',
    period: '/month',
    audience: 'For growing multi-branch businesses that need control and visibility.',
    badge: 'Early access',
    status: 'early',
    featured: true,
    cta: 'Book a demo',
    to: demoUrl.value,
    features: [
      {
        label: 'Everything in Starter',
        explanation: 'Includes your verified profile, booking page, dispatch board, drivers, confirmed pricing and payment recording.',
      },
      {
        label: 'Unlimited branches and routes',
        explanation: 'Add every branch, terminal and zone route your network operates without plan limits.',
      },
      {
        label: 'Unlimited drivers and staff seats',
        explanation: 'Bring your full dispatch team and driver fleet into the workspace.',
      },
      {
        label: 'Roles and permissions',
        explanation: 'Give each team member access only to the work they need, from dispatch and drivers to rates and finance.',
      },
      {
        label: 'Analytics and reports',
        explanation: 'Planned: revenue, bookings, conversion and on-time delivery reporting. The current Analytics workspace is still being built.',
        soon: true,
      },
      {
        label: 'Finance reconciliation',
        explanation: 'Planned: a consolidated view of collections, outstanding balances and payment-method breakdown. Not yet available.',
        soon: true,
      },
      {
        label: 'Promoted marketplace placement',
        explanation: 'Planned: appear above standard listings on the routes you serve. Not yet available.',
        soon: true,
      },
      {
        label: 'Branded notifications and tracking',
        explanation: 'Planned: delivery updates and tracking pages carrying your company identity. Not yet available.',
        soon: true,
      },
      {
        label: 'Priority support',
        explanation: 'Planned: faster response targets and a dedicated support channel for active operations. Not yet available.',
        soon: true,
      },
    ],
  },
  {
    name: 'Scale',
    price: '₦90,000',
    period: '/month',
    audience: 'For established networks that need integrations, automation and an SLA.',
    badge: 'Early access',
    status: 'early',
    featured: false,
    cta: 'Talk to sales',
    to: 'mailto:hello@basedonlogistics.com?subject=BOL%20Scale%20plan',
    features: [
      {
        label: 'Everything in Growth',
        explanation: 'Includes the Growth tools as they become available, plus integration and support options.',
      },
      {
        label: 'API, webhooks and store integrations',
        explanation: 'Planned: connect your website or store and automate shipment creation and status sync. Not yet available.',
        soon: true,
      },
      {
        label: 'Custom domain and white-label tracking',
        explanation: 'Planned: serve the booking page and tracking under your own domain. A BOL subdomain is available today.',
        soon: true,
      },
      {
        label: 'Automated dispatch and route optimisation',
        explanation: 'Planned: driver assignment suggestions and optimised multi-stop routes. Not yet available.',
        soon: true,
      },
      {
        label: 'Branch-level rates and cut-offs',
        explanation: 'Planned: different prices, pickup cut-off times and service rules per branch. Not yet available.',
        soon: true,
      },
      {
        label: 'Capacity forecasting',
        explanation: 'Planned: forecast peak days and staffing needs from your booking history. Not yet available.',
        soon: true,
      },
      {
        label: 'Dedicated account manager and SLA',
        explanation: 'Planned: agreed response and uptime targets with a named account manager. Not yet available.',
        soon: true,
      },
      {
        label: 'Onboarding and data migration',
        explanation: 'Planned: import branches, drivers, rate cards and customer history when you move onto BOL. Not yet available.',
        soon: true,
      },
    ],
  },
]

const config = computed(() =>
  props.audience === 'customer'
    ? {
        eyebrow: 'Pricing',
        title: 'Start free. Upgrade when the tools you need are ready.',
        lede: 'Comparison, booking and tracking cost nothing. Premium automation is in development and every planned feature is clearly marked, so you know what is live before you pay.',
        plans: customerPlans,
        footnote:
          'Prices are in Nigerian naira, per month unless stated. Delivery charges are set by, and paid to, the provider; BOL does not hold shipment funds. Features marked Soon are not available yet. Paid plans are in early access and availability is confirmed before charging.',
      }
    : {
        eyebrow: 'Provider pricing',
        title: 'Start free. Grow into the operation tools.',
        lede: 'Your booking page, routes, request inbox and dispatch board are free to start. Higher-capacity plans add branches and seats, and advanced reporting is rolling out with each planned feature marked.',
        plans: providerPlans,
        footnote:
          'Prices are in Nigerian naira, per month. The Free plan has no monthly fee and requires no card. Delivery revenue belongs to you. Features marked Soon are in development and not included today. Paid plans are in early access; annual billing and plan changes are confirmed with the BOL team.',
      },
)
</script>

<template>
  <section id="pricing" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <SectionHeading align="center" :eyebrow="config.eyebrow" :title="config.title" :lede="config.lede" />

      <div class="mx-auto mt-10 grid max-w-[1200px] gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div
          v-for="tier in config.plans"
          :key="tier.name"
          class="flex flex-col rounded-2xl border p-5"
          :class="tier.featured
            ? 'border-ink-900 bg-ink-950 text-white shadow-[0_30px_70px_-45px_rgba(10,18,32,0.8)]'
            : 'border-ink-900/12 bg-surface shadow-[0_1px_3px_rgba(11,31,68,0.06)] dark:border-white/10 dark:bg-white/[0.03] dark:shadow-none'"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-[17px] font-semibold tracking-[-0.02em]">{{ tier.name }}</h3>
            <span
              class="rounded-full border px-2 py-0.5 text-[9px] font-bold tracking-[0.1em] uppercase"
              :class="tier.status === 'available'
                ? (tier.featured ? 'border-success-400/30 bg-success-500/15 text-success-200' : 'border-success-200 bg-success-50 text-success-700 dark:border-success-500/25 dark:bg-success-500/10 dark:text-success-700')
                : (tier.featured ? 'border-accent-300/40 bg-accent-500/20 text-accent-200' : 'border-accent-200 bg-accent-50 text-accent-700 dark:border-accent-400/25 dark:bg-accent-400/10 dark:text-accent-300')"
            >
              {{ tier.badge }}
            </span>
          </div>

          <p
            class="mt-2 min-h-[54px] text-[12.5px] leading-relaxed"
            :class="tier.featured ? 'text-white/65' : 'text-ink-900/55'"
          >
            {{ tier.audience }}
          </p>

          <div class="mt-4 flex items-baseline gap-1.5">
            <span class="text-[30px] font-semibold tracking-[-0.05em]">{{ tier.price }}</span>
            <span class="text-[12px] font-medium" :class="tier.featured ? 'text-white/60' : 'text-ink-900/45'">
              {{ tier.period }}
            </span>
          </div>
          <p class="mt-1 text-[10.5px]" :class="tier.featured ? 'text-white/55' : 'text-ink-900/40'">
            {{ tier.status === 'available' ? 'Available today' : 'Early-access pricing · some tools in development' }}
          </p>

          <div class="mt-4 h-px w-full" :class="tier.featured ? 'bg-white/10' : 'bg-ink-900/8'" />

          <ul class="mt-4 flex-1 space-y-2.5">
            <PlanFeature
              v-for="feature in tier.features"
              :key="feature.label"
              :label="feature.label"
              :explanation="feature.explanation"
              :inverted="tier.featured"
              :soon="feature.soon"
            />
          </ul>

          <div class="mt-6">
            <AppButton :to="tier.to" :variant="tier.featured ? 'light' : 'secondary'" block>
              {{ tier.cta }}
              <ArrowRight :size="14" />
            </AppButton>
          </div>
        </div>
      </div>

      <p class="mx-auto mt-6 max-w-2xl text-center text-[11.5px] leading-relaxed text-ink-900/45">
        {{ config.footnote }}
      </p>
    </div>
  </section>
</template>
