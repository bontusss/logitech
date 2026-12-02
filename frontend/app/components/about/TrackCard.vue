<template>
  <div class="rounded-[20px] bg-surface p-[18px] text-left shadow-[0_30px_60px_-24px_rgba(11,31,68,0.4)]">
    <div class="flex items-center justify-between">
      <b>Eastway Express</b>
      <span style="--d: 1.9s" class="m-pop rounded-full bg-success-100 px-2.5 py-0.5 text-[12px] font-bold text-success-700 dark:bg-[#064e3b] dark:text-[#a7f3d0]">On the way</span>
    </div>
    <div class="mt-1 text-[13px] text-ink-900/55">Aba → Port Harcourt</div>
    <div class="mt-3.5 flex gap-1">
      <span style="--d: 1.1s" class="m-fill h-1.5 flex-1 rounded bg-accent-500" />
      <span style="--d: 1.5s" class="m-fill h-1.5 flex-1 rounded bg-accent-500" />
      <span class="h-1.5 flex-1 rounded bg-ink-900/10" />
    </div>
    <div class="mt-1.5 flex justify-between text-[11.5px] text-ink-900/55">
      <span>Picked up</span><span>On the way</span><span>Delivered</span>
    </div>
    <slot />
  </div>
</template>
