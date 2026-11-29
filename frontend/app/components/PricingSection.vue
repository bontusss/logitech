<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

interface PlanFeature {
  label: string
  explanation: string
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
    audience: 'For occasional senders who just need a reliable way to ship.',
    badge: 'Pay per delivery',
    featured: false,
    cta: 'Start shipping',
    to: '/register',
    features: [
      {
        label: 'Live rate comparison',
        explanation: 'Search active provider routes for your pickup and destination and compare price, delivery speed and handling before you book.',
      },
      {
        label: 'Booking and tracking',
        explanation: 'Book a provider from their page, then follow the shipment with a tracking code and live status updates.',
      },
      {
        label: 'Saved addresses',
        explanation: 'Store home, office or warehouse addresses with verified map pins so you do not retype them for every shipment.',
      },
      {
        label: 'Favourites and saved quotes',
        explanation: 'Keep trusted providers and quotes you have already compared so you can return and book faster.',
      },
      {
        label: 'WhatsApp quote sharing',
        explanation: 'Send a quote summary and booking link to a colleague, receiver or decision-maker on WhatsApp.',
      },
      {
        label: 'Receipts and payment records',
        explanation: 'Download receipts and see what you have paid or still owe for every delivery.',
      },
      {
        label: 'Standard support',
        explanation: 'Contact the provider directly or open a support issue from the shipment page.',
      },
    ],
  },
  {
    name: 'Starter',
    price: '₦3,500',
    period: '/month',
    audience: 'For regular shippers who want everyday shipments to run themselves.',
    featured: false,
    cta: 'Choose Starter',
    to: '/register',
    features: [
      {
        label: 'Everything in Free',
        explanation: 'Includes live rate comparison, booking and tracking, saved addresses, favourites, WhatsApp quotes, receipts and standard support.',
      },
      {
        label: 'Automatic recurring shipments',
        explanation: 'Save a route and package once, then let BOL book it on your schedule with a price cap, preferred provider and pause or skip controls.',
      },
      {
        label: 'Price watch and alerts',
        explanation: 'Watch a route and get notified when a provider drops below your target price, with the option to rebook the cheapest option.',
      },
      {
        label: 'Guaranteed delivery windows',
        explanation: 'Reserve a specific pickup or delivery window instead of relying on a broad estimated transit time.',
      },
      {
        label: 'Self-service reschedule and cancel',
        explanation: 'Change pickup or delivery details, or cancel before the provider cut-off, without contacting support.',
      },
      {
        label: 'Extended proof-of-delivery archive',
        explanation: 'Keep delivery photos, signatures and waybills for 12 months for disputes and record keeping.',
      },
      {
        label: 'Insurance add-on',
        explanation: 'Add declared-value cover at checkout and follow any claim from the shipment page. Cover is priced per shipment.',
      },
      {
        label: 'Priority support',
        explanation: 'Faster response targets for active shipments, ahead of the standard support queue.',
      },
    ],
  },
  {
    name: 'Growth',
    price: '₦12,000',
    period: '/month',
    audience: 'For online sellers and teams shipping every week.',
    badge: 'Most popular',
    featured: true,
    cta: 'Choose Growth',
    to: '/register',
    features: [
      {
        label: 'Everything in Starter',
        explanation: 'Includes recurring shipments, price alerts, delivery windows, self-service changes, extended delivery records and priority support.',
      },
      {
        label: 'Team seats',
        explanation: 'Add colleagues under one shipping workspace with booker, finance or viewer roles. Five seats are included.',
      },
      {
        label: 'Bulk booking and CSV upload',
        explanation: 'Validate and book many shipments at once, then print or export their waybills.',
      },
      {
        label: 'Spend analytics and statements',
        explanation: 'See spend by route, provider and month, and download a statement for your finance team.',
      },
      {
        label: 'Branded tracking',
        explanation: 'Show your logo and brand colours on the tracking page your customers receive.',
      },
      {
        label: 'Monthly invoicing and credit terms',
        explanation: 'Consolidate shipping into one monthly invoice instead of paying shipment by shipment, subject to approval.',
      },
      {
        label: 'Quarterly account review',
        explanation: 'Review shipping spend, delivery performance and route coverage with the BOL team each quarter.',
      },
    ],
  },
  {
    name: 'Scale',
    price: '₦30,000',
    period: '/month',
    audience: 'For high-volume shippers that need integrations and dedicated support.',
    featured: false,
    cta: 'Talk to sales',
    to: 'mailto:hello@basedonlogistics.com?subject=BOL%20Scale%20plan',
    features: [
      {
        label: 'Everything in Growth',
        explanation: 'Includes team seats, bulk booking, spend analytics, branded tracking, monthly invoicing and quarterly account reviews.',
      },
      {
        label: 'Unlimited team seats',
        explanation: 'Give every buyer, store manager and finance user their own workspace access with role-based permissions.',
      },
      {
        label: 'API and webhooks',
        explanation: 'Create shipments and receive status changes programmatically from your store or internal tools.',
      },
      {
        label: 'Custom integrations and onboarding',
        explanation: 'We help connect your sales channels, ERP or warehouse tools and import your address book and shipment history.',
      },
      {
        label: 'Consolidated multi-entity billing',
        explanation: 'Combine several stores or business entities into one statement with cost-centre breakdowns.',
      },
      {
        label: 'Custom credit terms',
        explanation: 'Agree higher credit limits and a billing cycle that matches your finance calendar.',
      },
      {
        label: 'Dedicated account manager',
        explanation: 'A named contact who knows your lanes, volumes and service requirements.',
      },
      {
        label: 'SLA and uptime commitments',
        explanation: 'Agree response, issue-resolution and platform-availability targets for business-critical shipping.',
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
    badge: 'No card required',
    featured: false,
    cta: 'Create free account',
    to: '/register',
    features: [
      {
        label: 'Verified company profile',
        explanation: 'Publish your legal and public company details, logo and operating information so shippers can find and trust you.',
      },
      {
        label: 'Public booking page',
        explanation: 'Give customers a branded page to choose their route, see your prices and submit a delivery request.',
      },
      {
        label: 'One branch and 10 zone routes',
        explanation: 'Run a single branch with up to 10 priced routes between the service zones you cover.',
      },
      {
        label: 'Up to two drivers',
        explanation: 'Invite two drivers to the rider portal for assignments and live location sharing during deliveries.',
      },
      {
        label: 'Request inbox and delivery board',
        explanation: 'Review booking requests, accept or decline, assign drivers and manage deliveries through to completion.',
      },
      {
        label: 'Basic rate management',
        explanation: 'Set base prices, included weight, extra-weight fees and pickup or delivery estimates for each zone route.',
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
    featured: false,
    cta: 'Choose Starter',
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
    badge: 'Most popular',
    featured: true,
    cta: 'Book a demo',
    to: demoUrl.value,
    features: [
      {
        label: 'Everything in Starter',
        explanation: 'Includes your verified profile, booking page, request inbox, delivery board, drivers, confirmed pricing and payment recording.',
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
        explanation: 'Track revenue, bookings, conversion, on-time delivery and top customers, and export the numbers.',
      },
      {
        label: 'Finance reconciliation',
        explanation: 'See cash collected, unpaid balances and payment-method breakdown, with statements ready for your accounts team.',
      },
      {
        label: 'Promoted marketplace placement',
        explanation: 'Appear above standard listings on the routes you serve to reach more shippers looking for a provider.',
      },
      {
        label: 'Branded notifications and tracking',
        explanation: 'Send delivery updates and tracking pages with your company branding instead of generic messages.',
      },
      {
        label: 'Priority support',
        explanation: 'Faster response targets and a dedicated support channel for active operations.',
      },
    ],
  },
  {
    name: 'Scale',
    price: '₦90,000',
    period: '/month',
    audience: 'For established networks that need integrations, automation and an SLA.',
    featured: false,
    cta: 'Talk to sales',
    to: 'mailto:hello@basedonlogistics.com?subject=BOL%20Scale%20plan',
    features: [
      {
        label: 'Everything in Growth',
        explanation: 'Includes unlimited branches, routes, drivers and staff, confirmed pricing, analytics, finance reconciliation, promoted placement and priority support.',
      },
      {
        label: 'API, webhooks and store integrations',
        explanation: 'Connect your website or Shopify/WooCommerce store and automate shipment creation and status sync.',
      },
      {
        label: 'Custom domain and white-label tracking',
        explanation: 'Serve the booking page and tracking under your own domain with your branding.',
      },
      {
        label: 'Automated dispatch and route optimisation',
        explanation: 'Get driver assignment suggestions and optimised multi-stop routes for daily dispatch.',
      },
      {
        label: 'Branch-level rates and cut-offs',
        explanation: 'Set different prices, pickup cut-off times and service rules for each branch.',
      },
      {
        label: 'Capacity forecasting',
        explanation: 'Forecast peak days and staffing needs from your historical booking and delivery data.',
      },
      {
        label: 'Dedicated account manager and SLA',
        explanation: 'Agree response and uptime targets with a named account manager who knows your operation.',
      },
      {
        label: 'Onboarding and data migration',
        explanation: 'We help import your branches, drivers, rate cards and customer history when you move onto BOL.',
      },
    ],
  },
]

const config = computed(() => props.audience === 'customer'
  ? {
      eyebrow: 'Pricing',
      title: 'Send for free. Move up when shipping becomes routine.',
      lede: 'Start free and pay per delivery. Add automation, team controls and dedicated support as your shipping volume grows.',
      plans: customerPlans,
      footnote: 'Prices are in Nigerian naira, per month unless stated. Delivery costs are paid to providers separately. The Free plan has no monthly fee. Premium automation and business tools are rolling out progressively; we confirm availability before charging.',
    }
  : {
      eyebrow: 'Provider pricing',
      title: 'Four plans, built around your operation.',
      lede: 'Start free with the essentials, then add branches, drivers, analytics and automation as your network grows.',
      plans: providerPlans,
      footnote: 'Prices are in Nigerian naira, per month. The Free plan has no monthly fee and requires no card. Annual billing is available at two months free. Delivery revenue belongs to you; plan prices do not include transaction or payment-processing fees. Scale features are quoted after a short scoping call.',
    })
</script>

<template>
  <section id="pricing" class="scroll-mt-24 border-t border-ink-900/10 bg-white dark:bg-ink-950">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <SectionHeading
        align="center"
        :eyebrow="config.eyebrow"
        :title="config.title"
        :lede="config.lede"
      />

      <div class="mx-auto mt-10 grid max-w-[1200px] gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div
          v-for="tier in config.plans"
          :key="tier.name"
          class="flex flex-col rounded-xl border p-5"
          :class="tier.featured
            ? 'border-ink-900 bg-ink-950 text-white shadow-[0_30px_70px_-45px_rgba(10,18,32,0.8)]'
            : 'border-ink-900/15 bg-canvas shadow-[0_1px_3px_rgba(11,31,68,0.06)] dark:border-white/10 dark:bg-white/[0.03] dark:shadow-none'"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-[17px] font-semibold tracking-[-0.02em]">{{ tier.name }}</h3>
            <span
              v-if="tier.badge"
              class="rounded border px-2 py-0.5 text-[9.5px] font-semibold tracking-[0.1em] uppercase"
              :class="tier.featured
                ? 'border-brand-500/30 bg-brand-500/15 text-brand-200'
                : 'border-accent-200 bg-accent-50 text-accent-700'"
            >
              {{ tier.badge }}
            </span>
          </div>

          <p
            class="mt-2 min-h-[54px] text-[12.5px] leading-relaxed"
            :class="tier.featured ? 'text-white/50' : 'text-ink-900/50'"
          >
            {{ tier.audience }}
          </p>

          <div class="mt-4 flex items-baseline gap-1.5">
            <span class="text-[30px] font-semibold tracking-[-0.05em]">{{ tier.price }}</span>
            <span class="text-[12px] font-medium" :class="tier.featured ? 'text-white/45' : 'text-ink-900/40'">
              {{ tier.period }}
            </span>
          </div>
          <p class="mt-1 text-[10.5px]" :class="tier.featured ? 'text-white/35' : 'text-ink-900/35'">
            Hover or tap any feature for details
          </p>

          <div class="mt-4 h-px w-full" :class="tier.featured ? 'bg-white/10' : 'bg-ink-900/8'" />

          <ul class="mt-4 flex-1 space-y-2.5">
            <PlanFeature
              v-for="feature in tier.features"
              :key="feature.label"
              :label="feature.label"
              :explanation="feature.explanation"
              :inverted="tier.featured"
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
