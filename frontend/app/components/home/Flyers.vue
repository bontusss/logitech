<script setup lang="ts">
import { BadgeCheck } from 'lucide-vue-next'

const flyers = [
  {
    tone: 'navy' as const,
    visual: 'price',
    mark: 'Price first',
    headline: 'Know how much it will cost you before you book.',
    body: 'Type the route. See who goes there and what each one charges.',
    media: {
      description: 'Gemini photo: close-up of her hand holding a phone above her shop counter. The real BOL price list goes on the screen.',
      width: 760,
      height: 620,
    },
  },
  {
    tone: 'orange' as const,
    visual: 'tracking',
    mark: 'Tracking',
    headline: 'Know where your goods are at every step.',
    body: 'Picked up, on the way, delivered. You and your customer see it all.',
    media: {
      description: 'Gemini photo: her customer in another town smiling at a “Delivered” update on her phone, the parcel in her hand.',
      width: 760,
      height: 620,
    },
  },
  {
    tone: 'paper' as const,
    visual: 'checked',
    mark: 'Checked companies',
    headline: 'Every company on BOL is checked.',
    points: ['CAC-registered', 'Approved by us before their first booking', 'Rated by the people who sent'],
    media: {
      description: 'Gemini photo: a rider beside his delivery bike, thumbs up. “Checked by BOL” badge added in code.',
      width: 760,
      height: 620,
    },
  },
]

const prices = [
  { name: 'Abia Line', tag: 'Drop-off', price: '₦3,000', best: true },
  { name: 'Eastway Express', tag: 'Pickup', price: '₦4,500', best: false },
  { name: 'Swift Dispatch', tag: 'Pickup', price: '₦6,800', best: false },
]

// order[0] is the big card on the left; the others wait on the right.
const order = ref([0, 1, 2])
let timer: ReturnType<typeof setInterval> | undefined
let pausedUntil = 0
let touchX = 0

function next() { order.value = [order.value[1]!, order.value[2]!, order.value[0]!] }
function prev() { order.value = [order.value[2]!, order.value[0]!, order.value[1]!] }
function pause() { pausedUntil = Date.now() + 8000 }
function show(index: number) {
  pause()
  let guard = 0
  while (order.value[0] !== index && guard++ < 3) next()
}
function slotOf(index: number) { return order.value.indexOf(index) }
function onTouchStart(event: TouchEvent) { touchX = event.touches[0]?.clientX ?? 0; pause() }
function onTouchEnd(event: TouchEvent) {
  const dx = (event.changedTouches[0]?.clientX ?? 0) - touchX
  if (dx < -40) next()
  else if (dx > 40) prev()
}

onMounted(() => {
  timer = setInterval(() => {
    if (Date.now() >= pausedUntil) next()
  }, 5000)
})
onBeforeUnmount(() => clearInterval(timer))
</script>

<template>
  <section class="overflow-hidden bg-surface">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <h2 class="display max-w-[20ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
        Here’s what changes with BOL.
      </h2>

      <div
        class="flyer-deck relative mt-12"
        @mouseenter="pause"
        @touchstart.passive="onTouchStart"
        @touchend.passive="onTouchEnd"
      >
        <div
          v-for="(flyer, index) in flyers"
          :key="flyer.mark"
          class="flyer-card absolute top-0 left-0"
          :class="`slot-${slotOf(index)}`"
          @click="slotOf(index) !== 0 && show(index)"
        >
          <HomeLandingFlyer v-bind="flyer">
            <template #visual>
              <!-- Price first: Gemini photo, with the BOL price list placed on the blank screen. -->
              <div v-if="flyer.visual === 'price'" class="relative h-full overflow-hidden rounded-[4px]">
                <img src="/images/card-price-phone.jpg" alt="" class="absolute inset-0 size-full object-cover">
                <div class="screen absolute overflow-hidden bg-white" style="left: 38.6%; top: 18.6%; width: 22.9%; height: 63.2%; border-radius: 9% / 4.5%;">
                  <div class="flex h-full flex-col px-[7%] pt-[18%] text-ink-950">
                    <p class="text-[6.5cqw] font-semibold text-ink-950/50">Aba → Port Harcourt</p>
                    <p class="mt-[3%] text-[9cqw] leading-tight font-bold">3 companies go there</p>
                    <div
                      v-for="row in prices"
                      :key="row.name"
                      class="mt-[6%] rounded-[10cqw] px-[7%] py-[6%]"
                      :class="row.best ? 'bg-ink-900 text-white' : 'bg-ink-900/5'"
                    >
                      <p class="text-[7cqw] font-bold">{{ row.name }}</p>
                      <p class="flex justify-between text-[6.5cqw]">
                        <span :class="row.best ? 'text-white/65' : 'text-ink-950/55'">{{ row.tag }}</span>
                        <b>{{ row.price }}</b>
                      </p>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Tracking: she shares the tracking link, her customer checks it herself. -->
              <div v-else-if="flyer.visual === 'tracking'" class="flex h-full flex-col justify-end gap-2 text-[12.5px] sm:gap-2.5 sm:text-[13px]">
                <div class="max-w-[85%] self-end rounded-2xl rounded-br-md bg-white px-3.5 py-2.5 text-ink-950 shadow-sm">
                  Your parcel is on the way. Follow it here:
                  <span class="mt-1 block font-semibold text-accent-700">bolapp.ng/track/7KQ2</span>
                </div>
                <div class="max-w-[85%] self-start rounded-2xl rounded-bl-md bg-ink-950 px-3.5 py-2.5 text-white shadow-sm">
                  I can see it. It has left Aba 👍
                </div>
                <div class="self-center rounded-full bg-ink-950/15 px-3 py-1 text-[11.5px] font-semibold text-ink-950/80 max-sm:hidden">
                  No more “Has it reached?” calls
                </div>
              </div>

              <!-- Checked companies: Gemini photo plus the badge, added in code. -->
              <div v-else class="relative h-full overflow-hidden rounded-[4px]">
                <img src="/images/card-checked-rider.jpg" alt="" class="absolute inset-0 size-full object-cover" style="object-position: 50% 28%;">
                <span class="absolute right-3 bottom-3 inline-flex items-center gap-1.5 rounded-full bg-ink-900 px-3 py-1.5 text-[12px] font-bold text-white shadow-lg">
                  <BadgeCheck :size="14" class="text-accent-400" />
                  Checked by BOL
                </span>
              </div>
            </template>
          </HomeLandingFlyer>
        </div>
      </div>

      <div class="mt-6 flex gap-2">
        <button
          v-for="(flyer, index) in flyers"
          :key="flyer.mark"
          type="button"
          class="h-2 rounded-full transition-all"
          :class="order[0] === index ? 'w-7 bg-accent-500' : 'w-2 bg-ink-900/20'"
          :aria-label="`Show ${flyer.mark}`"
          @click="show(index)"
        />
      </div>
    </div>
  </section>
</template>

<style scoped>
/* Phone: the big card on the left, the next one peeking in from the right. */
.flyer-deck { aspect-ratio: 1 / 1.02; }
.flyer-card {
  width: 80%;
  transform-origin: top left;
  transition: left 0.8s cubic-bezier(0.2, 0.8, 0.2, 1), top 0.8s cubic-bezier(0.2, 0.8, 0.2, 1),
    transform 0.8s cubic-bezier(0.2, 0.8, 0.2, 1), opacity 0.6s ease;
}
.slot-0 { left: 0; top: 0; transform: scale(1); z-index: 3; opacity: 1; }
.slot-1 { left: 86%; top: 6%; transform: scale(0.86); z-index: 2; opacity: 0.85; cursor: pointer; }
.slot-2 { left: 100%; top: 3%; transform: scale(0.72); z-index: 1; opacity: 0; }

/* Laptop: big, medium and small side by side, like the cards before. */
@media (min-width: 1024px) {
  .flyer-deck { aspect-ratio: 2.05 / 1; }
  .flyer-card { width: 38.7%; }
  .slot-1 { left: 41.5%; top: 7%; transform: scale(0.82); opacity: 0.92; }
  .slot-2 { left: 75.5%; top: 3%; transform: scale(0.66); opacity: 0.8; cursor: pointer; }
}
.screen { container-type: inline-size; }
@media (prefers-reduced-motion: reduce) {
  .flyer-card { transition: none; }
}
</style>
