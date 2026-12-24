<script setup lang="ts">
import { ArrowRight, Construction } from 'lucide-vue-next'

defineProps<{
  title: string
  description: string
}>()
</script>

<template>
  <section class="mx-auto max-w-[1200px] px-5 py-12 sm:px-8 sm:py-16">
    <div class="max-w-[62ch]">
      <span class="inline-flex size-10 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
        <Construction :size="18" />
      </span>
      <h1 class="display mt-5 text-[clamp(2.2rem,5vw,3.4rem)] leading-tight text-ink-900">
        {{ title }}
      </h1>
      <p class="mt-4 text-[16px] leading-[1.65] text-ink-900/70">{{ description }}</p>
      <p class="mt-4 rounded-xl border border-ink-900/10 bg-surface px-4 py-3 text-[14px] leading-relaxed text-ink-900/60">
        This page is not ready yet. We are working on it and will put the full content here soon.
      </p>
      <div class="mt-7 flex flex-wrap items-center gap-3">
        <AppButton to="/" size="lg">
          Back to home
          <ArrowRight :size="15" />
        </AppButton>
        <a
          href="mailto:support@bolapp.ng"
          class="inline-flex min-h-11 items-center rounded-full border border-ink-900/15 bg-surface px-5 py-2.5 text-[14px] font-semibold text-ink-900 transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
        >
          Contact support
        </a>
      </div>
    </div>
  </section>
</template>
