<script setup lang="ts">
import {
  ArrowRight,
  BadgeCheck,
  BookOpen,
  ChevronDown,
  CircleDollarSign,
  Footprints,
  MapPinned,
  MessageCircle,
  NotebookPen,
  PhoneCall,
  Route as RouteIcon,
  Smartphone,
  Store,
  Users,
  Wallet,
} from 'lucide-vue-next'

const { whatsappHref } = useSiteConfig()

useSeoMeta({
  title: 'Get more customers for your logistics business',
  description:
    'Businesses that need to send goods can find you on BOL, see your price and book you. Free to join. The first 20 logistics businesses in Abia get the founding partner deal.',
  ogTitle: 'Get more customers for your logistics business. Make more money.',
  ogDescription: 'Be one of the first 20 logistics businesses on BOL in Abia.',
})

const riderUpdates = [
  { title: 'New booking request', text: 'Ada’s Closet wants a pickup at Ariaria. Confirm?', time: 'now' },
  { title: 'Booking confirmed', text: 'Aba to Port Harcourt, 1 large parcel.', time: 'now' },
  { title: 'Payment made', text: 'Ada’s Closet paid ₦4,500 on BOL.', time: 'now' },
  { title: 'New booking request', text: 'Nkem Foods wants a pickup in Umuahia. Confirm?', time: 'now' },
  { title: 'Delivered', text: 'Ada’s Closet’s customer has the parcel.', time: 'now' },
  { title: 'Money sent', text: '₦4,500 is on its way to your bank.', time: 'now' },
]

const lifeToday = [
  { icon: Footprints, text: 'Most of your customers are people who walk in, or people someone sent to you.' },
  { icon: NotebookPen, text: 'Everything is in books, on paper, or in one person’s head. When that person is not around, nobody can find anything.' },
  { icon: Store, text: 'If you’re not in the office, you don’t really know what’s going on.' },
  { icon: PhoneCall, text: 'You call your riders all day: “Where are you? Have you picked it up? Has it reached?”' },
]

const cards = [
  {
    icon: Users,
    title: 'Get customers beyond the ones who walk in.',
    body: 'Businesses that need to send goods to places you already go can find you on BOL, see your price and book you.',
  },
  {
    icon: BookOpen,
    title: 'No more pen and paper.',
    body: 'Every booking already has the sender, the receiver and what’s being sent. Nothing lives only in a book or in someone’s head.',
  },
  {
    icon: MapPinned,
    title: 'Stop calling your riders to ask “has it reached?”',
    body: 'Your riders update every parcel from their phone, so you can see when it’s picked up, when it’s on the way, and when it has reached.',
  },
  {
    icon: Smartphone,
    title: 'See your whole business from your phone.',
    body: 'Bookings, riders and money in one place, wherever you are.',
  },
  {
    icon: Wallet,
    title: 'Know where your money is.',
    body: 'See how much came in and how much went out, without digging through receipts.',
  },
]

const steps = [
  { icon: RouteIcon, title: 'Put your routes and prices on BOL' },
  { icon: CircleDollarSign, title: 'Businesses book you and pay on BOL' },
  { icon: Wallet, title: 'Deliver, and your money comes to your bank account' },
]

const freePlan = [
  'Businesses find you on BOL and book you',
  'Your own booking page, for up to 100 bookings a month from your own customers',
  'Up to 5 riders, updating every parcel from their phone',
  '2 branches and 2 staff logins',
  'Chat with the customer on every delivery',
  'Your bookings and payments in one place',
]

const commission = [
  { value: '0%', text: 'commission on your own customers' },
  { value: '15%', text: 'commission, only when BOL brings the customer' },
]

const businessPlan = [
  'No limit on bookings from your own customers',
  'Book your walk-in customers and track their goods too',
  'As many riders as you have',
  'Up to 4 branches',
  'More staff logins, and you choose what each person can see',
  'Your customer list, and reports on your best routes',
]

const perks = [
  'You show first on the routes you cover.',
  'A founding partner badge on your BOL profile.',
]

const keepBadge = [
  'Keep taking bookings on BOL.',
  'Charge the price you show. If it needs to change, change it on BOL.',
  'Don’t take BOL customers off BOL.',
]

const faqs: { question: string, answer: string, link?: { to: string, label: string } }[] = [
  {
    question: 'How much does it cost?',
    answer: 'It’s free to join. BOL takes 15% of each booking it brings you, and nothing when your own customers book on your own link. Founding partners pay 10% in their first year, then 12%. If you need more, the Business plan is ₦15,000 a month for your whole company.',
    link: { to: '#pricing', label: 'See the pricing' },
  },
  {
    question: 'How do I get paid?',
    answer: 'Customers pay on BOL when they book. Your money is paid into your bank account every evening at 6pm.',
  },
  {
    question: 'Can I still take walk-in customers?',
    answer: 'Yes. Keep them. You also get your own BOL booking page to share, so your regular customers can book you directly. BOL takes no commission on those bookings.',
  },
  {
    question: 'How are my prices shown?',
    answer: 'You set the price for each route you go. Customers see exactly that price before they book, next to the other companies that go the same way.',
  },
  {
    question: 'What if the price needs to change when I see the goods?',
    answer: 'Change it on BOL. The customer sees the new price and accepts it before you carry on. Never ask for extra money outside BOL.',
  },
  {
    question: 'Do I need a computer?',
    answer: 'No. You, your staff and your riders can do everything from your phones.',
  },
  {
    question: 'Who can join?',
    answer: 'Registered logistics businesses. We check your details before you can take bookings.',
  },
]
</script>

<template>
  <div>
    <!-- Hero -->
    <section id="top" class="marketing-hero">
      <div class="mx-auto max-w-[1200px] px-5 pt-10 pb-16 sm:px-8 sm:pt-14 lg:pb-24">
        <div class="grid grid-cols-1 items-start gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.9fr)]">
          <div>
            <h1 class="display reveal reveal-1 text-[clamp(2.4rem,5.2vw,4rem)] text-ink-900">
              Get more customers for your logistics business.
              <span class="relative inline-block whitespace-nowrap">
                Make more money.
                <svg
                  class="absolute -bottom-[0.08em] left-0 h-[0.22em] w-full text-accent-500"
                  viewBox="0 0 300 16"
                  preserveAspectRatio="none"
                  aria-hidden="true"
                >
                  <path d="M3 11C62 4 196 2 297 7" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" />
                </svg>
              </span>
            </h1>
            <p class="mt-5 max-w-[50ch] text-[17px] leading-[1.6] text-ink-900/70 text-pretty">
              Businesses that need to send goods can find you on BOL, see your price and book you. It’s free to join.
            </p>

            <div class="mt-7 flex flex-col gap-2.5 sm:flex-row">
              <AppButton to="/register?mode=company" size="lg" class="max-sm:w-full">
                Start for free
                <ArrowRight :size="16" />
              </AppButton>
              <AppButton :to="whatsappHref" variant="secondary" size="lg" class="max-sm:w-full">
                <MessageCircle :size="16" />
                Talk to us on WhatsApp
              </AppButton>
            </div>

            <a
              href="#founding"
              class="mt-5 inline-flex min-h-11 items-center gap-1.5 text-[14px] font-semibold text-brand-700 underline decoration-accent-500 decoration-2 underline-offset-4 hover:text-brand-600 dark:text-brand-200"
            >
              Only 20 founding partner spots in Abia
              <ArrowRight :size="14" />
            </a>
          </div>

          <div class="w-full lg:max-w-[540px] lg:justify-self-end">
            <!-- The rider getting bookings, with his notifications coming out of his phone -->
            <LogisticsRiderHero :updates="riderUpdates" />
          </div>
        </div>
      </div>
    </section>

    <!-- Who supports BOL -->
    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-8 sm:px-8 sm:py-9">
        <SupportedBy />
      </div>
    </section>

    <!-- Life today -->
    <section class="bg-ink-950 text-white">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 sm:py-20">
        <div class="grid items-center gap-12 lg:grid-cols-[minmax(0,1fr)_auto]">
          <div>
            <h2 class="display max-w-[26ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-white">
              This is how most logistics businesses run today.
            </h2>
            <ul class="mt-8 grid gap-5">
              <li v-for="line in lifeToday" :key="line.text" class="flex items-start gap-3.5">
                <component :is="line.icon" :size="18" class="mt-0.5 shrink-0 text-white/40" />
                <p class="max-w-[52ch] text-[16px] leading-[1.55] text-white/80">{{ line.text }}</p>
              </li>
            </ul>
          </div>
          <div class="flex justify-center lg:pr-4">
            <LogisticsChatIllustration />
          </div>
        </div>
      </div>
    </section>

    <!-- What changes -->
    <section class="bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="grid gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] lg:gap-16">
          <div>
            <h2 class="display max-w-[22ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
              Customers who have never walked past your office can find you and book you.
            </h2>
            <p class="mt-5 max-w-[46ch] text-[17px] leading-[1.6] text-ink-900/70 text-pretty">
              {{ cards[0]!.body }}
            </p>
          </div>

          <div class="grid content-start gap-x-8 gap-y-10 sm:grid-cols-2">
            <article v-for="card in cards.slice(1)" :key="card.title">
              <component :is="card.icon" :size="19" class="text-accent-600 dark:text-accent-400" />
              <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-ink-900">
                {{ card.title }}
              </h3>
              <p class="mt-2 text-[15px] leading-[1.65] text-ink-900/70 text-pretty">
                {{ card.body }}
              </p>
            </article>
          </div>
        </div>
      </div>
    </section>

    <!-- How it works -->
    <section id="how-it-works" class="scroll-mt-24 bg-canvas">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <h2 class="display text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
          Get booked in three steps.
        </h2>
        <ol class="mt-12 grid gap-10 sm:grid-cols-3">
          <li v-for="(step, index) in steps" :key="step.title">
            <LogisticsStepPreview :step="(index + 1) as 1 | 2 | 3" />
            <h3 class="mt-5 flex items-start gap-3 text-[17px] leading-[1.4] font-semibold text-ink-900">
              <span class="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-accent-500 text-[18px] font-extrabold text-ink-950">{{ index + 1 }}</span>
              <span class="pt-1.5">{{ step.title }}</span>
            </h3>
          </li>
        </ol>

        <div class="mt-12">
          <AppButton to="/register?mode=company" size="lg" class="max-sm:w-full">
            Start for free
            <ArrowRight :size="15" />
          </AppButton>
        </div>
      </div>
    </section>

    <!-- Pricing. Founding deal is shareable: /for-logistics-businesses#founding -->
    <section id="pricing" class="scroll-mt-20 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <h2 class="display max-w-[22ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
          Start free. Pay for more only when you need it.
        </h2>
        <p class="mt-4 max-w-[60ch] text-[16.5px] leading-[1.6] text-ink-900/70 text-pretty">
          Zero commission on your own customers. We take 15% only when BOL brings you a new one.
        </p>

        <div class="mt-12 grid gap-5 lg:grid-cols-2">
          <div class="flex flex-col rounded-[18px] border border-ink-900/12 bg-canvas px-6 py-8 sm:px-9 sm:py-10">
            <h3 class="text-[18px] font-semibold text-ink-900">Free</h3>
            <p class="mt-1 text-[15px] leading-[1.55] text-ink-900/65">Get found, get booked, get paid.</p>
            <p class="mt-6 flex flex-wrap items-baseline gap-x-2.5">
              <span class="display text-[clamp(2.6rem,5vw,3.6rem)] leading-none text-ink-900 tabular-nums">₦0</span>
              <span class="text-[15px] text-ink-900/65">a month</span>
            </p>
            <dl class="mt-7 grid gap-3 rounded-[14px] bg-surface px-4 py-4 sm:px-5">
              <div v-for="rate in commission" :key="rate.value" class="flex items-baseline gap-3">
                <dt class="display w-[3.2rem] shrink-0 text-[24px] leading-none text-ink-900 tabular-nums">{{ rate.value }}</dt>
                <dd class="text-[15px] leading-[1.45] text-ink-900/80">{{ rate.text }}</dd>
              </div>
            </dl>
            <ul class="mt-7 mb-8 grid gap-3">
              <li v-for="item in freePlan" :key="item" class="flex items-start gap-2.5 text-[15px] leading-[1.55] text-ink-900/80">
                <BadgeCheck :size="17" class="mt-0.5 shrink-0 text-ink-900/55" />
                {{ item }}
              </li>
            </ul>
            <AppButton to="/register?mode=company" size="lg" class="mt-auto w-full sm:w-fit">
              Start for free
              <ArrowRight :size="15" />
            </AppButton>
          </div>

          <div class="flex flex-col rounded-[18px] border-2 border-ink-900 bg-surface px-6 py-8 sm:px-9 sm:py-10">
            <h3 class="text-[18px] font-semibold text-ink-900">Business</h3>
            <p class="mt-1 text-[15px] leading-[1.55] text-ink-900/65">Run the whole business on BOL.</p>
            <p class="mt-6 flex flex-wrap items-baseline gap-x-2.5">
              <span class="display text-[clamp(2.6rem,5vw,3.6rem)] leading-none text-ink-900 tabular-nums">₦15,000</span>
              <span class="text-[15px] text-ink-900/65">a month, for your whole company</span>
            </p>
            <dl class="mt-7 grid gap-3 rounded-[14px] bg-canvas px-4 py-4 sm:px-5">
              <div v-for="rate in commission" :key="rate.value" class="flex items-baseline gap-3">
                <dt class="display w-[3.2rem] shrink-0 text-[24px] leading-none text-ink-900 tabular-nums">{{ rate.value }}</dt>
                <dd class="text-[15px] leading-[1.45] text-ink-900/80">{{ rate.text }}</dd>
              </div>
            </dl>
            <p class="mt-7 text-[15px] font-semibold text-ink-900">Everything in Free, and:</p>
            <ul class="mt-3 mb-8 grid gap-3">
              <li v-for="item in businessPlan" :key="item" class="flex items-start gap-2.5 text-[15px] leading-[1.55] text-ink-900/80">
                <BadgeCheck :size="17" class="mt-0.5 shrink-0 text-ink-900/55" />
                {{ item }}
              </li>
            </ul>
            <AppButton to="/register?mode=company&plan=business" variant="secondary" size="lg" class="mt-auto w-full sm:w-fit">
              Get Business
              <ArrowRight :size="15" />
            </AppButton>
          </div>
        </div>

        <div class="mt-6 grid gap-x-12 gap-y-3 px-1 text-[15px] leading-[1.6] text-ink-900/70 md:grid-cols-2">
          <p><strong class="font-semibold text-ink-900">Your own customers</strong> are the ones who book on your own BOL link. You only pay the online payment charge.</p>
          <p><strong class="font-semibold text-ink-900">When BOL brings you a customer,</strong> we take our commission each time they book you for one year, even if they use your own link.</p>
        </div>

        <div id="founding" class="mt-10 scroll-mt-24 rounded-[18px] bg-ink-950 px-6 py-9 text-white sm:px-9 sm:py-11">
          <h3 class="display max-w-[26ch] text-[clamp(1.6rem,2.8vw,2.1rem)] text-white">
            Founding partners pay <span class="text-accent-400">10%</span>, not 15%.
          </h3>
          <p class="mt-3 max-w-[60ch] text-[16px] leading-[1.6] text-white/75 text-pretty">
            Only for the first 20 logistics companies in Abia. You pay 10% in your first year, then 12% for as long as you stay.
          </p>

          <div class="mt-9 grid gap-8 border-t border-white/15 pt-8 md:grid-cols-2 md:gap-6">
            <div>
              <p class="text-[15px] font-semibold text-white">Founding partners also get:</p>
              <ul class="mt-4 grid gap-3">
                <li v-for="perk in perks" :key="perk" class="flex items-start gap-2.5 text-[15px] leading-[1.55] text-white/80">
                  <BadgeCheck :size="17" class="mt-0.5 shrink-0 text-accent-400" />
                  {{ perk }}
                </li>
              </ul>
              <AppButton to="/register?mode=company&founding=1" size="lg" class="mt-7 max-sm:w-full">
                Become a founding partner
                <ArrowRight :size="15" />
              </AppButton>
            </div>
            <div>
              <p class="text-[15px] font-semibold text-white">To keep the deal and the badge:</p>
              <ul class="mt-4 grid gap-3">
                <li v-for="rule in keepBadge" :key="rule" class="flex items-start gap-2.5 text-[15px] leading-[1.55] text-white/70">
                  <span class="mt-[9px] size-1.5 shrink-0 rounded-[2px] bg-accent-500" />
                  {{ rule }}
                </li>
              </ul>
              <NuxtLink
                to="/terms#founding-partners"
                class="mt-3 inline-flex min-h-11 items-center gap-1 text-[14px] font-semibold text-accent-300 hover:text-accent-200"
              >
                Read the full founding partner rules
                <ArrowRight :size="14" />
              </NuxtLink>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- FAQ -->
    <section id="provider-faq" class="scroll-mt-24 bg-canvas">
      <div class="mx-auto max-w-[920px] px-5 py-20 sm:px-8 sm:py-24">
        <h2 class="display mb-9 text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
          Questions logistics businesses ask.
        </h2>
        <div class="border-y border-ink-900/12">
          <details
            v-for="(faq, index) in faqs"
            :key="faq.question"
            name="provider-faq"
            class="group border-b border-ink-900/12 last:border-0"
            :open="index === 0"
          >
            <summary class="flex min-h-14 cursor-pointer list-none items-center justify-between gap-4 py-4 text-[16px] font-semibold text-ink-900 transition marker:hidden hover:text-brand-700 [&::-webkit-details-marker]:hidden dark:hover:text-brand-200">
              {{ faq.question }}
              <ChevronDown :size="16" class="mt-0.5 shrink-0 text-ink-900/40 transition group-open:rotate-180" />
            </summary>
            <div class="max-w-[68ch] pr-8 pb-5 text-[15.5px] leading-[1.7] text-ink-900/70">
              <p>{{ faq.answer }}</p>
              <a v-if="faq.link" :href="faq.link.to" class="mt-2 inline-flex min-h-11 items-center gap-1 font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200">
                {{ faq.link.label }}
                <ArrowRight :size="14" />
              </a>
            </div>
          </details>
        </div>

        <div class="mt-9 flex flex-wrap items-center gap-x-6 gap-y-3">
          <AppButton to="/register?mode=company" size="lg" class="max-sm:w-full">
            Start for free
            <ArrowRight :size="15" />
          </AppButton>
          <NuxtLink
            to="/#faq"
            class="inline-flex min-h-11 items-center gap-1.5 text-[14px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200"
          >
            Sending goods? See sender questions
            <ArrowRight :size="14" />
          </NuxtLink>
        </div>
      </div>
    </section>
  </div>
</template>
