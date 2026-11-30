<script setup lang="ts">
import { BadgeCheck, CircleDollarSign, MapPin } from 'lucide-vue-next'

const benefits = [
  {
    icon: CircleDollarSign,
    title: 'Prices providers publish',
    body: 'See the base price, included weight and extra-kilogram fee before you commit.',
    tone: 'accent' as const,
  },
  {
    icon: MapPin,
    title: 'Pickup, or drop off',
    body: 'Choose a door collection or a provider hub where that option is available.',
    tone: 'brand' as const,
  },
  {
    icon: BadgeCheck,
    title: 'A record you can follow',
    body: 'Every request gets a tracking code and a timeline the provider updates.',
    tone: 'success' as const,
  },
]
</script>

<template>
  <section class="border-y border-ink-900/8 bg-canvas">
    <div class="mx-auto grid max-w-[1200px] gap-3 px-5 py-6 sm:grid-cols-3 sm:px-8 sm:py-7">
      <article
        v-for="benefit in benefits"
        :key="benefit.title"
        class="flex items-start gap-3 rounded-2xl border border-ink-900/8 bg-surface p-4 shadow-sm sm:p-5"
      >
        <IconTile :tone="benefit.tone" rounded="xl" size="sm">
          <component :is="benefit.icon" :size="16" />
        </IconTile>
        <div>
          <h2 class="text-[13px] font-semibold">{{ benefit.title }}</h2>
          <p class="mt-1 text-[12px] leading-relaxed text-ink-900/65">{{ benefit.body }}</p>
        </div>
      </article>
    </div>
  </section>
</template>
