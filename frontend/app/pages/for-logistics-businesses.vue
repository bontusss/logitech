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
  Sparkles,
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

// Update by hand until the backend can count founding partners by itself.
const foundingSpots = 20
const foundingTaken = 0
const spotsLeft = foundingSpots - foundingTaken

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
    tone: 'accent' as const,
  },
  {
    icon: BookOpen,
    title: 'No more pen and paper.',
    body: 'Every booking already has the sender, the receiver and what’s being sent. Nothing lives only in a book or in someone’s head.',
    tone: 'brand' as const,
  },
  {
    icon: MapPinned,
    title: 'Stop calling your riders to ask “has it reached?”',
    body: 'Your riders update every parcel from their phone, so you can see when it’s picked up, when it’s on the way, and when it has reached.',
    tone: 'success' as const,
  },
  {
    icon: Smartphone,
    title: 'See your whole business from your phone.',
    body: 'Bookings, riders and money in one place, wherever you are.',
    tone: 'brand' as const,
  },
  {
    icon: Wallet,
    title: 'Know where your money is.',
    body: 'See how much came in and how much went out, without digging through receipts.',
    tone: 'accent' as const,
  },
]

const steps = [
  { icon: RouteIcon, title: 'Put your routes and prices on BOL', tone: 'brand' as const },
  { icon: CircleDollarSign, title: 'Businesses book you and pay on BOL', tone: 'accent' as const },
  { icon: Wallet, title: 'Deliver, and your money comes to your bank account', tone: 'success' as const },
]

const deal = [
  { big: '0%', text: 'No commission for your first 3 months, counted from your first booking.' },
  { big: '10%', text: 'For the rest of your first year.' },
  { big: '12%', text: 'For as long as you stay with BOL. Everyone else pays 15%.' },
]

const perks = [
  'Founding partners show first on their routes.',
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
    answer: 'It’s free to join. BOL takes 15% of each booking it brings you. Founding partners pay nothing for their first 3 months.',
    link: { to: '#founding', label: 'Become a founding partner' },
  },
  {
    question: 'How do I get paid?',
    answer: 'Customers pay on BOL when they book. Your money is paid into your bank account every evening at 6pm.',
  },
  {
    question: 'Can I still take walk-in customers?',
    answer: 'Yes. Keep them. You also get your own BOL booking page to share, so your regular customers can book you directly.',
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
    <section id="top" class="marketing-hero relative overflow-hidden">
      <div aria-hidden="true" class="pointer-events-none absolute inset-0 grid-paper opacity-50 [mask-image:linear-gradient(to_bottom,black,transparent_90%)] dark:opacity-30" />
      <div aria-hidden="true" class="absolute -top-56 right-[-8rem] h-[560px] w-[560px] rounded-full bg-accent-500/15 blur-[120px]" />

      <div class="relative mx-auto max-w-[1200px] px-5 pt-10 pb-14 sm:px-8 sm:pt-16 lg:pt-20 lg:pb-20">
        <div class="grid grid-cols-1 items-center gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.02fr)]">
          <div class="max-w-[620px] max-sm:text-center">
            <SectionEyebrow label="For logistics businesses" class="max-sm:mx-auto max-sm:flex max-sm:w-fit" />
            <h1 class="mt-5 text-[clamp(2.3rem,5.4vw,4.2rem)] leading-[1] font-semibold tracking-[-0.05em] text-balance">
              Get more customers for your logistics business.
              <span class="block text-accent-600 dark:text-accent-400">Make more money.</span>
            </h1>
            <p class="mt-5 max-w-[540px] text-[16px] leading-[1.7] text-ink-900/65 sm:text-[17px]">
              Businesses that need to send goods can find you on BOL, see your price and book you. It’s free to join.
            </p>

            <div class="mt-7 flex flex-col gap-2.5 sm:flex-row">
              <AppButton to="/register?mode=company" size="lg" class="max-sm:w-full">
                Sign up your business for free
                <ArrowRight :size="16" />
              </AppButton>
              <AppButton :to="whatsappHref" variant="secondary" size="lg" class="max-sm:w-full">
                <MessageCircle :size="16" />
                Talk to us on WhatsApp
              </AppButton>
            </div>

            <a
              href="#founding"
              class="mt-5 inline-flex items-center gap-2 rounded-full border border-accent-500/30 bg-accent-50 px-3.5 py-2 text-[12.5px] font-semibold text-accent-800 transition hover:border-accent-500/60 dark:bg-accent-400/10 dark:text-accent-200"
            >
              <Sparkles :size="14" />
              {{ spotsLeft }} of {{ foundingSpots }} founding partner spots left in Abia
              <ArrowRight :size="13" />
            </a>
          </div>

          <ProductShot
            src="/screenshots/provider-dashboard.jpg"
            alt="BOL provider overview showing bookings and money"
            url="bolapp.ng/dashboard"
            class="lg:translate-y-2"
          />
        </div>
      </div>
    </section>

    <!-- Life today -->
    <section class="relative overflow-hidden bg-ink-950 text-white">
      <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-30" />
      <div class="relative mx-auto max-w-[1200px] px-5 py-14 sm:px-8 sm:py-16">
        <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1fr)_auto]">
          <div>
            <SectionEyebrow label="Does this sound familiar?" tone="light" class="max-sm:mx-auto max-sm:flex max-sm:w-fit" />
            <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance text-white max-sm:text-center">
              This is how most logistics businesses run today.
            </h2>
            <ul v-reveal class="mt-6 grid gap-3">
              <li
                v-for="(line, index) in lifeToday"
                :key="line.text"
                :style="{ '--d': `${index * 0.15}s` }"
                class="m-rise flex items-start gap-3 rounded-2xl border border-white/10 bg-white/[0.04] p-5"
              >
                <span class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-accent-500/15 text-accent-300">
                  <component :is="line.icon" :size="17" />
                </span>
                <p class="text-[16px] leading-[1.6] text-white/80">{{ line.text }}</p>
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
    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 sm:py-20">
        <SectionHeading title="With BOL, customers who have never walked past your office can find you and book you." align="center" />
        <div v-reveal class="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-6">
          <article
            v-for="(card, index) in cards"
            :key="card.title"
            :style="{ '--d': `${index * 0.12}s` }"
            class="m-rise site-card rounded-2xl border p-6 max-sm:text-center lg:col-span-2"
            :class="index === 3 ? 'lg:col-start-2' : ''"
          >
            <IconTile :tone="card.tone" class="max-sm:mx-auto">
              <component :is="card.icon" :size="18" />
            </IconTile>
            <h3 class="mt-5 text-[18px] font-semibold tracking-[-0.02em]">{{ card.title }}</h3>
            <p class="mt-2 text-[14px] leading-[1.7] text-ink-900/65">{{ card.body }}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- How it works -->
    <section id="how-it-works" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
        <SectionHeading eyebrow="How it works" title="Get booked in three steps." align="center" />
        <ol class="mt-10 grid gap-3 sm:grid-cols-3">
          <li
            v-for="(step, index) in steps"
            v-reveal
            :key="step.title"
            :style="{ '--d': `${index * 0.15}s` }"
            class="m-rise site-card relative flex flex-col rounded-2xl border p-6 max-sm:text-center"
          >
            <LogisticsStepPreview :step="(index + 1) as 1 | 2 | 3" class="max-sm:order-last max-sm:mt-5 max-sm:mb-0" />
            <div class="flex items-center justify-between max-sm:flex-col max-sm:gap-3">
              <IconTile :tone="step.tone" class="max-sm:hidden">
                <component :is="step.icon" :size="18" />
              </IconTile>
              <span class="rounded-full border border-ink-900/10 bg-canvas px-2.5 py-1 text-[11px] font-semibold tracking-[0.12em] text-ink-900/50">
                0{{ index + 1 }}
              </span>
            </div>
            <h3 class="mt-5 text-[17px] leading-[1.4] font-semibold tracking-[-0.02em] max-sm:mt-3">{{ step.title }}</h3>
            <span
              v-if="index < steps.length - 1"
              class="absolute top-1/2 -right-3 z-10 hidden size-6 -translate-y-1/2 items-center justify-center rounded-full border border-ink-900/10 bg-surface text-accent-600 shadow-sm sm:flex dark:text-accent-400"
            >
              <ArrowRight :size="13" />
            </span>
          </li>
        </ol>

        <div class="mt-8 flex justify-center">
          <AppButton to="/register?mode=company" size="lg" class="max-sm:w-full">
            Sign up your business for free
            <ArrowRight :size="15" />
          </AppButton>
        </div>
      </div>
    </section>

    <!-- FAQ -->
    <section id="provider-faq" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto max-w-[920px] px-5 py-20 sm:px-8 sm:py-24">
        <div class="mb-9">
          <SectionHeading eyebrow="FAQs" title="Questions logistics businesses ask" align="center" />
        </div>
        <div class="site-panel overflow-hidden rounded-3xl border px-5 sm:px-7">
          <details
            v-for="(faq, index) in faqs"
            :key="faq.question"
            name="provider-faq"
            class="group border-b border-ink-900/8 py-1 last:border-0"
            :open="index === 0"
          >
            <summary class="flex cursor-pointer list-none items-start justify-between gap-4 py-4 text-[15px] font-semibold text-ink-900 transition marker:hidden hover:text-accent-700 [&::-webkit-details-marker]:hidden dark:hover:text-accent-400">
              {{ faq.question }}
              <ChevronDown :size="16" class="mt-0.5 shrink-0 text-ink-900/40 transition group-open:rotate-180" />
            </summary>
            <div class="max-w-[740px] pr-8 pb-5 text-[14px] leading-[1.75] text-ink-900/65">
              <p>{{ faq.answer }}</p>
              <a v-if="faq.link" :href="faq.link.to" class="mt-2 inline-flex items-center gap-1 font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-400">
                {{ faq.link.label }}
                <ArrowRight :size="13" />
              </a>
            </div>
          </details>
        </div>

        <div class="mt-6 flex justify-center">
          <NuxtLink
            to="/#faq"
            class="inline-flex items-center gap-1.5 text-[13px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200"
          >
            Sending goods? See sender questions
            <ArrowRight :size="13" />
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- Founding partners (shareable: /for-logistics-businesses#founding) -->
    <section id="founding" class="scroll-mt-20 bg-canvas px-5 pb-20 sm:px-8 sm:pb-24">
      <div class="relative mx-auto max-w-[1200px] overflow-hidden rounded-[1.6rem] bg-gradient-to-br from-[#123560] via-[#0b1f44] to-[#07162f] px-6 py-12 text-white ring-1 ring-white/10 sm:px-10 sm:py-16">
        <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-50" />
        <div aria-hidden="true" class="absolute -top-32 right-[-4rem] h-[380px] w-[380px] rounded-full bg-accent-500/25 blur-[100px]" />
        <div aria-hidden="true" class="absolute -bottom-32 left-[-4rem] h-[340px] w-[340px] rounded-full bg-brand-400/20 blur-[100px]" />
        <div class="relative">
          <div class="text-center">
            <span class="inline-flex items-center gap-1.5 rounded-full bg-accent-500 px-3 py-1.5 text-[12px] font-bold text-white shadow-lg shadow-accent-500/25">
              <BadgeCheck :size="14" />
              {{ spotsLeft }} of {{ foundingSpots }} spots left
            </span>
            <h2 class="mx-auto mt-5 max-w-[720px] text-[clamp(1.9rem,4vw,2.8rem)] leading-[1.06] font-semibold tracking-[-0.045em] text-balance">
              Be one of the first 20 logistics businesses on BOL in Abia.
            </h2>
          </div>

          <div v-reveal class="mx-auto mt-8 grid max-w-[900px] gap-3 sm:grid-cols-3">
            <div
              v-for="(item, index) in deal"
              :key="item.big"
              :style="{ '--d': `${index * 0.12}s` }"
              class="m-rise rounded-2xl border border-white/10 bg-white/[0.06] p-5 text-center"
            >
              <p class="text-[34px] leading-none font-semibold tracking-[-0.04em] text-accent-300">{{ item.big }}</p>
              <p class="mt-2.5 text-[14px] leading-[1.55] text-white/75">{{ item.text }}</p>
            </div>
          </div>

          <ul class="mx-auto mt-5 grid max-w-[900px] gap-2 sm:grid-cols-2">
            <li v-for="perk in perks" :key="perk" class="flex items-start gap-2 text-[14px] leading-[1.55] text-white/80">
              <BadgeCheck :size="16" class="mt-0.5 shrink-0 text-accent-300" />
              {{ perk }}
            </li>
          </ul>

          <div class="mx-auto mt-6 max-w-[900px] rounded-2xl border border-white/10 bg-white/[0.04] p-5">
            <p class="text-[13px] font-semibold text-white">To keep the deal and the badge:</p>
            <ul class="mt-2 space-y-1.5">
              <li v-for="rule in keepBadge" :key="rule" class="text-[13px] leading-[1.6] text-white/70">
                • {{ rule }}
              </li>
            </ul>
            <NuxtLink to="/terms#founding-partners" class="mt-3 inline-flex items-center gap-1 text-[13px] font-semibold text-accent-300 hover:text-accent-200">
              Read the full founding partner rules
              <ArrowRight :size="13" />
            </NuxtLink>
          </div>

          <div class="mt-8 flex flex-col justify-center gap-2.5 sm:flex-row">
            <AppButton to="/register?mode=company&founding=1" size="lg" class="max-sm:w-full">
              Sign up your business for free
              <ArrowRight :size="15" />
            </AppButton>
            <AppButton :to="whatsappHref" variant="outline-light" size="lg" class="max-sm:w-full">
              <MessageCircle :size="15" />
              Talk to us on WhatsApp
            </AppButton>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
