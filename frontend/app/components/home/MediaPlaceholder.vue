<script setup lang="ts">
withDefaults(
  defineProps<{
    description: string
    width: number
    height: number
    tone?: 'navy' | 'orange' | 'paper'
    fill?: boolean
  }>(),
  { tone: 'paper', fill: false },
)
</script>

<template>
  <!-- Art slot for a flyer. Swap in an <img> of the stated size when the
       picture exists; keep the frame so nothing jumps while it loads. -->
  <div
    class="placeholder-frame flex flex-col items-center justify-center gap-1 border border-dashed p-3 text-center"
    :class="
      tone === 'navy'
        ? 'border-white/40 text-white/65'
        : tone === 'orange'
          ? 'border-ink-950/40 text-ink-950/70'
          : 'border-ink-900/30 text-ink-900/60'
    "
    :style="fill ? { height: '100%' } : { aspectRatio: `${width} / ${height}` }"
    data-image-placeholder
  >
    <p class="text-[11px] font-semibold">Image {{ width }} × {{ height }} px</p>
    <p class="text-[11px] leading-snug">{{ description }}</p>
  </div>
</template>
