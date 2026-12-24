<script setup lang="ts">
import { CircleAlert, History, RefreshCw } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Activity logs · Admin', robots: 'noindex' })

interface ActivityLog {
  id: string
  action: string
  entity_type: string | null
  entity_id: string | null
  metadata: Record<string, unknown>
  ip: string | null
  created_at: string
  actor_id: string | null
  actor_name: string | null
  actor_email: string | null
  actor_role: string | null
  company_id: string | null
  company_name: string | null
}

const PAGE_SIZE = 50

const { api } = useApi()

const logs = ref<ActivityLog[]>([])
const loading = ref(true)
const loadingMore = ref(false)
const loadError = ref('')
const hasMore = ref(false)
const search = ref('')
const actionFilter = ref('')

const actionOptions = [
  { value: '', label: 'All actions' },
  { value: 'admin.', label: 'Admin actions' },
  { value: 'auth.', label: 'Sign in and accounts' },
  { value: 'company.', label: 'Company actions' },
  { value: 'booking.', label: 'Bookings' },
  { value: 'payout.', label: 'Payouts' },
  { value: 'provider.', label: 'Providers' },
]

function formatDateTime(value: string) {
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function actionLabel(action: string) {
  const words = action.replace(/[._]/g, ' ').trim()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

function metadataSummary(metadata: Record<string, unknown>) {
  if (!metadata || typeof metadata !== 'object') return ''
  const parts = Object.entries(metadata)
    .filter(([, value]) => value !== null && value !== undefined && value !== '')
    .slice(0, 4)
    .map(([key, value]) => {
      const text = typeof value === 'string' ? value : JSON.stringify(value)
      return `${key.replaceAll('_', ' ')}: ${text}`
    })
  return parts.join(' · ')
}

function buildQuery(offset: number) {
  const params = new URLSearchParams()
  params.set('limit', String(PAGE_SIZE))
  params.set('offset', String(offset))
  if (search.value.trim()) params.set('q', search.value.trim())
  if (actionFilter.value) params.set('action', actionFilter.value)
  return `/admin/activity-logs?${params.toString()}`
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const result = await api<{ logs: ActivityLog[]; has_more: boolean }>(buildQuery(0))
    logs.value = result.logs
    hasMore.value = result.has_more
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load the activity logs.')
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  if (loadingMore.value || !hasMore.value) return
  loadingMore.value = true
  loadError.value = ''
  try {
    const result = await api<{ logs: ActivityLog[]; has_more: boolean }>(buildQuery(logs.value.length))
    logs.value = [...logs.value, ...result.logs]
    hasMore.value = result.has_more
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load more activity logs.')
  } finally {
    loadingMore.value = false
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
            Activity logs
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            Every recorded action across the platform, newest first.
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

    <form
      class="dash-panel mt-4 flex flex-wrap items-center gap-2 rounded-xl border p-2.5"
      @submit.prevent="load"
    >
      <input
        v-model="search"
        type="search"
        placeholder="Search action, actor, email or company…"
        aria-label="Search activity logs"
        class="min-w-[220px] flex-1 rounded-xl border border-ink-900/10 bg-canvas px-3 py-2 text-[12px] text-ink-900/80 placeholder:text-ink-900/35 dark:border-white/10 dark:bg-white/5"
      />
      <select
        v-model="actionFilter"
        aria-label="Filter by action type"
        class="rounded-xl border border-ink-900/10 bg-canvas px-3 py-2 text-[12px] font-medium text-ink-900/70 dark:border-white/10 dark:bg-white/5"
        @change="load"
      >
        <option v-for="option in actionOptions" :key="option.value" :value="option.value">
          {{ option.label }}
        </option>
      </select>
      <button
        type="submit"
        class="rounded-full bg-accent-500 px-3 py-2 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50"
        :disabled="loading"
      >
        Search
      </button>
    </form>

    <p
      v-if="loadError"
      role="alert"
      class="mt-3 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
    >
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ loadError }}
    </p>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex items-center gap-2.5 border-b border-ink-900/8 px-4 py-3.5 dark:border-white/10">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
          <History :size="15" />
        </span>
        <div>
          <h2 class="text-[13.5px] font-semibold">Recent activity</h2>
          <p class="text-[11px] text-ink-900/40">Audit trail for platform and company actions.</p>
        </div>
        <span class="ml-auto rounded-full border border-ink-900/10 bg-canvas px-2.5 py-1 text-[10px] font-semibold text-ink-900/45 dark:border-white/10 dark:bg-white/5">
          {{ logs.length }} shown
        </span>
      </div>

      <div v-if="loading && !logs.length" class="flex items-center gap-2 px-4 py-10 text-[12.5px] text-ink-900/40">
        <BolLoader :size="15" /> Loading activity logs…
      </div>
      <div v-else-if="!logs.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/40">
        No activity logs found.
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[820px] text-left">
          <thead class="bg-canvas/70 text-[10.5px] text-ink-900/40 dark:bg-white/5">
            <tr>
              <th class="px-4 py-2.5 font-medium">Action</th>
              <th class="px-4 py-2.5 font-medium">Actor</th>
              <th class="px-4 py-2.5 font-medium">Company</th>
              <th class="px-4 py-2.5 font-medium">Details</th>
              <th class="px-4 py-2.5 font-medium">When</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-ink-900/6">
            <tr v-for="log in logs" :key="log.id" class="align-top">
              <td class="px-4 py-3">
                <p class="text-[12px] font-semibold">{{ actionLabel(log.action) }}</p>
                <p class="mt-0.5 font-mono text-[10px] text-ink-900/40">{{ log.action }}</p>
              </td>
              <td class="px-4 py-3">
                <p class="text-[11.5px] font-medium">{{ log.actor_name || 'System' }}</p>
                <p class="text-[10.5px] text-ink-900/40">{{ log.actor_email || 'No actor account' }}</p>
                <p v-if="log.actor_role" class="text-[10px] text-ink-900/35 capitalize">
                  {{ log.actor_role.replace('_', ' ') }}
                </p>
              </td>
              <td class="px-4 py-3 text-[11.5px] text-ink-900/60">
                {{ log.company_name || '—' }}
              </td>
              <td class="px-4 py-3">
                <p class="max-w-[280px] text-[10.5px] leading-relaxed text-ink-900/50">
                  {{ metadataSummary(log.metadata) || '—' }}
                </p>
                <p v-if="log.ip" class="mt-0.5 font-mono text-[10px] text-ink-900/35">{{ log.ip }}</p>
              </td>
              <td class="px-4 py-3 text-[11px] text-ink-900/50">
                {{ formatDateTime(log.created_at) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="hasMore" class="border-t border-ink-900/8 px-4 py-3 text-center dark:border-white/10">
        <button
          type="button"
          class="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-ink-900/10 px-3 py-2 text-[11.5px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50"
          :disabled="loadingMore"
          @click="loadMore"
        >
          <BolLoader v-if="loadingMore" :size="13" />
          {{ loadingMore ? 'Loading…' : 'Load more' }}
        </button>
      </div>
    </section>
  </div>
</template>
