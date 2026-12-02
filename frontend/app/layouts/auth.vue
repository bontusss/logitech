<script setup lang="ts">
import { ArrowLeft, Check } from 'lucide-vue-next'

// Set by the sign-up page when someone picks "I run a logistics company"
const route = useRoute()
const audience = useState<'sender' | 'company'>('auth-audience', () => 'sender')
// The layout draws before the page, so read the link straight away too
if (route.path.startsWith('/register') && route.query.mode === 'company') audience.value = 'company'

const panel = computed(() =>
  audience.value === 'company'
    ? {
        title: 'Get more customers for your logistics business.',
        accent: 'Make more money.',
        points: [
          'Get bookings from businesses sending goods on your routes',
          'See every booking and what you’ve earned in one place',
          'No cost to join',
        ],
      }
    : {
        title: 'Find the right logistics company',
        accent: 'for your goods.',
        points: ['See the price first', 'Track it till it reaches'],
      },
)

// Back to wherever they came from (a booking, the homepage), or the homepage
const router = useRouter()
function goBack() {
  if (import.meta.client && window.history.length > 1) router.back()
  else navigateTo('/')
}
</script>

<template>
  <div class="auth-page min-h-dvh bg-canvas text-ink-900 lg:grid lg:grid-cols-[minmax(0,0.95fr)_minmax(0,1.05fr)]">
    <aside class="auth-aside relative hidden overflow-hidden p-10 lg:flex lg:flex-col lg:justify-between">
      <div aria-hidden="true" class="pointer-events-none absolute -top-24 right-[-4rem] size-80 rounded-full bg-accent-500/20 blur-3xl" />
      <div aria-hidden="true" class="pointer-events-none absolute -bottom-28 -left-16 size-80 rounded-full bg-[#2b5c96]/25 blur-3xl" />

      <div class="relative">
        <NuxtLink to="/" aria-label="BOL home">
          <AppLogo :size="38" tone="light" />
        </NuxtLink>
      </div>

      <div class="relative max-w-md">
        <h1 class="text-[clamp(2.25rem,3.4vw,2.9rem)] leading-[1.02] font-extrabold tracking-[-0.045em] text-white">
          {{ panel.title }}
          <span class="block text-accent-500">{{ panel.accent }}</span>
        </h1>
        <ul class="mt-6 space-y-3.5">
          <li v-for="item in panel.points" :key="item" class="flex items-center gap-3 text-[17px] font-semibold text-white/90">
            <span class="flex size-[22px] shrink-0 items-center justify-center rounded-full bg-accent-500/20 text-accent-300">
              <Check :size="13" :stroke-width="3" />
            </span>
            {{ item }}
          </li>
        </ul>

        <!-- A real BOL moment for each audience -->
        <div aria-hidden="true" class="mt-11 w-[320px] -rotate-2 rounded-[18px] bg-[#fff] px-[18px] py-4 text-[#0b1f44] shadow-[0_30px_60px_-24px_rgba(0,0,0,0.5)]">
          <template v-if="audience === 'company'">
            <div class="flex items-center justify-between">
              <span class="text-[12px] font-bold tracking-[0.08em] text-[#e06b00]">NEW BOOKING</span>
              <span class="text-[12px] text-[#526078]">Just now</span>
            </div>
            <div class="mt-2 text-[17px] font-extrabold">Ada’s Closet</div>
            <div class="mt-1 flex justify-between text-[14px] text-[#526078]">
              <span>Aba → Port Harcourt · 1 Large</span><b class="text-[#0b1f44]">₦4,500</b>
            </div>
            <div class="mt-3.5 flex gap-2 text-[13.5px] font-bold">
              <span class="flex-1 rounded-full bg-[#ff7a00] py-2 text-center text-white">Accept</span>
              <span class="flex-1 rounded-full border border-[#e6ebf2] py-2 text-center">View</span>
            </div>
          </template>
          <template v-else>
            <div class="flex items-center justify-between">
              <b>Eastway Express</b>
              <span class="rounded-full bg-[#d1fae5] px-2.5 py-0.5 text-[12px] font-bold text-[#047857]">On the way</span>
            </div>
            <div class="mt-1 text-[13px] text-[#526078]">Aba → Port Harcourt</div>
            <div class="mt-3.5 flex gap-1">
              <span class="h-1.5 flex-1 rounded bg-[#ff7a00]" />
              <span class="h-1.5 flex-1 rounded bg-[#ff7a00]" />
              <span class="h-1.5 flex-1 rounded bg-[#e6ebf2]" />
            </div>
            <div class="mt-1.5 flex justify-between text-[11.5px] text-[#526078]">
              <span>Picked up</span><span>On the way</span><span>Delivered</span>
            </div>
          </template>
        </div>
      </div>

      <div class="relative flex items-center justify-between text-[11px] font-medium text-white/50">
        <span>© {{ new Date().getFullYear() }} BOL</span>
      </div>
    </aside>

    <div class="flex min-h-dvh flex-col">
      <header class="flex items-center justify-between px-5 py-5 lg:hidden">
        <button type="button" class="inline-flex items-center gap-1.5 rounded-full py-1 text-[14px] font-semibold text-ink-900/75 hover:text-ink-900" @click="goBack">
          <ArrowLeft :size="16" />
          Back
        </button>
        <NuxtLink to="/" aria-label="BOL home">
          <AppLogo :size="32" />
        </NuxtLink>
        <ThemeToggle />
      </header>

      <main class="auth-main flex flex-1 items-center justify-center px-5 py-8 sm:px-8">
        <div class="w-full max-w-[460px]">
          <div class="mb-3 hidden items-center justify-between lg:flex">
            <button type="button" class="inline-flex items-center gap-1.5 rounded-full py-1 text-[14px] font-semibold text-ink-900/70 hover:text-ink-900" @click="goBack">
              <ArrowLeft :size="16" />
              Back
            </button>
            <ThemeToggle />
          </div>
          <div class="auth-panel overflow-hidden rounded-3xl border">
            <div class="px-5 py-7 sm:p-9">
              <slot />
            </div>
          </div>
        </div>
      </main>

      <footer class="px-5 pb-6 text-center text-[11px] text-ink-900/35 sm:px-8">
        Secure sign-in · BOL
      </footer>
    </div>
  </div>
</template>

<style>
/* Sign-in and sign-up only: the same type, fields and buttons as the rest of the site */
.auth-panel h1 {
  font-weight: 800;
  letter-spacing: -0.035em;
}
.auth-panel label > span:first-child {
  font-size: 14px !important;
  font-weight: 700;
  color: var(--color-ink-900);
}
.auth-panel input:not([type='checkbox']):not([type='radio']),
.auth-panel select {
  background-color: var(--color-surface);
  font-size: 15px;
  padding-top: 0.8rem;
  padding-bottom: 0.8rem;
}
.auth-panel .auth-pill {
  border-radius: 999px;
  font-size: 15px !important;
  font-weight: 700;
  min-height: 3.1rem;
}
</style>
