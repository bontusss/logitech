<script setup lang="ts">
import { Loader2, RefreshCw, Users } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Customers · Admin', robots: 'noindex' })

interface AdminCustomer {
  id: string
  email: string
  full_name: string
  phone: string | null
  status: string
  email_verified_at: string | null
  last_login_at: string | null
  created_at: string
}

const { api } = useApi()

const customers = ref<AdminCustomer[]>([])
const loading = ref(true)
const loadError = ref('')

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleDateString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await api<{ customers: AdminCustomer[] }>('/admin/overview')
    customers.value = data.customers
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load customers.')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <header class="dash-hero rounded-xl border p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="max-w-[65ch]">
          <h1 class="text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
            Customers
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            People booking deliveries through the marketplace.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex min-h-11 cursor-pointer items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-[12px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50"
          :disabled="loading"
          @click="load"
        >
          <RefreshCw :size="14" :class="loading ? 'animate-spin' : ''" /> Refresh
        </button>
      </div>
    </header>

    <p v-if="loadError" role="alert" class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
      {{ loadError }}
    </p>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex items-center gap-2.5 border-b border-ink-900/8 px-4 py-3.5 dark:border-white/10">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
          <Users :size="15" />
        </span>
        <div>
          <h2 class="text-[13.5px] font-semibold">Customer accounts</h2>
          <p class="text-[11px] text-ink-900/40">Marketplace shippers.</p>
        </div>
      </div>

      <div v-if="loading && !customers.length" class="flex items-center gap-2 px-4 py-10 text-[12.5px] text-ink-900/40">
        <Loader2 :size="15" class="animate-spin" /> Loading customers…
      </div>
      <div v-else-if="!customers.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/40">
        No customer accounts yet.
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[680px] text-left">
          <thead class="bg-canvas/70 text-[10.5px] text-ink-900/40 dark:bg-white/5">
            <tr>
              <th class="px-4 py-2.5 font-medium">Customer</th>
              <th class="px-4 py-2.5 font-medium">Phone</th>
              <th class="px-4 py-2.5 font-medium">Email verified</th>
              <th class="px-4 py-2.5 font-medium">Joined</th>
              <th class="px-4 py-2.5 font-medium">Last seen</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-ink-900/6">
            <tr v-for="customer in customers" :key="customer.id">
              <td class="px-4 py-3">
                <p class="text-[12.5px] font-semibold">{{ customer.full_name }}</p>
                <p class="text-[11px] text-ink-900/40">{{ customer.email }}</p>
              </td>
              <td class="px-4 py-3 text-[11.5px] text-ink-900/60">{{ customer.phone || '—' }}</td>
              <td class="px-4 py-3">
                <span
                  class="inline-flex rounded-full border px-2 py-0.5 text-[10.5px] font-medium"
                  :class="customer.email_verified_at
                    ? 'bg-success-50 text-success-700 border-success-200'
                    : 'bg-accent-50 text-accent-700 border-accent-200'"
                >
                  {{ customer.email_verified_at ? 'Verified' : 'Pending' }}
                </span>
              </td>
              <td class="px-4 py-3 text-[11.5px] text-ink-900/50">{{ formatDate(customer.created_at) }}</td>
              <td class="px-4 py-3 text-[11.5px] text-ink-900/50">{{ formatDate(customer.last_login_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
