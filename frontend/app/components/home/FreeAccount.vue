<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

const flyer = {
  tone: 'paper' as const,
  mark: 'BOL account',
  headline: 'All your parcels, in one list.',
  body: 'Who is carrying it, where it is, and what you paid.',
  media: {
    description:
      'Illustration of a phone showing a list of three parcels with their status labels, flat shapes on white.',
    width: 620,
    height: 900,
  },
}
</script>

<template>
  <section class="bg-canvas">
    <div class="mx-auto max-w-[1200px] px-5 py-20 sm:px-8 sm:py-24">
      <div class="grid gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.85fr)] lg:items-center">
        <div>
          <h2 class="display max-w-[20ch] text-[clamp(1.9rem,3.6vw,2.7rem)] text-ink-900">
            It’s free to start. Book it, pay for it and track it, all in one place.
          </h2>
          <p class="mt-4 max-w-[48ch] text-[17px] leading-[1.6] text-ink-900/70 text-pretty">
            Get updated at every step: picked up, on the way, delivered. If something goes wrong,
            you can reach the company from the same place.
          </p>
          <div class="mt-7">
            <AppButton to="/register" size="lg" class="max-sm:w-full">
              Create your free account
              <ArrowRight :size="15" />
            </AppButton>
          </div>
        </div>

        <div class="mx-auto w-full max-w-[420px]">
          <HomeLandingFlyer v-bind="flyer" :swipe="false" />
        </div>
      </div>
    </div>
  </section>
</template>
