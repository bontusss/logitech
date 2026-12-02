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
    answer: 'Follow every step on BOL: picked up, on the way, arrived. You’ll get a notification at each step, and the person receiving gets the same updates once you add their number.',
  },
  {
    question: 'What if my goods get lost or damaged?',
    answer: 'The logistics company carrying your goods is responsible for them. BOL gives you a record of every step and a direct line to the company, so you can sort it out with them quickly.',
  },
  {
    question: 'How do I pay?',
    answer: 'During our early testing, you pay the logistics company directly. Soon you’ll pay on BOL when you book, and choose who pays: you, or the person receiving. If the person receiving pays, they pay before the goods are picked up. No cash and no transfers to anyone’s personal account.',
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
  <section id="faq" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto max-w-[920px] px-5 py-20 sm:px-8 sm:py-24">
      <div class="mb-9">
        <SectionHeading eyebrow="FAQs" title="A few quick answers" align="center" />
      </div>

      <div class="site-panel overflow-hidden rounded-3xl border px-5 sm:px-7">
        <details
          v-for="(faq, index) in faqs"
          :key="faq.question"
          name="home-faq"
          class="group border-b border-ink-900/8 py-1 last:border-0"
          :open="index === 0"
        >
          <summary
            class="flex cursor-pointer list-none items-start justify-between gap-4 py-4 text-[15px] font-semibold text-ink-900 transition marker:hidden hover:text-accent-700 [&::-webkit-details-marker]:hidden dark:hover:text-accent-400"
          >
            {{ faq.question }}
            <ChevronDown :size="16" class="mt-0.5 shrink-0 text-ink-900/40 transition group-open:rotate-180" />
          </summary>
          <p class="max-w-[740px] pr-8 pb-5 text-[14px] leading-[1.75] text-ink-900/65">
            {{ faq.answer }}
          </p>
        </details>
      </div>

      <div class="mt-6 flex justify-center">
        <NuxtLink
          to="/for-logistics-businesses#provider-faq"
          class="inline-flex items-center gap-1.5 text-[13px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200"
        >
          Run a logistics company? See your questions
          <ArrowRight :size="13" />
        </NuxtLink>
      </div>
    </div>
  </section>
</template>
