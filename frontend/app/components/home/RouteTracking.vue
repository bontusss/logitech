<script setup lang="ts">
// The Aba to Port Harcourt tracking picture. Animated in its own section, still on the cards.
withDefaults(defineProps<{ still?: boolean }>(), { still: false })
</script>

<template>
  <div class="relative" :class="still ? 'route-still' : ''">
        <div class="overflow-hidden rounded-[18px] border border-ink-900/12 bg-surface dark:border-white/12">
          <svg viewBox="0 0 520 340" class="block w-full">
            <defs>
              <pattern id="why-grid" width="26" height="26" patternUnits="userSpaceOnUse">
                <path d="M26 0H0V26" fill="none" class="stroke-ink-900/8" stroke-width="1" />
              </pattern>
            </defs>
            <rect width="520" height="340" fill="url(#why-grid)" />
            <path d="M70 250 C 170 250, 170 120, 270 140 S 390 90, 450 80" fill="none" class="stroke-ink-900" stroke-width="4" stroke-linecap="round" />
            <path d="M70 250 C 170 250, 170 120, 270 140" pathLength="1" style="--d: 0.2s" fill="none" class="m-draw stroke-accent-500" stroke-width="5" stroke-linecap="round" />
            <circle cx="70" cy="250" r="16" class="fill-ink-900/10" />
            <circle cx="70" cy="250" r="9" class="fill-ink-900" />
            <circle cx="450" cy="80" r="9" class="fill-surface stroke-ink-900" stroke-width="4" />
            <g style="--d: 1s" class="m-fade">
              <circle cx="270" cy="140" r="26" class="fill-accent-500/20" />
              <circle cx="270" cy="140" r="15" class="fill-accent-500" />
              <path d="M262 135h10v9h-10z M272 138h4l3 3v3h-7z" fill="#fff" />
            </g>
            <text x="54" y="285" font-size="15" font-weight="700" class="fill-ink-900">Aba</text>
            <text x="388" y="58" font-size="15" font-weight="700" class="fill-ink-900">Port Harcourt</text>
          </svg>
        </div>
        <div style="--d: 1.25s" class="m-pop absolute top-3 left-3 max-w-[210px] rounded-[14px] bg-[#16171a] px-3 py-2.5 text-[12.5px] text-white ring-1 ring-white/10 shadow-[0_18px_40px_-16px_rgba(22,23,26,0.5)] lg:top-7 lg:-left-0">
          <b>Picked up, 1:20 pm.</b> Your goods left Aba.
        </div>
        <div style="--d: 1.6s" class="m-slide-in absolute right-3 bottom-3 w-[230px] rounded-xl border border-ink-900/12 bg-surface px-3.5 py-3 text-left shadow-[0_18px_40px_-28px_rgba(22,23,26,0.5)] lg:-right-0 lg:bottom-6">
          <div class="flex items-center justify-between">
            <b class="text-[13px] text-ink-900">Eastway Express</b>
            <span class="rounded-full bg-success-100 px-2 py-0.5 text-[11px] font-bold text-success-700 dark:bg-[#064e3b] dark:text-[#a7f3d0]">On the way</span>
          </div>
          <div class="mt-2.5 flex gap-1">
            <span class="h-[5px] flex-1 rounded bg-accent-500" />
            <span class="h-[5px] flex-1 rounded bg-accent-500" />
            <span class="h-[5px] flex-1 rounded bg-ink-900/10" />
          </div>
          <div class="mt-1.5 flex justify-between text-[10.5px] text-ink-900/55">
            <span>Picked up</span><span>On the way</span><span>Delivered</span>
          </div>
        </div>
        </div>
</template>

<style scoped>
.route-still :deep(.m-draw),
.route-still :deep(.m-fade),
.route-still :deep(.m-pop),
.route-still :deep(.m-slide-in) {
  animation: none !important;
  opacity: 1 !important;
  transform: none !important;
  stroke-dashoffset: 0 !important;
}
</style>
