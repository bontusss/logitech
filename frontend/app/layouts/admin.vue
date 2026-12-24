<script setup lang="ts">
import {
  Building2,
  CalendarCheck,
  Handshake,
  History,
  Landmark,
  Layers,
  LayoutDashboard,
  Lock,
  LogOut,
  Mail,
  Menu,
  MessageCircle,
  Percent,
  Settings,
  ShieldCheck,
  Truck,
  Users,
  X,
} from 'lucide-vue-next'
import type { Component } from 'vue'

interface AdminNavItem {
  label: string
  to: string
  icon: Component
  active: (path: string) => boolean
}

const { user, logout } = useAuth()
const route = useRoute()

const mobileOpen = ref(false)

interface AdminNavGroup {
  label: string
  items: AdminNavItem[]
}

const navGroups: AdminNavGroup[] = [
  {
    label: 'Menu',
    items: [
      {
        label: 'Overview',
        to: '/admin',
        icon: LayoutDashboard,
        active: (path) => path === '/admin',
      },
      {
        label: 'Customers',
        to: '/admin/customers',
        icon: Users,
        active: (path) => path === '/admin/customers',
      },
      {
        label: 'Admins',
        to: '/admin/admins',
        icon: ShieldCheck,
        active: (path) => path === '/admin/admins',
      },
      {
        label: 'Businesses & providers',
        to: '/admin/businesses',
        icon: Building2,
        active: (path) => path === '/admin/businesses' || path.startsWith('/admin/businesses/'),
      },
      {
        label: 'Settlements',
        to: '/admin/settlements',
        icon: Landmark,
        active: (path) => path === '/admin/settlements',
      },
      {
        label: 'Email',
        to: '/admin/emails',
        icon: Mail,
        active: (path) => path === '/admin/emails',
      },
      {
        label: 'Shipment chats',
        to: '/admin/shipment-chats',
        icon: MessageCircle,
        active: (path) => path === '/admin/shipment-chats',
      },
      {
        label: 'Partnership enquiries',
        to: '/admin/partnership-enquiries',
        icon: Handshake,
        active: (path) => path === '/admin/partnership-enquiries',
      },
      {
        label: 'Activity logs',
        to: '/admin/activity',
        icon: History,
        active: (path) => path === '/admin/activity',
      },
    ],
  },
  {
    label: 'Settings',
    items: [
      {
        label: 'Commission',
        to: '/admin/settings',
        icon: Percent,
        active: (path) => path === '/admin/settings' || path === '/admin/settings/',
      },
      {
        label: 'Partner carriers',
        to: '/admin/settings/partner-carriers',
        icon: Truck,
        active: (path) => path === '/admin/settings/partner-carriers',
      },
      {
        label: 'Booking',
        to: '/admin/settings/booking',
        icon: CalendarCheck,
        active: (path) => path === '/admin/settings/booking',
      },
      {
        label: 'Pages & sections',
        to: '/admin/settings/sections',
        icon: Layers,
        active: (path) => path === '/admin/settings/sections',
      },
      {
        label: 'Security',
        to: '/admin/settings/security',
        icon: Lock,
        active: (path) => path === '/admin/settings/security',
      },
    ],
  },
]

const pageTitle = computed(() => {
  const current = navGroups
    .flatMap((group) => group.items)
    .find((item) => item.active(route.path))
  return current?.label ?? 'Platform admin'
})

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

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
  },
)
</script>

<template>
  <div class="admin-shell min-h-dvh bg-canvas text-ink-900">
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-40 bg-ink-950/40 lg:hidden"
      @click="mobileOpen = false"
    />

    <aside
      id="admin-sidebar"
      class="app-sidebar fixed inset-y-0 left-0 z-50 flex w-[264px] flex-col border-r transition-transform duration-200 lg:translate-x-0"
      :class="mobileOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="flex h-16 items-center justify-between border-b border-ink-900/8 px-4">
        <NuxtLink to="/admin" aria-label="BOL platform administration">
          <AppLogo :size="32" />
        </NuxtLink>
        <button
          type="button"
          class="flex size-11 items-center justify-center rounded-lg text-ink-900/40 hover:bg-ink-900/5 lg:hidden"
          aria-label="Close navigation"
          @click="mobileOpen = false"
        >
          <X :size="18" />
        </button>
      </div>

      <div class="px-3 pt-3">
        <span class="inline-flex items-center gap-1.5 rounded-full border border-ink-900/10 bg-surface px-2.5 py-1 text-[10px] font-semibold text-ink-900/70 dark:border-white/10 dark:bg-white/5">
          <ShieldCheck :size="12" />
          Platform admin
        </span>
      </div>

      <nav class="flex-1 overflow-y-auto px-3 py-5" aria-label="Admin sections">
        <section
          v-for="(group, index) in navGroups"
          :key="group.label"
          :class="index > 0 ? 'mt-6' : ''"
        >
          <p class="flex items-center gap-1.5 px-2 text-[10px] font-semibold text-ink-900/40">
            <Settings v-if="group.label === 'Settings'" :size="11" />
            {{ group.label }}
          </p>
          <ul class="mt-2 space-y-0.5">
            <li v-for="item in group.items" :key="item.to">
              <NuxtLink
                :to="item.to"
                :aria-current="item.active(route.path) ? 'page' : undefined"
                class="sidebar-link flex min-h-11 items-center gap-2.5 rounded-xl px-2 py-2 text-[13px] font-medium"
                :class="item.active(route.path) ? 'sidebar-link--active' : 'text-ink-900/65 hover:bg-brand-50 hover:text-ink-900 dark:hover:bg-white/5'"
              >
                <span class="sidebar-icon">
                  <component :is="item.icon" :size="14" />
                </span>
                <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
              </NuxtLink>
            </li>
          </ul>
        </section>
      </nav>

      <div class="border-t border-ink-900/8 p-3">
        <div class="flex items-center gap-2.5 px-2 py-1.5">
          <span class="flex size-8 shrink-0 items-center justify-center rounded-xl bg-accent-500 text-[10px] font-semibold text-ink-950 shadow-sm shadow-accent-500/25">
            {{ initials }}
          </span>
          <span class="min-w-0">
            <span class="block truncate text-[12px] font-semibold">{{ user?.full_name }}</span>
            <span class="block truncate text-[10px] text-ink-900/45 capitalize">
              {{ user?.platform_role?.replace('_', ' ') }}
            </span>
          </span>
        </div>
      </div>
    </aside>

    <div class="lg:pl-[264px]">
      <header class="app-topbar sticky top-0 z-30 border-b">
        <div class="flex h-16 items-center gap-3 px-4 sm:px-6">
          <button
            type="button"
            class="flex size-11 items-center justify-center rounded-lg border border-ink-900/10 lg:hidden"
            aria-label="Open navigation"
            :aria-expanded="mobileOpen"
            aria-controls="admin-sidebar"
            @click="mobileOpen = true"
          >
            <Menu :size="18" />
          </button>

          <div class="min-w-0">
            <p class="truncate text-[13px] font-semibold tracking-[-0.01em]">{{ pageTitle }}</p>
            <p class="truncate text-[10.5px] text-ink-900/40">Platform administration</p>
          </div>

          <NotificationBell class="ml-auto" />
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
      </header>

      <main class="relative mx-auto max-w-[1180px] px-4 py-6 sm:px-6 sm:py-8">
        <slot />
      </main>
    </div>
  </div>
</template>
