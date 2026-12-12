<script setup lang="ts">
import { ArrowRight, ChevronDown } from 'lucide-vue-next'

const faqs = [
  {
    question: 'How much will it cost to send my goods?',
    answer: 'It depends on where it’s going, how big it is and who carries it. Type in your route and you’ll see the price before you book. No surprises when you hand it over.',
  },
  {
    question: 'Who carries my goods?',
    answer: 'Logistics companies we’ve checked. Every company on BOL is CAC-registered and approved by us before it can take bookings. You see their name, price and delivery time before you choose.',
  },
  {
    question: 'How will I know where my goods are?',
    answer: 'You’ll get updated at each step: picked up, on the way, delivered. Updates come to you by email, on your BOL dashboard and as notifications on your phone. Share the tracking link with your customer on WhatsApp so they can follow it too.',
  },
  {
    question: 'What if my goods get lost or damaged?',
    answer: 'The logistics company carrying your goods is responsible for them. BOL gives you a record of every step and a direct line to the company, so you can sort it out with them quickly.',
  },
  {
    question: 'How do I pay?',
    answer: 'On BOL, when you book. You choose who pays: you, or the person receiving. If the person receiving pays, they pay before the goods are picked up. No cash and no transfers to anyone’s personal account.',
  },
  {
    question: 'Can someone pick it up from my shop?',
    answer: 'Yes, most companies on BOL pick up from your shop, home or office. Those that don’t are marked Drop-off. You still book and pay on BOL, then take it to their office with your booking code.',
  },
  {
    question: 'Can I send for someone else, or from abroad?',
    answer: 'Yes. You can send for someone else, have goods picked up from a seller and brought to you, or arrange a delivery in Nigeria while you’re abroad. Whoever is sending or receiving gets the updates.',
  },
  {
    question: 'Where do you deliver?',
    answer: 'Within cities, between cities and across states. If we don’t cover your route yet, leave your WhatsApp and we’ll find you a company.',
  },
]
</script>

<template>
  <section id="faq" class="scroll-mt-24 bg-canvas">
    <div class="mx-auto max-w-[920px] px-5 py-20 sm:px-8 sm:py-24">
      <h2 class="display mb-9 text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
        Questions shop owners ask us.
      </h2>

      <div class="overflow-hidden border-y border-ink-900/12 px-0">
        <details
          v-for="(faq, index) in faqs"
          :key="faq.question"
          name="home-faq"
          class="group border-b border-ink-900/12 last:border-0"
          :open="index === 0"
        >
          <summary
            class="flex min-h-14 cursor-pointer list-none items-center justify-between gap-4 py-4 text-[16px] font-semibold text-ink-900 transition marker:hidden hover:text-brand-700 [&::-webkit-details-marker]:hidden dark:hover:text-brand-200"
          >
            {{ faq.question }}
            <ChevronDown :size="16" class="mt-0.5 shrink-0 text-ink-900/40 transition group-open:rotate-180" />
          </summary>
          <p class="max-w-[68ch] pr-8 pb-5 text-[15.5px] leading-[1.7] text-ink-900/70">
            {{ faq.answer }}
          </p>
        </details>
      </div>

      <div class="mt-6">
        <NuxtLink
          to="/for-logistics-businesses#provider-faq"
          class="inline-flex min-h-11 items-center gap-1.5 text-[14px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200"
        >
          Run a logistics company? See your questions
          <ArrowRight :size="14" />
        </NuxtLink>
      </div>
    </div>
  </section>
</template>
