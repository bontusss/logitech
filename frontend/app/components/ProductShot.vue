<script setup lang="ts">
withDefaults(
  defineProps<{
    src: string
    alt: string
    caption?: string
    url?: string
    label?: string
    contain?: boolean
  }>(),
  {
    caption: '',
    url: 'app.basedonlogistics.com',
    label: 'Product screenshot',
    contain: false,
  },
)
</script>

<template>
  <figure class="min-w-0">
    <div
      class="overflow-hidden rounded-2xl border border-ink-900/10 bg-surface shadow-[0_28px_70px_-46px_rgba(5,13,31,0.55)] dark:border-white/10"
    >
      <div class="flex items-center gap-2 border-b border-ink-900/8 bg-canvas px-3 py-2.5 dark:border-white/10 dark:bg-white/[0.04]">
        <span class="size-2 rounded-full bg-ink-900/15 dark:bg-white/20" />
        <span class="size-2 rounded-full bg-ink-900/15 dark:bg-white/20" />
        <span class="size-2 rounded-full bg-ink-900/15 dark:bg-white/20" />
        <div
          class="mx-auto flex min-w-0 items-center gap-1.5 rounded-md border border-ink-900/10 bg-surface px-2.5 py-1 text-[9.5px] text-ink-900/45 dark:border-white/10 dark:bg-white/5"
        >
          <span class="size-1.5 shrink-0 rounded-full bg-success-500" />
          <span class="truncate">{{ url }}</span>
        </div>
        <span
          class="hidden rounded border border-ink-900/10 bg-surface px-1.5 py-0.5 text-[8.5px] font-semibold tracking-[0.08em] text-ink-900/40 uppercase sm:inline dark:border-white/10 dark:bg-white/5"
        >
          {{ label }}
        </span>
      </div>
      <img
        :src="src"
        :alt="alt"
        class="block w-full bg-canvas"
        :class="contain ? 'h-auto object-contain' : 'h-auto object-cover object-top'"
        loading="lazy"
        decoding="async"
      />
    </div>
    <figcaption v-if="caption" class="mt-2.5 text-center text-[11px] leading-relaxed text-ink-900/45">
      {{ caption }}
    </figcaption>
  </figure>
</template>
