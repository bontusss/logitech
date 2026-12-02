<template>
  <section class="border-t border-ink-900/10 bg-canvas">
    <div class="mx-auto grid max-w-[1200px] gap-10 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)] lg:items-center">
      <div v-reveal class="m-rise max-lg:text-center">
        <SectionEyebrow label="Why BOL" />
        <h2 class="mt-4 text-[clamp(1.8rem,3.6vw,2.6rem)] leading-[1.08] font-semibold tracking-[-0.035em] text-balance">
          You shouldn’t have to chase anyone to know where your goods are.
        </h2>
        <p class="mt-4 text-[16px] leading-[1.7] text-ink-900/65">
          You leave your shop and go to the park to do the waybill. Then you wait. You don’t hear
          from the company, and your customer keeps calling you. If anything goes wrong, you’re the
          one responsible, so you keep calling the company to find out where your goods are. Until
          your customer says it has reached, you’re not at rest.
        </p>
        <p class="mt-5 text-[17px] leading-[1.6] font-semibold text-ink-900">
          BOL shows you who has your goods, where they are, and when they reach.
        </p>
      </div>

      <div v-reveal class="relative lg:px-6" aria-hidden="true">
        <div class="overflow-hidden rounded-3xl border border-ink-900/10 bg-surface shadow-[0_24px_60px_-30px_rgba(11,31,68,0.35)] dark:border-white/10">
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
        <div style="--d: 1.25s" class="m-pop absolute top-3 left-3 max-w-[210px] rounded-[14px] bg-[#0b1f44] px-3 py-2.5 text-[12.5px] text-white ring-1 ring-white/10 shadow-[0_18px_40px_-16px_rgba(11,31,68,0.5)] lg:top-7 lg:-left-0">
          <b>Picked up, 1:20 pm.</b> Your goods left Aba.
        </div>
        <div style="--d: 1.6s" class="m-slide-in absolute right-3 bottom-3 w-[230px] rounded-2xl bg-surface px-3.5 py-3 text-left shadow-[0_18px_40px_-16px_rgba(11,31,68,0.35)] lg:-right-0 lg:bottom-6">
          <div class="flex items-center justify-between">
            <b class="text-[13px]">Eastway Express</b>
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
    </div>
  </section>
</template>
