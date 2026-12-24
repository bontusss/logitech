<script setup lang="ts">
import { ArrowRight, MapPinned, Search, Truck } from 'lucide-vue-next'

const steps = [
  {
    icon: Search,
    title: 'Check the price',
    body: 'Type where it’s going and pick a size.',
  },
  {
    icon: Truck,
    title: 'Pick a company',
    body: 'See who offers pickup and drop-off, then compare prices.',
  },
  {
    icon: MapPinned,
    title: 'Book and track',
    body: 'Pay on BOL and track it till it reaches. Your customer can track it too.',
  },
]
</script>

<template>
  <section id="how-it-works" class="scroll-mt-24 bg-surface">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <h2 class="display max-w-[18ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
        Send it in three steps.
      </h2>

      <ol class="mt-12 grid gap-10 sm:grid-cols-3">
        <li v-for="(step, index) in steps" :key="step.title">
          <HomeStepPreview :step="(index + 1) as 1 | 2 | 3" />
          <h3 class="flex items-center gap-2 text-[17px] font-semibold tracking-[-0.01em] text-ink-900">
            <span class="flex size-7 shrink-0 items-center justify-center rounded-lg bg-ink-900 text-[13px] font-bold text-white dark:text-[#16171a]">{{ index + 1 }}</span>
            {{ step.title }}
          </h3>
          <p class="mt-2 max-w-[36ch] text-[15px] leading-[1.65] text-ink-900/70 text-pretty">
            {{ step.body }}
          </p>
        </li>
      </ol>

      <div class="mt-12">
        <AppButton to="/#rate-search" size="lg" class="max-sm:w-full">
          Check the price
          <ArrowRight :size="15" />
        </AppButton>
      </div>
    </div>
  </section>
</template>
