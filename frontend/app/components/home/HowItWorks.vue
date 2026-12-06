<script setup lang="ts">
import { ArrowRight, MapPinned, Search, Truck } from 'lucide-vue-next'

const steps = [
  {
    icon: Search,
    title: 'Check price',
    body: 'Type where it’s going and pick a size.',
    tone: 'brand' as const,
  },
  {
    icon: Truck,
    title: 'Pick a company',
    body: 'See who offers pickup and drop-off, then compare prices.',
    tone: 'accent' as const,
  },
  {
    icon: MapPinned,
    title: 'Book and track',
    body: 'Pay on BOL and track it till it reaches. Your customer can track it too.',
    tone: 'success' as const,
  },
]
</script>

<template>
  <section id="how-it-works" class="scroll-mt-24 border-t border-ink-900/10 bg-surface">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <SectionHeading eyebrow="How it works" title="Send it in three steps." align="center" />

      <ol class="mt-10 grid gap-3 sm:grid-cols-3">
        <li
          v-reveal
          v-for="(step, index) in steps"
          :key="step.title"
          :style="{ '--d': `${index * 0.15}s` }"
          class="m-rise site-card relative flex flex-col rounded-2xl border p-6 max-sm:text-center"
        >
          <HomeStepPreview :step="(index + 1) as 1 | 2 | 3" class="max-sm:order-last max-sm:mt-5 max-sm:mb-0" />
          <div class="flex items-center justify-between max-sm:flex-col max-sm:gap-3">
            <IconTile :tone="step.tone" class="max-sm:hidden">
              <component :is="step.icon" :size="18" />
            </IconTile>
            <span class="rounded-full border border-ink-900/10 bg-canvas px-2.5 py-1 text-[11px] font-semibold tracking-[0.12em] text-ink-900/50">
              0{{ index + 1 }}
            </span>
          </div>
          <h3 class="mt-5 text-[17px] max-sm:mt-3 font-semibold tracking-[-0.02em]">{{ step.title }}</h3>
          <p class="mt-2 text-[14px] leading-[1.7] text-ink-900/65">{{ step.body }}</p>
          <span
            v-if="index < steps.length - 1"
            class="absolute top-1/2 -right-3 z-10 hidden size-6 -translate-y-1/2 items-center justify-center rounded-full border border-ink-900/10 bg-surface text-accent-600 shadow-sm sm:flex dark:text-accent-400"
          >
            <ArrowRight :size="13" />
          </span>
        </li>
      </ol>

      <div class="mt-8 flex justify-center">
        <AppButton to="/#rate-search" size="lg" class="max-sm:w-full">
          Check price
          <ArrowRight :size="15" />
        </AppButton>
      </div>
    </div>
  </section>
</template>
