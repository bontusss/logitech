<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

const parcels = [
  { to: 'Port Harcourt', company: 'Eastway Express', paid: '₦4,500', status: 'On the way', tone: 'bg-[#ffe6cc] text-[#8a4200]' },
  { to: 'Owerri', company: 'Abia Line', paid: '₦3,000', status: 'Picked up', tone: 'bg-[#ffe6cc] text-[#8a4200]' },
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

        <!-- Navy panel with the phone cut out, and the parcel list on its screen. -->
        <div class="relative mx-auto aspect-[4/5] w-full max-w-[440px] overflow-hidden rounded-[6px] bg-[#0b1f44]">
          <div aria-hidden="true" class="absolute top-[12%] left-1/2 size-[70%] -translate-x-1/2 rounded-full bg-[#ff7a00]/90" />
          <div aria-hidden="true" class="absolute inset-0 opacity-[0.07] [background-image:linear-gradient(white_1px,transparent_1px),linear-gradient(90deg,white_1px,transparent_1px)] [background-size:32px_32px]" />
          <div class="absolute bottom-[-12%] left-1/2 aspect-[657/879] w-[82%] -translate-x-[60%]">
            <img src="/images/hand-phone-cutout.png" alt="A phone showing a BOL parcel list" class="absolute inset-0 size-full">
            <div class="screen absolute overflow-hidden" style="background: #ffffff; left: 47.5%; top: 4%; width: 41.1%; height: 66.5%; border-radius: 11% / 5%;">
              <div class="flex h-full flex-col px-[7%] pt-[14%] text-[#050d1f]">
                <p class="text-[10cqw] leading-tight font-bold">My parcels</p>
                <div v-for="parcel in parcels" :key="parcel.to" class="mt-[6%] rounded-[8cqw] bg-[#0b1f44]/5 px-[7%] py-[6%]">
                  <p class="text-[7cqw] font-bold">To {{ parcel.to }}</p>
                  <p class="text-[6cqw] text-[#050d1f]/55">{{ parcel.company }} · {{ parcel.paid }}</p>
                  <span class="mt-[4%] inline-block rounded-full px-[6%] py-[2%] text-[6cqw] font-bold" :class="parcel.tone">{{ parcel.status }}</span>
                </div>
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
