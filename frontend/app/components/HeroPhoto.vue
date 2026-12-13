<script setup lang="ts">
const updates = [
  { title: 'Booking accepted', text: 'Eastway Express will pick up your parcel.', time: 'now' },
  { title: 'Rider on the way', text: 'Emeka is coming to your shop.', time: 'now' },
  { title: 'Picked up', text: 'Your parcel has left the shop.', time: 'now' },
  { title: 'On the way', text: 'Heading to Port Harcourt.', time: 'now' },
  { title: 'Delivered', text: 'Your customer has it.', time: 'now' },
]
</script>

<template>
  <div class="hero-photo relative h-full w-full overflow-hidden" aria-hidden="true">
    <img src="/images/hero-shop-owner.jpg" alt="" class="hero-photo-img absolute inset-0 h-full w-full object-cover">

    <!-- One update at a time: it slides in, stays, then swipes away, and the next comes. -->
    <div class="absolute top-5 right-4 h-[76px] w-[min(290px,78%)] sm:top-8 sm:right-8 lg:top-[18%] lg:right-[9%]">
      <div
        v-for="(update, index) in updates"
        :key="update.title"
        :style="{ '--d': `${index * 3}s` }"
        class="hero-note absolute inset-0 flex items-center gap-3 rounded-[20px] bg-white/90 p-3 pr-4 shadow-[0_18px_40px_-16px_rgba(5,13,31,0.75)] backdrop-blur-md"
      >
        <span class="flex size-11 shrink-0 items-center justify-center rounded-[12px] bg-[#0b1f44] text-[13px] font-extrabold tracking-tight text-white">
          BOL
        </span>
        <span class="min-w-0 flex-1">
          <span class="flex items-baseline justify-between gap-2">
            <span class="text-[13.5px] font-bold text-[#0b1f44]">{{ update.title }}</span>
            <span class="text-[11px] text-[#0b1f44]/45">{{ update.time }}</span>
          </span>
          <span class="mt-0.5 block text-[12.5px] leading-[1.35] text-[#0b1f44]/70">{{ update.text }}</span>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hero-photo-img {
  object-position: 35% 10%;
  -webkit-mask-image: linear-gradient(to bottom, black 84%, transparent 100%);
  mask-image: linear-gradient(to bottom, black 84%, transparent 100%);
}
.hero-note {
  opacity: 0;
  animation: hero-note 15s ease-in-out infinite;
  animation-delay: var(--d);
}
/* Each update gets 3 of the 15 seconds: slide in from the right, hold, swipe out to the left. */
@keyframes hero-note {
  0% { opacity: 0; transform: translateX(40px); }
  3% { opacity: 1; transform: none; }
  16% { opacity: 1; transform: none; }
  20% { opacity: 0; transform: translateX(-60px); }
  100% { opacity: 0; transform: translateX(-60px); }
}
@media (prefers-reduced-motion: reduce) {
  .hero-note { animation: none; opacity: 0; }
  .hero-note:last-child { opacity: 1; }
}
</style>
