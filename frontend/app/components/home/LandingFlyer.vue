<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

withDefaults(
  defineProps<{
    tone?: 'navy' | 'orange' | 'paper'
    mark: string
    headline: string
    body?: string
    media?: { description: string, width: number, height: number }
    points?: string[]
    swipe?: boolean
  }>(),
  { tone: 'navy', body: '', points: () => [], swipe: false, media: () => ({ description: '', width: 0, height: 0 }) },
)

const grounds = {
  navy: 'bg-ink-950 text-white',
  orange: 'bg-accent-500 text-ink-950',
  paper: 'bg-surface text-ink-900 ring-1 ring-inset ring-ink-900/12',
}

const muted = {
  navy: 'text-white/75',
  orange: 'text-ink-950/80',
  paper: 'text-ink-900/70',
}

const marks = {
  navy: 'text-accent-400',
  orange: 'text-ink-950',
  paper: 'text-accent-700',
}

const footers = {
  navy: 'text-white/60',
  orange: 'text-ink-950/70',
  paper: 'text-ink-900/55',
}
</script>

<template>
  <article
    class="@container flex aspect-[4/5] w-full flex-col justify-between overflow-hidden rounded-[6px] p-[7%]"
    :class="grounds[tone]"
  >
    <div>
      <p class="text-[13px] font-bold" :class="marks[tone]">{{ mark }}</p>
      <h3
        class="display mt-[4%] text-[clamp(1.15rem,6.4cqw,2.1rem)]"
        :class="tone === 'navy' ? 'text-white' : ''"
      >
        {{ headline }}
      </h3>
      <p v-if="body" class="mt-[3%] max-w-[34ch] text-[clamp(13px,3.5cqw,16px)] leading-[1.45]" :class="muted[tone]">
        {{ body }}
      </p>
      <ul v-if="points.length" class="mt-[4%] grid gap-1.5">
        <li
          v-for="point in points"
          :key="point"
          class="flex items-start gap-2 text-[clamp(12px,3.3cqw,15px)] leading-snug"
          :class="muted[tone]"
        >
          <span class="mt-[0.5em] size-[0.4em] shrink-0 rounded-[1px]" :class="tone === 'orange' ? 'bg-ink-950' : 'bg-accent-500'" />
          {{ point }}
        </li>
      </ul>
    </div>

    <div class="mt-[5%] min-h-[28%] flex-1">
      <slot name="visual">
        <HomeMediaPlaceholder
          :description="media.description"
          :width="media.width"
          :height="media.height"
          :tone="tone"
          fill
        />
      </slot>
    </div>

    <div class="mt-[5%] flex items-baseline justify-between text-[clamp(11px,2.9cqw,13px)] font-semibold" :class="footers[tone]">
      <span>bolapp.ng</span>
      <span v-if="swipe" class="inline-flex items-center gap-1">
        Swipe
        <ArrowRight :size="12" />
      </span>
    </div>
  </article>
</template>
