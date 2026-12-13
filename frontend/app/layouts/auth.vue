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
    <!-- The navy runs the full height; the content inside stays in view while the form scrolls -->
    <div class="auth-aside hidden lg:block">
    <aside class="relative sticky top-0 flex h-dvh flex-col p-10">
      <div class="relative">
        <NuxtLink to="/" aria-label="BOL home">
          <AppLogo :size="38" tone="light" />
        </NuxtLink>
      </div>

      <!-- Starts near the top, level with the form, with a photo filling the space under it -->
      <div class="relative mt-12 max-w-md">
        <h1 class="display text-[clamp(2.1rem,3.2vw,2.7rem)] text-white">
          {{ panel.title }}
          <span class="block text-accent-400">{{ panel.accent }}</span>
        </h1>
        <ul class="mt-6 space-y-3.5">
          <li v-for="item in panel.points" :key="item" class="flex items-center gap-3 text-[17px] font-semibold text-white/90">
            <span class="flex size-[22px] shrink-0 items-center justify-center rounded-full bg-accent-500/20 text-accent-300">
              <Check :size="13" :stroke-width="3" />
            </span>
            {{ item }}
          </li>
        </ul>
      </div>

      <!-- A photo, with a real BOL moment on top of it -->
      <div aria-hidden="true" class="relative mt-9 min-h-[220px] max-w-[520px] flex-1 overflow-hidden rounded-[14px]">
        <img
          :src="audience === 'company' ? '/images/logistics-rider-hero.jpg' : '/images/hero-shop-owner.jpg'"
          alt=""
          class="absolute inset-0 h-full w-full object-cover"
          :style="{ objectPosition: audience === 'company' ? '50% 30%' : '35% 15%' }"
        >
        <div
          class="absolute rounded-[12px] bg-[#fff] px-[16px] py-3.5 text-[#0b1f44] shadow-[0_18px_40px_-16px_rgba(5,13,31,0.75)]"
          :class="audience === 'company' ? 'top-4 right-4 w-[min(210px,calc(100%-2rem))]' : 'bottom-4 left-4 w-[min(300px,calc(100%-2rem))]'"
        >
          <template v-if="audience === 'company'">
            <div class="flex items-center justify-between">
              <span class="text-[12px] font-bold text-[#b85700]">New booking</span>
              <span class="text-[12px] text-[#526078]">Just now</span>
            </div>
            <div class="mt-1.5 text-[16px] font-bold">Ada’s Closet</div>
            <div class="mt-1 flex justify-between gap-2 text-[13px] text-[#526078]">
              <span>Aba to Port Harcourt</span><b class="text-[#0b1f44]">₦4,500</b>
            </div>
            <div class="mt-3 flex gap-2 text-[13px] font-bold">
              <span class="flex-1 rounded-[6px] bg-[#ff7a00] py-1.5 text-center text-[#0b1f44]">Accept</span>
              <span class="flex-1 rounded-[6px] border border-[#e6ebf2] py-1.5 text-center">View</span>
            </div>
          </template>
          <template v-else>
            <div class="flex items-center justify-between">
              <b>Eastway Express</b>
              <span class="rounded-[4px] bg-[#d1fae5] px-2 py-0.5 text-[12px] font-bold text-[#047857]">On the way</span>
            </div>
            <div class="mt-1 text-[13px] text-[#526078]">Aba to Port Harcourt</div>
            <div class="mt-3 flex gap-1">
              <span class="h-1.5 flex-1 rounded-[2px] bg-[#ff7a00]" />
              <span class="h-1.5 flex-1 rounded-[2px] bg-[#ff7a00]" />
              <span class="h-1.5 flex-1 rounded-[2px] bg-[#e6ebf2]" />
            </div>
            <div class="mt-1.5 flex justify-between text-[11.5px] text-[#526078]">
              <span>Picked up</span><span>On the way</span><span>Delivered</span>
            </div>
          </template>
        </div>
      </div>

      <div class="relative mt-6 flex items-center justify-between text-[11px] font-medium text-white/50">
        <span>© {{ new Date().getFullYear() }} BOL</span>
      </div>
    </aside>
    </div>

    <div class="flex min-h-dvh flex-col">
      <header class="flex items-center justify-between px-5 py-5 lg:hidden">
        <button type="button" class="inline-flex min-h-11 items-center gap-1.5 py-1 text-[14px] font-semibold text-ink-900/75 hover:text-ink-900" @click="goBack">
          <ArrowLeft :size="16" />
          Back
        </button>
        <NuxtLink to="/" aria-label="BOL home">
          <AppLogo :size="32" />
        </NuxtLink>
        <ThemeToggle />
      </header>

      <main class="auth-main flex flex-1 items-start justify-center px-5 py-8 sm:px-8 lg:pt-10">
        <div class="w-full max-w-[460px]">
          <div class="mb-3 hidden items-center justify-between lg:flex">
            <button type="button" class="inline-flex min-h-11 items-center gap-1.5 py-1 text-[14px] font-semibold text-ink-900/70 hover:text-ink-900" @click="goBack">
              <ArrowLeft :size="16" />
              Back
            </button>
            <ThemeToggle />
          </div>
          <div class="auth-panel overflow-hidden rounded-[18px] border">
            <div class="px-5 py-7 sm:p-9">
              <slot />
            </div>
          </div>
        </div>
      </main>

      <footer class="px-5 pb-6 text-center text-[12px] text-ink-900/55 sm:px-8">
        Secure sign-in on BOL
      </footer>
    </div>
  </div>
</template>

<style>
/* Sign-in and sign-up only: the same type, fields and buttons as the rest of the site */
.auth-panel h1 {
  font-weight: 600;
  letter-spacing: -0.02em;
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
  border-radius: 8px;
  font-size: 15px !important;
  font-weight: 700;
  min-height: 3rem;
}
</style>
