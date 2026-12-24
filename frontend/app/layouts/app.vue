<script setup lang="ts">
import {
  Bell,
  Building2,
  CalendarCheck,
  ChartNoAxesColumnIncreasing,
  ChevronDown,
  ClipboardList,
  CreditCard,
  Download,
  FileText,
  Landmark,
  LayoutDashboard,
  LifeBuoy,
  LogOut,
  MapPin,
  Menu,
  Package,
  Palette,
  Handshake,
  Wallet,
  Search,
  Settings,
  ShieldCheck,
  Star,
  Truck,
  UserRound,
  Users,
  X,
} from 'lucide-vue-next'
import type { Component } from 'vue'

const route = useRoute()
const { user, logout } = useAuth()
const { companies, currentCompany, selectCompany } = useCompany()
const { detail: workspaceDetail, load: loadWorkspace } = useWorkspace()
const { canInstall, install: installPwa, initialize: initializePwaInstall } = usePwaInstall()

const mobileOpen = ref(false)
const companyOpen = ref(false)
const profileOpen = ref(false)
const installHelpOpen = ref(false)

const isCustomer = computed(() => user.value?.account_type === 'customer')
const companyStatus = computed(
  () => workspaceDetail.value?.company.status ?? currentCompany.value?.status,
)
const isVerified = computed(() => companyStatus.value === 'verified')
const isSuspended = computed(() => !isCustomer.value && companyStatus.value === 'suspended')

interface NavigationItem {
  label: string
  to: string
  icon: Component
  comingSoon?: boolean
  permission?: string
}

interface NavigationGroup {
  label: string
  items: NavigationItem[]
}

const navigationGroups = computed<NavigationGroup[]>(() => {
  if (isCustomer.value) {
    return [
      {
        label: 'Workspace',
        items: [
          { label: 'Overview', to: '/dashboard', icon: LayoutDashboard },
        ],
      },
      {
        label: 'Shipments',
        items: [
          { label: 'My Shipments', to: '/dashboard/customer/shipments', icon: Package },
          { label: 'Track Shipment', to: '/dashboard/customer/track', icon: MapPin },
          { label: 'Find Providers', to: '/dashboard/customer/providers', icon: Search },
          { label: 'Saved Quotes', to: '/dashboard/customer/quotes', icon: FileText },
        ],
      },
      {
        label: 'Personal',
        items: [
          { label: 'Address Book', to: '/dashboard/customer/addresses', icon: MapPin },
          { label: 'Favourite Providers', to: '/dashboard/customer/favourites', icon: Star },
          { label: 'Payments & Receipts', to: '/dashboard/customer/payments', icon: CreditCard },
        ],
      },
      {
        label: 'Support',
        items: [
          { label: 'Help & Support', to: '/dashboard/customer/support', icon: LifeBuoy },
          { label: 'Notifications', to: '/dashboard/customer/notifications', icon: Bell },
        ],
      },
      {
        label: 'Account',
        items: [
          { label: 'Settings', to: '/dashboard/customer/settings', icon: Settings },
        ],
      },
    ]
  }
  if (isSuspended.value) {
    return [{
      label: 'Workspace',
      items: [
        { label: 'Overview', to: '/dashboard', icon: LayoutDashboard },
      ],
    }]
  }
  if (!isVerified.value) {
    return [{
      label: 'Workspace',
      items: [
        { label: 'Overview', to: '/dashboard', icon: LayoutDashboard },
        { label: 'Onboarding', to: '/onboarding', icon: ClipboardList },
      ],
    }]
  }

  const groups: NavigationGroup[] = [
    {
      label: 'Workspace',
      items: [{ label: 'Overview', to: '/dashboard', icon: LayoutDashboard }],
    },
    {
      label: 'Operations',
      items: [
        { label: 'Deliveries', to: '/dashboard/deliveries', icon: Truck, permission: 'shipments.view' },
        { label: 'Customers', to: '/dashboard/customers', icon: Users, permission: 'staff.view' },
        { label: 'Requests', to: '/dashboard/requests', icon: ClipboardList, permission: 'bookings.manage' },
        { label: 'Analytics', to: '/dashboard/company/analytics', icon: ChartNoAxesColumnIncreasing, permission: 'reports.view' },
        { label: 'Settlements', to: '/dashboard/company/settlements', icon: Landmark, permission: 'reports.view' },
        { label: 'Drivers', to: '/dashboard/company/drivers', icon: UserRound, permission: 'staff.view' },
      ],
    },
    {
      label: 'Setup',
      items: [
        { label: 'Booking page', to: '/dashboard/company/booking', icon: CalendarCheck, permission: 'bookings.manage' },
        { label: 'Zones & Routes', to: '/dashboard/company/rates', icon: ClipboardList, permission: 'rates.view' },
        { label: 'Hubs', to: '/dashboard/company/branches', icon: MapPin, permission: 'branches.view' },
        { label: 'Partners', to: '/dashboard/company/partners', icon: Handshake, permission: 'partners.view' },
        { label: 'Settlements', to: '/dashboard/company/settlements', icon: Wallet, permission: 'partners.view' },
      ],
    },
    {
      label: 'Settings',
      items: [
        { label: 'Profile', to: '/dashboard/company', icon: Building2, permission: 'company.view' },
        { label: 'Branding', to: '/dashboard/company/branding', icon: Palette, permission: 'branding.manage' },
        { label: 'Staff', to: '/dashboard/company/staff', icon: Users, permission: 'staff.view' },
        { label: 'Roles & permissions', to: '/dashboard/company/roles', icon: ShieldCheck, permission: 'staff.roles.manage' },
        { label: 'Settings', to: '/dashboard/company/settings', icon: Settings, permission: 'company.settings.manage' },
      ],
    },
  ]
  return groups.map((group) => ({
    ...group,
    items: group.items.filter((item) =>
      !item.permission ||
      !workspaceDetail.value ||
      workspaceDetail.value.platform_access ||
      workspaceDetail.value.membership.permissions.includes(item.permission),
    ),
  }))
})

const initials = computed(() => {
  const name = user.value?.full_name ?? ''
  return (
    name
      .split(' ')
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('') || 'BO'
  )
})

function isActive(to: string) {
  if (to === '/dashboard') return route.path === to
  if (to === '/dashboard/company') return route.path === to
  return route.path === to || route.path.startsWith(`${to}/`)
}

const pageTitle = computed(() => {
  if (route.path.startsWith('/onboarding')) return 'Company onboarding'
  const activeItem = navigationGroups.value.flatMap((group) => group.items).find((item) => isActive(item.to))
  if (activeItem) return activeItem.label
  if (isCustomer.value) return 'Overview'
  return 'Workspace overview'
})

onMounted(() => {
  initializePwaInstall()
  if (currentCompany.value && !workspaceDetail.value) loadWorkspace()
})

async function installApp() {
  profileOpen.value = false
  const result = await installPwa()
  installHelpOpen.value = result === 'unavailable'
}

function chooseCompany(companyId: string) {
  selectCompany(companyId)
  companyOpen.value = false
  if (import.meta.client) window.location.assign('/dashboard')
}

async function handleLogout() {
  profileOpen.value = false
  await logout()
  await navigateTo('/login')
}

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
    profileOpen.value = false
    installHelpOpen.value = false
  },
)
</script>

<template>
  <div class="min-h-dvh bg-canvas text-ink-900">
    <!-- Mobile overlay -->
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-40 bg-ink-950/40 lg:hidden"
      @click="mobileOpen = false"
    />

    <aside
      id="workspace-sidebar"
      class="app-sidebar fixed inset-y-0 left-0 z-50 flex w-[264px] flex-col border-r transition-transform duration-200 lg:translate-x-0"
      :class="mobileOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="flex h-16 items-center justify-between border-b border-ink-900/8 px-4">
        <NuxtLink to="/dashboard" aria-label="BOL workspace">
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

      <div v-if="!isCustomer" class="relative px-3 pt-3">
        <button
          type="button"
          class="sidebar-company flex w-full items-center gap-2.5 rounded-xl border px-3 py-2.5 text-left transition hover:shadow-sm"
          :aria-expanded="companyOpen"
          @click="companyOpen = !companyOpen"
        >
          <span class="flex size-8 items-center justify-center rounded-lg bg-accent-500 text-[11px] font-semibold text-ink-950 shadow-sm shadow-accent-500/30">
            {{ (currentCompany?.company_name ?? 'B').slice(0, 1).toUpperCase() }}
          </span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-[12.5px] font-semibold">
              {{ currentCompany?.company_name ?? 'No company selected' }}
            </span>
            <span class="block truncate text-[10px] text-ink-900/40">
              {{ currentCompany?.roles?.[0]?.replace('_', ' ') ?? 'Marketplace account' }}
            </span>
          </span>
          <ChevronDown :size="14" class="shrink-0 text-ink-900/35 transition" :class="companyOpen ? 'rotate-180' : ''" />
        </button>

        <div
          v-if="companyOpen"
          class="absolute inset-x-3 top-[calc(100%+4px)] z-20 overflow-hidden rounded-lg border border-ink-900/10 bg-surface shadow-lg"
        >
          <button
            v-for="company in companies"
            :key="company.company_id"
            type="button"
            class="flex w-full items-center justify-between gap-2 px-3 py-2.5 text-left text-[12px] transition hover:bg-canvas"
            @click="chooseCompany(company.company_id)"
          >
            <span class="truncate">{{ company.company_name }}</span>
            <span
              v-if="company.company_id === currentCompany?.company_id"
              class="text-[10px] font-semibold text-accent-700 dark:text-accent-400"
            >
              Current
            </span>
          </button>
          <p v-if="companies.length === 0" class="px-3 py-2.5 text-[11.5px] text-ink-900/40">
            No companies yet.
          </p>
        </div>
      </div>

      <nav class="flex-1 overflow-y-auto px-3 py-5" aria-label="Workspace">
        <section v-for="group in navigationGroups" :key="group.label">
          <p
            class="px-2 text-[10px] font-semibold text-ink-900/40"
            :class="group.label !== 'Workspace' ? 'mt-6' : ''"
          >
            {{ group.label }}
          </p>
          <ul class="mt-2 space-y-0.5">
            <li v-for="item in group.items" :key="item.to">
              <NuxtLink
                :to="item.to"
                :aria-current="isActive(item.to) ? 'page' : undefined"
                class="sidebar-link flex min-h-11 items-center gap-2.5 rounded-xl px-2 py-2 text-[13px] font-medium"
                :class="isActive(item.to) ? 'sidebar-link--active' : 'text-ink-900/65 hover:bg-brand-50 hover:text-ink-900 dark:hover:bg-white/5'"
              >
                <span class="sidebar-icon">
                  <component :is="item.icon" :size="14" />
                </span>
                <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
                <span
                  v-if="item.comingSoon"
                  class="ml-auto shrink-0 rounded-full border border-accent-200/80 bg-accent-50 px-1.5 py-0.5 text-[8.5px] font-semibold text-accent-700"
                >
                  Soon
                </span>
              </NuxtLink>
            </li>
          </ul>
        </section>
      </nav>

      <div class="border-t border-ink-900/8 p-3">
        <NuxtLink
          to="/"
          class="sidebar-footer-link flex items-center gap-2 rounded-xl border border-ink-900/8 bg-surface/70 px-2.5 py-2 text-[12px] text-ink-900/55 hover:text-ink-900 dark:bg-white/5"
        >
          <span class="flex size-6 items-center justify-center rounded-lg bg-brand-50 text-brand-700 dark:bg-white/10">
            <UserRound :size="12" />
          </span>
          View public site
        </NuxtLink>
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
            aria-controls="workspace-sidebar"
            @click="mobileOpen = true"
          >
            <Menu :size="18" />
          </button>

          <div class="min-w-0">
            <p class="truncate text-[13px] font-semibold tracking-[-0.01em]">{{ pageTitle }}</p>
            <p class="truncate text-[10.5px] text-ink-900/40">
              {{ isCustomer ? 'Customer account' : (currentCompany?.company_name ?? 'BOL account') }}
            </p>
          </div>

          <NotificationBell class="ml-auto" />

          <ThemeToggle />

          <div v-if="canInstall" class="relative lg:hidden">
            <button
              type="button"
              class="flex size-11 items-center justify-center rounded-lg border border-accent-500/25 bg-accent-50 text-accent-700 transition hover:bg-accent-100 dark:bg-accent-500/10 dark:text-accent-300"
              aria-label="Install the BOL app"
              :aria-expanded="installHelpOpen"
              @click="installApp"
            >
              <Download :size="16" />
            </button>

            <div
              v-if="installHelpOpen"
              class="absolute right-0 top-[calc(100%+8px)] z-40 w-64 rounded-xl border border-ink-900/10 bg-surface p-3.5 shadow-xl"
            >
              <p class="text-[11.5px] font-semibold">Install the BOL app</p>
              <p class="mt-1.5 text-[10.5px] leading-relaxed text-ink-900/55">
                Open your browser menu and choose
                <strong class="font-semibold text-ink-900">Add to Home screen</strong>.
                On iPhone, tap Share then
                <strong class="font-semibold text-ink-900">Add to Home Screen</strong>.
              </p>
              <button
                type="button"
                class="mt-2.5 text-[10.5px] font-semibold text-brand-700 hover:text-brand-600"
                @click="installHelpOpen = false"
              >
                Got it
              </button>
            </div>
          </div>

          <div class="relative">
            <button
              type="button"
              class="flex min-h-11 items-center gap-2 rounded-lg border border-ink-900/10 bg-surface px-2 py-1.5 transition hover:border-accent-500/40"
              :aria-expanded="profileOpen"
              @click="profileOpen = !profileOpen"
            >
              <span class="flex size-7 items-center justify-center rounded-lg bg-accent-500 text-[10px] font-semibold text-ink-950 shadow-sm shadow-accent-500/25">
                {{ initials }}
              </span>
              <span class="hidden text-left sm:block">
                <span class="block max-w-[160px] truncate text-[11.5px] font-semibold">
                  {{ user?.full_name }}
                </span>
                <span class="block max-w-[160px] truncate text-[9.5px] text-ink-900/40">
                  {{ user?.email }}
                </span>
              </span>
              <ChevronDown :size="13" class="text-ink-900/35" />
            </button>

            <div
              v-if="profileOpen"
              class="absolute right-0 top-[calc(100%+6px)] z-30 w-56 overflow-hidden rounded-lg border border-ink-900/10 bg-surface shadow-lg"
            >
              <div class="border-b border-ink-900/8 px-3 py-2.5">
                <p class="truncate text-[12px] font-semibold">{{ user?.full_name }}</p>
                <p class="truncate text-[10.5px] text-ink-900/40">{{ user?.email }}</p>
                <p class="mt-1 inline-flex rounded bg-ink-900/5 px-1.5 py-0.5 text-[9px] font-medium capitalize">
                  {{ user?.account_type }} account
                </p>
              </div>
              <button
                type="button"
                class="flex w-full items-center gap-2 px-3 py-2.5 text-left text-[12px] text-ink-900/65 transition hover:bg-canvas"
                @click="handleLogout"
              >
                <LogOut :size="14" />
                Sign out
              </button>
            </div>
          </div>
        </div>
      </header>

      <main class="app-main px-4 py-6 sm:px-6 sm:py-8">
        <div class="mx-auto max-w-[1000px]">
          <section
            v-if="isSuspended"
            role="alert"
            class="mb-5 rounded-xl border border-red-200 bg-red-50 p-4 text-red-700 sm:p-5"
          >
            <h2 class="text-[15px] font-semibold">Your company is suspended</h2>
            <p class="mt-1.5 text-[13px] leading-relaxed">
              Your booking page is not taking bookings right now, and your company does not appear in marketplace search.
              Contact support to resolve this.
            </p>
            <a
              href="mailto:support@bolapp.ng"
              class="mt-3 inline-flex min-h-11 items-center rounded-lg border border-red-300 bg-white px-3.5 text-[12.5px] font-semibold text-red-700 transition hover:border-red-400"
            >
              Email support@bolapp.ng
            </a>
          </section>
          <slot />
        </div>
      </main>
    </div>

    <AddressBookPrompt v-if="isCustomer && user" />
  </div>
</template>
