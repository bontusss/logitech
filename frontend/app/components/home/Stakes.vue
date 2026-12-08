<script setup lang="ts">
import { PhoneMissed, PhoneCall, Search } from 'lucide-vue-next'

const lines = [
  {
    icon: Search,
    text: 'You call logistics companies just to find out who goes there and how much.',
  },
  {
    icon: PhoneCall,
    text: 'Your customer calls you every hour: “Has it reached?”',
  },
  {
    icon: PhoneMissed,
    text: 'When something goes wrong, you don’t know where your goods are, and nobody picks your call.',
  },
]
</script>

<template>
  <section class="relative overflow-hidden bg-ink-950 text-white">
    <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-30" />
    <div class="relative mx-auto max-w-[1200px] px-5 py-14 sm:px-8 sm:py-16">
      <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1fr)_auto]">
        <div>
          <SectionEyebrow label="Does this sound familiar?" tone="light" class="max-sm:mx-auto max-sm:flex max-sm:w-fit" />
          <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance text-white max-sm:text-center">
            This is what sending goods is like today.
          </h2>
          <ul v-reveal class="mt-6 grid gap-3">
            <li
              v-for="(line, index) in lines"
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
          <HomeChatIllustration />
        </div>
      </div>
    </div>
  </section>
</template>
