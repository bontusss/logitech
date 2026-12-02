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
          Track your goods, till they reach your customer.
        </h2>
        <p class="mx-auto mt-4 max-w-[560px] text-[15px] leading-[1.7] text-white/65">
          See what each company charges, pick one, and follow your goods till they reach.
        </p>
        <div class="mt-7 flex flex-col justify-center gap-2.5 sm:flex-row">
          <AppButton to="/#rate-search" size="lg">
            Check price
            <ArrowRight :size="15" />
          </AppButton>
          <AppButton to="/register" variant="outline-light" size="lg">
            Create free account
          </AppButton>
        </div>
      </div>
    </div>
  </section>
</template>
