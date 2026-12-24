<script setup lang="ts">
import {
  Activity,
  ArrowRight,
  ArrowUpRight,
  Blocks,
  BookOpen,
  ChevronDown,
  Code2,
  Handshake,
  History,
  Info,
  LifeBuoy,
  Mail,
  Menu,
  Newspaper,
  Palette,
  Tag,
  X,
} from 'lucide-vue-next'
import type { Component } from 'vue'

const open = ref(false)
const openGroup = ref('')
const route = useRoute()

const headerRef = ref<HTMLElement | null>(null)
const mobileButtonRef = ref<HTMLButtonElement | null>(null)
const mobileCloseRef = ref<HTMLButtonElement | null>(null)

const isScrolled = ref(false)
const isHidden = ref(false)

const isProviderPage = computed(() => route.path.startsWith('/for-logistics-businesses'))

interface NavItem {
  label: string
  to: string
  description: string
  icon: Component
}

interface NavLink {
  label: string
  to: string
  icon: Component
  blurb?: string
  items?: NavItem[]
  cta?: {
    title: string
    text: string
    label: string
    to: string
    icon: Component
  }
}

const menu: NavLink[] = [
  {
    label: 'Company',
    to: '/about',
    icon: Info,
    blurb: 'Who we are, what we are building and how to work with us.',
    items: [
      { label: 'About us', to: '/about', description: 'The story and the team behind BOL.', icon: Info },
      { label: 'Blog', to: '/blog', description: 'Ideas and updates from the logistics world.', icon: Newspaper },
      { label: 'Changelog', to: '/changelog', description: 'New features and product changes.', icon: History },
      { label: 'Partnership', to: '/partnership', description: 'Build a logistics programme with us.', icon: Handshake },
      { label: 'Brand assets', to: '/brand-assets', description: 'Logos, colours and usage rules.', icon: Palette },
      { label: 'Pricing', to: '/pricing', description: 'See how BOL pricing works.', icon: Tag },
    ],
    cta: {
      title: 'Have an idea for a partnership?',
      text: 'Tell us what you want to build. We will tell you if it fits.',
      label: 'Explore partnerships',
      to: '/partnership',
      icon: Handshake,
    },
  },
  {
    label: 'Support',
    to: '/help-desk',
    icon: LifeBuoy,
    blurb: 'Help, answers and ways to reach a person when you need one.',
    items: [
      { label: 'Help desk', to: '/help-desk', description: 'Answers to common questions.', icon: LifeBuoy },
      { label: 'System status', to: '/system-status', description: 'Check how BOL services are running.', icon: Activity },
      { label: 'Documentation', to: '/documentation', description: 'Guides for using BOL every day.', icon: BookOpen },
      { label: 'Contact us', to: '/contact-us', description: 'Send a message to the team.', icon: Mail },
    ],
    cta: {
      title: 'Need a hand?',
      text: 'Send a message and the support team will get back to you.',
      label: 'Contact the team',
      to: '/contact-us',
      icon: Mail,
    },
  },
  {
    label: 'Developers',
    to: '/api-docs',
    icon: Code2,
    blurb: 'Build on BOL with our API and embeddable tools.',
    items: [
      { label: 'API docs', to: '/api-docs', description: 'Endpoints, keys and examples.', icon: Code2 },
      { label: 'Widgets', to: '/widgets', description: 'Add BOL tools to your own site.', icon: Blocks },
    ],
    cta: {
      title: 'Build on BOL',
      text: 'Start with the API docs and connect shipping to your product.',
      label: 'Read the API docs',
      to: '/api-docs',
      icon: Code2,
    },
  },
  { label: 'Pricing', to: '/pricing', icon: Tag },
]

const primaryCta = computed(() =>
  isProviderPage.value
    ? { label: 'Get started free', to: '/register?mode=company' }
    : { label: 'Check price', to: '/#rate-search' },
)

const activeGroup = computed(() => menu.find((item) => item.label === openGroup.value && item.items) ?? null)

// A link is only "current" when it opens a page, not an in-page section.
function isCurrent(to: string) {
  return !to.includes('#') && route.path === to
}

function isGroupCurrent(item: NavLink) {
  if (isCurrent(item.to)) return true
  return (item.items ?? []).some((child) => isCurrent(child.to))
}

// ---- Desktop menu ----
let closeTimer: ReturnType<typeof setTimeout> | null = null

function clearCloseTimer() {
  if (closeTimer !== null) {
    clearTimeout(closeTimer)
    closeTimer = null
  }
}

function openDesktop(label: string) {
  clearCloseTimer()
  openGroup.value = label
}

function scheduleClose() {
  clearCloseTimer()
  closeTimer = setTimeout(() => {
    openGroup.value = ''
    closeTimer = null
  }, 140)
}

function toggleDesktop(label: string) {
  clearCloseTimer()
  openGroup.value = openGroup.value === label ? '' : label
}

function closeDesktop() {
  clearCloseTimer()
  openGroup.value = ''
}

function onDesktopFocusOut(event: FocusEvent) {
  const next = event.relatedTarget as Node | null
  if (!next || !headerRef.value?.contains(next)) closeDesktop()
}

// ---- Mobile sheet ----
let previousBodyOverflow = ''
let previousHtmlOverflow = ''

function openMobile() {
  open.value = true
  closeDesktop()
  previousBodyOverflow = document.body.style.overflow
  previousHtmlOverflow = document.documentElement.style.overflow
  document.body.style.overflow = 'hidden'
  document.documentElement.style.overflow = 'hidden'
  nextTick(() => mobileCloseRef.value?.focus())
}

function closeMobile(restoreFocus = true) {
  if (!open.value) return
  open.value = false
  document.body.style.overflow = previousBodyOverflow
  document.documentElement.style.overflow = previousHtmlOverflow
  if (restoreFocus) nextTick(() => mobileButtonRef.value?.focus())
}

// ---- Scroll behaviour ----
let lastScroll = 0

function onScroll() {
  const y = Math.max(0, window.scrollY)
  isScrolled.value = y > 8
  const delta = y - lastScroll
  if (y <= 96) isHidden.value = false
  else if (delta > 6 && !openGroup.value && !open.value) isHidden.value = true
  else if (delta < -6) isHidden.value = false
  lastScroll = y
}

function onKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  if (open.value) closeMobile()
  else if (openGroup.value) closeDesktop()
}

function onDocumentPointerDown(event: MouseEvent) {
  const target = event.target as Node | null
  if (openGroup.value && target && !headerRef.value?.contains(target)) closeDesktop()
}

watch(
  () => route.fullPath,
  () => {
    closeDesktop()
    closeMobile(false)
  },
)

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
  window.addEventListener('keydown', onKeydown)
  document.addEventListener('mousedown', onDocumentPointerDown)
  onScroll()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  window.removeEventListener('keydown', onKeydown)
  document.removeEventListener('mousedown', onDocumentPointerDown)
  clearCloseTimer()
  if (open.value) {
    document.body.style.overflow = previousBodyOverflow
    document.documentElement.style.overflow = previousHtmlOverflow
  }
})
</script>

<template>
  <header
    ref="headerRef"
    class="site-navbar sticky top-0 z-50 border-b transition-[transform,background-color,box-shadow] duration-200 ease-out motion-reduce:transition-none"
    :class="[
      isHidden && !open ? '-translate-y-full' : 'translate-y-0',
      isScrolled || activeGroup ? 'is-scrolled' : '',
    ]"
    @mouseleave="scheduleClose"
  >
    <div class="mx-auto flex h-[68px] max-w-[1200px] items-center justify-between gap-4 px-5 sm:px-8">
      <NuxtLink to="/" class="rounded-lg" aria-label="BOL home" @click="closeDesktop">
        <AppLogo :size="38" />
      </NuxtLink>

      <nav class="hidden items-center gap-0.5 lg:flex" aria-label="Primary" @focusout="onDesktopFocusOut">
        <template v-for="item in menu" :key="item.label">
          <div v-if="item.items" class="relative">
            <button
              type="button"
              class="nav-trigger inline-flex min-h-10 items-center gap-1.5 rounded-lg px-3 py-2 text-[14px] font-medium transition focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
              :class="activeGroup?.label === item.label || isGroupCurrent(item) ? 'is-active text-ink-900' : 'text-ink-900/65 hover:text-ink-900'"
              :aria-expanded="activeGroup?.label === item.label"
              aria-controls="nav-panel"
              aria-haspopup="true"
              @mouseenter="openDesktop(item.label)"
              @focus="openDesktop(item.label)"
              @click="toggleDesktop(item.label)"
            >
              {{ item.label }}
              <ChevronDown
                :size="13"
                class="text-ink-900/40 transition duration-200 motion-reduce:transition-none"
                :class="activeGroup?.label === item.label ? 'rotate-180' : ''"
              />
            </button>
          </div>
          <NuxtLink
            v-else
            :to="item.to"
            class="nav-trigger inline-flex min-h-10 items-center rounded-lg px-3 py-2 text-[14px] font-medium transition focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
            :class="isCurrent(item.to) ? 'is-active text-ink-900' : 'text-ink-900/65 hover:text-ink-900'"
            :aria-current="isCurrent(item.to) ? 'page' : undefined"
            @mouseenter="closeDesktop"
            @click="closeDesktop"
          >
            {{ item.label }}
          </NuxtLink>
        </template>
      </nav>

      <div class="hidden items-center gap-2 lg:flex">
        <ThemeToggle />
        <AppButton to="/login" variant="ghost">Sign in</AppButton>
        <NuxtLink
          :to="primaryCta.to"
          class="inline-flex min-h-10 items-center gap-2 rounded-full bg-accent-500 px-4 py-2.5 text-[14px] font-bold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none"
        >
          {{ primaryCta.label }}
          <ArrowRight :size="15" />
        </NuxtLink>
      </div>

      <div class="flex items-center gap-2 lg:hidden">
        <ThemeToggle />
        <button
          ref="mobileButtonRef"
          type="button"
          class="flex size-11 items-center justify-center rounded-full border border-ink-900/12 bg-surface text-ink-900 transition hover:border-ink-900/30 active:scale-95 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
          :aria-expanded="open"
          aria-controls="mobile-menu"
          aria-label="Open menu"
          @click="openMobile"
        >
          <Menu :size="19" />
        </button>
      </div>
    </div>

    <!-- Desktop dispatch panel -->
    <Transition name="nav-scrim">
      <div
        v-if="activeGroup"
        class="fixed inset-x-0 top-[68px] bottom-0 z-40 hidden bg-ink-950/35 backdrop-blur-[2px] lg:block"
        aria-hidden="true"
        @click="closeDesktop"
      />
    </Transition>

    <Transition name="nav-mega">
      <div
        v-if="activeGroup"
        id="nav-panel"
        class="nav-mega absolute inset-x-0 top-full z-50 hidden border-b border-ink-900/10 bg-surface shadow-[0_24px_48px_-24px_rgb(22_23_26/0.22)] lg:block"
        @mouseenter="clearCloseTimer"
      >
        <div class="mx-auto grid max-w-[1200px] gap-8 px-5 py-8 sm:px-8 lg:grid-cols-[minmax(0,0.72fr)_minmax(0,1.45fr)_minmax(0,0.85fr)] lg:gap-10">
          <div>
            <span class="flex size-9 items-center justify-center rounded-xl bg-ink-950 text-accent-500">
              <component :is="activeGroup.icon" :size="17" />
            </span>
            <h2 class="display mt-4 text-[clamp(1.5rem,2vw,1.9rem)] text-ink-900">
              {{ activeGroup.label }}
            </h2>
            <p class="mt-2 max-w-[30ch] text-[13px] leading-[1.65] text-ink-900/60">
              {{ activeGroup.blurb }}
            </p>
            <NuxtLink
              :to="activeGroup.to"
              class="mt-5 inline-flex min-h-10 items-center gap-1.5 text-[12.5px] font-semibold text-ink-900 underline decoration-accent-500 decoration-2 underline-offset-4 hover:opacity-75 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none"
              @click="closeDesktop"
            >
              Open {{ activeGroup.label }} overview
              <ArrowUpRight :size="13" />
            </NuxtLink>
          </div>

          <ul class="grid content-start gap-1 sm:grid-cols-2">
            <li v-for="child in activeGroup.items" :key="child.to">
              <NuxtLink
                :to="child.to"
                class="group/link flex min-h-[62px] items-start gap-3 rounded-xl px-3 py-2.5 transition hover:bg-canvas focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                :class="isCurrent(child.to) ? 'bg-canvas' : ''"
                :aria-current="isCurrent(child.to) ? 'page' : undefined"
                @click="closeDesktop"
              >
                <span
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg border border-ink-900/10 bg-surface text-ink-900/65 transition group-hover/link:border-ink-950 group-hover/link:bg-ink-950 group-hover/link:text-accent-500 motion-reduce:transition-none"
                >
                  <component :is="child.icon" :size="16" />
                </span>
                <span class="min-w-0">
                  <span class="flex items-center gap-1 text-[13.5px] leading-tight font-semibold text-ink-900">
                    {{ child.label }}
                    <ArrowUpRight
                      :size="12"
                      class="shrink-0 -translate-x-0.5 text-ink-900/40 opacity-0 transition group-hover/link:translate-x-0 group-hover/link:opacity-100 motion-reduce:transition-none"
                    />
                  </span>
                  <span class="mt-1 block text-[11.5px] leading-snug text-ink-900/55">{{ child.description }}</span>
                </span>
              </NuxtLink>
            </li>
          </ul>

          <div
            v-if="activeGroup.cta"
            class="flex flex-col justify-between rounded-2xl bg-ink-950 p-5 text-white"
          >
            <div>
              <span class="flex size-9 items-center justify-center rounded-xl bg-accent-500 text-ink-950">
                <component :is="activeGroup.cta.icon" :size="17" />
              </span>
              <p class="mt-4 text-[15px] leading-snug font-semibold">{{ activeGroup.cta.title }}</p>
              <p class="mt-1.5 text-[12.5px] leading-relaxed text-white/70">{{ activeGroup.cta.text }}</p>
            </div>
            <NuxtLink
              :to="activeGroup.cta.to"
              class="mt-5 inline-flex min-h-11 items-center justify-between gap-2 rounded-full bg-white/10 px-4 text-[12.5px] font-semibold text-white transition hover:bg-accent-500 hover:text-ink-950 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none"
              @click="closeDesktop"
            >
              {{ activeGroup.cta.label }}
              <ArrowRight :size="14" />
            </NuxtLink>
          </div>
        </div>
      </div>
    </Transition>
  </header>

  <!-- Mobile full-screen sheet -->
  <Teleport to="body">
    <Transition name="nav-sheet">
      <div
        v-if="open"
        id="mobile-menu"
        class="fixed inset-0 z-[70] flex h-dvh flex-col bg-canvas text-ink-900 lg:hidden"
        role="dialog"
        aria-modal="true"
        aria-label="Site menu"
      >
        <div class="flex h-[68px] shrink-0 items-center justify-between gap-3 border-b border-ink-900/10 px-5 sm:px-8">
          <NuxtLink to="/" class="rounded-lg" aria-label="BOL home" @click="closeMobile(false)">
            <AppLogo :size="38" />
          </NuxtLink>
          <div class="flex items-center gap-1.5">
            <ThemeToggle />
            <button
              ref="mobileCloseRef"
              type="button"
              class="flex size-11 items-center justify-center rounded-full border border-ink-900/12 bg-surface text-ink-900 transition hover:border-ink-900/30 active:scale-95 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
              aria-label="Close menu"
              @click="closeMobile()"
            >
              <X :size="19" />
            </button>
          </div>
        </div>

        <nav class="flex-1 overflow-y-auto overscroll-contain px-5 py-6 sm:px-8" aria-label="Mobile">
          <div class="mx-auto grid max-w-[560px] gap-8">
            <section v-for="item in menu" :key="item.label">
              <template v-if="item.items">
                <div class="flex items-baseline justify-between gap-3">
                  <h2 class="display text-[22px] text-ink-900">{{ item.label }}</h2>
                  <span class="text-[11px] text-ink-900/40">{{ item.items.length }} links</span>
                </div>
                <p class="mt-1 max-w-[42ch] text-[12.5px] leading-relaxed text-ink-900/55">{{ item.blurb }}</p>
                <div class="mt-3.5 grid grid-cols-2 gap-2">
                  <NuxtLink
                    v-for="child in item.items"
                    :key="child.to"
                    :to="child.to"
                    class="flex min-h-[68px] flex-col justify-between gap-2 rounded-2xl border border-ink-900/10 bg-surface p-3 transition active:scale-[0.985] focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                    :class="isCurrent(child.to) ? 'border-brand-500/60' : ''"
                    :aria-current="isCurrent(child.to) ? 'page' : undefined"
                    @click="closeMobile(false)"
                  >
                    <span class="flex items-center justify-between">
                      <span class="flex size-8 items-center justify-center rounded-lg bg-canvas text-ink-900/70">
                        <component :is="child.icon" :size="15" />
                      </span>
                      <ArrowUpRight :size="14" class="text-ink-900/30" />
                    </span>
                    <span class="text-[13px] leading-tight font-semibold text-ink-900">{{ child.label }}</span>
                  </NuxtLink>
                </div>
              </template>

              <NuxtLink
                v-else
                :to="item.to"
                class="flex min-h-14 items-center justify-between gap-3 rounded-2xl border border-ink-900/10 bg-surface px-4 transition active:scale-[0.985] focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
                :class="isCurrent(item.to) ? 'border-brand-500/60' : ''"
                :aria-current="isCurrent(item.to) ? 'page' : undefined"
                @click="closeMobile(false)"
              >
                <span class="flex items-center gap-3">
                  <span class="flex size-8 items-center justify-center rounded-lg bg-canvas text-ink-900/70">
                    <component :is="item.icon" :size="15" />
                  </span>
                  <span class="text-[15px] font-semibold text-ink-900">{{ item.label }}</span>
                </span>
                <ArrowRight :size="16" class="text-ink-900/35" />
              </NuxtLink>
            </section>
          </div>
        </nav>

        <div class="shrink-0 border-t border-ink-900/10 bg-canvas px-5 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))] sm:px-8">
          <div class="mx-auto flex max-w-[560px] flex-col gap-2">
            <NuxtLink
              :to="primaryCta.to"
              class="inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-5 py-3 text-[14.5px] font-semibold text-ink-950 transition hover:bg-accent-400 active:scale-[0.99] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none"
              @click="closeMobile(false)"
            >
              {{ primaryCta.label }}
              <ArrowRight :size="15" />
            </NuxtLink>
            <NuxtLink
              to="/login"
              class="inline-flex min-h-12 w-full items-center justify-center rounded-full border border-ink-900/15 bg-surface px-5 py-3 text-[14.5px] font-semibold text-ink-900 transition hover:bg-canvas active:scale-[0.99] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 motion-reduce:transition-none"
              @click="closeMobile(false)"
            >
              Sign in
            </NuxtLink>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.site-navbar.is-scrolled {
  background-color: color-mix(in srgb, var(--color-canvas) 88%, transparent);
  backdrop-filter: blur(16px);
  box-shadow: 0 10px 30px -22px rgb(22 23 26 / 0.35);
}

/* Soft pill behind the open or current desktop link. */
.nav-trigger {
  position: relative;
  background-color: transparent;
}

.nav-trigger:hover {
  background-color: color-mix(in srgb, var(--color-ink-900) 6%, transparent);
}

.nav-trigger.is-active {
  background-color: color-mix(in srgb, var(--color-ink-900) 7%, transparent);
}

.nav-mega-enter-active,
.nav-mega-leave-active {
  transition:
    opacity 160ms ease,
    transform 220ms cubic-bezier(0.23, 1, 0.32, 1);
}

.nav-mega-enter-from,
.nav-mega-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

.nav-scrim-enter-active,
.nav-scrim-leave-active {
  transition: opacity 180ms ease;
}

.nav-scrim-enter-from,
.nav-scrim-leave-to {
  opacity: 0;
}

.nav-sheet-enter-active,
.nav-sheet-leave-active {
  transition:
    opacity 180ms ease,
    transform 260ms cubic-bezier(0.23, 1, 0.32, 1);
}

.nav-sheet-enter-from,
.nav-sheet-leave-to {
  opacity: 0;
  transform: translateY(14px) scale(0.985);
}

@media (prefers-reduced-motion: reduce) {
  .nav-mega-enter-active,
  .nav-mega-leave-active,
  .nav-scrim-enter-active,
  .nav-scrim-leave-active,
  .nav-sheet-enter-active,
  .nav-sheet-leave-active {
    transition: none;
  }
}
</style>
