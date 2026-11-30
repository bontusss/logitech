<script setup lang="ts">
import { Check, Info } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    label: string
    explanation: string
    inverted?: boolean
    soon?: boolean
  }>(),
  { inverted: false, soon: false },
)

const open = ref(false)
const tooltipId = useId()

// Hover is for mouse users; touch users tap to toggle without the synthetic
// mouseenter immediately closing the tooltip again.
function onPointerEnter(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = true
}

function onPointerLeave(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = false
}
</script>

<template>
  <li class="relative">
    <div class="flex items-start gap-2">
      <Check
        :size="13"
        class="mt-0.5 shrink-0"
        :class="props.inverted ? 'text-brand-200' : 'text-brand-600'"
        aria-hidden="true"
      />
      <button
        type="button"
        class="group inline-flex items-start gap-1.5 text-left"
        :class="props.inverted ? 'text-white/70 hover:text-white' : 'text-ink-900/70 hover:text-ink-900'"
        :aria-describedby="open ? tooltipId : undefined"
        :aria-expanded="open"
        @click.stop="open = !open"
        @pointerenter="onPointerEnter"
        @pointerleave="onPointerLeave"
        @focus="open = true"
        @blur="open = false"
        @keydown.esc="open = false"
      >
        <span class="text-[13px] leading-snug">{{ label }}</span>
        <span
          v-if="soon"
          class="mt-px shrink-0 rounded-full border px-1.5 py-0.5 text-[8px] font-bold tracking-[0.08em] uppercase"
          :class="props.inverted
            ? 'border-accent-300/40 bg-accent-500/20 text-accent-200'
            : 'border-accent-200 bg-accent-50 text-accent-700 dark:border-accent-400/25 dark:bg-accent-400/10 dark:text-accent-300'"
        >
          Soon
        </span>
        <Info
          :size="12"
          class="mt-0.5 shrink-0 opacity-45 transition group-hover:opacity-90"
          aria-hidden="true"
        />
      </button>
    </div>

    <div
      v-if="open"
      :id="tooltipId"
      role="tooltip"
      class="absolute bottom-full left-5 z-40 mb-1.5 w-60 rounded-lg border px-3 py-2 text-[11px] leading-relaxed shadow-xl"
      :class="props.inverted
        ? 'border-white/15 bg-ink-950 text-white/75'
        : 'border-ink-900/10 bg-white text-ink-900/70'"
    >
      {{ explanation }}
    </div>
  </li>
</template>
