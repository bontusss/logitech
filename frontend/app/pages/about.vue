<script setup lang="ts">
import { ArrowRight, BadgeCheck } from 'lucide-vue-next'

useSeoMeta({
  title: 'About BOL',
  description:
    'BOL helps shop owners and online sellers find a logistics company, see the price first, and track their goods till they reach.',
  ogTitle: 'Sending goods shouldn’t be this stressful.',
  ogDescription:
    'BOL helps shop owners and online sellers find a logistics company, see the price first, and track their goods till they reach.',
})

const founders = [
  { name: 'Nnana George', role: 'Co-founder', initials: 'NG' },
  { name: 'Ukandu Ikwechegh', role: 'Co-founder', initials: 'UI' },
]
</script>

<template>
  <div>
    <section class="marketing-hero relative overflow-hidden">
      <div aria-hidden="true" class="pointer-events-none absolute inset-0">
        <div class="absolute inset-0 grid-paper opacity-45 [mask-image:linear-gradient(to_bottom,black,transparent_88%)] dark:opacity-30" />
        <div class="absolute -top-56 right-[-10rem] h-[520px] w-[520px] rounded-full bg-accent-500/12 blur-[130px]" />
      </div>
      <div class="relative mx-auto max-w-[820px] px-5 pt-14 pb-16 text-center sm:px-8 sm:pt-20 sm:pb-20">
        <SectionEyebrow label="About BOL" class="mx-auto" />
        <h1 class="mt-5 text-[clamp(2.4rem,5.5vw,4.2rem)] leading-[1] font-semibold tracking-[-0.05em] text-balance">
          Sending goods shouldn’t be
          <span class="text-accent-600 dark:text-accent-400">this stressful.</span>
        </h1>
        <p class="mx-auto mt-6 max-w-[620px] text-[17px] leading-[1.7] text-ink-900/65">
          BOL helps shop owners and online sellers find a logistics company, see the price first,
          and track their goods till they reach.
        </p>
      </div>
    </section>

    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[720px] px-5 py-16 sm:px-8 sm:py-20">
        <SectionEyebrow label="Why we started" />
        <div class="mt-6 space-y-5 text-[17px] leading-[1.8] text-ink-900/75">
          <p>
            A seller we met at a business bootcamp couldn’t leave the class, so she sent someone to
            pick up her goods, package them and take them to the park. Then that person stopped
            picking her calls. The logistics company wasn’t picking either. Her customer kept
            asking, “Has it reached?” And if anything happened to the goods, she was the one who
            would answer for it.
          </p>
          <p>
            Another seller, a mother running her shop on her own, wanted to send goods to Abuja.
            She had to leave her shop and go from one logistics office to another, asking who goes
            there and how much. After sending, she still had to keep calling to follow up.
          </p>
          <p>
            We heard this again and again. Then we spent time with logistics companies in Aba and
            saw their side too. They’re moving goods across cities every day, and most of that work
            is still done by hand. Even when they want to keep you updated, they don’t have an easy
            way to do it.
          </p>
        </div>
        <blockquote class="mt-8 rounded-2xl border-l-4 border-accent-500 bg-canvas px-6 py-5 text-[19px] leading-[1.6] font-semibold text-ink-900">
          Once the goods leave the shop, nobody can see them. So the customer calls the seller, the
          seller calls the company, and everyone is waiting on a phone call. That’s why we built BOL.
        </blockquote>
      </div>
    </section>

    <section class="border-t border-ink-900/10 bg-canvas">
      <div class="mx-auto grid max-w-[1000px] gap-4 px-5 py-16 sm:px-8 sm:py-20 md:grid-cols-2">
        <article class="site-card rounded-3xl border p-7">
          <SectionEyebrow label="What BOL does" />
          <p class="mt-5 text-[16px] leading-[1.75] text-ink-900/70">
            BOL brings the seller and the logistics company into one place. You see which companies
            go where you’re sending and what each one charges. Pick one, book it, and track it till
            it reaches. Your customer can track it too. The logistics company gets free tools to run
            their deliveries and keep you updated, so you always know where your goods are.
          </p>
        </article>
        <article class="site-card rounded-3xl border p-7">
          <SectionEyebrow label="How we check companies" />
          <div class="mt-5 flex items-start gap-3">
            <IconTile tone="success" size="sm" rounded="lg" class="shrink-0">
              <BadgeCheck :size="16" />
            </IconTile>
            <p class="text-[16px] leading-[1.75] text-ink-900/70">
              Every logistics company on BOL is a registered business. We check and approve each one
              before it can take bookings.
            </p>
          </div>
        </article>
      </div>
    </section>

    <section class="border-t border-ink-900/10 bg-surface">
      <div class="mx-auto max-w-[1000px] px-5 py-16 sm:px-8 sm:py-20">
        <div class="grid gap-10 md:grid-cols-2 md:items-start">
          <div class="max-md:text-center">
            <SectionEyebrow label="Who’s behind BOL" />
            <ul class="mt-6 space-y-3">
              <li
                v-for="founder in founders"
                :key="founder.name"
                class="flex items-center gap-4 rounded-2xl border border-ink-900/8 bg-canvas px-4 py-3.5 text-left dark:border-white/10"
              >
                <span class="flex size-11 shrink-0 items-center justify-center rounded-full bg-ink-900 text-[13px] font-bold text-surface">
                  {{ founder.initials }}
                </span>
                <span>
                  <span class="block text-[16px] font-semibold">{{ founder.name }}</span>
                  <span class="block text-[13px] text-ink-900/55">{{ founder.role }}</span>
                </span>
              </li>
            </ul>
          </div>
          <div class="max-md:text-center">
            <SectionEyebrow label="Where we are now" />
            <p class="mt-6 text-[16px] leading-[1.75] text-ink-900/70">
              We’re starting in Abia with our first businesses and logistics companies. New
              companies join every week.
            </p>
          </div>
        </div>
      </div>
    </section>

    <section class="bg-surface px-5 pb-20 sm:px-8 sm:pb-24">
      <div class="relative mx-auto max-w-[1000px] overflow-hidden rounded-[1.6rem] bg-gradient-to-br from-[#123560] via-[#0b1f44] to-[#07162f] px-6 py-12 text-center text-white ring-1 ring-white/10 sm:px-10 sm:py-14">
        <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-50" />
        <div aria-hidden="true" class="absolute -top-32 right-[-4rem] h-[340px] w-[340px] rounded-full bg-accent-500/25 blur-[100px]" />
        <div class="relative">
          <h2 class="text-[clamp(1.8rem,4vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.04em]">
            Do you have goods to send?
          </h2>
          <div class="mt-7 flex justify-center">
            <AppButton to="/#rate-search" size="lg" class="max-sm:w-full">
              Check price
              <ArrowRight :size="15" />
            </AppButton>
          </div>
          <NuxtLink
            to="/for-logistics-businesses"
            class="mt-5 inline-flex items-center gap-1.5 text-[13.5px] font-semibold text-accent-300 hover:text-accent-200"
          >
            Run a logistics company? List your company on BOL
            <ArrowRight :size="13" />
          </NuxtLink>
          <p class="mt-4 text-[13px] text-white/55">
            Have questions?
            <NuxtLink to="/#faq" class="font-semibold text-white/80 underline underline-offset-2 hover:text-white">See our FAQs</NuxtLink>
          </p>
        </div>
      </div>
    </section>
  </div>
</template>
