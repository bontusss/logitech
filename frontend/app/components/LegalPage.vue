<script setup lang="ts">
import { Mail } from 'lucide-vue-next'

withDefaults(
  defineProps<{
    title: string
    intro: string
    updated?: string
    // A few plain lines shown at the top, for people who won't read the whole page
    summary: string[]
    // Open items for the lawyer. Kept with the page but never shown to visitors.
    reviewNotes?: string[]
  }>(),
  { updated: '2 December 2026', reviewNotes: () => [] },
)
</script>

<template>
  <div>
    <section class="marketing-hero relative overflow-hidden border-b border-ink-900/8">
      <div aria-hidden="true" class="pointer-events-none absolute inset-0 grid-paper opacity-40 [mask-image:linear-gradient(to_bottom,black,transparent_95%)]" />
      <div class="relative mx-auto max-w-[920px] px-5 pt-12 pb-12 sm:px-8 sm:pt-16 sm:pb-14">
        <SectionEyebrow label="Legal" />
        <h1 class="mt-4 text-[clamp(2.2rem,5vw,3.6rem)] leading-[1] font-semibold tracking-[-0.05em] text-balance">
          {{ title }}
        </h1>
        <p class="mt-4 max-w-[680px] text-[17px] leading-[1.65] text-ink-900/65">
          {{ intro }}
        </p>
        <p class="mt-5 text-[13px] font-medium text-ink-900/50">
          Last updated: {{ updated }} · BOL, a product of Bolapp Technologies, Nigeria
        </p>

        <div class="mt-7 rounded-2xl border border-ink-900/10 bg-surface p-5 sm:p-6 dark:border-white/10">
          <p class="text-[12px] font-bold tracking-[0.14em] text-accent-700 uppercase dark:text-accent-300">The short version</p>
          <ul class="mt-3 space-y-2">
            <li v-for="line in summary" :key="line" class="flex gap-2.5 text-[15px] leading-relaxed text-ink-900/75">
              <span class="mt-[9px] size-1.5 shrink-0 rounded-full bg-accent-500" />
              {{ line }}
            </li>
          </ul>
        </div>
      </div>
    </section>

    <section class="bg-surface">
      <div class="legal-prose mx-auto max-w-[800px] px-5 py-14 sm:px-8 sm:py-16">
        <slot />
      </div>
    </section>

    <section class="border-t border-ink-900/10 bg-canvas px-5 py-12 sm:px-8">
      <div class="mx-auto flex max-w-[800px] flex-col gap-4 rounded-2xl border border-ink-900/10 bg-surface p-5 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex items-start gap-3">
          <IconTile tone="accent" size="sm">
            <Mail :size="15" />
          </IconTile>
          <div>
            <p class="text-[15px] font-semibold">Questions about this document?</p>
            <p class="mt-0.5 text-[13.5px] text-ink-900/55">Email the team and we will point you to the right answer.</p>
          </div>
        </div>
        <a
          href="mailto:hello@basedonlogistics.com"
          class="text-[12.5px] font-semibold text-accent-700 hover:text-accent-600 dark:text-accent-300"
        >
          hello@basedonlogistics.com
        </a>
      </div>
    </section>
  </div>
</template>

<style>
.legal-prose {
  color: color-mix(in srgb, var(--color-ink-900) 78%, transparent);
  font-size: 1.0625rem;
  line-height: 1.75;
}

.legal-prose > section + section {
  margin-top: 2.25rem;
}

.legal-prose h2 {
  color: var(--color-ink-900);
  font-size: 1.375rem;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.3;
}

.legal-prose h3 {
  color: var(--color-ink-900);
  font-size: 1.125rem;
  font-weight: 600;
  margin-top: 1.5rem;
}

.legal-prose p {
  margin-top: 0.75rem;
}

.legal-prose ul {
  list-style: disc;
  margin-top: 0.75rem;
  padding-left: 1.15rem;
}

.legal-prose li {
  margin-top: 0.4rem;
  padding-left: 0.15rem;
}

.legal-prose a {
  color: var(--color-accent-700);
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 2px;
}

.legal-prose strong {
  color: var(--color-ink-900);
  font-weight: 600;
}

.legal-prose .legal-note {
  border: 1px dashed color-mix(in srgb, var(--color-ink-900) 18%, transparent);
  border-radius: 0.9rem;
  background: var(--color-canvas);
  margin-top: 1.25rem;
  padding: 0.9rem 1rem;
  font-size: 0.8125rem;
  line-height: 1.7;
}

html.dark .legal-prose .legal-note {
  border-color: rgb(255 255 255 / 15%);
  background: rgb(255 255 255 / 4%);
}
</style>
