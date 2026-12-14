<script setup lang="ts">
import { LogOut, ShieldCheck } from 'lucide-vue-next'

const { user, logout } = useAuth()
const route = useRoute()

async function handleLogout() {
  await logout()
  await navigateTo('/admin/login')
}

const initials = computed(() => {
  const name = user.value?.full_name ?? ''
  return (
    name
      .split(' ')
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('') || 'AD'
  )
})
</script>

<template>
  <div class="admin-shell min-h-dvh text-ink-900">
    <header class="app-topbar sticky top-0 z-30 border-b">
      <div class="mx-auto flex min-h-16 max-w-[1180px] flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2 sm:h-16 sm:flex-nowrap sm:px-6 sm:py-0">
        <NuxtLink to="/admin" class="rounded-lg" aria-label="BOL platform administration">
          <AppLogo :size="32" />
        </NuxtLink>
        <span class="hidden items-center gap-1.5 rounded-full border border-ink-900/10 bg-surface px-2.5 py-1 text-[10px] font-semibold text-ink-900/70 sm:inline-flex dark:border-white/10 dark:bg-white/5">
          <ShieldCheck :size="12" />
          Platform admin
        </span>

        <nav class="order-3 flex w-full items-center gap-1 sm:order-none sm:ml-2 sm:w-auto">
          <NuxtLink
            to="/admin"
            class="inline-flex min-h-11 items-center rounded-lg px-2.5 py-1.5 text-[11.5px] font-medium transition sm:min-h-9"
            :aria-current="route.path === '/admin' ? 'page' : undefined"
            :class="route.path === '/admin' ? 'bg-canvas text-ink-900 dark:bg-white/10' : 'text-ink-900/55 hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/5'"
          >
            Overview
          </NuxtLink>
          <NuxtLink
            to="/admin/businesses"
            class="inline-flex min-h-11 items-center rounded-lg px-2.5 py-1.5 text-[11.5px] font-medium transition sm:min-h-9"
            :aria-current="route.path.startsWith('/admin/businesses') ? 'page' : undefined"
            :class="route.path.startsWith('/admin/businesses') ? 'bg-canvas text-ink-900 dark:bg-white/10' : 'text-ink-900/55 hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/5'"
          >
            Businesses
          </NuxtLink>
          <NuxtLink
            to="/admin/settlements"
            class="inline-flex min-h-11 items-center rounded-lg px-2.5 py-1.5 text-[11.5px] font-medium transition sm:min-h-9"
            :aria-current="route.path === '/admin/settlements' ? 'page' : undefined"
            :class="route.path === '/admin/settlements' ? 'bg-canvas text-ink-900 dark:bg-white/10' : 'text-ink-900/55 hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/5'"
          >
            Settlements
          </NuxtLink>
          <NuxtLink
            to="/admin/emails"
            class="inline-flex min-h-11 items-center rounded-lg px-2.5 py-1.5 text-[11.5px] font-medium transition sm:min-h-9"
            :aria-current="route.path === '/admin/emails' ? 'page' : undefined"
            :class="route.path === '/admin/emails' ? 'bg-canvas text-ink-900 dark:bg-white/10' : 'text-ink-900/55 hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/5'"
          >
            Email
          </NuxtLink>
        </nav>

        <div class="ml-auto flex items-center gap-2.5">
          <div class="hidden text-right sm:block">
            <p class="max-w-[180px] truncate text-[11.5px] font-semibold">{{ user?.full_name }}</p>
            <p class="text-[10px] text-ink-900/45 capitalize">
              {{ user?.platform_role?.replace('_', ' ') }}
            </p>
          </div>
          <span class="flex size-8 items-center justify-center rounded-xl bg-accent-500 text-[10px] font-semibold text-white shadow-sm shadow-accent-500/25">
            {{ initials }}
          </span>
          <NotificationBell />
          <ThemeToggle />
          <button
            type="button"
            class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-2.5 py-2 text-[11.5px] font-medium transition hover:border-accent-500/40 hover:text-ink-900 dark:bg-white/5"
            @click="handleLogout"
          >
            <LogOut :size="14" />
            <span class="hidden sm:inline">Sign out</span>
          </button>
        </div>
      </div>
    </header>

    <main class="relative mx-auto max-w-[1180px] px-4 py-6 sm:px-6 sm:py-8">
      <slot />
    </main>
  </div>
</template>
