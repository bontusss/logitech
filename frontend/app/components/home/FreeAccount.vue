<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

const parcels = [
  { to: 'Port Harcourt', company: 'Eastway Express', paid: '₦4,500', status: 'On the way', tone: 'bg-accent-100 text-accent-800' },
  { to: 'Owerri', company: 'Abia Line', paid: '₦3,000', status: 'Picked up', tone: 'bg-accent-100 text-accent-800' },
  { to: 'Umuahia', company: 'Swift Dispatch', paid: '₦2,500', status: 'Delivered', tone: 'bg-[#dcfce7] text-[#166534]' },
]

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

        <div class="relative mx-auto aspect-[895/1120] w-full max-w-[420px] overflow-hidden rounded-[6px]">
          <img src="/images/account-phone.jpg" alt="A phone showing a BOL parcel list" class="absolute inset-0 size-full object-cover">
          <div class="screen absolute overflow-hidden bg-white" style="left: 35%; top: 23.6%; width: 30%; height: 53.4%; border-radius: 9% / 4.5%;">
            <div class="flex h-full flex-col px-[7%] pt-[16%] text-ink-950">
              <p class="text-[10cqw] leading-tight font-bold">My parcels</p>
              <div v-for="parcel in parcels" :key="parcel.to" class="mt-[6%] rounded-[8cqw] bg-ink-900/5 px-[7%] py-[6%]">
                <p class="text-[7cqw] font-bold">To {{ parcel.to }}</p>
                <p class="text-[6cqw] text-ink-950/55">{{ parcel.company }} · {{ parcel.paid }}</p>
                <span class="mt-[4%] inline-block rounded-full px-[6%] py-[2%] text-[6cqw] font-bold" :class="parcel.tone">{{ parcel.status }}</span>
              </div>
            </div>
          </div>
        </div>

      </div>
    </div>
  </section>
</template>

<style scoped>
.screen { container-type: inline-size; }
</style>
