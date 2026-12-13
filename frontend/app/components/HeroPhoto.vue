<script setup lang="ts">
// The photo with BOL notifications sliding in and being swiped off, one at a time.
// Used on the homepage (the shop owner) and the logistics page (the rider).
const props = withDefaults(defineProps<{
  src?: string
  position?: string
  fade?: boolean
  noteClass?: string
  // Where the phone is in the photo (in the photo's own pixels), and where the line to the notification ends.
  // When set, a ring goes round the phone and a thin line joins it to the notification.
  phone?: { x: number, y: number, endX: number, endY: number, width: number, height: number }
  updates?: { title: string, text: string, time: string }[]
}>(), {
  src: '/images/hero-shop-owner.jpg',
  position: '35% 10%',
  fade: true,
  noteClass: 'top-5 right-4 sm:top-8 sm:right-8 lg:top-[18%] lg:right-[9%]',
  updates: () => [
    { title: 'Booking accepted', text: 'Eastway Express will pick up your parcel.', time: 'now' },
    { title: 'Rider on the way', text: 'Emeka is coming to your shop.', time: 'now' },
    { title: 'Picked up', text: 'Your parcel has left the shop.', time: 'now' },
    { title: 'On the way', text: 'Heading to Port Harcourt.', time: 'now' },
    { title: 'Delivered', text: 'Your customer has it.', time: 'now' },
    { title: 'Rate your delivery', text: 'How did Eastway Express do?', time: 'now' },
  ],
})
</script>

<template>
  <div class="hero-photo relative h-full w-full overflow-hidden" aria-hidden="true">
    <img v-if="props.src" :src="props.src" alt="" class="hero-photo-img absolute inset-0 h-full w-full object-cover" :class="{ faded: props.fade }" :style="{ objectPosition: props.phone ? '50% 0%' : props.position }">

    <!-- Ring round the phone and the line up to the notification. Same cropping as the photo, so they stay on the phone at any size. -->
    <svg
      v-if="props.phone"
      class="absolute inset-0 h-full w-full"
      :viewBox="`0 0 ${props.phone.width} ${props.phone.height}`"
      preserveAspectRatio="xMidYMin slice"
    >
      <path
        :d="`M${props.phone.x} ${props.phone.y - 40} C${props.phone.x + 10} ${(props.phone.y + props.phone.endY) / 2} ${props.phone.endX - 30} ${props.phone.endY + 80} ${props.phone.endX} ${props.phone.endY}`"
        fill="none" stroke="#ff7a00" stroke-width="3" stroke-linecap="round" stroke-dasharray="9 8"
      />
      <circle :cx="props.phone.x" :cy="props.phone.y" r="40" fill="none" stroke="#ff7a00" stroke-width="4" />
    </svg>

    <!-- One update at a time, like phone notifications: it drops in, stays, then gets swiped off. One is swiped right, the next left, and so on. -->
    <div class="absolute h-[76px] w-[min(290px,78%)]" :class="props.noteClass">
      <div
        v-for="(update, index) in props.updates"
        :key="index"
        :style="{ '--d': `${index * 3}s` }"
        :class="index % 2 ? 'swipe-left' : 'swipe-right'"
        class="hero-note absolute inset-0 flex items-center gap-3 rounded-[20px] bg-[rgba(255,255,255,0.94)] p-3 pr-4 shadow-[0_18px_40px_-16px_rgba(5,13,31,0.75)] backdrop-blur-md"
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
.hero-photo { container-type: inline-size; }
.hero-photo-img.faded {
  -webkit-mask-image: linear-gradient(to bottom, black 84%, transparent 100%);
  mask-image: linear-gradient(to bottom, black 84%, transparent 100%);
}
.hero-note {
  opacity: 0;
  animation-duration: 18s;
  animation-timing-function: ease-in-out;
  animation-iteration-count: infinite;
  animation-delay: var(--d);
}
.hero-note.swipe-right { animation-name: note-swipe-right; }
.hero-note.swipe-left { animation-name: note-swipe-left; }
/* Each update gets 3 of the 18 seconds: drops in from the top like a phone notification,
   holds, then a thumb swipes it off the side. */
@keyframes note-swipe-right {
  0% { opacity: 0; transform: translateY(-24px) scale(0.96); }
  2.5% { opacity: 1; transform: none; }
  13% { opacity: 1; transform: none; }
  16.5% { opacity: 0; transform: translateX(110%) rotate(4deg); }
  100% { opacity: 0; transform: translateX(110%) rotate(4deg); }
}
@keyframes note-swipe-left {
  0% { opacity: 0; transform: translateY(-24px) scale(0.96); }
  2.5% { opacity: 1; transform: none; }
  13% { opacity: 1; transform: none; }
  16.5% { opacity: 0; transform: translateX(-110%) rotate(-4deg); }
  100% { opacity: 0; transform: translateX(-110%) rotate(-4deg); }
}
@media (prefers-reduced-motion: reduce) {
  .hero-note { animation: none; opacity: 0; }
  .hero-note:last-child { opacity: 1; }
}
</style>
