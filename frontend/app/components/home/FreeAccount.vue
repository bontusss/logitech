<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
</script>

<template>
  <section class="border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <div class="grid gap-10 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)] lg:items-center">
        <div class="max-lg:text-center">
          <SectionEyebrow label="Your account" />
          <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
            It’s free to start. Book it, pay for it and track it, all in one place.
          </h2>
          <p class="mt-4 max-w-lg text-[16px] leading-[1.7] text-ink-900/65 max-lg:mx-auto">
            Get updated at every step: picked up, on the way, delivered. If something goes wrong,
            you can reach the company from the same place.
          </p>
          <div class="mt-6 flex max-lg:justify-center">
            <AppButton to="/register" size="lg" class="max-sm:w-full">
              Create your free account
              <ArrowRight :size="15" />
            </AppButton>
          </div>
        </div>

        <ProductShot
          src="/screenshots/customer-dashboard.jpg"
          alt="BOL customer dashboard showing active shipments, recent bookings, tracking codes and quick actions"
          caption="A real BOL customer dashboard with sample booking data."
          url="bolapp.ng/dashboard"
        />
      </div>
    </div>
  </section>
</template>
