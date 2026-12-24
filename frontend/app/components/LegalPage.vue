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
    <section class="marketing-hero relative overflow-hidden">
      <div aria-hidden="true" class="pointer-events-none absolute inset-0 grid-paper opacity-40" />
      <div class="relative mx-auto max-w-[640px] px-5 pt-12 pb-12 sm:px-8 sm:pt-16 sm:pb-14">
        <h1 class="display text-[clamp(2.2rem,5vw,3.6rem)] text-ink-900">
          {{ title }}
        </h1>
        <p class="mt-4 text-[17px] leading-[1.65] text-ink-900/70 text-pretty">
          {{ intro }}
        </p>
        <p class="mt-5 text-[14px] text-ink-900/65">
          Last updated {{ updated }}.
        </p>
        <p class="mt-1 text-[14px] text-ink-900/65">
          BOL is a product of Bolapp Technologies Limited, Nigeria.
        </p>

        <div class="mt-8 rounded-[18px] border border-ink-900/10 bg-surface p-5 sm:p-6 dark:border-white/10">
          <h2 class="text-[15px] font-semibold text-ink-900">The short version</h2>
          <ul class="mt-3 space-y-2.5">
            <li v-for="line in summary" :key="line" class="flex gap-3 text-[15px] leading-[1.6] text-ink-900/75">
              <span aria-hidden="true" class="mt-[9px] size-1.5 shrink-0 rounded-[2px] bg-ink-900/35" />
              {{ line }}
            </li>
          </ul>
        </div>
      </div>
    </section>

    <section class="bg-surface">
      <div class="legal-prose mx-auto max-w-[640px] px-5 py-14 sm:px-8 sm:py-16">
        <slot />
      </div>
    </section>

    <section class="bg-canvas px-5 py-14 sm:px-8 sm:py-16">
      <div class="mx-auto flex max-w-[640px] flex-col gap-4 rounded-[18px] border border-ink-900/10 bg-surface p-5 sm:flex-row sm:items-center sm:justify-between dark:border-white/10">
        <div class="flex items-start gap-3">
          <IconTile tone="accent" size="sm">
            <Mail :size="15" />
          </IconTile>
          <div>
            <p class="text-[15px] font-semibold">Questions about this document?</p>
            <p class="mt-0.5 text-[14px] text-ink-900/65">Email the team and we will point you to the right answer.</p>
          </div>
        </div>
        <a
          href="mailto:support@bolapp.ng"
          class="inline-flex min-h-11 items-center text-[14px] font-semibold text-accent-700 underline decoration-2 underline-offset-4 hover:text-accent-800 dark:text-accent-300 dark:hover:text-accent-200"
        >
          support@bolapp.ng
        </a>
      </div>
    </section>
  </div>
</template>

<style>
.legal-prose {
  color: var(--color-ink-900);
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
  text-wrap: balance;
}

.legal-prose h3 {
  color: var(--color-ink-900);
  font-size: 1.125rem;
  font-weight: 600;
  margin-top: 1.5rem;
}

.legal-prose p {
  margin-top: 0.75rem;
  text-wrap: pretty;
}

.legal-prose ul {
  list-style: square;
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

.legal-prose a:hover {
  color: var(--color-accent-800);
}

html.dark .legal-prose a {
  color: var(--color-accent-300);
}

html.dark .legal-prose a:hover {
  color: var(--color-accent-200);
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
