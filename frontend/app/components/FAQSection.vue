<script setup lang="ts">
import { ArrowRight, ChevronDown } from 'lucide-vue-next'
import { FAQ_CATEGORIES, HOME_FAQ_QUESTIONS } from '~/utils/faq'

const allItems = FAQ_CATEGORIES.flatMap((category) => category.items)
const faqs = HOME_FAQ_QUESTIONS.map((question) => allItems.find((item) => item.question === question)).filter(
  (item): item is { question: string; answer: string } => Boolean(item),
)
</script>

<template>
  <section id="faq" class="scroll-mt-24 border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto max-w-[920px] px-5 py-20 sm:px-8 sm:py-24">
      <div class="mb-9">
        <SectionHeading eyebrow="Good to know" title="Straight answers, before you send." align="center" />
      </div>

      <div class="site-panel overflow-hidden rounded-3xl border px-5 sm:px-7">
        <details
          v-for="(faq, index) in faqs"
          :key="faq.question"
          name="shipper-faq"
          class="group border-b border-ink-900/8 py-1 last:border-0"
          :open="index === 0"
        >
          <summary class="flex cursor-pointer list-none items-start justify-between gap-4 py-4 text-[14px] font-semibold text-ink-900 transition marker:hidden hover:text-accent-700 [&::-webkit-details-marker]:hidden dark:hover:text-accent-400">
            {{ faq.question }}
            <ChevronDown :size="16" class="mt-0.5 shrink-0 text-ink-900/40 transition group-open:rotate-180" />
          </summary>
          <p class="max-w-[740px] pr-8 pb-5 text-[13px] leading-[1.75] text-ink-900/65">
            {{ faq.answer }}
          </p>
        </details>
      </div>

      <div class="mt-6 flex flex-wrap items-center justify-center gap-3">
        <AppButton to="/faq" variant="secondary">
          Read all FAQs
          <ArrowRight :size="14" />
        </AppButton>
        <NuxtLink
          to="/for-logistics-businesses"
          class="text-[12.5px] font-semibold text-brand-700 hover:text-brand-600 dark:text-brand-200"
        >
          Questions about running a logistics business?
        </NuxtLink>
      </div>
    </div>
  </section>
</template>
