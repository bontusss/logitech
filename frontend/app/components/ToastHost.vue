<script setup lang="ts">
import { CheckCircle2, CircleAlert, Info, X } from 'lucide-vue-next'

const { toasts, dismissToast } = useWorkspace()

// Sonner-style toasts in the platform colours: a raised surface card with a
// small tinted icon tile and neutral ink text.
const card = 'border-ink-900/10 bg-surface text-ink-900 dark:border-white/10'

const iconTone = {
  success: 'bg-success-50 text-success-700 dark:bg-success-500/15 dark:text-success-200',
  error: 'bg-red-50 text-red-700 dark:bg-red-500/15 dark:text-red-200',
  info: 'bg-accent-50 text-accent-700 dark:bg-accent-400/15 dark:text-accent-200',
}

const icon = {
  success: CheckCircle2,
  error: CircleAlert,
  info: Info,
}
</script>

<template>
  <Teleport to="body">
    <div class="pointer-events-none fixed inset-x-4 bottom-4 z-[100] flex flex-col items-center gap-2 sm:inset-x-auto sm:right-5 sm:bottom-5 sm:items-end">
      <TransitionGroup
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="translate-y-2 scale-[0.98] opacity-0"
        leave-active-class="transition duration-150 ease-in"
        leave-to-class="translate-y-1 opacity-0"
      >
        <div
          v-for="toast in toasts"
          :key="toast.id"
          class="pointer-events-auto flex w-full max-w-sm items-center gap-3 rounded-xl border px-3.5 py-3 text-[12.5px] shadow-[0_16px_36px_-18px_rgba(22,23,26,0.45)] sm:w-auto sm:min-w-[300px]"
          :class="card"
          role="status"
        >
          <span
            class="flex size-8 shrink-0 items-center justify-center rounded-lg"
            :class="iconTone[toast.type]"
          >
            <component :is="icon[toast.type]" :size="15" />
          </span>
          <p class="flex-1 leading-relaxed">{{ toast.message }}</p>
          <button
            type="button"
            class="flex size-7 shrink-0 items-center justify-center rounded-lg text-ink-900/40 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/10"
            aria-label="Dismiss notification"
            @click="dismissToast(toast.id)"
          >
            <X :size="13" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>
