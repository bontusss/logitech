<script setup lang="ts">
defineProps<{ step: 1 | 2 | 3 }>()

const routes = [
  { to: 'Within Aba', price: '₦1,500', isNew: false },
  { to: 'Aba to Umuahia', price: '₦3,000', isNew: false },
  { to: 'Aba to Owerri', price: '₦4,500', isNew: true },
]
</script>

<template>
  <div
    v-reveal
    class="mb-4 h-[132px] overflow-hidden rounded-[14px] border border-ink-900/8 bg-canvas p-3 text-left dark:border-white/10"
    aria-hidden="true"
  >
    <!-- 1. Routes and prices: a new route drops into the list -->
    <div v-if="step === 1">
      <div
        v-for="(route, index) in routes"
        :key="route.to"
        class="mb-1.5 flex items-center justify-between rounded-[9px] border border-ink-900/8 bg-surface px-2.5 py-1 text-[12px] dark:border-white/10"
        :class="route.isNew ? 'm-pop' : ''"
        :style="route.isNew ? { '--d': '0.8s' } : { '--d': `${index * 0.1}s` }"
      >
        <span>
          <b>{{ route.to }}</b>
          <span
            v-if="route.isNew"
            class="ml-1 rounded-full bg-accent-50 px-1.5 py-0.5 text-[10px] font-bold text-accent-700 dark:bg-accent-400/10 dark:text-accent-300"
          >NEW</span>
        </span>
        <b>{{ route.price }}</b>
      </div>
    </div>

    <!-- 2. A booking comes in, already paid -->
    <div v-else-if="step === 2" class="flex h-full flex-col justify-center">
      <div style="--d: 0.4s" class="m-pop rounded-[11px] border border-ink-900/8 bg-surface p-2.5 text-[12px] shadow-sm dark:border-white/10">
        <div class="flex items-center justify-between">
          <span class="text-[10.5px] font-bold tracking-[0.08em] text-ink-900/45">NEW BOOKING</span>
          <span style="--d: 1.2s" class="m-pop rounded-full bg-success-100 px-2 py-0.5 text-[10.5px] font-bold text-success-700 dark:bg-[#064e3b] dark:text-[#a7f3d0]">
            Paid
          </span>
        </div>
        <p class="mt-1.5"><b>Ngozi Fabrics</b> booked you</p>
        <div class="mt-1 flex items-center justify-between text-ink-900/60">
          <span>Aba to Umuahia</span>
          <b class="text-ink-900">₦3,000</b>
        </div>
      </div>
    </div>

    <!-- 3. Money goes to the bank -->
    <div v-else class="flex h-full flex-col justify-center">
      <div class="rounded-[11px] border border-ink-900/8 bg-surface p-2.5 text-[12px] dark:border-white/10">
        <span class="text-[10.5px] font-bold tracking-[0.08em] text-ink-900/45">TODAY’S MONEY</span>
        <p class="mt-1 text-[22px] leading-none font-semibold tracking-[-0.03em]">₦42,000</p>
        <div class="mt-2 flex items-center justify-between">
          <span class="text-ink-900/60">To your bank at 6pm</span>
          <span style="--d: 1s" class="m-pop rounded-full bg-success-100 px-2 py-0.5 text-[10.5px] font-bold text-success-700 dark:bg-[#064e3b] dark:text-[#a7f3d0]">
            Sent
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
