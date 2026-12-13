<template>
  <section class="bg-canvas">
    <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)] lg:items-center">
      <div v-reveal class="m-rise">
        <h2 class="display text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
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

      <div v-reveal class="relative lg:px-6" aria-hidden="true">
        <HomeRouteTracking />
      </div>
    </div>
  </section>
</template>
