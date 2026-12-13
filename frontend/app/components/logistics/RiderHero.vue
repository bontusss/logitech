<script setup lang="ts">
// The rider, cut out from his background, standing on a soft fade.
// His notifications come out of his phone: a thin line joins the phone to each one.
withDefaults(defineProps<{ updates: { title: string, text: string, time: string }[], imageWidth?: string, topSpace?: string }>(), { imageWidth: '80%', topSpace: '' })
</script>

<template>
  <div class="relative w-full pt-[96px] sm:pt-[64px]" :style="topSpace ? { paddingTop: topSpace } : undefined" aria-hidden="true">
    <!-- Soft glow behind him, so he sits in the page instead of on a box -->
    <div class="rider-glow absolute inset-x-0 top-[12%] bottom-[2%]" />

    <div class="relative" :style="{ width: imageWidth }">
      <img src="/images/logistics-rider-cutout.webp" alt="" class="relative z-[1] block w-full">
      <!-- Ground shadow under the bike and parcels -->
      <div class="rider-shadow absolute inset-x-[2%] -bottom-[1.5%] h-[7%]" />
      <!-- The line from his phone up to the notification -->
      <svg class="absolute inset-0 z-[2] h-full w-full overflow-visible" viewBox="0 0 100 114" preserveAspectRatio="none">
        <path d="M48.5 31 C52 18 58 4 62 -9" fill="none" stroke="#ff7a00" stroke-width="0.6" stroke-linecap="round" stroke-dasharray="1.6 1.4" vector-effect="non-scaling-stroke" style="stroke-width: 1.5px" />
      </svg>
      <span class="absolute z-[2] size-[7%] -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-[#ff7a00]" style="left: 47.8%; top: 29.2%;" />
    </div>

    <!-- Notifications beside his head, clear of his face -->
    <!-- Room around it so its shadow isn't cut off -->
    <div class="absolute top-0 right-0 z-[3] h-[140px] w-[86%] min-w-[min(300px,100%)] sm:w-[62%]">
      <HeroPhoto src="" :updates="updates" note-class="top-0 left-0 right-3 !w-auto" />
    </div>
  </div>
</template>

<style scoped>
.rider-glow {
  background: radial-gradient(closest-side, rgba(255, 122, 0, 0.14), rgba(11, 31, 68, 0.06) 55%, transparent 100%);
  filter: blur(8px);
}
.rider-shadow {
  background: radial-gradient(closest-side, rgba(5, 13, 31, 0.28), transparent);
  filter: blur(6px);
}
</style>
