<script setup lang="ts">
import { CircleAlert, Handshake, RefreshCw } from 'lucide-vue-next'

definePageMeta({ middleware: 'admin', layout: 'admin' })
useSeoMeta({ title: 'Partnership enquiries · Admin', robots: 'noindex' })

interface Enquiry {
  id: string
  organisation_name: string
  contact_name: string
  business_email: string
  phone: string
  organisation_type: string
  website: string | null
  partnership_category: string
  message: string
  status: 'new' | 'in_review' | 'closed'
  admin_note: string
  created_at: string
  updated_at: string
}

const { api } = useApi()
const { user } = useAuth()
const { notify } = useWorkspace()

const canEdit = computed(() => user.value?.platform_role !== 'support')

const items = ref<Enquiry[]>([])
const loading = ref(true)
const loadError = ref('')
const search = ref('')
const statusFilter = ref('')
const savingId = ref('')
const actionError = ref('')
const drafts = reactive<Record<string, { status: Enquiry['status']; admin_note: string }>>({})

const categoryLabels: Record<string, string> = {
  ecommerce_retail: 'E-commerce & Retail',
  business_associations: 'Business Associations & Communities',
  logistics_infrastructure: 'Logistics Infrastructure',
  financial_insurance: 'Financial & Insurance',
  technology: 'Technology',
  institutional: 'Institutional',
  media_marketing: 'Media & Marketing',
}

const typeLabels: Record<string, string> = {
  company: 'Company',
  association: 'Association or community',
  government: 'Government agency',
  ngo: 'NGO or non-profit',
  education: 'School or university',
  media: 'Media organisation',
  technology: 'Technology company',
  other: 'Other',
}

const statusLabels: Record<string, string> = {
  new: 'New',
  in_review: 'In review',
  closed: 'Closed',
}

const statusOptions = [
  { value: '', label: 'All statuses' },
  { value: 'new', label: 'New' },
  { value: 'in_review', label: 'In review' },
  { value: 'closed', label: 'Closed' },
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

function setDraft(item: Enquiry) {
  drafts[item.id] = { status: item.status, admin_note: item.admin_note || '' }
}

async function load() {
  loading.value = true
  loadError.value = ''
  actionError.value = ''
  try {
    const params = new URLSearchParams()
    if (search.value.trim()) params.set('q', search.value.trim())
    if (statusFilter.value) params.set('status', statusFilter.value)
    const query = params.toString()
    const result = await api<{ enquiries: Enquiry[] }>(`/admin/partnership-enquiries${query ? `?${query}` : ''}`)
    items.value = result.enquiries || []
    for (const item of items.value) setDraft(item)
  } catch (err) {
    loadError.value = apiErrorMessage(err, 'Could not load partnership enquiries.')
  } finally {
    loading.value = false
  }
}

async function save(item: Enquiry) {
  if (!canEdit.value || savingId.value) return
  const draft = drafts[item.id]
  if (!draft) return
  savingId.value = item.id
  actionError.value = ''
  try {
    const result = await api<{ enquiry: Enquiry }>(`/admin/partnership-enquiries/${item.id}`, {
      method: 'PATCH',
      body: { status: draft.status, admin_note: draft.admin_note.trim() },
    })
    const index = items.value.findIndex((entry) => entry.id === item.id)
    if (index >= 0) items.value[index] = result.enquiry
    setDraft(result.enquiry)
    notify('Enquiry updated.')
  } catch (err) {
    actionError.value = apiErrorMessage(err, 'Could not update this enquiry.')
  } finally {
    savingId.value = ''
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
            Partnership enquiries
          </h1>
          <p class="mt-1.5 text-[13px] leading-relaxed text-ink-900/55">
            Enquiries from the partnerships page. Review each one and move it through new, in review and closed.
          </p>
        </div>
        <button
          type="button"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-ink-900/10 bg-surface px-3 py-2 text-[12px] font-semibold transition hover:border-brand-200 hover:text-brand-700 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
          :disabled="loading"
          @click="load"
        >
          <RefreshCw :size="14" :class="loading ? 'motion-safe:animate-spin' : ''" /> Refresh
        </button>
      </div>
    </header>

    <form class="dash-panel mt-4 flex flex-wrap items-center gap-2 rounded-xl border p-2.5" @submit.prevent="load">
      <label class="sr-only" for="enquiry-search">Search partnership enquiries</label>
      <input
        id="enquiry-search"
        v-model="search"
        type="search"
        placeholder="Search organisation, contact, email or message"
        class="h-11 min-w-[220px] flex-1 rounded-xl border border-ink-900/10 bg-canvas px-3 text-[12px] text-ink-900/80 placeholder:text-ink-900/35 focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
      />
      <label class="sr-only" for="enquiry-status">Filter by status</label>
      <select
        id="enquiry-status"
        v-model="statusFilter"
        class="h-11 rounded-xl border border-ink-900/10 bg-canvas px-3 text-[12px] font-medium text-ink-900/70 focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none"
        @change="load"
      >
        <option v-for="option in statusOptions" :key="option.value" :value="option.value">
          {{ option.label }}
        </option>
      </select>
      <button
        type="submit"
        class="inline-flex min-h-11 items-center rounded-xl bg-accent-500 px-4 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none motion-reduce:transition-none"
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
    <p
      v-if="actionError"
      role="alert"
      class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[12px] text-red-700"
    >
      {{ actionError }}
    </p>

    <section class="dash-panel mt-4 overflow-hidden rounded-xl border">
      <div class="flex items-center gap-2.5 border-b border-ink-900/8 px-4 py-3.5 sm:px-5">
        <span class="flex size-8 items-center justify-center rounded-xl bg-brand-100 text-brand-700">
          <Handshake :size="15" />
        </span>
        <div>
          <h2 class="text-[13.5px] font-semibold">Enquiries</h2>
          <p class="text-[11px] text-ink-900/45">
            {{ items.length }} {{ items.length === 1 ? 'enquiry' : 'enquiries' }}. New ones show first.
          </p>
        </div>
      </div>

      <div v-if="loading && items.length === 0" class="flex items-center gap-2 p-6 text-[12.5px] text-ink-900/50">
        <BolLoader :size="16" /> Loading enquiries...
      </div>

      <div v-else-if="items.length === 0" class="p-8 text-center">
        <p class="text-[13px] font-medium">No partnership enquiries yet</p>
        <p class="mt-1 text-[11.5px] text-ink-900/50">
          Enquiries sent from the partnerships page will appear here.
        </p>
      </div>

      <ul v-else class="divide-y divide-ink-900/8">
        <li v-for="item in items" :key="item.id" class="p-4 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <h3 class="text-[13px] font-semibold">{{ item.organisation_name }}</h3>
              <p class="mt-0.5 text-[11.5px] text-ink-900/55">
                {{ categoryLabels[item.partnership_category] || item.partnership_category }}
                <template v-if="typeLabels[item.organisation_type]">, {{ typeLabels[item.organisation_type] }}</template>
              </p>
            </div>
            <span
              class="inline-flex shrink-0 rounded-full px-2.5 py-1 text-[10.5px] font-semibold"
              :class="item.status === 'new'
                ? 'bg-accent-100 text-accent-800'
                : item.status === 'in_review'
                  ? 'bg-brand-100 text-brand-700'
                  : 'bg-canvas text-ink-900/60'"
            >
              {{ statusLabels[item.status] || item.status }}
            </span>
          </div>

          <dl class="mt-3 grid gap-2 text-[11.5px] sm:grid-cols-2">
            <div>
              <dt class="text-ink-900/45">Contact</dt>
              <dd class="mt-0.5 font-medium">{{ item.contact_name }}</dd>
            </div>
            <div>
              <dt class="text-ink-900/45">Email</dt>
              <dd class="mt-0.5">
                <a :href="`mailto:${item.business_email}`" class="font-medium underline underline-offset-2">{{ item.business_email }}</a>
              </dd>
            </div>
            <div>
              <dt class="text-ink-900/45">Phone</dt>
              <dd class="mt-0.5 font-medium">{{ item.phone }}</dd>
            </div>
            <div>
              <dt class="text-ink-900/45">Website</dt>
              <dd class="mt-0.5">
                <a
                  v-if="item.website"
                  :href="item.website"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="font-medium underline underline-offset-2"
                >{{ item.website }}</a>
                <span v-else class="text-ink-900/45">Not given</span>
              </dd>
            </div>
          </dl>

          <p class="mt-3 rounded-xl bg-canvas px-3 py-2.5 text-[12px] leading-relaxed whitespace-pre-line text-ink-900/75">
            {{ item.message }}
          </p>
          <p class="mt-1.5 text-[10.5px] text-ink-900/45">Sent {{ formatDateTime(item.created_at) }}</p>

          <form class="mt-3 grid gap-2 sm:grid-cols-[180px_minmax(0,1fr)_auto] sm:items-end" @submit.prevent="save(item)">
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Status</span>
              <select
                v-model="drafts[item.id]!.status"
                :disabled="!canEdit || savingId === item.id"
                class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[12px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none disabled:opacity-60"
              >
                <option value="new">New</option>
                <option value="in_review">In review</option>
                <option value="closed">Closed</option>
              </select>
            </label>
            <label class="block">
              <span class="mb-1 block text-[10.5px] font-medium text-ink-900/60">Internal note</span>
              <input
                v-model="drafts[item.id]!.admin_note"
                type="text"
                maxlength="2000"
                placeholder="What happened with this enquiry?"
                :disabled="!canEdit || savingId === item.id"
                class="h-11 w-full rounded-xl border border-ink-900/15 bg-surface px-3 text-[12px] focus:border-brand-500 focus:ring-2 focus:ring-brand-500/25 focus:outline-none disabled:opacity-60"
              />
            </label>
            <button
              type="submit"
              :disabled="!canEdit || savingId === item.id"
              class="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-xl bg-accent-500 px-4 text-[12px] font-semibold text-ink-950 transition hover:bg-accent-400 focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 motion-reduce:transition-none"
            >
              <BolLoader v-if="savingId === item.id" :size="14" />
              Save
            </button>
          </form>
          <p v-if="!canEdit" class="mt-2 text-[10.5px] text-ink-900/45">
            Support accounts have read-only access. Ask an admin to update the status.
          </p>
        </li>
      </ul>
    </section>
  </div>
</template>
