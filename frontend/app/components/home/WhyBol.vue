<script setup lang="ts">
const statuses = [
  { label: 'Picked up', place: 'Aba', done: true },
  { label: 'On the way', place: 'Near Port Harcourt', done: true },
  { label: 'Delivered', place: 'Your customer', done: false },
]
</script>

<template>
  <section class="border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)] lg:items-center">
      <div class="max-lg:text-center">
        <SectionEyebrow label="Why BOL" />
        <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
          You shouldn’t have to chase anyone to know where your goods are.
        </h2>
        <p class="mt-4 text-[16px] leading-[1.7] text-ink-900/65">
          You leave your shop and go to the park to do the waybill. Then you wait. You don’t hear
          from the company, and your customer keeps calling you. If anything goes wrong, you’re the
          one responsible, so you keep calling the company to find out where your goods are. Until
          your customer says it has reached, you’re not at rest.
        </p>
        <p class="mt-5 text-[17px] leading-[1.6] font-semibold text-ink-900">
          BOL shows you who has your goods, where they are, and when they reach.
        </p>
      </div>

      <div class="site-panel relative overflow-hidden rounded-3xl border p-6 sm:p-8" aria-hidden="true">
        <div class="absolute inset-0 grid-paper opacity-40" />
        <div class="relative">
          <div class="flex items-center justify-between text-[12px] font-semibold text-ink-900/55">
            <span>Aba</span>
            <span>Port Harcourt</span>
          </div>
          <svg viewBox="0 0 400 90" class="mt-2 w-full">
            <path d="M12 70 C 110 70, 120 20, 210 30 S 330 18, 388 20" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" class="text-ink-900/20" />
            <path d="M12 70 C 110 70, 120 20, 210 30" fill="none" stroke-width="5" stroke-linecap="round" class="stroke-accent-500" />
            <circle cx="12" cy="70" r="8" class="fill-ink-900" />
            <circle cx="388" cy="20" r="8" fill="none" stroke-width="4" class="stroke-ink-900" />
            <circle cx="210" cy="30" r="20" class="fill-accent-500/20" />
            <circle cx="210" cy="30" r="11" class="fill-accent-500" />
          </svg>
          <ul class="mt-5 space-y-2.5">
            <li
              v-for="status in statuses"
              :key="status.label"
              class="flex items-center justify-between rounded-xl border border-ink-900/8 bg-surface px-4 py-3"
            >
              <span class="flex items-center gap-2.5 text-[14px] font-semibold">
                <span class="size-2.5 rounded-full" :class="status.done ? 'bg-success-500' : 'bg-ink-900/20'" />
                {{ status.label }}
              </span>
              <span class="text-[12.5px] text-ink-900/50">{{ status.place }}</span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </section>
</template>
