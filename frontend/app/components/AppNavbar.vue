<script setup lang="ts">
import { ArrowRight, Menu, X } from 'lucide-vue-next'

const open = ref(false)
const route = useRoute()

const isProviderPage = computed(() => route.path.startsWith('/for-logistics-businesses'))

const links = computed(() =>
  isProviderPage.value
    ? [
        { label: 'How it works', to: '/for-logistics-businesses#how-it-works' },
        { label: 'Pricing', to: '/for-logistics-businesses#pricing' },
        { label: 'FAQs', to: '/for-logistics-businesses#provider-faq' },
        { label: 'Sending goods?', to: '/' },
      ]
    : [
        { label: 'How it works', to: '/#how-it-works' },
        { label: 'For logistics companies', to: '/for-logistics-businesses' },
        { label: 'FAQs', to: '/#faq' },
        { label: 'About us', to: '/about' },
      ],
)

const primaryCta = computed(() =>
  isProviderPage.value
    ? { label: 'Get started free', to: '/register?mode=company' }
    : { label: 'Check price', to: '/#rate-search' },
)

// A link is only "current" when it opens a page, not an in-page section.
function isCurrent(to: string) {
  return !to.includes('#') && route.path === to
}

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
  <header class="site-navbar sticky top-0 z-50 border-b">
    <div class="mx-auto flex h-[68px] max-w-[1200px] items-center justify-between gap-4 px-5 sm:px-8">
      <NuxtLink to="/" class="rounded-lg" aria-label="BOL home">
        <AppLogo :size="38" />
      </NuxtLink>

      <nav class="hidden items-center gap-1 lg:flex" aria-label="Primary">
        <NuxtLink
          v-for="link in links"
          :key="link.label"
          :to="link.to"
          class="inline-flex min-h-10 items-center rounded-lg px-3 py-2 text-[14px] font-medium text-ink-900/70 transition hover:bg-ink-900/5 hover:text-ink-900 dark:hover:bg-white/10"
          :aria-current="isCurrent(link.to) ? 'page' : undefined"
        >
          {{ link.label }}
        </NuxtLink>
      </nav>

      <div class="hidden items-center gap-2 lg:flex">
        <ThemeToggle />
        <AppButton to="/login" variant="ghost">Sign in</AppButton>
        <NuxtLink
          :to="primaryCta.to"
          class="inline-flex min-h-10 items-center gap-2 rounded-full bg-accent-500 px-4 py-2.5 text-[14px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600"
        >
          {{ primaryCta.label }}
          <ArrowRight :size="15" />
        </NuxtLink>
      </div>

      <div class="flex items-center gap-2 lg:hidden">
        <ThemeToggle />
        <button
          type="button"
          class="flex size-11 items-center justify-center rounded-lg border border-ink-900/15 bg-surface text-ink-900 transition hover:border-ink-900/35"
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

    <div v-show="open" id="mobile-menu" class="border-t border-ink-900/8 bg-canvas lg:hidden">
      <nav class="mx-auto max-w-[1200px] px-5 py-3 sm:px-8" aria-label="Mobile">
        <ul class="grid gap-1 py-2">
          <li v-for="link in links" :key="link.label">
            <NuxtLink
              :to="link.to"
              class="flex min-h-12 items-center justify-between rounded-lg px-2 text-[16px] font-medium text-ink-900/80 transition hover:bg-ink-900/5"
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
