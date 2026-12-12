<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
</script>

<template>
  <section class="bg-canvas px-5 pb-20 sm:px-8 sm:pb-24">
    <div class="mx-auto max-w-[1200px] overflow-hidden rounded-[18px] bg-ink-950 px-6 py-12 text-white sm:px-10 sm:py-16">
      <div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-end">
        <div>
          <h2 class="display max-w-[24ch] text-[clamp(1.9rem,4vw,2.8rem)] text-white">
            Track your goods, till they reach your customer.
          </h2>
          <p class="mt-4 max-w-[52ch] text-[16px] leading-[1.6] text-white/70 text-pretty">
            See what each company charges, pick one, and follow your goods till they reach.
          </p>
        </div>
        <div class="flex flex-col gap-3 sm:flex-row lg:pb-1">
          <AppButton to="/#rate-search" size="lg">
            Check the price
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
