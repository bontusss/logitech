<script setup lang="ts">
import { ArrowLeft, BadgeCheck, CircleDollarSign, MapPinned, PhoneOff, Search, Wallet } from 'lucide-vue-next'

// Set by the sign-up page when someone picks "I run a logistics company"
const route = useRoute()
const audience = useState<'sender' | 'company'>('auth-audience', () => 'sender')
// The layout draws before the page, so read the link straight away too
if (route.path.startsWith('/register') && route.query.mode === 'company') audience.value = 'company'

const panel = computed(() =>
  audience.value === 'company'
    ? {
        title: 'Get more customers.',
        accent: 'Make more money.',
        points: [
          { icon: Search, text: 'Businesses looking for your routes find you on BOL' },
          { icon: PhoneOff, text: 'Take more bookings without more phone calls' },
          { icon: Wallet, text: 'Free to join while we’re starting' },
        ],
      }
    : {
        title: 'Find the right logistics company',
        accent: 'for your goods.',
        points: [
          { icon: CircleDollarSign, text: 'See the price first' },
          { icon: MapPinned, text: 'Track it till it reaches' },
          { icon: BadgeCheck, text: 'Know who is carrying your goods' },
        ],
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
        <h1 class="text-[clamp(2rem,3.2vw,2.75rem)] leading-[1.06] font-semibold tracking-[-0.04em] text-white">
          {{ panel.title }}
          <span class="block text-accent-300">{{ panel.accent }}</span>
        </h1>
        <ul class="mt-8 space-y-2.5">
          <li
            v-for="item in panel.points"
            :key="item.text"
            class="flex items-center gap-3 rounded-xl border border-white/10 bg-white/5 px-3.5 py-3 text-[14px] font-semibold text-white/85 backdrop-blur-sm"
          >
            <IconTile tone="on-dark" size="sm" rounded="lg">
              <component :is="item.icon" :size="16" :stroke-width="2.1" />
            </IconTile>
            {{ item.text }}
          </li>
        </ul>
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
            <div class="h-1.5 w-full bg-accent-500" />
            <div class="p-6 sm:p-8">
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
