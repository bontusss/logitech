<script setup lang="ts">
const flyers = [
  {
    tone: 'navy' as const,
    mark: 'Price first',
    headline: 'Know the price before your goods leave the shop.',
    body: 'Type the route. See who goes there and what each one charges.',
    media: {
      description:
        'Photo or illustration: a rider in an orange jacket loading boxes into a small van, navy background, room above the van.',
      width: 760,
      height: 620,
    },
  },
  {
    tone: 'orange' as const,
    mark: 'Checked companies',
    headline: 'Every company on BOL is checked.',
    points: ['CAC-registered', 'Approved by us before their first booking', 'Rated by the people who sent'],
    media: {
      description:
        'A stamped registration card or a row of company logos on white, cut out on the orange ground.',
      width: 760,
      height: 620,
    },
  },
  {
    tone: 'paper' as const,
    mark: 'Tracking',
    headline: '“Has it reached?” You can answer before they ask.',
    body: 'Picked up, on the way, delivered. You and your customer see each step.',
    media: {
      description:
        'A phone showing the BOL tracking page for one parcel, three steps marked, screen fill on white.',
      width: 620,
      height: 900,
    },
  },
]
</script>

<template>
  <section class="bg-surface">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.72fr)] lg:items-end">
        <h2 class="display max-w-[20ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
          Three promises we print on our posters.
        </h2>
        <p class="text-[16px] leading-[1.6] text-ink-900/70 text-pretty lg:pb-1">
          Each one is a page in your BOL account. This is how they look on the wall.
        </p>
      </div>

      <div class="mt-12 grid items-start gap-5 sm:grid-cols-2 lg:grid-cols-12">
        <div class="lg:col-span-5">
          <HomeLandingFlyer v-bind="flyers[0]!" />
        </div>
        <div class="lg:col-span-4 lg:mt-14">
          <HomeLandingFlyer v-bind="flyers[1]!" />
        </div>
        <div class="lg:col-span-3 lg:mt-6">
          <HomeLandingFlyer v-bind="flyers[2]!" :swipe="false" />
        </div>
      </div>
    </div>
  </section>
</template>
