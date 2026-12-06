<script setup lang="ts">
import { BadgeCheck, CircleDollarSign, MapPinned } from 'lucide-vue-next'

const cards = [
  {
    icon: CircleDollarSign,
    title: 'Know the price first.',
    body: 'See which logistics companies go to your customer’s city, and what each one charges.',
    tone: 'accent' as const,
  },
  {
    icon: MapPinned,
    title: 'Track it till it reaches.',
    body: 'Picked up, on the way, delivered. Your customer can see it too.',
    tone: 'success' as const,
  },
  {
    icon: BadgeCheck,
    title: 'Know who is carrying your goods.',
    body: 'Every company on BOL is registered and checked by us. Read what other people say about them before you book.',
    tone: 'brand' as const,
  },
]
</script>

<template>
  <section class="border-t border-ink-900/10 bg-surface">
    <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 sm:py-20">
      <SectionHeading title="Here’s what changes with BOL." align="center" />
    <div v-reveal class="mt-10 grid gap-3 sm:grid-cols-3">
      <article
        v-for="(card, index) in cards"
        :key="card.title"
        :style="{ '--d': `${index * 0.12}s` }"
        class="m-rise site-card rounded-2xl border p-6 max-sm:text-center"
      >
        <IconTile :tone="card.tone" class="max-sm:mx-auto">
          <component :is="card.icon" :size="18" />
        </IconTile>
        <h2 class="mt-5 text-[18px] font-semibold tracking-[-0.02em]">{{ card.title }}</h2>
        <p class="mt-2 text-[14px] leading-[1.7] text-ink-900/65">{{ card.body }}</p>
      </article>
    </div>
    </div>
  </section>
</template>
