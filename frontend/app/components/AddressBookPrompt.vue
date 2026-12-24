<script setup lang="ts">
import { Clock3, MapPin, Navigation, X } from 'lucide-vue-next'

const { api } = useApi()
const route = useRoute()

const open = ref(false)
let checked = false

const reasons = [
  {
    icon: Clock3,
    title: 'Book in less time',
    detail: 'Your pickup and delivery places fill in for you, so you do not type them again for every shipment.',
  },
  {
    icon: Navigation,
    title: 'Fewer delivery mistakes',
    detail: 'Saved names, phone numbers and directions help riders find the right door the first time.',
  },
  {
    icon: MapPin,
    title: 'Set your defaults',
    detail: 'Mark one address as your usual pickup and another as your usual delivery.',
  },
]

async function check() {
  if (checked || !import.meta.client) return
  checked = true
  if (route.path === '/dashboard/customer/addresses') return
  try {
    const result = await api<{ addresses: unknown[] }>('/customer/addresses')
    if (!result.addresses?.length) open.value = true
  } catch {
    // Skip the prompt when the address book cannot be loaded.
  }
}

function close() {
  open.value = false
}

watch(
  () => route.path,
  (path) => {
    if (path === '/dashboard/customer/addresses') open.value = false
  },
)

onMounted(check)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[80] flex items-end justify-center bg-ink-950/50 backdrop-blur-sm sm:items-center sm:p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="address-book-prompt-title"
      @click.self="close"
    >
      <div class="relative w-full max-w-md overflow-hidden rounded-t-2xl border border-ink-900/10 bg-surface shadow-2xl sm:rounded-xl">
        <div class="h-1.5 w-full bg-accent-500" />
        <div class="p-5 sm:p-6">
          <div class="flex items-start justify-between gap-3">
            <span class="flex size-11 shrink-0 items-center justify-center rounded-xl bg-accent-500 text-ink-950 shadow-sm shadow-accent-500/25">
              <MapPin :size="20" />
            </span>
            <button
              type="button"
              class="flex size-8 items-center justify-center rounded-lg text-ink-900/40 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/10"
              aria-label="Close address book prompt"
              @click="close"
            >
              <X :size="16" />
            </button>
          </div>

          <h2 id="address-book-prompt-title" class="mt-4 text-[18px] leading-snug font-semibold tracking-[-0.02em]">
            Create your address book
          </h2>
          <p class="mt-1.5 text-[12.5px] leading-relaxed text-ink-900/55">
            You have no saved addresses yet. Add the places you send from and deliver to so every booking is faster and more accurate.
          </p>

          <ul class="mt-4 space-y-3">
            <li v-for="reason in reasons" :key="reason.title" class="flex items-start gap-3">
              <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
                <component :is="reason.icon" :size="14" />
              </span>
              <span class="min-w-0">
                <span class="block text-[12px] font-semibold">{{ reason.title }}</span>
                <span class="mt-0.5 block text-[11.5px] leading-relaxed text-ink-900/50">{{ reason.detail }}</span>
              </span>
            </li>
          </ul>

          <div class="mt-5 flex flex-col gap-2">
            <NuxtLink
              to="/dashboard/customer/addresses"
              class="inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-accent-500 px-4 py-2.5 text-[13px] font-semibold text-ink-950 transition hover:bg-accent-400 active:bg-accent-600"
              @click="close"
            >
              Create your address book
            </NuxtLink>
            <button
              type="button"
              class="min-h-10 w-full rounded-full px-4 py-2 text-[12.5px] font-medium text-ink-900/55 transition hover:bg-canvas hover:text-ink-900 dark:hover:bg-white/5"
              @click="close"
            >
              Later
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
