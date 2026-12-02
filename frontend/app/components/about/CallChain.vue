<script setup lang="ts">
import { Phone } from 'lucide-vue-next'
const people = ['Customer', 'Seller', 'Logistics company']
</script>

<template>
  <div v-reveal class="mx-auto mt-14 flex max-w-[760px] items-start gap-2.5 max-sm:w-fit max-sm:flex-col max-sm:gap-0" aria-hidden="true">
    <template v-for="(person, index) in people" :key="person">
      <div class="flex flex-col items-center text-center max-sm:flex-row max-sm:gap-3.5 max-sm:text-left">
        <span
          class="m-pulse flex size-[84px] items-center justify-center rounded-full border-2 border-dashed border-accent-500 bg-white/[0.06] text-accent-300 max-sm:size-14"
          :style="{ '--d': `${0.3 + index * 0.9}s` }"
        >
          <Phone :size="30" class="m-ring max-sm:size-[22px]" :style="{ '--d': `${0.3 + index * 0.9}s` }" />
        </span>
        <span class="mt-3 max-sm:mt-0">
          <span class="block text-[17px] font-bold">{{ person }}</span>
          <span class="mt-0.5 block text-[13px] text-white/55">calling…</span>
        </span>
      </div>
      <div
        v-if="index < people.length - 1"
        class="m-flow mt-[42px] h-0.5 flex-1 bg-[repeating-linear-gradient(to_right,rgba(255,255,255,0.35)_0_8px,transparent_8px_14px)] max-sm:my-1 max-sm:ml-[27px] max-sm:h-6 max-sm:w-0.5 max-sm:flex-none max-sm:bg-[repeating-linear-gradient(to_bottom,rgba(255,255,255,0.35)_0_5px,transparent_5px_9px)]"
      />
    </template>
  </div>
</template>
