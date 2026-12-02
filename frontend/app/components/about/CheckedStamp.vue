<script setup lang="ts">
import { ShieldCheck } from 'lucide-vue-next'
</script>

<template>
  <div
    v-reveal
    style="--d: 0.2s"
    class="m-stamp flex size-[120px] shrink-0 -rotate-[8deg] flex-col items-center justify-center rounded-full border-[3px] border-success-700 text-center text-[12px] font-extrabold tracking-[0.12em] text-success-700 dark:border-[#6ee7b7] dark:text-[#6ee7b7]"
    aria-hidden="true"
  >
    <ShieldCheck :size="30" />
    <span class="mt-1">CHECKED &amp;<br />APPROVED</span>
  </div>
</template>
