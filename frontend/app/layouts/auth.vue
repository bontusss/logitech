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

// His phone in the zoomed-in rider photo (795 x 980)
const riderPhone = { x: 342, y: 428, endX: 430, endY: 180, width: 795, height: 980 }
const shopPhone = { x: 570, y: 680, endX: 650, endY: 210, width: 895, height: 1120 }
const riderUpdates = [
  { title: 'New booking request', text: 'Ada’s Closet wants a pickup at Ariaria. Confirm?', time: 'now' },
  { title: 'Booking confirmed', text: 'Aba to Port Harcourt, 1 large parcel.', time: 'now' },
  { title: 'Payment made', text: 'Ada’s Closet paid ₦4,500 on BOL.', time: 'now' },
  { title: 'New booking request', text: 'Nkem Foods wants a pickup in Umuahia. Confirm?', time: 'now' },
  { title: 'Delivered', text: 'Ada’s Closet’s customer has the parcel.', time: 'now' },
  { title: 'Money sent', text: '₦4,500 is on its way to your bank.', time: 'now' },
]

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
      <div class="relative mt-10 max-w-md">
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

      <!-- The same pictures as the home and logistics pages, with their notifications coming out of the phone -->
      <div class="relative mt-8 flex-1">
        <div v-if="audience === 'company'" class="aspect-[795/980] w-[min(330px,100%)] overflow-hidden rounded-[14px]">
          <HeroPhoto src="/images/logistics-rider-box.jpg" :fade="false" :phone="riderPhone" :updates="riderUpdates" note-class="top-[1cqw] right-[3%]" />
        </div>
        <div v-else class="aspect-[895/1120] w-[min(330px,100%)] overflow-hidden rounded-[14px]">
          <HeroPhoto :fade="false" :phone="shopPhone" note-class="top-[3cqw] right-[4%]" />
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
  border-radius: 9999px;
  font-size: 15px !important;
  font-weight: 700;
  min-height: 3rem;
}
</style>
