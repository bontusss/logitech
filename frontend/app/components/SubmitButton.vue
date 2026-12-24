<script setup lang="ts">
import { ArrowRight, Loader2 } from 'lucide-vue-next'

withDefaults(
  defineProps<{
    label: string
    pendingLabel?: string
    pending?: boolean
    icon?: boolean
  }>(),
  { pending: false, icon: true },
)
</script>

<template>
  <button
    type="submit"
    :disabled="pending"
    class="flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-3 text-[15px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 disabled:cursor-not-allowed disabled:opacity-60"
  >
    <Loader2 v-if="pending" :size="15" class="animate-spin" />
    {{ pending ? (pendingLabel ?? label) : label }}
    <ArrowRight v-if="icon && !pending" :size="15" />
  </button>
</template>
