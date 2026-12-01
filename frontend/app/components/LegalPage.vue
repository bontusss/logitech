<script setup lang="ts">
import { AlertTriangle, Mail } from 'lucide-vue-next'

withDefaults(
  defineProps<{
    title: string
    intro: string
    updated?: string
    reviewNotes: string[]
  }>(),
  { updated: '1 December 2026' },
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
        <p class="mt-4 max-w-[680px] text-[15px] leading-[1.7] text-ink-900/60">
          {{ intro }}
        </p>
        <p class="mt-5 text-[11.5px] font-medium text-ink-900/40">
          Last updated: {{ updated }} · based on logistics (BOL), Lagos, Nigeria
        </p>

        <div class="mt-7 rounded-2xl border border-accent-200/70 bg-accent-50/70 p-4 sm:p-5 dark:border-accent-400/20 dark:bg-accent-400/10">
          <div class="flex items-start gap-3">
            <AlertTriangle :size="17" class="mt-0.5 shrink-0 text-accent-700 dark:text-accent-300" />
            <div>
              <p class="text-[12px] font-semibold text-accent-800 dark:text-accent-200">
                Draft for business and legal confirmation
              </p>
              <p class="mt-1 text-[11.5px] leading-relaxed text-accent-800/80 dark:text-accent-200/80">
                This document describes how BOL operates today. It is not legal advice and is
                published for review. The items below still need confirmation before this policy is
                treated as final.
              </p>
              <ul class="mt-2.5 space-y-1.5">
                <li
                  v-for="note in reviewNotes"
                  :key="note"
                  class="flex gap-2 text-[11.5px] leading-relaxed text-accent-800/80 dark:text-accent-200/80"
                >
                  <span class="mt-[6px] size-1 shrink-0 rounded-full bg-accent-600" />
                  {{ note }}
                </li>
              </ul>
            </div>
          </div>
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
            <p class="text-[13px] font-semibold">Questions about this document?</p>
            <p class="mt-0.5 text-[12px] text-ink-900/55">Email the team and we will point you to the right answer.</p>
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
  font-size: 0.9375rem;
  line-height: 1.75;
}

.legal-prose > section + section {
  margin-top: 2.25rem;
}

.legal-prose h2 {
  color: var(--color-ink-900);
  font-size: 1.1875rem;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.3;
}

.legal-prose h3 {
  color: var(--color-ink-900);
  font-size: 1rem;
  font-weight: 600;
  margin-top: 1.25rem;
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
