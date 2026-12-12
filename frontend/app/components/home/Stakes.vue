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
  <section class="bg-ink-950 text-white">
    <div class="mx-auto max-w-[1200px] px-5 py-16 sm:px-8 sm:py-20">
      <div class="grid items-center gap-12 lg:grid-cols-[minmax(0,1fr)_auto]">
        <div>
          <h2 class="display max-w-[24ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-white">
            This is what sending goods is like today.
          </h2>
          <ul class="mt-8 grid gap-5">
            <li v-for="line in lines" :key="line.text" class="flex items-start gap-3.5">
              <component :is="line.icon" :size="18" class="mt-0.5 shrink-0 text-white/40" />
              <p class="max-w-[52ch] text-[16px] leading-[1.55] text-white/80">{{ line.text }}</p>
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
