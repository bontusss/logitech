<script setup lang="ts">
import {
  CheckCircle2,
  CircleAlert,
  Loader2,
  Mail,
  RefreshCw,
  Send,
  ServerCog,
} from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Email delivery · Platform administration', robots: 'noindex' })

interface EmailJob {
  id: string
  kind: string
  to: string
  subject: string
  status: 'pending' | 'processing' | 'sent' | 'delivered' | 'failed'
  attempts: number
  max_attempts: number
  last_error: string | null
  provider_message_id: string | null
  created_at: string
  sent_at: string | null
  delivered_at: string | null
  lease_expires_at: string | null
  retryable: boolean
}

interface EmailStats {
  statuses: Record<string, number>
  total: number
  today: number
  sent_last_24h: number
  delivered_last_24h: number
  failed_last_hour: number
  failed_last_24h: number
  failed_last_7d: number
  pending: number
}

interface EmailSettings {
  retry_limit: number
  max_attempts: number
  retry_schedule_seconds: number[]
  auth_from: string
  support_from: string
  welcome_from: string
  plunk_configured: boolean
  webhook_configured: boolean
  worker: { poll_seconds: number; lease_seconds: number }
  failure_alerts: {
    enabled: boolean
    threshold: number
    window_minutes: number
    cooldown_minutes: number
  }
}

const { api } = useApi()
const { notify } = useWorkspace()

const stats = ref<EmailStats | null>(null)
const settings = ref<EmailSettings | null>(null)
const jobs = ref<EmailJob[]>([])
const total = ref(0)
const loading = ref(true)
const jobsLoading = ref(false)
const loadError = ref('')
const retryingId = ref('')
const search = ref('')
const statusFilter = ref<'all' | EmailJob['status']>('all')

const filters = [
  { key: 'all' as const, label: 'All' },
  { key: 'pending' as const, label: 'Pending' },
  { key: 'processing' as const, label: 'Processing' },
  { key: 'sent' as const, label: 'Sent' },
  { key: 'delivered' as const, label: 'Delivered' },
  { key: 'failed' as const, label: 'Failed' },
]

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [statsResult, settingsResult] = await Promise.all([
      api<EmailStats>('/admin/emails/stats'),
      api<EmailSettings>('/admin/emails/settings'),
    ])
    stats.value = statsResult
    settings.value = settingsResult
    await loadJobs()
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load email delivery data.')
  } finally {
    loading.value = false
  }
}

async function loadJobs() {
  jobsLoading.value = true
  try {
    const params = new URLSearchParams({ limit: '50' })
    if (statusFilter.value !== 'all') params.set('status', statusFilter.value)
    if (search.value.trim()) params.set('search', search.value.trim())
    const result = await api<{ jobs: EmailJob[]; total: number }>(`/admin/emails?${params.toString()}`)
    jobs.value = result.jobs
    total.value = result.total
  } catch (err) {
    notify(apiErrorMessage(err, 'Could not load email jobs.'), 'error')
  } finally {
    jobsLoading.value = false
  }
}

async function setFilter(value: typeof statusFilter.value) {
  statusFilter.value = value
  await loadJobs()
}

function retryLabel(job: EmailJob) {
  return job.status === 'sent' || job.status === 'delivered' ? 'Resend' : 'Retry'
}

async function retry(job: EmailJob) {
  retryingId.value = job.id
  try {
    await api(`/admin/emails/retry/${job.id}`, { method: 'POST' })
    notify(retryLabel(job) === 'Resend' ? 'The email will be sent again.' : 'The email is queued for another attempt.')
    await Promise.all([loadJobs(), refreshStats()])
  } catch (err) {
    notify(apiErrorMessage(err, 'Could not retry this email.'), 'error')
  } finally {
    retryingId.value = ''
  }
}

async function refreshStats() {
  try {
    stats.value = await api<EmailStats>('/admin/emails/stats')
  } catch {
    // keep the previous counts
  }
}

function statusClass(status: string) {
  if (status === 'delivered') return 'bg-success-50 text-success-700 border-success-200'
  if (status === 'sent') return 'bg-brand-50 text-brand-700 border-brand-200'
  if (status === 'processing') return 'bg-accent-50 text-accent-700 border-accent-200'
  if (status === 'pending') return 'bg-canvas text-ink-900/60 border-ink-900/10 dark:bg-white/5 dark:text-ink-900/60'
  if (status === 'failed') return 'bg-red-50 text-red-700 border-red-200'
  return 'bg-slate-50 text-slate-600 border-slate-200'
}

function formatDate(value: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleString('en-NG', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function formatSeconds(seconds: number) {
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`
  return `${Math.round(seconds / 3600)}h`
}

onMounted(load)
</script>

<template>
  <div class="dash-page">
    <section class="dash-hero relative isolate overflow-hidden rounded-3xl border p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p class="dash-eyebrow inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[10px] font-semibold tracking-[0.18em] uppercase">
            <Mail :size="13" /> Email delivery
          </p>
          <h1 class="mt-3 text-[clamp(1.5rem,2.6vw,1.9rem)] leading-tight font-semibold tracking-[-0.035em]">
            Outbox and delivery health
          </h1>
          <p class="mt-1.5 max-w-[560px] text-[13px] leading-relaxed text-ink-900/55">
            Direct transactional emails are stored before sending and retried automatically.
            Plunk workflows still deliver the welcome and onboarding sequences.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-xl border border-ink-900/10 bg-white/75 px-3 py-2 text-[12px] font-semibold shadow-sm backdrop-blur-sm transition hover:-translate-y-0.5 hover:border-brand-200 hover:text-brand-700 disabled:translate-y-0 disabled:opacity-50"
          :disabled="loading"
          @click="load"
        >
          <RefreshCw :size="14" :class="loading ? 'animate-spin' : ''" />
          Refresh
        </button>
      </div>
      <div aria-hidden="true" class="pointer-events-none absolute -top-20 right-[-3rem] -z-10 size-48 rounded-full bg-white/40 blur-3xl dark:bg-white/5" />
    </section>

    <p v-if="loadError" role="alert" class="mt-5 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700">
      <CircleAlert :size="14" class="mt-0.5 shrink-0" /> {{ loadError }}
    </p>

    <div v-if="loading && !stats" class="mt-8 flex items-center gap-2 text-[13px] text-ink-900/40">
      <Loader2 :size="16" class="animate-spin" /> Loading email delivery…
    </div>

    <template v-else-if="stats">
      <div class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div class="dash-stat dash-stat--accent rounded-2xl border p-4">
          <div class="flex items-center justify-between">
            <p class="text-[11px] font-semibold text-ink-900/55">Queued</p>
            <span class="flex size-8 items-center justify-center rounded-xl bg-white/70 text-accent-600 shadow-sm dark:bg-white/10 dark:text-accent-200">
              <Loader2 :size="15" />
            </span>
          </div>
          <p class="mt-3 text-[1.7rem] leading-none font-semibold tracking-[-0.03em]">{{ stats.pending }}</p>
          <p class="mt-2 text-[10.5px] text-ink-900/40">Pending or in flight now</p>
        </div>
        <div class="dash-stat dash-stat--success rounded-2xl border p-4">
          <div class="flex items-center justify-between">
            <p class="text-[11px] font-semibold text-ink-900/55">Delivered</p>
            <span class="flex size-8 items-center justify-center rounded-xl bg-white/70 text-success-600 shadow-sm dark:bg-white/10 dark:text-success-200">
              <CheckCircle2 :size="15" />
            </span>
          </div>
          <p class="mt-3 text-[1.7rem] leading-none font-semibold tracking-[-0.03em]">
            {{ stats.statuses.delivered ?? 0 }}
          </p>
          <p class="mt-2 text-[10.5px] text-ink-900/40">Confirmed by Plunk webhooks</p>
        </div>
        <div class="dash-stat dash-stat--brand rounded-2xl border p-4">
          <div class="flex items-center justify-between">
            <p class="text-[11px] font-semibold text-ink-900/55">Sent (24h)</p>
            <span class="flex size-8 items-center justify-center rounded-xl bg-white/70 text-brand-600 shadow-sm dark:bg-white/10 dark:text-brand-200">
              <Send :size="15" />
            </span>
          </div>
          <p class="mt-3 text-[1.7rem] leading-none font-semibold tracking-[-0.03em]">{{ stats.sent_last_24h }}</p>
          <p class="mt-2 text-[10.5px] text-ink-900/40">{{ stats.today }} created today</p>
        </div>
        <div class="dash-stat rounded-2xl border p-4" :class="stats.failed_last_24h ? 'border-red-200 bg-red-50/60' : ''">
          <div class="flex items-center justify-between">
            <p class="text-[11px] font-semibold text-ink-900/55">Failures (24h)</p>
            <span class="flex size-8 items-center justify-center rounded-xl bg-white/70 text-red-600 shadow-sm dark:bg-white/10">
              <CircleAlert :size="15" />
            </span>
          </div>
          <p class="mt-3 text-[1.7rem] leading-none font-semibold tracking-[-0.03em]">{{ stats.failed_last_24h }}</p>
          <p class="mt-2 text-[10.5px] text-ink-900/40">{{ stats.failed_last_7d }} in the last 7 days</p>
        </div>
      </div>

      <div
        v-if="settings && settings.failure_alerts.enabled && stats.failed_last_hour >= settings.failure_alerts.threshold"
        role="alert"
        class="mt-3 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
      >
        <CircleAlert :size="14" class="mt-0.5 shrink-0" />
        <p>
          <strong>Failure spike:</strong> {{ stats.failed_last_hour }} emails failed in the last hour
          (alert threshold {{ settings.failure_alerts.threshold }}). Platform admins are notified by
          email at most once per hour.
        </p>
      </div>

      <section v-if="settings" class="dash-panel mt-4 rounded-2xl border p-4">
        <div class="flex items-center gap-2.5">
          <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-400/15 dark:text-brand-200">
            <ServerCog :size="15" />
          </span>
          <div>
            <h2 class="text-[13.5px] font-semibold">Delivery settings</h2>
            <p class="text-[11px] text-ink-900/40">Read-only values from the API environment.</p>
          </div>
        </div>
        <dl class="mt-4 grid gap-3 text-[12px] sm:grid-cols-2 lg:grid-cols-4">
          <div>
            <dt class="text-[10.5px] font-semibold tracking-[0.05em] text-ink-900/40 uppercase">Retries</dt>
            <dd class="mt-1 font-medium">{{ settings.retry_limit }} retries · {{ settings.max_attempts }} attempts</dd>
            <dd class="mt-0.5 text-[11px] text-ink-900/40">
              {{ settings.retry_schedule_seconds.map(formatSeconds).join(' → ') }}
            </dd>
          </div>
          <div>
            <dt class="text-[10.5px] font-semibold tracking-[0.05em] text-ink-900/40 uppercase">Worker lease</dt>
            <dd class="mt-1 font-medium">{{ settings.worker.lease_seconds }}s lease</dd>
            <dd class="mt-0.5 text-[11px] text-ink-900/40">
              Polls every {{ settings.worker.poll_seconds }}s
              <template v-if="settings.failure_alerts.enabled">· alerts at {{ settings.failure_alerts.threshold }}/h</template>
              <template v-else>· alerts off</template>
            </dd>
          </div>
          <div>
            <dt class="text-[10.5px] font-semibold tracking-[0.05em] text-ink-900/40 uppercase">Plunk</dt>
            <dd class="mt-1 font-medium">{{ settings.plunk_configured ? 'Connected' : 'Not configured' }}</dd>
            <dd class="mt-0.5 text-[11px] text-ink-900/40">
              Webhook {{ settings.webhook_configured ? 'signed' : 'unsigned' }}
            </dd>
          </div>
          <div>
            <dt class="text-[10.5px] font-semibold tracking-[0.05em] text-ink-900/40 uppercase">Senders</dt>
            <dd class="mt-1 truncate font-medium">{{ settings.auth_from || '—' }}</dd>
            <dd class="mt-0.5 truncate text-[11px] text-ink-900/40">{{ settings.support_from }} · {{ settings.welcome_from }}</dd>
          </div>
        </dl>
      </section>

      <div class="dash-panel mt-4 flex flex-wrap items-center gap-1 overflow-x-auto rounded-2xl border p-1.5">
        <button
          v-for="item in filters"
          :key="item.key"
          type="button"
          class="inline-flex shrink-0 items-center gap-1.5 rounded-xl px-3 py-2 text-[12px] font-semibold transition"
          :class="statusFilter === item.key ? 'bg-gradient-to-r from-brand-600 to-brand-600 text-white shadow-sm shadow-brand-600/25' : 'text-ink-900/55 hover:bg-canvas dark:hover:bg-white/5'"
          @click="setFilter(item.key)"
        >
          {{ item.label }}
          <span
            v-if="item.key !== 'all' && stats.statuses[item.key]"
            class="rounded-full px-1.5 text-[10px] font-semibold"
            :class="statusFilter === item.key ? 'bg-white/25' : 'bg-ink-900/5 text-ink-900/50'"
          >
            {{ stats.statuses[item.key] }}
          </span>
        </button>
        <form class="ml-auto flex items-center gap-2 px-1 py-0.5" @submit.prevent="loadJobs">
          <input
            v-model="search"
            type="search"
            placeholder="Search recipient, subject or type"
            class="w-[220px] rounded-lg border border-ink-900/10 bg-white px-2.5 py-1.5 text-[11.5px] outline-none focus:border-brand-300 dark:bg-white/5"
          >
          <button type="submit" class="rounded-lg border border-ink-900/10 px-2.5 py-1.5 text-[11.5px] font-medium hover:bg-canvas dark:hover:bg-white/5">
            Search
          </button>
        </form>
      </div>

      <section class="dash-panel mt-3 overflow-hidden rounded-2xl border">
        <div v-if="jobsLoading" class="flex items-center gap-2 px-4 py-8 text-[12.5px] text-ink-900/40">
          <Loader2 :size="15" class="animate-spin" /> Loading emails…
        </div>
        <div v-else-if="!jobs.length" class="px-4 py-10 text-center text-[12.5px] text-ink-900/40">
          No emails match this view.
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[900px] text-left">
            <thead class="bg-canvas/70 text-[10.5px] tracking-[0.06em] text-ink-900/40 uppercase dark:bg-white/5">
              <tr>
                <th class="px-4 py-2.5 font-medium">Email</th>
                <th class="px-4 py-2.5 font-medium">Recipient</th>
                <th class="px-4 py-2.5 font-medium">Status</th>
                <th class="px-4 py-2.5 font-medium">Attempts</th>
                <th class="px-4 py-2.5 font-medium">Created</th>
                <th class="px-4 py-2.5 text-right font-medium">Action</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-900/6">
              <tr v-for="job in jobs" :key="job.id" class="align-top">
                <td class="max-w-[340px] px-4 py-3">
                  <p class="truncate text-[12.5px] font-semibold">{{ job.subject }}</p>
                  <p class="mt-0.5 text-[11px] text-ink-900/40">{{ job.kind }}</p>
                  <p v-if="job.last_error" class="mt-1 line-clamp-2 text-[11px] text-red-600">{{ job.last_error }}</p>
                </td>
                <td class="max-w-[220px] truncate px-4 py-3 text-[12px]">{{ job.to }}</td>
                <td class="px-4 py-3">
                  <span class="inline-flex rounded-full border px-2 py-0.5 text-[10.5px] font-medium capitalize" :class="statusClass(job.status)">
                    {{ job.status }}
                  </span>
                </td>
                <td class="px-4 py-3 text-[12px] tabular-nums">{{ job.attempts }} / {{ job.max_attempts }}</td>
                <td class="px-4 py-3 text-[11.5px] text-ink-900/55">{{ formatDate(job.created_at) }}</td>
                <td class="px-4 py-3 text-right">
                  <button
                    v-if="job.retryable"
                    type="button"
                    class="inline-flex items-center gap-1 rounded-lg border border-ink-900/10 px-2 py-1.5 text-[11px] font-semibold transition hover:border-accent-300 hover:text-accent-700 disabled:opacity-50"
                    :disabled="retryingId === job.id"
                    @click="retry(job)"
                  >
                    <RefreshCw :size="12" :class="retryingId === job.id ? 'animate-spin' : ''" />
                    {{ retryLabel(job) }}
                  </button>
                  <span v-else class="text-[11px] text-ink-900/30">—</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-if="total > jobs.length" class="border-t border-ink-900/8 px-4 py-2.5 text-[11px] text-ink-900/40 dark:border-white/10">
          Showing {{ jobs.length }} of {{ total }} emails.
        </p>
      </section>
    </template>
  </div>
</template>
