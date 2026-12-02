<script setup lang="ts">
const labels = ['Customer sees it', 'Seller sees it', 'Company updates it']
</script>

<template>
  <div v-reveal aria-hidden="true">
    <!-- Desktop: three people joined to one tracking card -->
    <div class="relative hidden h-[380px] lg:block">
      <svg class="absolute inset-0 h-full w-full" preserveAspectRatio="none">
        <line x1="18%" y1="14%" x2="50%" y2="50%" pathLength="1" style="--d: 0.5s" class="m-draw stroke-accent-500" stroke-width="2" />
        <line x1="82%" y1="14%" x2="50%" y2="50%" pathLength="1" style="--d: 0.7s" class="m-draw stroke-accent-500" stroke-width="2" />
        <line x1="50%" y1="92%" x2="50%" y2="50%" pathLength="1" style="--d: 0.9s" class="m-draw stroke-accent-500" stroke-width="2" />
      </svg>
      <div style="--d: 0.1s" class="m-pop absolute top-[4%] left-[4%] rounded-[14px] border border-ink-900/8 bg-surface px-3.5 py-2.5 text-[14px] font-bold dark:border-white/10">{{ labels[0] }}</div>
      <div style="--d: 0.25s" class="m-pop absolute top-[4%] right-[4%] rounded-[14px] border border-ink-900/8 bg-surface px-3.5 py-2.5 text-[14px] font-bold dark:border-white/10">{{ labels[1] }}</div>
      <div style="--d: 0.4s" class="m-pop absolute bottom-0 left-1/2 -translate-x-1/2 rounded-[14px] border border-ink-900/8 bg-surface px-3.5 py-2.5 text-[14px] font-bold dark:border-white/10">{{ labels[2] }}</div>
      <div class="absolute top-1/2 left-1/2 z-10 w-[300px] -translate-x-1/2 -translate-y-1/2">
        <AboutTrackCard />
      </div>
    </div>

    <!-- Phone: the card, with the three labels under it -->
    <div class="lg:hidden">
      <AboutTrackCard>
        <div class="mt-4 flex flex-wrap gap-1.5">
          <span v-for="(label, index) in labels" :key="label" :style="{ '--d': `${1.4 + index * 0.15}s` }" class="m-pop rounded-full bg-accent-50 px-2.5 py-1 text-[12px] font-bold text-accent-700 dark:bg-accent-400/10 dark:text-accent-300">{{ label }}</span>
        </div>
      </AboutTrackCard>
    </div>
  </div>
</template>
