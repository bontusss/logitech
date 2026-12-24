<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

const parcels = [
  { to: 'Port Harcourt', company: 'Eastway Express', paid: '₦4,500', status: 'On the way', tone: 'bg-[#ffe9c2] text-[#16171a]' },
  { to: 'Owerri', company: 'Abia Line', paid: '₦3,000', status: 'Picked up', tone: 'bg-[#ffe9c2] text-[#16171a]' },
  { to: 'Umuahia', company: 'Swift Dispatch', paid: '₦2,500', status: 'Delivered', tone: 'bg-[#dcfce7] text-[#166534]' },
]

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
            All your parcels in one list: who is carrying it, where it is, and what you paid.
          </p>
          <p class="mt-3 max-w-[48ch] text-[17px] leading-[1.6] text-ink-900/70 text-pretty">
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

        <!-- The hero photo again, with a thin line from her phone to what she sees in the app. -->
        <div class="photo relative mx-auto aspect-[895/1120] w-full max-w-[440px] overflow-hidden rounded-[6px]">
          <img src="/images/hero-shop-owner.jpg" alt="A shop owner checking her parcels on BOL" class="absolute inset-0 size-full object-cover">
          <svg class="pointer-events-none absolute inset-0 size-full" viewBox="0 0 100 125" preserveAspectRatio="none" aria-hidden="true">
            <line x1="67" y1="74" x2="62" y2="49" stroke="#ffffff" stroke-width="0.5" vector-effect="non-scaling-stroke" />
          </svg>
          <span aria-hidden="true" class="absolute size-[9%] -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-white" style="left: 67%; top: 59.5%;" />
          <!-- Sits on the navy wall to her right, clear of her face. -->
          <div class="absolute rounded-[3cqw] p-[3.2%] shadow-[0_18px_40px_-16px_rgba(22,23,26,0.7)]" style="left: 54%; top: 4%; width: 42%; background: #ffffff;">
            <p class="text-[3.2cqw] font-bold text-[#16171a]">My parcels</p>
            <div v-for="parcel in parcels" :key="parcel.to" class="mt-[2cqw] border-t border-[#16171a]/8 pt-[2cqw]">
              <span class="block text-[2.75cqw] leading-tight font-semibold text-[#16171a]">To {{ parcel.to }}</span>
              <span class="mt-[1cqw] flex items-center justify-between gap-1">
                <span class="text-[2.4cqw] text-[#16171a]/55">{{ parcel.company }}</span>
                <span class="shrink-0 rounded-full px-[1.6cqw] py-[0.4cqw] text-[2.3cqw] font-bold" :class="parcel.tone">{{ parcel.status }}</span>
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.photo { container-type: inline-size; }
</style>
