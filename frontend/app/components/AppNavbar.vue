<script setup lang="ts">
import { ArrowRight, Menu, X } from 'lucide-vue-next'

const open = ref(false)
const route = useRoute()

const isProviderPage = computed(() => route.path.startsWith('/for-logistics-businesses'))

const links = computed(() => [
  { label: 'Send a package', to: '/#rate-search' },
  { label: 'How it works', to: '/#how-it-works' },
  { label: 'For logistics businesses', to: '/for-logistics-businesses' },
  {
    label: 'FAQ',
    to: isProviderPage.value ? '/for-logistics-businesses#provider-faq' : '/#faq',
  },
])

const primaryCta = computed(() =>
  isProviderPage.value
    ? { label: 'Get started free', to: '/register?mode=company' }
    : { label: 'Compare rates', to: '/#rate-search' },
)

watch(
  () => route.fullPath,
  () => {
    open.value = false
  },
)

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') open.value = false
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <header class="site-navbar sticky top-0 z-50 border-b backdrop-blur-xl">
    <div class="mx-auto flex h-[68px] max-w-[1200px] items-center justify-between gap-4 px-5 sm:px-8">
      <NuxtLink to="/" class="rounded-lg" aria-label="based on logistics — home">
        <AppLogo :size="34" />
      </NuxtLink>

      <nav class="hidden items-center gap-1 lg:flex" aria-label="Primary">
        <NuxtLink
          v-for="link in links"
          :key="link.label"
          :to="link.to"
          class="rounded-full px-3 py-2 text-[13px] font-medium text-ink-900/65 transition hover:bg-brand-50 hover:text-ink-900 dark:hover:bg-white/5"
        >
          {{ link.label }}
        </NuxtLink>
      </nav>

      <div class="hidden items-center gap-2 lg:flex">
        <ThemeToggle />
        <AppButton to="/login" variant="ghost">Sign in</AppButton>
        <NuxtLink
          :to="primaryCta.to"
          class="inline-flex items-center gap-2 rounded-full bg-accent-500 px-4 py-2.5 text-[14px] font-semibold text-white shadow-[0_12px_26px_-16px_rgba(255,122,0,0.8)] transition hover:-translate-y-0.5 hover:bg-accent-400 hover:shadow-[0_16px_30px_-16px_rgba(255,122,0,0.9)]"
        >
          {{ primaryCta.label }}
          <ArrowRight :size="15" />
        </NuxtLink>
      </div>

      <div class="flex items-center gap-2 lg:hidden">
        <ThemeToggle />
        <button
          type="button"
          class="flex size-10 items-center justify-center rounded-xl border border-ink-900/12 bg-surface text-ink-900 transition hover:border-accent-500/40"
          :aria-expanded="open"
          aria-controls="mobile-menu"
          :aria-label="open ? 'Close menu' : 'Open menu'"
          @click="open = !open"
        >
          <X v-if="open" :size="20" />
          <Menu v-else :size="20" />
        </button>
      </div>
    </div>

    <div v-show="open" id="mobile-menu" class="border-t border-ink-900/8 bg-canvas/95 backdrop-blur-xl lg:hidden">
      <nav class="mx-auto max-w-[1200px] px-5 py-3 sm:px-8" aria-label="Mobile">
        <ul class="divide-y divide-ink-900/6">
          <li v-for="link in links" :key="link.label">
            <NuxtLink
              :to="link.to"
              class="flex items-center justify-between py-3 text-[15px] font-medium text-ink-900/80"
              @click="open = false"
            >
              {{ link.label }}
              <ArrowRight :size="15" class="text-ink-900/30" />
            </NuxtLink>
          </li>
        </ul>
        <div class="flex flex-col gap-2 pt-4 pb-2">
          <AppButton :to="primaryCta.to" size="lg" block>{{ primaryCta.label }}</AppButton>
          <AppButton to="/login" variant="secondary" size="lg" block>Sign in</AppButton>
        </div>
      </nav>
    </div>
  </header>
</template>
