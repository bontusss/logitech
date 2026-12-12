<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    to?: string
    variant?: 'primary' | 'secondary' | 'ghost' | 'light' | 'outline-light'
    size?: 'sm' | 'md' | 'lg'
    block?: boolean
  }>(),
  { to: '#', variant: 'primary', size: 'md', block: false },
)

const base =
  'inline-flex items-center justify-center gap-2 rounded-lg font-semibold transition duration-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600'

/* Orange carries one job only: the action. Dark navy text on it keeps the
   contrast at 7.2:1 instead of the 2.6:1 that white text gave. */
const variants: Record<string, string> = {
  primary: 'bg-accent-500 text-ink-950 hover:bg-accent-400 active:bg-accent-600',
  secondary:
    'border border-ink-900/20 bg-surface text-ink-900 hover:border-ink-900/40 hover:bg-canvas active:bg-brand-50 dark:bg-white/5 dark:hover:bg-white/10',
  ghost: 'text-ink-900/70 hover:bg-ink-900/5 hover:text-ink-900 active:bg-ink-900/10',
  light: 'bg-accent-500 text-ink-950 hover:bg-accent-400 active:bg-accent-600',
  'outline-light': 'border border-white/35 text-white hover:bg-white/10 active:bg-white/15',
}

const sizes: Record<string, string> = {
  sm: 'min-h-9 px-3 py-1.5 text-[13px]',
  md: 'min-h-11 px-4 py-2.5 text-[14px]',
  lg: 'min-h-12 px-5 py-3 text-[15px]',
}

const classes = computed(() => [
  base,
  variants[props.variant],
  sizes[props.size],
  props.block ? 'w-full' : '',
])
</script>

<template>
  <NuxtLink :to="to" :class="classes">
    <slot />
  </NuxtLink>
</template>
