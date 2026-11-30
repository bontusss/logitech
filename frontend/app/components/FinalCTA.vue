<script setup lang="ts">
import { ArrowRight, PackageSearch } from 'lucide-vue-next'
</script>

<template>
  <section class="bg-canvas px-5 pb-20 sm:px-8 sm:pb-24">
    <div class="relative mx-auto max-w-[1200px] overflow-hidden rounded-[1.6rem] bg-gradient-to-br from-[#123560] via-[#0b1f44] to-[#07162f] px-6 py-12 text-white ring-1 ring-white/10 sm:px-10 sm:py-16">
      <div aria-hidden="true" class="absolute inset-0 grid-paper-light opacity-50" />
      <div aria-hidden="true" class="absolute -top-32 right-[-4rem] h-[380px] w-[380px] rounded-full bg-accent-500/25 blur-[100px]" />
      <div aria-hidden="true" class="absolute -bottom-32 left-[-4rem] h-[340px] w-[340px] rounded-full bg-brand-400/20 blur-[100px]" />
      <div class="relative mx-auto max-w-[700px] text-center">
        <div class="mx-auto flex size-12 items-center justify-center rounded-2xl bg-accent-500 text-white shadow-lg shadow-accent-500/25">
          <PackageSearch :size="21" />
        </div>
        <h2 class="mt-5 text-[clamp(1.9rem,4vw,2.8rem)] leading-[1.05] font-semibold tracking-[-0.045em] text-balance">
          Your next parcel already has options.
        </h2>
        <p class="mx-auto mt-4 max-w-[560px] text-[14px] leading-[1.7] text-white/65">
          Search the route, compare what providers have published, and book with the one that fits.
          If you run the logistics, put your routes where shippers are already looking.
        </p>
        <div class="mt-7 flex flex-col justify-center gap-2.5 sm:flex-row">
          <AppButton to="/#rate-search" size="lg">
            Compare provider rates
            <ArrowRight :size="15" />
          </AppButton>
          <AppButton to="/for-logistics-businesses" variant="outline-light" size="lg">
            I run a logistics business
          </AppButton>
        </div>
        <p class="mt-3 text-[10.5px] text-white/40">
          No account needed to compare, book or track. Your delivery fee is paid to the provider.
        </p>
      </div>
    </div>
  </section>
</template>
