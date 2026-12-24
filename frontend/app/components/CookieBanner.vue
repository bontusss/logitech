<script setup lang="ts">
import { Cookie } from 'lucide-vue-next'

const STORAGE_KEY = 'bol_cookie_consent'

const visible = ref(false)

onMounted(() => {
  try {
    if (!window.localStorage.getItem(STORAGE_KEY)) visible.value = true
  } catch {
    // Storage can be blocked. Show the notice without saving the choice.
    visible.value = true
  }
})

function choose(value: 'all' | 'essential') {
  try {
    window.localStorage.setItem(STORAGE_KEY, value)
  } catch {
    // The choice still closes the banner for this visit.
  }
  visible.value = false
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      role="region"
      aria-label="Cookie notice"
      class="pointer-events-none fixed inset-x-0 bottom-0 z-[70] flex justify-center px-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:px-5 sm:pb-5"
    >
      <div class="pointer-events-auto w-full max-w-3xl rounded-2xl border border-ink-900/10 bg-surface p-4 shadow-2xl sm:p-5">
        <div class="flex items-start gap-3">
          <span class="hidden size-9 shrink-0 items-center justify-center rounded-xl bg-brand-100 text-brand-700 sm:flex">
            <Cookie :size="16" />
          </span>
          <div class="min-w-0 flex-1">
            <h2 class="text-[13.5px] font-semibold">Cookies on BOL</h2>
            <p class="mt-1 text-[12px] leading-relaxed text-ink-900/60">
              We use essential cookies to keep you signed in and protect forms. We also use optional cookies to see which pages help people find a logistics company. You can say no to the optional ones.
            </p>
            <p class="mt-1 text-[11.5px] leading-relaxed text-ink-900/50">
              Read the <NuxtLink to="/privacy#cookies" class="rounded underline underline-offset-2 transition hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none">privacy policy</NuxtLink>
              and <NuxtLink to="/terms" class="rounded underline underline-offset-2 transition hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none">terms of use</NuxtLink>.
            </p>
          </div>
        </div>
        <div class="mt-4 flex flex-wrap justify-end gap-2">
          <button
            type="button"
            class="inline-flex min-h-11 items-center justify-center rounded-xl border border-ink-900/15 bg-surface px-4 py-2.5 text-[12px] font-semibold transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
            @click="choose('essential')"
          >
            Essential only
          </button>
          <button
            type="button"
            class="inline-flex min-h-11 items-center justify-center rounded-xl bg-accent-500 px-4 py-2.5 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
            @click="choose('all')"
          >
            Accept all
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
